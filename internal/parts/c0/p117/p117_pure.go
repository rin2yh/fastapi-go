//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p116"
	"unsafe"
)

func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, C, am, k, D, s, E, t, F, u, an, ao, v, G, w int32
	var H, l, ap, aq, ar, x, as, at, I, y, z, J, au, K, L, A int32
	var f, g, av, aw, ax, ay, N, c, O, e, P, az, aA, d, Q, R int32
	var aB, S, aC, T, aD, aE, U, n, V, W, X, Y, Z, aa, ab, B int32
	var h, ac, ad, i, ae, af, j, o, aF, aG, aH, p, ag, ah, q, ai int32
	var aj, ak, r int32
	var aI int64
	_, _ = ar, aH
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aI = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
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
	D = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30144
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+122397, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	ak = m.G1
	Fn388(m, ak+100491, 3941, ak+2351)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30144
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+122397, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto u
	}
	aB = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aC)+76))
	if T == 0 {
		goto v
	}
	aD = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, e, S, d)
	a = m.M
	U = aD
w:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if U < 0 {
		goto x
	}
	if 1073741823 < n {
		goto l
	}
	V = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		h = W
		goto g
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	h = Y
g:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		i = h
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		i = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = h
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		r = i
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		r = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = i
	goto f
m:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto y
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
z:
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if au == 0 {
		j = y
		goto a
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto z
	}
	A = K
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = A
	g = b + 72 + A<<2
A:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av == 0 {
		j = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aw != 0 {
		goto B
	}
	j = f + 1
	goto a
o:
	x = 0
	as = m.G1
	at = Fn524(m, l3, D, b+56, x, b+72, l2, k, as+102489, x)
	a = m.M
	if at < x {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto d
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	an = m.G1
	ao = Fn524(m, l3, D, b+56, u, b+72, l2, k, an+102489, u)
	a = m.M
	if ao < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	ax = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ax == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ay == 0 {
		goto s
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto A
	}
	goto d
u:
	ab = m.G1
	Fn388(m, ab+100491, 3942, ab+2351)
	a = m.M
	B = 0
	if e == B {
		i = B
		goto h
	}
	h = B
	goto g
v:
	aE = m.Env.PyObject_SetAttr(m, e, S, d)
	a = m.M
	U = aE
	goto w
x:
	if 1073741823 < n {
		goto n
	}
	Z = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aa = m.G1
	Fn388(m, aa+100491, 3942, aa+2351)
	a = m.M
	h = 0
	goto g
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ak, b, al, s, t, B, u, am, an, f, o, ao, ap, aq, p int32
	var C, e, ar, D, as, E, at, q, au, av, aw, F, G, ax, g, l int32
	var ay, H, az, I, aA, aB, h, c, J, K, L, N, O, P, aC, aD int32
	var i, v, Q, R, S, aE, aF, aG, aH, aI, aJ, aK, aL, T, U, aM int32
	var j, d, V, W, aN, aO, X, Y, Z, aP, w, aa, ab, ac, ad, x int32
	var y, z, ae, k, r, af, ag, ah, n int32
	var aQ, aR, aS, ai, aj int64
	var aT float64
	_, _ = aq, aw
	A = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	al = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 2994
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122975
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, q+122397, b)
	a = m.M
a:
	ah = m.G1
	Fn388(m, ah+2975, 4148, ah+2351)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
g:
	l = 0
	if g == l {
		x = l
		y = l
		z = l
		goto h
	}
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[6])))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if I == 0 {
		goto s
	}
	aA = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	h = aA
t:
	if h != 0 {
		goto u
	}
	J = 0
v:
	x = 0
	y = J
	z = g
h:
	Fn368(m, z)
	a = m.M
	Fn368(m, y)
	a = m.M
	Fn368(m, x)
	a = m.M
	ae = m.G1
	Fn388(m, ae+2975, 4150, ae+2351)
	a = m.M
	k = l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		n = k
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		n = k
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = k
	goto c
w:
	ax = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	g = ax
	goto g
x:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	ar = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if E == 0 {
		goto w
	}
	at = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	g = at
	goto g
e:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
f:
	u = 0
	am = m.G1
	an = Fn524(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, am+2994, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < u {
		goto x
	}
	if l2 != 0 {
		e = f
		goto d
	}
	if f != 0 {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 2994
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122975
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, o+122397, b+32)
	a = m.M
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
s:
	aB = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	h = aB
	goto t
A:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G36
	aD = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7])))
	if P != aC {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&1 == 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	d = i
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
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G36
	if aN != aO {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= 1073741823 {
		goto E
	}
	k = d
	goto i
u:
	c = Fn394(m, g, h, 0)
	a = m.M
	if c != 0 {
		goto A
	}
	J = h
	goto v
n:
	x = ac
	y = ad
	z = 0
	goto h
b:
	if j != 0 {
		d = j
		goto l
	}
	ac = c
	ad = 0
	goto n
F:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != 0 {
		goto G
	}
	U = T
H:
	aM = m.Env.PyLong_FromLong(m, U+1)
	a = m.M
	j = aM
	goto b
B:
	aJ = m.G35
	if P != aJ {
		goto I
	}
	aT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aK = m.Env.PyFloat_FromDouble(m, base.F64_add(aT, float64(1)))
	a = m.M
	j = aK
	goto b
C:
	R = v & 2
	S = int32(uint32(v) >> 3)
	if S == 1 {
		goto F
	}
	if S != 2 {
		goto J
	}
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ai = aR<<30 | aS
	if R != 0 {
		goto K
	}
	aj = ai
L:
	aE = m.Env.PyLong_FromLongLong(m, aj+1)
	a = m.M
	j = aE
	goto b
J:
	aF = m.G36
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	j = aI
	goto b
K:
	aj = 0 - ai
	goto L
I:
	aL = m.Env.PyNumber_Add(m, c, i)
	a = m.M
	j = aL
	goto b
G:
	U = 0 - T
	goto H
o:
	if 1073741823 < w {
		goto p
	}
	ab = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = aa
	goto i
D:
	Z = m.Env.PyNumber_Long(m, d)
	a = m.M
	if Z != 0 {
		goto M
	}
	ac = 0
	ad = d
	goto n
E:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	w = Y
	aa = d
	goto o
M:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aP
	aa = Z
	goto o
}
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ak, b, al, s, t, B, u, am, an, f, o, ao, ap, aq, p int32
	var C, e, ar, D, as, E, at, q, au, av, aw, F, G, ax, g, l int32
	var ay, H, az, I, aA, aB, h, c, J, K, L, N, O, P, aC, aD int32
	var i, v, Q, R, S, aE, aF, aG, aH, aI, aJ, aK, aL, T, U, aM int32
	var j, d, V, W, aN, aO, X, Y, Z, aP, w, aa, ab, ac, ad, x int32
	var y, z, ae, k, r, af, ag, ah, n int32
	var aQ, aR, aS, ai, aj int64
	var aT float64
	_, _ = aq, aw
	A = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	al = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 42610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122975
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, q+122397, b)
	a = m.M
a:
	ah = m.G1
	Fn388(m, ah+42591, 4152, ah+2351)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
g:
	l = 0
	if g == l {
		x = l
		y = l
		z = l
		goto h
	}
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[6])))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if I == 0 {
		goto s
	}
	aA = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	h = aA
t:
	if h != 0 {
		goto u
	}
	J = 0
v:
	x = 0
	y = J
	z = g
h:
	Fn368(m, z)
	a = m.M
	Fn368(m, y)
	a = m.M
	Fn368(m, x)
	a = m.M
	ae = m.G1
	Fn388(m, ae+42591, 4154, ae+2351)
	a = m.M
	k = l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		n = k
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		n = k
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = k
	goto c
w:
	ax = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	g = ax
	goto g
x:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	ar = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[8])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if E == 0 {
		goto w
	}
	at = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	g = at
	goto g
e:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
f:
	u = 0
	am = m.G1
	an = Fn524(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, am+42610, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < u {
		goto x
	}
	if l2 != 0 {
		e = f
		goto d
	}
	if f != 0 {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 42610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122975
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, o+122397, b+32)
	a = m.M
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
s:
	aB = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	h = aB
	goto t
A:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G36
	aD = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7])))
	if P != aC {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&1 == 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	d = i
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
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G36
	if aN != aO {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= 1073741823 {
		goto E
	}
	k = d
	goto i
u:
	c = Fn394(m, g, h, 0)
	a = m.M
	if c != 0 {
		goto A
	}
	J = h
	goto v
n:
	x = ac
	y = ad
	z = 0
	goto h
b:
	if j != 0 {
		d = j
		goto l
	}
	ac = c
	ad = 0
	goto n
F:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != 0 {
		goto G
	}
	U = T
H:
	aM = m.Env.PyLong_FromLong(m, U+1)
	a = m.M
	j = aM
	goto b
B:
	aJ = m.G35
	if P != aJ {
		goto I
	}
	aT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aK = m.Env.PyFloat_FromDouble(m, base.F64_add(aT, float64(1)))
	a = m.M
	j = aK
	goto b
C:
	R = v & 2
	S = int32(uint32(v) >> 3)
	if S == 1 {
		goto F
	}
	if S != 2 {
		goto J
	}
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ai = aR<<30 | aS
	if R != 0 {
		goto K
	}
	aj = ai
L:
	aE = m.Env.PyLong_FromLongLong(m, aj+1)
	a = m.M
	j = aE
	goto b
J:
	aF = m.G36
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	j = aI
	goto b
K:
	aj = 0 - ai
	goto L
I:
	aL = m.Env.PyNumber_Add(m, c, i)
	a = m.M
	j = aL
	goto b
G:
	U = 0 - T
	goto H
o:
	if 1073741823 < w {
		goto p
	}
	ab = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = aa
	goto i
D:
	Z = m.Env.PyNumber_Long(m, d)
	a = m.M
	if Z != 0 {
		goto M
	}
	ac = 0
	ad = d
	goto n
E:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	w = Y
	aa = d
	goto o
M:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aP
	aa = Z
	goto o
}
func Fn929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = m.Env.PyObject_HasAttrWithError(m, b, B)
	a = m.M
	if k != 0 {
		goto f
	}
	l = 6
g:
	if k == -1 {
		goto h
	}
	n = l
i:
	switch n {
	default:
		c = b
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto m
	}
	e = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		c = e
		goto a
	}
	x = f
	y = e
	goto d
e:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C != 0 {
		c = 0
		goto a
	}
	goto b
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = 0
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = 0
	if p == g {
		x = b
		y = g
		goto d
	}
	c = g
	goto a
f:
	l = 0
	goto g
h:
	n = 5
	goto i
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
n:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, A, f, d, int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = j
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn1342(m *base.Module) int32 {
	a := m.M
	var H, b, o, I, p, J, q, K, L, N, O, P, Q, f, R, r int32
	var S, s, T, U, V, W, X, Y, g, Z, t, aa, u, ab, ac, ad int32
	var ae, af, ag, h, ah, v, ai, w, aj, ak, al, am, an, ao, i, ap int32
	var x, aq, y, ar, as, at, au, av, aw, j, ax, z, ay, A, az, aA int32
	var aB, aC, aD, aE, k, aF, B, aG, C, aH, aI, aJ, aK, aL, aM, l int32
	var aN, D, aO, E, aP, aQ, aR, aS, aT, aU, n, aV, F, aW, G, aX int32
	var aY, aZ, a0, a1, a2, c, e, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = J, P, S, X, aa, af, ai, an, aq, av, ay, aD, aG, aL, aO, aT
	_, _ = aW, a1
	H = m.G0
	b = H - 144
	m.G0 = b
	o = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	J = m.Env.PyObject_GetOptionalAttr(m, I, p, b+140)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))) = q
		R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
		r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
		S = m.Env.PyObject_GetOptionalAttr(m, R, r, b+140)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if s != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = s
			Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
			t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
			aa = m.Env.PyObject_GetOptionalAttr(m, Z, t, b+140)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(b)+140))
			if u != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = u
				ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
				v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
				ai = m.Env.PyObject_GetOptionalAttr(m, ah, v, b+140)
				a = m.M
				w = *(*int32)(unsafe.Add(a, uint32(b)+140))
				if w != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))) = w
					ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
					x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
					aq = m.Env.PyObject_GetOptionalAttr(m, ap, x, b+140)
					a = m.M
					y = *(*int32)(unsafe.Add(a, uint32(b)+140))
					if y != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20]))) = y
						ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
						z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
						ay = m.Env.PyObject_GetOptionalAttr(m, ax, z, b+140)
						a = m.M
						A = *(*int32)(unsafe.Add(a, uint32(b)+140))
						if A != 0 {
							k = m.G1
							*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22]))) = A
							aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
							B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
							aG = m.Env.PyObject_GetOptionalAttr(m, aF, B, b+140)
							a = m.M
							C = *(*int32)(unsafe.Add(a, uint32(b)+140))
							if C != 0 {
								l = m.G1
								*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24]))) = C
								aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
								D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
								aO = m.Env.PyObject_GetOptionalAttr(m, aN, D, b+140)
								a = m.M
								E = *(*int32)(unsafe.Add(a, uint32(b)+140))
								if E != 0 {
									n = m.G1
									*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26]))) = E
									aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
									F = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
									aW = m.Env.PyObject_GetOptionalAttr(m, aV, F, b+140)
									a = m.M
									G = *(*int32)(unsafe.Add(a, uint32(b)+140))
									if G != 0 {
										c = m.G1
										e = m.G9
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = e
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = e
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = e
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = e
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = G
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = c + 900776
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = c + 900792
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = c + 900620
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = c + 900428
										d = 0
									} else {
										aX = m.Env.PyErr_Occurred(m)
										a = m.M
										if aX != 0 {
										} else {
											*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
											aY = m.G1
											aZ = m.G15
											a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
											a1 = m.Env.PyErr_Format(m, a0, aY+88525, b+128)
											a = m.M
										}
										a2 = m.G1
										*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[32]))) = 0
										d = -1
									}
								} else {
									aP = m.Env.PyErr_Occurred(m)
									a = m.M
									if aP != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
										aQ = m.G1
										aR = m.G15
										aS = *(*int32)(unsafe.Add(a, uint32(aR)))
										aT = m.Env.PyErr_Format(m, aS, aQ+88525, b+112)
										a = m.M
									}
									aU = m.G1
									*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[26]))) = 0
									d = -1
								}
							} else {
								aH = m.Env.PyErr_Occurred(m)
								a = m.M
								if aH != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
									aI = m.G1
									aJ = m.G15
									aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
									aL = m.Env.PyErr_Format(m, aK, aI+88525, b+96)
									a = m.M
								}
								aM = m.G1
								*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[24]))) = 0
								d = -1
							}
						} else {
							az = m.Env.PyErr_Occurred(m)
							a = m.M
							if az != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
								aA = m.G1
								aB = m.G15
								aC = *(*int32)(unsafe.Add(a, uint32(aB)))
								aD = m.Env.PyErr_Format(m, aC, aA+88525, b+80)
								a = m.M
							}
							aE = m.G1
							*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[22]))) = 0
							d = -1
						}
					} else {
						ar = m.Env.PyErr_Occurred(m)
						a = m.M
						if ar != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
							as = m.G1
							at = m.G15
							au = *(*int32)(unsafe.Add(a, uint32(at)))
							av = m.Env.PyErr_Format(m, au, as+88525, b+64)
							a = m.M
						}
						aw = m.G1
						*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[20]))) = 0
						d = -1
					}
				} else {
					aj = m.Env.PyErr_Occurred(m)
					a = m.M
					if aj != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
						ak = m.G1
						al = m.G15
						am = *(*int32)(unsafe.Add(a, uint32(al)))
						an = m.Env.PyErr_Format(m, am, ak+88525, b+48)
						a = m.M
					}
					ao = m.G1
					*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[18]))) = 0
					d = -1
				}
			} else {
				ab = m.Env.PyErr_Occurred(m)
				a = m.M
				if ab != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
					ac = m.G1
					ad = m.G15
					ae = *(*int32)(unsafe.Add(a, uint32(ad)))
					af = m.Env.PyErr_Format(m, ae, ac+88525, b+32)
					a = m.M
				}
				ag = m.G1
				*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[16]))) = 0
				d = -1
			}
		} else {
			T = m.Env.PyErr_Occurred(m)
			a = m.M
			if T != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
				U = m.G1
				V = m.G15
				W = *(*int32)(unsafe.Add(a, uint32(V)))
				X = m.Env.PyErr_Format(m, W, U+88525, b+16)
				a = m.M
			}
			Y = m.G1
			*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14]))) = 0
			d = -1
		}
	} else {
		K = m.Env.PyErr_Occurred(m)
		a = m.M
		if K != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			L = m.G1
			N = m.G15
			O = *(*int32)(unsafe.Add(a, uint32(N)))
			P = m.Env.PyErr_Format(m, O, L+88525, b)
			a = m.M
		}
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12]))) = 0
		d = -1
	}
	m.G0 = b + 144
	return d
}
func Fn2887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, C, ar, v, w, D, x, E, as, at, F, au, k, G, y int32
	var av, l, aw, ax, ay, n, H, I, o, J, z, A, K, az, p, L int32
	var e, N, q, B, O, aA, P, Q, g, aB, f, aC, R, S, T, aD int32
	var aE, aF, r, U, V, W, aG, X, Y, Z, aa, c, ab, ac, aH, h int32
	var aI, aJ, aK, aL, aM, s, ad, ae, i, af, ag, ah, ai, aj, ak, d int32
	var t, al, am, u, an, ao, j int32
	var aN, ap int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 90971
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = f + 6181
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 1 {
		goto t
	}
	S = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if l2 < 1 {
		goto v
	}
	T = f + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	W = m.G1
	Fn2373(m, W+90941, 121, W+2228)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ak
	goto a
