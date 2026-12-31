//go:build !arm64 && !amd64

package p129

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p128"
	"unsafe"
)

func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aw, b, ax, t, u, E, v, ay, az, e, p, aA, aB, aC, q int32
	var F, w, G, aD, x, aE, h, H, r, aF, aG, aH, I, J, K, aI int32
	var aJ, aK, L, c, N, aL, y, aM, i, O, P, aN, aO, aP, Q, d int32
	var aQ, aR, z, A, R, S, T, U, f, j, V, W, X, k, Y, Z int32
	var aa, ab, aS, aT, B, C, ac, ad, ae, af, g, l, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, n, s, at, au, av, o int32
	var aU int64
	_, _ = aC, aH
	D = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	ax = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == D {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 47047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+106450, b)
	a = m.M
a:
	av = m.G1
	Fn277(m, av+47043, 242, av+2009)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		o = n
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		o = n
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = n
	goto c
b:
	as = m.G1
	Fn277(m, as+47043, 244, as+2009)
	a = m.M
	n = 0
	goto k
d:
	N = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	y = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	aM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aL, y, aM)
	a = m.M
	if i == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	d = i
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G32
	if aQ == aR {
		goto u
	}
	f = 0
	j = d
	V = b + 60
	W = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	X = 0
	k = Fn261(m, j, V, W, X)
	a = m.M
	if f == X {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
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
	if k == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = m.G32
	if aS == aT {
		goto w
	}
	g = 0
	l = c
	ag = b + 60
	ah = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ai = 0
	aj = Fn261(m, l, ag, ah, ai)
	a = m.M
	if g == ai {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if aj == 0 {
		goto b
	}
	n = aj
	goto k
y:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto z
	}
	aI = m.G20
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, K, aJ)
	a = m.M
	if aK == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	L = Fn278(m, x)
	a = m.M
	if L == 0 {
		goto b
	}
	c = L
	goto d
A:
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
h:
	G = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[1])))
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aD, x, aE)
	a = m.M
	if h == 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	c = h
	goto d
i:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	w = q
	goto h
j:
	v = 0
	ay = m.G1
	az = Fn411(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, ay+47047, v)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < v {
		goto A
	}
	if l2 != 0 {
		w = e
		goto h
	}
	if e != 0 {
		w = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 47047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107070
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+106450, b+32)
	a = m.M
	goto a
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto j
f:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
t:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto D
	}
	aN = m.G20
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, P, aO)
	a = m.M
	if aP == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn278(m, y)
	a = m.M
	if Q == 0 {
		goto f
	}
	d = Q
	goto l
u:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
E:
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
F:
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
	f = A
	j = z
	V = b + 56
	W = 2
	goto v
w:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
G:
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
H:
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
	g = C
	l = B
	ag = b + 56
	ah = 2
	goto x
}
func Fn457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, as, b, at, t, u, B, v, au, av, f, p, aw, ax, ay, q int32
	var C, d, D, az, w, aA, k, E, r, aB, aC, aD, F, G, H, aE int32
	var aF, aG, I, c, aH, J, aI, K, aJ, aK, e, x, aL, L, aM, N int32
	var aN, aO, g, aP, O, aQ, P, aR, aS, h, i, Q, R, S, T, U int32
	var V, aT, aU, y, z, W, X, Y, Z, l, j, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, n, s, ap, aq, ar, o int32
	var aV int64
	_, _ = ay, aD
	A = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	at = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == A {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 13388
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+106450, b)
	a = m.M
b:
	ar = m.G1
	Fn277(m, ar+13372, 421, ar+2009)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		o = n
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		o = n
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = n
	goto c
a:
	ao = m.G1
	Fn277(m, ao+13372, 427, ao+2009)
	a = m.M
	n = 0
	goto j
d:
	aH = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if K == 0 {
		goto t
	}
	aJ = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	e = aJ
u:
	x = 0
	if e == x {
		i = x
		goto k
	}
	aL = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[7])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if N == 0 {
		goto v
	}
	aN = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	g = aN
w:
	if g == 0 {
		i = x
		goto k
	}
	aP = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[8])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if P == 0 {
		goto x
	}
	aR = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	h = aR
y:
	if h != 0 {
		goto z
	}
	i = g
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if e == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
A:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto B
	}
	aE = m.G20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, H, aF)
	a = m.M
	if aG == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	I = Fn278(m, w)
	a = m.M
	if I == 0 {
		goto a
	}
	c = I
	goto d
C:
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	D = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	w = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, az, w, aA)
	a = m.M
	if k == 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	c = k
	goto d
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	d = q
	goto f
i:
	v = 0
	au = m.G1
	av = Fn411(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, au+13388, v)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av < v {
		goto C
	}
	if l2 != 0 {
		d = f
		goto f
	}
	if f != 0 {
		d = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 13388
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107070
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+106450, b+32)
	a = m.M
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto i
t:
	aK = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	e = aK
	goto u
z:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G32
	if aT == aU {
		goto F
	}
	l = c
	j = 0
	aa = b + 64 | 4
	ab = -2147483645
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ac = 0
	ad = Fn261(m, l, aa, ab, ac)
	a = m.M
	if j == ac {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if ad != 0 {
		n = ad
		goto j
	}
	goto a
v:
	aO = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	g = aO
	goto w
x:
	aS = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	h = aS
	goto y
F:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
H:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = X + 1
I:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	l = y
	j = z
	aa = b + 64
	ab = 4
	goto G
}
func Fn954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, B, aq, k, C, u, D, v, ar, as, w, at, au, av, aw int32
	var l, ax, ay, az, x, aA, aB, aC, n, aD, aE, aF, y, E, aG, aH int32
	var aI, aJ, aK, o, F, G, p, H, I, J, K, L, aL, z, aM, f int32
	var N, O, aN, aO, aP, P, c, aQ, aR, q, d, Q, R, S, T, aS int32
	var U, A, aT, V, g, e, h, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, r, ai, aj, ak, i, s, al, am, t, an, ao, j int32
	var aU int64
	_, _, _, _ = aw, az, aF, aK
	ap = m.G0
	b = ap - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	B = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	aU = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto h
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 75733
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 107070
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+106450, b+16)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	if I != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	J = m.G1
	Fn780(m, J+75589, 177, J+2244)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
s:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[13])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if f == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		c = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	c = f
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = m.G32
	if aQ != aR {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
v:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
w:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	aS = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[14])))
	if U == 0 {
		goto x
	}
	g = d
	e = U
	h = q
	W = b + 96
	X = 2
y:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
z:
	Z = m.Env.PyObject_Vectorcall(m, h, W, X, e)
	a = m.M
	if g == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if Z == 0 {
		goto b
	}
	i = Z
A:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == 0 {
		j = i
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		j = i
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = i
	goto d
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y != 0 {
		goto s
	}
	E = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 75733
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, E+96562, b+48)
	a = m.M
	goto a
p:
	x = 0
	aA = m.G1
	aB = Fn927(m, l3, C, b+96, x, b+88, l2, k, aA+75733, x)
	a = m.M
	if aB < x {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 75733
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 107070
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+106450, b+64)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto r
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 75733
	at = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, w+96562, b)
	a = m.M
	goto a
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	v = 0
	ar = m.G1
	as = Fn927(m, l3, C, b+96, v, b+88, l2, k, ar+75733, v)
	a = m.M
	if as < v {
		goto a
	}
	goto m
b:
	ak = m.G1
	Fn780(m, ak+75589, 178, ak+2244)
	a = m.M
	i = 0
	goto A
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto C
	}
	aN = m.G20
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, O, aO)
	a = m.M
	if aP == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	P = Fn783(m, z)
	a = m.M
	if P == 0 {
		goto b
	}
	c = P
	goto i
n:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
x:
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
	r = q
	goto n
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	aT = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[14])))
	if V == A {
		r = c
		goto n
	}
	g = A
	e = V
	h = c
	W = b + 100
	X = -2147483647
	goto y
}
func Fn1159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ar, b, u, k, H, v, I, w, J, x, K, y, L, z, as int32
	var at, A, au, av, aw, ax, l, ay, az, aA, B, aB, aC, N, O, P int32
	var C, D, aD, Q, R, E, c, d, aE, aF, aG, aH, S, T, e, U int32
	var aI, aJ, aK, aL, aM, f, g, h, i, F, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, j, n, aN, aO, aP, o, af, ag, p, ah, ai, q int32
	var aj, ak, r, al, am, s, an, ao, ap, t int32
	var aq, aQ, aR, aS int64
	_, _, _, _ = ax, aA, aM, aP
	G = 0
	ar = m.G0
	b = ar - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = G
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	u = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == G {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto n
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 5535
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 29262
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+106450, b+16)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if q == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if s == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ap = m.G1
	Fn780(m, ap+5508, 2906, ap+2244)
	a = m.M
	t = 0
h:
	m.G0 = b + 160
	return t
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 5535
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 29262
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, n+106450, b+64)
	a = m.M
	goto a
v:
	j = d + 2
	goto b
w:
	j = d + 3
	goto b
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if e != 0 {
		goto x
	}
	U = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 5535
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, U+96562, b+48)
	a = m.M
	goto a
r:
	N = 0
	O = (N - l2) & 3
	if O == N {
		E = l2
		goto y
	}
	P = O
	C = b + 128 + l2<<2
	D = l2
z:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD == 0 {
		j = D
		goto b
	}
	Q = D + 1
	R = P + -1
	if R != 0 {
		P = R
		C = C + 4
		D = Q
		goto z
	}
	E = Q
y:
	if uint32(l2+-1) < 3 {
		goto i
	}
	c = b + 128 + E<<2
	d = E
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE == 0 {
		j = d
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aF != 0 {
		goto B
	}
	j = d + 1
	goto b
s:
	B = 0
	aB = m.G1
	aC = Fn927(m, l3, H, b+96, B, b+128, l2, k, aB+5535, B)
	a = m.M
	if aC < B {
		goto a
	}
	goto r
n:
	if l2 != 4 {
		goto u
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 5535
	au = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, A+96562, b)
	a = m.M
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	z = 0
	as = m.G1
	at = Fn927(m, l3, H, b+96, z, b+128, l2, k, as+5535, z)
	a = m.M
	if at < z {
		goto a
	}
	if 3 < uint32(l2) {
		goto i
	}
	goto r
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	goto o
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	goto p
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	goto q
B:
	aG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aG == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aH == 0 {
		goto w
	}
	S = 4
	T = d + S
	if T != S {
		c = c + 16
		d = T
		goto A
	}
	goto i
x:
	f = *(*int32)(unsafe.Add(a, uint32(b)+128))
	g = *(*int32)(unsafe.Add(a, uint32(b)+132))
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	i = *(*int32)(unsafe.Add(a, uint32(b)+140))
	F = Fn1160(m, f, g, h, i, e)
	a = m.M
	if f == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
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
	if h == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		t = F
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		t = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = F
	goto h
}
func Fn1445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ap, b, H, l, I, s, J, t, K, u, L, v, aq, ar, w int32
	var N, x, O, y, P, n, as, at, au, z, av, aw, Q, R, A, B int32
	var ax, C, D, e, f, ay, az, aA, aB, S, g, h, c, E, T, F int32
	var aC, aD, d, U, aE, aF, V, W, X, Y, Z, aa, ab, i, ac, ad int32
	var ae, af, ag, ah, j, o, aG, aH, aI, p, ai, aj, q, ak, al, r int32
	var am, an, ao, k int32
	var aJ, aK int64
	_, _ = au, aI
	G = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	H = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	if l3 == G {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 75733
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, n+106450, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ao = m.G1
	Fn1332(m, ao+75706, 336, ao+2799)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 75733
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+106450, b+32)
	a = m.M
	goto b
t:
	j = f + 2
	goto a
u:
	j = f + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		F = E
		goto w
	}
	T = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	F = T
w:
	aC = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aD = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[20])))
	if d == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
y:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[21])))
	V = m.Env.PyObject_VectorcallMethod(m, aF, b+80, int32(-2147483645), d)
	a = m.M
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
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if V == 0 {
		goto f
	}
	i = V
z:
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
	if h == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		k = i
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		k = i
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
p:
	Q = 3
	R = l2 & Q
	if R == Q {
		D = l2
		goto A
	}
	A = b + 64 + l2<<2
	B = 0
B:
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if ax == 0 {
		goto v
	}
	C = B + 1
	if R^C != 3 {
		A = A + 4
		B = C
		goto B
	}
	D = l2 + C
A:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 64 + D<<2
	f = D
C:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay == 0 {
		j = f
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if az != 0 {
		goto D
	}
	j = f + 1
	goto a
q:
	z = 0
	av = m.G1
	aw = Fn1408(m, l3, I, b+80, z, b+64, l2, l, av+75733, z)
	a = m.M
	if aw < z {
		goto b
	}
	goto p
j:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	v = 0
	aq = m.G1
	ar = Fn1408(m, l3, I, b+80, v, b+64, l2, l, aq+75733, v)
	a = m.M
	if ar < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto l
D:
	aA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aB == 0 {
		goto u
	}
	S = f + 4
	if S != 3 {
		e = e + 16
		f = S
		goto C
	}
	goto e
f:
	ab = m.G1
	Fn1332(m, ab+75706, 344, ab+2799)
	a = m.M
	i = 0
	goto z
x:
	if 1073741823 < F {
		goto f
	}
	aa = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn2016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, B, ap, n, C, t, D, u, E, aq, ar, v, F, w, G int32
	var o, as, at, au, av, aw, H, x, y, I, ax, J, K, z, f, g int32
	var ay, az, aA, aB, L, aC, h, d, aD, aE, aF, j, N, O, aG, aH int32
	var P, Q, R, aI, S, aJ, T, aK, aL, c, U, aM, aN, p, V, A int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, i, af, ag, e, ah, ai, k int32
	var q, aO, aP, aQ, r, aj, ak, s, al, am, an, l int32
	var aR int64
	_, _ = au, aQ
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aR = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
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
	C = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+106450, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	an = m.G1
	Fn1914(m, an+68233, 97, an+2217)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 68266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+106450, b+32)
	a = m.M
	goto b
t:
	k = f + 2
	goto a
u:
	k = f + 3
	goto a
e:
	aC = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[24])))
	if aD == 0 {
		goto l
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[25])))
	j = Fn1905(m, aF)
	a = m.M
	if j == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if h != j {
		goto l
	}
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = 0
	Fn1948(m, aH, P, P)
	a = m.M
