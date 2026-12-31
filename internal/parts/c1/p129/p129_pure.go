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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 47127
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 106951
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+106331, b)
	a = m.M
a:
	av = m.G1
	Fn277(m, av+47123, 242, av+2009)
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
	Fn277(m, as+47123, 244, as+2009)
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
	az = Fn411(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, ay+47127, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 47127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 106951
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+106331, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 13192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 106951
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+106331, b)
	a = m.M
b:
	ar = m.G1
	Fn277(m, ar+13176, 421, ar+2009)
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
	Fn277(m, ao+13176, 427, ao+2009)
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
	av = Fn411(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, au+13192, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 13192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 106951
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+106331, b+32)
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
	aQ = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 29040
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+106331, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 29040
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, n+106331, b+64)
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
	aM = m.Env.PyErr_Format(m, aL, U+96443, b+48)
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
	au = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, A+96443, b)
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
	aJ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 75647
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, n+106331, b)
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
	Fn1332(m, ao+75620, 336, ao+2799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 75647
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29040
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+106331, b+32)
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
	d = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[15])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[16])))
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
	aw = Fn1408(m, l3, I, b+80, z, b+64, l2, l, av+75647, z)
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
	ar = Fn1408(m, l3, I, b+80, v, b+64, l2, l, aq+75647, v)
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
	Fn1332(m, ab+75620, 344, ab+2799)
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
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aR = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68218
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+106331, b)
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
	Fn1914(m, an+68185, 97, an+2217)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 68218
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29040
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+106331, b+32)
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[19])))
	if aD == 0 {
		goto l
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[20])))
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
	Fn1914(m, Q+68185, 99, Q+2217)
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
	aw = Fn2001(m, l3, C, b+56, b+72, l2, n, av+68218)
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
	ar = Fn2001(m, l3, C, b+56, b+72, l2, n, aq+68218)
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
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[21])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[22])))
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
	Fn1914(m, ae+68185, 100, ae+2217)
	a = m.M
	i = 0
	goto f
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
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aL = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 29313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+106331, b)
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
	Fn2071(m, al+29284, 426, al+2406)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 29313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29040
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+106331, b+32)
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
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[25])))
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
	Fn2071(m, ac+29284, h, ac+2406)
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
	au = Fn2161(m, l3, B, b+56, b+72, l2, l, at+29313)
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
	ap = Fn2161(m, l3, B, b+56, b+72, l2, l, ao+29313)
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
	T = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[26])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[27])))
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
	as = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 51523
	aG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	ab = f + 7696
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
	ad = f + 29040
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, f+106331, b)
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
	Fn2071(m, ag+51497, 554, ag+2406)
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
	Fn2071(m, al+51497, 555, al+2406)
	a = m.M
	e = 0
	goto a
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = m.G1
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, aR+71358, b+32)
	a = m.M
	goto i
d:
	ak = m.G1
	Fn2071(m, ak+51497, 556, ak+2406)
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
	aO = m.Env.PyErr_Format(m, aN, aL+10588, b+48)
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
	au = Fn2161(m, l3, l1+l2<<2, b+88, b+104, l2, v, at+51523)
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
	k = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 51523
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 106951
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+106331, b+64)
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
	p = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[30])))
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
	ab = f + 8377
	goto x
y:
	ac = 1
	goto z
