//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p114"
	"unsafe"
)

func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ar, b, as, t, u, B, v, at, au, f, p, av, aw, ax, q int32
	var C, d, D, ay, w, az, k, E, r, aA, aB, aC, F, G, H, aD int32
	var aE, aF, I, c, aG, J, aH, K, aI, aJ, e, x, aK, L, aL, N int32
	var aM, aN, g, aO, O, aP, P, aQ, aR, h, i, Q, R, S, T, U int32
	var V, aS, aT, y, z, W, X, Y, Z, l, j, aa, ab, aU, aV, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, n, s, ao, ap, aq int32
	var o int32
	var aW int64
	_, _ = ax, aC
	A = 0
	ar = m.G0
	b = ar - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	as = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 30147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 123923
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, r+123345, b)
	a = m.M
b:
	aq = m.G1
	Fn388(m, aq+30128, 3084, aq+2422)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		o = n
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		o = n
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = n
	goto c
a:
	an = m.G1
	Fn388(m, an+30128, 3086, an+2422)
	a = m.M
	n = 0
	goto j
d:
	aG = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[3])))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if K == 0 {
		goto t
	}
	aI = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	e = aI
u:
	x = 0
	if e == x {
		i = x
		goto k
	}
	aK = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if N == 0 {
		goto v
	}
	aM = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	g = aM
w:
	if g == 0 {
		i = x
		goto k
	}
	aO = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[5])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if P == 0 {
		goto x
	}
	aQ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	h = aQ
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
	aD = m.G11
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, H, aE)
	a = m.M
	if aF == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	I = Fn410(m, w)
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
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	w = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ay, w, az)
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
	at = m.G1
	au = Fn524(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, at+30147, v)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au < v {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 30147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 123923
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+123345, b+32)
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
	aJ = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	e = aJ
	goto u
z:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = m.G43
	if aS == aT {
		goto F
	}
	l = c
	j = 0
	aa = b + 64 | 4
	ab = -2147483644
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	ac = Fn399(m, l, aa, ab)
	a = m.M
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
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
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
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if ac != 0 {
		n = ac
		goto j
	}
	goto a
v:
	aN = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	g = aN
	goto w
x:
	aR = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	h = aR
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
	ab = 5
	goto G
}
func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aH, b, aI, I, J, S, K, aJ, aK, h, v, aL, aM, aN, w int32
	var T, g, aO, U, aP, V, aQ, x, aR, aS, aT, W, X, aU, d, Y int32
	var aV, aW, Z, aa, ab, ac, ad, y, aX, ae, aY, z, L, A, B, af int32
	var C, c, n, f, e, aZ, a0, ag, a1, N, ah, O, ai, P, aj, Q int32
	var ak, al, a2, a3, a4, am, an, ao, ap, aq, D, i, ar, as, a5, at int32
	var a6, au, a7, a8, j, a9, ba, bb, av, aw, E, o, F, G, ax, ay int32
	var p, q, r, az, aA, s, t, aB, k, l, aC, aD, H, aE, aF, aG int32
	var u int32
	var bc int64
	_, _ = aN, aT
	R = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	aI = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == R {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 26429
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 123923
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, x+123345, b)
	a = m.M
a:
	aG = m.G1
	Fn388(m, aG+26410, 4079, aG+2422)
	a = m.M
	u = 0
b:
	m.G0 = b + 80
	return u
m:
	if d != 0 {
		goto w
	}
	s = 4081
	t = 0
c:
	aB = m.G1
	Fn388(m, aB+26410, s, aB+2422)
	a = m.M
	k = t
	l = 0
n:
	if k == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		u = l
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aE {
		u = l
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aF
	if aF != 0 {
		u = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	u = l
	goto b
x:
	aU = m.Env.PyObject_GetAttr(m, g, U)
	a = m.M
	d = aU
	goto m
y:
	if h == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	aO = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[7])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if V == 0 {
		goto x
	}
	aQ = m.T0[V].(func(*base.Module, int32, int32) int32)(m, g, U)
	a = m.M
	d = aQ
	goto m
k:
	if l2 != 1 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	g = w
	goto f
l:
	K = 0
	aJ = m.G1
	aK = Fn524(m, l3, l1+l2<<2, b+64, K, b+76, l2, I, aJ+26429, K)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK < K {
		goto y
	}
	if l2 != 0 {
		g = h
		goto f
	}
	if h != 0 {
		g = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 26429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, v+123345, b+32)
	a = m.M
	goto a
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = S + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto l
w:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G20
	if Y == aV {
		goto B
	}
	aW = m.G21
	if Y != aW {
		goto C
	}
B:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z <= 1073741823 {
		goto D
	}
	C = 0
	c = d
	n = 0
g:
	f = C
	e = 0
h:
	if n != 0 {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G20
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto F
	}
	if ag <= f {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a1+f<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if ah < 1073741824 {
		P = N
		aj = ah
		goto o
	}
	Q = N
p:
	D = f + 1
	i = Q
G:
	if e == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	a5 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[7])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if au == 0 {
		goto H
	}
	a7 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, g, at)
	a = m.M
	j = a7
I:
	if j != 0 {
		goto J
	}
	p = 4082
	q = i
	r = c
q:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		s = p
		t = q
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		s = p
		t = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = p
	t = q
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if G == 0 {
		s = E
		t = F
		goto c
	}
	p = E
	q = F
	r = G
	goto q
s:
	if 1073741823 < L {
		C = z
		c = A
		n = B
		goto g
	}
	af = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		C = z
		c = A
		n = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = z
	c = A
	n = B
	goto g
C:
	ac = 0
	ad = 4081
	y = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if y != 0 {
		goto K
	}
	E = ad
	o = d
	F = ac
	G = 0
	goto j
D:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	ab = 0
	z = ab
	L = aa
	A = d
	B = ab
	goto s
K:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+112))
	if ae == 0 {
		E = ad
		o = d
		F = ac
		G = y
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	z = -1
	L = aY
	A = y
	B = ae
	goto s
d:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		k = e
		l = ao
		goto n
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	k = e
	l = aq
	goto n
E:
	ak = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ak != 0 {
		D = f
		i = ak
		goto G
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto d
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn440(m, al, a3)
	a = m.M
	if a4 != 0 {
		goto L
	}
	p = 4081
	q = e
	r = c
	goto q
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
	Q = P
	goto p
F:
	if ag <= f {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16+f<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		Q = O
		goto p
	}
	P = O
	aj = ai
	goto o
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
H:
	a8 = m.Env.PyObject_GetAttr(m, g, at)
	a = m.M
	j = a8
	goto I
J:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[6])))
	bb = m.Env.PyObject_SetItem(m, j, i, ba)
	a = m.M
	if !(0 <= bb) {
		E = 4082
		o = j
		F = i
		G = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		f = D
		e = i
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		f = D
		e = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = D
	e = i
	goto h
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aH, b, aI, I, J, S, K, aJ, aK, h, v, aL, aM, aN, w int32
	var T, g, aO, U, aP, V, aQ, x, aR, aS, aT, W, X, aU, d, Y int32
	var aV, aW, Z, aa, ab, ac, ad, y, aX, ae, aY, z, L, A, B, af int32
	var C, c, n, f, e, aZ, a0, ag, a1, N, ah, O, ai, P, aj, Q int32
	var ak, al, a2, a3, a4, am, an, ao, ap, aq, D, i, ar, as, a5, at int32
	var a6, au, a7, a8, j, a9, ba, bb, av, aw, E, o, F, G, ax, ay int32
	var p, q, r, az, aA, s, t, aB, k, l, aC, aD, H, aE, aF, aG int32
	var u int32
	var bc int64
	_, _ = aN, aT
	R = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	aI = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == R {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 24036
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 123923
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, x+123345, b)
	a = m.M
a:
	aG = m.G1
	Fn388(m, aG+24017, 4084, aG+2422)
	a = m.M
	u = 0
b:
	m.G0 = b + 80
	return u
m:
	if d != 0 {
		goto w
	}
	s = 4086
	t = 0
c:
	aB = m.G1
	Fn388(m, aB+24017, s, aB+2422)
	a = m.M
	k = t
	l = 0
n:
	if k == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		u = l
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aE {
		u = l
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aF
	if aF != 0 {
		u = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	u = l
	goto b
x:
	aU = m.Env.PyObject_GetAttr(m, g, U)
	a = m.M
	d = aU
	goto m
y:
	if h == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	aO = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[8])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if V == 0 {
		goto x
	}
	aQ = m.T0[V].(func(*base.Module, int32, int32) int32)(m, g, U)
	a = m.M
	d = aQ
	goto m
k:
	if l2 != 1 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	g = w
	goto f
l:
	K = 0
	aJ = m.G1
	aK = Fn524(m, l3, l1+l2<<2, b+64, K, b+76, l2, I, aJ+24036, K)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK < K {
		goto y
	}
	if l2 != 0 {
		g = h
		goto f
	}
	if h != 0 {
		g = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 24036
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, v+123345, b+32)
	a = m.M
	goto a
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = S + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto l
w:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G20
	if Y == aV {
		goto B
	}
	aW = m.G21
	if Y != aW {
		goto C
	}
B:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z <= 1073741823 {
		goto D
	}
	C = 0
	c = d
	n = 0
g:
	f = C
	e = 0
h:
	if n != 0 {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G20
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto F
	}
	if ag <= f {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a1+f<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if ah < 1073741824 {
		P = N
		aj = ah
		goto o
	}
	Q = N
p:
	D = f + 1
	i = Q
G:
	if e == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	a5 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if au == 0 {
		goto H
	}
	a7 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, g, at)
	a = m.M
	j = a7
I:
	if j != 0 {
		goto J
	}
	p = 4087
	q = i
	r = c
q:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		s = p
		t = q
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		s = p
		t = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = p
	t = q
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if G == 0 {
		s = E
		t = F
		goto c
	}
	p = E
	q = F
	r = G
	goto q
s:
	if 1073741823 < L {
		C = z
		c = A
		n = B
		goto g
	}
	af = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		C = z
		c = A
		n = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = z
	c = A
	n = B
	goto g
C:
	ac = 0
	ad = 4086
	y = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if y != 0 {
		goto K
	}
	E = ad
	o = d
	F = ac
	G = 0
	goto j
D:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	ab = 0
	z = ab
	L = aa
	A = d
	B = ab
	goto s
K:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+112))
	if ae == 0 {
		E = ad
		o = d
		F = ac
		G = y
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	z = -1
	L = aY
	A = y
	B = ae
	goto s
d:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		k = e
		l = ao
		goto n
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	k = e
	l = aq
	goto n
E:
	ak = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ak != 0 {
		D = f
		i = ak
		goto G
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto d
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn440(m, al, a3)
	a = m.M
	if a4 != 0 {
		goto L
	}
	p = 4086
	q = e
	r = c
	goto q
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
	Q = P
	goto p
F:
	if ag <= f {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16+f<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		Q = O
		goto p
	}
	P = O
	aj = ai
	goto o
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
H:
	a8 = m.Env.PyObject_GetAttr(m, g, at)
	a = m.M
	j = a8
	goto I
J:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[6])))
	bb = m.Env.PyObject_SetItem(m, j, i, ba)
	a = m.M
	if !(0 <= bb) {
		E = 4087
		o = j
		F = i
		G = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		f = D
		e = i
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		f = D
		e = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = D
	e = i
	goto h
}
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, av, b, aw, z, A, L, ax, ay, f, p, az, aA, aB, q, N int32
	var i, aC, O, aD, P, aE, r, aF, aG, aH, Q, R, aI, g, j, aJ int32
	var s, aK, aL, aM, S, c, T, U, V, B, k, l, aN, W, X, Y int32
	var C, aO, d, h, Z, aa, aP, t, u, D, e, E, ab, aQ, ac, ad int32
	var F, aR, n, G, ae, aS, af, ag, aT, ah, v, w, H, ai, aU, aj int32
	var ak, aV, al, aW, aX, aY, am, an, ao, ap, I, J, aq, ar, x, y int32
	var as, at, au, o int32
	var aZ int64
	_, _ = aB, aH
	K = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	aw = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == K {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 123923
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+123345, b)
	a = m.M
