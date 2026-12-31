//go:build !arm64 && !amd64

package p131

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p130"
	"unsafe"
)

func Fn365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ak, b, al, u, v, D, w, am, an, f, n, ao, ap, aq, o int32
	var E, x, F, ar, y, as, j, G, p, at, au, av, H, I, J, aw int32
	var ax, ay, K, e, az, aA, z, A, L, N, O, P, h, k, Q, R int32
	var c, S, T, U, V, B, aB, W, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, q, d, aN, X, aO, Y, Z, r, s, aa, ab, ac, ad int32
	var ae, i, af, ag, g, t, ah, ai, aj, l int32
	var aP int64
	_, _ = aq, av
	C = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	al = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == C {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 59268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+107279, b)
	a = m.M
a:
	aj = m.G1
	Fn780(m, aj+59241, 111, aj+2244)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		l = g
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		l = g
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		l = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = g
	goto b
d:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		g = i
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		g = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = i
	goto c
k:
	i = 0
	goto d
s:
	ae = m.G1
	Fn780(m, ae+59241, 113, ae+2244)
	a = m.M
	goto k
e:
	ad = m.G1
	Fn780(m, ad+59241, 112, ad+2244)
	a = m.M
	g = 0
	goto c
f:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G32
	if az == aA {
		goto t
	}
	h = 0
	k = e
	Q = b + 68
	R = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn772(m, k, Q, R)
	a = m.M
	if h == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G33
	if B != aB {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		d = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
	d = c
m:
	aN = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = 2
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = Fn935(m, b+64, 3, aO+Y, Z<<25>>31+int32(uint32(Z)>>(uint(Y)%32))&7)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto w
	}
	if 1073741823 < s {
		i = r
		goto d
	}
	aa = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		i = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = r
	goto d
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aw = m.G20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, J, ax)
	a = m.M
	if ay == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn783(m, y)
	a = m.M
	if K == 0 {
		goto e
	}
	e = K
	goto f
z:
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
h:
	F = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	as = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ar, y, as)
	a = m.M
	if j == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = j
	goto f
i:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	x = o
	goto h
j:
	w = 0
	am = m.G1
	an = Fn927(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, am+59268, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < w {
		goto z
	}
	if l2 != 0 {
		x = f
		goto h
	}
	if f != 0 {
		x = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 59268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+107279, b+32)
	a = m.M
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
t:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
C:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
D:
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
	h = A
	k = z
	Q = b + 64
	R = 2
	goto u
v:
	aC = m.G27
	if B != aC {
		goto E
	}
	aD = m.G27
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+44))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = aF
o:
	if q == 0 {
		goto s
	}
	d = q
	goto m
E:
	aG = m.G25
	if B == aG {
		aH = m.G25
		aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
		aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		q = aJ
		goto o
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4])))
	aM = m.Env.PyObject_Format(m, c, aL)
	a = m.M
	q = aM
	goto o
w:
	if 1073741823 < s {
		goto p
	}
	ab = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ac = m.G1
	Fn780(m, ac+59241, 113, ac+2244)
	a = m.M
	goto k
}
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aC, b, aD, D, E, O, F, aE, aF, i, v, aG, aH, aI, w int32
	var P, j, Q, e, R, x, aJ, aK, aL, S, T, U, aM, aN, V, W int32
	var y, aO, X, Y, Z, c, G, f, d, aP, aQ, aa, aR, H, ab, I int32
	var ac, ad, J, K, ae, af, aS, aT, aU, ag, ah, ai, aj, z, g, ak int32
	var al, aV, am, aW, an, aX, aY, k, ao, aZ, ap, aq, l, n, r, o int32
	var ar, as, at, au, s, t, av, a0, L, A, B, aw, p, q, ax, ay int32
	var h, C, az, aA, aB, u int32
	var a1 int64
	_, _ = aI, aL
	N = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	aD = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == N {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 16916
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107899
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, x+107279, b)
	a = m.M