A:
	ad = f + 106951
	goto B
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
	aJ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 75647
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, n+106331, b)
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
	Fn2925(m, ao+75443, 172, ao+873)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 75647
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29040
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+106331, b+32)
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
	d = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[33])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[34])))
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
	aw = Fn3010(m, l3, I, b+80, z, b+64, l2, l, av+75647, z)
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
	ar = Fn3010(m, l3, I, b+80, v, b+64, l2, l, aq+75647, v)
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
	Fn2925(m, ab+75443, 191, ab+873)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
	w = m.G14
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37])))
	A = m.G5
	B = m.Env.PyDict_SetItem(m, b, z, A)
	a = m.M
	if B < 0 {
		goto a
	}
	d = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	E = m.Env.PyDict_SetItem(m, b, C, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	H = m.G5
	I = m.Env.PyDict_SetItem(m, b, G, H)
	a = m.M
	if I < 0 {
		goto a
	}
	e = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	L = m.Env.PyDict_SetItem(m, b, J, K)
	a = m.M
	if L < 0 {
		goto a
	}
	f = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	S = m.Env.PyDict_SetItem(m, b, Q, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[47])))
	V = m.G5
	W = m.Env.PyDict_SetItem(m, b, U, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[48])))
	Z = m.G5
	aa = m.Env.PyDict_SetItem(m, b, Y, Z)
	a = m.M
	if aa < 0 {
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[49])))
	ad = m.G5
	ae = m.Env.PyDict_SetItem(m, b, ac, ad)
	a = m.M
	if ae < 0 {
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[50])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = m.Env.PyDict_SetItem(m, b, ag, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[51])))
	am = m.G26
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	aq = m.Env.PyDict_SetItem(m, b, ao, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	i = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	aw = m.Env.PyDict_SetItem(m, b, au, av)
	a = m.M
	if aw < 0 {
		goto a
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[58])))
	az = m.G5
	aA = m.Env.PyDict_SetItem(m, b, ay, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[59])))
	aD = m.G5
	aE = m.Env.PyDict_SetItem(m, b, aC, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[60])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[61])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[62])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[63])))
	aT = m.G5
	aU = m.Env.PyDict_SetItem(m, b, aS, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[64])))
	aX = m.G5
	aY = m.Env.PyDict_SetItem(m, b, aW, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
	a1 = m.G5
	a2 = m.Env.PyDict_SetItem(m, b, a0, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[66])))
	a5 = m.G5
	a6 = m.Env.PyDict_SetItem(m, b, a4, a5)
	a = m.M
	if a6 < 0 {
		goto a
	}
	k = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	a9 = m.Env.PyDict_SetItem(m, b, a7, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[68])))
	bc = m.G26
	bd = m.Env.PyDict_SetItem(m, b, bb, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[69])))
	bg = m.G5
	bh = m.Env.PyDict_SetItem(m, b, bf, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[70])))
	bk = m.G5
	bl = m.Env.PyDict_SetItem(m, b, bj, bk)
	a = m.M
	if bl < 0 {
		goto a
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[71])))
	bo = m.G5
	bp = m.Env.PyDict_SetItem(m, b, bn, bo)
	a = m.M
	if bp < 0 {
		goto a
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72])))
	bs = m.G5
	bt = m.Env.PyDict_SetItem(m, b, br, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[73])))
	bw = m.G26
	bx = m.Env.PyDict_SetItem(m, b, bv, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[74])))
	bA = m.G5
	bB = m.Env.PyDict_SetItem(m, b, bz, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[75])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[76])))
	bJ = m.G26
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[77])))
	bN = m.G5
	bO = m.Env.PyDict_SetItem(m, b, bM, bN)
	a = m.M
	if bO < 0 {
		goto a
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[78])))
	bR = m.G26
	bS = m.Env.PyDict_SetItem(m, b, bQ, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[79])))
	bV = m.G5
	bW = m.Env.PyDict_SetItem(m, b, bU, bV)
	a = m.M
	if bW < 0 {
		goto a
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[80])))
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
	Fn3811(m, p+87408, 74, p+1634)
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
func Fn4448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, G, at, l, H, v, I, w, J, au, av, x, K, y, L int32
	var n, aw, ax, ay, az, aA, N, z, A, O, aB, P, Q, B, e, f int32
	var aC, aD, aE, aF, R, S, o, C, D, T, aG, U, V, g, aH, aI int32
	var W, X, Y, Z, c, aa, ab, aJ, h, aK, aL, aM, aN, aO, p, ac int32
	var ad, E, ae, i, af, F, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 62794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106331, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn4343(m, aq+62760, 66, aq+2051)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 62794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106331, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[83])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[84])))
	if T < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[84]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+941412+V<<2)+728))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	p = Fn4451(m, aK, aJ+2332, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = E
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		d = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn4449(m, l3, H, b+56, b+72, l2, l, az+62794)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4449(m, l3, H, b+56, b+72, l2, l, au+62794)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
h:
	af = m.G1
	Fn4343(m, af+62760, 66, af+2051)
	a = m.M
	F = 0
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = F
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		d = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = F
	goto f
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn4462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, G, at, l, H, v, I, w, J, au, av, x, K, y, L int32
	var n, aw, ax, ay, az, aA, N, z, A, O, aB, P, Q, B, e, f int32
	var aC, aD, aE, aF, R, S, o, C, D, T, aG, U, V, g, aH, aI int32
	var W, X, Y, Z, c, aa, ab, aJ, h, aK, aL, aM, aN, aO, p, ac int32
	var ad, E, ae, i, af, F, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55329
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106331, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn4343(m, aq+55295, 104, aq+2051)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 55329
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106331, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[92])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[93])))
	if T < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[93]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+941412+V<<2)+800))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	p = Fn4451(m, aK, aJ+2334, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = E
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		d = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn4449(m, l3, H, b+56, b+72, l2, l, az+55329)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4449(m, l3, H, b+56, b+72, l2, l, au+55329)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
h:
	af = m.G1
	Fn4343(m, af+55295, 104, af+2051)
	a = m.M
	F = 0
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = F
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		d = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = F
	goto f
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn4766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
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
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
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
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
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
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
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
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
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
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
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
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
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
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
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
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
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
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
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
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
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
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+108))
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
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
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
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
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
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+120))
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
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+124))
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
	am = *(*int32)(unsafe.Add(a, uint32(l0)+128))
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
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+132))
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
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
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
	as = *(*int32)(unsafe.Add(a, uint32(l0)+140))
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
	au = *(*int32)(unsafe.Add(a, uint32(l0)+144))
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
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+148))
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
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+152))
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
	aX = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 21181
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 106951
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, t+106331, b)
	a = m.M
a:
	au = m.G1
	Fn4659(m, au+21154, 198, au+1823)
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
	Fn4659(m, am+21154, x, am+1823)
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
	Fn4659(m, N+21154, 199, N+1823)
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
	ay = Fn4926(m, l3, l1+l2<<2, b+56, b+52, l2, B, ax+21181)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 21181
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 106951
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+106331, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[98])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[99])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[100])))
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
func Fn5028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, l, G, w, H, x, I, av, aw, y, J, z, K int32
	var n, ax, ay, az, aA, aB, L, A, B, N, aC, O, P, C, g, h int32
	var aD, aE, aF, aG, Q, R, o, D, E, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, p, aL, aM, ab, aN, q, ac, ad int32
	var i, ae, af, ag, ah, ai, aj, e, r, ak, al, s, am, an, j, t int32
	var aO, aP, aQ, u, ao, ap, v, aq, ar, as, k int32
	var aR, f int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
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
	G = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 21106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+106331, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	as = m.G1
	Fn4659(m, as+21079, 1216, as+1823)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 21106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+106331, b+32)
	a = m.M
	goto b
r:
	j = g + 2
	goto a