h:
	af = m.G1
	Fn2373(m, af+90941, 121, af+2228)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto a
	}
	aj = i
	ak = ai
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	s = Fn2885(m, aI, aH+1368, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = s
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = c
		ak = s
		goto l
	}
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	X = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if X != 0 {
		c = X
		goto m
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
d:
	N = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[41])))
	if O < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[41]))) = Q
	g = *(*int32)(unsafe.Add(a, uint32(P+905908+Q<<2)+3496))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	aB = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto m
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn2868(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+90971)
	a = m.M
	if at < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		y = F
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[39])))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 90971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122975
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+122397, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[39])))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	R = f + 7131
	goto s
t:
	S = 1
	goto u
v:
	T = f + 122975
	goto w
}
func Fn2889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, C, ar, v, w, D, x, E, as, at, F, au, k, G, y int32
	var av, l, aw, ax, ay, n, H, I, o, J, z, A, K, az, p, L int32
	var e, N, q, B, O, aA, P, Q, g, aB, f, aC, R, S, T, aD int32
	var aE, aF, r, U, V, W, aG, X, Y, Z, aa, c, ab, ac, aH, h int32
	var aI, aJ, aK, aL, aM, s, ad, ae, i, af, ag, ah, ai, aj, ak, d int32
	var t, al, am, u, an, ao, j int32
	var aN, ap int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 115111
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = f + 6181
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 1 {
		goto t
	}
	S = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if l2 < 1 {
		goto v
	}
	T = f + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	W = m.G1
	Fn2373(m, W+115081, 124, W+2228)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ak
	goto a
h:
	af = m.G1
	Fn2373(m, af+115081, 124, af+2228)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto a
	}
	aj = i
	ak = ai
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	s = Fn2885(m, aI, aH+1369, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = s
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = c
		ak = s
		goto l
	}
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	X = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if X != 0 {
		c = X
		goto m
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
d:
	N = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[47])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[48])))
	if O < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[48]))) = Q
	g = *(*int32)(unsafe.Add(a, uint32(P+905908+Q<<2)+3532))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	aB = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto m
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn2868(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+115111)
	a = m.M
	if at < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		y = F
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[39])))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 115111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122975
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+122397, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[39])))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	R = f + 7131
	goto s
t:
	S = 1
	goto u
v:
	T = f + 122975
	goto w
}
func Fn2911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, A, ar, t, u, B, v, C, as, at, D, au, E, av, F int32
	var w, aw, k, ax, ay, az, l, G, H, n, I, x, y, J, aA, K int32
	var aB, L, e, N, o, z, O, aC, P, Q, g, aD, f, aE, R, S int32
	var T, aF, aG, aH, p, U, V, W, aI, X, Y, Z, aa, c, ab, ac int32
	var aJ, h, aK, aL, aM, aN, aO, q, ad, ae, i, af, ag, ah, ai, aj int32
	var ak, d, r, al, am, s, an, ao, j int32
	var aP, ap int64
	_, _, _, _ = az, aD, aE, aH
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 71449
	aE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = f + 6181
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 1 {
		goto t
	}
	S = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if l2 < 1 {
		goto v
	}
	T = f + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, f+122397, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	W = m.G1
	Fn2373(m, W+71419, 161, W+2228)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ak
	goto a
h:
	af = m.G1
	Fn2373(m, af+71419, 161, af+2228)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto a
	}
	aj = i
	ak = ai
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
y:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	q = Fn2885(m, aK, aJ+1380, aL, c, aM, aN, aO)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = q
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = c
		ak = q
		goto l
	}
	d = q
	goto a
n:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		c = X
		goto m
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
d:
	N = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[52])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[53])))
	if O < 1 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aC != 16 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[53]))) = Q
	g = *(*int32)(unsafe.Add(a, uint32(P+905908+Q<<2)+3928))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	aD = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto m
i:
	switch l2 + -1 {
	case 0:
		x = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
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
j:
	as = m.G1
	at = Fn2868(m, l3, l1+l2<<2, b+56, b+72, l2, t, as+71449)
	a = m.M
	if at < 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		w = D
		goto A
	}
	au = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < E {
		goto B
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = E + 1
B:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	w = F
A:
	if l2 != 0 {
		e = w
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		e = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 71449
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122975
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, k+122397, b+32)
	a = m.M
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto j
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if x != 0 {
		e = x
		goto d
	}
	aA = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < K {
		goto F
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = K + 1
F:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	e = L
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = n
	goto o
r:
	R = f + 7131
	goto s
t:
	S = 1
	goto u
v:
	T = f + 122975
	goto w
}
func Fn3053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, B, ar, u, v, C, w, D, as, at, E, au, F, av, G int32
	var x, aw, k, ax, ay, az, l, H, I, n, J, y, z, K, aA, L int32
	var aB, N, f, O, o, A, P, aC, Q, R, e, aD, g, aE, S, T int32
	var U, aF, aG, aH, p, V, W, X, aI, Y, Z, aa, ab, c, ac, ad int32
	var aJ, h, aK, aL, aM, aN, aO, q, ae, af, i, ag, ah, ai, aj, ak int32
	var al, d, r, am, an, s, ao, ap, j int32
	var aP, t int64
	_, _, _, _ = az, aD, aE, aH
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 67671
	aE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 6181
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto v
	}
	U = g + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, g+122397, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	X = m.G1
	Fn2373(m, X+67646, 892, X+2228)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		j = d
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		j = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
h:
	ag = m.G1
	Fn2373(m, ag+67646, 892, ag+2228)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		d = 0
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto a
	}
	ak = i
	al = aj
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
y:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	q = Fn2885(m, aK, aJ+1429, aL, c, aM, aN, aO)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = q
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = c
		al = q
		goto l
	}
	d = q
	goto a
n:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Y = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		i = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	i = ab
	goto h
d:
	O = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[59])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[60])))
	if P < 1 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aC != 32 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[60]))) = R
	e = *(*int32)(unsafe.Add(a, uint32(Q+905908+R<<2)+uint32(_consts[64])))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	aD = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn2868(m, l3, l1+l2<<2, b+56, b+72, l2, u, as+67671)
	a = m.M
	if at < 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		x = E
		goto A
	}
	au = m.G30
	F = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < F {
		goto B
	}
	av = m.G30
	*(*int32)(unsafe.Add(a, uint32(av))) = F + 1
B:
	G = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	x = G
A:
	if l2 != 0 {
		f = x
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 67671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122975
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, k+122397, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aA = m.G30
	L = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < L {
		goto F
	}
	aB = m.G30
	*(*int32)(unsafe.Add(a, uint32(aB))) = L + 1
F:
	N = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	f = N
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = n
	goto o
r:
	S = g + 7131
	goto s
t:
	T = 1
	goto u
v:
	U = g + 122975
	goto w
}
func Fn3068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, B, ar, t, u, C, v, D, as, at, E, au, F, av, G int32
	var w, aw, k, ax, ay, az, l, H, I, n, J, x, y, K, aA, L int32
	var aB, N, f, O, o, z, P, aC, Q, R, e, aD, g, aE, S, T int32
	var U, aF, aG, aH, p, V, W, X, aI, Y, Z, aa, ab, c, ac, ad int32
	var aJ, h, aK, aL, aM, aN, aO, q, ae, af, i, ag, ah, ai, aj, ak int32
	var al, d, r, am, an, s, ao, ap, j int32
	var aP, A int64
	_, _, _, _ = az, aD, aE, aH
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 57930
	aE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 6181
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto v
	}
	U = g + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, g+122397, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	X = m.G1
	Fn2373(m, X+57905, 969, X+2228)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		j = d
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		j = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
h:
	ag = m.G1
	Fn2373(m, ag+57905, 969, ag+2228)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		d = 0
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto a
	}
	ak = i
	al = aj
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
y:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	q = Fn2885(m, aK, aJ+1435, aL, c, aM, aN, aO)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = q
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = c
		al = q
		goto l
	}
	d = q
	goto a
n:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Y = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		i = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	i = ab
	goto h
d:
	O = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[67])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[68])))
	if P < 1 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aC != 28 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[68]))) = R
	e = *(*int32)(unsafe.Add(a, uint32(Q+905908+R<<2)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	aD = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto m
i:
	switch l2 + -1 {
	case 0:
		x = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn2868(m, l3, l1+l2<<2, b+56, b+72, l2, t, as+57930)
	a = m.M
	if at < 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		w = E
		goto A
	}
	au = m.G30
	F = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < F {
		goto B
	}
	av = m.G30
	*(*int32)(unsafe.Add(a, uint32(av))) = F + 1
B:
	G = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	w = G
A:
	if l2 != 0 {
		f = w
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		f = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57930
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122975
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, k+122397, b+32)
	a = m.M
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto j
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if x != 0 {
		f = x
		goto d
	}
	aA = m.G30
	L = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < L {
		goto F
	}
	aB = m.G30
	*(*int32)(unsafe.Add(a, uint32(aB))) = L + 1
F:
	N = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	f = N
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = n
	goto o
r:
	S = g + 7131
	goto s
t:
	T = 1
	goto u
v:
	U = g + 122975
	goto w
}
func Fn3945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, av, b, H, aw, ax, ay, I, J, K, L, q, g, N, az, aA int32
	var u, O, P, aB, k, Q, c, l, v, aC, aD, aE, n, R, aF, o int32
	var S, T, w, U, V, j, aG, aH, aI, aJ, aK, x, W, aL, y, z int32
	var X, aM, Y, Z, aN, A, aO, B, aa, aP, C, aQ, aR, D, ab, ac int32
	var E, ad, aS, r, p, F, ae, af, e, aT, aU, ag, s, ah, G, ai int32
	var aj, ak, aV, aW, d, h, al, am, an, ao, ap, aq, aX, aY, aZ, ar int32
	var as, at, au, f, i int32
	_ = aZ
	t = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G28
	ax = m.G9
	ay = m.G1
	I = base.B2i32(H != ax) & base.B2i32(H != aw)
	if I != 0 {
		goto q
	}
	J = m.Env.PyDict_Size(m, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K <= 1073741823 {
		goto r
	}
	c = l1
	l = J
c:
	j = 0
f:
	if I != 0 {
		goto s
	}
	aG = m.Env.PyDict_Size(m, c)
	a = m.M
	if l == aG {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+50280)
	a = m.M
	r = j
	p = -1
g:
	if p < 0 {
		f = c
		goto a
	}
	if p != 0 {
		d = r
		goto h
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		i = F
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		i = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = F
b:
	m.G0 = b + 48
	return i
a:
	Fn3789(m, f)
	a = m.M
	i = -1
	goto b
j:
	v = 0
	aC = m.G4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_ExceptionMatches(m, aD)
	a = m.M
	if aE == v {
		f = v
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if n == 0 {
		f = v
		goto a
	}
	R = 0
	aF = m.G9
	o = m.Env.PyObject_Call(m, aF, n, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		f = R
		goto a
	}
	w = Fn3944(m, l0, o)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		i = w
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = w
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[73])))
	if L == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	q = 0
	g = m.Env.PyObject_VectorcallMethod(m, L, b+44, int32(-2147483647), q)
	a = m.M
	if g == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = m.G21
	if N != az {
		goto v
	}
	c = g
	l = q
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
	c = l1
	l = J
	goto c
d:
	Q = 0
	if k == Q {
		goto j
	}
	c = k
	l = Q
	goto c
u:
	aB = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	k = aB
	goto d
v:
	aA = m.G20
	if N == aA {
		c = g
		l = q
		goto c
	}
	u = m.Env.PyObject_GetIter(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		k = u
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		k = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = u
	goto d
l:
	if al != 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 49821
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+122880, b+16)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		f = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = c
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = m.Env.PyDict_SetDefaultRef(m, l0, d, h, int32(0))
	a = m.M
	if al != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = d
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&4 == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag != 2 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
A:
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	d = s
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G21
	if Z != aN {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(c+16+A<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa < 1073741824 {
		ac = aa
		E = B
		goto p
	}
	e = B
	goto e
t:
	aK = m.Env.PyDict_Next(m, c, b+28, b+44, b+40)
	a = m.M
	if aK == 0 {
		r = j
		p = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		y = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aL
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		Y = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = aM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	r = y
	p = 1
	goto g
E:
	ad = m.Env.PyIter_Next(m, c)
	a = m.M
	if ad != 0 {
		e = ad
		goto e
	}
	aS = Fn3946(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G20
	if Z != aP {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aR+C<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= ab {
		e = D
		goto e
	}
	ac = ab
	E = D
	goto p
x:
	aV = Fn3948(m, e, b+36, b+32)
	a = m.M
	if aV != 0 {
		f = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = aW
	goto h
y:
	if ag < 0 {
		f = c
		goto a
	}
	Fn3947(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
func Fn4709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, E, ar, v, w, F, x, G, as, at, H, au, k, I, y int32
	var av, l, aw, ax, ay, n, J, K, o, L, z, A, N, az, p, O int32
	var e, P, q, B, Q, aA, R, S, g, aB, f, aC, T, U, V, aD int32
	var aE, aF, r, W, X, Y, aG, Z, aa, ab, ac, c, ad, ae, aH, h int32
	var aI, aJ, aK, aL, aM, s, af, ag, C, ah, i, ai, D, aj, ak, d int32
	var t, al, am, u, an, ao, j int32
	var aN, ap int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 90971
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = f + 6181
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
	V = f + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	Y = m.G1
	Fn4407(m, Y+90893, 343, Y+2539)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
h:
	ai = m.G1
	Fn4407(m, ai+90893, 343, ai+2539)
	a = m.M
	D = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		d = D
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		d = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = D
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	s = Fn4676(m, aI, aH+2766, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = C
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		d = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Z = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto l
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[77])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	if Q < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[78]))) = S
	g = *(*int32)(unsafe.Add(a, uint32(R+921012+S<<2)+1868))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	aB = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto l
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn4667(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+90971)
	a = m.M
	if at < 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		y = H
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[76])))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 90971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122975
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+122397, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[76])))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	T = f + 7131
	goto s