a:
	au = m.G1
	Fn1139(m, au+106606, 27, au+2368)
	a = m.M
	o = 0
b:
	m.G0 = b + 80
	return o
l:
	j = 0
	if g == j {
		I = j
		J = j
		goto m
	}
	aJ = m.G1
	s = m.Env.PyObject_Repr(m, g)
	a = m.M
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[11])))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aM = m.G17
	if aL == aM {
		c = s
		goto t
	}
	S = Fn1182(m, s, aK)
	a = m.M
	if S == 0 {
		goto n
	}
	c = S
t:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[12])))
	l = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = aN + 5
	X = V<<25>>31 + int32(uint32(V)>>2)&7
	Y = 4
	if X < Y {
		goto u
	}
	C = Y
v:
	aO = *(*int32)(unsafe.Add(a, uint32(B+255728+C<<2)))
	d = m.Env.PyUnicode_New(m, W, aO)
	a = m.M
	if d == 0 {
		goto e
	}
	h = C >> 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Z&32 == 0 {
		goto w
	}
	if Z&64 != 0 {
		goto x
	}
	aa = 28
y:
	t = d + aa
z:
	u = int32(base.Ui32(int32(2147483647)) >> (uint(h) % 32))
	if u < W {
		goto c
	}
	D = int32(1) << (uint(h) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e == 0 {
		goto f
	}
	if u < e {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if E&32 == 0 {
		goto A
	}
	if E&64 != 0 {
		goto B
	}
	ab = 28
C:
	ac = l + ab
D:
	if int32(uint32(E)>>2)&7 != D {
		goto E
	}
	ad = e << (uint(h) % 32)
	if ad == 0 {
		goto f
	}
	base.MemoryCopy(m, t, ac, ad)
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		v = e
		goto p
	}
	if u-n < e {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G&32 == 0 {
		goto F
	}
	if G&64 != 0 {
		goto G
	}
	ae = 28
H:
	af = c + ae
I:
	if int32(uint32(G)>>2)&7 == D {
		goto J
	}
	ag = 0
	aT = m.Env.PyUnicode_CopyCharacters(m, d, e, c, ag, n)
	a = m.M
	if ag <= aT {
		goto g
	}
h:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	I = c
	J = 0
m:
	Fn1130(m, J)
	a = m.M
	Fn1130(m, I)
	a = m.M
	aq = m.G1
	Fn1139(m, aq+106606, 28, aq+2368)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar == 0 {
		o = j
		goto b
	}
	x = ar
	y = j
K:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		o = y
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		o = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = y
	goto b
L:
	aI = m.Env.PyObject_GetAttr(m, i, O)
	a = m.M
	g = aI
	goto l
M:
	if f == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	aC = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[10])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if P == 0 {
		goto L
	}
	aE = m.T0[P].(func(*base.Module, int32, int32) int32)(m, i, O)
	a = m.M
	g = aE
	goto l
j:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	i = q
	goto i
k:
	ax = m.G1
	ay = Fn1181(m, l3, l1+l2<<2, b+64, b+76, l2, z, ax+106629)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay < 0 {
		goto M
	}
	if l2 != 0 {
		i = f
		goto i
	}
	if f != 0 {
		i = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 123923
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+123345, b+32)
	a = m.M
	goto a
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto k
n:
	I = 0
	J = g
	goto m
d:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	x = i
	y = d
	goto K
u:
	C = X
	goto v
w:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = aP
	goto z
x:
	aa = 20
	goto y
c:
	aW = m.G1
	aX = m.G44
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+63051)
	a = m.M
	goto h
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ac = aQ
	goto D
B:
	ab = 20
	goto C
E:
	F = 0
	aR = m.Env.PyUnicode_CopyCharacters(m, d, F, l, F, e)
	a = m.M
	if aR < F {
		goto h
	}
	goto f
p:
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if w == 0 {
		goto d
	}
	if u-w < v {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if H&32 == 0 {
		goto P
	}
	if H&64 != 0 {
		goto Q
	}
	ai = 28
R:
	aj = k + ai
S:
	if int32(uint32(H)>>2)&7 == D {
		goto T
	}
	ak = 0
	aV = m.Env.PyUnicode_CopyCharacters(m, d, v, k, ak, w)
	a = m.M
	if aV < ak {
		goto h
	}
	goto d
F:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	af = aS
	goto I
G:
	ae = 20
	goto H
g:
	v = n + e
	goto p
J:
	ah = n << (uint(h) % 32)
	if ah == 0 {
		goto g
	}
	base.MemoryCopy(m, int32(int64(t)+int64(e<<(uint(h)%32))), af, ah)
	goto g
P:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aj = aU
	goto S
Q:
	ai = 20
	goto R
T:
	al = w << (uint(h) % 32)
	if al == 0 {
		goto d
	}
	base.MemoryCopy(m, int32(int64(t)+int64(v<<(uint(h)%32))), aj, al)
	goto d
}
func Fn2975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ax, b, F, v, w, G, x, H, ay, az, I, aA, J, aB, K int32
	var j, aC, y, aD, z, L, A, N, aE, O, aF, P, k, aG, aH, aI int32
	var e, Q, l, B, C, R, aJ, S, T, f, aK, aL, U, V, W, X int32
	var c, Y, Z, aa, aM, g, aN, aO, aP, aQ, aR, n, ab, ac, h, ad int32
	var ae, af, ag, ah, ai, d, o, aj, ak, p, al, am, q, an, ao, ap int32
	var r, aS, aT, aU, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aV, aW, D int64
	_, _, _ = aI, aK, aU
	E = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == E {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 84706
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30434
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, k+123345, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aw = m.G1
	Fn2373(m, aw+84681, 571, aw+2299)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 84706
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30434
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, r+123345, b+32)
	a = m.M
	goto e
c:
	Q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17])))
	if R < 1 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aJ != 24 {
		goto o
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[17]))) = T
	f = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+uint32(_consts[23])))
	D = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(f))) = D
	aK = m.Env.PyObject_Init(m, f, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
v:
	aM = m.G2
	g = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	n = Fn2885(m, aN, aM+1394, aO, c, aP, aQ, aR)
	a = m.M
	if n == 0 {
		h = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = n
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = c
		ai = n
		goto p
	}
	d = n
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		i = d
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		i = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto b
k:
	if l2 != 2 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	aE = m.G31
	O = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < O {
		goto y
	}
	aF = m.G31
	*(*int32)(unsafe.Add(a, uint32(aF))) = O + 1
y:
	P = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	e = P
	goto c
l:
	ay = m.G1
	az = Fn2868(m, l3, l1+l2<<2, b+64, b+80, l2, v, ay+84706)
	a = m.M
	if az < 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I != 0 {
		j = I
		goto z
	}
	aA = m.G31
	J = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < J {
		goto A
	}
	aB = m.G31
	*(*int32)(unsafe.Add(a, uint32(aB))) = J + 1
A:
	K = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	j = K
z:
	if 1 < uint32(l2) {
		e = j
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aC == 0 {
		ap = l2
		goto n
	}
	y = l2 + 1
	if y == 2 {
		e = j
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if aD == 0 {
		ap = y
		goto n
	}
	e = j
	goto c
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto l
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
p:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ai
	goto d
h:
	ad = m.G1
	Fn2373(m, ad+84681, 571, ad+2299)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = 0
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto d
	}
	ah = h
	ai = ag
	goto p
o:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+152))
	U = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if U != 0 {
		c = U
		goto s
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto h
}
func Fn3666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, G, av, n, H, w, I, x, J, aw, ax, y, K, z, L int32
	var o, ay, az, aA, aB, aC, N, A, B, O, aD, P, Q, C, f, g int32
	var aE, aF, aG, aH, R, S, p, D, E, T, aI, U, V, d, aJ, aK int32
	var W, X, Y, Z, c, F, aa, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var q, ad, ae, i, af, ag, ah, ai, aj, ak, e, r, al, am, s, an int32
	var ao, j, t, aR, aS, aT, u, ap, aq, v, ar, as, at, k int32
	var aU, l int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 18516
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+123345, b)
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
	Fn3437(m, at+18483, 196, at+1025)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 18516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+123345, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	S = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[26])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[27])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aI != 40 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27]))) = V
	d = *(*int32)(unsafe.Add(a, uint32(U+926020+V<<2)+2096))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	aJ = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
t:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
w:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	q = Fn3643(m, aM, aL+2101, aN, c, aO, aP, aQ)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		e = q
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = q
		ak = c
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
		j = A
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
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto A
	}
	j = f + 1
	goto a
o:
	aB = m.G1
	aC = Fn3632(m, l3, H, b+56, b+72, l2, n, aB+18516)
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
	ax = Fn3632(m, l3, H, b+56, b+72, l2, n, aw+18516)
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
	Fn3437(m, af+18483, 196, af+1025)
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
	aK = *(*int32)(unsafe.Add(a, uint32(p)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, p, 0)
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
func Fn3939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, G, av, l, H, w, I, x, J, aw, ax, y, K, z, L int32
	var n, ay, az, aA, aB, aC, N, A, B, O, aD, P, Q, C, f, g int32
	var aE, aF, aG, aH, R, S, o, D, E, T, aI, U, V, e, aJ, aK int32
	var W, X, Y, Z, c, F, aa, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var p, ad, ae, i, af, ag, ah, ai, aj, ak, d, q, al, am, r, an int32
	var ao, j, s, aR, aS, aT, t, ap, aq, u, ar, as, at, k int32
	var aU, v int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 53004
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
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
	Fn3808(m, at+52966, 75, at+1829)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 53004
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[36])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 32 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[36]))) = V
	e = *(*int32)(unsafe.Add(a, uint32(U+928996+V<<2)+664))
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
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
w:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	p = Fn3929(m, aM, aL+2309, aN, c, aO, aP, aQ)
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
		j = A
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
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto A
	}
	j = f + 1
	goto a
o:
	aB = m.G1
	aC = Fn3927(m, l3, H, b+56, b+72, l2, l, aB+53004)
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
	ax = Fn3927(m, l3, H, b+56, b+72, l2, l, aw+53004)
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
	d = aj
	goto f
h:
	af = m.G1
	Fn3808(m, af+52966, 75, af+1829)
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
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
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
func Fn4351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, t, aw, i, F, u, G, v, H, w, I, x, J, ax, ay int32
	var y, K, z, L, A, N, B, O, j, az, aA, aB, aC, aD, P, Q int32
	var C, R, D, aE, S, T, E, c, d, aF, aG, aH, aI, U, V, aJ int32
	var W, e, aK, X, aL, aM, aN, aO, Y, Z, aa, ab, ac, f, ad, ae int32
	var k, af, ag, l, ah, ai, n, aj, ak, g, o, aP, aQ, aR, p, al int32
	var am, q, an, ao, r, ap, aq, s, ar, as, at, h int32
	var au, aS, aT int64
	_, _ = aB, aR
	av = m.G0
	b = av - 112
	m.G0 = b
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	t = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	aS = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto k
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, j+123345, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	at = m.G1
	Fn3995(m, at+98628, 774, at+2329)
	a = m.M
	h = 0
d:
	m.G0 = b + 112
	return h
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, o+123345, b+32)
	a = m.M
	goto b
u:
	g = d + 2
	goto a
v:
	g = d + 3
	goto a
e:
	aJ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[45])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aK)+76))
	if X == 0 {
		goto w
	}
	aL = m.G30
	aM = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, e, W, aL)
	a = m.M
	Y = aM
x:
	if -1 < Y {
		goto y
	}
	Z = m.G1
	Fn3995(m, Z+98628, 780, Z+2329)
	a = m.M
	f = 0
o:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		h = f
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		h = f
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = f
	goto d
q:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto z
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
A:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aE == 0 {
		g = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto A
	}
	E = S
z:
	if uint32(l2+-1) < 3 {
		goto e
	}
	c = b + 96 + E<<2
	d = E
B:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF == 0 {
		g = d
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aG != 0 {
		goto C
	}
	g = d + 1
	goto a
r:
	aC = m.G1
	aD = Fn4207(m, l3, F, b+64, b+96, l2, i, aC+98671)
	a = m.M
	if aD < 0 {
		goto b
	}
	goto q
k:
	if l2 != 4 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	ax = m.G1
	ay = Fn4207(m, l3, F, b+64, b+96, l2, i, ax+98671)
	a = m.M
	if ay < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto q
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto m
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto n
C:
	aH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aH == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aI == 0 {
		goto v
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto B
	}
	goto e
w:
	aN = m.G30
	aO = m.Env.PyObject_SetAttr(m, e, W, aN)
	a = m.M
	Y = aO
	goto x
y:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		f = aa
		goto o
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	f = ac
	goto o
}
func Fn4760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, am, d, an, ao, v, ap, aq, ar, w, as, p, at, i, x, y int32
	var au, av, aw, z, A, e, ax, B, ay, C, az, aA, b, D, E, F int32
	var aB, q, aC, j, G, H, aD, aE, aF, I, f, aG, J, aH, K, aI int32
	var aJ, g, L, N, aK, aL, r, s, O, P, Q, R, k, h, S, T int32
	var l, U, V, W, X, Y, Z, aa, ab, ac, ad, n, ae, af, o, ag int32
	var ah, t, ai, aj, c, aM, ak, aN, al int32
	u = 0
	am = m.G0
	d = am - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch an {
	case 0:
		goto r
	case 1:
		goto s
	default:
		al = u
	}
t:
	m.G0 = d + 16
	return al
g:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = aN
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	goto g
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aM == 0 {
		goto b
	}
	ak = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, ak+35513, c, ak+2647)
	a = m.M
	goto b
c:
	ax = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if C == 0 {
		goto u
	}
	az = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	b = az
v:
	if b == 0 {
		o = e
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[49])))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, q, aC)
	a = m.M
	if j == 0 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	f = j
j:
	aG = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[50])))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if K == 0 {
		goto x
	}
	aI = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	g = aI
y:
	if g == 0 {
		o = f
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = m.G43
	if aK == aL {
		goto z
	}
	k = b
	h = 0
	S = d + 8
	T = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	l = Fn4403(m, k, S, T)
	a = m.M
	if h == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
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
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aa = 611
	if l == 0 {
		c = aa
		goto a
	}
	ab = Fn4677(m, l0, l, d+12)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if ab == 1 {
		goto B
	}
	if ab != 0 {
		c = aa
		goto a
	}
	goto b
s:
	if l2 != 0 {
		goto C
	}
	c = 611
	goto a
r:
	ao = m.G5
	if l2 == ao {
		goto D
	}
	v = 602
	if l2 == 0 {
		c = v
		goto a
	}
	ap = m.G1
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.Env.PyErr_SetString(m, ar, ap+78268)
	a = m.M
	c = v
	goto a
D:
	w = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, as, p, at)
	a = m.M
	if i == 0 {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
	e = i
	goto c
E:
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == 0 {
		goto o
	}
	au = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, y, av)
	a = m.M
	if aw != 0 {
		goto F
	}
	c = 611
	goto a
o:
	z = Fn4410(m, p)
	a = m.M
	if z != 0 {
		e = z
		goto c
	}
	c = 611
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
C:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < A {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = A + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	goto b
u:
	aA = m.Env.PyObject_GetAttr(m, e, B)
	a = m.M
	b = aA
	goto v
e:
	t = 611
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		c = t
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = t
	goto a
h:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if b != 0 {
		goto e
	}
	c = 611
	goto a
w:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto H
	}
	aD = m.G11
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, H, aE)
	a = m.M
	if aF == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	I = Fn4410(m, q)
	a = m.M
	if I == 0 {
		goto e
	}
	f = I
	goto j
x:
	aJ = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	g = aJ
	goto y
z:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
I:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto q
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	k = r
	h = s
	S = d + 4
	T = 2
	goto A
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn5972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, aL, aM, L, aN, aO, aP, aQ, N, c, O, aR, d, aS, aT int32
	var aU, aV, P, aW, Q, x, R, y, z, S, T, A, U, aX, i, V int32
	var B, C, W, aY, X, D, f, aZ, a0, a1, q, E, Y, F, Z, a2 int32
	var aa, G, ab, a3, ac, j, H, a4, I, a5, ad, ae, af, r, ag, ah int32
	var a6, ai, a7, aj, a8, a9, ba, ak, bb, bc, bd, k, al, am, be, an int32
	var ao, s, ap, aq, g, ar, as, bf, at, au, av, bg, aw, bh, bi, bj int32
	var bk, bl, t, bm, J, ax, ay, bn, bo, bp, bq, u, az, aA, br, bs int32
	var bt, bu, aB, aC, bv, K, h, l, aD, aE, aF, bw, bx, by, bz, bA int32
	var bB, bC, bD, n, o, v, bE, w, aG, aH, p, aI, aJ, e int32
	_, _, _ = bd, bA, bE
	aK = m.G0
	b = aK - 64
	m.G0 = b
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	if aL == 0 {
		goto w
	}
	L = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[51])))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = m.G25
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aO == aN {
		goto x
	}
	N = 61832
y:
	m.Env.PyErr_SetString(m, aQ, L+N)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
z:
	aR = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	if l1 == d {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if -1 < aT {
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aU&64 == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	if -1 < P {
		goto m
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aW&64 == 0 {
		goto m
	}
	Q = 1
	if l1 == d {
		i = Q
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= R {
		goto C
	}
	V = 0
D:
	I = V
n:
	if I == 0 {
		goto E
	}
A:
	a5 = Fn5978(m, c)
	a = m.M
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
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = af
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == af {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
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
	if 0 <= a5 {
		goto g
	}
a:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	aI = Fn5967(m, l0, p, b+32, p)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(p)
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI != 1 {
		goto F
	}
	e = aJ
	goto b
x:
	N = 61860
	goto y
g:
	bg = m.G5
	if l3 == bg {
		t = 0
		goto j
	}
	aw = 0
	if l3 == aw {
		t = aw
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bi = m.G26
	if bh == bi {
		t = l3
		goto j
	}
	bj = m.G1
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	m.Env.PyErr_SetString(m, bl, bj+77896)
	a = m.M
	goto a
E:
	a6 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[51])))
	if ai != a7 {
		goto G
	}
	aj = Fn5972(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	g = aj
f:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if g == 0 {
		goto H
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	e = g
	goto b
h:
	a4 = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = a4
	goto n
m:
	if P&67108864 == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto I
	}
	H = 0
q:
	I = H
	goto n
c:
	V = i
	goto D
B:
	A = l1
J:
	if A == 0 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != d {
		A = U
		goto J
	}
	i = Q
	goto c
C:
	y = x + 16
	z = R + -1
L:
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	T = base.B2i32(S == d)
	if S == d {
		i = T
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto L
	}
	i = T
	goto c
K:
	aX = m.G14
	i = base.B2i32(d == aX)
	goto c
I:
	C = d + 16
	W = B
M:
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aY {
		goto N
	}
	X = W + -1
	if X != 0 {
		C = C + 4
		W = X
		goto M
	}
	D = 0
O:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a1&64 == 0 {
		goto d
	}
	q = 1
	if l1 == f {
		j = q
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if Y < 1 {
		goto d
	}
	F = E + 16
	Z = Y
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a2 == f {
		j = q
		goto e
	}
	aa = Z + -1
	if aa == 0 {
		goto d
	}
	F = F + 4
	Z = aa
	goto Q
N:
	H = 1
	goto q
e:
	H = j
	goto q
R:
	j = 0
	goto e
d:
	ac = D + 1
	if ac != B {
		D = ac
		goto O
	}
	goto R
P:
	G = l1
S:
	if G == 0 {
		goto T
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if ab != f {
		G = ab
		goto S
	}
	j = q
	goto e
T:
	a3 = m.G14
	if f == a3 {
		j = q
		goto e
	}
	goto d
U:
	Fn5968(m, l0)
	a = m.M
	goto g
G:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[52])))
	if ai == a9 {
		ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ak = Fn5972(m, ba, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
		g = ak
		goto f
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[53])))
	bd = m.Env.PyObject_GetOptionalAttr(m, c, bc, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto U
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	e = an
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto W
	}
	ao = 1
X:
	s = Fn5947(m, k, b+32|4, ao+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		g = s
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		g = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = s
	goto f
W:
	ao = 2
	goto X
H:
	at = 0
	au = Fn5966(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 1 {
		e = av
		goto b
	}
	Fn5970(m, au, av, 0)
	a = m.M
	e = at
	goto b
j:
	bm = m.G5
	if l2 == bm {
		goto Y
	}
	J = l2
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	if ay&1073741824 == 0 {
		goto aa
	}
	if J != 0 {
		goto ab
	}
	n = l1
	o = 0
	v = ax
k:
	m.Env.PyErr_SetObject(m, v, n)
	a = m.M
	if t == 0 {
		goto ac
	}
	bE = m.Env.PyException_SetTraceback(m, n, t)
	a = m.M
ac:
	if o == 0 {
		goto a
	}
	w = o
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
Y:
	J = 0
	goto Z
aa:
	if -1 < ay {
		goto s
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bq&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ae
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if az&1073741824 == 0 {
		aB = az
		goto t
	}
	aA = 0
	if u != l1 {
		goto af
	}
	n = l2
	o = aA
	v = l1
	goto k
ab:
	bn = m.G1
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.Env.PyErr_SetString(m, bp, bn+69744)
	a = m.M
	goto a
s:
	bB = m.G1
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.Env.PyErr_SetString(m, bD, bB+49744)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if bw&64 == 0 {
		goto ag
	}
	n = l
	o = l
	v = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	h = K
	goto l
t:
	if aB&67108864 == 0 {
		goto ah
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aC {
		h = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aC + 1
	h = l2
	goto l
ai:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+84))
	aB = bu
	goto t
ae:
	bs = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bs
	goto v
af:
	br = m.Env.PyObject_IsSubclass(m, u, l1)
	a = m.M
	switch br + 1 {
	case 0:
		goto a
	case 1:
		goto ai
	default:
		n = l2
		o = aA
		v = u
		goto k
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bv = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bv
	goto v
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	bx = m.G1
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, bx+114090, b)
	a = m.M
	w = l
	goto ad
F:
	Fn5970(m, aI, aJ, 0)
	a = m.M
	e = p
	goto b
}
func Fn7115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ay, b, F, v, w, G, x, H, az, aA, I, aB, J, aC, K int32
	var j, aD, y, aE, z, L, A, N, aF, O, aG, P, k, aH, aI, aJ int32
	var g, Q, l, B, C, R, aK, S, T, c, aL, aM, U, V, W, X int32
	var d, Y, Z, aa, aN, D, aO, ab, aP, n, ac, ad, h, ae, af, ag int32
	var ah, ai, aj, e, o, ak, al, p, am, an, q, ao, ap, aq, r, aQ int32
	var aR, aS, s, ar, as, t, at, au, u, av, aw, ax, i int32
	var aT, aU, f int64
	_, _, _ = aJ, aL, aS
	E = 0
	ay = m.G0
	b = ay - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == E {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 90412
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30434
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+123345, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ax = m.G1
	Fn6832(m, ax+90396, 175, ax+1506)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 90412
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30434
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+123345, b+32)
	a = m.M
	goto e
c:
	Q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[56])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[57])))
	if R < 1 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aK != 64 {
		goto o
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[57]))) = T
	c = *(*int32)(unsafe.Add(a, uint32(S+948980+T<<2)+1740))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aL = m.Env.PyObject_Init(m, c, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
v:
	aN = m.G2
	D = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	ab = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
	n = Fn7111(m, aN+4329, aO, d, ab, ab, aP)
	a = m.M
	if n == 0 {
		h = d
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = n
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ai = d
		aj = n
		goto p
	}
	e = n
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = e
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = e
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = e
	goto b
k:
	if l2 != 2 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	aF = m.G30
	O = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < O {
		goto y
	}
	aG = m.G30
	*(*int32)(unsafe.Add(a, uint32(aG))) = O + 1
y:
	P = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	g = P
	goto c
l:
	az = m.G1
	aA = Fn7084(m, l3, l1+l2<<2, b+64, b+80, l2, v, az+90412)
	a = m.M
	if aA < 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I != 0 {
		j = I
		goto z
	}
	aB = m.G30
	J = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < J {
		goto A
	}
	aC = m.G30
	*(*int32)(unsafe.Add(a, uint32(aC))) = J + 1
A:
	K = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	j = K
z:
	if 1 < uint32(l2) {
		g = j
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aD == 0 {
		aq = l2
		goto n
	}
	y = l2 + 1
	if y == 2 {
		g = j
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if aE == 0 {
		aq = y
		goto n
	}
	g = j
	goto c
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto l
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
p:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = aj
	goto d
h:
	ae = m.G1
	Fn6832(m, ae+90396, 175, ae+1506)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		e = 0
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto d
	}
	ai = h
	aj = ah
	goto p
o:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+152))
	U = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if U != 0 {
		d = U
		goto s
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto h
}
func Fn7895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aj, b, ak, B, C, E, al, am, i, t, an, ao, ap, u, F int32
	var h, aq, G, ar, H, as, v, at, au, av, I, J, aw, e, w, K int32
	var ax, L, ay, N, az, aA, c, O, P, aB, aC, aD, aE, aF, aG, aH int32
	var aI, x, Q, R, S, aJ, y, j, k, l, T, U, V, d, aK, W int32
	var aL, X, aM, aN, f, z, Y, aO, Z, aP, aa, aQ, aR, g, ab, ac int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, ad int32
	var ae, n, o, p, q, af, r, A, ag, ah, ai, s int32
	var a7 int64
	_, _, _ = ap, av, a6
	D = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	ak = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	if l3 == D {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 27508
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 123923
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, v+123345, b+16)
	a = m.M