s:
	j = g + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[104])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 64 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[104]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+943348+U<<2)+4040))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aI = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aK = m.G2
	p = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	q = Fn4943(m, aL, aK+2562, aM, d, ab, ab, aN)
	a = m.M
	if q == 0 {
		i = d
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ai = q
		aj = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		k = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		k = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if aC == 0 {
		j = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto x
	}
	C = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = C
	h = b + 72 + C<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD == 0 {
		j = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aE != 0 {
		goto z
	}
	j = g + 1
	goto a
o:
	aA = m.G1
	aB = Fn4926(m, l3, G, b+56, b+72, l2, l, aA+21106)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	av = m.G1
	aw = Fn4926(m, l3, G, b+56, b+72, l2, l, av+21106)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aG == 0 {
		goto s
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ai
	goto f
h:
	ae = m.G1
	Fn4659(m, ae+21079, 1216, ae+1823)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		e = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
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
	aR = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[109])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 41787
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 106951
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+106331, b+16)
	a = m.M
a:
	at = m.G1
	Fn6255(m, at+41423, 269, at+2714)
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
	Fn6255(m, aq+41423, 271, aq+2714)
	a = m.M
	l = 0
	goto j
d:
	r = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if r != 0 {
		goto r
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 40118
	aJ = m.G17
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, N+67398, b)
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
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
	x = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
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
	ax = Fn6687(m, l3, l1+l2<<2, b+72, v, b+68, l2, t, aw+41787, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 41787
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 106951
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+106331, b+48)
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
func Fn6801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aq, b, ar, s, t, A, u, as, at, e, n, au, av, aw, o int32
	var B, d, C, D, ax, v, ay, h, E, p, az, aA, aB, F, G, H int32
	var aC, aD, aE, I, J, f, i, j, K, L, N, O, aF, aG, c, P int32
	var Q, R, S, T, U, V, W, aH, w, aI, k, X, Y, aJ, aK, aL int32
	var Z, g, aM, aN, aa, ab, ac, ad, ae, af, ag, ah, x, ai, aj, ak int32
	var al, am, y, an, q, r, ao, ap, l int32
	var aO int64
	_, _ = aw, aB
	z = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	ar = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == z {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 6542
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 106951
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+106331, b)
	a = m.M
b:
	J = m.G1
	Fn6255(m, J+6526, 1007, J+2714)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		l = q
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = q
	goto c
a:
	am = m.G1
	Fn6255(m, am+6526, 1008, am+2714)
	a = m.M
	y = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == y {
		l = y
		goto c
	}
	q = y
	r = an
	goto h
i:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aG, b+64, int32(-2147483645), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if c == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
w:
	W = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[110])))
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[115])))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aH, w, aI)
	a = m.M
	if k == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		g = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	g = k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if aa == 0 {
		goto a
	}
	q = aa
	r = d
	goto h
q:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto r
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if j == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O == 0 {
		al = j
		goto i
	}
	goto a
d:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto v
	}
	j = f
	goto q
y:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto z
	}
	aC = m.G20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_GivenExceptionMatches(m, H, aD)
	a = m.M
	if aE == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	I = Fn6258(m, v)
	a = m.M
	if I != 0 {
		f = I
		goto d
	}
A:
	j = 0
	goto q
B:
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
e:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
C:
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	v = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[113])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ax, v, ay)
	a = m.M
	if h == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		f = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	f = h
	goto d
f:
	if l2 != 1 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	d = o
	goto e
g:
	u = 0
	as = m.G1
	at = Fn6687(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, as+6542, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at < u {
		goto B
	}
	if l2 != 0 {
		d = e
		goto e
	}
	if e != 0 {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 6542
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 106951
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+106331, b+32)
	a = m.M
	goto b
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto g
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto a
	}
	x = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		aj = x
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai
F:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto a
	}
	al = c
	goto i
x:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto G
	}
	aJ = m.G20
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, Y, aK)
	a = m.M
	if aL == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	Z = Fn6258(m, w)
	a = m.M
	if Z == 0 {
		goto s
	}
	g = Z
	goto m
}
func Fn6802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aq, b, ar, s, t, A, u, as, at, e, n, au, av, aw, o int32
	var B, d, C, D, ax, v, ay, h, E, p, az, aA, aB, F, G, H int32
	var aC, aD, aE, I, J, f, i, j, K, L, N, O, aF, aG, c, P int32
	var Q, R, S, T, U, V, W, aH, w, aI, k, X, Y, aJ, aK, aL int32
	var Z, g, aM, aN, aa, ab, ac, ad, ae, af, ag, ah, x, ai, aj, ak int32
	var al, am, y, an, q, r, ao, ap, l int32
	var aO int64
	_, _ = aw, aB
	z = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	ar = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == z {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 40476
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 106951
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+106331, b)
	a = m.M
b:
	J = m.G1
	Fn6255(m, J+40460, 1011, J+2714)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		l = q
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = q
	goto c
a:
	am = m.G1
	Fn6255(m, am+40460, 1012, am+2714)
	a = m.M
	y = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == y {
		l = y
		goto c
	}
	q = y
	r = an
	goto h
i:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aG, b+64, int32(-2147483645), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if c == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
w:
	W = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[110])))
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[116])))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aH, w, aI)
	a = m.M
	if k == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		g = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	g = k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if aa == 0 {
		goto a
	}
	q = aa
	r = d
	goto h
q:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto r
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if j == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O == 0 {
		al = j
		goto i
	}
	goto a
d:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto v
	}
	j = f
	goto q
y:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto z
	}
	aC = m.G20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_GivenExceptionMatches(m, H, aD)
	a = m.M
	if aE == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	I = Fn6258(m, v)
	a = m.M
	if I != 0 {
		f = I
		goto d
	}
A:
	j = 0
	goto q
B:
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
e:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
C:
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	v = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[113])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ax, v, ay)
	a = m.M
	if h == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		f = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	f = h
	goto d
f:
	if l2 != 1 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	d = o
	goto e