v:
	Q = m.G1
	Fn1914(m, Q+68233, 99, Q+2217)
	a = m.M
	R = 0
	if d != 0 {
		i = R
		goto f
	}
	e = R
h:
	if h == 0 {
		l = e
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		l = e
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = e
	goto d
n:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
x:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if ax == 0 {
		k = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto x
	}
	z = J
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
y:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if ay == 0 {
		k = f
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if az != 0 {
		goto z
	}
	k = f + 1
	goto a
q:
	av = m.G1
	aw = Fn2001(m, l3, C, b+56, b+72, l2, n, av+68266)
	a = m.M
	if aw < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	aq = m.G1
	ar = Fn2001(m, l3, C, b+56, b+72, l2, n, aq+68266)
	a = m.M
	if ar < 0 {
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
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
z:
	aA = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aB == 0 {
		goto u
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto y
	}
	goto e
f:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = i
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		e = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
	goto h
l:
	aI = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[26])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if T == 0 {
		goto E
	}
	aK = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	c = aK
F:
	if c == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto i
	}
	A = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		X = A
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto i
	}
	X = W
H:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if p == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		i = ab
		goto f
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	i = ad
	goto f
E:
	aL = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	c = aL
	goto F
o:
	ae = m.G1
	Fn1914(m, ae+68233, 100, ae+2217)
	a = m.M
	i = 0
	goto f
}
func Fn2031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, B, ar, k, C, s, D, t, E, as, at, u, F, v, G int32
	var l, au, av, aw, ax, ay, H, w, x, I, az, J, K, y, e, f int32
	var aA, aB, aC, aD, L, aE, N, h, c, aF, O, aG, aH, d, P, Q int32
	var aI, aJ, n, R, z, S, T, U, V, W, X, Y, aK, aL, o, Z int32
	var aa, A, ab, ac, ad, ae, af, ag, g, ah, ai, aj, ak, i, p, aM int32
	var aN, aO, q, al, am, r, an, ao, ap, j int32
	var aP int64
	_, _ = aw, aO
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 78623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+106450, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ap = m.G1
	Fn1914(m, ap+78595, 173, ap+2217)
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
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 78623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29262
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+106450, b+32)
	a = m.M
	goto b
t:
	i = e + 2
	goto a
u:
	i = e + 3
	goto a
e:
	aE = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[30])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if O == 0 {
		goto v
	}
	aG = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = aG
w:
	P = 175
	if d == 0 {
		A = P
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	n = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto g
	}
	z = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		T = z
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto g
	}
	T = S
y:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if n == 0 {
		A = P
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
z:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, aL, b+56, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if o != 0 {
		goto A
	}
	A = 176
j:
	ab = m.G1
	Fn1914(m, ab+78595, A, ab+2217)
	a = m.M
	g = 0
m:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if h == 0 {
		j = g
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		j = g
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto B
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
C:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if az == 0 {
		i = w
		goto a
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto C
	}
	y = J
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
D:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if aA == 0 {
		i = e
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aB != 0 {
		goto E
	}
	i = e + 1
	goto a
q:
	ax = m.G1
	ay = Fn2001(m, l3, C, b+56, b+72, l2, k, ax+78623)
	a = m.M
	if ay < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	as = m.G1
	at = Fn2001(m, l3, C, b+56, b+72, l2, k, as+78623)
	a = m.M
	if at < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
E:
	aC = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aD == 0 {
		goto u
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto D
	}
	goto e
v:
	aH = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = aH
	goto w
A:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		g = ae
		goto m
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	g = ag
	goto m
}
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, A, an, l, B, s, C, t, D, ao, ap, u, E, v, F int32
	var n, aq, ar, as, at, au, G, w, x, H, av, I, J, y, e, f int32
	var aw, ax, ay, az, K, d, L, c, N, aA, aB, o, O, P, Q, R int32
	var S, aC, T, aD, U, aE, aF, g, aG, aH, V, W, X, Y, Z, z int32
	var aa, ab, h, ac, i, ad, ae, af, ag, j, p, aI, aJ, aK, q, ah int32
	var ai, r, aj, ak, al, k int32
	var aL int64
	_, _ = as, aK
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aL = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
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
	B = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 29535
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+106450, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn2071(m, al+29506, 426, al+2406)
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
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 29535
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29262
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+106450, b+32)
	a = m.M
	goto b
s:
	j = e + 2
	goto a
t:
	j = e + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
u:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	o = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if o != 0 {
		goto v
	}
	h = 427
f:
	ac = m.G1
	Fn2071(m, ac+29506, h, ac+2406)
	a = m.M
	i = 0
w:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = i
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		y = l2
		goto x
	}
	w = l2
	x = b + 72 + l2<<2
	H = G
y:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if av == 0 {
		j = w
		goto a
	}
	I = w + 1
	J = H + -1
	if J != 0 {
		w = I
		x = x + 4
		H = J
		goto y
	}
	y = I
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
z:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw == 0 {
		j = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ax != 0 {
		goto A
	}
	j = e + 1
	goto a
p:
	at = m.G1
	au = Fn2161(m, l3, B, b+56, b+72, l2, l, at+29535)
	a = m.M
	if au < 0 {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ao = m.G1
	ap = Fn2161(m, l3, B, b+56, b+72, l2, l, ao+29535)
	a = m.M
	if ap < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
A:
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ay == 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if az == 0 {
		goto t
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto z
	}
	goto e
v:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
F:
	aC = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[36])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if U == 0 {
		goto G
	}
	aE = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	g = aE
H:
	if g == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if V != 0 {
		i = V
		goto w
	}
	h = 428
	goto f
G:
	aF = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	g = aF
	goto H
I:
	z = 428
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		h = z
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		h = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = z
	goto f
}
func Fn2232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, F, as, v, w, G, x, H, at, au, I, av, k, J, y int32
	var aw, l, ax, ay, az, n, K, L, o, N, z, A, O, aA, p, P int32
	var g, q, Q, B, aB, R, h, aC, c, S, T, C, d, U, D, aD int32
	var V, i, aE, aF, W, X, Y, Z, aa, f, aG, ab, ac, ad, aH, aI int32
	var aJ, r, ae, af, ag, ah, aK, aL, aM, aN, aO, ai, aj, ak, aP, aQ int32
	var aR, aS, aT, aU, al, s, E, am, e, t, an, ao, u, ap, aq, j int32
	var aV int64
	_, _, _, _, _ = az, aG, aJ, aO, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	F = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto f
	}
	if v == 0 {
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 51415
	aG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	ab = f + 7868
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if l2 < 1 {
		goto y
	}
	ac = 2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	if l2 < 1 {
		goto A
	}
	ad = f + 29262
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, f+106450, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	Fn2071(m, ag+51389, 554, ag+2406)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		j = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		j = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = e
	goto c
n:
	if 1073741823 < E {
		e = s
		goto a
	}
	am = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = s
	goto a
i:
	al = m.G1
	Fn2071(m, al+51389, 555, al+2406)
	a = m.M
	e = 0
	goto a
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = m.G1
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, aR+71406, b+32)
	a = m.M
	goto i
d:
	ak = m.G1
	Fn2071(m, ak+51389, 556, ak+2406)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	s = C
	E = aP
	goto n
j:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
p:
	aK = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = m.G1
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, aL+10760, b+48)
	a = m.M
	goto j
C:
	ah = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	s = c
	E = ah
	goto n
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	if B == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aB == 0 {
		goto o
	}
	R = m.G5
	h = m.Env.PySlice_New(m, g, R, R)
	a = m.M
	if h == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, q, h)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if c == 0 {
		goto i
	}
	C = 0
	d = m.Env.PyList_New(m, C)
	a = m.M
	if d == C {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	D = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if D == 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aD == 0 {
		goto p
	}
	V = m.G5
	i = m.Env.PySlice_New(m, g, V, V)
	a = m.M
	if i == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, q, i, d)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if aF < 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa <= 1073741823 {
		goto C
	}
	e = c
	goto a
k:
	switch l2 + -1 {
	case 0:
		z = 0
		goto t
	case 1:
		goto D
	default:
		goto v
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
l:
	at = m.G1
	au = Fn2161(m, l3, l1+l2<<2, b+88, b+104, l2, v, at+51415)
	a = m.M
	if au < 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I != 0 {
		y = I
		goto E
	}
	av = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[40])))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	y = k
E:
	if l2 != 0 {
		g = y
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw != 0 {
		g = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 51415
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 107070
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+106450, b+64)
	a = m.M
	goto f
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto l
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto m
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	if z != 0 {
		g = z
		goto e
	}
	aA = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[40])))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	g = p
	goto e
D:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	z = o
	goto t
w:
	ab = f + 8549
	goto x
y:
	ac = 1
	goto z
A:
	ad = f + 107070
	goto B
}
func Fn2558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, e, c, aL, aM, K, aN, aO, aP, k, L, N, aQ, aR, d, O int32
	var P, Q, aS, aT, R, S, T, U, u, aU, V, aV, v, C, w, x int32
	var W, X, Y, aW, aX, t, i, b, h, aY, aZ, Z, a0, D, aa, E int32
	var ab, ac, F, G, ad, ae, a1, a2, a3, af, ag, ah, ai, aj, y, ak int32
	var z, al, am, l, an, ao, a4, a5, n, ap, aq, a6, ar, as, at, a7 int32
	var a8, o, au, av, a9, ba, p, aw, ax, bb, ay, az, aA, H, aB, bc int32
	var aC, A, aD, aE, q, r, s, aF, aG, f, g, aH, aI, j, I, bd int32
	var aJ, B, J int32
	aK = m.G0
	e = aK - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto u
	case 1:
		goto v
	default:
		J = 0
	}
j:
	m.G0 = e + 16
	return J
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2464(m, l0)
	a = m.M
	J = B
	goto j
a:
	I = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bd == I {
		B = I
		goto d
	}
	aJ = m.G1
	Fn2552(m)
	a = m.M
	Fn2454(m, aJ+38436, j, aJ+1298)
	a = m.M
	B = I
	goto d