a:
	aB = m.G1
	Fn780(m, aB+16790, 162, aB+2244)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		u = h
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < az {
		u = h
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	if aA != 0 {
		u = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = h
	goto c
s:
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aM = m.G11
	if U == aM {
		goto t
	}
	aN = m.G13
	if U != aN {
		goto u
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		W = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	W = 0
v:
	Z = 0
	c = j
	G = W
w:
	f = Z
	d = 0
f:
	if G != 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP != aQ {
		goto y
	}
	if aa <= f {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aR+f<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab < 1073741824 {
		ad = ab
		J = H
		goto m
	}
	K = H
n:
	z = f + 1
	g = K
z:
	if d == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	aV = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[6])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if an == 0 {
		goto A
	}
	aX = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	k = aX
B:
	ao = 166
	if k != 0 {
		goto C
	}
	l = 0
	n = g
	r = c
	o = ao
h:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if l == 0 {
		s = n
		t = o
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		s = n
		t = o
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		s = n
		t = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = n
	t = o
e:
	av = m.G1
	Fn780(m, av+16790, t, av+2244)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	L = a0
	A = 0
	B = s
D:
	if 1073741823 < L {
		p = A
		q = B
		goto i
	}
	aw = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		p = A
		q = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	q = B
i:
	if q == 0 {
		h = p
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		h = p
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = p
	goto b
E:
	if i == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	Q = 0
	e = m.Env.PyList_New(m, Q)
	a = m.M
	if e != 0 {
		goto s
	}
	R = m.G1
	Fn780(m, R+16790, 164, R+2244)
	a = m.M
	h = Q
	goto b
k:
	if l2 != 1 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	j = w
	goto j
l:
	F = 0
	aE = m.G1
	aF = Fn927(m, l3, l1+l2<<2, b+64, F, b+76, l2, D, aE+16916, F)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF < F {
		goto E
	}
	if l2 != 0 {
		j = i
		goto j
	}
	if i != 0 {
		j = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 16916
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 107899
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, v+107279, b+32)
	a = m.M
	goto a
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto l
u:
	y = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if y == 0 {
		s = 0
		t = 165
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aO)+112))
	if X != 0 {
		Z = -1
		c = y
		G = X
		goto w
	}
	Y = 0
	l = Y
	n = Y
	r = y
	o = 165
	goto h
d:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai <= 1073741823 {
		goto H
	}
	p = e
	q = d
	goto i
x:
	ae = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		z = f
		g = ae
		goto z
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto d
	}
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = Fn804(m, af, aT)
	a = m.M
	if aU != 0 {
		goto I
	}
	l = 0
	n = d
	r = c
	o = 165
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
	K = J
	goto n
y:
	if aa <= f {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16+f<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		K = I
		goto n
	}
	ad = ac
	J = I
	goto m
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
H:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	L = aj
	A = e
	B = d
	goto D
A:
	aY = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	k = aY
	goto B
C:
	aZ = m.Env.PyList_Extend(m, e, k)
	a = m.M
	if aZ == -1 {
		l = k
		n = g
		r = c
		o = ao
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		f = z
		d = g
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		f = z
		d = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = z
	d = g
	goto f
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
	aQ = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 29282
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+107279, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 29282
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, n+107279, b+64)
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
	aM = m.Env.PyErr_Format(m, aL, U+97391, b+48)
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
	au = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, A+97391, b)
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
func Fn1749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, d, p, f, q, ah, ai, aj, r, ak, al, b, s, t, c, u int32
	var am, an, ao, v, ap, h, aq, ar, as, w, at, x, y, au, av, aw int32
	var ax, z, A, ay, B, C, az, D, aA, E, aB, F, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, k, aM, G, aN, H, I, J, aO, K, L int32
	var aP, aQ, N, aR, O, P, aS, aT, Q, aU, R, S, T, aV, aW, U int32
	var V, aX, W, aY, X, aZ, Y, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, e, Z, ba, aa, ab, ac, i, j, l, ad, g int32
	var bb, bc, ae, n, bd, af, o, be float64
	_, _, _, _ = aj, ao, aK, a8
	ag = m.G0
	d = ag - 80
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if f != 0 {
		goto q
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 46765
	ah = m.G17
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, q+68239, d)
	a = m.M
d:
	ac = m.G1
	Fn1659(m, ac+4383, 137, ac+2352)
	a = m.M
	g = 0
b:
	m.G0 = d + 80
	return g
l:
	if 1073741823 < l {
		g = j
		goto b
	}
	ad = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		g = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = b
	l = i
	goto l
q:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
r:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l1
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = f
	b = m.Env.PyObject_VectorcallMethod(m, al, d+72, int32(-2147483646), int32(0))
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto m
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if b == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c != 0 {
		goto s
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u + 46765
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+68239, d+16)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto d
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = m.G25
	if v != ap {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G25
	if h != aq {
		goto u
	}
	bb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ar = m.Env.PyFloat_FromDouble(m, base.F64_add(bb, bc))
	a = m.M
	e = ar
a:
	if e == 0 {
		goto c
	}
	Z = e
v:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	j = Z
	l = ba
	goto l
t:
	aL = m.G27
	if v != aL {
		goto w
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G27
	if k != aM {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(G) {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = aN * (1 - G&3)
	if H != 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I < 1073741824 {
		T = I
		goto n
	}
o:
	Z = c
	goto v
u:
	as = m.G27
	if h != as {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(w) {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = at * (1 - w&3)
	if x != 0 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y <= 1073741823 {
		goto D
	}
	g = b
	goto b
A:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if aw&1 == 0 {
		goto h
	}
	ax = m.G25
	z = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto h
	}
	ay = m.T0[A].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	e = ay
	goto a
i:
	bd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(n, bd))
	a = m.M
	e = av
	goto a
B:
	ae = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(ae, float64(-1)) != 0 {
		n = ae
		goto i
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au != 0 {
		goto c
	}
	n = float64(-1)
	goto i
C:
	n = base.F64_convert_i32_s(x)
	goto i
D:
	i = y + 1
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if B == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		goto e
	}
	az = m.G39
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	if az != D {
		e = D
		goto a
	}
	aA = m.G39
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < E {
		goto e
	}
	aB = m.G39
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = F
	if F != 0 {
		goto e
	}
	aC = m.G39
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 43
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aE
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 72
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, aH+107679, d+32)
	a = m.M
	goto c
w:
	a9 = m.Env.PyNumber_Add(m, b, c)
	a = m.M
	e = a9
	goto a
j:
	U = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if U == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto f
	}
	aX = m.G39
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	if aX != W {
		e = W
		goto a
	}
	aY = m.G39
	X = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < X {
		goto f
	}
	aZ = m.G39
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Y
	if Y != 0 {
		goto f
	}
	a0 = m.G39
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 43
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 72
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+107679, d+48)
	a = m.M
	goto c
k:
	be = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aW = m.Env.PyFloat_FromDouble(m, base.F64_add(o, be))
	a = m.M
	e = aW
	goto a
E:
	af = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(af, float64(-1)) != 0 {
		o = af
		goto k
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV != 0 {
		goto c
	}
	o = float64(-1)
	goto k
F:
	o = base.F64_convert_i32_s(R)
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	goto o
x:
	aT = m.G25
	if k != aT {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(Q) {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = aU * (1 - Q&3)
	if R != 0 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= S {
		goto o
	}
	T = S
	goto n
p:
	aR = m.G27
	O = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	if O == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto j
	}
	aS = m.T0[P].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	e = aS
	goto a
y:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aQ&1 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N <= 1073741823 {
		goto G
	}
	g = b
	goto b
z:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(J) {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = aO * (1 - J&3)
	if K != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L <= 1073741823 {
		goto I
	}
	g = b
	goto b
H:
	aP = m.Env.PyLong_FromSsize_t(m, K+H)
	a = m.M
	e = aP
	goto a
I:
	i = L + 1
	goto g
G:
	i = N + 1
	goto g
}
func Fn2411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ax, b, ay, z, A, H, B, az, aA, e, s, aB, aC, aD, t int32
	var I, c, aE, J, aF, K, aG, u, aH, aI, aJ, L, N, aK, f, O int32
	var C, P, Q, R, aL, g, S, aM, T, aN, U, aO, aP, i, D, V int32
	var aQ, aR, d, W, X, Y, Z, E, aa, aS, aT, ab, aU, aV, aW, aX int32
	var F, aY, aZ, j, ac, ad, v, k, ae, af, a0, ag, a1, ah, a2, a3 int32
	var h, ai, w, aj, ak, al, l, n, am, an, o, p, q, ao, ap, aq int32
	var ar, as, at, x, y, au, av, aw, r int32
	var a4 int64
	_, _, _ = aD, aJ, aX
	G = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ay = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	if l3 == G {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 18680
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 107899
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, u+107279, b+16)
	a = m.M
a:
	aw = m.G1
	Fn2266(m, aw+18639, 387, aw+777)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
h:
	O = 389
	C = 0
	if f == C {
		am = O
		goto i
	}
	P = m.Env.PyObject_Size(m, f)
	a = m.M
	if P == -1 {
		l = f
		n = O
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if P == 1 {
		goto q
	}
	aL = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[14])))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
r:
	aM = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[15])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if U == 0 {
		goto s
	}
	aO = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	i = aO
t:
	D = 391
	if i != 0 {
		goto u
	}
	V = 0
	ao = V
	ap = D
	aq = g
	ar = V
v:
	Fn2243(m, ao)
	a = m.M
	Fn2243(m, ar)
	a = m.M
	Fn2243(m, aq)
	a = m.M
	as = m.G1
	Fn2266(m, as+18639, ap, as+777)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		r = C
		goto d
	}
	x = at
	y = C
w:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		r = y
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		r = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = y
	goto d
x:
	aK = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	f = aK
	goto h
y:
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	aE = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[13])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if K == 0 {
		goto x
	}
	aG = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	f = aG
	goto h
f:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	c = t
	goto e
g:
	B = 0
	az = m.G1
	aA = Fn2356(m, l3, l1+l2<<2, b+72, B, b+68, l2, z, az+18680, B)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA < B {
		goto y
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 18680
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 107899
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+107279, b+48)
	a = m.M
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto g
c:
	ao = o
	ap = p
	aq = 0
	ar = q
	goto v
i:
	an = 0
	o = an
	p = am
	q = an
	goto c
b:
	o = l
	p = n
	q = 0
	goto c
q:
	a0 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[13])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ah == 0 {
		goto B
	}
	a2 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	h = a2
C:
	ai = 392
	if h == 0 {
		am = ai
		goto i
	}
	w = 0
	aj = Fn2358(m, h, w, w)
	a = m.M
	if aj == w {
		o = h
		p = ai
		q = w
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	x = c
	y = aj
	goto w
s:
	aP = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	i = aP
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	d = m.Env.PyObject_VectorcallMethod(m, aR, b+72, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	E = 0
	if d == E {
		l = E
		n = D
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G33
	if aa == aS {
		goto D
	}
	aT = m.G5
	if d != aT {
		ab = m.G1
		aU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ab + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
		aV = m.G16
		aW = *(*int32)(unsafe.Add(a, uint32(aV)))
		aX = m.Env.PyErr_Format(m, aW, ab+29047, b)
		a = m.M
		o = E
		p = D
		q = d
		goto c
	}
D:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	aY = m.G34
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	j = Fn2257(m, aZ, b+76, -2147483647, F)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	v = 390
	if j == 0 {
		l = F
		n = v
		goto b
	}
	k = 0
	Fn2299(m, j, k, k)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		l = k
		n = v
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		l = k
		n = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = k
	p = v
	q = 0
	goto c
B:
	a3 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	h = a3
	goto C
}
func Fn4314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, l, G, v, H, w, I, av, aw, x, J, y, K int32
	var n, ax, ay, az, aA, aB, L, z, A, N, aC, O, P, B, g, h int32
	var aD, aE, aF, aG, Q, R, o, C, D, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, E, aL, ab, aM, p, ac, ad, i int32
	var ae, af, ag, ah, ai, aj, e, q, ak, al, r, am, an, j, s, aN int32
	var aO, aP, t, ao, ap, u, aq, ar, as, k int32
	var aQ, f int64
	_, _, _ = az, aI, aP
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 11540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+107279, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn4167(m, as+11520, 64, as+843)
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
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 11540
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+107279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 56 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[20]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+947124+U<<2)+608))
	f = 0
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aK = m.G2
	E = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	p = Fn4298(m, aK+2228, aL, d, ab, ab, aM)
	a = m.M
	if p == 0 {
		i = d
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ai = p
		aj = d
		goto m
	}
	e = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = B
	h = b + 72 + B<<2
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
	aB = Fn4296(m, l3, G, b+56, b+72, l2, l, aA+11540)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn4296(m, l3, G, b+56, b+72, l2, l, av+11540)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	Fn4167(m, ae+11520, 64, ae+843)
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
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 63592
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+107279, b)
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
	Fn4343(m, aq+63558, 66, aq+2051)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 63592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+107279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[26])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[27])))
	if T < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+948516+V<<2)+728))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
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
	aA = Fn4449(m, l3, H, b+56, b+72, l2, l, az+63592)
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
	av = Fn4449(m, l3, H, b+56, b+72, l2, l, au+63592)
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
	Fn4343(m, af+63558, 66, af+2051)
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
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55711
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+107279, b)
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
	Fn4343(m, aq+55677, 104, aq+2051)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 55711
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+107279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[36])))
	if T < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[36]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+948516+V<<2)+800))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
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
	aA = Fn4449(m, l3, H, b+56, b+72, l2, l, az+55711)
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
	av = Fn4449(m, l3, H, b+56, b+72, l2, l, au+55711)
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
	Fn4343(m, af+55677, 104, af+2051)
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
	aX = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 21397
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107899
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, t+107279, b)
	a = m.M
