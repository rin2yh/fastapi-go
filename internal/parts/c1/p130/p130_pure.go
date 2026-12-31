//go:build !arm64 && !amd64

package p130

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p129"
	"unsafe"
)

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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 58518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+106450, b)
	a = m.M
a:
	aj = m.G1
	Fn780(m, aj+58491, 111, aj+2244)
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
	Fn780(m, ae+58491, 113, ae+2244)
	a = m.M
	goto k
e:
	ad = m.G1
	Fn780(m, ad+58491, 112, ad+2244)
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
	an = Fn927(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, am+58518, w)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 58518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+106450, b+32)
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
	Fn780(m, ac+58491, 113, ac+2244)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 16896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107070
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, x+106450, b)
	a = m.M
a:
	aB = m.G1
	Fn780(m, aB+16770, 162, aB+2244)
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
	Fn780(m, av+16770, t, av+2244)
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
	Fn780(m, R+16770, 164, R+2244)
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
	aF = Fn927(m, l3, l1+l2<<2, b+64, F, b+76, l2, D, aE+16896, F)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 16896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 107070
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, v+106450, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 46404
	ah = m.G17
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, q+67446, d)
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
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u + 46404
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+67446, d+16)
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
	aK = m.Env.PyErr_Format(m, aJ, aH+106850, d+32)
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
	a8 = m.Env.PyErr_Format(m, a7, a5+106850, d+48)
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
	a4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[8])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 18660
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 107070
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, u+106450, b+16)
	a = m.M
a:
	aw = m.G1
	Fn2266(m, aw+18619, 387, aw+777)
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
	g = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[10])))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
r:
	aM = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[11])))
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
	Fn2266(m, as+18619, ap, as+777)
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
	J = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[9])))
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
	aA = Fn2356(m, l3, l1+l2<<2, b+72, B, b+68, l2, z, az+18660, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 18660
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 107070
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+106450, b+48)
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
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[9])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[12])))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = ab + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
		aV = m.G16
		aW = *(*int32)(unsafe.Add(a, uint32(aV)))
		aX = m.Env.PyErr_Format(m, aW, ab+29027, b)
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
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+106450, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[16])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 56 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+940036+U<<2)+608))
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
	aL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[17])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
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
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 62842
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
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
	Fn4343(m, aq+62808, 66, aq+2051)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 62842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[23])))
	if T < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+941428+V<<2)+728))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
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
	aA = Fn4449(m, l3, H, b+56, b+72, l2, l, az+62842)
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
	av = Fn4449(m, l3, H, b+56, b+72, l2, l, au+62842)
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
	Fn4343(m, af+62808, 66, af+2051)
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
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55221
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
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
	Fn4343(m, aq+55187, 104, aq+2051)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 55221
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32])))
	if T < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[32]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+941428+V<<2)+800))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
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
	aA = Fn4449(m, l3, H, b+56, b+72, l2, l, az+55221)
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
	av = Fn4449(m, l3, H, b+56, b+72, l2, l, au+55221)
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
	Fn4343(m, af+55187, 104, af+2051)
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
func Fn4991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, z, at, A, C, au, av, e, j, k, l, D, n, E, aw int32
	var F, G, d, ax, B, ay, az, aA, aB, aC, H, I, J, K, o, aD int32
	var aE, aF, c, L, N, O, P, aG, p, aH, aI, Q, aJ, q, R, S int32
	var h, T, U, V, W, X, Y, f, r, Z, aa, s, ab, ac, t, ad int32
	var ae, u, af, ag, v, ah, aK, aL, aM, aN, aO, ai, aj, w, ak, al int32
	var x, am, an, y, ao, ap, aq, i int32
	var ar, aP, aQ, g int64
	_, _, _, _ = ax, aB, aF, aO
	as = m.G0
	b = as - 112
	m.G0 = b
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	z = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	aP = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	C = 0
	au = m.G1
	av = Fn4926(m, l3, l1+l2<<2, b+64, b+96, C, A, au+38714)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av < C {
		goto q
	}
	if e != 0 {
		goto r
	}
	v = b + 64
d:
	ah = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 38714
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, ah+96562, b+48)
	a = m.M
q:
	if e == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aq = m.G1
	Fn4659(m, aq+38687, 693, aq+1823)
	a = m.M
	i = 0
c:
	m.G0 = b + 112
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		i = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		i = f
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = f
	goto c
n:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	f = X
	goto b
k:
	T = m.G1
	Fn4659(m, T+38687, 693, T+1823)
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
	X = W
	Y = h
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
v:
	aG = m.G2
	p = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41])))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	q = Fn4943(m, aH, aG+2553, aI, c, Q, Q, aJ)
	a = m.M
	if q == 0 {
		h = c
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = q
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S == 0 {
		X = q
		Y = c
		goto n
	}
	f = q
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 38714
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 29262
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+106450, b+16)
	a = m.M
	goto a
p:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+152))
	H = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if H != 0 {
		c = H
		goto o
	}
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		h = I
		goto k
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	h = K
	goto k
l:
	if l2 != 0 {
		goto m
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 38714
	ay = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, B+96562, b)
	a = m.M
	goto a
r:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		v = b + 64 | 4
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		v = b + 64 | 8
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		v = b + 64 | 12
		goto d
	}
	D = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	if E < 1 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aw != 48 {
		goto p
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45]))) = G
	d = *(*int32)(unsafe.Add(a, uint32(F+943364+G<<2)+3608))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	ax = m.Env.PyObject_Init(m, d, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto o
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
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 28612
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+106450, b)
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
	Fn4659(m, as+28585, 980, as+1823)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 28612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[48])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[49])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 56 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[49]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+943364+U<<2)+3716))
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
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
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
	aB = Fn4926(m, l3, G, b+56, b+72, l2, l, aA+28612)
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
	aw = Fn4926(m, l3, G, b+56, b+72, l2, l, av+28612)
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
	Fn4659(m, ae+28585, 980, ae+1823)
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
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 21302
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+106450, b)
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
	Fn4659(m, as+21275, 1216, as+1823)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 21302
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[55])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[56])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 64 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[56]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+943364+U<<2)+4040))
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
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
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
	aB = Fn4926(m, l3, G, b+56, b+72, l2, l, aA+21302)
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
	aw = Fn4926(m, l3, G, b+56, b+72, l2, l, av+21302)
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
	Fn4659(m, ae+21275, 1216, ae+1823)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 98260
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
	aT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[59])))
	y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[60])))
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
	a2 = m.Env.PyErr_Format(m, a1, ab+67446, c+16)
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
	Fn4659(m, aD+37198, 1289, aD+1823)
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
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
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
	ay = Fn5817(m, l3, l1+l2<<2, b+64, b+128, p, i, ax+55686)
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
	e = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 55686
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, al+96562, b+48)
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
	Fn5720(m, aq+55664, 577, aq+1906)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + 55686
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + 29262
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, f+106450, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 55686
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, k+96562, b)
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
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+106450, b)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[74])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[72])))
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[75])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[74])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	v = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+106450, b+32)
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
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 40619
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+106450, b)
	a = m.M
b:
	J = m.G1
	Fn6255(m, J+40603, 1011, J+2714)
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
	Fn6255(m, am+40603, 1012, am+2714)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[74])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[72])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[74])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	v = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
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
	at = Fn6687(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, as+40619, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 40619
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+106450, b+32)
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
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 56429
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106450, b)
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
	Fn6255(m, at+56392, 2350, at+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 56429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[79])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 32 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[80]))) = W
	e = *(*int32)(unsafe.Add(a, uint32(V+958836+W<<2)+uint32(_consts[81])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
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
	aC = Fn6687(m, l3, I, b+56, B, b+72, l2, l, aB+56429, B)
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
	ax = Fn6687(m, l3, I, b+56, y, b+72, l2, l, aw+56429, y)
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
	Fn6255(m, af+56392, 2350, af+2714)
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
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 73645
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106450, b)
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
	Fn6255(m, at+73608, 2362, at+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 73645
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[88])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 28 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[88]))) = W
	e = *(*int32)(unsafe.Add(a, uint32(V+958836+W<<2)+uint32(_consts[89])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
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
	aC = Fn6687(m, l3, I, b+56, A, b+72, l2, l, aB+73645, A)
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
	ax = Fn6687(m, l3, I, b+56, x, b+72, l2, l, aw+73645, x)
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
	Fn6255(m, af+73608, 2362, af+2714)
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
func Fn6900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, v, J, w, K, x, aw, ax, y, L, z int32
	var N, n, ay, az, aA, A, aB, aC, O, B, C, P, aD, Q, R, D int32
	var e, f, aE, aF, aG, aH, S, T, o, E, F, U, aI, V, W, g int32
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
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 15864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106450, b)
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
	Fn6255(m, at+15827, 2377, at+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 15864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+106450, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 24 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[96]))) = W
	g = *(*int32)(unsafe.Add(a, uint32(V+958836+W<<2)+uint32(_consts[97])))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	p = Fn6695(m, aM, aL+3539, aN, c, aO, aP, aQ)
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
	e = D
	f = b + 72 + D<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	A = 0
	aB = m.G1
	aC = Fn6687(m, l3, I, b+56, A, b+72, l2, l, aB+15864, A)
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
	ax = Fn6687(m, l3, I, b+56, x, b+72, l2, l, aw+15864, x)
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
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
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
	Fn6255(m, af+15827, 2377, af+2714)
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
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[102])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 26893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106450, b)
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
	Fn6255(m, at+26867, 2990, at+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 26893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[103])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[104])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 60 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[104]))) = W
	c = *(*int32)(unsafe.Add(a, uint32(V+958836+W<<2)+uint32(_consts[105])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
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
	aC = Fn6687(m, l3, I, b+56, B, b+72, l2, l, aB+26893, B)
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
	ax = Fn6687(m, l3, I, b+56, y, b+72, l2, l, aw+26893, y)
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
	Fn6255(m, af+26867, 2990, af+2714)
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
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	t = Fn7156(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	u = Fn7156(m, b+40, b+48, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	v = Fn7156(m, b+36, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	w = Fn7156(m, b+32, b+48, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	bm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bm
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	x = Fn7156(m, b+28, b+48, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	y = Fn7156(m, b+24, b+48, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	z = Fn7156(m, b+20, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	A = Fn7156(m, b+16, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149]))) = A
	if A == 0 {
		goto a
	}
	o = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	B = Fn7156(m, b+12, b+48, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	C = Fn7156(m, b+8, b+48, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156]))) = C
	if C == 0 {
		goto a
	}
	k = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	D = Fn7156(m, b+4, b+48, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159]))) = D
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
func Fn7268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, f, g int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[161])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn7155(m, ar+94120, 94, ar+2472)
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
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[162])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[163])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[163]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+969396+U<<2)+760))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	p = Fn7270(m, aK, aJ+4090, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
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
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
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
	f = B
	g = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7261(m, l3, G, b+56, b+72, l2, l, az+94558)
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
	au = m.G1
	av = Fn7261(m, l3, G, b+56, b+72, l2, l, au+94558)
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
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	d = ah
	goto f
h:
	ad = m.G1
	Fn7155(m, ad+94120, 94, ad+2472)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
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
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[161])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+106450, b)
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
	Fn7155(m, ar+94448, 204, ar+2472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+106450, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[168])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aG != 48 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[168]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+969396+U<<2)+796))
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
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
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
	aA = Fn7261(m, l3, G, b+56, b+72, l2, n, az+94558)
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
	av = Fn7261(m, l3, G, b+56, b+72, l2, n, au+94558)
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
	Fn7155(m, ad+94448, 204, ad+2472)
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
func Fn8386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, k, G, w, H, x, I, av, aw, y, J, z, K int32
	var l, ax, ay, az, aA, aB, L, A, B, N, aC, O, P, C, f, g int32
	var aD, aE, aF, aG, Q, R, n, D, E, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, o, aL, aM, ab, aN, p, ac, ad int32
	var h, ae, af, ag, ah, ai, aj, e, q, ak, al, r, am, an, i, s int32
	var aO, aP, aQ, t, ao, ap, u, aq, ar, as, j int32
	var aR, v int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 46880
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+106450, b)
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
	Fn8160(m, as+46864, 268, as+1010)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 46880
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+106450, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
e:
	R = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[172])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[173])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 36 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[173]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+977188+U<<2)+2428))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	aI = m.Env.PyObject_Init(m, c, n)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aK = m.G2
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	p = Fn8352(m, aL, aK+4676, aM, d, ab, ab, aN)
	a = m.M
	if p == 0 {
		h = d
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
		j = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		j = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = e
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
		i = A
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
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		i = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto z
	}
	i = f + 1
	goto a