b:
	if g == 0 {
		j = f
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		j = f
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		j = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = f
	goto a
e:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		f = r
		g = s
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		f = r
		g = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = r
	g = s
	goto b
c:
	h = t
k:
	if i != 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = m.G11
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aY != aZ {
		goto x
	}
	if Z <= h {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(a0+h<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if aa < 1073741824 {
		ac = aa
		F = D
		goto l
	}
	G = D
m:
	y = h + 1
	ak = G
y:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	if z == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
z:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	n = m.Env.PyObject_VectorcallMethod(m, a5, e+8, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if n != 0 {
		goto A
	}
	f = 51
	g = b
	goto b
v:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	if l2 == Y {
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = aX
	i = aW
	b = X
	goto c
u:
	aM = m.G5
	if l2 == aM {
		goto C
	}
	K = 43
	if l2 == 0 {
		j = K
		goto a
	}
	aN = m.G1
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+38840)
	a = m.M
	j = K
	goto a
C:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
D:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	d = m.Env.PyObject_VectorcallMethod(m, aR, e+8, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if d == 0 {
		j = 50
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G11
	if Q == aS {
		goto E
	}
	aT = m.G13
	if Q != aT {
		goto F
	}
E:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R <= 1073741823 {
		goto G
	}
	t = 0
	i = 0
	b = d
	goto c
p:
	if 1073741823 < C {
		t = v
		i = w
		b = x
		goto c
	}
	W = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		t = v
		i = w
		b = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = v
	i = w
	b = x
	goto c
F:
	U = 50
	u = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if u != 0 {
		goto H
	}
	q = d
	r = U
	s = 0
	goto e
G:
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	T = 0
	v = T
	C = S
	w = T
	x = d
	goto p
H:
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	if V == 0 {
		q = d
		r = U
		s = u
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	v = -1
	C = aV
	w = V
	x = u
	goto p
B:
	f = 53
	g = X
	goto b
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		aC = H
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aB + 1
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = bc
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = aC
	goto j
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		B = ah
		goto d
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	B = aj
	goto d
w:
	ad = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ad != 0 {
		y = h
		ak = ad
		goto y
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto f
	}
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = Fn2478(m, ae, a2)
	a = m.M
	if a3 != 0 {
		goto K
	}
	f = 50
	g = b
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
	G = F
	goto m
x:
	if Z <= h {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		G = E
		goto m
	}
	ac = ab
	F = E
	goto l
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = Fn2559(m, n, a6)
	a = m.M
	if !(0 <= ar) {
		q = n
		r = 51
		s = b
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if ar == 0 {
		h = y
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = m.G5
	if a7 == a8 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = au + 1
L:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	p = m.Env.PyObject_VectorcallMethod(m, ba, e+8, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if p != 0 {
		goto M
	}
	f = 52
	g = b
	goto b
i:
	goto I
M:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = Fn2559(m, p, bb)
	a = m.M
	if !(0 <= ay) {
		q = p
		r = 52
		s = b
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if ay == 0 {
		h = y
		goto k
	}
	goto i
	goto i
}
func Fn3034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ap, b, H, l, I, s, J, t, K, u, L, v, aq, ar, w int32
	var N, x, O, y, P, n, as, at, au, z, av, aw, Q, R, A, B int32
	var ax, C, D, e, f, ay, az, aA, aB, S, g, h, c, E, T, F int32
	var aC, aD, d, U, aE, aF, V, W, X, Y, Z, aa, ab, i, ac, ad int32
	var ae, af, ag, ah, j, o, aG, aH, aI, p, ai, aj, q, ak, al, r int32
	var am, an, ao, k int32
	var aJ, aK int64
	_, _ = au, aI
	G = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	H = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	if l3 == G {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 75733
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, n+106450, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ao = m.G1
	Fn2925(m, ao+75529, 172, ao+873)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 75733
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+106450, b+32)
	a = m.M
	goto b
t:
	j = f + 2
	goto a
u:
	j = f + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		F = E
		goto w
	}
	T = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	F = T
w:
	aC = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aD = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[46])))
	if d == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
y:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[47])))
	V = m.Env.PyObject_VectorcallMethod(m, aF, b+80, int32(-2147483645), d)
	a = m.M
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
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if V == 0 {
		goto f
	}
	i = V
z:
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
	if h == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		k = i
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		k = i
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
p:
	Q = 3
	R = l2 & Q
	if R == Q {
		D = l2
		goto A
	}
	A = b + 64 + l2<<2
	B = 0
B:
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if ax == 0 {
		goto v
	}
	C = B + 1
	if R^C != 3 {
		A = A + 4
		B = C
		goto B
	}
	D = l2 + C
A:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 64 + D<<2
	f = D
C:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay == 0 {
		j = f
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if az != 0 {
		goto D
	}
	j = f + 1
	goto a
q:
	z = 0
	av = m.G1
	aw = Fn3010(m, l3, I, b+80, z, b+64, l2, l, av+75733, z)
	a = m.M
	if aw < z {
		goto b
	}
	goto p
j:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	v = 0
	aq = m.G1
	ar = Fn3010(m, l3, I, b+80, v, b+64, l2, l, aq+75733, v)
	a = m.M
	if ar < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto l
D:
	aA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aB == 0 {
		goto u
	}
	S = f + 4
	if S != 3 {
		e = e + 16
		f = S
		goto C
	}
	goto e
f:
	ab = m.G1
	Fn2925(m, ab+75529, 191, ab+873)
	a = m.M
	i = 0
	goto z
x:
	if 1073741823 < F {
		goto f
	}
	aa = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, b, y, e, k, l, f, g, n, h, z, o, A, c, p, q int32
	var d, B, r, s, i, t, C, u, v, D, w, E, F, G, H, j int32
	_ = G
	x = m.G0
	b = x - 32
	m.G0 = b
	y = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if y == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, z, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	B = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if B == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if C == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn3763(m, r, l1, e, b+20)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 17895
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, w+107026, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn3797(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, r, s, t, u, v, w, x, y, z, A, B, d, C, D int32
	var E, F, G, H, I, e, J, K, L, f, N, O, P, g, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, h, ao, ap, aq, i, ar, as, at, j, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, k, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, c int32
	var b1, l, b2, b3, n, o, p int32
	b = m.Env.X_PyDict_NewPresized(m, int32(39))
	a = m.M
	if b == 0 {
		goto b
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	w = m.G14
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[50])))
	A = m.G5
	B = m.Env.PyDict_SetItem(m, b, z, A)
	a = m.M
	if B < 0 {
		goto a
	}
	d = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	E = m.Env.PyDict_SetItem(m, b, C, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53])))
	H = m.G5
	I = m.Env.PyDict_SetItem(m, b, G, H)
	a = m.M
	if I < 0 {
		goto a
	}
	e = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	L = m.Env.PyDict_SetItem(m, b, J, K)
	a = m.M
	if L < 0 {
		goto a
	}
	f = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	S = m.Env.PyDict_SetItem(m, b, Q, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[60])))
	V = m.G5
	W = m.Env.PyDict_SetItem(m, b, U, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[61])))
	Z = m.G5
	aa = m.Env.PyDict_SetItem(m, b, Y, Z)
	a = m.M
	if aa < 0 {
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[62])))
	ad = m.G5
	ae = m.Env.PyDict_SetItem(m, b, ac, ad)
	a = m.M
	if ae < 0 {
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[63])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = m.Env.PyDict_SetItem(m, b, ag, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64])))
	am = m.G26
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	aq = m.Env.PyDict_SetItem(m, b, ao, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	i = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	aw = m.Env.PyDict_SetItem(m, b, au, av)
	a = m.M
	if aw < 0 {
		goto a
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[71])))
	az = m.G5
	aA = m.Env.PyDict_SetItem(m, b, ay, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[72])))
	aD = m.G5
	aE = m.Env.PyDict_SetItem(m, b, aC, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[73])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[74])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[75])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[76])))
	aT = m.G5
	aU = m.Env.PyDict_SetItem(m, b, aS, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[77])))
	aX = m.G5
	aY = m.Env.PyDict_SetItem(m, b, aW, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[78])))
	a1 = m.G5
	a2 = m.Env.PyDict_SetItem(m, b, a0, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[79])))
	a5 = m.G5
	a6 = m.Env.PyDict_SetItem(m, b, a4, a5)
	a = m.M
	if a6 < 0 {
		goto a
	}
	k = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	a9 = m.Env.PyDict_SetItem(m, b, a7, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[81])))
	bc = m.G26
	bd = m.Env.PyDict_SetItem(m, b, bb, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[82])))
	bg = m.G5
	bh = m.Env.PyDict_SetItem(m, b, bf, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[83])))
	bk = m.G5
	bl = m.Env.PyDict_SetItem(m, b, bj, bk)
	a = m.M
	if bl < 0 {
		goto a
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[84])))
	bo = m.G5
	bp = m.Env.PyDict_SetItem(m, b, bn, bo)
	a = m.M
	if bp < 0 {
		goto a
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[85])))
	bs = m.G5
	bt = m.Env.PyDict_SetItem(m, b, br, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[86])))
	bw = m.G26
	bx = m.Env.PyDict_SetItem(m, b, bv, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[87])))
	bA = m.G5
	bB = m.Env.PyDict_SetItem(m, b, bz, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[88])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[89])))
	bJ = m.G26
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[90])))
	bN = m.G5
	bO = m.Env.PyDict_SetItem(m, b, bM, bN)
	a = m.M
	if bO < 0 {
		goto a
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[91])))
	bR = m.G26
	bS = m.Env.PyDict_SetItem(m, b, bQ, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[92])))
	bV = m.G5
	bW = m.Env.PyDict_SetItem(m, b, bU, bV)
	a = m.M
	if bW < 0 {
		goto a
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[93])))
	bZ = m.G5
	b0 = m.Env.PyDict_SetItem(m, b, bY, bZ)
	a = m.M
	if b0 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	b1 = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < l {
		goto c
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = l + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b3
	return c
b:
	p = m.G1
	Fn3811(m, p+87527, 74, p+1634)
	a = m.M
	return 0
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn4935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, av, b, aw, B, C, J, ax, ay, g, r, az, aA, aB, s, K int32
	var o, L, e, N, t, aC, aD, aE, O, P, c, Q, aF, R, k, D int32
	var aG, S, aH, aI, aJ, d, T, U, aK, V, aL, W, aM, aN, h, aO int32
	var X, Y, aP, Z, aQ, aa, aR, aS, l, ab, ac, aT, aU, n, ad, ae int32
	var aV, af, ag, ah, E, ai, aj, u, v, ak, al, p, w, x, am, aW int32
	var F, G, H, an, y, z, ao, ap, i, j, aq, ar, f, A, as, at int32
	var au, q int32
	var aX int64
	_, _ = aB, aE
	I = 0
	av = m.G0
	b = av - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aw = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == I {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 21377
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107070
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, t+106450, b)
	a = m.M
a:
	au = m.G1
	Fn4659(m, au+21350, 198, au+1823)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		q = f
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		q = f
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = f
	goto d
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	w = L
	x = 200
e:
	am = m.G1
	Fn4659(m, am+21350, x, am+1823)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	F = 0
	G = w
	H = aW
t:
	if 1073741823 < H {
		goto k
	}
	an = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if c == 0 {
		i = F
		j = G
		goto f
	}
	y = F
	z = G
u:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		i = y
		j = z
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		i = y
		j = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = y
	j = z
f:
	if j == 0 {
		f = i
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		f = i
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		f = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
	goto b
v:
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
g:
	L = 0
	e = m.Env.PyList_New(m, L)
	a = m.M
	if e != 0 {
		goto r
	}
	N = m.G1
	Fn4659(m, N+21350, 199, N+1823)
	a = m.M
	f = 0
	goto b
i:
	if l2 != 1 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	o = s
	goto g
j:
	ax = m.G1
	ay = Fn4926(m, l3, l1+l2<<2, b+56, b+52, l2, B, ax+21377)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ay < 0 {
		goto v
	}
	if l2 != 0 {
		o = g
		goto g
	}
	if g != 0 {
		o = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 21377
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107070
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+106450, b+32)
	a = m.M
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto j
s:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Q + 1
y:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aF))) = o
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != 0 {
		goto z
	}
	E = 0
A:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai <= 1073741823 {
		goto B
	}
	y = e
	z = E
	goto u
c:
	w = d
	x = p
	goto e
l:
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		p = v
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		p = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = v
	goto c
z:
	k = 0
	D = R
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D <= aG>>1 {
		goto D
	}
	S = D + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+S<<2)))
	d = aI
E:
	if d != 0 {
		goto F
	}
	w = k
	x = 202
	goto e
G:
	E = d
	goto A
D:
	aJ = Fn4936(m, c)
	a = m.M
	d = aJ
	goto E
F:
	if k == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	aK = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[95])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if W == 0 {
		goto H
	}
	aM = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	h = aM
I:
	if h != 0 {
		goto J
	}
	w = d
	x = 203
	goto e
H:
	aN = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	h = aN
	goto I
J:
	aO = m.Env.PyList_Extend(m, e, h)
	a = m.M
	if aO == -1 {
		u = h
		v = 203
		goto l
	}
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
	aP = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[96])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if aa == 0 {
		goto K
	}
	aR = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	l = aR
L:
	ab = 204
	if l == 0 {
		p = ab
		goto c
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	n = Fn4655(m, aU, b+60, -2147483647, ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if n == 0 {
		p = ab
		goto c
	}
	aV = m.Env.PyList_Extend(m, c, n)
	a = m.M
	if aV != -1 {
		goto M
	}
	u = n
	v = 204
	goto l
K:
	aS = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	l = aS
	goto L
M:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != 0 {
		k = d
		D = ah
		goto C
	}
	goto G
B:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	F = e
	G = E
	H = aj
	goto t
}
func Fn6719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, t, u, D, v, aw, ax, e, o, ay, az, aA, p int32
	var E, w, F, G, aB, x, aC, h, H, q, aD, aE, aF, I, J, K int32
	var aG, aH, aI, L, c, r, N, aJ, aK, aL, O, aM, d, aN, aO, y int32
	var z, P, Q, R, S, T, f, i, U, V, j, W, X, Y, Z, aP int32
	var aQ, A, B, aa, ab, ac, ad, ae, g, k, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, l, s, ar, as, at, n int32
	var aR int64
	_, _, _ = aA, aF, aL
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	av = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	if l3 == C {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 41930
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 107070
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+106450, b+16)
	a = m.M
a:
	at = m.G1
	Fn6255(m, at+41566, 269, at+2714)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		n = l
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		n = l
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = l
	goto c
b:
	aq = m.G1
	Fn6255(m, aq+41566, 271, aq+2714)
	a = m.M
	l = 0
	goto j
d:
	r = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if r != 0 {
		goto r
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 40261
	aJ = m.G17
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, N+67446, b)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
t:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto u
	}
	aG = m.G20
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, K, aH)
	a = m.M
	if aI == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	L = Fn6258(m, x)
	a = m.M
	if L == 0 {
		goto b
	}
	c = L
	goto d
v:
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
e:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	x = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[100])))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aB, x, aC)
	a = m.M
	if h == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	c = h
	goto d
h:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	w = p
	goto e
i:
	v = 0
	aw = m.G1
	ax = Fn6687(m, l3, l1+l2<<2, b+72, v, b+68, l2, t, aw+41930, v)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax < v {
		goto v
	}
	if l2 != 0 {
		w = e
		goto e
	}
	if e != 0 {
		w = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 41930
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 107070
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+106450, b+48)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	goto i
r:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		d = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	aM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d = aM
y:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G32
	if aN == aO {
		goto z
	}
	T = b + 76
	f = 0
	i = d
	U = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	V = 0
	j = Fn6235(m, i, T, U, V)
	a = m.M
	if f == V {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if j == 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G32
	if aP == aQ {
		goto B
	}
	ae = -2147483647
	g = 0
	k = c
	af = b + 76
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ag = 0
	ah = Fn6235(m, k, af, ae, ag)
	a = m.M
	if g == ag {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if ah != 0 {
		l = ah
		goto j
	}
	goto b
z:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
D:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
E:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	T = b + 72
	f = z
	i = y
	U = 2
	goto A
B:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
F:
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
G:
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
	ae = 2
	g = B
	k = A
	af = b + 72
	goto C
}
func Fn6884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, F, ao, n, G, t, H, u, I, v, ap, aq, w, J, x int32
	var K, o, ar, as, at, y, au, av, L, z, A, N, aw, O, P, B int32
	var f, g, ax, ay, az, aA, Q, aB, c, d, aC, aD, aE, R, S, T int32
	var aF, U, aG, aH, aI, aJ, h, C, V, W, aK, X, aL, aM, aN, aO int32
	var aP, Y, aQ, Z, aR, i, aS, aa, ab, ac, ad, D, ae, j, aT, E int32
	var p, af, e, ag, ah, k, q, aU, aV, aW, r, ai, aj, s, ak, al int32
	var am, l int32
	var aX int64
	_, _ = at, aW
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aX = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto m
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto n
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 22876
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+106450, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn6255(m, am+22860, 2236, am+2714)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 22876
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, q+106450, b+32)
	a = m.M
	goto b
t:
	k = f + 2
	goto a
u:
	k = f + 3
	goto a
e:
	aB = m.G26
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == d {
		goto o
	}
	aC = m.G14
	if d == aC {
		goto o
	}
	aD = m.G5
	if d != aD {
		goto v
	}
o:
	aE = m.G26
	S = base.B2i32(d == aE)
w:
	if S != 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		j = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	j = c
i:
	if d == 0 {
		e = j
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	E = aT
	p = j
y:
	if 1073741823 < E {
		e = p
		goto f
	}
	af = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		e = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
f:
	if c == 0 {
		l = e
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		l = e
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = e
	goto d
p:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto z
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
A:
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if aw == 0 {
		k = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto A
	}
	B = O
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
B:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if ax == 0 {
		k = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ay != 0 {
		goto C
	}
	k = f + 1
	goto a
q:
	y = 0
	au = m.G1
	av = Fn6687(m, l3, G, b+56, y, b+72, l2, n, au+22876, y)
	a = m.M
	if av < y {
		goto b
	}
	goto p
m:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	ap = m.G1
	aq = Fn6687(m, l3, G, b+56, v, b+72, l2, n, ap+22876, v)
	a = m.M
	if aq < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto n
C:
	az = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aA == 0 {
		goto u
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto B
	}
	goto e
j:
	ae = m.G1
	Fn6255(m, ae+22860, D, ae+2714)
	a = m.M
	j = 0
	goto i
v:
	R = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= R {
		S = R
		goto w
	}
	D = 2237
	goto j
x:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[103])))
	if c == U {
		goto k
	}
	aG = m.G5
	if c == aG {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G33
	if aH != aI {
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = h & 32
	V = int32(uint32(h)>>2) & 7
	if V == 1 {
		goto I
	}
	if V != 2 {
		goto J
	}
	if C == 0 {
		goto K
	}
	if h&64 != 0 {
		goto L
	}
	W = 28
M:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+W))))
	i = aK