a:
	au = m.G1
	Fn4659(m, au+21370, 198, au+1823)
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
	Fn4659(m, am+21370, x, am+1823)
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
	Fn4659(m, N+21370, 199, N+1823)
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
	ay = Fn4926(m, l3, l1+l2<<2, b+56, b+52, l2, B, ax+21397)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 21397
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107899
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+107279, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[41])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[42])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[43])))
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
func Fn5007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 28632
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+107279, b)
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
	Fn4659(m, as+28605, 980, as+1823)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 28632
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+107279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[46])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[47])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 56 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[47]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+950452+U<<2)+3716))
	f = 0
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aK = m.G2
	p = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	q = Fn4943(m, aL, aK+2556, aM, d, ab, ab, aN)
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
	aB = Fn4926(m, l3, G, b+56, b+72, l2, l, aA+28632)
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
	aw = Fn4926(m, l3, G, b+56, b+72, l2, l, av+28632)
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
	Fn4659(m, ae+28605, 980, ae+1823)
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
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 21322
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+107279, b)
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
	Fn4659(m, as+21295, 1216, as+1823)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 21322
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+107279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[54])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[55])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 64 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[55]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+950452+U<<2)+4040))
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
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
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
	aB = Fn4926(m, l3, G, b+56, b+72, l2, l, aA+21322)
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
	aw = Fn4926(m, l3, G, b+56, b+72, l2, l, av+21322)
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
	Fn4659(m, ae+21295, 1216, ae+1823)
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
func Fn5037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, c, aG, h, i, B, aH, aI, aJ, C, aK, aL, D, E, r, aM int32
	var F, b, t, G, f, aN, aO, H, aP, u, I, v, J, w, K, x int32
	var L, N, aQ, aR, aS, O, P, Q, R, S, T, U, s, V, W, X int32
	var aT, y, aU, n, Y, Z, aV, aW, aX, aa, d, aY, aZ, ab, a0, a1 int32
	var a2, a3, a4, z, A, ac, ad, ae, af, o, ag, j, ah, a5, a6, a7 int32
	var ai, e, aj, ak, al, am, a8, a9, ba, bb, an, ao, ap, aq, ar, bc int32
	var as, bd, at, be, au, bf, bg, p, av, k, l, q, aw, ax, ay, az int32
	var aA, aB, bh, aC, aD, g, aE int32
	_, _ = aJ, a2
	aF = m.G0
	c = aF - 32
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aG != 0 {
		aE = 0
		goto r
	}
	if l2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != 0 {
		goto s
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 99089
	aH = m.G43
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, B+10711, c)
	a = m.M
a:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bh != 0 {
		goto t
	}
	g = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	aE = g
r:
	m.G0 = c + 32
	return aE
s:
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = m.G11
	if C == aK {
		goto u
	}
	aL = m.G13
	if C != aL {
		goto v
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		E = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	E = 0
w:
	b = i
	t = E
	G = 0
x:
	f = G
y:
	if t != 0 {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = m.G11
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aN != aO {
		goto A
	}
	if H <= f {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aP+f<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		w = u
		K = I
		goto h
	}
	x = u
i:
	T = x
	U = f + 1
B:
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	if s == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	X = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[58])))
	y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[59])))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aT, y, aU)
	a = m.M
	if n == 0 {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		d = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	d = n
j:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+36))
	if aZ != 0 {
		goto D
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab + 4369
	a0 = m.G17
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, ab+68239, c+16)
	a = m.M
	k = d
	l = 0
	q = b
k:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if l == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	if k == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
c:
	av = 0
	k = av
	l = av
	q = p
	goto k
v:
	r = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if r == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aM)+112))
	if F == 0 {
		p = r
		goto c
	}
	b = r
	t = F
	G = -1
	goto x
E:
	bc = m.G26
	as = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < as {
		goto F
	}
	bd = m.G26
	*(*int32)(unsafe.Add(a, uint32(bd))) = as + 1
F:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	be = m.G26
	if 1073741823 < at {
		g = be
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	bf = m.G26
	if au != 0 {
		g = bf
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	bg = m.G26
	g = bg
	goto b
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	Q = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		g = Q
		goto b
	}
	S = m.G14
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	g = S
	goto b
z:
	L = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if L != 0 {
		T = L
		U = f
		goto B
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto d
	}
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = Fn4694(m, N, aR)
	a = m.M
	if aS == 0 {
		p = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	x = w
	goto i
A:
	if H <= f {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		x = v
		goto i
	}
	w = v
	K = J
	goto h
C:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aV = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, Z, aW)
	a = m.M
	if aX == 0 {
		p = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn4666(m, y)
	a = m.M
	if aa == 0 {
		p = b
		goto c
	}
	d = aa
	goto j
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G32
	if a3 == a4 {
		goto H
	}
	o = d
	ag = -2147483646
	j = 0
	ah = c + 24
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7
	ai = 0
	e = Fn4655(m, o, ah, ag, ai)
	a = m.M
	if j == ai {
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
g:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if e == 0 {
		p = b
		goto c
	}
	a8 = m.G26
	if e == a8 {
		goto o
	}
	a9 = m.G14
	if e == a9 {
		goto o
	}
	ba = m.G5
	if e != ba {
		goto J
	}
o:
	bb = m.G26
	ap = base.B2i32(e == bb)
K:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if ap == 0 {
		f = U
		goto y
	}
	goto E
H:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
L:
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
M:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	o = z
	ag = 3
	j = A
	ah = c + 20
	goto I
J:
	an = 0
	ao = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ao < an {
		k = an
		l = e
		q = b
		goto k
	}
	ap = ao
	goto K
t:
	aC = 0
	Fn4949(m, aC)
	a = m.M
	aD = m.G1
	Fn4659(m, aD+37302, 1289, aD+1823)
	a = m.M
	g = aC
	goto b
}
func Fn5855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, c, aw, i, p, ax, ay, q, az, e, r, s, t, aA, u int32
	var aB, v, w, x, aC, y, aD, z, A, B, aE, C, aF, D, E, F int32
	var aG, G, aH, H, I, J, aI, K, aJ, L, N, O, aK, P, aL, Q int32
	var R, S, aM, T, aN, U, V, W, aO, X, aP, Y, Z, aa, aQ, ab int32
	var aR, ac, ad, ae, aS, af, aT, ag, ah, ai, aj, ak, j, al, aU, aV int32
	var aW, aX, aY, k, aZ, a0, a1, a2, am, f, a3, a4, a5, l, n, g int32
	var an, ao, ap, aq, a6, o, h, ar, as, at, au int32
	var d, a7, a8, a9, ba, bb, bc, bd int64
	_, _, _ = aY, a2, a5
	av = m.G0
	b = av - 192
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	c = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	p = 0
	ax = m.G1
	ay = Fn5817(m, l3, l1+l2<<2, b+64, b+128, p, i, ax+56436)
	a = m.M
	if ay < p {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q != 0 {
		s = q
		goto h
	}
	az = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[69])))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	s = e
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if t != 0 {
		w = t
		goto j
	}
	aA = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < u {
		goto k
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = u + 1
k:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	w = v
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if x != 0 {
		A = x
		goto l
	}
	aC = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < y {
		goto m
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = y + 1
m:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	A = z
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if B != 0 {
		E = B
		goto n
	}
	aE = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < C {
		goto o
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = C + 1
o:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = D
	E = D
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if F != 0 {
		I = F
		goto p
	}
	aG = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < G {
		goto q
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = G + 1
q:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	I = H
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if J != 0 {
		N = J
		goto r
	}
	aI = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < K {
		goto s
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K + 1
s:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = L
	N = L
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if O != 0 {
		R = O
		goto t
	}
	aK = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < P {
		goto u
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = P + 1
u:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	R = Q
t:
	S = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if S != 0 {
		V = S
		goto v
	}
	aM = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < T {
		goto w
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = T + 1
w:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	V = U
v:
	W = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if W != 0 {
		Z = W
		goto x
	}
	aO = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < X {
		goto y
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = X + 1
y:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Y
	Z = Y
x:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aa != 0 {
		ad = aa
		goto z
	}
	aQ = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ab {
		goto A
	}
	aR = m.G26
	*(*int32)(unsafe.Add(a, uint32(aR))) = ab + 1
A:
	ac = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = ac
z:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ae != 0 {
		ah = ae
		goto B
	}
	aS = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < af {
		goto C
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = af + 1
C:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ag
	ah = ag
B:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ai != 0 {
		goto D
	}
	j = b + 64
f:
	al = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 56436
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, al+97391, b+48)
	a = m.M
	l = 0
g:
	n = l
E:
	g = *(*int32)(unsafe.Add(a, uint32(b+128+n)))
	if g == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	ap = n + 4
	if ap != 56 {
		n = ap
		goto E
	}
	aq = m.G1
	Fn5720(m, aq+56414, 577, aq+1906)
	a = m.M
	au = 0
F:
	m.G0 = b + 192
	return au
G:
	a6 = Fn5856(m, ai, aj, s, w, A, ak, E, I, N, R, V, Z, ad, ah)
	a = m.M
	o = 0
H:
	h = *(*int32)(unsafe.Add(a, uint32(b+128+o)))
	if h == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	at = o + 4
	if at != 56 {
		o = at
		goto H
	}
	au = a6
	goto F
e:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + 56436
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + 29282
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, f+107279, b+16)
	a = m.M
	l = am
	goto g
a:
	l = 0
	goto g
d:
	if l2 != 0 {
		goto e
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 56436
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, k+97391, b)
	a = m.M
	goto a
D:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aj == 0 {
		j = b + 64 | 4
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ak != 0 {
		goto G
	}
	j = b + 64 | 8
	goto f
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
	aR = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 42042
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 107899
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+107279, b+16)
	a = m.M
a:
	at = m.G1
	Fn6255(m, at+41678, 269, at+2714)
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
	Fn6255(m, aq+41678, 271, aq+2714)
	a = m.M
	l = 0
	goto j
d:
	r = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if r != 0 {
		goto r
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 40365
	aJ = m.G17
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, N+68239, b)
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
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71])))
	x = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[72])))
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
	ax = Fn6687(m, l3, l1+l2<<2, b+72, v, b+68, l2, t, aw+42042, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 42042
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 107899
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+107279, b+48)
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
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+107279, b)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[75])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[71])))
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[76])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[75])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	v = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[74])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+107279, b+32)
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
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 40723
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+107279, b)
	a = m.M