o:
	aA = m.G1
	aB = Fn8329(m, l3, G, b+56, b+72, l2, k, aA+46880)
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
	aw = Fn8329(m, l3, G, b+56, b+72, l2, k, av+46880)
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
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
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
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ai
	goto f
h:
	ae = m.G1
	Fn8160(m, ae+46864, 268, ae+1010)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		e = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto f
	}
	ai = ah
	aj = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		h = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	h = Y
	goto h
}
func Fn8782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, ay, b, az, C, D, N, aA, aB, i, t, aC, aD, aE, u, O int32
	var c, aF, P, aG, Q, aH, v, aI, aJ, aK, R, S, aL, j, T, U int32
	var E, V, aM, aN, W, X, Y, aO, w, aP, x, aQ, aR, k, q, F int32
	var l, Z, aa, ab, aS, ac, aT, ad, aU, aV, n, p, ae, af, ag, ah int32
	var y, ai, aj, aW, aX, d, G, H, ak, aY, al, aZ, am, a0, a1, o int32
	var z, an, ao, ap, aq, ar, as, r, I, J, K, e, f, g, h, at int32
	var au, A, B, av, aw, ax, s int32
	var a2 int64
	_, _ = aE, aK
	L = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	az = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == L {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 96171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107070
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, v+106450, b)
	a = m.M
b:
	ax = m.G1
	Fn8579(m, ax+96152, 954, ax+1614)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
h:
	T = 956
	U = 0
	if j != 0 {
		goto r
	}
	E = 0
	e = E
	f = E
	g = E
	h = T
a:
	Fn8550(m, f)
	a = m.M
	Fn8550(m, g)
	a = m.M
	Fn8550(m, e)
	a = m.M
	at = m.G1
	Fn8579(m, at+96152, h, at+1614)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == 0 {
		s = U
		goto d
	}
	A = au
	B = U
s:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		s = B
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	if aw != 0 {
		s = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = B
	goto d
t:
	aL = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	j = aL
	goto h
u:
	if i == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	aF = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[179])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if Q == 0 {
		goto t
	}
	aH = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	j = aH
	goto h
f:
	if l2 != 1 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	c = u
	goto e
g:
	aA = m.G1
	aB = Fn8680(m, l3, l1+l2<<2, b+64, b+76, l2, C, aA+96171)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB < 0 {
		goto u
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 96171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107070
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, t+106450, b+32)
	a = m.M
	goto b
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto g
r:
	V = 0
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[180])))
	W = Fn8710(m, j, aN)
	a = m.M
	if W < V {
		I = V
		J = j
		K = T
		goto i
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
	aO = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[179])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if W == 0 {
		goto x
	}
	if x == 0 {
		goto y
	}
	aQ = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	k = aQ
z:
	q = 957
	F = 0
	if k != 0 {
		goto A
	}
	I = 0
	J = F
	K = q
i:
	e = I
	f = J
	g = 0
	h = K
	goto a
c:
	A = c
	B = r
	goto s
k:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	r = as
	goto c
x:
	if x == 0 {
		goto B
	}
	aW = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	d = aW
C:
	G = 959
	H = 0
	if d != 0 {
		goto D
	}
	ak = 0
	e = ak
	f = ak
	g = H
	h = G
	goto a
y:
	aR = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	k = aR
	goto z
A:
	l = m.Env.PyNumber_Negative(m, k)
	a = m.M
	if l == 0 {
		Z = 0
		e = Z
		f = k
		g = Z
		h = q
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aS = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[181])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ad == 0 {
		goto E
	}
	aU = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	n = aU