g:
	if i == 47 {
		goto k
	}
l:
	ad = Fn6818(m, d, c, 0)
	a = m.M
	if ad != 0 {
		j = ad
		goto i
	}
	D = 2241
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab <= 1073741823 {
		goto N
	}
	e = d
	goto f
H:
	aS = m.Env.PyObject_RichCompare(m, c, U, int32(2))
	a = m.M
	aa = Fn6765(m, aS)
	a = m.M
	if 0 <= aa {
		goto O
	}
	D = 2239
	goto j
J:
	if C == 0 {
		goto P
	}
	if h&64 != 0 {
		goto Q
	}
	Y = 28
R:
	Z = c + Y
S:
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	i = aR
	goto g
K:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	i = aP
	goto g
I:
	if C == 0 {
		goto T
	}
	if h&64 != 0 {
		goto U
	}
	X = 28
V:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+X))))
	i = aL
	goto g
L:
	W = 20
	goto M
T:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	i = aN
	goto g
U:
	X = 20
	goto V
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = aQ
	goto S
Q:
	Y = 20
	goto R
O:
	if aa == 0 {
		goto l
	}
	goto k
N:
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	E = ac
	p = d
	goto y
}
func Fn7266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, an, b, ao, y, z, E, ap, aq, h, p, ar, as, at, q, F int32
	var j, f, r, au, av, aw, G, H, ax, I, ay, J, az, aA, e, K int32
	var aB, L, aC, N, aD, aE, d, O, P, Q, s, aF, aG, c, R, A int32
	var S, T, U, B, aH, V, W, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, t, aT, u, C, X, g, Y, aU, aV, aW, Z, aa, v, w int32
	var k, l, n, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, i, x, al int32
	var am, o int32
	var aX int64
	_, _ = at, aw
	D = 0
	an = m.G0
	b = an - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	ao = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == D {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 19787
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, r+106450, b)
	a = m.M
a:
	aj = m.G1
	Fn7155(m, aj+19698, 84, aj+2472)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		o = i
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		o = i
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = i
	goto c
b:
	ak = m.G1
	Fn7155(m, ak+19698, 85, ak+2472)
	a = m.M
	i = 0
	goto d
s:
	ax = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[105])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if J == 0 {
		goto t
	}
	az = m.T0[J].(func(*base.Module, int32, int32) int32)(m, j, I)
	a = m.M
	e = az
u:
	K = 0
	if e != 0 {
		goto v
	}
	v = K
	w = 0
e:
	k = 0
	l = v
	n = w
w:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if l == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if k == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
x:
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto s
	}
	goto b
k:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	j = q
	goto h
l:
	ap = m.G1
	aq = Fn7261(m, l3, l1+l2<<2, b+56, b+52, l2, y, ap+19787)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aq < 0 {
		goto x
	}
	if l2 != 0 {
		j = h
		goto h
	}
	if h != 0 {
		j = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 19787
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107070
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+106450, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto l
t:
	aA = m.Env.PyObject_GetAttr(m, j, I)
	a = m.M
	e = aA
	goto u
v:
	aB = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[106])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if N == 0 {
		goto A
	}
	aD = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	d = aD
B:
	if d == 0 {
		v = K
		w = e
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
C:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483647), s)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto i
	}
	A = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		T = A
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto i
	}
	T = S
D:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if c != 0 {
		goto E
	}
	v = 0
	w = s
	goto e
A:
	aE = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	d = aE
	goto B
E:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G33
	if B != aH {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V <= 1073741823 {
		goto G
	}
	g = c
j:
	Y = 0
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[108])))
	aW = m.Env.PyDict_SetItem(m, f, aV, g)
	a = m.M
	if Y <= aW {
		goto H
	}
	k = g
	l = Y
	n = 0
	goto w
o:
	if 1073741823 < C {
		g = u
		goto j
	}
	X = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		g = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
	goto j
F:
	aI = m.G27
	if B != aI {
		goto I
	}
	aJ = m.G27
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aL
p:
	if t == 0 {
		v = c
		w = s
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t
	C = aT
	goto o
G:
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	u = c
	C = W
	goto o
I:
	aM = m.G25
	if B == aM {
		aN = m.G25
		aO = *(*int32)(unsafe.Add(a, uint32(aN)+44))
		aP = m.T0[aO].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aP
		goto p
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[109])))
	aS = m.Env.PyObject_Format(m, c, aR)
	a = m.M
	t = aS
	goto p
H:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		i = f
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = f
	goto d
}
func Fn7792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, as, b, C, y, D, at, au, e, j, k, E, l, F, av, G int32
	var H, n, aw, z, ax, ay, az, aA, aB, I, J, K, L, o, aC, aD int32
	var aE, d, N, O, P, p, q, g, r, aF, c, aG, Q, s, R, S int32
	var h, T, U, V, W, X, Y, Z, aa, ab, ac, f, t, ad, ae, u int32
	var af, ag, v, ah, ai, A, aj, aH, aI, aJ, aK, aL, ak, al, w, am int32
	var an, x, ao, ap, aq, i int32
	var aM, aN, ar int64
	_, _, _, _ = aw, aA, aE, aL
	B = 0
	as = m.G0
	b = as - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == B {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	D = 0
	at = m.G1
	au = Fn7780(m, l3, l1+l2<<2, b+64, b+80, D, y, at+49283)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au < D {
		goto r
	}
	if e != 0 {
		goto s
	}
	A = b + 64
l:
	aj = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 49283
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, aj+96562, b+48)
	a = m.M
r:
	if e == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	aq = m.G1
	Fn7703(m, aq+49260, 208, aq+2629)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		i = f
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		i = f
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	if ai != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = f
	goto c
m:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	f = ac
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	if q == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if r == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		f = c
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		f = c
		goto b
	}
	ab = d
	ac = c
	goto m
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto h
i:
	T = m.G1
	Fn7703(m, T+49260, 208, T+2629)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		f = 0
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	W = 0
	if V != 0 {
		f = W
		goto b
	}
	ab = h
	ac = W
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
w:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	r = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	c = m.Env.X_PyObject_GC_New(m, aF)
	a = m.M
	if c == 0 {
		h = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aG = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG + 4408
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(s)
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	if g == s {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 49283
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 29262
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+106450, b+16)
	a = m.M
	goto a
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+152))
	I = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if I != 0 {
		d = I
		goto p
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		h = J
		goto i
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	h = L
	goto i
j:
	if l2 != 0 {
		goto k
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 49283
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, z+96562, b)
	a = m.M
	goto a
s:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		A = b + 64 | 4
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		A = b + 64 | 8
		goto l
	}
	E = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118])))
	if F < 1 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if av != 68 {
		goto q
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[118]))) = H
	n = *(*int32)(unsafe.Add(a, uint32(G+972852+H<<2)+1164))
	base.MemoryFill(m, n, int32(0), int32(68))
	aw = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	d = n
	goto p
}
func Fn7912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if S == 0 {
		goto v
	}
	T = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, S, l2)
	a = m.M
	if T != 0 {
		b = T
		goto a
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if U == 0 {
		goto w
	}
	V = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, U, l2)
	a = m.M
	if V != 0 {
		b = V
		goto a
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if W == 0 {
		goto x
	}
	X = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, W, l2)
	a = m.M
	if X != 0 {
		b = X
		goto a
	}
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if Y == 0 {
		goto y
	}
	Z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Y, l2)
	a = m.M
	if Z != 0 {
		b = Z
		goto a
	}
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if aa == 0 {
		goto z
	}
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aa, l2)
	a = m.M
	if ab != 0 {
		b = ab
		goto a
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ac == 0 {
		goto A
	}
	ad = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ac, l2)
	a = m.M
	if ad != 0 {
		b = ad
		goto a
	}
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ae == 0 {
		goto B
	}
	af = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ae, l2)
	a = m.M
	if af != 0 {
		b = af
		goto a
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ag == 0 {
		goto C
	}
	ah = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ag, l2)
	a = m.M
	if ah != 0 {
		b = ah
		goto a
	}
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ai == 0 {
		goto D
	}
	aj = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ai, l2)
	a = m.M
	if aj != 0 {
		b = aj
		goto a
	}
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ak == 0 {
		goto E
	}
	al = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ak, l2)
	a = m.M
	if al != 0 {
		b = al
		goto a
	}
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if am == 0 {
		goto F
	}
	an = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, am, l2)
	a = m.M
	if an != 0 {
		b = an
		goto a
	}
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ao == 0 {
		goto G
	}
	ap = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ao, l2)
	a = m.M
	if ap != 0 {
		b = ap
		goto a
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if aq == 0 {
		goto H
	}
	ar = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aq, l2)
	a = m.M
	if ar != 0 {
		b = ar
		goto a
	}
H:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if as == 0 {
		goto I
	}
	at = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, as, l2)
	a = m.M
	if at != 0 {
		b = at
		goto a
	}
I:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if au == 0 {
		goto J
	}
	av = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, au, l2)
	a = m.M
	if av != 0 {
		b = av
		goto a
	}
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if aw == 0 {
		goto K
	}
	ax = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aw, l2)
	a = m.M
	if ax != 0 {
		b = ax
		goto a
	}
K:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ay == 0 {
		goto L
	}
	az = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ay, l2)
	a = m.M
	if az != 0 {
		b = az
		goto a
	}
L:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aA == 0 {
		goto M
	}
	aB = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aA, l2)
	a = m.M
	if aB != 0 {
		b = aB
		goto a
	}
M:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aC == 0 {
		goto N
	}
	aD = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aC, l2)
	a = m.M
	if aD != 0 {
		b = aD
		goto a
	}
N:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aE == 0 {
		goto O
	}
	aF = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aE, l2)
	a = m.M
	if aF != 0 {
		b = aF
		goto a
	}
O:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if aG == 0 {
		goto P
	}
	aH = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aG, l2)
	a = m.M
	if aH != 0 {
		b = aH
		goto a
	}
P:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if aI == 0 {
		goto Q
	}
	aJ = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aI, l2)
	a = m.M
	if aJ != 0 {
		b = aJ
		goto a
	}
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if aK == 0 {
		goto R
	}
	aL = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aK, l2)
	a = m.M
	if aL != 0 {
		b = aL
		goto a
	}
R:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if aM == 0 {
		goto S
	}
	aN = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aM, l2)
	a = m.M
	if aN != 0 {
		b = aN
		goto a
	}
S:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if aO == 0 {
		goto T
	}
	aP = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aO, l2)
	a = m.M
	if aP != 0 {
		b = aP
		goto a
	}
T:
	b = 0
a:
	return b
}
func Fn8394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, G, av, n, H, w, I, x, J, aw, ax, y, K, z, L int32
	var o, ay, az, aA, aB, aC, N, A, B, O, aD, P, Q, C, g, h int32
	var aE, aF, aG, aH, R, S, p, D, E, T, aI, U, V, c, aJ, aK int32
	var W, X, Y, Z, d, F, aa, ab, ac, aL, i, aM, aN, aO, aP, aQ int32
	var q, ad, ae, j, af, ag, ah, ai, aj, ak, e, r, al, am, s, an int32
	var ao, k, t, aR, aS, aT, u, ap, aq, v, ar, as, at, l int32
	var aU, f int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57390
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+106450, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	at = m.G1
	Fn8160(m, at+57364, 300, at+1010)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 57390
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+106450, b+32)
	a = m.M
	goto b
r:
	k = g + 2
	goto a
s:
	k = g + 3
	goto a
e:
	S = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[121])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[122])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aI != 60 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[122]))) = V
	c = *(*int32)(unsafe.Add(a, uint32(U+977188+V<<2)+2536))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aJ = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
v:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
w:
	aL = m.G2
	i = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	q = Fn8352(m, aM, aL+4678, aN, d, aO, aP, aQ)
	a = m.M
	if q == 0 {
		j = d
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		e = q
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae == 0 {
		aj = q
		ak = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = e
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		l = e
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = e
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto x
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
y:
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if aD == 0 {
		k = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto y
	}
	C = P
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = C
	h = b + 72 + C<<2
z:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if aE == 0 {
		k = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aF != 0 {
		goto A
	}
	k = g + 1
	goto a
o:
	aB = m.G1
	aC = Fn8329(m, l3, H, b+56, b+72, l2, n, aB+57390)
	a = m.M
	if aC < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aw = m.G1
	ax = Fn8329(m, l3, H, b+56, b+72, l2, n, aw+57390)
	a = m.M
	if ax < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
A:
	aG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aH == 0 {
		goto s
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto z
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	e = aj
	goto f
h:
	af = m.G1
	Fn8160(m, af+57364, 300, af+1010)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		e = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	ai = 0
	if ah != 0 {
		e = ai
		goto f
	}
	aj = ai
	ak = j
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if W != 0 {
		d = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		j = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	j = Z
	goto h
}
func Fn9024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, F, ao, p, G, v, H, w, I, x, ap, aq, y, J, z int32
	var K, q, ar, as, at, A, au, av, L, B, C, N, aw, O, P, D int32
	var g, h, ax, ay, az, aA, Q, i, j, k, R, aB, aC, c, S, T int32
	var aD, aE, U, V, aF, aG, aH, aI, W, X, Y, Z, aa, d, l, ab int32
	var ac, f, aJ, r, E, ad, e, ae, af, ag, ah, n, s, aK, aL, aM int32
	var t, ai, aj, u, ak, al, am, o int32
	var aN int64
	_, _ = at, aM
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	aN = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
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
	G = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+106450, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	am = m.G1
	Fn8855(m, am+11373, 89, am+1770)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 11383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+106450, b+32)
	a = m.M
	goto c
t:
	n = g + 2
	goto b
u:
	n = g + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	c = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483645), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if c == 0 {
		goto w
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[131])))
	if c != aE {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto y
	}
	e = c
g:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if i == 0 {
		o = e
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		o = e
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		o = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = e
	goto e
m:
	L = (2 - l2) & 3
	if L == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 56 + l2<<2
	N = L
A:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if aw == 0 {
		n = B
		goto b
	}
	O = B + 1
	P = N + -1
	if P != 0 {
		B = O
		C = C + 4
		N = P
		goto A
	}
	D = O
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = D
	h = b + 56 + D<<2
B:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		n = g
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ay != 0 {
		goto C
	}
	n = g + 1
	goto b
q:
	A = 0
	au = m.G1
	av = Fn9016(m, l3, G, b+64, A, b+56, l2, p, au+11383, A)
	a = m.M
	if av < A {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto f
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = 0
	ap = m.G1
	aq = Fn9016(m, l3, G, b+64, x, b+56, l2, p, ap+11383, x)
	a = m.M
	if aq < x {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
C:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aA == 0 {
		goto u
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto B
	}
	goto f
n:
	if 1073741823 < E {
		e = r
		goto g
	}
	ad = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		e = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = r
	goto g
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	r = f
	E = aJ
	goto n
o:
	ac = m.G1
	Fn8855(m, ac+11373, 94, ac+1770)
	a = m.M
	f = 0
	goto a
w:
	ab = m.G1
	Fn8855(m, ab+11373, 91, ab+1770)
	a = m.M
	e = 0
	goto g
x:
	aF = m.G26
	if c == aF {
		goto p
	}
	aG = m.G14
	if c == aG {
		goto p
	}
	aH = m.G5
	if c != aH {
		goto H
	}
p:
	aI = m.G26
	X = base.B2i32(c == aI)
I:
	if X == 0 {
		goto J
	}
	Y = m.G14
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = Y
		goto a
	}
	aa = m.G14
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = aa
	goto a
y:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	r = c
	E = V
	goto n
H:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		goto o
	}
	X = W
	goto I
J:
	d = Fn9025(m, j, i)
	a = m.M
	if d == 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	if l == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto a
}
func Fn9030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, G, am, p, H, v, I, w, J, x, an, ao, y, K, z int32
	var L, q, ap, aq, ar, A, as, at, N, B, C, O, au, P, Q, D int32
	var f, g, av, aw, ax, ay, R, h, i, j, S, az, aA, c, T, U int32
	var aB, aC, V, aD, aE, aF, aG, W, X, Y, d, k, Z, aa, l, aH int32
	var E, r, F, ab, e, ac, ad, ae, af, n, s, aI, aJ, aK, t, ag int32
	var ah, u, ai, aj, ak, o int32
	var aL int64
	_, _ = ar, aK
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto i
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto j
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106450, b)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ak = m.G1
	Fn8855(m, ak+11395, 96, ak+1770)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 11405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+106450, b+32)
	a = m.M
	goto d
u:
	n = f + 2
	goto a
v:
	n = f + 3
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if c == 0 {
		goto x
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[131])))
	if c != aC {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V <= 1073741823 {
		goto z
	}
	e = c
b:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if h == 0 {
		o = e
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		o = e
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		o = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = e
	goto f
m:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto A
	}
	B = l2
	C = b + 56 + l2<<2
	O = N
B:
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if au == 0 {
		n = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto B
	}
	D = P
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	f = D
	g = b + 56 + D<<2
C:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av == 0 {
		n = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aw != 0 {
		goto D
	}
	n = f + 1
	goto a
r:
	A = 0
	as = m.G1
	at = Fn9016(m, l3, H, b+64, A, b+56, l2, p, as+11405, A)
	a = m.M
	if at < A {
		goto d
	}
	goto m
i:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = 0
	an = m.G1
	ao = Fn9016(m, l3, H, b+64, x, b+56, l2, p, an+11405, x)
	a = m.M
	if ao < x {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
D:
	ax = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ax == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ay == 0 {
		goto v
	}
	R = f + 4
	if R != 2 {
		f = R
		g = g + 16
		goto C
	}
	goto g
n:
	if 1073741823 < F {
		e = r
		goto b
	}
	ab = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		e = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = r
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	r = c
	F = E
	goto n
c:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	r = l
	F = aH
	goto n
p:
	aa = m.G1
	Fn8855(m, aa+11395, 101, aa+1770)
	a = m.M
	l = 0
	goto c
x:
	Z = m.G1
	Fn8855(m, Z+11395, 98, Z+1770)
	a = m.M
	e = 0
	goto b
y:
	aD = m.G26
	if c == aD {
		goto q
	}
	aE = m.G14
	if c == aE {
		goto q
	}
	aF = m.G5
	if c != aF {
		goto I
	}
q:
	aG = m.G26
	X = base.B2i32(c == aG)
J:
	if X == 0 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y <= 1073741823 {
		goto L
	}
	e = c
	goto b
z:
	E = V + 1
	goto o
I:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		goto p
	}
	X = W
	goto J
K:
	d = Fn9031(m, i, h)
	a = m.M
	if d == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	if k == 1073741823 {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = d
	goto c
L:
	E = Y + 1
	goto o
}
func Fn9037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, F, ao, p, G, v, H, w, I, x, ap, aq, y, J, z int32
	var K, q, ar, as, at, A, au, av, L, B, C, N, aw, O, P, D int32
	var g, h, ax, ay, az, aA, Q, i, j, k, R, aB, aC, c, S, T int32
	var aD, aE, U, V, aF, aG, aH, aI, W, X, Y, Z, aa, d, l, ab int32
	var ac, f, aJ, r, E, ad, e, ae, af, ag, ah, n, s, aK, aL, aM int32
	var t, ai, aj, u, ak, al, am, o int32
	var aN int64
	_, _ = at, aM
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	aN = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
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
	G = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 71615
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+106450, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	am = m.G1
	Fn8855(m, am+71605, 110, am+1770)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 71615
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+106450, b+32)
	a = m.M
	goto c
t:
	n = g + 2
	goto b
u:
	n = g + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	c = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483645), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if c == 0 {
		goto w
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[131])))
	if c != aE {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto y
	}
	e = c
g:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if i == 0 {
		o = e
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		o = e
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		o = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = e
	goto e
m:
	L = (2 - l2) & 3
	if L == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 56 + l2<<2
	N = L
A:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if aw == 0 {
		n = B
		goto b
	}
	O = B + 1
	P = N + -1
	if P != 0 {
		B = O
		C = C + 4
		N = P
		goto A
	}
	D = O
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = D
	h = b + 56 + D<<2
B:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		n = g
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ay != 0 {
		goto C
	}
	n = g + 1
	goto b
q:
	A = 0
	au = m.G1
	av = Fn9016(m, l3, G, b+64, A, b+56, l2, p, au+71615, A)
	a = m.M
	if av < A {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto f
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = 0
	ap = m.G1
	aq = Fn9016(m, l3, G, b+64, x, b+56, l2, p, ap+71615, x)
	a = m.M
	if aq < x {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
C:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aA == 0 {
		goto u
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto B
	}
	goto f
n:
	if 1073741823 < E {
		e = r
		goto g
	}
	ad = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		e = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = r
	goto g
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	r = f
	E = aJ
	goto n
o:
	ac = m.G1
	Fn8855(m, ac+71605, 115, ac+1770)
	a = m.M
	f = 0
	goto a
w:
	ab = m.G1
	Fn8855(m, ab+71605, 112, ab+1770)
	a = m.M
	e = 0
	goto g
x:
	aF = m.G26
	if c == aF {
		goto p
	}
	aG = m.G14
	if c == aG {
		goto p
	}
	aH = m.G5
	if c != aH {
		goto H
	}
p:
	aI = m.G26
	X = base.B2i32(c == aI)
I:
	if X != 0 {
		goto J
	}
	Y = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = Y
		goto a
	}
	aa = m.G26
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = aa
	goto a
y:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	r = c
	E = V
	goto n
H:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		goto o
	}
	X = W
	goto I
J:
	d = Fn9031(m, j, i)
	a = m.M
	if d == 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	if l == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto a
}
func Fn9038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, G, am, p, H, v, I, w, J, x, an, ao, y, K, z int32
	var L, q, ap, aq, ar, A, as, at, N, B, C, O, au, P, Q, D int32
	var f, g, av, aw, ax, ay, R, h, i, j, S, az, aA, c, T, U int32
	var aB, aC, V, aD, aE, aF, aG, W, X, Y, d, k, Z, aa, l, aH int32
	var E, r, F, ab, e, ac, ad, ae, af, n, s, aI, aJ, aK, t, ag int32
	var ah, u, ai, aj, ak, o int32
	var aL int64
	_, _ = ar, aK
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto i
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto j
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 71571
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106450, b)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ak = m.G1
	Fn8855(m, ak+71561, 117, ak+1770)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 71571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+106450, b+32)
	a = m.M
	goto d
u:
	n = f + 2
	goto a
v:
	n = f + 3
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if c == 0 {
		goto x
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[131])))
	if c != aC {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V <= 1073741823 {
		goto z
	}
	e = c
b:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if h == 0 {
		o = e
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		o = e
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		o = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = e
	goto f
m:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto A
	}
	B = l2
	C = b + 56 + l2<<2
	O = N
B:
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if au == 0 {
		n = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto B
	}
	D = P
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	f = D
	g = b + 56 + D<<2
C:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av == 0 {
		n = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aw != 0 {
		goto D
	}
	n = f + 1
	goto a
r:
	A = 0
	as = m.G1
	at = Fn9016(m, l3, H, b+64, A, b+56, l2, p, as+71571, A)
	a = m.M
	if at < A {
		goto d
	}
	goto m
i:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = 0
	an = m.G1
	ao = Fn9016(m, l3, H, b+64, x, b+56, l2, p, an+71571, x)
	a = m.M
	if ao < x {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
D:
	ax = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ax == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ay == 0 {
		goto v
	}
	R = f + 4
	if R != 2 {
		f = R
		g = g + 16
		goto C
	}
	goto g
n:
	if 1073741823 < F {
		e = r
		goto b
	}
	ab = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		e = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = r
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	r = c
	F = E
	goto n
c:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	r = l
	F = aH
	goto n
p:
	aa = m.G1
	Fn8855(m, aa+71561, 122, aa+1770)
	a = m.M
	l = 0
	goto c
x:
	Z = m.G1
	Fn8855(m, Z+71561, 119, Z+1770)
	a = m.M
	e = 0
	goto b
y:
	aD = m.G26
	if c == aD {
		goto q
	}
	aE = m.G14
	if c == aE {
		goto q
	}
	aF = m.G5
	if c != aF {
		goto I
	}
q:
	aG = m.G26
	X = base.B2i32(c == aG)
J:
	if X != 0 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y <= 1073741823 {
		goto L
	}
	e = c
	goto b
z:
	E = V + 1
	goto o
I:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		goto p
	}
	X = W
	goto J
K:
	d = Fn9025(m, i, h)
	a = m.M
	if d == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	if k == 1073741823 {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = d
	goto c
L:
	E = Y + 1
	goto o
}
func Fn9040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, F, ao, p, G, v, H, w, I, x, ap, aq, y, J, z int32
	var K, q, ar, as, at, A, au, av, L, B, C, N, aw, O, P, D int32
	var g, h, ax, ay, az, aA, Q, i, j, k, R, aB, aC, c, S, T int32
	var aD, aE, U, V, aF, aG, aH, aI, W, X, Y, Z, aa, d, l, ab int32
	var ac, f, aJ, r, E, ad, e, ae, af, ag, ah, n, s, aK, aL, aM int32
	var t, ai, aj, u, ak, al, am, o int32
	var aN int64
	_, _ = at, aM
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	aN = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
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
	G = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 12467
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+106450, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	am = m.G1
	Fn8855(m, am+12457, 131, am+1770)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 12467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+106450, b+32)
	a = m.M
	goto c
t:
	n = g + 2
	goto b
u:
	n = g + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	c = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483645), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if c == 0 {
		goto w
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[131])))
	if c != aE {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto y
	}
	e = c
g:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if i == 0 {
		o = e
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		o = e
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		o = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = e
	goto e
m:
	L = (2 - l2) & 3
	if L == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 56 + l2<<2
	N = L
A:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if aw == 0 {
		n = B
		goto b
	}
	O = B + 1
	P = N + -1
	if P != 0 {
		B = O
		C = C + 4
		N = P
		goto A
	}
	D = O
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = D
	h = b + 56 + D<<2
B:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		n = g
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ay != 0 {
		goto C
	}
	n = g + 1
	goto b
q:
	A = 0
	au = m.G1
	av = Fn9016(m, l3, G, b+64, A, b+56, l2, p, au+12467, A)
	a = m.M
	if av < A {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto f
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = 0
	ap = m.G1
	aq = Fn9016(m, l3, G, b+64, x, b+56, l2, p, ap+12467, x)
	a = m.M
	if aq < x {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
C:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aA == 0 {
		goto u
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto B
	}
	goto f
n:
	if 1073741823 < E {
		e = r
		goto g
	}
	ad = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		e = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = r
	goto g
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	r = f
	E = aJ
	goto n
o:
	ac = m.G1
	Fn8855(m, ac+12457, 136, ac+1770)
	a = m.M
	f = 0
	goto a
w:
	ab = m.G1
	Fn8855(m, ab+12457, 133, ab+1770)
	a = m.M
	e = 0
	goto g
x:
	aF = m.G26
	if c == aF {
		goto p
	}
	aG = m.G14
	if c == aG {
		goto p
	}
	aH = m.G5
	if c != aH {
		goto H
	}
p:
	aI = m.G26
	X = base.B2i32(c == aI)
I:
	if X == 0 {
		goto J
	}
	Y = m.G14
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = Y
		goto a
	}
	aa = m.G14
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = aa
	goto a
y:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	r = c
	E = V
	goto n
H:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		goto o
	}
	X = W
	goto I
J:
	d = Fn9025(m, j, i)
	a = m.M
	if d == 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	if l == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto a
}
func Fn9041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, G, am, p, H, v, I, w, J, x, an, ao, y, K, z int32
	var L, q, ap, aq, ar, A, as, at, N, B, C, O, au, P, Q, D int32
	var f, g, av, aw, ax, ay, R, h, i, j, S, az, aA, c, T, U int32
	var aB, aC, V, aD, aE, aF, aG, W, X, Y, d, k, Z, aa, l, aH int32
	var E, r, F, ab, e, ac, ad, ae, af, n, s, aI, aJ, aK, t, ag int32
	var ah, u, ai, aj, ak, o int32
	var aL int64
	_, _ = ar, aK
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto i
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto j
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 12511
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106450, b)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ak = m.G1
	Fn8855(m, ak+12501, 138, ak+1770)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 12511
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+106450, b+32)
	a = m.M
	goto d
u:
	n = f + 2
	goto a