a:
	ai = m.G1
	Fn7739(m, ai+27423, 59, ai+2712)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
i:
	w = 62
	if e != 0 {
		goto p
	}
	K = 0
	j = K
	k = K
	l = w
d:
	n = j
	o = k
	p = 0
	q = l
e:
	Fn7712(m, p)
	a = m.M
	Fn7712(m, n)
	a = m.M
	Fn7712(m, o)
	a = m.M
	af = m.G1
	Fn7739(m, af+27423, q, af+2712)
	a = m.M
	r = 0
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		s = r
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		s = r
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	if ah != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
r:
	aw = m.Env.PyObject_GetAttr(m, h, G)
	a = m.M
	e = aw
	goto i
s:
	if i == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	aq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[62])))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if H == 0 {
		goto r
	}
	as = m.T0[H].(func(*base.Module, int32, int32) int32)(m, h, G)
	a = m.M
	e = as
	goto i
g:
	if l2 != 1 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	h = u
	goto f
h:
	al = m.G1
	am = Fn7877(m, l3, l1+l2<<2, b+72, b+68, l2, B, al+27508)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am < 0 {
		goto s
	}
	if l2 != 0 {
		h = i
		goto f
	}
	if i != 0 {
		h = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 27508
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 123923
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, t+123345, b+48)
	a = m.M
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto h
b:
	aK = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[64])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if X == 0 {
		goto v
	}
	aM = m.T0[X].(func(*base.Module, int32, int32) int32)(m, h, W)
	a = m.M
	f = aM
w:
	z = 63
	if f != 0 {
		goto x
	}
	Y = 0
	n = Y
	o = Y
	p = d
	q = z
	goto e
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = V
	goto b
y:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = y
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = y
		goto b
	}
	V = y
	goto j
p:
	ax = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if N == 0 {
		goto z
	}
	az = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	c = az
A:
	if c != 0 {
		goto B
	}
	j = e
	k = 0
	l = w
	goto d
z:
	aA = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	c = aA
	goto A
B:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aB = m.G5
	if c == aB {
		aC = m.G1
		aD = m.G10
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		m.Env.PyErr_SetString(m, aE, aC+76850)
		a = m.M
		aF = m.G5
		j = 0
		k = aF
		l = w
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G9
	if aG != aH {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI != 1 {
		goto D
	}
	d = c
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	aJ = m.G9
	y = Fn7732(m, aJ, b+76, -2147483647)
	a = m.M
	if y != 0 {
		goto y
	}
	j = S
	k = c
	l = 61
	goto d
D:
	x = m.Env.PyDict_Copy(m, c)
	a = m.M
	if x == 0 {
		j = 0
		k = c
		l = w
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		d = x
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R == 0 {
		V = x
		goto j
	}
	d = x
	goto b
v:
	aN = m.Env.PyObject_GetAttr(m, h, W)
	a = m.M
	f = aN
	goto w
x:
	aO = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[63])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if aa == 0 {
		goto E
	}
	aQ = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, f, Z)
	a = m.M
	g = aQ
F:
	if g != 0 {
		goto G
	}
	n = 0
	o = f
	p = d
	q = z
	goto e
E:
	aR = m.Env.PyObject_GetAttr(m, f, Z)
	a = m.M
	g = aR
	goto F
G:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aS = m.G5
	if g == aS {
		aT = m.G1
		aU = m.G10
		aV = *(*int32)(unsafe.Add(a, uint32(aU)))
		m.Env.PyErr_SetString(m, aV, aT+76850)
		a = m.M
		aW = m.G5
		n = aW
		o = 0
		p = d
		q = z
		goto e
	}
	aX = m.Env.PyDict_Update(m, d, g)
	a = m.M
	if -1 < aX {
		goto H
	}
	aY = m.G4
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_ExceptionMatches(m, aZ)
	a = m.M
	if a0 == 0 {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = m.G1
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, a3+63097, b)
	a = m.M
I:
	n = g
	o = 0
	p = d
	q = z
	goto e
H:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	r = d
	goto q
}
func Fn7912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aj, b, ak, B, C, E, al, am, i, t, an, ao, ap, u, F int32
	var h, aq, G, ar, H, as, v, at, au, av, I, J, aw, e, w, K int32
	var ax, L, ay, N, az, aA, c, O, P, aB, aC, aD, aE, aF, aG, aH int32
	var aI, x, Q, R, S, aJ, y, j, k, l, T, U, V, d, aK, W int32
	var aL, X, aM, aN, f, z, Y, aO, Z, aP, aa, aQ, aR, g, ab, ac int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, ad int32
	var ae, n, o, p, q, af, r, A, ag, ah, ai, s int32
	var a7 int64
	_, _, _ = ap, av, a6
	D = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	ak = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	if l3 == D {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 27508
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 123923
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, v+123345, b+16)
	a = m.M
a:
	ai = m.G1
	Fn7739(m, ai+27298, 105, ai+2712)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
i:
	w = 108
	if e != 0 {
		goto p
	}
	K = 0
	j = K
	k = K
	l = w
d:
	n = j
	o = k
	p = 0
	q = l
e:
	Fn7712(m, p)
	a = m.M
	Fn7712(m, n)
	a = m.M
	Fn7712(m, o)
	a = m.M
	af = m.G1
	Fn7739(m, af+27298, q, af+2712)
	a = m.M
	r = 0
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		s = r
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		s = r
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	if ah != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
r:
	aw = m.Env.PyObject_GetAttr(m, h, G)
	a = m.M
	e = aw
	goto i
s:
	if i == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	aq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[62])))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if H == 0 {
		goto r
	}
	as = m.T0[H].(func(*base.Module, int32, int32) int32)(m, h, G)
	a = m.M
	e = as
	goto i
g:
	if l2 != 1 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	h = u
	goto f
h:
	al = m.G1
	am = Fn7877(m, l3, l1+l2<<2, b+72, b+68, l2, B, al+27508)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am < 0 {
		goto s
	}
	if l2 != 0 {
		h = i
		goto f
	}
	if i != 0 {
		h = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 27508
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 123923
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, t+123345, b+48)
	a = m.M
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto h
b:
	aK = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[64])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if X == 0 {
		goto v
	}
	aM = m.T0[X].(func(*base.Module, int32, int32) int32)(m, h, W)
	a = m.M
	f = aM
w:
	z = 109
	if f != 0 {
		goto x
	}
	Y = 0
	n = Y
	o = Y
	p = d
	q = z
	goto e
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = V
	goto b
y:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = y
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = y
		goto b
	}
	V = y
	goto j
p:
	ax = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if N == 0 {
		goto z
	}
	az = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	c = az
A:
	if c != 0 {
		goto B
	}
	j = e
	k = 0
	l = w
	goto d
z:
	aA = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	c = aA
	goto A
B:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aB = m.G5
	if c == aB {
		aC = m.G1
		aD = m.G10
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		m.Env.PyErr_SetString(m, aE, aC+76850)
		a = m.M
		aF = m.G5
		j = 0
		k = aF
		l = w
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G9
	if aG != aH {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI != 1 {
		goto D
	}
	d = c
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	aJ = m.G9
	y = Fn7732(m, aJ, b+76, -2147483647)
	a = m.M
	if y != 0 {
		goto y
	}
	j = S
	k = c
	l = 107
	goto d
D:
	x = m.Env.PyDict_Copy(m, c)
	a = m.M
	if x == 0 {
		j = 0
		k = c
		l = w
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		d = x
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R == 0 {
		V = x
		goto j
	}
	d = x
	goto b
v:
	aN = m.Env.PyObject_GetAttr(m, h, W)
	a = m.M
	f = aN
	goto w
x:
	aO = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[63])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if aa == 0 {
		goto E
	}
	aQ = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, f, Z)
	a = m.M
	g = aQ
F:
	if g != 0 {
		goto G
	}
	n = 0
	o = f
	p = d
	q = z
	goto e
E:
	aR = m.Env.PyObject_GetAttr(m, f, Z)
	a = m.M
	g = aR
	goto F
G:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aS = m.G5
	if g == aS {
		aT = m.G1
		aU = m.G10
		aV = *(*int32)(unsafe.Add(a, uint32(aU)))
		m.Env.PyErr_SetString(m, aV, aT+76850)
		a = m.M
		aW = m.G5
		n = aW
		o = 0
		p = d
		q = z
		goto e
	}
	aX = m.Env.PyDict_Update(m, d, g)
	a = m.M
	if -1 < aX {
		goto H
	}
	aY = m.G4
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_ExceptionMatches(m, aZ)
	a = m.M
	if a0 == 0 {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = m.G1
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, a3+63097, b)
	a = m.M
I:
	n = g
	o = 0
	p = d
	q = z
	goto e
H:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	r = d
	goto q
}
func Fn8184(m *base.Module) int32 {
	a := m.M
	var O, b, u, c, e, P, Q, R, S, T, U, V, W, X, Y, v int32
	var g, Z, aa, ab, ac, ad, ae, af, ag, w, i, ah, ai, aj, ak, al int32
	var x, j, am, an, ao, ap, aq, y, f, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, z, k, aB, aC, aD, aE, aF, A, l, aG, aH, aI, aJ int32
	var aK, B, d, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var C, n, aY, aZ, a0, a1, a2, D, h, a3, a4, a5, a6, a7, a8, a9 int32
	var E, o, ba, bb, bc, bd, be, F, p, bf, bg, bh, bi, G, q, bj int32
	var bk, bl, bm, bn, H, I, J, s, K, t, L, N, r int32
	var bo int64
	O = m.G0
	b = O - 112
	m.G0 = b
	u = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		r = u
		goto b
	}
	e = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	v = Fn8198(m, b+60, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	w = Fn8198(m, b+56, b+64, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	x = Fn8198(m, b+52, b+64, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	y = Fn8198(m, b+48, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))) = y
	if y == 0 {
		goto a
	}
	f = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	z = Fn8198(m, b+44, b+64, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96]))) = z
	if z == 0 {
		goto a
	}
	k = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	A = Fn8198(m, b+40, b+64, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	B = Fn8198(m, b+36, b+64, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102]))) = B
	if B == 0 {
		goto a
	}
	d = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	C = Fn8198(m, b+32, b+64, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	D = Fn8198(m, b+28, b+64, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112]))) = D
	if D == 0 {
		goto a
	}
	h = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	E = Fn8198(m, b+24, b+64, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	be = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	F = Fn8198(m, b+20, b+64, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	bo = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(bo, int64(32))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	G = Fn8198(m, b+16, b+64, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122]))) = G
	if G == 0 {
		goto a
	}
	q = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124])))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125])))
	H = Fn8198(m, b+12, b+64, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[126]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		r = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	s = 0
	if J == s {
		N = s
		goto c
	}
	r = s
b:
	m.G0 = b + 112
	return r
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		r = u
		goto b
	}
	t = -1
	L = K + t
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		r = t
		goto b
	}
	N = t
	goto c
}
func Fn8316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, az, b, aA, A, B, I, aB, aC, h, r, aD, aE, aF, s, J int32
	var c, K, aG, aH, L, N, O, t, aI, aJ, aK, P, Q, u, aL, R int32
	var S, C, d, v, e, g, aM, aN, T, aO, D, U, E, V, F, W int32
	var G, X, Y, aP, aQ, aR, Z, aa, ab, ac, aS, aT, w, ad, ae, af int32
	var ag, ah, ai, aj, x, f, ak, al, am, an, aU, aV, y, ao, ap, aq int32
	var ar, k, l, n, as, at, o, p, au, i, j, av, aw, z, ax, ay int32
	var q int32
	var aW int64
	_, _ = aF, aK
	H = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aA = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == H {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 23892
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+123345, b)
	a = m.M