F:
	if n != 0 {
		goto G
	}
	e = 0
	f = F
	g = l
	h = q
	goto a
E:
	aV = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	n = aV
	goto F
G:
	p = m.Env.PyNumber_FloorDivide(m, l, n)
	a = m.M
	if p == 0 {
		e = 0
		f = n
		g = l
		h = q
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	y = m.Env.PyNumber_Negative(m, p)
	a = m.M
	if y == 0 {
		I = p
		J = F
		K = q
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		r = y
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj == 0 {
		ar = p
		as = y
		goto k
	}
	r = y
	goto c
B:
	aX = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	d = aX
	goto C
D:
	aY = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[181])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if am == 0 {
		goto H
	}
	a0 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	o = a0
I:
	if o != 0 {
		goto J
	}
	e = 0
	f = d
	g = H
	h = G
	goto a
H:
	a1 = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	o = a1
	goto I
J:
	z = m.Env.PyNumber_FloorDivide(m, d, o)
	a = m.M
	if z == 0 {
		e = o
		f = d
		g = H
		h = G
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		r = z
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		r = z
		goto c
	}
	ar = o
	as = z
	goto k
}
func Fn9376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9210(m, l0)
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
	Fn9367(m)
	a = m.M
	Fn9199(m, aE+37198, 138, aE+3054)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[182])))
	D = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[183])))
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
	d = Fn9192(m, n, an, am)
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
	m.Env.PyErr_SetString(m, aK, aI+38840)
	a = m.M
	goto a
G:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(f))) = J + 98260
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
	aY = Fn9223(m, V, aX)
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
	ah = Fn9206(m, D)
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
func Fn9896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[184])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 67518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+106450, b)
	a = m.M
a:
	ap = m.G1
	Fn9839(m, ap+67513, 122, ap+3278)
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
	Fn9839(m, am+67513, j, am+3278)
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[185])))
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
	at = Fn9879(m, l3, l1+l2<<2, b+64, b+60, l2, u, as+67518)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 67518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107070
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+106450, b+32)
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
	aC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[186])))
	w = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[187])))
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
	L = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[188])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[186])))
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[189])))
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
	Z = Fn9838(m, n, X, Y)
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
	K = Fn9845(m, w)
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
	S = Fn9845(m, x)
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
func Fn10222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[190])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 19550
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+106450, b)
	a = m.M
b:
	at = m.G1
	Fn10023(m, at+19525, 800, at+1036)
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
	Fn10023(m, aq+19525, f, aq+1036)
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
	H = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[191])))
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
	ax = Fn10124(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, aw+19550, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 19550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106450, b+32)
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
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[193])))
	g = Fn10004(m, aK)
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
	l = Fn10007(m, k, S, T, U)
	a = m.M
	Fn9990(m, y)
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
	Fn10060(m, l, z, z, z)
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
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[191])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[192])))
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
func Fn10251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, v, J, w, K, x, aw, ax, y, L, z int32
	var N, n, ay, az, aA, A, aB, aC, O, B, C, P, aD, Q, R, D int32
	var e, f, aE, aF, aG, aH, S, T, o, E, F, U, aI, V, W, g int32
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
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[195])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 71512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106450, b)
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
	Fn10023(m, at+71485, 1133, at+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 71512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+106450, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[196])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[197])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 24 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[197]))) = W
	g = *(*int32)(unsafe.Add(a, uint32(V+1010020+W<<2)+2816))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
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
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	p = Fn10233(m, aM, aL+5692, aN, c, aO, aP, aQ)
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
	e = D
	f = b + 72 + D<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	A = 0
	aB = m.G1
	aC = Fn10124(m, l3, I, b+56, A, b+72, l2, l, aB+71512, A)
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
	ax = Fn10124(m, l3, I, b+56, x, b+72, l2, l, aw+71512, x)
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
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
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
	Fn10023(m, af+71485, 1133, af+1036)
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
func Fn10442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aY = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[203])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, s+106450, b)
	a = m.M
a:
	ao = m.G1
	Fn10304(m, ao+90040, 391, ao+2132)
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
	I = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[205])))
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
	Fn10278(m, l)
	a = m.M
	Fn10278(m, n)
	a = m.M
	Fn10278(m, o)
	a = m.M
	ak = m.G1
	Fn10304(m, ak+90040, 392, ak+2132)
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
	E = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[204])))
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
	as = Fn10396(m, l3, l1+l2<<2, b+64, b+60, l2, x, ar+90405)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+106450, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[206])))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = m.G33
	if aJ == aK {
		c = t
		goto z
	}
	O = Fn10414(m, t, aI)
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
	R = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[207])))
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
	j = Fn10296(m, i, b+88|4, -2147483648)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[206])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aS = m.G33
	if aR == aS {
		f = u
		goto D
	}
	V = Fn10414(m, u, aQ)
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
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[210])))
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
	ae = Fn10415(m, b+64, 5, aW+aX+4, Z<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Z)>>(uint(ac)%32))&ad|(Y<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Y)>>(uint(ac)%32))&ad))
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
func Fn10684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, as, b, F, u, v, G, w, H, x, I, at, au, J, av, j int32
	var K, y, L, aw, N, ax, O, z, ay, k, az, aA, aB, l, P, Q int32
	var n, R, S, o, T, A, B, C, U, aC, p, V, D, aD, W, aE int32
	var X, c, q, f, E, aF, Y, aG, d, Z, aH, aI, aa, ab, ac, e int32
	var aJ, ad, ae, af, aK, aL, aM, r, ag, ah, s, ai, aj, ak, al, g int32
	var am, an, ao, ap, t, aq, ar, h int32
	var aN, aO int64
	_, _, _ = aB, aJ, aM
	i = 0
	as = m.G0
	b = as - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	F = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	if l3 == i {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 73486
	aJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	ad = e + 7868
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 1 {
		goto v
	}
	ae = 3
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	if l2 < 1 {
		goto x
	}
	af = e + 29262
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, e+106450, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	Fn10613(m, ak+73458, 141, ak+3015)
	a = m.M
	h = 0
b:
	m.G0 = b + 112
	return h
l:
	if f == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		h = g
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		h = g
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = g
	goto b
n:
	al = m.G1
	Fn10613(m, al+73458, 147, al+3015)
	a = m.M
	g = E
	goto l
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	aF = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	Y = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG
	d = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[215])))
	if d == E {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
z:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[216])))
	aa = m.Env.PyObject_Vectorcall(m, aI, b+80|4, int32(-2147483645), d)
	a = m.M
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
	if aa == 0 {
		goto n
	}
	g = aa
	goto l