v:
	n = f + 3
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if c == 0 {
		goto x
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[131])))
	if c != aC {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V <= 1073741823 {
		goto z
	}
	e = c
b:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if h == 0 {
		o = e
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		o = e
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		o = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = e
	goto f
m:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto A
	}
	B = l2
	C = b + 56 + l2<<2
	O = N
B:
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if au == 0 {
		n = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto B
	}
	D = P
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	f = D
	g = b + 56 + D<<2
C:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av == 0 {
		n = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aw != 0 {
		goto D
	}
	n = f + 1
	goto a
r:
	A = 0
	as = m.G1
	at = Fn9016(m, l3, H, b+64, A, b+56, l2, p, as+12511, A)
	a = m.M
	if at < A {
		goto d
	}
	goto m
i:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = 0
	an = m.G1
	ao = Fn9016(m, l3, H, b+64, x, b+56, l2, p, an+12511, x)
	a = m.M
	if ao < x {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
D:
	ax = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ax == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ay == 0 {
		goto v
	}
	R = f + 4
	if R != 2 {
		f = R
		g = g + 16
		goto C
	}
	goto g
n:
	if 1073741823 < F {
		e = r
		goto b
	}
	ab = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		e = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = r
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	r = c
	F = E
	goto n
c:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	r = l
	F = aH
	goto n
p:
	aa = m.G1
	Fn8855(m, aa+12501, 143, aa+1770)
	a = m.M
	l = 0
	goto c
x:
	Z = m.G1
	Fn8855(m, Z+12501, 140, Z+1770)
	a = m.M
	e = 0
	goto b
y:
	aD = m.G26
	if c == aD {
		goto q
	}
	aE = m.G14
	if c == aE {
		goto q
	}
	aF = m.G5
	if c != aF {
		goto I
	}
q:
	aG = m.G26
	X = base.B2i32(c == aG)
J:
	if X == 0 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y <= 1073741823 {
		goto L
	}
	e = c
	goto b
z:
	E = V + 1
	goto o
I:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		goto p
	}
	X = W
	goto J
K:
	d = Fn9031(m, i, h)
	a = m.M
	if d == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	if k == 1073741823 {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = d
	goto c
L:
	E = Y + 1
	goto o
}
func Fn9043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, F, ao, p, G, v, H, w, I, x, ap, aq, y, J, z int32
	var K, q, ar, as, at, A, au, av, L, B, C, N, aw, O, P, D int32
	var g, h, ax, ay, az, aA, Q, i, j, k, R, aB, aC, c, S, T int32
	var aD, aE, U, V, aF, aG, aH, aI, W, X, Y, Z, aa, d, l, ab int32
	var ac, f, aJ, r, E, ad, e, ae, af, ag, ah, n, s, aK, aL, aM int32
	var t, ai, aj, u, ak, al, am, o int32
	var aN int64
	_, _ = at, aM
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	aN = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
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
	G = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 72466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+106450, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	am = m.G1
	Fn8855(m, am+72456, 152, am+1770)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 72466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+106450, b+32)
	a = m.M
	goto c
t:
	n = g + 2
	goto b
u:
	n = g + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	c = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483645), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if c == 0 {
		goto w
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[131])))
	if c != aE {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto y
	}
	e = c
g:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if i == 0 {
		o = e
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		o = e
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		o = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = e
	goto e
m:
	L = (2 - l2) & 3
	if L == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 56 + l2<<2
	N = L
A:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if aw == 0 {
		n = B
		goto b
	}
	O = B + 1
	P = N + -1
	if P != 0 {
		B = O
		C = C + 4
		N = P
		goto A
	}
	D = O
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = D
	h = b + 56 + D<<2
B:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		n = g
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ay != 0 {
		goto C
	}
	n = g + 1
	goto b
q:
	A = 0
	au = m.G1
	av = Fn9016(m, l3, G, b+64, A, b+56, l2, p, au+72466, A)
	a = m.M
	if av < A {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto f
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = 0
	ap = m.G1
	aq = Fn9016(m, l3, G, b+64, x, b+56, l2, p, ap+72466, x)
	a = m.M
	if aq < x {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
C:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aA == 0 {
		goto u
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto B
	}
	goto f
n:
	if 1073741823 < E {
		e = r
		goto g
	}
	ad = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		e = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = r
	goto g
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	r = f
	E = aJ
	goto n
o:
	ac = m.G1
	Fn8855(m, ac+72456, 157, ac+1770)
	a = m.M
	f = 0
	goto a
w:
	ab = m.G1
	Fn8855(m, ab+72456, 154, ab+1770)
	a = m.M
	e = 0
	goto g
x:
	aF = m.G26
	if c == aF {
		goto p
	}
	aG = m.G14
	if c == aG {
		goto p
	}
	aH = m.G5
	if c != aH {
		goto H
	}
p:
	aI = m.G26
	X = base.B2i32(c == aI)
I:
	if X != 0 {
		goto J
	}
	Y = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = Y
		goto a
	}
	aa = m.G26
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = aa
	goto a
y:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	r = c
	E = V
	goto n
H:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		goto o
	}
	X = W
	goto I
J:
	d = Fn9031(m, j, i)
	a = m.M
	if d == 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	if l == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto a
}
func Fn9044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, G, am, p, H, v, I, w, J, x, an, ao, y, K, z int32
	var L, q, ap, aq, ar, A, as, at, N, B, C, O, au, P, Q, D int32
	var f, g, av, aw, ax, ay, R, h, i, j, S, az, aA, c, T, U int32
	var aB, aC, V, aD, aE, aF, aG, W, X, Y, d, k, Z, aa, l, aH int32
	var E, r, F, ab, e, ac, ad, ae, af, n, s, aI, aJ, aK, t, ag int32
	var ah, u, ai, aj, ak, o int32
	var aL int64
	_, _ = ar, aK
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto i
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto j
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 72444
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106450, b)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ak = m.G1
	Fn8855(m, ak+72434, 159, ak+1770)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 72444
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+106450, b+32)
	a = m.M
	goto d
u:
	n = f + 2
	goto a
v:
	n = f + 3
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if c == 0 {
		goto x
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[131])))
	if c != aC {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V <= 1073741823 {
		goto z
	}
	e = c
b:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if h == 0 {
		o = e
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		o = e
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		o = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = e
	goto f
m:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto A
	}
	B = l2
	C = b + 56 + l2<<2
	O = N
B:
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if au == 0 {
		n = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto B
	}
	D = P
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	f = D
	g = b + 56 + D<<2
C:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av == 0 {
		n = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aw != 0 {
		goto D
	}
	n = f + 1
	goto a
r:
	A = 0
	as = m.G1
	at = Fn9016(m, l3, H, b+64, A, b+56, l2, p, as+72444, A)
	a = m.M
	if at < A {
		goto d
	}
	goto m
i:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = 0
	an = m.G1
	ao = Fn9016(m, l3, H, b+64, x, b+56, l2, p, an+72444, x)
	a = m.M
	if ao < x {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
D:
	ax = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ax == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ay == 0 {
		goto v
	}
	R = f + 4
	if R != 2 {
		f = R
		g = g + 16
		goto C
	}
	goto g
n:
	if 1073741823 < F {
		e = r
		goto b
	}
	ab = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		e = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = r
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	r = c
	F = E
	goto n
c:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	r = l
	F = aH
	goto n
p:
	aa = m.G1
	Fn8855(m, aa+72434, 164, aa+1770)
	a = m.M
	l = 0
	goto c
x:
	Z = m.G1
	Fn8855(m, Z+72434, 161, Z+1770)
	a = m.M
	e = 0
	goto b
y:
	aD = m.G26
	if c == aD {
		goto q
	}
	aE = m.G14
	if c == aE {
		goto q
	}
	aF = m.G5
	if c != aF {
		goto I
	}
q:
	aG = m.G26
	X = base.B2i32(c == aG)
J:
	if X != 0 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y <= 1073741823 {
		goto L
	}
	e = c
	goto b
z:
	E = V + 1
	goto o
I:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		goto p
	}
	X = W
	goto J
K:
	d = Fn9025(m, i, h)
	a = m.M
	if d == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	if k == 1073741823 {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = d
	goto c
L:
	E = Y + 1
	goto o
}
func Fn9623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, as, b, at, w, x, E, au, av, g, p, aw, ax, ay, q, F int32
	var c, az, aA, G, aB, H, aC, aD, r, aE, aF, aG, I, J, aH, aI int32
	var d, aJ, aK, aL, aM, K, L, N, O, y, h, P, aN, Q, aO, z int32
	var aP, j, R, S, aQ, aR, aS, T, e, aT, aU, A, B, U, V, W int32
	var X, k, i, Y, Z, aV, aW, s, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, t, u, aj, ak, al, aX, l, C, n, am, an, ao, f, v, ap int32
	var aq, ar, o int32
	var aY int64
	_, _ = ay, aG
	D = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	at = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	if l3 == D {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 46020
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+106450, b)
	a = m.M
a:
	ar = m.G1
	Fn9539(m, ar+46014, 138, ar+2456)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
d:
	if d == 0 {
		goto s
	}
	aJ = m.G26
	if c == aJ {
		goto k
	}
	aK = m.G14
	if c == aK {
		goto k
	}
	aL = m.G5
	if c != aL {
		goto t
	}
k:
	aM = m.G26
	O = base.B2i32(c == aM)
u:
	if O == 0 {
		goto v
	}
	y = 0
	h = Fn9626(m, c, y, y)
	a = m.M
	if h != 0 {
		goto w
	}
	t = 142
	u = y
e:
	aj = m.G1
	Fn9539(m, aj+46014, t, aj+2456)
	a = m.M
	ak = 0
	al = u
x:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ak
	C = aX
	n = al
y:
	if 1073741823 < C {
		goto l
	}
	am = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if n == 0 {
		f = l
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		f = l
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = f
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		o = f
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		o = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = f
	goto c
z:
	aI = Fn9625(m, c)
	a = m.M
	d = aI
	goto d
A:
	aH = Fn9624(m, c)
	a = m.M
	d = aH
	goto d
B:
	if g == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G11
	if az != aA {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G <= aB>>1 {
		goto A
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+H<<2)))
	d = aD
	goto d
i:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = q
	goto f
j:
	au = m.G1
	av = Fn9618(m, l3, l1+l2<<2, b+64, b+60, l2, w, au+46020)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av < 0 {
		goto B
	}
	if l2 != 0 {
		c = g
		goto f
	}
	if g != 0 {
		c = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 46020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107070
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+106450, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
s:
	N = m.G1
	Fn9539(m, N+46014, 140, N+2456)
	a = m.M
	f = 0
	goto b
t:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto u
	}
	t = 141
	u = K
	goto e
g:
	t = 144
	u = h
	goto e
v:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah <= 1073741823 {
		goto E
	}
	f = d
	goto b
w:
	P = 0
	aN = Fn9627(m, c, P, d)
	a = m.M
	if !(P <= aN) {
		t = 143
		u = h
		goto e
	}
	Q = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[136])))
	z = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[137])))
	aP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aO, z, aP)
	a = m.M
	if j == 0 {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		e = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	e = j
m:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = m.G32
	if aT == aU {
		goto G
	}
	k = e
	i = 0
	Y = b + 68
	Z = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	s = Fn9538(m, k, Y, Z)
	a = m.M
	if i == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if s == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
I:
	ak = h
	al = h
	goto x
F:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto J
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, S, aR)
	a = m.M
	if aS == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	T = Fn9548(m, z)
	a = m.M
	if T == 0 {
		goto g
	}
	e = T
	goto m
G:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
K:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
L:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	k = A
	i = B
	Y = b + 64
	Z = 3
	goto H
E:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	l = d
	C = ai
	n = 0
	goto y
}
func Fn9646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, as, b, at, w, x, E, au, av, g, p, aw, ax, ay, q, F int32
	var c, az, aA, G, aB, H, aC, aD, r, aE, aF, aG, I, J, aH, aI int32
	var d, aJ, aK, aL, aM, K, L, N, O, y, h, P, aN, Q, aO, z int32
	var aP, j, R, S, aQ, aR, aS, T, e, aT, aU, A, B, U, V, W int32
	var X, k, i, Y, Z, aV, aW, s, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, t, u, aj, ak, al, aX, l, C, n, am, an, ao, f, v, ap int32
	var aq, ar, o int32
	var aY int64
	_, _ = ay, aG
	D = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	at = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	if l3 == D {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 5223
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+106450, b)
	a = m.M
a:
	ar = m.G1
	Fn9539(m, ar+5217, 182, ar+2456)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
d:
	if d == 0 {
		goto s
	}
	aJ = m.G26
	if c == aJ {
		goto k
	}
	aK = m.G14
	if c == aK {
		goto k
	}
	aL = m.G5
	if c != aL {
		goto t
	}
k:
	aM = m.G26
	O = base.B2i32(c == aM)
u:
	if O == 0 {
		goto v
	}
	y = 0
	h = Fn9626(m, c, y, y)
	a = m.M
	if h != 0 {
		goto w
	}
	t = 186
	u = y
e:
	aj = m.G1
	Fn9539(m, aj+5217, t, aj+2456)
	a = m.M
	ak = 0
	al = u
x:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ak
	C = aX
	n = al
y:
	if 1073741823 < C {
		goto l
	}
	am = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if n == 0 {
		f = l
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		f = l
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = f
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		o = f
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		o = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = f
	goto c
z:
	aI = Fn9625(m, c)
	a = m.M
	d = aI
	goto d
A:
	aH = Fn9624(m, c)
	a = m.M
	d = aH
	goto d
B:
	if g == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G11
	if az != aA {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G <= aB>>1 {
		goto A
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+H<<2)))
	d = aD
	goto d
i:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = q
	goto f
j:
	au = m.G1
	av = Fn9618(m, l3, l1+l2<<2, b+64, b+60, l2, w, au+5223)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av < 0 {
		goto B
	}
	if l2 != 0 {
		c = g
		goto f
	}
	if g != 0 {
		c = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 5223
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107070
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+106450, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
s:
	N = m.G1
	Fn9539(m, N+5217, 184, N+2456)
	a = m.M
	f = 0
	goto b
t:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto u
	}
	t = 185
	u = K
	goto e
g:
	t = 188
	u = h
	goto e
v:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah <= 1073741823 {
		goto E
	}
	f = d
	goto b
w:
	P = 0
	aN = Fn9627(m, c, P, d)
	a = m.M
	if !(P <= aN) {
		t = 187
		u = h
		goto e
	}
	Q = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[136])))
	z = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[139])))
	aP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aO, z, aP)
	a = m.M
	if j == 0 {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		e = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	e = j
m:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = m.G32
	if aT == aU {
		goto G
	}
	k = e
	i = 0
	Y = b + 68
	Z = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	s = Fn9538(m, k, Y, Z)
	a = m.M
	if i == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if s == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
I:
	ak = h
	al = h
	goto x
F:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto J
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, S, aR)
	a = m.M
	if aS == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	T = Fn9548(m, z)
	a = m.M
	if T == 0 {
		goto g
	}
	e = T
	goto m
G:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
K:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
L:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	k = A
	i = B
	Y = b + 64
	Z = 3
	goto H
E:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	l = d
	C = ai
	n = 0
	goto y
}
func Fn9664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, b, z, A, B, ay, w, x, az, aA, g, aB, C, aC, D, y int32
	var E, aD, F, aE, G, aF, H, aG, aH, aI, I, aJ, J, aK, k, aL int32
	var aM, aN, K, L, l, N, O, P, Q, R, h, i, S, n, T, aO int32
	var U, V, o, aP, aQ, W, X, Y, Z, d, aa, ab, ac, p, q, e int32
	var r, aR, c, aS, ad, s, ae, af, j, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, f, t, aq, ar, u, as, at, au, av, v int32
	var aT, aw int64
	_, _ = aN, aP
	ax = m.G0
	b = ax - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	aT = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	if l2 == 0 {
		goto h
	}
	w = m.Env.PyDict_Size(m, l2)
	a = m.M
	if w <= -1 {
		goto a
	}
	if w == 0 {
		goto h
	}
	x = 0
	az = m.G1
	aA = Fn9618(m, l2, x, b+24, b+40, x, w, az+71947)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA < x {
		goto p
	}
	if g != 0 {
		y = g
		goto q
	}
	aB = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < C {
		goto r
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = C + 1
r:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	y = D
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E != 0 {
		h = y
		i = E
		goto i
	}
	aD = m.G14
	F = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < F {
		goto s
	}
	aE = m.G14
	*(*int32)(unsafe.Add(a, uint32(aE))) = F + 1
s:
	G = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	h = y
	i = G
i:
	S = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[142])))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[143])))
	if T < 1 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aO != 80 {
		goto j
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[143]))) = V
	o = *(*int32)(unsafe.Add(a, uint32(U+988628+V<<2)+728))
	base.MemoryFill(m, o, int32(0), int32(80))
	aP = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	d = o
t:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = i
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
v:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac + 1
w:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	r = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	c = m.Env.X_PyObject_GC_New(m, aR)
	a = m.M
	if c == 0 {
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aS = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS + 5448
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
x:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(s)
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	if e == s {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	if q == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if r == 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		f = c
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		f = c
		goto b
	}
	ao = c
	ap = d
A:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	f = ao
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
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
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= au {
		v = f
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	if av != 0 {
		v = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	v = f
f:
	m.G0 = b + 48
	return v
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
n:
	R = m.G1
	Fn9539(m, R+71941, 330, R+2456)
	a = m.M
	v = 0
	goto f
p:
	if g == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	if A < 0 {
		goto B
	}
	aF = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < H {
		goto C
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = H + 1
C:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = m.G14
	I = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < I {
		goto D
	}
	aJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I + 1
D:
	J = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	aK = m.G5
	h = aK
	i = J
	goto i
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 71947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29262
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, k+106450, b)
	a = m.M
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto k
c:
	ag = m.G1
	Fn9539(m, ag+71941, 330, ag+2456)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		f = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	aj = 0
	if ai != 0 {
		f = aj
		goto b
	}
	ao = aj
	ap = j
	goto A
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	W = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if W != 0 {
		d = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		j = X
		goto c
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	j = Z
	goto c
}
func Fn9816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ap, b, aq, y, z, G, ar, as, j, n, at, au, av, o, H int32
	var e, aw, I, ax, J, ay, p, az, aA, aB, K, L, aC, d, N, O int32
	var aD, aE, aF, aG, P, Q, R, S, T, aH, q, aI, U, aJ, aK, f int32
	var V, aL, W, aM, X, aN, aO, k, Y, Z, aP, aa, aQ, aR, g, r int32
	var aS, ab, aT, ac, aU, aV, c, ad, ae, A, aW, af, ag, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, s, a8, B, t, ah, h, a9, ba int32
	var ai, aj, ak, C, D, E, u, v, w, al, i, x, am, an, ao, l int32
	var bb int64
	_, _ = av, aB
	F = 0
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aq = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == F {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 69944
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+106450, b)
	a = m.M
a:
	ao = m.G1
	Fn9695(m, ao+69934, 161, ao+3039)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
k:
	N = 0
	O = 163
	if d == N {
		C = O
		goto d
	}
	aD = m.G26
	if d == aD {
		goto l
	}
	aE = m.G14
	if d == aE {
		goto l
	}
	aF = m.G5
	if d != aF {
		goto t
	}
l:
	aG = m.G26
	R = base.B2i32(d == aG)
u:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if R == 0 {
		goto v
	}
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[149])))
	if q == 0 {
		goto w
	}
	aJ = m.T0[q].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	f = aJ
x:
	V = 164
	if f == 0 {
		C = V
		goto d
	}
	aL = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[151])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if X == 0 {
		goto y
	}
	aN = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f, W)
	a = m.M
	k = aN
z:
	if k != 0 {
		goto A
	}
	u = 0
	v = f
	w = V
e:
	Fn9681(m, v)
	a = m.M
	Fn9681(m, u)
	a = m.M
	al = m.G1
	Fn9695(m, al+69934, w, al+3039)
	a = m.M
	i = N
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		l = i
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < am {
		l = i
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	if an != 0 {
		l = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = i
	goto b
B:
	aC = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	d = aC
	goto k
C:
	if j == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	aw = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[149])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if J == 0 {
		goto B
	}
	ay = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	d = ay
	goto k
i:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	e = o
	goto f
j:
	ar = m.G1
	as = Fn9797(m, l3, l1+l2<<2, b+64, b+76, l2, y, ar+69944)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if as < 0 {
		goto C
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 69944
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+106450, b+32)
	a = m.M
	goto a
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto j
g:
	u = D
	v = 0
	w = E
	goto e
d:
	D = 0
	E = C
	goto g
t:
	P = 0
	Q = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Q < P {
		u = P
		v = d
		w = O
		goto e
	}
	R = Q
	goto u
v:
	aP = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[150])))
	if q == 0 {
		goto F
	}
	aQ = m.T0[q].(func(*base.Module, int32, int32) int32)(m, e, aa)
	a = m.M
	g = aQ
G:
	r = 166
	if g == 0 {
		C = r
		goto d
	}
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[151])))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ac == 0 {
		goto H
	}
	aU = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, g, ab)
	a = m.M
	c = aU
I:
	if c == 0 {
		D = g
		E = r
		goto g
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
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G33
	if A != aW {
		goto J
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af <= 1073741823 {
		goto K
	}
	h = c
h:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[152])))
	ai = m.Env.PyUnicode_Concat(m, ba, h)
	a = m.M
	if ai == 0 {
		D = h
		E = r
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	i = ai
	goto c
w:
	aK = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	f = aK
	goto x
y:
	aO = m.Env.PyObject_GetAttr(m, f, W)
	a = m.M
	k = aO
	goto z
A:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(Y <= 1073741823) {
		i = k
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		i = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = k
	goto c
F:
	aR = m.Env.PyObject_GetAttr(m, e, aa)
	a = m.M
	g = aR
	goto G
H:
	aV = m.Env.PyObject_GetAttr(m, g, ab)
	a = m.M
	c = aV
	goto I
p:
	if 1073741823 < B {
		h = t
		goto h
	}
	ah = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		h = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = t
	goto h
J:
	aX = m.G27
	if A != aX {
		goto L
	}
	aY = m.G27
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+44))
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = a0
q:
	if s != 0 {
		goto M
	}
	u = 0
	v = c
	w = r
	goto e
K:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	B = ag
	t = c
	goto p
L:
	a1 = m.G25
	if A == a1 {
		a2 = m.G25
		a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
		a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = a4
		goto q
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[153])))
	a7 = m.Env.PyObject_Format(m, c, a6)
	a = m.M
	s = a7
	goto q
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	B = a8
	t = s
	goto p
}
func Fn10436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, B, ap, n, C, t, D, u, E, aq, ar, v, F, w, G int32
	var o, as, at, au, av, aw, H, x, y, I, ax, J, K, z, g, h int32
	var ay, az, aA, aB, L, d, N, f, O, aC, aD, e, P, Q, aE, R int32
	var aF, S, aG, aH, c, T, U, V, W, X, aI, aJ, k, Y, Z, aa int32
	var ab, ac, ad, ae, A, i, af, ag, j, ah, ai, l, p, aK, aL, aM int32
	var q, aj, ak, r, al, am, an, s int32
	var aN int64
	_, _ = au, aM
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aN = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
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
	C = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 4026
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+106450, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	an = m.G1
	Fn10304(m, an+4006, 351, an+2132)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 4026
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+106450, b+32)
	a = m.M
	goto b
u:
	l = g + 2
	goto a
v:
	l = g + 3
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
w:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), O)
	a = m.M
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
	if e == 0 {
		goto x
	}
	aE = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[157])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if S == 0 {
		goto y
	}
	aG = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aG
z:
	if c == 0 {
		goto m
	}
	T = m.Env.PySequence_Contains(m, c, e)
	a = m.M
	if T < 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aI = m.G14
	aJ = m.G26
	if T == 1 {
		goto A
	}
	k = aI
B:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		i = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	i = k
g:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		j = i
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		j = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = i
h:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		s = j
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		s = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = j
	goto f
p:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto C
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
D:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if ax == 0 {
		l = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto D
	}
	z = J
C:
	if uint32(l2+1) < 3 {
		goto d
	}
	g = z
	h = b + 72 + z<<2
E:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay == 0 {
		l = g
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if az != 0 {
		goto F
	}
	l = g + 1
	goto a
r:
	av = m.G1
	aw = Fn10396(m, l3, C, b+56, b+72, l2, n, av+4026)
	a = m.M
	if aw < 0 {
		goto b
	}
	goto p
j:
	if l2 != 2 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto d
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	aq = m.G1
	ar = Fn10396(m, l3, C, b+56, b+72, l2, n, aq+4026)
	a = m.M
	if ar < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto p
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
F:
	aA = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aA == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aB == 0 {
		goto v
	}
	L = g + 4
	if L != 2 {
		g = L
		h = h + 16
		goto E
	}
	goto d
x:
	ae = m.G1
	Fn10304(m, ae+4006, 352, ae+2132)
	a = m.M
	A = 0
	if f == A {
		j = A
		goto h
	}
	i = A
	goto g
y:
	aH = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aH
	goto z
m:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if c == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ad = m.G1
	Fn10304(m, ad+4006, 352, ad+2132)
	a = m.M
	i = 0
	goto g
A:
	k = aJ
	goto B
}
func Fn10947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, H, as, l, I, u, J, v, K, w, at, au, x, L, y int32
	var N, n, av, aw, ax, z, ay, az, O, A, B, P, aA, Q, R, C int32
	var g, h, aB, aC, aD, aE, S, i, d, o, aF, aG, c, D, T, E int32
	var aH, f, U, aI, aJ, p, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var F, af, ag, ah, ai, aK, q, G, aj, e, ak, al, j, r, aL, aM int32
	var aN, s, am, an, t, ao, ap, aq, k int32
	var aO int64
	_, _ = ax, aN
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto i
	}
	I = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 40025
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+106450, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	aq = m.G1
	Fn10735(m, aq+39995, 251, aq+3421)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 40025
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29262
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+106450, b+32)
	a = m.M
	goto c
t:
	j = g + 2
	goto b
u:
	j = g + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[160])))
	c = Fn10727(m, aG, b+60, -2147483647, o)
	a = m.M
	if c == o {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		E = D
		goto v
	}
	T = D + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	E = T
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aH = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[161])))
	if f == 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[162])))
	p = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483647), f)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if p == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad <= 1073741823 {
		goto y
	}
	e = d
g:
	if i == 0 {
		k = e
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		k = e
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		k = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = e
	goto e
o:
	O = (2 - l2) & 3
	if O == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 72 + l2<<2
	P = O
A:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if aA == 0 {
		j = A
		goto b
	}
	Q = A + 1
	R = P + -1
	if R != 0 {
		A = Q
		B = B + 4
		P = R
		goto A
	}
	C = Q
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = C
	h = b + 72 + C<<2
B:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB == 0 {
		j = g
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aC != 0 {
		goto C
	}
	j = g + 1
	goto b
q:
	z = 0
	ay = m.G1
	az = Fn10924(m, l3, I, b+56, z, b+72, l2, l, ay+40025, z)
	a = m.M
	if az < z {
		goto c
	}
	goto o
i:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	at = m.G1
	au = Fn10924(m, l3, I, b+56, w, b+72, l2, l, at+40025, w)
	a = m.M
	if au < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto j
C:
	aD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aD == 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aE == 0 {
		goto u
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto B
	}
	goto f
p:
	if 1073741823 < G {
		e = q
		goto g
	}
	aj = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		e = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = q
	goto g
a:
	ai = m.G1
	Fn10735(m, ai+39995, 252, ai+3421)
	a = m.M
	if d == 0 {
		e = o
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	G = aK
	goto p
w:
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		ag = F
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto a
	}
	ag = af
H:
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
y:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	q = d
	G = ae
	goto p
}
func Fn11038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, D, an, k, E, s, F, t, G, u, ao, ap, v, H, w int32
	var I, l, aq, ar, as, x, at, au, J, y, z, K, av, L, N, A int32
	var e, f, aw, ax, ay, az, O, g, d, aA, aB, aC, P, Q, R, n int32
	var B, aD, aE, aF, S, T, aG, aH, c, U, V, W, aI, aJ, X, Y int32
	var C, Z, aa, ab, ac, h, ad, ae, o, af, ag, i, p, aK, aL, aM int32
	var q, ah, ai, r, aj, ak, al, j int32
	var aN int64
	_, _ = as, aM
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	aN = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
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
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 81598
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+106450, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	al = m.G1
	Fn10735(m, al+81466, 834, al+3421)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 81598
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+106450, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aA = m.G1
	aB = m.G6
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+52889)
	a = m.M
k:
	ac = m.G1
	Fn10735(m, ac+81466, 837, ac+3421)
	a = m.M
	h = 0
u:
	if g == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		j = h
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		j = h
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = h
	goto d
l:
	J = (2 - l2) & 3
	if J == 0 {
		A = l2
		goto v
	}
	y = l2
	z = b + 56 + l2<<2
	K = J
w:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if av == 0 {
		i = y
		goto a
	}
	L = y + 1
	N = K + -1
	if N != 0 {
		y = L
		z = z + 4
		K = N
		goto w
	}
	A = L
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = A
	f = b + 56 + A<<2
x:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw == 0 {
		i = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ax != 0 {
		goto y
	}
	i = e + 1
	goto a
o:
	x = 0
	at = m.G1
	au = Fn10924(m, l3, E, b+64, x, b+56, l2, k, at+81598, x)
	a = m.M
	if au < x {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = 0
	ao = m.G1
	ap = Fn10924(m, l3, E, b+64, u, b+56, l2, k, ao+81598, u)
	a = m.M
	if ap < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto j
y:
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ay == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if az == 0 {
		goto s
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto x
	}
	goto e
t:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = b + 68
	R = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[165])))
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166])))
	if B != aD {
		goto E
	}
	S = 24
F:
	T = *(*int32)(unsafe.Add(a, uint32(n+S)))
	if T == 0 {
		goto m
	}
	aG = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, Q, -2147483646, 0)
	a = m.M
	c = aG
G:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if c == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto h
	}
	C = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		aa = C
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
I:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if X != 0 {
		h = X
		goto u
	}
	goto k
m:
	aH = m.Env.PyObject_VectorcallDict(m, n, Q, int32(-2147483646), int32(0))
	a = m.M
	c = aH
	goto G
E:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aE&8 == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)+28))
	S = aF
	goto F
}
func Fn11043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, e, b, aZ, a0, a1, a2, a3, g, V, a4, a5, a6, s, a7, a8 int32
	var W, X, t, a9, Y, E, u, F, Z, aa, ba, h, G, f, bb, ab int32
	var bc, H, ac, I, ad, ae, J, K, af, n, L, ag, ah, bd, be, bf int32
	var o, ai, aj, ak, al, am, an, i, ao, ap, v, aq, ar, c, as, at int32
	var bg, N, bh, r, au, av, bi, bj, bk, aw, d, bl, ax, bm, ay, bn int32
	var bo, p, az, aA, aB, bp, bq, q, aC, aD, aE, aF, O, aG, aH, aI int32
	var w, aJ, aK, aL, x, y, aM, aN, aO, P, Q, R, S, z, A, B int32
	var C, aP, aQ, j, k, l, aR, aS, aT, aU, aV, aW, T, br, aX, D int32
	var U int32
	_ = a6
	aY = m.G0
	e = aY - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aZ {
	case 0:
		goto z
	case 1:
		goto A
	default:
		U = 0
	}
k:
	m.G0 = e + 16
	return U
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10746(m, l0)
	a = m.M
	U = D
	goto k
a:
	T = 0
	br = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if br == T {
		D = T
		goto b
	}
	aX = m.G1
	Fn10936(m)
	a = m.M
	Fn10735(m, aX+37198, 860, aX+3421)
	a = m.M
	D = T
	goto b
c:
	if l == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if j == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
l:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		j = z
		k = B
		l = C
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		j = z
		k = B
		l = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = z
	k = B
	l = C
	goto c
m:
	if Q == 0 {
		j = P
		k = R
		l = S
		goto c
	}
	z = P
	A = Q
	B = R
	C = S
	goto l
n:
	P = aM
	Q = aN
	R = aO
	S = 0
	goto m
d:
	aM = 0
	aN = x
	aO = y
	goto n
o:
	x = aL
	y = 0
	goto d
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	if v == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
B:
	at = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[168])))
	N = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[169])))
	bh = *(*int32)(unsafe.Add(a, uint32(N)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bg, N, bh)
	a = m.M
	if r == 0 {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		d = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au + 1
	d = r
q:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[170])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto D
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	p = bn
E:
	if p == 0 {
		aM = d
		aN = i
		aO = c
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	aB = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bq, e+4, int32(-2147483645), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		aL = i
		goto o
	}
	O = 0
	aG = Fn10994(m, q, O, O)
	a = m.M
	if aG != 0 {
		goto F
	}
	P = 0
	Q = i
	R = O
	S = q
	goto m
e:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		D = ak
		goto b
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	D = am
	goto b
v:
	ag = m.T0[L].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ag != 0 {
		an = af
		i = n
		ao = ag
		ap = L
		goto p
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		o = n
		goto e
	}
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn10758(m, ah, be)
	a = m.M
	if bf == 0 {
		aL = n
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	o = n
	goto e
i:
	bb = m.G11
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if G != bb {
		goto G
	}
	if ab <= h {
		o = f
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bc+h<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if ac < 1073741824 {
		ae = ac
		J = H
		goto w
	}
	K = H
x:
	an = h + 1
	i = f
	ao = K
	ap = 0
	goto p
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	if l2 == F {
		x = u
		y = F
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa != 0 {
		af = Z
		n = u
		L = aa
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = Z
	G = ba
	f = u
	goto i
z:
	a0 = m.G5
	if l2 == a0 {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	a1 = m.G1
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+38840)
	a = m.M
	goto a
H:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		V = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = V + 98260
		a4 = m.G43
		a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
		a6 = m.Env.PyErr_Format(m, a5, V+10711, e)
		a = m.M
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = m.G11
	if s == a7 {
		goto I
	}
	a8 = m.G13
	if s != a8 {
		goto J
	}
I:
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		h = W
		G = s
		f = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
	h = W
	G = s
	f = g
	goto i
J:
	t = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if t == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a9)+112))
	if Y != 0 {
		af = -1
		n = t
		L = Y
		goto v
	}
	E = 0
	z = E
	A = t
	B = E
	C = E
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
	K = J
	goto x
G:
	if ab <= h {
		o = f
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+h<<2+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		K = I
		goto x
	}
	ae = ad
	J = I
	goto w
C:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto K
	}
	bi = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, av, bj)
	a = m.M
	if bk == 0 {
		x = i
		y = c
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	aw = Fn10742(m, N)
	a = m.M
	if aw == 0 {
		x = i
		y = c
		goto d
	}
	d = aw
	goto q
D:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	p = bo
	goto E
F:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	U = aG
	goto k
}
func Fn11044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, B, an, l, C, r, D, s, E, t, ao, ap, u, F, v int32
	var G, n, aq, ar, as, w, at, au, H, x, y, I, av, J, K, z int32
	var e, f, aw, ax, ay, az, L, c, N, h, aA, O, aB, P, aC, aD int32
	var g, aE, aF, d, Q, R, S, T, U, aG, aH, V, W, A, X, Y int32
	var Z, aa, ab, ac, i, ad, ae, af, ag, j, o, aI, aJ, aK, p, ah int32
	var ai, q, aj, ak, al, k int32
	var aL int64
	_, _ = as, aK
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aL = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57827
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+106450, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	al = m.G1
	Fn10735(m, al+57799, 862, al+3421)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 57827
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+106450, b+32)
	a = m.M
	goto c
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
t:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aA = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[175])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if P == 0 {
		goto u
	}
	aC = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	g = aC
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), int32(0))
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
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if d == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	V = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto h
	}
	A = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		Y = A
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto h
	}
	Y = X
y:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if V == 0 {
		goto b
	}
	i = V
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if h == 0 {
		k = i
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		k = i
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		k = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = i
	goto e
n:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto A
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
B:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == 0 {
		j = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto B
	}
	z = J
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = z
	f = b + 72 + z<<2
C:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw == 0 {
		j = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ax != 0 {
		goto D
	}
	j = e + 1
	goto a
o:
	w = 0
	at = m.G1
	au = Fn10924(m, l3, C, b+56, w, b+72, l2, l, at+57827, w)
	a = m.M
	if au < w {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto f
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ao = m.G1
	ap = Fn10924(m, l3, C, b+56, t, b+72, l2, l, ao+57827, t)
	a = m.M
	if ap < t {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
D:
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ay == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if az == 0 {
		goto s
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto C
	}
	goto f
u:
	aD = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	g = aD
	goto v
b:
	ac = m.G1
	Fn10735(m, ac+57799, 863, ac+3421)
	a = m.M
	i = 0
	goto z
w:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn12091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, G, as, l, H, x, I, y, J, at, au, z, K, A, L int32
	var n, av, aw, ax, ay, az, N, B, C, O, aA, P, Q, D, f, g int32
	var aB, aC, aD, aE, R, c, S, aF, aG, aH, o, T, E, U, F, aI int32
	var aJ, V, d, h, W, X, aK, aL, Y, Z, aa, ab, ac, i, ad, ae int32
	var af, ag, ah, aM, p, q, r, s, ai, aj, e, t, ak, al, j, u int32
	var aN, aO, aP, v, am, an, w, ao, ap, aq, k int32
	var aQ int64
	_, _ = ax, aP
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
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
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 96136
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+106450, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn11792(m, aq+96075, 588, aq+1278)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 96136
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+106450, b+32)
	a = m.M
	goto b
v:
	j = f + 2
	goto a
w:
	j = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&1 != 0 {
		goto x
	}
	aH = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[180])))
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		p = o
		q = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
	p = o
	q = c
k:
	if q == 0 {
		e = p
		goto h
	}
	r = p
	s = q
y:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		e = r
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		e = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = r
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		k = e
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		k = e
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
l:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
A:
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if aA == 0 {
		j = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto A
	}
	D = P
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = D
	g = b + 72 + D<<2
B:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if aB == 0 {
		j = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aC != 0 {
		goto C
	}
	j = f + 1
	goto a
s:
	ay = m.G1
	az = Fn11978(m, l3, H, b+56, b+72, l2, l, ay+96136)
	a = m.M
	if az < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	at = m.G1
	au = Fn11978(m, l3, H, b+56, b+72, l2, l, at+96136)
	a = m.M
	if au < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto j
C:
	aD = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aD == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aE == 0 {
		goto w
	}
	R = f + 4
	if R != 2 {
		f = R
		g = g + 16
		goto B
	}
	goto e
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		F = E
		goto H
	}
	U = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	F = U
H:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G27
	if aI != aJ {
		goto I
	}
	if 1073741823 < F {
		d = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	d = c
m:
	h = Fn12092(m, d, S)
	a = m.M
	if h == 0 {
		i = d
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, aL, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if Y != 0 {
		r = Y
		s = c
		goto y
	}
f:
	ah = m.G1
	Fn11792(m, ah+96075, 591, ah+1278)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = 0
	q = aM
	goto k
n:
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
	if i == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
I:
	V = m.Env.PyNumber_Long(m, c)
	a = m.M
	if V != 0 {
		d = V
		goto m
	}
	i = 0
	goto n
}
func Fn12239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ai, b, aj, x, y, B, ak, al, h, r, am, an, ao, s, C int32
	var d, i, ap, aq, ar, t, as, at, au, D, E, F, G, H, u, z int32
	var av, aw, ax, I, J, ay, az, e, K, L, aA, N, aB, O, aC, aD int32
	var c, v, P, aE, aF, aG, aH, Q, R, j, S, aI, T, aJ, U, V int32
	var W, g, aK, X, aL, Y, aM, aN, f, w, Z, aa, ab, ac, p, ad int32
	var ae, aO, n, o, k, l, af, ag, ah, q int32
	var aP int64
	_, _ = ao, au
	A = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	aj = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == A {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 55518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107070
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, t+106450, b)
	a = m.M
b:
	ah = m.G1
	Fn11792(m, ah+55494, 2277, ah+1278)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		q = k
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		q = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = k
	goto e
d:
	if o == 0 {
		q = n
		goto e
	}
	k = n
	l = o
	goto c
a:
	ae = m.G1
	Fn11792(m, ae+55494, 2279, ae+1278)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = 0
	o = aO
	goto d
s:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	G = b + 68
	H = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[183])))
	z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[184])))
	if z != av {
		goto u
	}
	I = 24
v:
	J = *(*int32)(unsafe.Add(a, uint32(u+I)))
	if J == 0 {
		goto i
	}
	ay = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, G, -2147483646, 0)
	a = m.M
	e = ay
w:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if e == 0 {
		goto a
	}
	aA = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[185])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if O == 0 {
		goto x
	}
	aC = m.T0[O].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	c = aC
y:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto z
	}
	if 1073741823 < v {
		goto k
	}
	P = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aE = m.G26
	if c == aE {
		goto l
	}
	aF = m.G14
	if c == aF {
		goto l
	}
	aG = m.G5
	if c != aG {
		goto A
	}
l:
	aH = m.G26
	R = base.B2i32(c == aH)
B:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if R == 0 {
		goto C
	}
	if 1073741823 < j {
		goto m
	}
	S = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aI = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[186])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if U == 0 {
		goto D
	}
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	if V != 0 {
		g = V
		goto n
	}
	goto a
E:
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto s
	}
	ap = m.G1
	aq = m.G6
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.Env.PyErr_SetString(m, ar, ap+52889)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	d = s
	goto f
h:
	ak = m.G1
	al = Fn11978(m, l3, l1+l2<<2, b+64, b+60, l2, x, ak+55518)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al < 0 {
		goto E
	}
	if l2 != 0 {
		d = h
		goto f
	}
	if h != 0 {
		d = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 55518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, r+106450, b+32)
	a = m.M
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
i:
	az = m.Env.PyObject_VectorcallDict(m, u, G, int32(-2147483646), int32(0))
	a = m.M
	e = az
	goto w
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+85)))
	if aw&8 == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)+28))
	I = ax
	goto v
x:
	aD = m.Env.PyObject_GetAttr(m, e, N)
	a = m.M
	c = aD
	goto y
z:
	if 1073741823 < v {
		goto a
	}
	ad = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
H:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		k = f
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	if p == 1073741823 {
		k = f
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		k = f
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = f
	l = d
	goto c
p:
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
A:
	Q = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if Q < 0 {
		w = c
		goto p
	}
	R = Q
	goto B
n:
	aK = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[185])))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if Y == 0 {
		goto I
	}
	aM = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, g, X)
	a = m.M
	f = aM
J:
	if f != 0 {
		goto H
	}
	w = g
	goto p
D:
	W = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	if W == 0 {
		goto a
	}
	g = W
	goto n
C:
	if 1073741823 < j {
		n = c
		o = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		n = c
		o = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		n = c
		o = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = c
	o = d
	goto d
I:
	aN = m.Env.PyObject_GetAttr(m, g, X)
	a = m.M
	f = aN
	goto J
}
func Fn12260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[187])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[188])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[189])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[187])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[187]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[188]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[188])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[190])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[190]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[187]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[188])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[188])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[188]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn12340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[191])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[192])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[193])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[191])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[191]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[192]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[192])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[194])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[194]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[191]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[192])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[192])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[192]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn12463(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[195])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[196])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[197])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[195])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[195]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[196]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[196])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[198])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[198]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[195]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[196])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[196])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[196]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