t:
	U = 1
	goto u
v:
	V = f + 122975
	goto w
}
func Fn4711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, E, ar, v, w, F, x, G, as, at, H, au, k, I, y int32
	var av, l, aw, ax, ay, n, J, K, o, L, z, A, N, az, p, O int32
	var e, P, q, B, Q, aA, R, S, g, aB, f, aC, T, U, V, aD int32
	var aE, aF, r, W, X, Y, aG, Z, aa, ab, ac, c, ad, ae, aH, h int32
	var aI, aJ, aK, aL, aM, s, af, ag, C, ah, i, ai, D, aj, ak, d int32
	var t, al, am, u, an, ao, j int32
	var aN, ap int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 115111
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = f + 6181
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
	V = f + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	Y = m.G1
	Fn4407(m, Y+115032, 350, Y+2539)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
h:
	ai = m.G1
	Fn4407(m, ai+115032, 350, ai+2539)
	a = m.M
	D = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		d = D
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		d = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = D
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	s = Fn4676(m, aI, aH+2767, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = C
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		d = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Z = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto l
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[84])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	if Q < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[85]))) = S
	g = *(*int32)(unsafe.Add(a, uint32(R+921012+S<<2)+1904))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	aB = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto l
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn4667(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+115111)
	a = m.M
	if at < 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		y = H
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[76])))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 115111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122975
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+122397, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[76])))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	T = f + 7131
	goto s
t:
	U = 1
	goto u
v:
	V = f + 122975
	goto w
}
func Fn4725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, C, ar, t, u, D, v, E, as, at, F, au, G, av, H int32
	var w, aw, k, ax, ay, az, l, I, J, n, K, x, y, L, aA, N int32
	var aB, O, e, P, o, z, Q, aC, R, S, g, aD, f, aE, T, U int32
	var V, aF, aG, aH, p, W, X, Y, aI, Z, aa, ab, ac, c, ad, ae int32
	var aJ, h, aK, aL, aM, aN, aO, q, af, ag, A, ah, i, ai, B, aj int32
	var ak, d, r, al, am, s, an, ao, j int32
	var aP, ap int64
	_, _, _, _ = az, aD, aE, aH
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 71449
	aE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = f + 6181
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
	V = f + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, f+122397, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	Y = m.G1
	Fn4407(m, Y+71367, 399, Y+2539)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto c
h:
	ai = m.G1
	Fn4407(m, ai+71367, 399, ai+2539)
	a = m.M
	B = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		d = B
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		d = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = B
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
y:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	q = Fn4676(m, aK, aJ+2774, aL, c, aM, aN, aO)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = A
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		d = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
	d = q
	goto a
n:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Z = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto l
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[89])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[90])))
	if Q < 1 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aC != 16 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[90]))) = S
	g = *(*int32)(unsafe.Add(a, uint32(R+921012+S<<2)+2156))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	aD = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto l
i:
	switch l2 + -1 {
	case 0:
		x = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn4667(m, l3, l1+l2<<2, b+56, b+72, l2, t, as+71449)
	a = m.M
	if at < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		w = F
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	w = H
A:
	if l2 != 0 {
		e = w
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		e = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 71449
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122975
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, k+122397, b+32)
	a = m.M
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto j
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if x != 0 {
		e = x
		goto d
	}
	aA = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < N {
		goto F
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = N + 1
F:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	e = O
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = n
	goto o
r:
	T = f + 7131
	goto s
t:
	U = 1
	goto u
v:
	V = f + 122975
	goto w
}
func Fn5919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, C, ar, v, w, D, x, E, as, at, F, au, k, G, y int32
	var av, l, aw, ax, ay, n, H, I, o, J, z, A, K, az, p, L int32
	var e, N, q, B, O, aA, P, Q, g, aB, f, aC, R, S, T, aD int32
	var aE, aF, r, U, V, W, aG, X, Y, Z, aa, c, ab, ac, aH, h int32
	var aI, aJ, aK, aL, aM, s, ad, ae, i, af, ag, ah, ai, aj, ak, d int32
	var t, al, am, u, an, ao, j int32
	var aN, ap int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 68878
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = f + 6181
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 1 {
		goto t
	}
	S = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if l2 < 1 {
		goto v
	}
	T = f + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	W = m.G1
	Fn5753(m, W+68757, 137, W+1378)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ak
	goto a
h:
	af = m.G1
	Fn5753(m, af+68757, 137, af+1378)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto a
	}
	aj = i
	ak = ai
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	s = Fn5905(m, aI, aH+3643, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = s
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = c
		ak = s
		goto l
	}
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	X = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if X != 0 {
		c = X
		goto m
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
d:
	N = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[97])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[98])))
	if O < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[98]))) = Q
	g = *(*int32)(unsafe.Add(a, uint32(P+930052+Q<<2)+960))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	aB = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto m
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn5898(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+68878)
	a = m.M
	if at < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		y = F
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[96])))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122975
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+122397, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[96])))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	R = f + 7131
	goto s
t:
	S = 1
	goto u
v:
	T = f + 122975
	goto w
}
func Fn6418(m *base.Module, l0 int32) {
	a := m.M
	var ar, as, at, au, av, aw, ax, b, y, z, c, A, B, d, C, D int32
	var e, E, F, f, G, H, g, I, J, h, K, L, i, N, O, j int32
	var P, Q, k, R, S, l, T, U, n, V, W, o, X, Y, p, Z int32
	var aa, q, ab, ac, r, ad, ae, s, af, ag, t, ah, ai, u, aj, ak int32
	var v, al, am, w, an, ao, ay, ap, x, az, aq, aA int32
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+196))
	if as == 0 {
		goto a
	}
	at = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if at != 0 {
		goto a
	}
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+24))
	if aw != au+3977 {
		goto a
	}
	ax = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ax != 0 {
		goto w
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	ay = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[104])))
	if 7 < x {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if az != 92 {
		goto x
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[104]))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(aq+933348+x<<2+2040))) = l0
	return
w:
	return
x:
	aA = *(*int32)(unsafe.Add(a, uint32(ap)+160))
	m.T0[aA].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto w
}
func Fn6549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, av, b, H, aw, ax, ay, I, J, K, L, q, g, N, az, aA int32
	var u, O, P, aB, k, Q, c, l, v, aC, aD, aE, n, R, aF, o int32
	var S, T, w, U, V, j, aG, aH, aI, aJ, aK, x, W, aL, y, z int32
	var X, aM, Y, Z, aN, A, aO, B, aa, aP, C, aQ, aR, D, ab, ac int32
	var E, ad, aS, r, p, F, ae, af, e, aT, aU, ag, s, ah, G, ai int32
	var aj, ak, aV, aW, d, h, al, am, an, ao, ap, aq, aX, aY, aZ, ar int32
	var as, at, au, f, i int32
	_ = aZ
	t = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G28
	ax = m.G9
	ay = m.G1
	I = base.B2i32(H != ax) & base.B2i32(H != aw)
	if I != 0 {
		goto q
	}
	J = m.Env.PyDict_Size(m, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K <= 1073741823 {
		goto r
	}
	c = l1
	l = J
c:
	j = 0
f:
	if I != 0 {
		goto s
	}
	aG = m.Env.PyDict_Size(m, c)
	a = m.M
	if l == aG {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+50280)
	a = m.M
	r = j
	p = -1
g:
	if p < 0 {
		f = c
		goto a
	}
	if p != 0 {
		d = r
		goto h
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		i = F
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		i = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = F
b:
	m.G0 = b + 48
	return i
a:
	Fn6288(m, f)
	a = m.M
	i = -1
	goto b
j:
	v = 0
	aC = m.G4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_ExceptionMatches(m, aD)
	a = m.M
	if aE == v {
		f = v
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if n == 0 {
		f = v
		goto a
	}
	R = 0
	aF = m.G9
	o = m.Env.PyObject_Call(m, aF, n, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		f = R
		goto a
	}
	w = Fn6548(m, l0, o)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		i = w
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = w
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[105])))
	if L == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	q = 0
	g = m.Env.PyObject_VectorcallMethod(m, L, b+44, int32(-2147483647), q)
	a = m.M
	if g == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = m.G21
	if N != az {
		goto v
	}
	c = g
	l = q
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
	c = l1
	l = J
	goto c
d:
	Q = 0
	if k == Q {
		goto j
	}
	c = k
	l = Q
	goto c
u:
	aB = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	k = aB
	goto d
v:
	aA = m.G20
	if N == aA {
		c = g
		l = q
		goto c
	}
	u = m.Env.PyObject_GetIter(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		k = u
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		k = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = u
	goto d
l:
	if al != 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 49821
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+122880, b+16)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		f = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = c
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = m.Env.PyDict_SetDefaultRef(m, l0, d, h, int32(0))
	a = m.M
	if al != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = d
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&4 == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag != 2 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
A:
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	d = s
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G21
	if Z != aN {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(c+16+A<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa < 1073741824 {
		ac = aa
		E = B
		goto p
	}
	e = B
	goto e
t:
	aK = m.Env.PyDict_Next(m, c, b+28, b+44, b+40)
	a = m.M
	if aK == 0 {
		r = j
		p = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		y = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aL
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		Y = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = aM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	r = y
	p = 1
	goto g
E:
	ad = m.Env.PyIter_Next(m, c)
	a = m.M
	if ad != 0 {
		e = ad
		goto e
	}
	aS = Fn6553(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G20
	if Z != aP {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aR+C<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= ab {
		e = D
		goto e
	}
	ac = ab
	E = D
	goto p
x:
	aV = Fn6555(m, e, b+36, b+32)
	a = m.M
	if aV != 0 {
		f = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = aW
	goto h
y:
	if ag < 0 {
		f = c
		goto a
	}
	Fn6554(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
func Fn6730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, av, b, c, w, x, d, y, z, aw, u, v, A, B, C, ax int32
	var ay, e, D, E, F, G, H, I, J, K, o, L, j, N, p, O int32
	var az, P, Q, k, aA, q, aB, aC, aD, R, S, aE, T, U, V, W int32
	var f, X, Y, Z, aF, l, aG, aH, aI, aJ, aK, r, aa, ab, n, ac int32
	var ad, ae, af, ag, ah, h, s, ai, aj, ak, al, am, an, ao, t, aL int32
	var aM, aN, ap, aq, ar, as, at, i int32
	var aO, au int64
	_, _, _ = aA, aD, aN
	g = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == g {
		i = g
		goto b
	}
	w = 1
	if w < l2 {
		goto o
	}
	x = w
p:
	d = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if d != 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		i = g
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		ao = g
		goto g
	}
	i = g
b:
	m.G0 = b + 80
	return i
a:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	at = m.G1
	Fn6585(m, at+110862, 92, at+1461)
	a = m.M
	i = g
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+122397, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = ao
	goto b
q:
	aw = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto k
	}
	if l2 == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
r:
	B = 1
	if l2 < B {
		goto t
	}
	C = B
u:
	ax = m.G1
	ay = Fn6721(m, l3, l1+l2<<2, b+64, c, b+76, C, u, ax+111019, 1)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay < 0 {
		goto v
	}
	if 0 < l2 {
		j = e
		goto d
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto w
	}
	E = l2
	F = D
x:
	if e == 0 {
		goto j
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto x
	}
	I = G
w:
	if uint32(l2+6) < 7 {
		j = e
		goto d
	}
	J = I + -1
y:
	if e == 0 {
		goto j
	}
	K = J + 8
	if K != 0 {
		J = K
		goto y
	}
	j = e
d:
	N = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[107])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[108])))
	if O < 1 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if az != 20 {
		goto l
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[108]))) = Q
	k = *(*int32)(unsafe.Add(a, uint32(P+935620+Q<<2)+1152))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	au = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(k))) = au
	aA = m.Env.PyObject_Init(m, k, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	f = k
z:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
C:
	aF = m.G2
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	r = Fn6732(m, aG, aF+4155, aH, f, aI, aJ, aK)
	a = m.M
	if r == 0 {
		n = f
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		h = r
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab == 0 {
		ag = f
		ah = r
		goto m
	}
	h = r
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
		i = h
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		i = h
		goto b
	}
	ao = h
	goto g
o:
	x = l2
	goto p
m:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	h = ah
	goto c
e:
	ac = m.G1
	Fn6585(m, ac+110862, 92, ac+1461)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		h = 0
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	af = 0
	if ae != 0 {
		h = af
		goto c
	}
	ag = n
	ah = af
	goto m
l:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+152))
	T = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if T != 0 {
		f = T
		goto z
	}
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		n = U
		goto e
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	n = W
	goto e
v:
	if e == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122975
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+122397, b)
	a = m.M
	goto a