a:
	S = m.G1
	Fn8197(m, S+23871, 167, S+2113)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
e:
	if i == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		q = j
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		q = j
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		q = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = j
	goto c
b:
	au = m.G1
	Fn8197(m, au+23871, p, au+2113)
	a = m.M
	i = o
	j = 0
	goto e
g:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		o = k
		p = l
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		o = k
		p = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = k
	p = l
	goto b
h:
	e = 0
	g = C
i:
	if v != 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = m.G20
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aM != aN {
		goto w
	}
	if T <= g {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if U < 1073741824 {
		F = D
		W = U
		goto n
	}
	G = D
o:
	x = g + 1
	f = G
x:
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
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
y:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	y = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if y != 0 {
		goto z
	}
	k = f
	l = 169
	n = d
	goto g
A:
	u = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if u != 0 {
		goto B
	}
	o = 0
	p = 168
	goto b
C:
	if h == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G20
	if K == aG {
		goto D
	}
	aH = m.G21
	if K != aH {
		goto A
	}
D:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		C = L
		d = c
		v = L
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
	O = 0
	C = O
	d = c
	v = O
	goto h
l:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto k
m:
	aB = m.G1
	aC = Fn8286(m, l3, l1+l2<<2, b+56, b+52, l2, A, aB+23892)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC < 0 {
		goto C
	}
	if l2 != 0 {
		c = h
		goto k
	}
	if h != 0 {
		c = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 23892
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+123345, b+32)
	a = m.M
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto m
B:
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if R != 0 {
		C = -1
		d = u
		v = R
		goto h
	}
	k = 0
	l = 168
	n = u
	goto g
d:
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
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
G:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	w = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483647), ac)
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
	if w != 0 {
		goto H
	}
	o = e
	p = 171
	goto b
v:
	X = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if X != 0 {
		x = g
		f = X
		goto x
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto d
	}
	aP = m.G22
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn8231(m, Y, aQ)
	a = m.M
	if aR != 0 {
		goto I
	}
	k = e
	l = 168
	n = d
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
	G = F
	goto o
w:
	if T <= g {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		G = E
		goto o
	}
	F = E
	W = V
	goto n
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
H:
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		i = e
		j = ah
		goto e
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	i = e
	j = aj
	goto e
z:
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		e = f
		g = x
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	if ar != 0 {
		e = f
		g = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = f
	g = x
	goto i
}
func Fn8802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aF, b, aG, F, G, T, H, aH, aI, j, u, aJ, aK, aL, v int32
	var U, k, aM, I, V, aN, aO, w, W, aP, aQ, X, Y, x, aR, aS int32
	var aT, Z, aa, y, aU, ab, ac, ad, e, J, d, f, c, aV, aW, ae int32
	var aX, K, af, L, ag, N, ah, O, ai, aj, aY, aZ, a0, ak, al, am int32
	var an, l, g, ao, ap, a1, aq, ar, z, as, at, a2, a3, A, au, av int32
	var aw, P, o, p, q, r, ax, ay, s, B, n, az, a4, C, Q, D int32
	var R, aA, h, i, aB, aC, E, aD, aE, t int32
	var a5 int64
	_, _ = aL, aT
	S = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	aG = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == S {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 84110
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 123923
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, x+123345, b)
	a = m.M
a:
	ac = m.G1
	Fn8628(m, ac+84106, 374, ac+775)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	if h == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = i
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		t = i
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	if aE != 0 {
		t = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = i
	goto d
m:
	if 1073741823 < Q {
		h = C
		i = D
		goto b
	}
	aA = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aA
	if aA != 0 {
		h = C
		i = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	h = C
	i = D
	goto b
e:
	az = m.G1
	Fn8628(m, az+84106, B, az+775)
	a = m.M
	if n != 0 {
		goto w
	}
	h = s
	i = 0
	goto b
h:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		s = o
		B = p
		n = r
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		s = o
		B = p
		n = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = o
	B = p
	n = r
	goto e
n:
	d = 0
	f = ad
	c = w
c:
	if J != 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = m.G20
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aV != aW {
		goto y
	}
	if ae <= f {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aX+f<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af < 1073741824 {
		N = K
		ah = af
		goto o
	}
	O = K
p:
	l = f + 1
	g = O
z:
	if d == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	a1 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[130])))
	if g == aq {
		goto q
	}
	ar = m.Env.PyUnicode_Contains(m, aq, g)
	a = m.M
	if 0 <= ar {
		goto A
	}
	P = 378
r:
	o = g
	p = P
	q = e
	r = c
	goto h
B:
	y = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if y != 0 {
		goto C
	}
	s = 0
	B = 377
	n = w
	goto e
D:
	if j == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	aM = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[131])))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		w = I
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[131])))
	w = aO
E:
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = m.G20
	if W == aP {
		goto F
	}
	aQ = m.G21
	if W != aQ {
		goto B
	}
F:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		Y = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	Y = 0
G:
	ad = 0
	e = k
	J = Y
	goto n
k:
	if l2 != 1 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	k = v
	goto j
l:
	H = 0
	aH = m.G1
	aI = Fn8746(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, aH+84110, H)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI < H {
		goto D
	}
	if l2 != 0 {
		k = j
		goto j
	}
	if j != 0 {
		k = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 84110
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 123923
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+123345, b+32)
	a = m.M
	goto a
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto l
C:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	if ab != 0 {
		ad = -1
		e = y
		J = ab
		goto n
	}
	o = 0
	p = 377
	q = y
	r = w
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am <= 1073741823 {
		goto J
	}
	h = d
	i = c
	goto b
x:
	ai = m.T0[J].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ai != 0 {
		l = f
		g = ai
		goto z
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto f
	}
	aY = m.G22
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn8650(m, aj, aZ)
	a = m.M
	if a0 != 0 {
		goto K
	}
	o = d
	p = 377
	q = e
	r = c
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
	O = N
	goto p
y:
	if ae <= f {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(e+16+f<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		O = L
		goto p
	}
	N = L
	ah = ag
	goto o
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
J:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	C = d
	Q = an
	D = c
	R = c
	goto m
t:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = g
	f = l
	c = aw
	goto c
L:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[132])))
	A = m.Env.PyNumber_InPlaceAdd(m, c, a3)
	a = m.M
	if A != 0 {
		goto M
	}
	P = 381
	goto r
q:
	z = Fn8762(m, c, g, 1)
	a = m.M
	if z != 0 {
		goto N
	}
	P = 379
	goto r
A:
	if ar != 1 {
		goto L
	}
	goto q
N:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = g
		f = l
		c = z
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		d = g
		f = l
		c = z
		goto c
	}
	aw = z
	goto t
M:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = g
		f = l
		c = A
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		d = g
		f = l
		c = A
		goto c
	}
	aw = A
	goto t
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	C = s
	Q = a4
	D = 0
	R = n
	goto m
}
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, b, aq, x, y, E, z, ar, as, i, q, at, au, av, r int32
	var F, f, aw, G, ax, H, ay, s, az, aA, aB, I, J, aC, e, n int32
	var aD, K, aE, L, aF, aG, c, N, O, P, A, aH, Q, R, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, t, S, aT, B, u, T, d int32
	var aU, U, aV, V, aW, aX, g, aY, v, aZ, a0, a1, W, h, X, Y int32
	var C, a2, a3, a4, Z, a5, a6, aa, ab, ac, ad, ae, af, ag, j, k int32
	var l, ah, ai, aj, ak, al, o, w, am, an, ao, p int32
	var a7 int64
	_, _ = av, aB
	D = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	aq = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == D {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 123923
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, s+123345, b)
	a = m.M
a:
	ao = m.G1
	Fn8947(m, ao+105616, 296, ao+967)
	a = m.M
	p = 0
c:
	m.G0 = b + 96
	return p
h:
	n = 0
	if e == n {
		j = n
		k = n
		l = n
		goto b
	}
	aD = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[135])))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if L == 0 {
		goto r
	}
	aF = m.T0[L].(func(*base.Module, int32, int32) int32)(m, e, K)
	a = m.M
	c = aF
s:
	if c != 0 {
		goto t
	}
	N = 0
	j = N
	k = N
	l = e
b:
	Fn8899(m, l)
	a = m.M
	Fn8899(m, k)
	a = m.M
	Fn8899(m, j)
	a = m.M
	ah = m.G1
	Fn8947(m, ah+105616, 297, ah+967)
	a = m.M
	o = n
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = o
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		p = o
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = o
	goto c
v:
	aC = m.Env.PyObject_GetAttr(m, f, G)
	a = m.M
	e = aC
	goto h
w:
	if i == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	aw = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[134])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if H == 0 {
		goto v
	}
	ay = m.T0[H].(func(*base.Module, int32, int32) int32)(m, f, G)
	a = m.M
	e = ay
	goto h
f:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	f = r
	goto d
g:
	z = 0
	ar = m.G1
	as = Fn9245(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, ar+106629, z)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as < z {
		goto w
	}
	if l2 != 0 {
		f = i
		goto d
	}
	if i != 0 {
		f = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 123923
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+123345, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto g
z:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	o = af
	goto u
r:
	aG = m.Env.PyObject_GetAttr(m, e, K)
	a = m.M
	c = aG
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G17
	if A != aH {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= 1073741823 {
		goto B
	}
	d = c
e:
	aU = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[137])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if V == 0 {
		goto C
	}
	aW = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	g = aW
D:
	if g != 0 {
		goto E
	}
	ag = 0
F:
	j = ag
	k = 0
	l = d
	goto b
l:
	if 1073741823 < B {
		d = u
		goto e
	}
	T = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		d = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = u
	goto e
A:
	aI = m.G36
	if A != aI {
		goto G
	}
	aJ = m.G36
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aL
m:
	if t != 0 {
		goto H
	}
	S = 0
	j = S
	k = c
	l = S
	goto b
B:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	B = R
	u = c
	goto l
G:
	aM = m.G35
	if A == aM {
		aN = m.G35
		aO = *(*int32)(unsafe.Add(a, uint32(aN)+44))
		aP = m.T0[aO].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aP
		goto m
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[136])))
	aS = m.Env.PyObject_Format(m, c, aR)
	a = m.M
	t = aS
	goto m
H:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aT
	u = t
	goto l
C:
	aX = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	g = aX
	goto D
E:
	aY = m.G1
	v = m.Env.PyObject_Repr(m, g)
	a = m.M
	if v == 0 {
		j = 0
		k = g
		l = d
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[136])))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a1 = m.G17
	if a0 == a1 {
		h = v
		goto n
	}
	W = Fn9299(m, v, aZ)
	a = m.M
	if W != 0 {
		h = W
		goto n
	}
	j = 0
	k = g
	l = d
	goto b
n:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	C = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = 25
	ab = 31
	ac = 2
	ad = 7
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = Fn9300(m, b+64, 5, a5+a6+11, Z<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Z)>>(uint(ac)%32))&ad|(ae<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(ae)>>(uint(ac)%32))&ad))
	a = m.M
	if af != 0 {
		goto z
	}
	ag = h
	goto F
}
func Fn9301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, t, G, u, H, v, au, av, w, I, x int32
	var J, n, aw, ax, ay, y, az, aA, K, z, A, L, aB, N, O, B int32
	var e, f, aC, aD, aE, aF, P, aG, i, d, aH, aI, Q, aJ, R, aK int32
	var aL, g, S, T, U, aM, aN, aO, C, aP, V, aQ, W, aR, aS, c int32
	var X, Y, aT, aU, o, Z, D, aa, ab, ac, ad, ae, af, ag, ah, p int32
	var ai, h, aj, ak, al, am, j, q, aV, aW, aX, r, an, ao, s, ap int32
	var aq, ar, k int32
	var aY int64
	_, _ = ay, aX
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aY = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 61103
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ar = m.G1
	Fn8947(m, ar+61076, 299, ar+967)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 61103
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, q+123345, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
e:
	aG = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[143])))
	if aH == 0 {
		goto k
	}
	aI = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[144])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if R == 0 {
		goto v
	}
	aK = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	g = aK
w:
	S = 300
	if g == 0 {
		p = S
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aM = m.G5
	if g != aM {
		goto k
	}
	aN = m.G23
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	C = 0
	Fn8996(m, aO, C, C, C)
	a = m.M
	p = S
g:
	ai = m.G1
	Fn8947(m, ai+61076, p, ai+967)
	a = m.M
	h = 0
m:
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
	if i == 0 {
		k = h
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		k = h
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = h
	goto d
o:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto x
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
y:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto y
	}
	B = N
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
z:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto A
	}
	j = e + 1
	goto a
q:
	y = 0
	az = m.G1
	aA = Fn9245(m, l3, F, b+56, y, b+72, l2, l, az+61103, y)
	a = m.M
	if aA < y {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	au = m.G1
	av = Fn9245(m, l3, F, b+56, v, b+72, l2, l, au+61103, v)
	a = m.M
	if av < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
A:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto u
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto z
	}
	goto e
k:
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[145])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if W == 0 {
		goto F
	}
	aR = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	c = aR
G:
	X = 301
	if c == 0 {
		p = X
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto h
	}
	D = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		ab = D
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa
I:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if o == 0 {
		p = X
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		h = af
		goto m
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	h = ah
	goto m
v:
	aL = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	g = aL
	goto w
F:
	aS = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	c = aS
	goto G
}
func Fn9307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, av, b, aw, t, u, A, v, ax, ay, f, p, az, aA, aB, q int32
	var B, c, aC, C, aD, D, aE, r, aF, aG, aH, E, F, aI, k, G int32
	var H, I, aJ, aK, w, J, aL, aM, aN, K, aO, L, aP, aQ, e, N int32
	var O, P, s, Q, aR, R, S, g, aS, aT, T, U, V, W, h, X int32
	var aU, l, aV, aW, aX, aY, aZ, d, Y, Z, aa, ab, a0, a1, ac, n int32
	var ad, ae, af, ag, ah, ai, a2, x, aj, ak, al, am, an, ao, ap, aq int32
	var ar, i, j, as, at, au, o int32
	var a3, y int64
	_, _, _ = aB, aH, aS
	z = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aw = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == z {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 22968
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 123923
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+123345, b)
	a = m.M
a:
	au = m.G1
	Fn8947(m, au+22941, 332, au+967)
	a = m.M
	o = 0
b:
	m.G0 = b + 80
	return o
h:
	G = 0
	if k != 0 {
		goto r
	}
	O = 334
s:
	al = 0
	am = O
t:
	an = 0
	ao = al
	ap = am
u:
	Fn8899(m, an)
	a = m.M
	Fn8899(m, ao)
	a = m.M
	aq = m.G1
	Fn8947(m, aq+22941, ap, aq+967)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar == 0 {
		o = G
		goto b
	}
	i = G
	j = ar
c:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		o = i
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		o = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = i
	goto b
v:
	aI = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	k = aI
	goto h
w:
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
d:
	aC = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[144])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if D == 0 {
		goto v
	}
	aE = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	k = aE
	goto h
f:
	if l2 != 1 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	c = q
	goto d
g:
	v = 0
	ax = m.G1
	ay = Fn9245(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, ax+22968, v)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay < v {
		goto w
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 22968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 123923
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+123345, b+32)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto g
z:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[147])))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[148])))
	if Q < 1 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aR != 28 {
		goto i
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[148]))) = S
	g = *(*int32)(unsafe.Add(a, uint32(R+963908+S<<2)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = y
	aS = m.Env.PyObject_Init(m, g, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	h = g
A:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
B:
	aU = m.G2
	l = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	d = Fn9271(m, aV, aU+5607, aW, h, aX, aY, aZ)
	a = m.M
	if d == 0 {
		n = h
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G21
	if a0 != a1 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac <= 1073741823 {
		goto D
	}
	i = d
	j = c
	goto c
r:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aJ = m.G5
	if k != aJ {
		goto E
	}
	aK = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[155])))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		i = w
		j = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[155])))
	i = aM
	j = c
	goto c
E:
	aN = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[144])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if L == 0 {
		goto F
	}
	aP = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	e = aP
G:
	N = 336
	if e != 0 {
		goto z
	}
	O = N
	goto s
F:
	aQ = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	e = aQ
	goto G
m:
	if 1073741823 < x {
		goto n
	}
	ak = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	i = aj
	j = c
	goto c
C:
	ai = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if ai == 0 {
		al = d
		am = N
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	x = a2
	aj = ai
	goto m
D:
	ah = ac + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	x = ah
	aj = d
	goto m
e:
	ad = 336
	ae = m.G1
	Fn8947(m, ae+32580, ad, ae+967)
	a = m.M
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
	an = e
	ao = 0
	ap = ad
	goto u
i:
	aT = *(*int32)(unsafe.Add(a, uint32(s)+152))
	T = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if T != 0 {
		h = T
		goto A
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
}
func Fn9438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, ar, b, e, as, w, B, c, C, d, D, at, au, av, aw, E int32
	var F, ax, r, ay, G, H, s, az, I, J, K, p, aA, aB, aC, aD int32
	var L, N, O, h, x, aE, P, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, n, Q, R, j, i, y, aR, S, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, o, k, a4, a5, T, a6, a7, U, V int32
	var W, X, Y, l, Z, aa, ab, ac, a8, z, a9, ba, ad, ae, f, af int32
	var ag, ah, ai, g, t, aj, ak, u, al, am, an, ao, A, bb, ap, q int32
	var aq int32
	_ = av
	v = 0
	ar = m.G0
	b = ar - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if as != 0 {
		aq = v
		goto r
	}
	w = 0
	if l2 == w {
		g = w
		goto b
	}
	B = 0
	c = m.Env.PyList_New(m, B)
	a = m.M
	if c == B {
		g = w
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d != 0 {
		goto s
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 116176
	at = m.G27
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, D+11168, b)
	a = m.M
	f = C
a:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d == 0 {
		g = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		g = f
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = f
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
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
	if g == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	A = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bb == A {
		q = A
		goto c
	}
	ap = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, ap+33520, 1404, ap+967)
	a = m.M
	q = A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	aq = q
r:
	m.G0 = b + 32
	return aq
s:
	aw = m.Env.PyDict_Size(m, d)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
i:
	F = 1
	ax = Fn9328(m, d, aw, b+28, b+24, b+20, F)
	a = m.M
	switch ax + F {
	case 0:
		f = 0
		goto a
	case 1:
		goto u
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay
	if r == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = az
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	if s == I {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = m.G31
	if p == aA {
		goto m
	}
	aB = m.G30
	if p == aB {
		goto m
	}
	aC = m.G5
	if p != aC {
		goto v
	}
m:
	aD = m.G31
	O = base.B2i32(p == aD)
w:
	if O == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = m.G17
	if x != aE {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if P < 1073741824 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	j = h
z:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aR = m.G17
	if y != aR {
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S < 1073741824 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	k = i
C:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	T = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	V = 25
	W = 31
	X = 2
	Y = 7
	l = Fn9300(m, b+8, 3, a6+a7+1, U<<(uint(V)%32)>>(uint(W)%32)+int32(uint32(U)>>(uint(X)%32))&Y|(T<<(uint(V)%32)>>(uint(W)%32)+int32(uint32(T)>>(uint(X)%32))&Y))
	a = m.M
	if l != 0 {
		goto D
	}
	f = 0
	goto a
n:
	f = l
	goto a
u:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		q = c
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		q = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = c
	goto c
v:
	L = 0
	N = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if N < L {
		f = L
		goto a
	}
	O = N
	goto w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n != 0 {
		j = n
		goto z
	}
	f = 0
	goto a
x:
	aG = m.G36
	if x != aG {
		goto E
	}
	aH = m.G36
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	n = aJ
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = aF
	goto d
E:
	aK = m.G35
	if x == aK {
		aL = m.G35
		aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
		aN = m.T0[aM].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		n = aN
		goto d
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[136])))
	aQ = m.Env.PyObject_Format(m, h, aP)
	a = m.M
	n = aQ
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o != 0 {
		k = o
		goto C
	}
	f = 0
	goto a
A:
	aT = m.G36
	if y != aT {
		goto F
	}
	aU = m.G36
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	o = aW
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = aS
	goto e
F:
	aX = m.G35
	if y == aX {
		aY = m.G35
		aZ = *(*int32)(unsafe.Add(a, uint32(aY)+44))
		a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		o = a0
		goto e
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[136])))
	a3 = m.Env.PyObject_Format(m, i, a2)
	a = m.M
	o = a3
	goto e
D:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(a8 <= z) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = z + 1
		a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(a9+z<<2))) = l
		goto i
	}
	ba = m.Env.PyList_Append(m, c, l)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if ba == 0 {
		goto i
	}
	goto n
	goto n
}
func Fn9728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, D, at, k, E, s, F, t, G, u, au, av, v, H, w int32
	var I, l, aw, ax, ay, x, az, aA, J, y, z, K, aB, L, N, A int32
	var e, f, aC, aD, aE, aF, O, c, P, h, Q, aG, aH, n, R, S int32
	var T, U, aI, V, aJ, W, aK, aL, d, X, Y, aM, aN, o, Z, B int32
	var aa, ab, ac, ad, ae, af, ag, ah, C, ai, g, aj, ak, al, am, i int32
	var p, aO, aP, aQ, q, an, ao, r, ap, aq, ar, j int32
	var aR int64
	_, _ = ay, aQ
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aR = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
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
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 57058
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+123345, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ar = m.G1
	Fn9575(m, ar+56876, 154, ar+1085)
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
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 57058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+123345, b+32)
	a = m.M
	goto b
t:
	i = e + 2
	goto a
u:
	i = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
v:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if n != 0 {
		goto w
	}
	C = 155
k:
	ai = m.G1
	Fn9575(m, ai+56876, C, ai+1085)
	a = m.M
	g = 0
l:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		j = g
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
n:
	J = (2 - l2) & 3
	if J == 0 {
		A = l2
		goto x
	}
	y = l2
	z = b + 72 + l2<<2
	K = J
y:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if aB == 0 {
		i = y
		goto a
	}
	L = y + 1
	N = K + -1
	if N != 0 {
		y = L
		z = z + 4
		K = N
		goto y
	}
	A = L
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = A
	f = b + 72 + A<<2
z:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		i = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto A
	}
	i = e + 1
	goto a
q:
	x = 0
	az = m.G1
	aA = Fn9685(m, l3, E, b+56, x, b+72, l2, k, az+57058, x)
	a = m.M
	if aA < x {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	au = m.G1
	av = Fn9685(m, l3, E, b+56, u, b+72, l2, k, au+57058, u)
	a = m.M
	if av < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
A:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto u
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto e
w:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aI = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[160])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if W == 0 {
		goto F
	}
	aK = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aK