g:
	u = 0
	as = m.G1
	at = Fn6687(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, as+40476, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at < u {
		goto B
	}
	if l2 != 0 {
		d = e
		goto e
	}
	if e != 0 {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 40476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 106951
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+106331, b+32)
	a = m.M
	goto b
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto g
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto a
	}
	x = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		aj = x
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai
F:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto a
	}
	al = c
	goto i
x:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto G
	}
	aJ = m.G20
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, Y, aK)
	a = m.M
	if aL == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	Z = Fn6258(m, w)
	a = m.M
	if Z == 0 {
		goto s
	}
	g = Z
	goto m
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
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aX = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[118])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 22680
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+106331, b)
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
	Fn6255(m, am+22664, 2236, am+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 22680
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29040
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, q+106331, b+32)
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
	av = Fn6687(m, l3, G, b+56, y, b+72, l2, n, au+22680, y)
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
	aq = Fn6687(m, l3, G, b+56, v, b+72, l2, n, ap+22680, v)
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
	Fn6255(m, ae+22664, D, ae+2714)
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
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[119])))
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
func Fn6933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, w, J, x, K, y, aw, ax, z, L, A int32
	var N, n, ay, az, aA, B, aB, aC, O, C, D, P, aD, Q, R, E int32
	var g, h, aE, aF, aG, aH, S, T, o, F, G, U, aI, V, W, c int32
	var aJ, aK, X, Y, Z, aa, d, ab, ac, aL, p, aM, aN, aO, aP, q int32
	var ad, ae, i, af, ag, ah, ai, aj, ak, e, r, al, am, s, an, ao int32
	var j, t, aQ, aR, aS, u, ap, aq, v, ar, as, at, k int32
	var aT, f int64
	_, _, _ = aA, aJ, aS
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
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
	I = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 26671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106331, b)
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
	Fn6255(m, at+26645, 2990, at+2714)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 26671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+106331, b+32)
	a = m.M
	goto b
r:
	j = g + 2
	goto a
s:
	j = g + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[122])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[123])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 60 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[123]))) = W
	c = *(*int32)(unsafe.Add(a, uint32(V+958820+W<<2)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aJ = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
v:
	aL = m.G2
	p = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	q = Fn6723(m, aL+3546, aM, d, aN, aO, aP)
	a = m.M
	if q == 0 {
		i = d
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
		k = e
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		k = e
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD == 0 {
		j = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto x
	}
	E = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = E
	h = b + 72 + E<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if aE == 0 {
		j = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aF != 0 {
		goto z
	}
	j = g + 1
	goto a
o:
	B = 0
	aB = m.G1
	aC = Fn6687(m, l3, I, b+56, B, b+72, l2, l, aB+26671, B)
	a = m.M
	if aC < B {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aw = m.G1
	ax = Fn6687(m, l3, I, b+56, y, b+72, l2, l, aw+26671, y)
	a = m.M
	if ax < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aH == 0 {
		goto s
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	e = aj
	goto f
h:
	af = m.G1
	Fn6255(m, af+26645, 2990, af+2714)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		e = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		e = ai
		goto f
	}
	aj = ai
	ak = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		d = X
		goto t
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
	aX = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[129])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 19591
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 106951
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, r+106331, b)
	a = m.M
a:
	aj = m.G1
	Fn7155(m, aj+19502, 84, aj+2472)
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
	Fn7155(m, ak+19502, 85, ak+2472)
	a = m.M
	i = 0
	goto d
s:
	ax = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[130])))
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
	aq = Fn7261(m, l3, l1+l2<<2, b+56, b+52, l2, y, ap+19591)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 19591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 106951
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+106331, b+32)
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
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[131])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[132])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[133])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[134])))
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
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[136])))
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
	au = Fn7780(m, l3, l1+l2<<2, b+64, b+80, D, y, at+49363)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 49363
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, aj+96443, b+48)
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
	Fn7703(m, aq+49340, 208, aq+2629)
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
	Fn7703(m, T+49340, 208, T+2629)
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
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	r = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 49363
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 29040
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+106331, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 49363
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, z+96443, b)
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
	l = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[143])))
	if F < 1 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if av != 68 {
		goto q
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[143]))) = H
	n = *(*int32)(unsafe.Add(a, uint32(G+972836+H<<2)+1164))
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
func Fn8396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, G, av, n, H, w, I, x, J, aw, ax, y, K, z, L int32
	var o, ay, az, aA, aB, aC, N, A, B, O, aD, P, Q, C, f, g int32
	var aE, aF, aG, aH, R, S, p, D, E, T, aI, U, V, c, aJ, aK int32
	var W, X, Y, Z, d, F, aa, ab, ac, aL, i, aM, aN, aO, aP, aQ int32
	var q, ad, ae, j, af, ag, ah, ai, aj, ak, e, r, al, am, s, an int32
	var ao, k, t, aR, aS, aT, u, ap, aq, v, ar, as, at, l int32
	var aU, h int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 43137
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+106331, b)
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
	Fn8159(m, at+43060, 311, at+1010)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 43137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+106331, b+32)
	a = m.M
	goto b
r:
	k = f + 2
	goto a
s:
	k = f + 3
	goto a
e:
	S = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[146])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[147])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aI != 48 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[147]))) = V
	c = *(*int32)(unsafe.Add(a, uint32(U+977172+V<<2)+2516))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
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
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
w:
	aL = m.G2
	i = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	q = Fn8348(m, aM, aL+4676, aN, d, aO, aP, aQ)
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
	f = C
	g = b + 72 + C<<2
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		k = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto A
	}
	k = f + 1
	goto a