b:
	J = m.G1
	Fn6255(m, J+40707, 1011, J+2714)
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
	Fn6255(m, am+40707, 1012, am+2714)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[75])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[71])))
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[77])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[75])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	v = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[74])))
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
	at = Fn6687(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, as+40723, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 40723
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+107279, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aX = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[79])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 22896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+107279, b)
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
	Fn6255(m, am+22880, 2236, am+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 22896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, q+107279, b+32)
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
	av = Fn6687(m, l3, G, b+56, y, b+72, l2, n, au+22896, y)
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
	aq = Fn6687(m, l3, G, b+56, v, b+72, l2, n, ap+22896, v)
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
	Fn6255(m, ae+22880, D, ae+2714)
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
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[80])))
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
func Fn6896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, w, J, x, K, y, aw, ax, z, L, A int32
	var N, n, ay, az, aA, B, aB, aC, O, C, D, P, aD, Q, R, E int32
	var f, g, aE, aF, aG, aH, S, T, o, F, G, U, aI, V, W, e int32
	var aJ, aK, X, Y, Z, aa, c, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var p, ad, ae, i, af, ag, ah, ai, aj, ak, d, q, al, am, r, an int32
	var ao, j, s, aR, aS, aT, t, ap, aq, u, ar, as, at, k int32
	var aU, v int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57179
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+107279, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn6255(m, at+57142, 2350, at+2714)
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
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 57179
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+107279, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[83])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[84])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 32 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[84]))) = W
	e = *(*int32)(unsafe.Add(a, uint32(V+965924+W<<2)+uint32(_consts[85])))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	aJ = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	p = Fn6695(m, aM, aL+3537, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = p
		ak = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		k = d
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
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
	f = E
	g = b + 72 + E<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	B = 0
	aB = m.G1
	aC = Fn6687(m, l3, I, b+56, B, b+72, l2, l, aB+57179, B)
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
	ax = Fn6687(m, l3, I, b+56, y, b+72, l2, l, aw+57179, y)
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
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto f
h:
	af = m.G1
	Fn6255(m, af+57142, 2350, af+2714)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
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
		c = X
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
func Fn6898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, v, J, w, K, x, aw, ax, y, L, z int32
	var N, n, ay, az, aA, A, aB, aC, O, B, C, P, aD, Q, R, D int32
	var f, g, aE, aF, aG, aH, S, T, o, E, F, U, aI, V, W, e int32
	var aJ, aK, X, Y, Z, aa, c, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var p, ad, ae, i, af, ag, ah, ai, aj, ak, d, q, al, am, r, an int32
	var ao, j, s, aR, aS, aT, t, ap, aq, u, ar, as, at, k int32
	var aU, G int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 74465
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+107279, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn6255(m, at+74428, 2362, at+2714)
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
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 74465
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+107279, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[92])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 28 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[92]))) = W
	e = *(*int32)(unsafe.Add(a, uint32(V+965924+W<<2)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	G = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	aJ = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	p = Fn6695(m, aM, aL+3538, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = p
		ak = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		k = d
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD == 0 {
		j = B
		goto a
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto x
	}
	D = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = D
	g = b + 72 + D<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	A = 0
	aB = m.G1
	aC = Fn6687(m, l3, I, b+56, A, b+72, l2, l, aB+74465, A)
	a = m.M
	if aC < A {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aw = m.G1
	ax = Fn6687(m, l3, I, b+56, x, b+72, l2, l, aw+74465, x)
	a = m.M
	if ax < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto f
h:
	af = m.G1
	Fn6255(m, af+74428, 2362, af+2714)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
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
		c = X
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
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 26913
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+107279, b)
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
	Fn6255(m, at+26887, 2990, at+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 26913
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+107279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[100])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 60 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[100]))) = W
	c = *(*int32)(unsafe.Add(a, uint32(V+965924+W<<2)+uint32(_consts[101])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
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
	aC = Fn6687(m, l3, I, b+56, B, b+72, l2, l, aB+26913, B)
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
	ax = Fn6687(m, l3, I, b+56, y, b+72, l2, l, aw+26913, y)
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
	Fn6255(m, af+26887, 2990, af+2714)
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
func Fn7141(m *base.Module) int32 {
	a := m.M
	var J, b, s, c, e, K, L, N, O, P, Q, R, S, T, t, d int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, u, f int32
	var ai, aj, ak, al, am, an, ao, ap, aq, v, g, ar, as, at, au, av int32
	var aw, ax, ay, az, w, j, aA, aB, aC, aD, aE, aF, aG, x, l, aH int32
	var aI, aJ, aK, aL, y, n, aM, aN, aO, aP, aQ, z, h, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, A, o, a0, a1, a2, a3, a4, B, i, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, C, k, be, bf, bg, bh, bi, bj int32
	var bk, bl, D, E, F, q, G, r, H, I, p int32
	var bm int64
	J = m.G0
	b = J - 96
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	e = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	t = Fn7156(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	u = Fn7156(m, b+40, b+48, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	v = Fn7156(m, b+36, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	w = Fn7156(m, b+32, b+48, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	bm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bm
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	x = Fn7156(m, b+28, b+48, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	y = Fn7156(m, b+24, b+48, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	z = Fn7156(m, b+20, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	A = Fn7156(m, b+16, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145]))) = A
	if A == 0 {
		goto a
	}
	o = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	B = Fn7156(m, b+12, b+48, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	C = Fn7156(m, b+8, b+48, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152]))) = C
	if C == 0 {
		goto a
	}
	k = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	D = Fn7156(m, b+4, b+48, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155]))) = D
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
	m.G0 = b + 96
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
	aX = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 19807
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, r+107279, b)
	a = m.M
a:
	aj = m.G1
	Fn7155(m, aj+19718, 84, aj+2472)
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
	Fn7155(m, ak+19718, 85, ak+2472)
	a = m.M
	i = 0
	goto d
s:
	ax = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[157])))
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
	aq = Fn7261(m, l3, l1+l2<<2, b+56, b+52, l2, y, ap+19807)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 19807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107899
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+107279, b+32)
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
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[108])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[158])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[159])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[160])))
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
func Fn7277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, n, G, w, H, x, I, au, av, y, J, z, K int32
	var o, aw, ax, ay, az, aA, L, A, B, N, aB, O, P, C, f, g int32
	var aC, aD, aE, aF, Q, R, p, D, E, S, aG, T, U, c, aH, aI int32
	var V, W, X, Y, d, Z, aa, aJ, i, aK, aL, aM, aN, aO, q, ab int32
	var ac, j, ad, ae, af, ag, ah, ai, e, r, aj, ak, s, al, am, k int32
	var t, aP, aQ, aR, u, an, ao, v, ap, aq, ar, l int32
	var aS, h int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 95387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+107279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ar = m.G1
	Fn7155(m, ar+95277, 204, ar+2472)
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
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 95387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+107279, b+32)
	a = m.M
	goto b