k:
	if l2 < 1 {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	j = o
	goto d
t:
	C = l2
	goto u
}
func Fn6743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, au, b, c, w, x, d, y, z, av, u, v, A, B, C, aw int32
	var ax, e, D, E, F, G, H, I, J, K, n, L, j, N, o, O int32
	var ay, P, Q, p, az, q, aA, aB, aC, R, S, aD, T, U, V, W int32
	var f, X, Y, Z, aE, k, aF, aG, aH, aI, aJ, r, aa, ab, l, ac int32
	var ad, ae, af, ag, ah, h, s, ai, aj, ak, al, am, an, ao, t, aK int32
	var aL, aM, ap, aq, ar, as, at, i int32
	var aN int64
	_, _, _ = az, aC, aM
	g = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == g {
		i = g
		goto b
	}
	w = 1
	if w < l2 {
		goto o
	}
	x = w
p:
	d = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if d != 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		i = g
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		ao = g
		goto g
	}
	i = g
b:
	m.G0 = b + 80
	return i
a:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	at = m.G1
	Fn6585(m, at+110774, 137, at+1461)
	a = m.M
	i = g
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, t+122397, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = ao
	goto b
q:
	av = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto k
	}
	if l2 == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
r:
	B = 1
	if l2 < B {
		goto t
	}
	C = B
u:
	aw = m.G1
	ax = Fn6721(m, l3, l1+l2<<2, b+64, c, b+76, C, u, aw+111019, 1)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax < 0 {
		goto v
	}
	if 0 < l2 {
		j = e
		goto d
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto w
	}
	E = l2
	F = D
x:
	if e == 0 {
		goto j
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto x
	}
	I = G
w:
	if uint32(l2+6) < 7 {
		j = e
		goto d
	}
	J = I + -1
y:
	if e == 0 {
		goto j
	}
	K = J + 8
	if K != 0 {
		J = K
		goto y
	}
	j = e
d:
	N = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	if O < 1 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ay != 84 {
		goto l
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[115]))) = Q
	p = *(*int32)(unsafe.Add(a, uint32(P+935620+Q<<2)+1188))
	base.MemoryFill(m, p, int32(0), int32(84))
	az = m.Env.PyObject_Init(m, p, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	f = p
z:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = j
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
C:
	aE = m.G2
	k = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	r = Fn6732(m, aF, aE+4156, aG, f, aH, aI, aJ)
	a = m.M
	if r == 0 {
		l = f
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		h = r
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab == 0 {
		ag = f
		ah = r
		goto m
	}
	h = r
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
		i = h
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		i = h
		goto b
	}
	ao = h
	goto g
o:
	x = l2
	goto p
m:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	h = ah
	goto c
e:
	ac = m.G1
	Fn6585(m, ac+110774, 137, ac+1461)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		h = 0
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	af = 0
	if ae != 0 {
		h = af
		goto c
	}
	ag = l
	ah = af
	goto m
l:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+152))
	T = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if T != 0 {
		f = T
		goto z
	}
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		l = U
		goto e
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	l = W
	goto e
v:
	if e == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122975
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+122397, b)
	a = m.M
	goto a
k:
	if l2 < 1 {
		goto D
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	j = n
	goto d
t:
	C = l2
	goto u
}
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, B, as, t, u, C, v, D, at, au, E, av, F, aw, G int32
	var w, ax, k, ay, az, aA, l, H, I, n, J, x, y, K, aB, L int32
	var aC, N, f, O, o, z, P, aD, Q, R, c, aE, g, aF, S, T int32
	var U, aG, aH, aI, p, V, W, X, aJ, Y, Z, aa, ab, d, ac, ad int32
	var aK, A, aL, ae, aM, q, af, ag, h, ah, ai, aj, ak, al, am, e int32
	var r, an, ao, s, ap, aq, i int32
	var aN, j int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aN = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 24164
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 6181
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto v
	}
	U = g + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+122397, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	X = m.G1
	Fn6832(m, X+24148, 490, X+1435)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		i = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		i = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = am
	goto a
h:
	ah = m.G1
	Fn6832(m, ah+24148, 490, ah+1435)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		e = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	ak = 0
	if aj != 0 {
		e = ak
		goto a
	}
	al = h
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
y:
	aK = m.G2
	A = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
	ae = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[123])))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124])))
	q = Fn7111(m, aK+4341, aL, d, ae, ae, aM)
	a = m.M
	if q == 0 {
		h = d
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = q
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		al = d
		am = q
		goto l
	}
	e = q
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Y = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Y != 0 {
		d = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		h = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	h = ab
	goto h
d:
	O = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[120])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[121])))
	if P < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aD != 40 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[121]))) = R
	c = *(*int32)(unsafe.Add(a, uint32(Q+937076+R<<2)+2172))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	aE = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		x = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	at = m.G1
	au = Fn7084(m, l3, l1+l2<<2, b+56, b+72, l2, t, at+24164)
	a = m.M
	if au < 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		w = E
		goto A
	}
	av = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < F {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = F + 1
B:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	w = G
A:
	if l2 != 0 {
		f = w
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 24164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122975
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, k+122397, b+32)
	a = m.M
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto j
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if x != 0 {
		f = x
		goto d
	}
	aB = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < L {
		goto F
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = L + 1
F:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	f = N
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = n
	goto o
r:
	S = g + 7131
	goto s
t:
	T = 1
	goto u
v:
	U = g + 122975
	goto w
}
func Fn7335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ar, b, C, D, u, v, E, w, F, x, G, as, at, H, h int32
	var I, i, au, y, av, j, J, z, A, K, B, L, k, N, f, aw int32
	var O, P, ax, ay, az, c, aA, Q, R, d, aB, S, aC, aD, T, U int32
	var aE, V, aF, W, aG, aH, X, Y, Z, aa, ab, ac, e, l, ad, ae int32
	var n, af, ag, o, ah, ai, aj, p, aI, aJ, aK, q, ak, al, r, am int32
	var an, s, ao, ap, aq, g int32
	var aL, aM int64
	_, _, _ = aw, az, aK
	t = 0
	ar = m.G0
	b = ar - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == t {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 30144
	aw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	O = f + 6181
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l2 < 2 {
		goto t
	}
	P = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, f+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	aq = m.G1
	Fn7208(m, aq+100582, 145, aq+2326)
	a = m.M
	g = 0
c:
	m.G0 = b + 96
	return g
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30144
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+122397, b+32)
	a = m.M
	goto d
a:
	aA = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[127])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	if S == 0 {
		goto v
	}
	aC = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, Q, R)
	a = m.M
	T = aC
w:
	U = 0
	if U <= T {
		goto x
	}
	ab = 148
y:
	ac = m.G1
	Fn7208(m, ac+100582, ab, ac+2326)
	a = m.M
	e = U
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		g = e
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		g = e
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = e
	goto c
i:
	switch l2 + -2 {
	case 0:
		z = t
		goto o
	case 1:
		goto z
	default:
		goto q
	}
j:
	as = m.G1
	at = Fn7328(m, l3, l1+l2<<2, b+64, b+80, l2, u, as+102489)
	a = m.M
	if at < 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		i = H
		goto A
	}
	h = *(*int32)(unsafe.Add(a, uint32(D)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	i = h
A:
	if 1 < uint32(l2) {
		c = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if au == 0 {
		aj = l2
		goto m
	}
	y = l2 + 1
	if y == 2 {
		c = i
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if av == 0 {
		aj = y
		goto m
	}
	c = i
	goto a
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto k
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto l
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if z != 0 {
		c = z
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(D)+8))
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	c = k
	goto a
z:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	z = j
	goto o
r:
	O = f + 7131
	goto s
t:
	P = 2
	goto u
v:
	aD = m.Env.PyObject_SetAttr(m, d, Q, R)
	a = m.M
	T = aD
	goto w
x:
	aE = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[128])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if W == 0 {
		goto J
	}
	aG = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, d, V, c)
	a = m.M
	X = aG
K:
	if 0 <= X {
		goto L
	}
	ab = 149
	goto y
J:
	aH = m.Env.PyObject_SetAttr(m, d, V, c)
	a = m.M
	X = aH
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
func Fn7355(m *base.Module) int32 {
	a := m.M
	var L, b, t, c, l, N, O, P, Q, R, u, f, S, T, U, V int32
	var W, X, Y, v, e, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, w int32
	var d, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, x, n int32
	var aw, ax, ay, az, aA, y, g, aB, aC, aD, aE, aF, aG, z, h, aH int32
	var aI, aJ, aK, aL, aM, A, o, aN, aO, aP, aQ, aR, B, p, aS, aT int32
	var aU, aV, aW, C, i, aX, aY, aZ, a0, a1, a2, D, j, a3, a4, a5 int32
	var a6, a7, a8, E, k, a9, ba, bb, bc, bd, be, F, G, H, r, I int32
	var s, J, K, q int32
	L = m.G0
	b = L - 96
	m.G0 = b
	t = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		q = t
		goto b
	}
	l = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	u = Fn7376(m, b+44, b+48, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	v = Fn7376(m, b+40, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	w = Fn7376(m, b+36, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))) = w
	if w == 0 {
		goto a
	}
	d = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	x = Fn7376(m, b+32, b+48, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158]))) = x
	if x == 0 {
		goto a
	}
	n = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160])))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	y = Fn7376(m, b+28, b+48, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	z = Fn7376(m, b+24, b+48, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	A = Fn7376(m, b+20, b+48, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172]))) = A
	if A == 0 {
		goto a
	}
	o = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	B = Fn7376(m, b+16, b+48, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176]))) = B
	if B == 0 {
		goto a
	}
	p = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131])))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[179])))
	C = Fn7376(m, b+12, b+48, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180]))) = C
	if C == 0 {
		goto a
	}
	i = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	D = Fn7376(m, b+8, b+48, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184]))) = D
	if D == 0 {
		goto a
	}
	j = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	E = Fn7376(m, b+4, b+48, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	F = Fn7376(m, b, b+48, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192]))) = F
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		q = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	r = 0
	if H == r {
		K = r
		goto c
	}
	q = r
b:
	m.G0 = b + 96
	return q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = K
	goto b
a:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		q = t
		goto b
	}
	s = -1
	J = I + s
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		q = s
		goto b
	}
	K = s
	goto c
}
func Fn7509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, C, ar, v, w, D, x, E, as, at, F, au, k, G, y int32
	var av, l, aw, ax, ay, n, H, I, o, J, z, A, K, az, p, L int32
	var e, N, q, B, O, aA, P, Q, f, aB, g, aC, R, S, T, aD int32
	var aE, aF, r, U, V, W, aG, X, Y, Z, aa, c, ab, ac, aH, h int32
	var aI, aJ, aK, aL, aM, s, ad, ae, i, af, ag, ah, ai, aj, ak, d int32
	var t, al, am, u, an, ao, j int32
	var aN, ap int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 68878
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = g + 6181
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 1 {
		goto t
	}
	S = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if l2 < 1 {
		goto v
	}
	T = g + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, g+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	W = m.G1
	Fn7375(m, W+68700, 67, W+2571)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ak
	goto a
h:
	af = m.G1
	Fn7375(m, af+68700, 67, af+2571)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto a
	}
	aj = i
	ak = ai
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	s = Fn7497(m, aI, aH+4650, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = s
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = c
		ak = s
		goto l
	}
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	X = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if X != 0 {
		c = X
		goto m
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
d:
	N = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[196])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[197])))
	if O < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 20 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[197]))) = Q
	f = *(*int32)(unsafe.Add(a, uint32(P+941220+Q<<2)+840))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	aB = m.Env.PyObject_Init(m, f, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto m
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn7495(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+68878)
	a = m.M
	if at < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		y = F
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[195])))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122975
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+122397, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[195])))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	R = g + 7131
	goto s
t:
	S = 1
	goto u
v:
	T = g + 122975
	goto w
}
func Fn7876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, C, ar, v, w, D, x, E, as, at, F, au, k, G, y int32
	var av, l, aw, ax, ay, n, H, I, o, J, z, A, K, az, p, L int32
	var e, N, q, B, O, aA, P, Q, g, aB, f, aC, R, S, T, aD int32
	var aE, aF, r, U, V, W, aG, X, Y, Z, aa, c, ab, ac, aH, h int32
	var aI, aJ, aK, aL, aM, s, ad, ae, i, af, ag, ah, ai, aj, ak, d int32
	var t, al, am, u, an, ao, j int32
	var aN, ap int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 68878
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = f + 6181
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 1 {
		goto t
	}
	S = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if l2 < 1 {
		goto v
	}
	T = f + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	W = m.G1
	Fn7739(m, W+68802, 43, W+2604)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ak
	goto a
h:
	af = m.G1
	Fn7739(m, af+68802, 43, af+2604)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto a
	}
	aj = i
	ak = ai
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	s = Fn7879(m, aI, aH+4869, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = s
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = c
		ak = s
		goto l
	}
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	X = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if X != 0 {
		c = X
		goto m
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
d:
	N = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[204])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[205])))
	if O < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[205]))) = Q
	g = *(*int32)(unsafe.Add(a, uint32(P+943588+Q<<2)+808))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	aB = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto m
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn7877(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+68878)
	a = m.M
	if at < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		y = F
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[203])))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122975
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+122397, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[203])))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	R = f + 7131
	goto s
t:
	S = 1
	goto u
v:
	T = f + 122975
	goto w
}
func Fn7878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, an, b, t, ao, ap, G, aq, ar, as, at, e, au, g, H, av int32
	var u, aw, I, f, ax, ay, az, aA, aB, p, J, K, aC, i, v, L int32
	var w, N, O, P, Q, j, R, x, y, z, aD, aE, A, S, aF, aG int32
	var k, T, aH, aI, l, U, q, V, aJ, W, B, aK, X, aL, aM, d int32
	var C, Y, aN, aO, aP, n, Z, D, aa, ab, ac, ad, ae, af, r, ag int32
	var ah, ai, aQ, aR, s, aS, aT, o, E, aj, ak, c, aU, al, aV, am int32
	var h float64
	F = 0
	an = m.G0
	b = an - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ao {
	case 0:
		goto o
	case 1:
		goto p
	default:
		am = F
	}
q:
	m.G0 = b + 16
	return am
j:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = aV
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7752(m, l0)
	a = m.M
	goto j
a:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aU == 0 {
		goto d
	}
	al = m.G1
	Fn7886(m)
	a = m.M
	Fn7739(m, al+68878, c, al+2604)
	a = m.M
	goto d
c:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	s = 45
	aS = m.G25
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	o = Fn7732(m, aT, b+8, -2147483647)
	a = m.M
	if o == ai {
		c = s
		goto a
	}
	E = 0
	Fn7774(m, o, E, E, E)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		c = s
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = s
	goto a
b:
	aJ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[212])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if X == 0 {
		goto r
	}
	aL = m.T0[X].(func(*base.Module, int32, int32) int32)(m, B, W)
	a = m.M
	d = aL