o:
	aB = m.G1
	aC = Fn8325(m, l3, H, b+56, b+72, l2, n, aB+43137)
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
	ax = Fn8325(m, l3, H, b+56, b+72, l2, n, aw+43137)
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
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto s
	}
	R = f + 4
	if R != 2 {
		f = R
		g = g + 16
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
	Fn8159(m, af+43060, 311, af+1010)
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
func Fn8398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, B, ar, n, C, u, D, v, E, as, at, w, F, x, G int32
	var o, au, av, aw, ax, ay, H, y, z, I, az, J, K, A, f, g int32
	var aA, aB, aC, aD, L, aE, N, h, c, aF, O, aG, aH, P, Q, d int32
	var aI, R, aJ, S, aK, aL, T, U, V, e, aM, W, aN, X, aO, aP int32
	var Y, Z, aa, ab, ac, ad, p, q, ae, af, i, ag, j, ah, ai, aj int32
	var ak, k, r, aQ, aR, aS, s, al, am, t, an, ao, ap, l int32
	var aT int64
	_, _ = aw, aS
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aT = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+106331, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ap = m.G1
	Fn8159(m, ap+84511, 331, ap+1010)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29040
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+106331, b+32)
	a = m.M
	goto c
r:
	k = f + 2
	goto a
s:
	k = f + 3
	goto a
f:
	aE = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[155])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if O == 0 {
		goto t
	}
	aG = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, h)
	a = m.M
	P = aG
u:
	Q = 0
	if Q <= P {
		goto v
	}
	i = 332
b:
	ag = m.G1
	Fn8159(m, ag+84511, i, ag+1010)
	a = m.M
	j = Q
j:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if h == 0 {
		l = j
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		l = j
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = j
	goto e
l:
	H = (2 - l2) & 3
	if H == 0 {
		A = l2
		goto w
	}
	y = l2
	z = b + 72 + l2<<2
	I = H
x:
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if az == 0 {
		k = y
		goto a
	}
	J = y + 1
	K = I + -1
	if K != 0 {
		y = J
		z = z + 4
		I = K
		goto x
	}
	A = J
w:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = A
	g = b + 72 + A<<2
y:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA == 0 {
		k = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aB != 0 {
		goto z
	}
	k = f + 1
	goto a
o:
	ax = m.G1
	ay = Fn8325(m, l3, C, b+56, b+72, l2, n, ax+86808)
	a = m.M
	if ay < 0 {
		goto c
	}
	goto l
h:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	as = m.G1
	at = Fn8325(m, l3, C, b+56, b+72, l2, n, as+86808)
	a = m.M
	if at < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto i
z:
	aC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aC == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aD == 0 {
		goto s
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto y
	}
	goto f
t:
	aH = m.Env.PyObject_SetAttr(m, c, N, h)
	a = m.M
	P = aH
	goto u
v:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		i = 333
		goto b
	}
	aI = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[156])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	if S == 0 {
		goto E
	}
	aK = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, c, R, d)
	a = m.M
	T = aK
F:
	if 0 <= T {
		goto G
	}
	p = d
	q = 333
H:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		i = q
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		i = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = q
	goto b
E:
	aL = m.Env.PyObject_SetAttr(m, c, R, d)
	a = m.M
	T = aL
	goto F
G:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		i = 334
		goto b
	}
	aM = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[157])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aN)+76))
	if X == 0 {
		goto I
	}
	aO = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, e)
	a = m.M
	Y = aO
J:
	if 0 <= Y {
		goto K
	}
	p = e
	q = 334
	goto H
I:
	aP = m.Env.PyObject_SetAttr(m, c, W, e)
	a = m.M
	Y = aP
	goto J
K:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		j = ab
		goto j
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	j = ad
	goto j
}
func Fn9014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	aN = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11187
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+106331, b)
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
	Fn8845(m, am+11177, 89, am+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 11187
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+106331, b+32)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[160])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[161])))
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
	av = Fn9006(m, l3, G, b+64, A, b+56, l2, p, au+11187, A)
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
	aq = Fn9006(m, l3, G, b+64, x, b+56, l2, p, ap+11187, x)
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
	Fn8845(m, ac+11177, 94, ac+1770)
	a = m.M
	f = 0
	goto a