r:
	k = f + 2
	goto a
s:
	k = f + 3
	goto a
e:
	R = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[163])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[164])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aG != 48 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[164]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+976484+U<<2)+796))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aH = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aJ = m.G2
	i = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	q = Fn7270(m, aK, aJ+4091, aL, d, aM, aN, aO)
	a = m.M
	if q == 0 {
		j = d
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		e = q
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		ah = q
		ai = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		l = e
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = e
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
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		k = A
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
	f = C
	g = b + 72 + C<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		k = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	k = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7261(m, l3, G, b+56, b+72, l2, n, az+95387)
	a = m.M
	if aA < 0 {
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
	au = m.G1
	av = Fn7261(m, l3, G, b+56, b+72, l2, n, au+95387)
	a = m.M
	if av < 0 {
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
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = ah
	goto f
h:
	ad = m.G1
	Fn7155(m, ad+95277, 204, ad+2472)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		e = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	ag = 0
	if af != 0 {
		e = ag
		goto f
	}
	ah = ag
	ai = j
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		j = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	j = Y
	goto h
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
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, J, au, o, K, w, L, x, N, y, av, aw, z, O, A int32
	var P, p, ax, ay, az, B, aA, aB, Q, C, D, R, aC, S, T, E int32
	var g, h, aD, aE, aF, aG, U, V, q, F, G, W, aH, X, Y, i int32
	var aI, aJ, Z, aa, ab, ac, ad, c, ae, af, j, aK, aL, aM, aN, d int32
	var H, I, ag, k, e, f, ah, ai, r, aj, ak, s, al, am, l, t int32
	var aO, aP, aQ, u, an, ao, v, ap, aq, ar, n int32
	var aR, as int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto i
	}
	K = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 43114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29282
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, p+107279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ar = m.G1
	Fn8167(m, ar+43098, 413, ar+1010)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 43114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+107279, b+32)
	a = m.M
	goto b
r:
	l = g + 2
	goto a
s:
	l = g + 3
	goto a
e:
	V = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[170])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[171])))
	if W < 1 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aH != 16 {
		goto k
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[171]))) = Y
	i = *(*int32)(unsafe.Add(a, uint32(X+984276+Y<<2)+3084))
	as = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(i))) = as
	aI = m.Env.PyObject_Init(m, i, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
v:
	j = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	d = Fn8161(m, j+849420, 8, aK, c, aL, aM, aN)
	a = m.M
	if d != 0 {
		goto w
	}
	H = 414
	I = c
l:
	ag = m.G1
	Fn8167(m, ag+43098, H, ag+1010)
	a = m.M
	e = 0
	f = I
f:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		n = e
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		n = e
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = e
	goto d
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto x
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
y:
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if aC == 0 {
		l = C
		goto a
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto y
	}
	E = S
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = E
	h = b + 72 + E<<2
z:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD == 0 {
		l = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aE != 0 {
		goto A
	}
	l = g + 1
	goto a
o:
	B = 0
	aA = m.G1
	aB = Fn8404(m, l3, K, b+56, B, b+72, l2, o, aA+43114, B)
	a = m.M
	if aB < B {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	av = m.G1
	aw = Fn8404(m, l3, K, b+56, y, b+72, l2, o, av+43114, y)
	a = m.M
	if aw < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto j
A:
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aG == 0 {
		goto s
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto z
	}
	goto e
w:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= k {
		e = d
		f = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	if k == 1073741823 {
		e = d
		f = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		e = d
		f = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = d
	f = c
	goto f
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Z = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto t
	}
	aa = 413
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		H = aa
		I = ab
		goto l
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	H = aa
	I = ad
	goto l
}
func Fn8502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, D, at, n, E, u, F, v, G, w, au, av, x, H, y int32
	var I, o, aw, ax, ay, z, az, aA, J, A, B, K, aB, L, N, C int32
	var f, g, aC, aD, aE, aF, O, aG, P, h, c, aH, Q, aI, aJ, R int32
	var S, d, aK, T, aL, U, aM, aN, V, W, X, e, aO, Y, aP, Z int32
	var aQ, aR, aa, ab, ac, ad, ae, af, p, q, ag, ah, i, ai, j, aj int32
	var ak, al, am, k, r, aS, aT, aU, s, an, ao, t, ap, aq, ar, l int32
	var aV int64
	_, _ = ay, aU
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aV = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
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
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+107279, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ar = m.G1
	Fn8167(m, ar+85459, 472, ar+1010)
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
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29282
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, r+107279, b+32)
	a = m.M
	goto c
r:
	k = f + 2
	goto a
s:
	k = f + 3
	goto a
f:
	aG = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[178])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if Q == 0 {
		goto t
	}
	aI = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, h)
	a = m.M
	R = aI
u:
	S = 0
	if S <= R {
		goto v
	}
	i = 473
b:
	ai = m.G1
	Fn8167(m, ai+85459, i, ai+1010)
	a = m.M
	j = S
j:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if h == 0 {
		l = j
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		l = j
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = j
	goto e
l:
	J = (2 - l2) & 3
	if J == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	K = J
x:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		k = A
		goto a
	}
	L = A + 1
	N = K + -1
	if N != 0 {
		A = L
		B = B + 4
		K = N
		goto x
	}
	C = L
w:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = C
	g = b + 72 + C<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		k = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	k = f + 1
	goto a
o:
	z = 0
	az = m.G1
	aA = Fn8404(m, l3, E, b+56, z, b+72, l2, n, az+87756, z)
	a = m.M
	if aA < z {
		goto c
	}
	goto l
h:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	au = m.G1
	av = Fn8404(m, l3, E, b+56, w, b+72, l2, n, au+87756, w)
	a = m.M
	if av < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto i
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	O = f + 4
	if O != 2 {
		f = O
		g = g + 16
		goto y
	}
	goto f
t:
	aJ = m.Env.PyObject_SetAttr(m, c, P, h)
	a = m.M
	R = aJ
	goto u
v:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		i = 474
		goto b
	}
	aK = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[179])))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aL)+76))
	if U == 0 {
		goto E
	}
	aM = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, d)
	a = m.M
	V = aM
F:
	if 0 <= V {
		goto G
	}
	p = d
	q = 474
H:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		i = q
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		i = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = q
	goto b
E:
	aN = m.Env.PyObject_SetAttr(m, c, T, d)
	a = m.M
	V = aN
	goto F
G:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		i = 475
		goto b
	}
	aO = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[180])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if Z == 0 {
		goto I
	}
	aQ = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, c, Y, e)
	a = m.M
	aa = aQ
J:
	if 0 <= aa {
		goto K
	}
	p = e
	q = 475
	goto H
I:
	aR = m.Env.PyObject_SetAttr(m, c, Y, e)
	a = m.M
	aa = aR
	goto J
K:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = ad
		goto j
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = af
	goto j
}
func Fn9141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	aN = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[182])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 73286
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29282
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+107279, b)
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
	Fn8953(m, am+73276, 152, am+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 73286
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+107279, b+32)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[183])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[184])))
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
	av = Fn9114(m, l3, G, b+64, A, b+56, l2, p, au+73286, A)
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
	aq = Fn9114(m, l3, G, b+64, x, b+56, l2, p, ap+73286, x)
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
	Fn8953(m, ac+73276, 157, ac+1770)
	a = m.M
	f = 0
	goto a