s:
	C = 47
	if d == 0 {
		c = C
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
t:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	n = m.Env.PyObject_VectorcallMethod(m, aP, b+4, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto g
	}
	D = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		ab = D
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa
u:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if n == 0 {
		c = C
		goto a
	}
	ad = Fn7885(m, l0, n, b+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if ad == 1 {
		goto v
	}
	if ad != 0 {
		c = C
		goto a
	}
	goto d
l:
	if V != 0 {
		goto c
	}
	goto b
e:
	V = int32(uint32(q) >> 31)
	goto l
h:
	if l == 0 {
		goto b
	}
	if i&2 != 0 {
		goto w
	}
	U = l
x:
	q = U
	goto e
y:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = aH - aI
	goto h
p:
	if l2 != 0 {
		goto z
	}
	c = 47
	goto a
o:
	ap = m.G5
	if l2 == ap {
		goto A
	}
	G = 43
	if l2 == 0 {
		c = G
		goto a
	}
	aq = m.G1
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+77816)
	a = m.M
	c = G
	goto a
A:
	at = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[213])))
	au = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if e == au {
		goto m
	}
	if g == e {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = m.G35
	if H != av {
		goto B
	}
	h = *(*float64)(unsafe.Add(a, uint32(g)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(u) {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_lt(h, base.F64_convert_i32_s(aw*(1-u&3))) == 0 {
		goto b
	}
	goto c
f:
	if 0 <= k {
		V = k
		goto l
	}
	c = 44
	goto a
m:
	aF = m.Env.PyObject_RichCompare(m, g, e, int32(0))
	a = m.M
	aG = Fn7884(m, aF)
	a = m.M
	k = aG
	goto f
B:
	aC = m.G36
	if H != aC {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != v {
		goto D
	}
	j = int32(uint32(i) >> 3)
E:
	if j == 0 {
		goto b
	}
	if j == 1 {
		goto y
	}
	R = j<<2 + 8
	x = g + R
	y = j
	z = e + R
F:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aD - aE
	if uint32(y) < 2 {
		l = A
		goto h
	}
	S = -4
	if A == 0 {
		x = x + S
		y = y + -1
		z = z + S
		goto F
	}
	l = A
	goto h
C:
	if uint64(base.I64_reinterpret_f64(h)<<1) < 18437736874454810624 {
		goto G
	}
	if base.F64_lt(h, float64(0)) != 0 {
		goto c
	}
	goto b
G:
	I = u & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto H
	}
	if 1 < uint32(I) {
		goto b
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto c
	}
I:
	f = m.Env.PyObject_RichCompare(m, g, e, int32(0))
	a = m.M
	if f != 0 {
		goto J
	}
	c = 44
	goto a
H:
	if I == 0 {
		goto c
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto I
J:
	ax = m.G31
	if f == ax {
		goto n
	}
	ay = m.G30
	if f == ay {
		goto n
	}
	az = m.G5
	if f != az {
		goto K
	}
n:
	aA = m.G31
	p = base.B2i32(f == aA)
L:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		k = p
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		k = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = p
	goto f
K:
	aB = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	p = aB
	goto L
D:
	L = 3
	w = i & L
	N = v & L
	if !(uint32(w) <= uint32(N)) {
		q = -1
		goto e
	}
	if !(uint32(N) <= uint32(w)) {
		q = 1
		goto e
	}
	O = 3
	P = int32(uint32(i) >> (uint(O) % 32))
	Q = (P - int32(uint32(v)>>(uint(O)%32))) * (1 - w)
	if Q != 0 {
		q = Q
		goto e
	}
	j = P
	goto E
z:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto d
w:
	U = 0 - l
	goto x
r:
	aM = m.Env.PyObject_GetAttr(m, B, W)
	a = m.M
	d = aM
	goto s
v:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
}
func Fn8150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, C, ar, v, w, D, x, E, as, at, F, au, k, G, y int32
	var av, l, aw, ax, ay, n, H, I, o, J, z, A, K, az, p, L int32
	var e, N, q, B, O, aA, P, Q, f, aB, g, aC, R, S, T, aD int32
	var aE, aF, r, U, V, W, aG, X, Y, Z, aa, c, ab, ac, aH, h int32
	var aI, aJ, aK, aL, aM, s, ad, ae, i, af, ag, ah, ai, aj, ak, d int32
	var t, al, am, u, an, ao, j int32
	var aN, ap int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 68878
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = g + 6181
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 1 {
		goto t
	}
	S = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if l2 < 1 {
		goto v
	}
	T = g + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, g+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	W = m.G1
	Fn7957(m, W+68850, 264, W+1407)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ak
	goto a
h:
	af = m.G1
	Fn7957(m, af+68850, 264, af+1407)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto a
	}
	aj = i
	ak = ai
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	s = Fn8128(m, aI, aH+5017, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = s
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = c
		ak = s
		goto l
	}
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	X = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if X != 0 {
		c = X
		goto m
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
d:
	N = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[217])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[218])))
	if O < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 20 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[218]))) = Q
	f = *(*int32)(unsafe.Add(a, uint32(P+944804+Q<<2)+1592))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	aB = m.Env.PyObject_Init(m, f, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto m
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn8126(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+68878)
	a = m.M
	if at < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		y = F
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[216])))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122975
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+122397, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[216])))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	R = g + 7131
	goto s
t:
	S = 1
	goto u
v:
	T = g + 122975
	goto w
}
func Fn8413(m *base.Module, l0 int32) {
	a := m.M
	var ar, as, at, au, av, aw, ax, b, y, z, c, A, B, d, C, D int32
	var e, E, F, f, G, H, g, I, J, h, K, L, i, N, O, j int32
	var P, Q, k, R, S, l, T, U, n, V, W, o, X, Y, p, Z int32
	var aa, q, ab, ac, r, ad, ae, s, af, ag, t, ah, ai, u, aj, ak int32
	var v, al, am, w, an, ao, ay, ap, x, az, aq, aA int32
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+196))
	if as == 0 {
		goto a
	}
	at = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if at != 0 {
		goto a
	}
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+24))
	if aw != au+5229 {
		goto a
	}
	ax = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ax != 0 {
		goto w
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	ay = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[224])))
	if 7 < x {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if az != 92 {
		goto x
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[224]))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(aq+947764+x<<2+988))) = l0
	return
w:
	return
x:
	aA = *(*int32)(unsafe.Add(a, uint32(ap)+160))
	m.T0[aA].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto w
}
func Fn8605(m *base.Module) int32 {
	a := m.M
	var I, b, o, J, p, K, q, L, N, O, P, Q, R, e, S, r int32
	var T, s, U, V, W, X, Y, Z, f, aa, t, ab, u, ac, ad, ae int32
	var af, ag, ah, g, ai, v, aj, w, ak, al, am, an, ao, ap, h, aq int32
	var x, ar, y, as, at, au, av, aw, ax, i, ay, z, az, A, aA, aB int32
	var aC, aD, aE, aF, j, aG, B, aH, C, D, aI, aJ, aK, aL, aM, k int32
	var aN, E, aO, F, aP, aQ, aR, aS, aT, aU, l, aV, G, aW, H, aX int32
	var aY, aZ, a0, a1, a2, d, n, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K, Q, T, Y, ab, ag, aj, ao, ar, aw, az, aE, aH, aM, aO, aT
	_, _ = aW, a1
	I = m.G0
	b = I - 144
	m.G0 = b
	o = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	K = m.Env.PyObject_GetOptionalAttr(m, J, p, b+140)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227]))) = q
		S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
		r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
		T = m.Env.PyObject_GetOptionalAttr(m, S, r, b+140)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if s != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229]))) = s
			aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
			t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
			ab = m.Env.PyObject_GetOptionalAttr(m, aa, t, b+140)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(b)+140))
			if u != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231]))) = u
				ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
				v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
				aj = m.Env.PyObject_GetOptionalAttr(m, ai, v, b+140)
				a = m.M
				w = *(*int32)(unsafe.Add(a, uint32(b)+140))
				if w != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233]))) = w
					aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
					x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
					ar = m.Env.PyObject_GetOptionalAttr(m, aq, x, b+140)
					a = m.M
					y = *(*int32)(unsafe.Add(a, uint32(b)+140))
					if y != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235]))) = y
						ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
						z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236])))
						az = m.Env.PyObject_GetOptionalAttr(m, ay, z, b+140)
						a = m.M
						A = *(*int32)(unsafe.Add(a, uint32(b)+140))
						if A != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237]))) = A
							aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
							B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
							aH = m.Env.PyObject_GetOptionalAttr(m, aG, B, b+140)
							a = m.M
							C = *(*int32)(unsafe.Add(a, uint32(b)+140))
							if C != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[239]))) = C
								aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
								E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
								aO = m.Env.PyObject_GetOptionalAttr(m, aN, E, b+140)
								a = m.M
								F = *(*int32)(unsafe.Add(a, uint32(b)+140))
								if F != 0 {
									l = m.G1
									*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[241]))) = F
									aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[225])))
									G = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
									aW = m.Env.PyObject_GetOptionalAttr(m, aV, G, b+140)
									a = m.M
									H = *(*int32)(unsafe.Add(a, uint32(b)+140))
									if H != 0 {
										d = m.G1
										n = m.G9
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243]))) = n
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244]))) = n
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245]))) = n
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246]))) = H
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247]))) = d + 951004
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248]))) = d + 950848
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249]))) = d + 950648
										c = 0
									} else {
										aX = m.Env.PyErr_Occurred(m)
										a = m.M
										if aX != 0 {
										} else {
											*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
											aY = m.G1
											aZ = m.G15
											a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
											a1 = m.Env.PyErr_Format(m, a0, aY+88525, b+128)
											a = m.M
										}
										a2 = m.G1
										*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[246]))) = 0
										c = -1
									}
								} else {
									aP = m.Env.PyErr_Occurred(m)
									a = m.M
									if aP != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
										aQ = m.G1
										aR = m.G15
										aS = *(*int32)(unsafe.Add(a, uint32(aR)))
										aT = m.Env.PyErr_Format(m, aS, aQ+88525, b+112)
										a = m.M
									}
									aU = m.G1
									*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[241]))) = 0
									c = -1
								}
							} else {
								D = -1
								aI = m.Env.PyErr_Occurred(m)
								a = m.M
								if aI != 0 {
									c = D
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
									aJ = m.G1
									aK = m.G15
									aL = *(*int32)(unsafe.Add(a, uint32(aK)))
									aM = m.Env.PyErr_Format(m, aL, aJ+88525, b+96)
									a = m.M
									c = D
								}
							}
						} else {
							aA = m.Env.PyErr_Occurred(m)
							a = m.M
							if aA != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
								aB = m.G1
								aC = m.G15
								aD = *(*int32)(unsafe.Add(a, uint32(aC)))
								aE = m.Env.PyErr_Format(m, aD, aB+88525, b+80)
								a = m.M
							}
							aF = m.G1
							*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[237]))) = 0
							c = -1
						}
					} else {
						as = m.Env.PyErr_Occurred(m)
						a = m.M
						if as != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
							at = m.G1
							au = m.G15
							av = *(*int32)(unsafe.Add(a, uint32(au)))
							aw = m.Env.PyErr_Format(m, av, at+88525, b+64)
							a = m.M
						}
						ax = m.G1
						*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[235]))) = 0
						c = -1
					}
				} else {
					ak = m.Env.PyErr_Occurred(m)
					a = m.M
					if ak != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
						al = m.G1
						am = m.G15
						an = *(*int32)(unsafe.Add(a, uint32(am)))
						ao = m.Env.PyErr_Format(m, an, al+88525, b+48)
						a = m.M
					}
					ap = m.G1
					*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[233]))) = 0
					c = -1
				}
			} else {
				ac = m.Env.PyErr_Occurred(m)
				a = m.M
				if ac != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
					ad = m.G1
					ae = m.G15
					af = *(*int32)(unsafe.Add(a, uint32(ae)))
					ag = m.Env.PyErr_Format(m, af, ad+88525, b+32)
					a = m.M
				}
				ah = m.G1
				*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[231]))) = 0
				c = -1
			}
		} else {
			U = m.Env.PyErr_Occurred(m)
			a = m.M
			if U != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
				V = m.G1
				W = m.G15
				X = *(*int32)(unsafe.Add(a, uint32(W)))
				Y = m.Env.PyErr_Format(m, X, V+88525, b+16)
				a = m.M
			}
			Z = m.G1
			*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[229]))) = 0
			c = -1
		}
	} else {
		L = m.Env.PyErr_Occurred(m)
		a = m.M
		if L != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			N = m.G1
			O = m.G15
			P = *(*int32)(unsafe.Add(a, uint32(O)))
			Q = m.Env.PyErr_Format(m, P, N+88525, b)
			a = m.M
		}
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[227]))) = 0
		c = -1
	}
	m.G0 = b + 144
	return c
}
func Fn9114(m *base.Module, l0 int32) {
	a := m.M
	var ar, as, at, au, av, aw, ax, b, y, z, c, A, B, d, C, D int32
	var e, E, F, f, G, H, g, I, J, h, K, L, i, N, O, j int32
	var P, Q, k, R, S, l, T, U, n, V, W, o, X, Y, p, Z int32
	var aa, q, ab, ac, r, ad, ae, s, af, ag, t, ah, ai, u, aj, ak int32
	var v, al, am, w, an, ao, ay, ap, x, az, aq, aA int32
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+196))
	if as == 0 {
		goto a
	}
	at = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if at != 0 {
		goto a
	}
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+24))
	if aw != au+5563 {
		goto a
	}
	ax = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ax != 0 {
		goto w
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	ay = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[250])))
	if 7 < x {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if az != 92 {
		goto x
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[250]))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(aq+952004+x<<2)+uint32(_consts[251]))) = l0
	return
w:
	return
x:
	aA = *(*int32)(unsafe.Add(a, uint32(ap)+160))
	m.T0[aA].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto w
}
func Fn9291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ai, b, aj, s, t, x, u, ak, al, h, l, am, an, ao, n int32
	var y, c, ap, z, aq, A, ar, o, as, at, au, B, C, av, k, D int32
	var E, aw, F, G, H, ax, I, ay, J, az, aA, e, i, aB, K, aC int32
	var L, aD, aE, d, p, N, O, P, aF, aG, f, Q, v, R, S, T int32
	var aH, U, aI, V, aJ, aK, W, q, X, Y, Z, aa, ab, ac, ad, g int32
	var ae, j, af, ag, ah, r int32
	var aL int64
	_, _ = ao, au
	w = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	aj = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == w {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 61763
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122975
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+122397, b)
	a = m.M
b:
	ah = m.G1
	Fn8947(m, ah+61629, 247, ah+918)
	a = m.M
	r = 0
e:
	m.G0 = b + 64
	return r
i:
	if k != 0 {
		goto p
	}
	g = 248
a:
	ae = m.G1
	Fn8947(m, ae+61629, g, ae+918)
	a = m.M
	j = 0
c:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		r = j
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		r = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = j
	goto e
q:
	av = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	k = av
	goto i
r:
	if h == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	ap = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[253])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if A == 0 {
		goto q
	}
	ar = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	k = ar
	goto i
g:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		c = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	c = n
	goto d