w:
	ab = m.G1
	Fn8845(m, ab+11177, 91, ab+1770)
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
	d = Fn9015(m, j, i)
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
func Fn9015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, J, r, K, L, N, i, O, P, Q, s, t, u, R, S, v int32
	var T, h, j, U, w, x, V, y, z, e, A, k, l, n, W, X int32
	var o, B, Y, p, Z, aa, ab, C, D, E, ac, ad, ae, af, ag, ah int32
	var ai, F, aj, G, ak, al, am, an, ao, H, ap, aq, ar, as, at, au int32
	var av, aw, q, ax, ay, c, I, b int32
	var az, aA, f, g float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G25
	if d != J {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G25
	if r != K {
		goto h
	}
	az = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	L = m.G26
	if base.F64_eq(aA, az) != 0 {
		goto b
	}
	b = L
a:
	return b
d:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	return c
f:
	ay = m.G14
	c = ay
	goto d
e:
	ax = m.G26
	if q != 0 {
		c = ax
		goto d
	}
	goto f
b:
	aw = m.G14
	return aw
i:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = au - av
	goto e
c:
	at = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	b = at
	goto a
g:
	S = m.G27
	if d != S {
		goto j
	}
	if l0 == l1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = m.G27
	if v != T {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != j {
		goto l
	}
	e = int32(uint32(h) >> 3)
m:
	if e == 0 {
		goto f
	}
	if e == 1 {
		goto i
	}
	A = e<<2 + 8
	k = l0 + A
	l = l1 + A
	n = e
n:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	o = W - X
	if uint32(n) < 2 {
		q = o
		goto e
	}
	B = -4
	if o == 0 {
		k = k + B
		l = l + B
		n = n + -1
		goto n
	}
	q = o
	goto e
h:
	N = m.G27
	if r != N {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = m.G26
	if base.F64_eq(f, base.F64_convert_i32_s(O*(1-i&3))) != 0 {
		goto b
	}
	b = P
	goto a
o:
	Q = m.G26
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(f)<<1) {
		b = Q
		goto a
	}
	s = i & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	t = m.G26
	if 1 < uint32(s) {
		b = t
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = t
		goto a
	}
q:
	R = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	return R
p:
	u = m.G26
	if s == 0 {
		b = u
		goto a
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		b = u
		goto a
	}
	goto q
j:
	ad = m.G33
	if d != ad {
		goto r
	}
	if l0 == l1 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G33
	if ae != af {
		goto c
	}
	ag = m.G26
	ah = m.G14
	ai = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	if ai != 0 {
		goto s
	}
	F = ag
t:
	return F
k:
	Y = m.G25
	if v != Y {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = m.G26
	if base.F64_ne(g, base.F64_convert_i32_s(Z*(1-p&3))) != 0 {
		b = aa
		goto a
	}
	goto b
l:
	U = m.G26
	w = 3
	x = h & w
	if x != j&w {
		c = U
		goto d
	}
	V = m.G26
	y = 3
	z = int32(uint32(h) >> (uint(y) % 32))
	if base.B2i32(z-int32(uint32(j)>>(uint(y)%32)) != 0)&base.B2i32(x != 1) != 0 {
		c = V
		goto d
	}
	e = z
	goto m
u:
	ab = m.G26
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		b = ab
		goto a
	}
	C = p & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	D = m.G26
	if 1 < uint32(C) {
		b = D
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = D
		goto a
	}
w:
	ac = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	return ac
v:
	E = m.G26
	if C == 0 {
		b = E
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		b = E
		goto a
	}
	goto w
r:
	aj = m.G42
	if d != aj {
		goto x
	}
	if l0 == l1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G42
	if G != ak {
		goto y
	}
	al = Fn9016(m, l0, l1)
	a = m.M
	return al
s:
	F = ah
	goto t
x:
	ao = m.G38
	if d != ao {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = m.G38
	if H != ap {
		goto z
	}
	aq = Fn9018(m, l0, l1)
	a = m.M
	return aq
y:
	am = m.G38
	if G != am {
		goto c
	}
	an = Fn9017(m, l0, l1)
	a = m.M
	return an
z:
	ar = m.G42
	if H != ar {
		goto c
	}
	as = Fn9019(m, l0, l1)
	a = m.M
	return as
}
func Fn9020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11209
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106331, b)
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
	Fn8845(m, ak+11199, 96, ak+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 11209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+106331, b+32)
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
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[160])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[161])))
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
	at = Fn9006(m, l3, H, b+64, A, b+56, l2, p, as+11209, A)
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
	ao = Fn9006(m, l3, H, b+64, x, b+56, l2, p, an+11209, x)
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
	Fn8845(m, aa+11199, 101, aa+1770)
	a = m.M
	l = 0
	goto c
x:
	Z = m.G1
	Fn8845(m, Z+11199, 98, Z+1770)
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
	d = Fn9021(m, i, h)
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
func Fn9027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	aN = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 71594
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+106331, b)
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
	Fn8845(m, am+71584, 110, am+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 71594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+106331, b+32)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[162])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[161])))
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
	av = Fn9006(m, l3, G, b+64, A, b+56, l2, p, au+71594, A)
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
	aq = Fn9006(m, l3, G, b+64, x, b+56, l2, p, ap+71594, x)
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
	Fn8845(m, ac+71584, 115, ac+1770)
	a = m.M
	f = 0
	goto a
w:
	ab = m.G1
	Fn8845(m, ab+71584, 112, ab+1770)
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
	d = Fn9021(m, j, i)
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
func Fn9028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 71550
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106331, b)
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
	Fn8845(m, ak+71540, 117, ak+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 71550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+106331, b+32)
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
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[162])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[161])))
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
	at = Fn9006(m, l3, H, b+64, A, b+56, l2, p, as+71550, A)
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
	ao = Fn9006(m, l3, H, b+64, x, b+56, l2, p, an+71550, x)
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
	Fn8845(m, aa+71540, 122, aa+1770)
	a = m.M
	l = 0
	goto c
x:
	Z = m.G1
	Fn8845(m, Z+71540, 119, Z+1770)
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
	d = Fn9015(m, i, h)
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
func Fn9030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	aN = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 12271
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+106331, b)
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
	Fn8845(m, am+12261, 131, am+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 12271
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+106331, b+32)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[163])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[161])))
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
	av = Fn9006(m, l3, G, b+64, A, b+56, l2, p, au+12271, A)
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
	aq = Fn9006(m, l3, G, b+64, x, b+56, l2, p, ap+12271, x)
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
	Fn8845(m, ac+12261, 136, ac+1770)
	a = m.M
	f = 0
	goto a
w:
	ab = m.G1
	Fn8845(m, ab+12261, 133, ab+1770)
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
	d = Fn9015(m, j, i)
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
func Fn9031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 12315
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106331, b)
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
	Fn8845(m, ak+12305, 138, ak+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 12315
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+106331, b+32)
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
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[163])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[161])))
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
	at = Fn9006(m, l3, H, b+64, A, b+56, l2, p, as+12315, A)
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
	ao = Fn9006(m, l3, H, b+64, x, b+56, l2, p, an+12315, x)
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
	Fn8845(m, aa+12305, 143, aa+1770)
	a = m.M
	l = 0
	goto c
x:
	Z = m.G1
	Fn8845(m, Z+12305, 140, Z+1770)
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
	d = Fn9021(m, i, h)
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
func Fn9033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	aN = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 72371
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+106331, b)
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
	Fn8845(m, am+72361, 152, am+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 72371
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+106331, b+32)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[164])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[161])))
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
	av = Fn9006(m, l3, G, b+64, A, b+56, l2, p, au+72371, A)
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
	aq = Fn9006(m, l3, G, b+64, x, b+56, l2, p, ap+72371, x)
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
	Fn8845(m, ac+72361, 157, ac+1770)
	a = m.M
	f = 0
	goto a