h:
	switch l2 + -1 {
	case 0:
		A = 0
		B = i
		goto p
	case 1:
		S = i
		goto q
	case 2:
		goto A
	default:
		goto s
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
i:
	at = m.G1
	au = Fn10669(m, l3, l1+l2<<2, b+80, b+64, l2, u, at+73486)
	a = m.M
	if au < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J != 0 {
		y = J
		goto B
	}
	av = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[213])))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	y = j
B:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L != 0 {
		z = L
		goto D
	}
	aw = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < N {
		goto E
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = N + 1
E:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	z = O
D:
	if l2 != 0 {
		c = y
		q = z
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay != 0 {
		c = y
		q = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 73486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107070
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+106450, b+32)
	a = m.M
	goto d
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto i
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto j
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto k
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	if A != 0 {
		D = A
		goto J
	}
	aC = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[213])))
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	D = p
J:
	if B != 0 {
		c = D
		q = B
		goto c
	}
	aD = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < W {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = W + 1
L:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	c = D
	q = X
	goto c
q:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	A = o
	B = S
	goto p
A:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	S = n
	goto q
t:
	ad = e + 8549
	goto u
v:
	ae = 1
	goto w
x:
	af = e + 107070
	goto y
}
func Fn10977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, av, b, aw, y, z, J, A, ax, ay, l, r, az, aA, aB, s int32
	var K, j, B, e, L, aC, aD, N, t, aE, aF, aG, O, P, Q, R int32
	var u, aH, S, C, c, v, f, d, aI, aJ, T, aK, D, U, E, V int32
	var W, F, G, X, Y, aL, aM, aN, Z, aa, ab, ac, H, w, g, ad int32
	var ae, aO, af, aP, ag, aQ, aR, n, aS, ah, ai, o, p, aj, ak, h int32
	var i, al, am, an, ao, ap, aq, ar, k, x, as, at, au, q int32
	var aT int64
	_, _ = aB, aG
	I = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	aw = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == I {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 26363
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107070
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+106450, b)
	a = m.M
a:
	au = m.G1
	Fn10735(m, au+26332, 347, au+3421)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		q = k
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		q = k
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		q = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = k
	goto e
d:
	ar = m.G1
	Fn10735(m, ar+26332, 352, ar+3421)
	a = m.M
	k = B
	goto c
b:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if i == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if h == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
h:
	f = C
	d = 0
i:
	if v != 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G11
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI != aJ {
		goto v
	}
	if T <= f {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aK+f<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if U < 1073741824 {
		W = U
		F = D
		goto o
	}
	G = D
p:
	w = f + 1
	g = G
w:
	if d == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aO = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[218])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if ag == 0 {
		goto x
	}
	aQ = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	n = aQ
y:
	if n != 0 {
		goto z
	}
	o = 0
	p = g
q:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		h = o
		i = c
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		h = o
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
	i = c
	goto b
A:
	R = 0
	u = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if u != 0 {
		goto B
	}
	h = R
	i = 0
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	Q = 0
	C = Q
	c = j
	v = Q
	goto h