h:
	u = 0
	ak = m.G1
	al = Fn9245(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ak+61763, u)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < u {
		goto r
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 61763
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122975
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+122397, b+32)
	a = m.M
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
p:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aw = m.G5
	if k == aw {
		goto t
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		j = F
		goto c
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	j = H
	goto c
t:
	ax = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[254])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if J == 0 {
		goto u
	}
	az = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	e = az
v:
	i = 250
	if e == 0 {
		g = i
		goto a
	}
	aB = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[255])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if L == 0 {
		goto w
	}
	aD = m.T0[L].(func(*base.Module, int32, int32) int32)(m, e, K)
	a = m.M
	d = aD
x:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto y
	}
	if 1073741823 < p {
		goto k
	}
	N = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
z:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto f
	}
	v = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		S = v
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto f
	}
	S = R
A:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if f == 0 {
		g = i
		goto a
	}
	aH = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[253])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aI)+76))
	if V == 0 {
		goto B
	}
	aJ = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, f)
	a = m.M
	W = aJ
C:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if W < 0 {
		goto D
	}
	if 1073741823 < q {
		goto l
	}
	X = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		j = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	j = aa
	goto c
u:
	aA = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	e = aA
	goto v
w:
	aE = m.Env.PyObject_GetAttr(m, e, K)
	a = m.M
	d = aE
	goto x
m:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	g = i
	goto a
y:
	if 1073741823 < p {
		g = i
		goto a
	}
	ac = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		g = i
		goto a
	}
	ad = e
	goto m
B:
	aK = m.Env.PyObject_SetAttr(m, c, U, f)
	a = m.M
	W = aK
	goto C
D:
	if 1073741823 < q {
		g = i
		goto a
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab == 0 {
		ad = f
		goto m
	}
	g = i
	goto a
}
func Fn9321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, an, b, ao, v, w, B, x, ap, aq, e, p, ar, as, at, q int32
	var C, r, D, au, y, av, j, E, s, aw, ax, ay, F, G, H, az int32
	var aA, aB, I, c, aC, J, aD, K, aE, aF, d, t, L, aG, aH, h int32
	var f, N, O, P, Q, aI, R, z, aJ, S, g, k, l, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, i, ag, ah, ai, aj, n int32
	var u, ak, al, am, o int32
	var aK int64
	_, _ = at, ay
	A = 0
	an = m.G0
	b = an - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	ao = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == A {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 74652
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122975
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, s+122397, b)
	a = m.M
b:
	am = m.G1
	Fn8947(m, am+74618, 461, am+918)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		o = n
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		o = n
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = n
	goto c
a:
	aj = m.G1
	Fn8947(m, aj+74618, 463, aj+918)
	a = m.M
	n = 0
	goto j
e:
	aC = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[259])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if K == 0 {
		goto r
	}
	aE = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	d = aE
s:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto t
	}
	if 1073741823 < t {
		goto k
	}
	L = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G43
	if aG != aH {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
v:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aI = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[260])))
	if R == 0 {
		goto x
	}
	g = R
	k = h
	l = f
	T = b + 56
	U = 1
y:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
z:
	W = m.Env.PyObject_Vectorcall(m, k, T, U, g)
	a = m.M
	if l == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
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
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if W == 0 {
		goto a
	}
	n = W
	goto j
A:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto B
	}
	az = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, H, aA)
	a = m.M
	if aB == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	I = Fn8967(m, y)
	a = m.M
	if I == 0 {
		goto a
	}
	c = I
	goto e
C:
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	D = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[257])))
	y = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[258])))
	av = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, au, y, av)
	a = m.M
	if j == 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	c = j
	goto e
h:
	if l2 != 1 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	r = q
	goto g
i:
	x = 0
	ap = m.G1
	aq = Fn9245(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, ap+74652, x)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aq < x {
		goto C
	}
	if l2 != 0 {
		r = e
		goto g
	}
	if e != 0 {
		r = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 74652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122975
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+122397, b+32)
	a = m.M
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
r:
	aF = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	d = aF
	goto s
o:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto a
d:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto a
	}
	ai = i
	goto o
F:
	i = d
	goto d
t:
	if 1073741823 < t {
		goto a
	}
	af = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ai = c
		goto o
	}
	goto a
x:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		i = h
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		i = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = h
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aJ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[260])))
	if S == z {
		goto F
	}
	g = S
	k = d
	l = z
	T = b + 60
	U = -2147483648
	goto y
}
func Fn9351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, B, ar, t, u, C, v, D, w, as, at, E, au, F, av int32
	var G, x, aw, j, ax, ay, az, k, H, I, l, J, y, z, K, aA int32
	var L, aB, N, e, O, n, A, P, aC, Q, R, o, aD, f, aE, S int32
	var T, U, aF, aG, aH, p, V, W, X, aI, Y, Z, aa, ab, c, ac int32
	var ad, aJ, g, aK, aL, aM, aN, aO, q, ae, af, h, ag, ah, ai, aj int32
	var ak, al, d, r, am, an, s, ao, ap, i int32
	var aP int64
	_, _, _, _ = az, aD, aE, aH
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 33544
	aE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = f + 6181
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto v
	}
	U = f + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, f+122397, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	X = m.G1
	Fn8947(m, X+33510, 600, X+918)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		i = d
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		i = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
h:
	ag = m.G1
	Fn8947(m, ag+33510, 600, ag+918)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		d = 0
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto a
	}
	ak = h
	al = aj
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
y:
	aJ = m.G2
	g = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[265])))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[266])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	q = Fn9271(m, aK, aJ+5613, aL, c, aM, aN, aO)
	a = m.M
	if q == 0 {
		h = c
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = q
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = c
		al = q
		goto l
	}
	d = q
	goto a
n:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+152))
	Y = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		h = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	h = ab
	goto h
d:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[263])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[264])))
	if P < 1 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aC != 68 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[264]))) = R
	o = *(*int32)(unsafe.Add(a, uint32(Q+952004+R<<2)+uint32(_consts[270])))
	base.MemoryFill(m, o, int32(0), int32(68))
	aD = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	w = 0
	as = m.G1
	at = Fn9245(m, l3, l1+l2<<2, b+56, w, b+72, l2, t, as+33544, w)
	a = m.M
	if at < w {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		x = E
		goto A
	}
	au = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < F {
		goto B
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = F + 1
B:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	x = G
A:
	if l2 != 0 {
		e = x
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		e = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 33544
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122975
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, j+122397, b+32)
	a = m.M
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto j
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		e = y
		goto d
	}
	aA = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < L {
		goto F
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = L + 1
F:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	e = N
	goto d
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = l
	goto o
r:
	S = f + 7131
	goto s
t:
	T = 1
	goto u
v:
	U = f + 122975
	goto w
}
func Fn10572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, s, B, t, C, aj, ak, u, D, v, E int32
	var l, al, am, an, ao, ap, F, w, x, G, aq, H, I, y, e, f int32
	var ar, as, at, au, J, av, K, d, g, aw, L, ax, ay, c, az, aA int32
	var N, n, O, aB, aC, aD, P, o, Q, R, aE, S, T, U, V, W int32
	var X, h, Y, Z, aa, ab, i, p, aF, aG, aH, q, ac, ad, r, ae int32
	var af, ag, j int32
	var aI int64
	_, _ = an, aH
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 5732
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30144
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+122397, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	Fn10459(m, ag+5711, 66, ag+1733)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 5732
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30144
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, p+122397, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[273])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto u
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, K)
	a = m.M
	c = ax
v:
	if c == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G20
	if az != aA {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= n {
		goto k
	}
	if n <= N>>1 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aB+n<<2))) = d
f:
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
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto m
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
m:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
z:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto z
	}
	y = H
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar == 0 {
		i = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if as != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	ao = m.G1
	ap = Fn10565(m, l3, A, b+56, b+72, l2, k, ao+5732)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	aj = m.G1
	ak = Fn10565(m, l3, A, b+56, b+72, l2, k, aj+5732)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if au == 0 {
		goto t
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto A
	}
	goto e
u:
	ay = m.Env.PyObject_GetAttr(m, g, K)
	a = m.M
	c = ay
	goto v
h:
	Fn10436(m, c)
	a = m.M
	S = m.G1
	Fn10459(m, S+5711, 67, S+1733)
	a = m.M
	h = 0
	goto m
k:
	aE = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aE {
		goto f
	}
	goto h
w:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = 0
	o = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), P)
	a = m.M
	if o == P {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
}
func Fn10614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, s, B, t, C, aj, ak, u, D, v, E int32
	var l, al, am, an, ao, ap, F, w, x, G, aq, H, I, y, e, f int32
	var ar, as, at, au, J, av, K, d, g, aw, L, ax, ay, c, az, aA int32
	var N, n, O, aB, aC, aD, P, o, Q, R, aE, S, T, U, V, W int32
	var X, h, Y, Z, aa, ab, i, p, aF, aG, aH, q, ac, ad, r, ae int32
	var af, ag, j int32
	var aI int64
	_, _ = an, aH
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 5732
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30144
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+122397, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	Fn10459(m, ag+5681, 305, ag+1733)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 5732
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30144
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, p+122397, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[273])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto u
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, K)
	a = m.M
	c = ax
v:
	if c == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G20
	if az != aA {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= n {
		goto k
	}
	if n <= N>>1 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aB+n<<2))) = d
f:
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
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto m
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
m:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
z:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto z
	}
	y = H
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar == 0 {
		i = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if as != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	ao = m.G1
	ap = Fn10565(m, l3, A, b+56, b+72, l2, k, ao+5732)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	aj = m.G1
	ak = Fn10565(m, l3, A, b+56, b+72, l2, k, aj+5732)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if au == 0 {
		goto t
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto A
	}
	goto e
u:
	ay = m.Env.PyObject_GetAttr(m, g, K)
	a = m.M
	c = ay
	goto v
h:
	Fn10436(m, c)
	a = m.M
	S = m.G1
	Fn10459(m, S+5681, 306, S+1733)
	a = m.M
	h = 0
	goto m
k:
	aE = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aE {
		goto f
	}
	goto h
w:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = 0
	o = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), P)
	a = m.M
	if o == P {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
}
func Fn10627(m *base.Module) int32 {
	a := m.M
	var O, b, t, c, k, P, Q, R, S, T, u, v, q, U, V, W int32
	var X, w, g, Y, Z, aa, ab, ac, ad, ae, x, l, af, ag, ah, ai int32
	var aj, y, h, ak, al, am, an, ao, ap, z, j, aq, ar, as, at, au int32
	var av, A, n, aw, ax, ay, az, aA, B, d, aB, aC, aD, C, aE, aF int32
	var aG, aH, aI, aJ, aK, D, o, aL, aM, aN, aO, aP, E, e, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, F, f, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var G, i, a6, a7, a8, a9, ba, bb, bc, H, I, J, r, K, s, L int32
	var N, p int32
	var bd int64
	O = m.G0
	b = O - 80
	m.G0 = b
	t = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = t
		goto b
	}
	k = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[277])))
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278])))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[279])))
	u = Fn10639(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280]))) = u
	if u == 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	q = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[277])))
	W = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[282])))
	X = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[283])))
	w = Fn10639(m, b+40, b+48, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[284]))) = w
	if w == v {
		goto a
	}
	g = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[289])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[290])))
	x = Fn10639(m, b+36, b+48, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[291]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[277])))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[293])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[294])))
	y = Fn10639(m, b+32, b+48, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[295]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	bd = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bd
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	z = Fn10639(m, b+28, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301]))) = z
	if z == 0 {
		goto a
	}
	j = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[304])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[305])))
	A = Fn10639(m, b+24, b+48, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[306]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[277])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[308])))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[309])))
	B = Fn10639(m, b+20, b+48, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[310]))) = B
	if B == 0 {
		goto a
	}
	d = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	D = Fn10639(m, b+16, b+48, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319]))) = D
	if D == 0 {
		goto a
	}
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[277])))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[321])))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[322])))
	E = Fn10639(m, b+12, b+48, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[323]))) = E
	if E == 0 {
		goto a
	}
	e = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[328])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[329])))
	F = Fn10639(m, b+8, b+48, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[330]))) = F
	if F == 0 {
		goto a
	}
	f = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[316])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[334])))
	G = Fn10639(m, b+4, b+48, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[335]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[338])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[339])))
	H = Fn10639(m, b, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[340]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		p = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	r = 0
	if J == r {
		N = r
		goto c
	}
	p = r
b:
	m.G0 = b + 80
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		p = t
		goto b
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		p = s
		goto b
	}
	N = s
	goto c
}
func Fn10746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, Z, d, aa, ab, ac, s, ad, ae, af, ag, b, n, ah, ai, aj int32
	var ak, al, am, t, u, an, v, w, x, y, ao, ap, aq, ar, z, as int32
	var at, j, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, A int32
	var e, aH, o, aI, aJ, aK, aL, aM, p, B, C, aN, aO, aP, aQ, aR int32
	var aS, q, D, E, c, aT, F, aU, aV, aW, aX, aY, aZ, G, H, a0 int32
	var I, J, h, K, L, a1, N, a2, O, P, Q, R, a3, a4, k, S int32
	var T, U, g, i, l, V, W, f, a5, X, a6, Y int32
	_, _ = aG, aM
	r = 0
	Z = m.G0
	d = Z - 32
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ab {
	case 0:
		goto p
	case 1:
		goto q
	default:
		Y = r
	}
r:
	m.G0 = d + 32
	return Y
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = a6
	goto r
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10649(m, l0)
	a = m.M
	goto h
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a5 == 0 {
		goto d
	}
	X = m.G1
	Fn10751(m)
	a = m.M
	Fn10638(m, X+80960, f, X+1126)
	a = m.M
	goto d
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	goto i
b:
	if g == 1 {
		goto i
	}
	if g == 0 {
		goto d
	}
	f = 100
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = U
	goto b
s:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = Fn10669(m, a3, d+24)
	a = m.M
	if a4 != 0 {
		goto t
	}
	k = 0
u:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		g = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		g = k
		goto b
	}
	U = k
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Q
	i = R
	goto c
g:
	aT = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[341])))
	if F != aU {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aV == 0 {
		goto w
	}
	aW = m.G1
	aX = m.G6
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+3531)
	a = m.M
	h = -1
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		g = h
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		U = h
		goto j
	}
	g = h
	goto b
e:
	if e != 0 {
		goto x
	}
	Fn10750(m, b)
	a = m.M
	f = 100
	goto a
q:
	if l2 != 0 {
		goto y
	}
	f = 100
	goto a
p:
	ac = m.G5
	if l2 == ac {
		goto z
	}
	s = 99
	if l2 == 0 {
		f = s
		goto a
	}
	ad = m.G1
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+77816)
	a = m.M
	f = s
	goto a