G:
	X = 156
	if d == 0 {
		C = X
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	o = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto g
	}
	B = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		ab = B
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa
I:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if o == 0 {
		C = X
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		g = af
		goto l
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	g = ah
	goto l
F:
	aL = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aL
	goto G
}
func Fn9983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, ax, b, ay, A, B, O, az, aA, g, p, aB, aC, aD, q, P int32
	var e, aE, Q, aF, R, aG, r, aH, aI, aJ, S, T, aK, c, h, f int32
	var aL, aM, aN, C, U, aO, aP, aQ, D, V, W, E, aR, aS, aT, aU int32
	var aV, F, j, G, X, Y, aW, aX, aY, aZ, H, k, I, Z, aa, a0 int32
	var ab, ac, ad, J, l, K, ae, af, ag, ah, a1, ai, aj, a2, a3, d int32
	var s, i, ak, al, a4, am, a5, an, a6, a7, t, n, u, L, ao, a8 int32
	var ap, aq, ar, v, w, x, as, at, y, z, au, av, aw, o int32
	var a9 int64
	_, _ = aD, aJ
	N = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	ay = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == N {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 113620
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 123923
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+123345, b)
	a = m.M
b:
	aw = m.G1
	Fn9935(m, aw+113407, 57, aw+1325)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
k:
	h = 0
	if c == h {
		v = h
		w = h
		x = h
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G20
	if f != aL {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM == 0 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aN)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U < 1073741824 {
		W = U
		E = C
		goto l
	}
	i = C
f:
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
	a4 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[164])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if an == 0 {
		goto s
	}
	a6 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	t = a6
t:
	if t != 0 {
		goto u
	}
	aq = 0
	ar = i
v:
	v = aq
	w = 0
	x = ar
e:
	Fn9921(m, w)
	a = m.M
	Fn9921(m, x)
	a = m.M
	Fn9921(m, v)
	a = m.M
	as = m.G1
	Fn9935(m, as+113407, 58, as+1325)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		o = h
		goto c
	}
	y = at
	z = h
w:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		o = z
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		o = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = z
	goto c
x:
	aK = m.Env.PyObject_GetAttr(m, e, Q)
	a = m.M
	c = aK
	goto k
y:
	if g == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	aE = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[163])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if R == 0 {
		goto x
	}
	aG = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	c = aG
	goto k
i:
	if l2 != 1 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	e = q
	goto g
j:
	az = m.G1
	aA = Fn9976(m, l3, l1+l2<<2, b+64, b+76, l2, A, az+113620)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA < 0 {
		goto y
	}
	if l2 != 0 {
		e = g
		goto g
	}
	if g != 0 {
		e = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 113620
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 123923
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+123345, b+32)
	a = m.M
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto j
d:
	v = 0
	w = c
	x = s
	goto e
a:
	if d != 0 {
		i = d
		goto f
	}
	s = 0
	goto d
B:
	aS = m.G9
	if f != aS {
		goto C
	}
	aT = m.G9
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	F = 0
	j = m.Env.PyLong_FromSsize_t(m, F)
	a = m.M
	if j == F {
		s = F
		goto d
	}
	G = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		d = G
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		d = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = G
	goto a
D:
	aR = Fn9984(m, c, 0)
	a = m.M
	d = aR
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
	i = E
	goto f
q:
	aP = m.G21
	if f != aP {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ == 0 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= V {
		i = D
		goto f
	}
	W = V
	E = D
	goto l
r:
	aO = Fn9984(m, c, 0)
	a = m.M
	d = aO
	goto a
C:
	aW = m.G28
	if f != aW {
		goto E
	}
	aX = m.G28
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	H = 0
	k = m.Env.PyLong_FromSsize_t(m, H)
	a = m.M
	if k == H {
		s = H
		goto d
	}
	I = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		d = I
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		d = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = I
	goto a
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	ab = a0 & 96
	if ab == 32 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if ac == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto h
	}
	J = 0
	l = m.Env.PyLong_FromSsize_t(m, J)
	a = m.M
	if l == J {
		s = J
		goto d
	}
	K = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		d = K
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = K
	goto a
h:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if ag == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if ah != 0 {
		a1 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, 0)
		a = m.M
		d = a1
		goto a
	}
F:
	if ab != 32 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if ai == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 0 {
		a2 = Fn9985(m, c, aj, 0)
		a = m.M
		d = a2
		goto a
	}
n:
	a3 = Fn9984(m, c, 0)
	a = m.M
	d = a3
	goto a
s:
	a7 = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	t = a7
	goto t
u:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n == 0 {
		v = 0
		w = t
		x = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = i
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u == 0 {
		aq = n
		ar = 0
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		ap = L
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = a8
G:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ap
	y = e
	z = u
	goto w
}
func Fn11065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ar, b, as, u, v, B, at, au, f, q, av, aw, ax, r, C int32
	var i, D, ay, w, az, j, E, s, aA, aB, aC, F, G, H, aD, aE int32
	var aF, I, d, aG, J, aH, K, aI, aJ, c, L, N, aK, O, aL, P int32
	var aM, aN, e, Q, aO, x, aP, k, R, S, aQ, aR, aS, T, g, aT int32
	var aU, y, z, U, V, W, X, l, h, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, n, aj, ak, al, am, an, o, t, ao, ap, aq, p int32
	var aV int64
	_, _ = ax, aC
	A = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	as = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == A {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 41282
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 123923
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, s+123345, b)
	a = m.M
b:
	aq = m.G1
	Fn10781(m, aq+41233, 1100, aq+933)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		p = o
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		p = o
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = o
	goto c
a:
	an = m.G1
	Fn10781(m, an+41233, 1101, an+933)
	a = m.M
	o = 0
	goto j
d:
	aG = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[168])))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if K == 0 {
		goto u
	}
	aI = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	c = aI
v:
	if c == 0 {
		n = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aK = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[169])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if P == 0 {
		goto w
	}
	aM = m.T0[P].(func(*base.Module, int32, int32) int32)(m, i, O)
	a = m.M
	e = aM
x:
	if e == 0 {
		goto l
	}
	Q = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[166])))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[170])))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aO, x, aP)
	a = m.M
	if k == 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		g = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
	g = k
m:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G43
	if aT == aU {
		goto z
	}
	l = c
	h = 0
	Y = b + 68
	Z = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aa = Fn10786(m, l, Y, Z)
	a = m.M
	if h == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if aa == 0 {
		goto a
	}
	o = aa
	goto j
B:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto C
	}
	aD = m.G11
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, H, aE)
	a = m.M
	if aF == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	I = Fn10802(m, w)
	a = m.M
	if I == 0 {
		goto a
	}
	d = I
	goto d
D:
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
g:
	D = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[166])))
	w = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[167])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ay, w, az)
	a = m.M
	if j == 0 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	d = j
	goto d
h:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	i = r
	goto g
i:
	at = m.G1
	au = Fn10947(m, l3, l1+l2<<2, b+64, b+60, l2, u, at+41282)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au < 0 {
		goto D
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 41282
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 123923
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+123345, b+32)
	a = m.M
	goto b
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto i
u:
	aJ = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	c = aJ
	goto v
l:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if c == 0 {
		goto a
	}
	goto l
w:
	aN = m.Env.PyObject_GetAttr(m, i, O)
	a = m.M
	e = aN
	goto x
y:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto G
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, S, aR)
	a = m.M
	if aS == 0 {
		n = e
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	T = Fn10802(m, x)
	a = m.M
	if T == 0 {
		n = e
		goto e
	}
	g = T
	goto m
z:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
H:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	l = y
	h = z
	Y = b + 64
	Z = 3
	goto A
}
func Fn11199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, A, as, B, u, v, C, w, D, at, au, E, j, F, x int32
	var av, k, aw, ax, ay, l, G, H, n, I, y, z, J, o, K, d int32
	var az, L, e, aA, N, aB, f, aC, O, P, Q, aD, aE, aF, p, R int32
	var S, T, aG, c, q, aH, aI, aJ, aK, U, V, W, X, aL, Y, aM int32
	var Z, aN, aO, aP, aQ, aa, ab, aR, aS, ac, aT, aU, r, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, g, am, h, s, an, ao, t, ap, aq, i int32
	var aV int64
	_, _, _ = ay, aC, aF
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	A = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto f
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 112280
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	O = f + 6331
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l2 < 1 {
		goto v
	}
	P = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	if l2 < 1 {
		goto x
	}
	Q = f + 30434
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+123345, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	T = m.G1
	Fn11106(m, T+111822, 120, T+2272)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
l:
	q = 121
	if c == 0 {
		g = q
		goto a
	}
	aH = m.G31
	if c == aH {
		goto m
	}
	aI = m.G30
	if c == aI {
		goto m
	}
	aJ = m.G5
	if c != aJ {
		goto z
	}
m:
	aK = m.G31
	V = base.B2i32(c == aK)
A:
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
	if V != 0 {
		goto d
	}
	aL = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[173])))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)+76))
	if Z == 0 {
		goto B
	}
	aN = m.G31
	aO = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, e, Y, aN)
	a = m.M
	aa = aO
C:
	if 0 <= aa {
		goto D
	}
	g = 122
a:
	am = m.G1
	Fn11106(m, am+111822, g, am+2272)
	a = m.M
	h = 0
o:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		i = h
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		i = h
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = h
	goto c
E:
	aG = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	c = aG
	goto l
e:
	az = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[173])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if N == 0 {
		goto E
	}
	aB = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	c = aB
	goto l
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto p
	case 1:
		goto F
	default:
		goto s
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	at = m.G1
	au = Fn11177(m, l3, l1+l2<<2, b+64, b+56, l2, u, at+112280)
	a = m.M
	if au < 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E != 0 {
		x = E
		goto G
	}
	j = *(*int32)(unsafe.Add(a, uint32(B)+8))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	x = j
G:
	if l2 != 0 {
		d = x
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av != 0 {
		d = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 112280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, k+123345, b+32)
	a = m.M
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	goto j
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	if y != 0 {
		d = y
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(B)+8))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	d = o
	goto e
F:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	y = n
	goto p
t:
	O = f + 7301
	goto u
v:
	P = 1
	goto w
x:
	Q = f + 123923
	goto y
N:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		g = q
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		g = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = q
	goto a
z:
	U = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if U < 0 {
		goto N
	}
	V = U
	goto A
d:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		h = ah
		goto o
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	h = aj
	goto o
B:
	aP = m.G31
	aQ = m.Env.PyObject_SetAttr(m, e, Y, aP)
	a = m.M
	aa = aQ
	goto C
D:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
O:
	aR = m.G71
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	ac = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	r = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483645), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if r == 0 {
		g = 123
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
}
func Fn11912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, f, aK, r, i, D, aL, aM, aN, E, aO, aP, F, G, s, aQ int32
	var H, b, u, I, g, aR, aS, J, aT, v, K, w, L, x, N, y int32
	var O, P, aU, aV, aW, Q, R, S, T, U, V, W, t, X, Y, Z int32
	var aX, z, aY, n, aa, ab, aZ, a0, a1, ac, d, a2, ad, a3, ae, a4 int32
	var a5, e, af, ag, a6, a7, A, B, ah, ai, aj, ak, j, al, o, am int32
	var a8, an, c, ao, ap, aq, ar, a9, ba, bb, bc, as, at, au, av, aw int32
	var bd, ax, be, ay, bf, az, bg, bh, p, aA, k, l, q, aB, aC, aD int32
	var aE, aF, aG, C, bi, aH, h, aI int32
	_ = aN
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aK != 0 {
		aI = 0
		goto s
	}
	if l2 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if i != 0 {
		goto t
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 116176
	aL = m.G27
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, D+11168, f)
	a = m.M
a:
	C = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bi == C {
		h = C
		goto b
	}
	aH = m.G1
	Fn11914(m)
	a = m.M
	Fn11698(m, aH+33520, 437, aH+1714)
	a = m.M
	h = C
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11712(m, l0)
	a = m.M
	aI = h
s:
	m.G0 = f + 16
	return aI
t:
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = m.G20
	if E == aO {
		goto u
	}
	aP = m.G21
	if E != aP {
		goto v
	}
u:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		G = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	G = 0
w:
	b = i
	u = G
	I = 0
x:
	g = I