D:
	if l == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	B = 0
	e = m.Env.PySet_New(m, B)
	a = m.M
	if e == B {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aC = m.G11
	if L == aC {
		goto E
	}
	aD = m.G13
	if L != aD {
		goto A
	}
E:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N <= 1073741823 {
		goto C
	}
	C = 0
	c = j
	v = 0
	goto h
l:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	j = s
	goto k
m:
	A = 0
	ax = m.G1
	ay = Fn10924(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, ax+26363, A)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay < A {
		goto D
	}
	if l2 != 0 {
		j = l
		goto k
	}
	if l != 0 {
		j = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 26363
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107070
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+106450, b+32)
	a = m.M
	goto a
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
B:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if S == 0 {
		h = R
		i = u
		goto b
	}
	C = -1
	c = u
	v = S
	goto h
H:
	H = 0
	if d == H {
		h = H
		i = c
		goto b
	}
	o = H
	p = d
	goto q
f:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if d != 0 {
		goto I
	}
	k = e
	goto c
u:
	X = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if X != 0 {
		w = f
		g = X
		goto w
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto f
	}
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = Fn10758(m, Y, aM)
	a = m.M
	if aN == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
	G = F
	goto p
v:
	if T <= f {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16+f<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		G = E
		goto p
	}
	W = V
	F = E
	goto o
I:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ab <= 1073741823) {
		k = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto c
x:
	aR = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	n = aR
	goto y
z:
	aS = m.Env.PySet_Add(m, e, n)
	a = m.M
	if aS != 0 {
		o = n
		p = g
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		f = w
		d = g
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		f = w
		d = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = w
	d = g
	goto i
}
func Fn10978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, av, b, aw, y, z, J, A, ax, ay, l, r, az, aA, aB, s int32
	var K, j, B, e, L, aC, aD, N, t, aE, aF, aG, O, P, Q, R int32
	var u, aH, S, C, c, v, f, d, aI, aJ, T, aK, D, U, E, V int32
	var W, F, G, X, Y, aL, aM, aN, Z, aa, ab, ac, H, w, g, ad int32
	var ae, aO, af, aP, ag, aQ, aR, n, aS, ah, ai, o, p, aj, ak, h int32
	var i, al, am, an, ao, ap, aq, ar, k, x, as, at, au, q int32
	var aT int64
	_, _ = aB, aG
	I = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	aw = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == I {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 20423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107070
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+106450, b)
	a = m.M
a:
	au = m.G1
	Fn10735(m, au+20350, 354, au+3421)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		q = k
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		q = k
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		q = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = k
	goto e
d:
	ar = m.G1
	Fn10735(m, ar+20350, 359, ar+3421)
	a = m.M
	k = B
	goto c
b:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if i == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if h == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
h:
	f = C
	d = 0
i:
	if v != 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G11
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI != aJ {
		goto v
	}
	if T <= f {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aK+f<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if U < 1073741824 {
		W = U
		F = D
		goto o
	}
	G = D
p:
	w = f + 1
	g = G
w:
	if d == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aO = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[219])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if ag == 0 {
		goto x
	}
	aQ = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	n = aQ
y:
	if n != 0 {
		goto z
	}
	o = 0
	p = g
q:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		h = o
		i = c
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		h = o
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
	i = c
	goto b
A:
	R = 0
	u = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if u != 0 {
		goto B
	}
	h = R
	i = 0
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	Q = 0
	C = Q
	c = j
	v = Q
	goto h
D:
	if l == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	B = 0
	e = m.Env.PySet_New(m, B)
	a = m.M
	if e == B {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aC = m.G11
	if L == aC {
		goto E
	}
	aD = m.G13
	if L != aD {
		goto A
	}
E:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N <= 1073741823 {
		goto C
	}
	C = 0
	c = j
	v = 0
	goto h
l:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	j = s
	goto k
m:
	A = 0
	ax = m.G1
	ay = Fn10924(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, ax+20423, A)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay < A {
		goto D
	}
	if l2 != 0 {
		j = l
		goto k
	}
	if l != 0 {
		j = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 20423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107070
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+106450, b+32)
	a = m.M
	goto a
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
B:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if S == 0 {
		h = R
		i = u
		goto b
	}
	C = -1
	c = u
	v = S
	goto h
H:
	H = 0
	if d == H {
		h = H
		i = c
		goto b
	}
	o = H
	p = d
	goto q
f:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if d != 0 {
		goto I
	}
	k = e
	goto c
u:
	X = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if X != 0 {
		w = f
		g = X
		goto w
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto f
	}
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = Fn10758(m, Y, aM)
	a = m.M
	if aN == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
	G = F
	goto p
v:
	if T <= f {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16+f<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		G = E
		goto p
	}
	W = V
	F = E
	goto o
I:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ab <= 1073741823) {
		k = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto c
x:
	aR = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	n = aR
	goto y
z:
	aS = m.Env.PySet_Add(m, e, n)
	a = m.M
	if aS != 0 {
		o = n
		p = g
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		f = w
		d = g
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		f = w
		d = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = w
	d = g
	goto i
}
func Fn10987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a9 = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[217])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107070
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+106450, b)
	a = m.M
a:
	al = m.G1
	Fn10735(m, al+90146, 395, al+3421)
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
	S = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[222])))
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
	Fn10692(m, u)
	a = m.M
	Fn10692(m, t)
	a = m.M
	Fn10692(m, v)
	a = m.M
	ae = m.G1
	Fn10735(m, ae+90146, 396, ae+3421)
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
	J = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[220])))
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
	ap = Fn10924(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, ao+90405, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107070
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+106450, b+32)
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
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[221])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[225])))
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
	ac = Fn10968(m, b+64, 5, a7+a8+F, Y<<(uint(F)%32)>>(uint(Z)%32)+int32(uint32(Y)>>(uint(aa)%32))&ab|(X<<(uint(F)%32)>>(uint(Z)%32)+int32(uint32(X)>>(uint(aa)%32))&ab))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[221])))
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
func Fn11432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, au, b, d, y, z, h, A, B, av, u, v, C, D, E, aw int32
	var ax, g, F, G, H, I, J, K, L, N, O, P, p, Q, q, ay int32
	var az, aA, c, R, aB, S, aC, aD, aE, j, T, U, e, V, W, f int32
	var w, aF, X, aG, aH, Y, aI, aJ, aK, aL, Z, r, aa, ab, ac, ad int32
	var ae, af, ag, ah, k, l, ai, aM, x, s, aj, n, ak, al, am, an int32
	var ao, t, aN, aO, aP, ap, aq, ar, as, at, o int32
	var aQ int64
	_, _, _ = aA, aE, aP
	i = 0
	au = m.G0
	b = au - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		o = i
		goto b
	}
	y = 1
	if y < l2 {
		goto r
	}
	z = y