w:
	ab = m.G1
	Fn8845(m, ab+72361, 154, ab+1770)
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
	d = Fn9021(m, j, i)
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
func Fn9034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 72349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106331, b)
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
	Fn8845(m, ak+72339, 159, ak+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 72349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+106331, b+32)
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
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[164])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[161])))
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
	at = Fn9006(m, l3, H, b+64, A, b+56, l2, p, as+72349, A)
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
	ao = Fn9006(m, l3, H, b+64, x, b+56, l2, p, an+72349, x)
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
	Fn8845(m, aa+72339, 164, aa+1770)
	a = m.M
	l = 0
	goto c
x:
	Z = m.G1
	Fn8845(m, Z+72339, 161, Z+1770)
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
	d = Fn9015(m, i, h)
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
func Fn10426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aN = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+106331, b)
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
	Fn10294(m, an+4006, 351, an+2132)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29040
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+106331, b+32)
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[167])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[168])))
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
	aw = Fn10386(m, l3, C, b+56, b+72, l2, n, av+4026)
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
	ar = Fn10386(m, l3, C, b+56, b+72, l2, n, aq+4026)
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
	Fn10294(m, ae+4006, 352, ae+2132)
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
	Fn10294(m, ad+4006, 352, ad+2132)
	a = m.M
	i = 0
	goto g
A:
	k = aJ
	goto B
}
func Fn10937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[170])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39882
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+106331, b)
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
	Fn10725(m, aq+39852, 251, aq+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 39882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29040
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+106331, b+32)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[171])))
	c = Fn10717(m, aG, b+60, -2147483647, o)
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
	f = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[172])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[173])))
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
	az = Fn10914(m, l3, I, b+56, z, b+72, l2, l, ay+39882, z)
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
	au = Fn10914(m, l3, I, b+56, w, b+72, l2, l, at+39882, w)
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
	Fn10725(m, ai+39852, 252, ai+3421)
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
func Fn10977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, am, b, an, x, y, H, z, ao, ap, h, l, aq, ar, as, n int32
	var I, g, at, J, au, K, av, o, aw, ax, ay, L, N, az, c, i int32
	var A, aA, O, P, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, p int32
	var Q, aM, q, B, R, e, aN, S, aO, T, aP, aQ, d, C, aR, U int32
	var V, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, r, a3, D, s int32
	var W, f, E, a4, a5, a6, X, a7, a8, F, Y, Z, aa, ab, ac, ad int32
	var t, u, v, ae, af, ag, ah, ai, j, w, aj, ak, al, k int32
	var a9 int64
	_, _ = as, ay
	G = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	an = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == G {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106951
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+106331, b)
	a = m.M
a:
	al = m.G1
	Fn10725(m, al+90027, 395, al+3421)
	a = m.M
	k = 0
b:
	m.G0 = b + 96
	return k
i:
	i = 0
	if c == i {
		t = i
		u = i
		v = i
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G33
	if A != aA {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto s
	}
	e = c
d:
	aN = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[177])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if T == 0 {
		goto t
	}
	aP = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	d = aP
u:
	if d != 0 {
		goto v
	}
	ad = 0
w:
	t = e
	u = 0
	v = ad
c:
	Fn10682(m, u)
	a = m.M
	Fn10682(m, t)
	a = m.M
	Fn10682(m, v)
	a = m.M
	ae = m.G1
	Fn10725(m, ae+90027, 396, ae+3421)
	a = m.M
	j = i
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		k = j
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		k = j
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = j
	goto b
y:
	az = m.Env.PyObject_GetAttr(m, g, J)
	a = m.M
	c = az
	goto i
z:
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
e:
	at = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[175])))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if K == 0 {
		goto y
	}
	av = m.T0[K].(func(*base.Module, int32, int32) int32)(m, g, J)
	a = m.M
	c = av
	goto i
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	g = n
	goto e
h:
	z = 0
	ao = m.G1
	ap = Fn10914(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, ao+90286, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < z {
		goto z
	}
	if l2 != 0 {
		g = h
		goto e
	}
	if h != 0 {
		g = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106951
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+106331, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
C:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	j = ac
	goto x
l:
	if 1073741823 < B {
		e = q
		goto d
	}
	R = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = q
	goto d
r:
	aB = m.G27
	if A != aB {
		goto D
	}
	aC = m.G27
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+44))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = aE
m:
	if p != 0 {
		goto E
	}
	Q = 0
	t = Q
	u = c
	v = Q
	goto c
s:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	q = c
	B = P
	goto l
D:
	aF = m.G25
	if A == aF {
		aG = m.G25
		aH = *(*int32)(unsafe.Add(a, uint32(aG)+44))
		aI = m.T0[aH].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aI
		goto m
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[176])))
	aL = m.Env.PyObject_Format(m, c, aK)
	a = m.M
	p = aL
	goto m
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p
	B = aM
	goto l
t:
	aQ = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	d = aQ
	goto u
v:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G33
	if C != aR {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U <= 1073741823 {
		goto G
	}
	f = d
f:
	E = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = 25
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = 31
	aa = 2
	ab = 7
	ac = Fn10958(m, b+64, 5, a7+a8+F, Y<<(uint(F)%32)>>(uint(Z)%32)+int32(uint32(Y)>>(uint(aa)%32))&ab|(X<<(uint(F)%32)>>(uint(Z)%32)+int32(uint32(X)>>(uint(aa)%32))&ab))
	a = m.M
	if ac != 0 {
		goto C
	}
	ad = f
	goto w
n:
	if 1073741823 < D {
		f = s
		goto f
	}
	W = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		f = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = s
	goto f
F:
	aS = m.G27
	if C != aS {
		goto H
	}
	aT = m.G27
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = aV
o:
	if r != 0 {
		goto I
	}
	t = e
	u = d
	v = 0
	goto c
G:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	D = V
	s = d
	goto n
H:
	aW = m.G25
	if C == aW {
		aX = m.G25
		aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
		aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = aZ
		goto o
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[176])))
	a2 = m.Env.PyObject_Format(m, d, a1)
	a = m.M
	r = a2
	goto o
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	D = a3
	s = r
	goto n
}
func Fn11028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	aN = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[182])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 81512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+106331, b)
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
	Fn10725(m, al+81380, 834, al+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 81512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29040
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+106331, b+32)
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
	m.Env.PyErr_SetString(m, aC, aA+52997)
	a = m.M
k:
	ac = m.G1
	Fn10725(m, ac+81380, 837, ac+3421)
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
	au = Fn10914(m, l3, E, b+64, x, b+56, l2, k, at+81512, x)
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
	ap = Fn10914(m, l3, E, b+64, u, b+56, l2, k, ao+81512, u)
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
	n = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[183])))
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[184])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[185])))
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
func Fn11033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10736(m, l0)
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
	Fn10926(m)
	a = m.M
	Fn10725(m, aX+37055, 860, aX+3421)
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
	bg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[186])))
	N = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[187])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[188])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[190])))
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
	aG = Fn10984(m, q, O, O)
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
	bf = Fn10748(m, ah, be)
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
	m.Env.PyErr_SetString(m, a3, a1+38697)
	a = m.M
	goto a
H:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		V = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = V + 98141
		a4 = m.G43
		a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
		a6 = m.Env.PyErr_Format(m, a5, V+10539, e)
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
	aw = Fn10732(m, N)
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
func Fn11034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aL = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57779
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+106331, b)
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
	Fn10725(m, al+57751, 862, al+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 57779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29040
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+106331, b+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[193])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[194])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[195])))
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
	au = Fn10914(m, l3, C, b+56, w, b+72, l2, l, at+57779, w)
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
	ap = Fn10914(m, l3, C, b+56, t, b+72, l2, l, ao+57779, t)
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
	Fn10725(m, ac+57751, 863, ac+3421)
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
func Fn11564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, z, ak, l, A, s, B, t, C, al, am, u, D, v, E int32
	var n, an, ao, ap, aq, ar, F, w, x, G, as, H, I, y, e, f int32
	var at, au, av, aw, J, g, c, K, ax, ay, d, L, N, o, az, aA int32
	var aB, aC, O, P, Q, R, aD, aE, S, T, aF, aG, U, V, W, X int32
	var Y, h, Z, i, aa, ab, ac, ad, j, p, aH, aI, aJ, q, ae, af int32
	var r, ag, ah, ai, k int32
	var aK int64
	_, _ = ap, aJ
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto h
	}
	A = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 92214
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+106331, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ai = m.G1
	Fn11440(m, ai+91963, 167, ai+1690)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 92214
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29040
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+106331, b+32)
	a = m.M
	goto c
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	o = 168
	if d == 0 {
		h = o
		goto b
	}
	az = m.G26
	if d == az {
		goto k
	}
	aA = m.G14
	if d == aA {
		goto k
	}
	aB = m.G5
	if d != aB {
		goto w
	}
k:
	aC = m.G26
	P = base.B2i32(d == aC)
x:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if P != 0 {
		goto y
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[199])))
	S = m.Env.PyObject_GetIter(m, aE)
	a = m.M
	if S != 0 {
		i = S
		goto m
	}
	h = 169
b:
	Z = m.G1
	Fn11440(m, Z+91963, h, Z+1690)
	a = m.M
	i = 0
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
	if g == 0 {
		k = i
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		k = i
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		k = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto e
o:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto z
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
A:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		j = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto A
	}
	y = H
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = y
	f = b + 72 + y<<2
B:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		j = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto C
	}
	j = e + 1
	goto a
q:
	aq = m.G1
	ar = Fn11536(m, l3, A, b+56, b+72, l2, l, aq+92214)
	a = m.M
	if ar < 0 {
		goto c
	}
	goto o
h:
	if l2 != 2 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto f
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G1
	am = Fn11536(m, l3, A, b+56, b+72, l2, l, al+92214)
	a = m.M
	if am < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
C:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto u
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto B
	}
	goto f
H:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		h = o
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		h = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = o
	goto b
w:
	O = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if O < 0 {
		goto H
	}
	P = O
	goto x
y:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if U != 0 {
		i = U
		goto m
	}
	h = 171
	goto b
}
func Fn12081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[202])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 96017
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+106331, b)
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
	Fn11782(m, aq+95956, 588, aq+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 96017
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+106331, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[203])))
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
	az = Fn11968(m, l3, H, b+56, b+72, l2, l, ay+96017)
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
	au = Fn11968(m, l3, H, b+56, b+72, l2, l, at+96017)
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
	h = Fn12082(m, d, S)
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
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[204])))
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
	Fn11782(m, ah+95956, 591, ah+1278)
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
func Fn12229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[205])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 55626
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 106951
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, t+106331, b)
	a = m.M
b:
	ah = m.G1
	Fn11782(m, ah+55602, 2277, ah+1278)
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
	Fn11782(m, ae+55602, 2279, ae+1278)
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
	u = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[206])))
	z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[207])))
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
	N = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[208])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[209])))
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
	m.Env.PyErr_SetString(m, ar, ap+52997)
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
	al = Fn11968(m, l3, l1+l2<<2, b+64, b+60, l2, x, ak+55626)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 55626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 106951
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, r+106331, b+32)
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
	X = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[208])))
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