y:
	if u != 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = m.G20
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aR != aS {
		goto A
	}
	if J <= g {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(aT+g<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if K < 1073741824 {
		x = v
		N = K
		goto h
	}
	y = v
i:
	V = y
	W = g + 1
B:
	t = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = V
	if t == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	Z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[176])))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[177])))
	aY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aX, z, aY)
	a = m.M
	if n == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		d = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	d = n
j:
	a2 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[178])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ae == 0 {
		goto D
	}
	a4 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	e = a4
E:
	if e != 0 {
		goto F
	}
	k = d
	l = 0
	q = b
k:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if l == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	if k == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
c:
	aA = 0
	k = aA
	l = aA
	q = p
	goto k
v:
	s = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if s == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if H == 0 {
		p = s
		goto c
	}
	b = s
	u = H
	I = -1
	goto x
G:
	bd = m.G31
	ax = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ax {
		goto H
	}
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(be))) = ax + 1
H:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = m.G31
	if 1073741823 < ay {
		h = bf
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	bg = m.G31
	if az != 0 {
		h = bg
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	bh = m.G31
	h = bh
	goto b
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	S = m.G30
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		h = S
		goto b
	}
	U = m.G30
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	h = U
	goto b
z:
	O = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if O != 0 {
		V = O
		W = g
		goto B
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto d
	}
	aU = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = Fn11733(m, P, aV)
	a = m.M
	if aW == 0 {
		p = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
	y = x
	goto i
A:
	if J <= g {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		y = w
		goto i
	}
	x = w
	N = L
	goto h
C:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto I
	}
	aZ = m.G11
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, ab, a0)
	a = m.M
	if a1 == 0 {
		p = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ac = Fn11701(m, z)
	a = m.M
	if ac == 0 {
		p = b
		goto c
	}
	d = ac
	goto j
D:
	a5 = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	e = a5
	goto E
F:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = m.G43
	if a6 == a7 {
		goto J
	}
	j = 0
	al = -2147483647
	o = e
	am = f + 12
K:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a8
	an = 0
	c = Fn11686(m, o, am, al, an)
	a = m.M
	if j == an {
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
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if c == 0 {
		p = b
		goto c
	}
	a9 = m.G31
	if c == a9 {
		goto p
	}
	ba = m.G30
	if c == ba {
		goto p
	}
	bb = m.G5
	if c != bb {
		goto L
	}
p:
	bc = m.G31
	au = base.B2i32(c == bc)
M:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if au == 0 {
		g = W
		goto y
	}
	goto G
J:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
N:
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ai + 1
O:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	j = B
	al = 2
	o = A
	am = f + 8
	goto K
L:
	as = 0
	at = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if at < as {
		k = as
		l = c
		q = b
		goto k
	}
	au = at
	goto M
}
func Fn12714(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[179])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[180])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[181])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[179])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[179]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[180]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[180])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[182])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[182]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[179]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[180])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[180])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[180]))) = aF + 1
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
func Fn12830(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[183])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[184])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[185])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[183])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[183]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[184]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[184])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[186])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[186]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[183]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[184])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[184])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[184]))) = aF + 1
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
func Fn12914(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn12988(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn13074(m *base.Module) int32 {
	a := m.M
	var Q, b, v, c, i, R, S, T, U, V, w, j, W, X, Y, Z int32
	var aa, x, k, ab, ac, ad, ae, af, y, l, ag, ah, ai, aj, ak, z int32
	var n, al, am, an, ao, ap, A, d, aq, ar, as, at, au, av, aw, ax int32
	var ay, B, o, az, aA, aB, aC, aD, C, p, aE, aF, aG, aH, aI, D int32
	var e, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, E, f, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, F, h, a0, a1, a2, a3, a4, a5, a6, G, q, a7 int32
	var a8, a9, ba, bb, H, g, bc, bd, be, bf, bg, bh, bi, bj, I, r int32
	var bk, bl, bm, bn, bo, J, K, L, t, N, u, O, P, s int32
	Q = m.G0
	b = Q - 96
	m.G0 = b
	v = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		s = v
		goto b
	}
	i = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	w = Fn13087(m, b+60, b+64, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	x = Fn13087(m, b+56, b+64, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197])))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
	y = Fn13087(m, b+52, b+64, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	z = Fn13087(m, b+48, b+64, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[211]))) = z
	if z == 0 {
		goto a
	}
	n = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	A = Fn13087(m, b+44, b+64, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[215]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	B = Fn13087(m, b+40, b+64, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223]))) = B
	if B == 0 {
		goto a
	}
	o = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	C = Fn13087(m, b+36, b+64, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[227]))) = C
	if C == 0 {
		goto a
	}
	p = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197])))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[229])))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[230])))
	D = Fn13087(m, b+32, b+64, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[231]))) = D
	if D == 0 {
		goto a
	}
	e = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	E = Fn13087(m, b+28, b+64, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239]))) = E
	if E == 0 {
		goto a
	}
	f = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244])))
	F = Fn13087(m, b+24, b+64, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	G = Fn13087(m, b+20, b+64, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250]))) = G
	if G == 0 {
		goto a
	}
	q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[252])))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[253])))
	H = Fn13087(m, b+16, b+64, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[254]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[259])))
	I = Fn13087(m, b+12, b+64, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260]))) = I
	if I == 0 {
		goto a
	}
	r = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[197])))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[262])))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[263])))
	J = Fn13087(m, b+8, b+64, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[264]))) = J
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		s = 0
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	t = 0
	if L == t {
		P = t
		goto c
	}
	s = t
b:
	m.G0 = b + 96
	return s
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = P
	goto b
a:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		s = v
		goto b
	}
	u = -1
	O = N + u
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		s = u
		goto b
	}
	P = u
	goto c
}
func Fn13086(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[265])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[266])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[267])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[265])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[265]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[266]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[266])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[268])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[268]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[265]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[266])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[266])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[266]))) = aF + 1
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
func Fn13203(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[269])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[270])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[271])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[269])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[269]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[270]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[270])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[272])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[272]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[269]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[270])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[270])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[270]))) = aF + 1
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
func Fn13446(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[273])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[274])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[275])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[273])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[273]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[274]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[274])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[276])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[276]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[273]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[274])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[274])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[274]))) = aF + 1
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
func Fn13538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, x, y, D, z, aw, ax, f, q, ay, az, aA, r int32
	var E, i, F, aB, A, aC, j, G, s, aD, aE, aF, H, I, J, aG int32
	var aH, aI, K, d, aJ, L, aK, N, aL, aM, c, O, P, aN, Q, aO int32
	var R, aP, aQ, e, aR, aS, t, g, S, T, U, V, aT, aU, W, aV int32
	var B, aW, X, h, k, l, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, u, n, am, an, v, ao, ap, aq, o, w, ar, as int32
	var at, p int32
	var aX int64
	_, _ = aA, aF
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	av = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	if l3 == C {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 74106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 123923
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+123345, b)
	a = m.M
b:
	at = m.G1
	Fn13446(m, at+73718, 187, at+2870)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = o
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		p = o
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = o
	goto c
a:
	aq = m.G1
	Fn13446(m, aq+73718, 193, aq+2870)
	a = m.M
	o = 0
	goto i
d:
	aJ = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[279])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if N == 0 {
		goto t
	}
	aL = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	c = aL
u:
	if c != 0 {
		goto v
	}
	u = 0
	n = d
j:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if u == 0 {
		goto a
	}
	v = u
w:
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aG = m.G11
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, J, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn13448(m, A)
	a = m.M
	if K == 0 {
		goto a
	}
	d = K
	goto d
z:
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[275])))
	A = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[278])))
	aC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, A, aC)
	a = m.M
	if j == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	d = j
	goto d
g:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	i = r
	goto e
h:
	z = 0
	aw = m.G1
	ax = Fn13492(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, aw+74106, z)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax < z {
		goto z
	}
	if l2 != 0 {
		i = f
		goto e
	}
	if f != 0 {
		i = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 74106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 123923
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, q+123345, b+32)
	a = m.M
	goto b
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
t:
	aM = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	c = aM
	goto u
v:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aN = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[280])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if R == 0 {
		goto C
	}
	aP = m.T0[R].(func(*base.Module, int32, int32) int32)(m, i, Q)
	a = m.M
	e = aP
D:
	if e == 0 {
		v = c
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G43
	if aR != aS {
		goto E
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
F:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
G:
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
	aT = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aU = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[281])))
	if W == 0 {
		goto H
	}
	h = W
	k = t
	l = g
	Y = b + 64
	Z = 2
I:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
J:
	ab = m.Env.PyObject_Vectorcall(m, k, Y, Z, h)
	a = m.M
	if l == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if ab == 0 {
		goto a
	}
	o = ab
	goto i
C:
	aQ = m.Env.PyObject_GetAttr(m, i, Q)
	a = m.M
	e = aQ
	goto D
H:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	u = t
	n = e
	goto j
E:
	aV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aW = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[281])))
	if X == B {
		u = c
		n = e
		goto j
	}
	h = X
	k = c
	l = B
	Y = b + 68
	Z = -2147483647
	goto I
}
func Fn13562(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[282])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[283])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[284])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[282])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[282]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[283]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[283])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[285])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[285]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[282]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[283])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[283])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[283]))) = aF + 1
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
func Fn13657(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[286])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[287])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[288])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[286])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[286]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[287]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[287])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[289])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[289]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[286]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[287])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[287])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[287]))) = aF + 1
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
func Fn13806(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[290])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[291])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[292])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[290])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[290]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[291]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[291])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[293])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[293]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[290]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[291])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[291])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[291]))) = aF + 1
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
func Fn14197(m *base.Module) int32 {
	a := m.M
	var H, b, r, d, j, I, J, K, L, N, O, P, s, e, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, t, i, ac, ad, ae, af int32
	var ag, ah, ai, aj, u, f, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, v, g, av, aw, ax, ay, az, aA, aB, aC, aD, aE, w, h, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, x, l, aP, aQ, aR, aS, aT int32
	var aU, y, n, aV, aW, aX, aY, aZ, a0, z, c, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, A, k, bi, bj int32
	var bk, bl, bm, bn, bo, bp, B, C, D, p, E, q, F, G, o int32
	var bq, br, bs int64
	H = m.G0
	b = H - 112
	m.G0 = b
	r = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		o = r
		goto b
	}
	j = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	bq = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bq
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301])))
	s = Fn14215(m, b+44, b+48, N, O, P, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[302]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	t = Fn14215(m, b+40, b+48, Y, Z, aa, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	br = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(br, int64(32))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	u = Fn14215(m, b+36, b+48, ah, ai, aj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[315]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[318])))
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[319])))
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	v = Fn14215(m, b+32, b+48, ar, as, at, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[321]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[325])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326])))
	w = Fn14215(m, b+28, b+48, aC, aD, aE, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[327]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[329])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[330])))
	x = Fn14215(m, b+24, b+48, aM, aN, aO, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[331]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[299])))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[333])))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[334])))
	y = Fn14215(m, b+20, b+48, aS, aT, aU, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[335]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[299])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[337])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[338])))
	z = Fn14215(m, b+16, b+48, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[339]))) = z
	if z == 0 {
		goto a
	}
	c = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	bs = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = base.I64_rotl(bs, int64(32))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[299])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[350])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[351])))
	A = Fn14215(m, b+12, b+48, bf, bg, bh, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[352]))) = A
	if A == 0 {
		goto a
	}
	k = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[299])))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[356])))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[357])))
	B = Fn14215(m, b+8, b+48, bn, bo, bp, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[358]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		o = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	p = 0
	if D == p {
		G = p
		goto c
	}
	o = p
b:
	m.G0 = b + 112
	return o
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		o = r
		goto b
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		o = q
		goto b
	}
	G = q
	goto c
}
func Fn14214(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[359])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[360])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[361])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[359])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[359]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[360]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[360])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[362])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[362]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[359]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[360])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[360])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[360]))) = aF + 1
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
func Fn14309(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[363])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[364])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[365])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[363])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[363]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[364]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[364])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[366])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[366]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[363]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[364])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[364])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[364]))) = aF + 1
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
func Fn14405(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[367])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[368])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[369])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[367])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[367]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[368]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[368])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[370])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[370]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[367]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[368])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[368])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[368]))) = aF + 1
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