s:
	h = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if h != 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		o = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		ao = i
		goto f
	}
	o = i
b:
	m.G0 = b + 96
	return o
a:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	at = m.G1
	Fn11359(m, at+41756, 131, at+1730)
	a = m.M
	o = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 41930
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 107070
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+106450, b+48)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = ao
	goto b
t:
	av = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if l2 == 0 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
u:
	D = 1
	if l2 < D {
		goto w
	}
	E = D
x:
	aw = m.G1
	ax = Fn11420(m, l3, l1+l2<<2, b+80, d, b+92, E, u, aw+41930, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax < 0 {
		goto y
	}
	if 0 < l2 {
		c = g
		goto d
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto z
	}
	G = l2
	H = F
A:
	if g == 0 {
		goto i
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto A
	}
	K = I
z:
	if uint32(l2+6) < 7 {
		c = g
		goto d
	}
	L = K + -1
B:
	if g == 0 {
		goto i
	}
	N = L + 8
	if N != 0 {
		L = N
		goto B
	}
	c = g
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aB != 0 {
		goto C
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 79454
	aC = m.G17
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, S+67446, b+32)
	a = m.M
D:
	T = 0
	k = T
	l = T
c:
	Fn11346(m, k)
	a = m.M
	Fn11346(m, l)
	a = m.M
	ai = m.G1
	Fn11359(m, ai+41756, 133, ai+1730)
	a = m.M
	if c != 0 {
		goto E
	}
	n = 0
e:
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
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		o = n
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		o = n
		goto b
	}
	ao = n
	goto f
r:
	z = l2
	goto s
j:
	if l2 < 1 {
		goto F
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
	c = p
	goto d
w:
	E = l2
	goto x
y:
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
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 41930
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, q+106450, b)
	a = m.M
	goto a
l:
	if 1073741823 < x {
		n = s
		goto e
	}
	aj = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		n = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = s
	goto e
G:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	e = m.Env.PyNumber_Add(m, j, h)
	a = m.M
	if e != 0 {
		goto I
	}
	k = j
	l = 0
	goto c
C:
	j = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if j != 0 {
		goto G
	}
	goto D
I:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		k = 0
		l = e
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aF)+64))
	if X == 0 {
		goto J
	}
	aG = m.G1
	aH = m.Env.Py_EnterRecursiveCall(m, aG+14230)
	a = m.M
	if aH != 0 {
		k = f
		l = e
		goto c
	}
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, w, e, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Y != 0 {
		r = Y
		goto n
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI != 0 {
		k = f
		l = e
		goto c
	}
	aJ = m.G1
	aK = m.G24
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+53042)
	a = m.M
	k = f
	l = e
	goto c
n:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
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
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag <= 1073741823 {
		goto K
	}
	n = c
	goto e
J:
	Z = m.Env.PyObject_Call(m, w, e, f)
	a = m.M
	if Z == 0 {
		k = f
		l = e
		goto c
	}
	r = Z
	goto n
K:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	x = ah
	s = c
	goto l
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aM
	s = 0
	goto l
}
func Fn11574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[228])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 92333
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+106450, b)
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
	Fn11450(m, ai+92082, 167, ai+1690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 92333
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29262
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+106450, b+32)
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[229])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[230])))
	S = m.Env.PyObject_GetIter(m, aE)
	a = m.M
	if S != 0 {
		i = S
		goto m
	}
	h = 169
b:
	Z = m.G1
	Fn11450(m, Z+92082, h, Z+1690)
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
	ar = Fn11546(m, l3, A, b+56, b+72, l2, l, aq+92333)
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
	am = Fn11546(m, l3, A, b+56, b+72, l2, l, al+92333)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[231])))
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
func Fn12018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, l, G, w, H, x, I, av, aw, y, J, z, K int32
	var n, ax, ay, az, aA, aB, L, A, B, N, aC, O, P, C, f, g int32
	var aD, aE, aF, aG, Q, R, o, D, E, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, p, aL, aM, ab, aN, q, ac, ad int32
	var h, ae, af, ag, ah, ai, aj, e, r, ak, al, s, am, an, i, t int32
	var aO, aP, aQ, u, ao, ap, v, aq, ar, as, j int32
	var aR, k int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[233])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 72018
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+106450, b)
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
	Fn11792(m, as+72008, 197, as+1278)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 72018
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+106450, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[234])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[235])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 40 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[235]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+1024580+U<<2)+3856))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	aI = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aK = m.G2
	p = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[236])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[237])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[238])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[239])))
	q = Fn11997(m, aL, aK+6743, aM, d, ab, ab, aN)
	a = m.M
	if q == 0 {
		h = d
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
		j = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		j = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = e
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
		i = A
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
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		i = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto z
	}
	i = f + 1
	goto a
o:
	aA = m.G1
	aB = Fn11978(m, l3, G, b+56, b+72, l2, l, aA+72018)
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
	aw = Fn11978(m, l3, G, b+56, b+72, l2, l, av+72018)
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
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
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
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ai
	goto f
h:
	ae = m.G1
	Fn11792(m, ae+72008, 197, ae+1278)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		e = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto f
	}
	ai = ah
	aj = h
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
		h = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	h = Y
	goto h
}
func Fn12098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, A, b, B, l, n, p, C, D, d, e, E, F, G, f, q int32
	var c, H, r, I, s, J, g, K, L, N, t, u, O, h, i, v int32
	var w, j, x, y, z, k int32
	var P int64
	_, _ = G, N
	o = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	B = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == o {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3612
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107070
	K = m.G16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, g+106450, b)
	a = m.M