w:
	ab = m.G1
	Fn8953(m, ab+73276, 154, ab+1770)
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
	d = Fn9129(m, j, i)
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
func Fn9474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, f, b, aG, aH, aI, aJ, aK, i, J, aL, aM, aN, K, aO, aP int32
	var L, N, o, aQ, O, P, w, aR, aS, c, k, x, g, aT, aU, Q int32
	var aV, y, R, z, S, A, T, B, U, V, aW, aX, aY, W, X, Y int32
	var Z, aa, ab, C, p, ac, ad, ae, aZ, D, a0, l, af, ag, a1, a2 int32
	var a3, ah, e, a4, a5, E, F, ai, aj, ak, al, n, am, j, an, a6 int32
	var d, ao, ap, aq, ar, a7, a8, a9, ba, as, at, au, av, G, aw, bb int32
	var ax, q, ay, az, r, s, t, u, aA, aB, h, aC, aD, H, bc, aE int32
	var v, I int32
	_ = aN
	aF = m.G0
	f = aF - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aG {
	case 0:
		goto u
	case 1:
		goto v
	default:
		I = 0
	}
k:
	m.G0 = f + 16
	return I
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9308(m, l0)
	a = m.M
	I = v
	goto k
a:
	H = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == H {
		v = H
		goto b
	}
	aE = m.G1
	Fn9465(m)
	a = m.M
	Fn9297(m, aE+37302, 138, aE+3054)
	a = m.M
	v = H
	goto b
c:
	if h == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		h = t
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		h = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	goto c
f:
	if s == 0 {
		h = r
		goto c
	}
	t = r
	u = s
	goto l
g:
	g = x
w:
	if k != 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G11
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT != aU {
		goto y
	}
	if Q <= g {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aV+g<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if R < 1073741824 {
		A = y
		T = R
		goto m
	}
	B = y
n:
	ab = B
	C = g + 1
z:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	if p == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ae = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[185])))
	D = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[186])))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, D, a0)
	a = m.M
	if l == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		e = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	e = l
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = m.G32
	if a4 == a5 {
		goto B
	}
	n = e
	am = -2147483647
	j = 0
	an = f + 12
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a6
	d = Fn9290(m, n, an, am)
	a = m.M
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
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if d == 0 {
		goto e
	}
	a7 = m.G26
	if d == a7 {
		goto q
	}
	a8 = m.G14
	if d == a8 {
		goto q
	}
	a9 = m.G5
	if d != a9 {
		goto D
	}
q:
	ba = m.G26
	at = base.B2i32(d == ba)
E:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if at != 0 {
		g = C
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aw {
		ax = G
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aw + 1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = bb
F:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	I = ax
	goto k
v:
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if l2 == w {
		r = w
		s = P
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = P
	k = aR
	x = aS
	goto g
u:
	aH = m.G5
	if l2 == aH {
		goto G
	}
	if l2 == 0 {
		goto a
	}
	aI = m.G1
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+38944)
	a = m.M
	goto a
G:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(f))) = J + 99089
		aL = m.G43
		aM = *(*int32)(unsafe.Add(a, uint32(aL)))
		aN = m.Env.PyErr_Format(m, aM, J+10711, f)
		a = m.M
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = m.G11
	if K == aO {
		goto H
	}
	aP = m.G13
	if K != aP {
		goto I
	}
H:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		N = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	N = 0
J:
	c = i
	k = N
	x = 0
	goto g
I:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if O != 0 {
		c = o
		k = O
		x = -1
		goto g
	}
	t = 0
	u = o
	goto l
e:
	r = 0
	s = c
	goto f
d:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto s
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto b
x:
	U = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if U != 0 {
		ab = U
		C = g
		goto z
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto d
	}
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = Fn9321(m, V, aX)
	a = m.M
	if aY == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
	B = A
	goto n
y:
	if Q <= g {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+16+g<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		B = z
		goto n
	}
	A = z
	T = S
	goto m
A:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto K
	}
	a1 = m.G20
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ag, a2)
	a = m.M
	if a3 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ah = Fn9304(m, D)
	a = m.M
	if ah == 0 {
		goto e
	}
	e = ah
	goto o
B:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
L:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
M:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	n = E
	am = 2
	j = F
	an = f + 8
	goto C
D:
	as = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if as < 0 {
		r = d
		s = c
		goto f
	}
	at = as
	goto E
}
func Fn9994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aq, b, ar, u, v, B, as, at, f, p, au, av, aw, q, C int32
	var e, ax, ay, D, r, az, aA, aB, E, F, G, H, aC, w, aD, k int32
	var I, J, aE, aF, aG, K, d, aH, L, aI, N, aJ, aK, c, s, O int32
	var P, aL, x, aM, l, Q, R, aN, aO, aP, S, h, aQ, aR, y, z int32
	var T, U, V, W, n, i, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, j, am, g, t, an, ao, ap, o int32
	var aS int64
	_, _ = aw, aB
	A = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	ar = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	if l3 == A {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 68311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+107279, b)
	a = m.M
a:
	ap = m.G1
	Fn9937(m, ap+68306, 122, ap+3278)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = g
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		o = g
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = g
	goto c
b:
	am = m.G1
	Fn9937(m, am+68306, j, am+3278)
	a = m.M
	g = 0
	goto d
t:
	if D != 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
	g = e
	goto d
v:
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
e:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[188])))
	D = m.Env.PySequence_Contains(m, e, ay)
	a = m.M
	if 0 <= D {
		goto t
	}
	j = 130
	goto b
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	e = q
	goto e
i:
	as = m.G1
	at = Fn9977(m, l3, l1+l2<<2, b+64, b+60, l2, u, as+68311)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at < 0 {
		goto v
	}
	if l2 != 0 {
		e = f
		goto e
	}
	if f != 0 {
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 68311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107899
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+107279, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto i
u:
	H = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[189])))
	w = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[190])))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aC, w, aD)
	a = m.M
	if k == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		d = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	d = k
j:
	aH = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[191])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if N == 0 {
		goto z
	}
	aJ = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	c = aJ
A:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < s {
		goto k
	}
	O = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	P = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[189])))
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[192])))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aL, x, aM)
	a = m.M
	if l == 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		h = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	h = l
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = m.G32
	if aQ == aR {
		goto D
	}
	n = c
	i = 0
	X = b + 68
	Y = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	Z = Fn9936(m, n, X, Y)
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
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if Z != 0 {
		g = Z
		goto d
	}
g:
	j = 132
	goto b
y:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto F
	}
	aE = m.G20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, J, aF)
	a = m.M
	if aG == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	K = Fn9943(m, w)
	a = m.M
	if K == 0 {
		goto g
	}
	d = K
	goto j
z:
	aK = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	c = aK
	goto A
o:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
p:
	ai = 132
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		j = ai
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		j = ai
		goto b
	}
	al = c
	goto o
B:
	ag = 132
	if 1073741823 < s {
		j = ag
		goto b
	}
	ah = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah == 0 {
		al = d
		goto o
	}
	j = ag
	goto b
C:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto G
	}
	aN = m.G20
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, R, aO)
	a = m.M
	if aP == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	S = Fn9943(m, x)
	a = m.M
	if S == 0 {
		goto p
	}
	h = S
	goto l
D:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
H:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto q
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	n = y
	i = z
	X = b + 64
	Y = 3
	goto E
}
func Fn10320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, au, b, av, s, t, F, u, aw, ax, h, n, ay, az, aA, o int32
	var G, d, aB, H, aC, I, aD, p, aE, aF, aG, J, K, aH, j, L int32
	var N, aI, v, aJ, aK, g, aL, aM, w, x, O, P, Q, R, S, k int32
	var y, T, U, l, V, W, z, X, Y, Z, aN, aa, aO, ab, aP, aQ int32
	var e, A, ac, ad, aR, aS, c, ae, B, af, ag, ah, aT, aU, aV, ai int32
	var aj, ak, C, q, D, al, am, an, ao, ap, f, aq, i, ar, as, at int32
	var r int32
	var aW int64
	_, _ = aA, aG
	E = 0
	au = m.G0
	b = au - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	av = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == E {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 19570
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+107279, b)
	a = m.M
b:
	at = m.G1
	Fn10121(m, at+19545, 800, at+1036)
	a = m.M
	r = 0