z:
	ag = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[341])))
	if n != ah {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ai == 0 {
		goto B
	}
	aj = m.G1
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.Env.PyErr_SetString(m, al, aj+3531)
	a = m.M
	f = 100
	goto a
A:
	x = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if x == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto m
	}
	ao = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	e = ao
	goto e
B:
	am = m.G5
	t = Fn10654(m, b, am, d+24)
	a = m.M
	if t != 1 {
		g = t
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
C:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if v == 0 {
		i = b
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		Q = w
		R = b
		goto k
	}
	i = b
	goto c
m:
	ap = m.G64
	if n != ap {
		goto n
	}
	aq = m.Env.PyGen_GetCode(m, b)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+25)))
	if ar&1 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= z {
		c = b
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
	c = b
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[342])))
	j = m.Env.PyObject_VectorcallMethod(m, at, d+28, int32(-2147483647), int32(0))
	a = m.M
	if j != 0 {
		e = j
		goto e
	}
	au = m.G4
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_ExceptionMatches(m, av)
	a = m.M
	if aw == 0 {
		e = j
		goto e
	}
	ax = m.G1
	ay = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[342])))
	aA = m.Env.PyObject_HasAttr(m, b, az)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ay)
	a = m.M
	if aA != 0 {
		e = j
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+50473, d+16)
	a = m.M
	f = 100
	goto a
y:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l2
	goto d
x:
	aH = m.Env.PyIter_Check(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aH != 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	aJ = m.G1
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, aJ+122707, d)
	a = m.M
	p = 100
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = p
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = p
	goto a
E:
	aN = m.G65
	aO = m.G1
	if o == aN {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[341])))
	if o != aP {
		c = e
		goto g
	}
F:
	aQ = m.G1
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+77943)
	a = m.M
	q = 100
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		f = q
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = q
	goto a
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+112))
	N = m.T0[a1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	if N == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(a2)+40))
	if O == 0 {
		i = c
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		i = c
		goto c
	}
	Q = P
	R = c
	goto k
w:
	aZ = m.G5
	G = Fn10654(m, c, aZ, d+24)
	a = m.M
	if G != 1 {
		h = G
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(a0)+40))
	if I == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if J == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	h = 1
	goto l
t:
	k = -1
	goto u
}
func Fn11487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, B, ak, k, C, r, D, s, E, t, al, am, u, F, v int32
	var G, l, an, ao, ap, w, aq, ar, H, x, y, I, as, J, K, z int32
	var d, e, at, au, av, aw, L, ax, N, h, f, ay, O, az, aA, c int32
	var P, aB, aC, n, Q, A, R, S, T, U, V, W, X, Y, Z, g int32
	var aa, ab, ac, ad, i, o, aD, aE, aF, p, ae, af, q, ag, ah, ai int32
	var j int32
	var aG int64
	_, _ = ap, aF
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 56636
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30144
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+122397, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	ai = m.G1
	Fn11333(m, ai+56565, 139, ai+1070)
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
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 56636
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30144
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+122397, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[345])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto t
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	c = az
u:
	if c == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto g
	}
	A = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		S = A
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto g
	}
	S = R
w:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		g = W
		goto l
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	g = Y
l:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = g
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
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
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if as == 0 {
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
	d = z
	e = b + 72 + z<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at == 0 {
		i = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if au != 0 {
		goto A
	}
	i = d + 1
	goto a
o:
	w = 0
	aq = m.G1
	ar = Fn11460(m, l3, C, b+56, w, b+72, l2, k, aq+56636, w)
	a = m.M
	if ar < w {
		goto b
	}
	goto n
h:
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
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	al = m.G1
	am = Fn11460(m, l3, C, b+56, t, b+72, l2, k, al+56636, t)
	a = m.M
	if am < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	av = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if av == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aw == 0 {
		goto s
	}
	L = d + 4
	if L != 2 {
		d = L
		e = e + 16
		goto z
	}
	goto e
t:
	aA = m.Env.PyObject_GetAttr(m, f, N)
	a = m.M
	c = aA
	goto u
j:
	Z = m.G1
	Fn11333(m, Z+56565, 140, Z+1070)
	a = m.M
	g = 0
	goto l
}
func Fn11498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, C, as, t, u, D, v, E, w, at, au, F, av, G, aw int32
	var H, x, ax, k, ay, az, aA, l, I, J, n, K, y, z, L, aB int32
	var N, aC, O, f, P, o, A, Q, aD, R, S, e, aE, g, aF, T int32
	var U, V, aG, aH, aI, p, W, X, Y, aJ, Z, aa, ab, ac, c, ad int32
	var ae, aK, h, aL, aM, aN, aO, aP, q, af, ag, i, ah, ai, aj, ak int32
	var al, am, d, r, an, ao, s, ap, aq, j int32
	var aQ, B int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 71537
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 6181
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
	V = g + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+122397, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	Y = m.G1
	Fn11333(m, Y+71510, 188, Y+1070)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		j = d
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		j = d
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = am
	goto a
h:
	ah = m.G1
	Fn11333(m, ah+71510, 188, ah+1070)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		d = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	ak = 0
	if aj != 0 {
		d = ak
		goto a
	}
	al = i
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aK = m.G2
	h = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[351])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[352])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[353])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[354])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[355])))
	q = Fn11482(m, aL, aK+7019, aM, c, aN, aO, aP)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		d = q
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag == 0 {
		al = c
		am = q
		goto l
	}
	d = q
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Z = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[349])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[350])))
	if Q < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aD != 28 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[350]))) = S
	e = *(*int32)(unsafe.Add(a, uint32(R+971876+S<<2)+1188))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(e))) = B
	aE = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	w = 0
	at = m.G1
	au = Fn11460(m, l3, l1+l2<<2, b+56, w, b+72, l2, t, at+71537, w)
	a = m.M
	if au < w {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		x = F
		goto A
	}
	av = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	x = H
A:
	if l2 != 0 {
		f = x
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 71537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122975
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, k+122397, b+32)
	a = m.M
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto j
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aB = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < N {
		goto F
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = N + 1
F:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = n
	goto o
r:
	T = g + 7131
	goto s
t:
	U = 1
	goto u
v:
	V = g + 122975
	goto w
}
func Fn11505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, av, b, H, aw, ax, ay, I, J, K, L, q, g, N, az, aA int32
	var u, O, P, aB, k, Q, c, l, v, aC, aD, aE, n, R, aF, o int32
	var S, T, w, U, V, j, aG, aH, aI, aJ, aK, x, W, aL, y, z int32
	var X, aM, Y, Z, aN, A, aO, B, aa, aP, C, aQ, aR, D, ab, ac int32
	var E, ad, aS, r, p, F, ae, af, e, aT, aU, ag, s, ah, G, ai int32
	var aj, ak, aV, aW, d, h, al, am, an, ao, ap, aq, aX, aY, aZ, ar int32
	var as, at, au, f, i int32
	_ = aZ
	t = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G28
	ax = m.G9
	ay = m.G1
	I = base.B2i32(H != ax) & base.B2i32(H != aw)
	if I != 0 {
		goto q
	}
	J = m.Env.PyDict_Size(m, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K <= 1073741823 {
		goto r
	}
	c = l1
	l = J
c:
	j = 0
f:
	if I != 0 {
		goto s
	}
	aG = m.Env.PyDict_Size(m, c)
	a = m.M
	if l == aG {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+50280)
	a = m.M
	r = j
	p = -1
g:
	if p < 0 {
		f = c
		goto a
	}
	if p != 0 {
		d = r
		goto h
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		i = F
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		i = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = F
b:
	m.G0 = b + 48
	return i
a:
	Fn11306(m, f)
	a = m.M
	i = -1
	goto b
j:
	v = 0
	aC = m.G4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_ExceptionMatches(m, aD)
	a = m.M
	if aE == v {
		f = v
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if n == 0 {
		f = v
		goto a
	}
	R = 0
	aF = m.G9
	o = m.Env.PyObject_Call(m, aF, n, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		f = R
		goto a
	}
	w = Fn11504(m, l0, o)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		i = w
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = w
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[356])))
	if L == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	q = 0
	g = m.Env.PyObject_VectorcallMethod(m, L, b+44, int32(-2147483647), q)
	a = m.M
	if g == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = m.G21
	if N != az {
		goto v
	}
	c = g
	l = q
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
	c = l1
	l = J
	goto c
d:
	Q = 0
	if k == Q {
		goto j
	}
	c = k
	l = Q
	goto c
u:
	aB = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	k = aB
	goto d
v:
	aA = m.G20
	if N == aA {
		c = g
		l = q
		goto c
	}
	u = m.Env.PyObject_GetIter(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		k = u
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		k = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = u
	goto d
l:
	if al != 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 49821
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+122880, b+16)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		f = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = c
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = m.Env.PyDict_SetDefaultRef(m, l0, d, h, int32(0))
	a = m.M
	if al != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = d
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&4 == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag != 2 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
A:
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	d = s
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G21
	if Z != aN {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(c+16+A<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa < 1073741824 {
		ac = aa
		E = B
		goto p
	}
	e = B
	goto e
t:
	aK = m.Env.PyDict_Next(m, c, b+28, b+44, b+40)
	a = m.M
	if aK == 0 {
		r = j
		p = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		y = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aL
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		Y = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = aM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	r = y
	p = 1
	goto g
E:
	ad = m.Env.PyIter_Next(m, c)
	a = m.M
	if ad != 0 {
		e = ad
		goto e
	}
	aS = Fn11501(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G20
	if Z != aP {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aR+C<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= ab {
		e = D
		goto e
	}
	ac = ab
	E = D
	goto p
x:
	aV = Fn11508(m, e, b+36, b+32)
	a = m.M
	if aV != 0 {
		f = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = aW
	goto h
y:
	if ag < 0 {
		f = c
		goto a
	}
	Fn11507(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
func Fn11938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, C, as, u, v, D, w, E, x, at, au, F, av, G, aw int32
	var H, y, ax, k, ay, az, aA, l, I, J, n, K, z, A, L, aB int32
	var N, aC, O, f, P, o, B, Q, aD, R, S, e, aE, g, aF, T int32
	var U, V, aG, aH, aI, p, W, X, Y, aJ, Z, aa, ab, ac, c, ad int32
	var ae, aK, h, aL, aM, aN, aO, aP, q, af, ag, i, ah, ai, aj, ak int32
	var al, am, d, r, an, ao, s, ap, aq, j int32
	var aQ, t int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 77430
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 6181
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
	V = g + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+122397, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	Y = m.G1
	Fn11698(m, Y+77395, 627, Y+1643)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		j = d
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		j = d
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = am
	goto a
h:
	ah = m.G1
	Fn11698(m, ah+77395, 627, ah+1643)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		d = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	ak = 0
	if aj != 0 {
		d = ak
		goto a
	}
	al = i
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aK = m.G2
	h = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[361])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[362])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[363])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[364])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[365])))
	q = Fn11910(m, aL, aK+7249, aM, c, aN, aO, aP)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		d = q
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag == 0 {
		al = c
		am = q
		goto l
	}
	d = q
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Z = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[359])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[360])))
	if Q < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aD != 32 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[360]))) = S
	e = *(*int32)(unsafe.Add(a, uint32(R+974084+S<<2)+2348))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	aE = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto m
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	x = 0
	at = m.G1
	au = Fn11866(m, l3, l1+l2<<2, b+56, x, b+72, l2, u, at+77430, x)
	a = m.M
	if au < x {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		y = F
		goto A
	}
	av = m.G30
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G {
		goto B
	}
	aw = m.G30
	*(*int32)(unsafe.Add(a, uint32(aw))) = G + 1
B:
	H = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	y = H
A:
	if l2 != 0 {
		f = y
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 77430
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122975
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, k+122397, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		f = z
		goto d
	}
	aB = m.G30
	N = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < N {
		goto F
	}
	aC = m.G30
	*(*int32)(unsafe.Add(a, uint32(aC))) = N + 1
F:
	O = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = n
	goto o
r:
	T = g + 7131
	goto s
t:
	U = 1
	goto u
v:
	V = g + 122975
	goto w
}
func Fn11943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, C, at, t, u, D, v, E, w, au, av, F, aw, G, ax int32
	var H, x, ay, j, az, aA, aB, k, I, J, l, K, y, z, L, aC int32
	var N, aD, O, f, P, n, A, Q, aE, R, S, e, aF, g, aG, T int32
	var U, V, aH, aI, aJ, o, W, X, Y, aK, Z, aa, ab, ac, c, ad int32
	var ae, aL, p, aM, aN, af, aO, q, ag, ah, h, ai, aj, ak, al, am int32
	var an, d, r, ao, ap, s, aq, ar, i int32
	var aP, B int64
	_, _, _, _ = aB, aF, aG, aJ
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aP = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 44053
	aG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 6181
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
	V = g + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, g+122397, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Y = m.G1
	Fn11698(m, Y+43970, 710, Y+1643)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		i = d
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		i = d
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	d = an
	goto a
h:
	ai = m.G1
	Fn11698(m, ai+43970, 710, ai+1643)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		d = 0
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	al = 0
	if ak != 0 {
		d = al
		goto a
	}
	am = h
	an = al
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aL = m.G2
	p = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[361])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[370])))
	af = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[371])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[365])))
	q = Fn11910(m, aM, aL+7251, aN, c, af, af, aO)
	a = m.M
	if q == 0 {
		h = c
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		d = q
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah == 0 {
		am = c
		an = q
		goto l
	}
	d = q
	goto a
n:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+152))
	Z = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
d:
	P = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[368])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[369])))
	if Q < 1 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aE != 28 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[369]))) = S
	e = *(*int32)(unsafe.Add(a, uint32(R+974084+S<<2)+2420))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(e))) = B
	aF = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	w = 0
	au = m.G1
	av = Fn11866(m, l3, l1+l2<<2, b+56, w, b+72, l2, t, au+44053, w)
	a = m.M
	if av < w {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		x = F
		goto A
	}
	aw = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < G {
		goto B
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	x = H
A:
	if l2 != 0 {
		f = x
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 44053
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122975
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, j+122397, b+32)
	a = m.M
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto j
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aC = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < N {
		goto F
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = N + 1
F:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = l
	goto o
r:
	T = g + 7131
	goto s
t:
	U = 1
	goto u
v:
	V = g + 122975
	goto w
}
func Fn11956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, r, s, z, t, an, ao, e, k, ap, aq, ar, l int32
	var A, u, B, C, as, v, at, h, D, n, au, av, aw, E, F, G int32
	var ax, ay, az, H, d, aA, I, aB, J, aC, aD, c, o, K, aE, aF int32
	var aG, w, x, L, N, O, P, i, f, Q, R, aH, S, p, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, aI, aJ, aK, ae, af, ag, ah int32
	var g, q, ai, aj, ak, j int32
	var aL int64
	_, _, _ = ar, aw, aK
	y = 0
	al = m.G0
	b = al - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	am = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	if l3 == y {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 59430
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 122975
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+122397, b+16)
	a = m.M
b:
	ak = m.G1
	Fn11698(m, ak+59409, 987, ak+1643)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		j = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = g
	goto c
a:
	ah = m.G1
	Fn11698(m, ah+59409, 988, ah+1643)
	a = m.M
	g = 0
	goto d
e:
	aA = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[375])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if J == 0 {
		goto q
	}
	aC = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	c = aC
r:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto s
	}
	if 1073741823 < o {
		goto j
	}
	K = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aE == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G43
	if aF == aG {
		goto u
	}
	i = c
	f = 0
	Q = b + 84
	R = -2147483646
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	S = 0
	p = Fn11686(m, i, Q, R, S)
	a = m.M
	if f == S {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if p == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		g = Z
		goto d
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	g = ab
	goto d
w:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto x
	}
	ax = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, G, ay)
	a = m.M
	if az == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	H = Fn11701(m, v)
	a = m.M
	if H == 0 {
		goto a
	}
	d = H
	goto e
y:
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[373])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[374])))
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, as, v, at)
	a = m.M
	if h == 0 {
		goto w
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
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	u = l
	goto g
i:
	t = 0
	an = m.G1
	ao = Fn11866(m, l3, l1+l2<<2, b+80, t, b+76, l2, r, an+59430, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao < t {
		goto y
	}
	if l2 != 0 {
		u = e
		goto g
	}
	if e != 0 {
		u = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 59430
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 122975
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+122397, b+48)
	a = m.M
	goto b
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
q:
	aD = m.Env.PyObject_GetAttr(m, d, I)
	a = m.M
	c = aD
	goto r
m:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto a
t:
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 57332
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, ad+76502, b)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto a
	}
	ag = c
	goto m
s:
	if 1073741823 < o {
		goto a
	}
	ac = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		ag = d
		goto m
	}
	goto a
u:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
B:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
C:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	i = w
	f = x
	Q = b + 80
	R = 3
	goto v
}
func Fn11964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, av, b, H, aw, ax, ay, I, J, K, L, q, g, N, az, aA int32
	var u, O, P, aB, k, Q, c, l, v, aC, aD, aE, n, R, aF, o int32
	var S, T, w, U, V, j, aG, aH, aI, aJ, aK, x, W, aL, y, z int32
	var X, aM, Y, Z, aN, A, aO, B, aa, aP, C, aQ, aR, D, ab, ac int32
	var E, ad, aS, r, p, F, ae, af, e, aT, aU, ag, s, ah, G, ai int32
	var aj, ak, aV, aW, d, h, al, am, an, ao, ap, aq, aX, aY, aZ, ar int32
	var as, at, au, f, i int32
	_ = aZ
	t = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G28
	ax = m.G9
	ay = m.G1
	I = base.B2i32(H != ax) & base.B2i32(H != aw)
	if I != 0 {
		goto q
	}
	J = m.Env.PyDict_Size(m, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K <= 1073741823 {
		goto r
	}
	c = l1
	l = J
c:
	j = 0
f:
	if I != 0 {
		goto s
	}
	aG = m.Env.PyDict_Size(m, c)
	a = m.M
	if l == aG {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+50280)
	a = m.M
	r = j
	p = -1
g:
	if p < 0 {
		f = c
		goto a
	}
	if p != 0 {
		d = r
		goto h
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		i = F
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		i = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = F
b:
	m.G0 = b + 48
	return i
a:
	Fn11661(m, f)
	a = m.M
	i = -1
	goto b
j:
	v = 0
	aC = m.G4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_ExceptionMatches(m, aD)
	a = m.M
	if aE == v {
		f = v
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if n == 0 {
		f = v
		goto a
	}
	R = 0
	aF = m.G9
	o = m.Env.PyObject_Call(m, aF, n, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		f = R
		goto a
	}
	w = Fn11963(m, l0, o)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		i = w
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = w
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[376])))
	if L == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	q = 0
	g = m.Env.PyObject_VectorcallMethod(m, L, b+44, int32(-2147483647), q)
	a = m.M
	if g == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = m.G21
	if N != az {
		goto v
	}
	c = g
	l = q
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
	c = l1
	l = J
	goto c
d:
	Q = 0
	if k == Q {
		goto j
	}
	c = k
	l = Q
	goto c
u:
	aB = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	k = aB
	goto d
v:
	aA = m.G20
	if N == aA {
		c = g
		l = q
		goto c
	}
	u = m.Env.PyObject_GetIter(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		k = u
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		k = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = u
	goto d
l:
	if al != 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 49821
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+122880, b+16)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		f = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = c
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = m.Env.PyDict_SetDefaultRef(m, l0, d, h, int32(0))
	a = m.M
	if al != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = d
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&4 == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag != 2 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
A:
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	d = s
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G21
	if Z != aN {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(c+16+A<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa < 1073741824 {
		ac = aa
		E = B
		goto p
	}
	e = B
	goto e
t:
	aK = m.Env.PyDict_Next(m, c, b+28, b+44, b+40)
	a = m.M
	if aK == 0 {
		r = j
		p = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		y = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aL
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		Y = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = aM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	r = y
	p = 1
	goto g
E:
	ad = m.Env.PyIter_Next(m, c)
	a = m.M
	if ad != 0 {
		e = ad
		goto e
	}
	aS = Fn11930(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G20
	if Z != aP {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aR+C<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= ab {
		e = D
		goto e
	}
	ac = ab
	E = D
	goto p
x:
	aV = Fn11966(m, e, b+36, b+32)
	a = m.M
	if aV != 0 {
		f = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = aW
	goto h
y:
	if ag < 0 {
		f = c
		goto a
	}
	Fn11965(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
func Fn12407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, as, b, d, x, y, f, z, A, at, v, w, B, C, D, au int32
	var av, g, E, F, G, H, I, J, K, L, N, O, q, P, r, aw int32
	var ax, ay, j, az, Q, aA, R, aB, aC, h, p, aD, S, aE, T, aF int32
	var aG, c, U, V, e, aH, W, aI, aJ, X, aK, aL, aM, aN, Y, Z int32
	var aa, ab, ac, ad, k, l, ae, af, s, t, ag, ah, o, ai, aj, ak int32
	var al, am, u, aO, aP, aQ, an, ao, ap, aq, ar, n int32
	var aR int64
	_, _ = ay, aQ
	i = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		n = i
		goto b
	}
	x = 1
	if x < l2 {
		goto p
	}
	y = x
q:
	f = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if f != 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		n = i
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A == 0 {
		am = i
		goto f
	}
	n = i
b:
	m.G0 = b + 80
	return n
a:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ar = m.G1
	Fn12346(m, ar+9513, 70, ar+2372)
	a = m.M
	n = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 9544
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122975
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+122397, b+32)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = am
	goto b
r:
	at = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	if l2 == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
s:
	C = 1
	if l2 < C {
		goto u
	}
	D = C
v:
	au = m.G1
	av = Fn12386(m, l3, l1+l2<<2, b+64, d, b+76, D, v, au+9544, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av < 0 {
		goto w
	}
	if 0 < l2 {
		j = g
		goto d
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto x
	}
	F = l2
	G = E
y:
	if g == 0 {
		goto i
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto y
	}
	J = H
x:
	if uint32(l2+6) < 7 {
		j = g
		goto d
	}
	K = J + -1
z:
	if g == 0 {
		goto i
	}
	L = K + 8
	if L != 0 {
		K = L
		goto z
	}
	j = g
d:
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[378])))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if R == 0 {
		goto A
	}
	aB = m.T0[R].(func(*base.Module, int32, int32) int32)(m, j, Q)
	a = m.M
	h = aB
B:
	p = 0
	if h == p {
		k = p
		l = p
		goto c
	}
	aD = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[379])))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if T == 0 {
		goto C
	}
	aF = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	c = aF
D:
	if c != 0 {
		goto E
	}
	k = 0
	l = h
c:
	Fn12335(m, l)
	a = m.M
	Fn12335(m, k)
	a = m.M
	ae = m.G1
	Fn12346(m, ae+9513, 71, ae+2372)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		o = p
		goto e
	}
	s = af
	t = p
F:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		o = t
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		o = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = t
e:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = o
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = o
		goto b
	}
	am = o
	goto f
p:
	y = l2
	goto q
j:
	if l2 < 1 {
		goto G
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	j = q
	goto d
u:
	D = l2
	goto v
w:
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
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 9544
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122975
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, r+122397, b)
	a = m.M
	goto a
A:
	aC = m.Env.PyObject_GetAttr(m, j, Q)
	a = m.M
	h = aC
	goto B
C:
	aG = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	c = aG
	goto D
E:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		k = c
		l = 0
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	if W == 0 {
		goto I
	}
	aI = m.G1
	aJ = m.Env.Py_EnterRecursiveCall(m, aI+19140)
	a = m.M
	if aJ != 0 {
		k = c
		l = e
		goto c
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		Z = X
		goto m
	}
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK != 0 {
		k = c
		l = e
		goto c
	}
	aL = m.G1
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+55227)
	a = m.M
	k = c
	l = e
	goto c
m:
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
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	s = j
	t = Z
	goto F
I:
	Y = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if Y == 0 {
		k = c
		l = e
		goto c
	}
	Z = Y
	goto m
}
func Fn12599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, av, b, H, aw, ax, ay, I, J, K, L, q, g, N, az, aA int32
	var u, O, P, aB, k, Q, c, l, v, aC, aD, aE, n, R, aF, o int32
	var S, T, w, U, V, j, aG, aH, aI, aJ, aK, x, W, aL, y, z int32
	var X, aM, Y, Z, aN, A, aO, B, aa, aP, C, aQ, aR, D, ab, ac int32
	var E, ad, aS, r, p, F, ae, af, e, aT, aU, ag, s, ah, G, ai int32
	var aj, ak, aV, aW, d, h, al, am, an, ao, ap, aq, aX, aY, aZ, ar int32
	var as, at, au, f, i int32
	_ = aZ
	t = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G28
	ax = m.G9
	ay = m.G1
	I = base.B2i32(H != ax) & base.B2i32(H != aw)
	if I != 0 {
		goto q
	}
	J = m.Env.PyDict_Size(m, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K <= 1073741823 {
		goto r
	}
	c = l1
	l = J
c:
	j = 0
f:
	if I != 0 {
		goto s
	}
	aG = m.Env.PyDict_Size(m, c)
	a = m.M
	if l == aG {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+50280)
	a = m.M
	r = j
	p = -1
g:
	if p < 0 {
		f = c
		goto a
	}
	if p != 0 {
		d = r
		goto h
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		i = F
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		i = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = F
b:
	m.G0 = b + 48
	return i
a:
	Fn12417(m, f)
	a = m.M
	i = -1
	goto b
j:
	v = 0
	aC = m.G4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_ExceptionMatches(m, aD)
	a = m.M
	if aE == v {
		f = v
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if n == 0 {
		f = v
		goto a
	}
	R = 0
	aF = m.G9
	o = m.Env.PyObject_Call(m, aF, n, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		f = R
		goto a
	}
	w = Fn12598(m, l0, o)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		i = w
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = w
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[380])))
	if L == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	q = 0
	g = m.Env.PyObject_VectorcallMethod(m, L, b+44, int32(-2147483647), q)
	a = m.M
	if g == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = m.G21
	if N != az {
		goto v
	}
	c = g
	l = q
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
	c = l1
	l = J
	goto c
d:
	Q = 0
	if k == Q {
		goto j
	}
	c = k
	l = Q
	goto c
u:
	aB = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	k = aB
	goto d
v:
	aA = m.G20
	if N == aA {
		c = g
		l = q
		goto c
	}
	u = m.Env.PyObject_GetIter(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		k = u
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		k = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = u
	goto d
l:
	if al != 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 49821
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+122880, b+16)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		f = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = c
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = m.Env.PyDict_SetDefaultRef(m, l0, d, h, int32(0))
	a = m.M
	if al != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = d
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&4 == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag != 2 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
A:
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	d = s
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G21
	if Z != aN {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(c+16+A<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa < 1073741824 {
		ac = aa
		E = B
		goto p
	}
	e = B
	goto e
t:
	aK = m.Env.PyDict_Next(m, c, b+28, b+44, b+40)
	a = m.M
	if aK == 0 {
		r = j
		p = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		y = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aL
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		Y = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = aM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	r = y
	p = 1
	goto g
E:
	ad = m.Env.PyIter_Next(m, c)
	a = m.M
	if ad != 0 {
		e = ad
		goto e
	}
	aS = Fn12603(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G20
	if Z != aP {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aR+C<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= ab {
		e = D
		goto e
	}
	ac = ab
	E = D
	goto p
x:
	aV = Fn12605(m, e, b+36, b+32)
	a = m.M
	if aV != 0 {
		f = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = aW
	goto h
y:
	if ag < 0 {
		f = c
		goto a
	}
	Fn12604(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
func Fn13375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, B, at, u, v, C, w, D, au, E, av, F, aw, G, ax int32
	var H, x, ay, k, az, aA, aB, l, I, J, n, K, y, z, L, aC int32
	var N, aD, O, f, P, o, A, Q, aE, R, S, c, aF, g, aG, T int32
	var U, V, aH, aI, aJ, p, W, X, Y, aK, Z, aa, ab, ac, d, ad int32
	var ae, aL, q, aM, aN, af, aO, r, ag, ah, i, ai, aj, ak, al, am int32
	var an, e, s, ao, ap, t, aq, ar, j int32
	var aP, h int64
	_, _, _, _ = aB, aF, aG, aJ
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87677
	aG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 6181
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
	V = g + 30144
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, g+122397, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	Y = m.G1
	Fn13203(m, Y+87652, 193, Y+2479)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		j = e
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		j = e
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	e = an
	goto a
h:
	ai = m.G1
	Fn13203(m, ai+87652, 193, ai+2479)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		e = 0
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	al = 0
	if ak != 0 {
		e = al
		goto a
	}
	am = i
	an = al
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aL = m.G2
	q = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[385])))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[386])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[387])))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[388])))
	r = Fn13352(m, aM, aL+8087, aN, d, af, af, aO)
	a = m.M
	if r == 0 {
		i = d
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		e = r
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah == 0 {
		am = d
		an = r
		goto l
	}
	e = r
	goto a
n:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Z = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[383])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[384])))
	if Q < 1 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aE != 48 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[384]))) = S
	c = *(*int32)(unsafe.Add(a, uint32(R+985620+S<<2)+1696))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aF = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	au = m.G1
	E = 0
	av = Fn13324(m, l3, l1+l2<<2, b+56, b+72, l2, u, au+87677, E)
	a = m.M
	if av < E {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		x = F
		goto A
	}
	aw = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < G {
		goto B
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	x = H
A:
	if l2 != 0 {
		f = x
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 87677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122975
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+122397, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aC = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < N {
		goto F
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = N + 1
F:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = n
	goto o
r:
	T = g + 7131
	goto s
t:
	U = 1
	goto u
v:
	V = g + 122975
	goto w
}