a:
	z = m.G1
	Fn11792(m, z+3589, 607, z+1278)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	if h == 0 {
		goto g
	}
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	j = i
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		k = j
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto c
l:
	O = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	h = O
	goto f
m:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	H = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[241])))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(I)+72))
	if s == 0 {
		goto l
	}
	J = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	h = J
	goto f
d:
	if l2 != 1 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	c = f
	goto b
e:
	C = m.G1
	D = Fn11978(m, l3, l1+l2<<2, b+64, b+76, l2, l, C+3612)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D < 0 {
		goto m
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 3612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107070
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+106450, b+32)
	a = m.M
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto e
g:
	Fn11751(m, h)
	a = m.M
	w = m.G1
	Fn11792(m, w+3589, 608, w+1278)
	a = m.M
	j = 0
	goto k
}
func Fn12181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 50583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+106450, b)
	a = m.M
a:
	as = m.G1
	Fn11792(m, as+50559, 1464, as+1278)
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
	Fn11751(m, n)
	a = m.M
	Fn11751(m, l)
	a = m.M
	Fn11751(m, k)
	a = m.M
	ao = m.G1
	Fn11792(m, ao+50559, o, ao+1278)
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
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[242])))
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
	aw = Fn11978(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+50583)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 50583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106450, b+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[243])))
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
	j = Fn11785(m, e, b+76, -2147483647)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[244])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn11979(m, u, aM)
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
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[245])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[244])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn11979(m, v, aU)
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[246])))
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
	aj = Fn12022(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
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
func Fn12182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 54808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+106450, b)
	a = m.M
a:
	as = m.G1
	Fn11792(m, as+54784, 1469, as+1278)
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
	Fn11751(m, n)
	a = m.M
	Fn11751(m, l)
	a = m.M
	Fn11751(m, k)
	a = m.M
	ao = m.G1
	Fn11792(m, ao+54784, o, ao+1278)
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
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[242])))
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
	aw = Fn11978(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+54808)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 54808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106450, b+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[243])))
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
	j = Fn11785(m, e, b+76, -2147483647)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[244])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn11979(m, u, aM)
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
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[247])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[244])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn11979(m, v, aU)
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[246])))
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
	aj = Fn12022(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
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
func Fn12183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 54565
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+106450, b)
	a = m.M
a:
	as = m.G1
	Fn11792(m, as+54541, 1474, as+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	t = 1476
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
	Fn11751(m, n)
	a = m.M
	Fn11751(m, l)
	a = m.M
	Fn11751(m, k)
	a = m.M
	ao = m.G1
	Fn11792(m, ao+54541, o, ao+1278)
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
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[242])))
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
	aw = Fn11978(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+54565)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 54565
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106450, b+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[243])))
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
	j = Fn11785(m, e, b+76, -2147483647)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[244])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn11979(m, u, aM)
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
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[248])))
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
	o = 1477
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[244])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn11979(m, v, aU)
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[246])))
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
	aj = Fn12022(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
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
func Fn12235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 50583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+106450, b)
	a = m.M
a:
	as = m.G1
	Fn11792(m, as+50520, 2258, as+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	t = 2260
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
	Fn11751(m, n)
	a = m.M
	Fn11751(m, l)
	a = m.M
	Fn11751(m, k)
	a = m.M
	ao = m.G1
	Fn11792(m, ao+50520, o, ao+1278)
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
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[242])))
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
	aw = Fn11978(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+50583)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 50583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106450, b+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[243])))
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
	j = Fn11785(m, e, b+76, -2147483647)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[244])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn11979(m, u, aM)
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
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[245])))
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
	o = 2261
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[244])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn11979(m, v, aU)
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[246])))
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
	aj = Fn12022(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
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
func Fn12236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 54808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+106450, b)
	a = m.M
a:
	as = m.G1
	Fn11792(m, as+54747, 2263, as+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	t = 2265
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
	Fn11751(m, n)
	a = m.M
	Fn11751(m, l)
	a = m.M
	Fn11751(m, k)
	a = m.M
	ao = m.G1
	Fn11792(m, ao+54747, o, ao+1278)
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
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[242])))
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
	aw = Fn11978(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+54808)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 54808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106450, b+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[243])))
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
	j = Fn11785(m, e, b+76, -2147483647)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[244])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn11979(m, u, aM)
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
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[247])))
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
	o = 2266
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[244])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn11979(m, v, aU)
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[246])))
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
	aj = Fn12022(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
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
func Fn12237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 54565
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+106450, b)
	a = m.M
a:
	as = m.G1
	Fn11792(m, as+54503, 2268, as+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	t = 2270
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
	Fn11751(m, n)
	a = m.M
	Fn11751(m, l)
	a = m.M
	Fn11751(m, k)
	a = m.M
	ao = m.G1
	Fn11792(m, ao+54503, o, ao+1278)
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
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[242])))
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
	aw = Fn11978(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+54565)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 54565
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106450, b+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[243])))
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
	j = Fn11785(m, e, b+76, -2147483647)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[244])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn11979(m, u, aM)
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
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[248])))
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
	o = 2271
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[244])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn11979(m, v, aU)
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[246])))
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
	aj = Fn12022(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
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