e:
	m.G0 = b + 64
	return r
i:
	if j != 0 {
		goto r
	}
	f = 802
a:
	aq = m.G1
	Fn10121(m, aq+19545, f, aq+1036)
	a = m.M
	i = 0
c:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		r = i
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = i
	goto e
s:
	aH = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	j = aH
	goto i
t:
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
d:
	aB = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[194])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if I == 0 {
		goto s
	}
	aD = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	j = aD
	goto i
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		d = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
	d = o
	goto d
h:
	u = 0
	aw = m.G1
	ax = Fn10222(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, aw+19570, u)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ax < u {
		goto t
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 19570
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+107279, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
r:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aI = m.G5
	if j != aI {
		goto v
	}
	v = 803
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[196])))
	g = Fn10102(m, aK)
	a = m.M
	if g == 0 {
		f = v
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = m.G32
	if aL == aM {
		goto w
	}
	S = b + 60
	k = g
	y = 0
	T = -2147483648
x:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	l = Fn10105(m, k, S, T, U)
	a = m.M
	Fn10088(m, y)
	a = m.M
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
	if l == 0 {
		f = v
		goto a
	}
	z = 0
	Fn10158(m, l, z, z, z)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		f = v
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	Z = 803
	if Y == 0 {
		ao = l
		ap = Z
		goto l
	}
	f = Z
	goto a
l:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	f = ap
	goto a
v:
	aN = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[194])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if ab == 0 {
		goto y
	}
	aP = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	e = aP
z:
	A = 804
	if e == 0 {
		f = A
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
A:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto f
	}
	B = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		ag = B
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto f
	}
	ag = af
B:
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if c == 0 {
		f = A
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G11
	if aT != aU {
		goto m
	}
	aV = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if aV == 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai <= 1073741823 {
		goto C
	}
	i = c
	goto c
w:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
E:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	S = b + 56
	k = w
	y = x
	T = 1
	goto x
y:
	aQ = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	e = aQ
	goto z
F:
	if 1073741823 < C {
		f = A
		goto a
	}
	am = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = 804
	if am != 0 {
		f = an
		goto a
	}
	ao = c
	ap = an
	goto l
o:
	if 1073741823 < D {
		i = q
		goto c
	}
	al = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		i = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = q
	goto c
m:
	ak = m.Env.PySequence_List(m, c)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		goto F
	}
	q = ak
	D = C
	goto o
C:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	q = c
	D = aj
	goto o
}
func Fn10534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aN = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[198])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+107279, b)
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
	Fn10402(m, an+4006, 351, an+2132)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29282
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+107279, b+32)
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[199])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[200])))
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
	aw = Fn10494(m, l3, C, b+56, b+72, l2, n, av+4026)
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
	ar = Fn10494(m, l3, C, b+56, b+72, l2, n, aq+4026)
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
	Fn10402(m, ae+4006, 352, ae+2132)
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
	Fn10402(m, ad+4006, 352, ad+2132)
	a = m.M
	i = 0
	goto g
A:
	k = aJ
	goto B
}
func Fn10540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ap, b, aq, x, y, C, ar, as, g, q, at, au, av, r, D int32
	var d, aw, E, ax, F, ay, s, az, aA, aB, G, H, aC, e, k, aD int32
	var I, aE, J, aF, aG, h, K, L, N, aH, t, aI, aJ, aK, O, c int32
	var P, Q, aL, R, aM, S, aN, aO, i, j, T, U, aP, u, aQ, aR int32
	var aS, V, f, W, X, z, aT, aU, aV, Y, aW, aX, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, A, aj, l, n, o, ak, al, v, w, am int32
	var an, ao, p int32
	var aY int64
	_, _ = av, aB
	B = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	aq = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	if l3 == B {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, s+107279, b)
	a = m.M
a:
	ao = m.G1
	Fn10402(m, ao+90869, 391, ao+2132)
	a = m.M
	p = 0
c:
	m.G0 = b + 96
	return p
g:
	k = 0
	if e == k {
		l = k
		n = k
		o = k
		goto b
	}
	aD = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[203])))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if J == 0 {
		goto r
	}
	aF = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	h = aF
s:
	if h != 0 {
		goto t
	}
	K = 0
	l = e
	n = K
	o = K
b:
	Fn10376(m, l)
	a = m.M
	Fn10376(m, n)
	a = m.M
	Fn10376(m, o)
	a = m.M
	ak = m.G1
	Fn10402(m, ak+90869, 392, ak+2132)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		p = k
		goto c
	}
	v = al
	w = k
u:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		p = w
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		p = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = w
	goto c
v:
	aC = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	e = aC
	goto g
w:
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
d:
	aw = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[202])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if F == 0 {
		goto v
	}
	ay = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	e = ay
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	d = r
	goto d
f:
	ar = m.G1
	as = Fn10494(m, l3, l1+l2<<2, b+64, b+60, l2, x, ar+91234)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as < 0 {
		goto w
	}
	if l2 != 0 {
		d = g
		goto d
	}
	if g != 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+107279, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
r:
	aG = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	h = aG
	goto s
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aH = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[204])))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = m.G33
	if aJ == aK {
		c = t
		goto z
	}
	O = Fn10512(m, t, aI)
	a = m.M
	if O == 0 {
		goto i
	}
	c = O
z:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aL = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[205])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if S == 0 {
		goto A
	}
	aN = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	i = aN
B:
	if i != 0 {
		goto C
	}
	A = 0
k:
	l = c
	n = 0
	o = A
	goto b
i:
	aj = 0
	l = aj
	n = h
	o = aj
	goto b
A:
	aO = m.Env.PyObject_GetAttr(m, d, R)
	a = m.M
	i = aO
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	j = Fn10394(m, i, b+88|4, -2147483648)
	a = m.M
	if j == 0 {
		l = c
		n = i
		o = 0
		goto b
	}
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
	aP = m.G1
	u = m.Env.PyObject_Str(m, j)
	a = m.M
	if u == 0 {
		A = j
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[204])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aS = m.G33
	if aR == aS {
		f = u
		goto D
	}
	V = Fn10512(m, u, aQ)
	a = m.M
	if V == 0 {
		A = j
		goto k
	}
	f = V
D:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = 25
	ab = 31
	ac = 2
	ad = 7
	ae = Fn10513(m, b+64, 5, aW+aX+4, Z<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Z)>>(uint(ac)%32))&ad|(Y<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Y)>>(uint(ac)%32))&ad))
	a = m.M
	if ae == 0 {
		l = c
		n = f
		o = 0
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	v = d
	w = ae
	goto u
}
func Fn11085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a9 = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[209])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+107279, b)
	a = m.M
a:
	al = m.G1
	Fn10833(m, al+90975, 395, al+3421)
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
	S = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[212])))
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
	Fn10790(m, u)
	a = m.M
	Fn10790(m, t)
	a = m.M
	Fn10790(m, v)
	a = m.M
	ae = m.G1
	Fn10833(m, ae+90975, 396, ae+3421)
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
	J = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[210])))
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
	ap = Fn11022(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, ao+91234, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+107279, b+32)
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
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[211])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[215])))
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
	ac = Fn11066(m, b+64, 5, a7+a8+F, Y<<(uint(F)%32)>>(uint(Z)%32)+int32(uint32(Y)>>(uint(aa)%32))&ab|(X<<(uint(F)%32)>>(uint(Z)%32)+int32(uint32(X)>>(uint(aa)%32))&ab))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[211])))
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
func Fn11136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	aN = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[217])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 82427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+107279, b)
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
	Fn10833(m, al+82295, 834, al+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 82427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29282
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+107279, b+32)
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
	m.Env.PyErr_SetString(m, aC, aA+53379)
	a = m.M
k:
	ac = m.G1
	Fn10833(m, ac+82295, 837, ac+3421)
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
	au = Fn11022(m, l3, E, b+64, x, b+56, l2, k, at+82427, x)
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
	ap = Fn11022(m, l3, E, b+64, u, b+56, l2, k, ao+82427, u)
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
	n = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[218])))
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[219])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[220])))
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
func Fn11141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10844(m, l0)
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
	Fn11034(m)
	a = m.M
	Fn10833(m, aX+37302, 860, aX+3421)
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
	bg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[221])))
	N = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[222])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[223])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[225])))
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
	aG = Fn11092(m, q, O, O)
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
	bf = Fn10856(m, ah, be)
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
	m.Env.PyErr_SetString(m, a3, a1+38944)
	a = m.M
	goto a
H:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		V = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = V + 99089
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
	aw = Fn10840(m, N)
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
func Fn11142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aL = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[227])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 58577
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+107279, b)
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
	Fn10833(m, al+58549, 862, al+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 58577
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+107279, b+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[228])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[229])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[230])))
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
	au = Fn11022(m, l3, C, b+56, w, b+72, l2, l, at+58577, w)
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
	ap = Fn11022(m, l3, C, b+56, t, b+72, l2, l, ao+58577, t)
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
	Fn10833(m, ac+58549, 863, ac+3421)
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
func Fn11672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[232])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93162
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+107279, b)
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
	Fn11548(m, ai+92911, 167, ai+1690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 93162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29282
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+107279, b+32)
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[233])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[234])))
	S = m.Env.PyObject_GetIter(m, aE)
	a = m.M
	if S != 0 {
		i = S
		goto m
	}
	h = 169
b:
	Z = m.G1
	Fn11548(m, Z+92911, h, Z+1690)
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
	ar = Fn11644(m, l3, A, b+56, b+72, l2, l, aq+93162)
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
	am = Fn11644(m, l3, A, b+56, b+72, l2, l, al+93162)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[235])))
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
func Fn12189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[237])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 96965
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+107279, b)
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
	Fn11890(m, aq+96904, 588, aq+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 96965
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+107279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[238])))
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
	az = Fn12076(m, l3, H, b+56, b+72, l2, l, ay+96965)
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
	au = Fn12076(m, l3, H, b+56, b+72, l2, l, at+96965)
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
	h = Fn12190(m, d, S)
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
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[239])))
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
	Fn11890(m, ah+96904, 591, ah+1278)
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
func Fn12279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, at, b, au, y, z, F, av, aw, h, q, ax, ay, az, r, G int32
	var c, aA, H, aB, I, aC, s, aD, aE, aF, J, K, aG, e, t, L int32
	var N, aH, O, aI, P, aJ, aK, i, Q, j, R, S, T, U, aL, A int32
	var u, aM, aN, aO, V, d, W, X, aP, Y, aQ, Z, aR, aS, f, aT int32
	var v, aU, aV, aW, aa, g, ab, ac, aX, aY, ad, aZ, a0, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, B, C, D, k, l, n, o, ao, ap int32
	var w, x, aq, ar, as, p int32
	var a1 int64
	_, _ = az, aF
	E = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	au = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == E {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 51073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+107279, b)
	a = m.M
a:
	as = m.G1
	Fn11890(m, as+51049, 1464, as+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	t = 1466
	L = 0
	if e != 0 {
		goto r
	}
	N = 0
	C = N
	D = N
h:
	k = C
	l = D
	n = 0
	o = t
c:
	Fn11849(m, n)
	a = m.M
	Fn11849(m, l)
	a = m.M
	Fn11849(m, k)
	a = m.M
	ao = m.G1
	Fn11890(m, ao+51049, o, ao+1278)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		p = L
		goto b
	}
	w = ap
	x = L
s:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		p = x
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		p = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = x
	goto b
t:
	aG = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = aG
	goto g
u:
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
d:
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[241])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto t
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = aC
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto d
f:
	av = m.G1
	aw = Fn12076(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+51073)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto u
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 51073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+107279, b+32)
	a = m.M
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto f
r:
	aH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[242])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if P == 0 {
		goto x
	}
	aJ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	i = aJ
y:
	if i != 0 {
		goto z
	}
	Q = 0
	k = Q
	l = Q
	n = e
	o = t
	goto c
x:
	aK = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	i = aK
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	j = Fn11883(m, e, b+76, -2147483647)
	a = m.M
	if j == 0 {
		k = 0
		l = i
		n = e
		o = t
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aL = m.G1
	A = 0
	u = m.Env.PyObject_Str(m, j)
	a = m.M
	if u == A {
		C = j
		D = A
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[243])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn12077(m, u, aM)
	a = m.M
	if V == 0 {
		C = j
		D = A
		goto h
	}
	d = V
A:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aP = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[244])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Z == 0 {
		goto B
	}
	aR = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	f = aR
C:
	if f != 0 {
		goto D
	}
	B = 0
l:
	k = B
	l = d
	n = 0
	o = 1467
	goto c
B:
	aS = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	f = aS
	goto C
D:
	aT = m.G1
	v = m.Env.PyObject_Str(m, f)
	a = m.M
	if v == 0 {
		B = f
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[243])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn12077(m, v, aU)
	a = m.M
	if aa == 0 {
		B = f
		goto l
	}
	g = aa
E:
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
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = 25
	ag = 31
	ah = 2
	ai = 7
	aj = Fn12120(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
	a = m.M
	if aj == 0 {
		k = 0
		l = d
		n = g
		o = t
		goto c
	}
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
	w = c
	x = aj
	goto s
}
func Fn12280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, at, b, au, y, z, F, av, aw, h, q, ax, ay, az, r, G int32
	var c, aA, H, aB, I, aC, s, aD, aE, aF, J, K, aG, e, t, L int32
	var N, aH, O, aI, P, aJ, aK, i, Q, j, R, S, T, U, aL, A int32
	var u, aM, aN, aO, V, d, W, X, aP, Y, aQ, Z, aR, aS, f, aT int32
	var v, aU, aV, aW, aa, g, ab, ac, aX, aY, ad, aZ, a0, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, B, C, D, k, l, n, o, ao, ap int32
	var w, x, aq, ar, as, p int32
	var a1 int64
	_, _ = az, aF
	E = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	au = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == E {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 55298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+107279, b)
	a = m.M
a:
	as = m.G1
	Fn11890(m, as+55274, 1469, as+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	t = 1471
	L = 0
	if e != 0 {
		goto r
	}
	N = 0
	C = N
	D = N
h:
	k = C
	l = D
	n = 0
	o = t
c:
	Fn11849(m, n)
	a = m.M
	Fn11849(m, l)
	a = m.M
	Fn11849(m, k)
	a = m.M
	ao = m.G1
	Fn11890(m, ao+55274, o, ao+1278)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		p = L
		goto b
	}
	w = ap
	x = L
s:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		p = x
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		p = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = x
	goto b
t:
	aG = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = aG
	goto g
u:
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
d:
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[241])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto t
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = aC
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto d
f:
	av = m.G1
	aw = Fn12076(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+55298)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto u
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 55298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+107279, b+32)
	a = m.M
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto f
r:
	aH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[242])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if P == 0 {
		goto x
	}
	aJ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	i = aJ
y:
	if i != 0 {
		goto z
	}
	Q = 0
	k = Q
	l = Q
	n = e
	o = t
	goto c
x:
	aK = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	i = aK
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	j = Fn11883(m, e, b+76, -2147483647)
	a = m.M
	if j == 0 {
		k = 0
		l = i
		n = e
		o = t
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aL = m.G1
	A = 0
	u = m.Env.PyObject_Str(m, j)
	a = m.M
	if u == A {
		C = j
		D = A
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[243])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn12077(m, u, aM)
	a = m.M
	if V == 0 {
		C = j
		D = A
		goto h
	}
	d = V
A:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aP = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[246])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Z == 0 {
		goto B
	}
	aR = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	f = aR
C:
	if f != 0 {
		goto D
	}
	B = 0
l:
	k = B
	l = d
	n = 0
	o = 1472
	goto c
B:
	aS = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	f = aS
	goto C
D:
	aT = m.G1
	v = m.Env.PyObject_Str(m, f)
	a = m.M
	if v == 0 {
		B = f
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[243])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn12077(m, v, aU)
	a = m.M
	if aa == 0 {
		B = f
		goto l
	}
	g = aa
E:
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
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = 25
	ag = 31
	ah = 2
	ai = 7
	aj = Fn12120(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
	a = m.M
	if aj == 0 {
		k = 0
		l = d
		n = g
		o = t
		goto c
	}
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
	w = c
	x = aj
	goto s
}
func Fn12337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[240])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 56268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107899
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, t+107279, b)
	a = m.M
b:
	ah = m.G1
	Fn11890(m, ah+56244, 2277, ah+1278)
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
	Fn11890(m, ae+56244, 2279, ae+1278)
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
	u = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[247])))
	z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[248])))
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
	N = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[249])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[250])))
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
	m.Env.PyErr_SetString(m, ar, ap+53379)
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
	al = Fn12076(m, l3, l1+l2<<2, b+64, b+60, l2, x, ak+56268)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 56268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107899
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, r+107279, b+32)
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
	X = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[249])))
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
