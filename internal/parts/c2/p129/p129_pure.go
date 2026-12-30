//go:build !arm64 && !amd64

package p129

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128"
	"unsafe"
)

func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, as, b, A, s, t, B, u, C, v, D, at, au, E, av, F int32
	var aw, G, j, ax, w, ay, k, H, x, y, I, z, J, az, K, aA int32
	var L, h, aB, N, O, aC, aD, aE, e, i, d, P, aF, aG, c, Q int32
	var R, aH, aI, aJ, aK, S, T, U, V, W, X, Y, Z, aa, ab, f int32
	var ac, ad, g, ae, af, ag, ah, ai, aj, ak, l, aL, aM, aN, n, al int32
	var am, o, an, ao, p, ap, aq, ar, q int32
	var aO, aP int64
	_, _, _ = aB, aE, aN
	r = 0
	as = m.G0
	b = as - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == r {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 49132
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	aB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	N = h + 6745
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto x
	}
	O = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, h+124861, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	ar = m.G1
	Fn435(m, ar+49112, 229, ar+2336)
	a = m.M
	q = 0
f:
	m.G0 = b + 96
	return q
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 49132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27635
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, l+124861, b+32)
	a = m.M
	goto c
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aG, b+64, int32(-2147483645), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		goto A
	}
	aH = m.G18
	if c == aH {
		goto p
	}
	aI = m.G17
	if c == aI {
		goto p
	}
	aJ = m.G5
	if c != aJ {
		goto B
	}
p:
	aK = m.G18
	U = base.B2i32(c == aK)
C:
	if U != 0 {
		goto D
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = V
		goto g
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = X
g:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		g = f
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		g = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
h:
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
	if i == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		q = g
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		q = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = g
	goto f
j:
	switch l2 + -2 {
	case 0:
		x = r
		goto r
	case 1:
		goto E
	default:
		goto u
	}
k:
	at = m.G1
	au = Fn540(m, l3, l1+l2<<2, b+64, b+80, l2, s, at+49132)
	a = m.M
	if au < 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E != 0 {
		j = E
		goto F
	}
	av = m.G18
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < F {
		goto G
	}
	aw = m.G18
	*(*int32)(unsafe.Add(a, uint32(aw))) = F + 1
G:
	G = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	j = G
F:
	if 1 < uint32(l2) {
		e = j
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ax == 0 {
		ak = l2
		goto n
	}
	w = l2 + 1
	if w == 2 {
		e = j
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+80+w<<2)))
	if ay == 0 {
		ak = w
		goto n
	}
	e = j
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto l
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto m
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	if x != 0 {
		e = x
		goto a
	}
	az = m.G18
	K = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < K {
		goto M
	}
	aA = m.G18
	*(*int32)(unsafe.Add(a, uint32(aA))) = K + 1
M:
	L = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	e = L
	goto a
E:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	x = k
	goto r
v:
	N = h + 7219
	goto w
x:
	O = 2
	goto y
s:
	ab = m.G1
	Fn435(m, ab+49112, aa, ab+2336)
	a = m.M
	f = 0
	goto g
A:
	T = m.G1
	Fn435(m, T+49112, 242, T+2336)
	a = m.M
	g = 0
	goto h
B:
	S = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= S {
		U = S
		goto C
	}
	aa = 243
	goto s
D:
	Y = 0
	Z = Fn556(m, c, Y, Y)
	a = m.M
	if Z != 0 {
		f = Z
		goto g
	}
	aa = 245
	goto s
}
func Fn958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aD, b, aE, v, w, G, aF, aG, l, x, H, y, I, n, aH int32
	var J, K, aI, aJ, aK, L, N, z, O, t, A, o, P, Q, aL, B int32
	var aM, p, R, S, aN, aO, aP, T, c, U, aQ, C, aR, q, V, W int32
	var aS, aT, aU, X, d, f, aV, aW, D, E, Y, Z, aa, ab, g, ac int32
	var e, ad, aX, k, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, j, h, i, at, au, av, aw, ax, ay, az, r, u, aA int32
	var aB, aC, s int32
	var aY int64
	_ = aK
	F = 0
	aD = m.G0
	b = aD - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	aE = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	if l3 == F {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v <= -1 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 44988
	aH = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	if -1 < l2 {
		goto w
	}
	J = n + 7219
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if -1 < l2 {
		goto y
	}
	K = n + 27635
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+124861, b)
	a = m.M
b:
	aC = m.G1
	Fn911(m, aC+44966, 82, aC+4364)
	a = m.M
	s = 0
d:
	m.G0 = b + 48
	return s
k:
	Q = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aL, B, aM)
	a = m.M
	if p == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		c = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
	c = p
l:
	U = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	C = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, C, aR)
	a = m.M
	if q == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		d = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
	d = q
m:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto C
	}
	j = c
	h = d
	i = 0
c:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if h == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if i == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a:
	az = m.G1
	Fn911(m, az+44966, 91, az+4364)
	a = m.M
	r = 0
D:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		s = r
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		s = r
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		s = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	s = r
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	P = o
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
	o = t
	goto e
E:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741824 <= O {
		o = z
		goto e
	}
	t = z
	A = O
	goto g
F:
	if l == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	switch l2 {
	case 0:
		goto G
	case 1:
		goto E
	default:
		goto v
	}
j:
	aF = m.G1
	aG = Fn950(m, l3, l1+l2<<2, b+32, b+28, l2, v, aF+44988)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aG < 0 {
		goto F
	}
	if l != 0 {
		P = l
		goto k
	}
	x = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if H < 1073741824 {
		t = x
		A = H
		goto g
	}
	o = x
	goto e
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	goto j
G:
	y = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if I < 1073741824 {
		t = y
		A = I
		goto g
	}
	o = y
	goto e
w:
	J = n + 6745
	goto x
y:
	K = n + 125320
	goto z
A:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto I
	}
	aN = m.G22
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, S, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	T = Fn908(m, B)
	a = m.M
	if T == 0 {
		goto a
	}
	c = T
	goto l
o:
	as = 0
	j = c
	h = as
	i = as
	goto c
B:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto J
	}
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, W, aT)
	a = m.M
	if aU == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	X = Fn908(m, C)
	a = m.M
	if X == 0 {
		goto o
	}
	d = X
	goto m
C:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G12
	if aV == aW {
		goto K
	}
	g = c
	ac = b + 32 | 4
	e = 0
	ad = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	aX = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[7])))
	if k == 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
N:
	af = m.Env.PyObject_Vectorcall(m, g, ac, ad, k)
	a = m.M
	if e == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if af == 0 {
		goto a
	}
	r = af
	goto D
K:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
O:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
P:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	g = D
	ac = b + 32
	e = E
	ad = 3
	goto L
M:
	if e == 0 {
		j = g
		h = d
		i = f
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		j = g
		h = d
		i = f
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		j = g
		h = d
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = g
	h = d
	i = f
	goto c
}
func Fn1718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, s, au, t, u, G, v, H, w, I, x, J, av, aw, K int32
	var ax, f, L, g, ay, az, y, N, aA, z, aB, O, A, P, Q, h int32
	var R, S, B, C, T, D, U, aC, i, V, E, aD, F, W, d, aE int32
	var X, Y, aF, aG, aH, c, aI, Z, aJ, j, aa, ab, k, ac, ad, ae int32
	var af, aK, l, ag, aL, ah, aM, aN, ai, n, aO, aP, aQ, o, aj, ak int32
	var p, al, am, q, an, ao, r, ap, aq, ar, e int32
	var as, aR, aS int64
	_, _, _ = aE, aH, aQ
	at = m.G0
	b = at - 112
	m.G0 = b
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	s = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27635
	aE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	X = d + 6745
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if l2 < 2 {
		goto w
	}
	Y = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, d+124861, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	ar = m.G1
	Fn1615(m, ar+88150, 122, ar+1428)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, n+124861, b+32)
	a = m.M
	goto d
a:
	aI = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Z {
		goto y
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Z + 1
y:
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aK = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		e = aK
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = m.G5
	if 1073741823 < ag {
		e = aL
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	aM = m.G5
	if ah != 0 {
		e = aM
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aN = m.G5
	e = aN
	goto c
j:
	O = 1
	switch l2 + -2 {
	case 0:
		S = O
		B = 0
		goto q
	case 1:
		Q = O
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	av = m.G1
	aw = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, t, av+94045)
	a = m.M
	if aw < 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K != 0 {
		g = K
		goto A
	}
	ax = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[11])))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	g = f
A:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay != 0 {
		goto C
	}
	az = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[11])))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
C:
	if 1 < uint32(l2) {
		c = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aA == 0 {
		ai = l2
		goto o
	}
	z = l2 + 1
	if z == 2 {
		c = g
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+z<<2)))
	if aB == 0 {
		ai = z
		goto o
	}
	c = g
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	goto k
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto m
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto n
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	if B != 0 {
		E = B
		goto K
	}
	aC = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[11])))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	E = i
K:
	if S == 0 {
		c = E
		goto a
	}
	aD = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[11])))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	c = E
	goto a
r:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	S = Q
	B = h
	goto q
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	Q = 0
	goto r
u:
	X = d + 7219
	goto v
w:
	Y = 2
	goto x
}
func Fn1725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, q, as, r, s, C, t, D, u, E, v, F, at, au, G int32
	var av, H, aw, I, f, ax, ay, J, az, aA, aB, w, aC, K, x, L int32
	var N, g, O, P, y, z, Q, A, R, aD, S, aE, T, B, aF, U int32
	var aG, aH, d, aI, V, W, aJ, aK, aL, c, aM, X, aN, h, Y, Z int32
	var i, aa, ab, ac, ad, aO, j, ae, aP, af, aQ, aR, ag, k, aS, aT int32
	var aU, l, ah, ai, n, aj, ak, o, al, am, p, an, ao, ap, e int32
	var aq, aV, aW int64
	_, _, _ = aI, aL, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27635
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = d + 6745
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124861, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ap = m.G1
	Fn1615(m, ap+72352, 228, ap+1428)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+124861, b+32)
	a = m.M
	goto d
a:
	aM = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < X {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = X + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aO = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aO
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = m.G5
	if 1073741823 < ae {
		e = aP
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aQ = m.G5
	if af != 0 {
		e = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = m.G5
	e = aR
	goto c
j:
	K = 1
	switch l2 + -2 {
	case 0:
		P = K
		y = 0
		goto q
	case 1:
		N = K
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	at = m.G1
	au = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, r, at+72443)
	a = m.M
	if au < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		f = G
		goto A
	}
	av = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	f = I
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		ag = l2
		goto o
	}
	w = l2 + 1
	if w == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+w<<2)))
	if aC == 0 {
		ag = w
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	if y != 0 {
		B = y
		goto K
	}
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	B = T
K:
	if P == 0 {
		c = B
		goto a
	}
	aF = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < U {
		goto M
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = U + 1
M:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	c = B
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	P = N
	y = g
	goto q
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	N = 0
	goto r
u:
	V = d + 7219
	goto v
w:
	W = 2
	goto x
}
func Fn1730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, q, as, r, s, C, t, D, u, E, v, F, at, au, G int32
	var av, H, aw, I, f, ax, ay, J, az, aA, aB, w, aC, K, x, L int32
	var N, g, O, P, y, z, Q, A, R, aD, S, aE, T, B, aF, U int32
	var aG, aH, d, aI, V, W, aJ, aK, aL, c, aM, X, aN, h, Y, Z int32
	var i, aa, ab, ac, ad, aO, j, ae, aP, af, aQ, aR, ag, k, aS, aT int32
	var aU, l, ah, ai, n, aj, ak, o, al, am, p, an, ao, ap, e int32
	var aq, aV, aW int64
	_, _, _ = aI, aL, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27635
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = d + 6745
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124861, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ap = m.G1
	Fn1615(m, ap+72291, 287, ap+1428)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+124861, b+32)
	a = m.M
	goto d
a:
	aM = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < X {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = X + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aO = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aO
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = m.G5
	if 1073741823 < ae {
		e = aP
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aQ = m.G5
	if af != 0 {
		e = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = m.G5
	e = aR
	goto c
j:
	K = 1
	switch l2 + -2 {
	case 0:
		P = K
		y = 0
		goto q
	case 1:
		N = K
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	at = m.G1
	au = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, r, at+72443)
	a = m.M
	if au < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		f = G
		goto A
	}
	av = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	f = I
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		ag = l2
		goto o
	}
	w = l2 + 1
	if w == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+w<<2)))
	if aC == 0 {
		ag = w
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	if y != 0 {
		B = y
		goto K
	}
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	B = T
K:
	if P == 0 {
		c = B
		goto a
	}
	aF = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < U {
		goto M
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = U + 1
M:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	c = B
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	P = N
	y = g
	goto q
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	N = 0
	goto r
u:
	V = d + 7219
	goto v
w:
	W = 2
	goto x
}
func Fn1740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, q, as, r, s, C, t, D, u, E, v, F, at, au, G int32
	var av, H, aw, I, f, ax, ay, J, az, aA, aB, w, aC, K, x, L int32
	var N, g, O, P, y, z, Q, A, R, aD, S, aE, T, B, aF, U int32
	var aG, aH, d, aI, V, W, aJ, aK, aL, c, aM, X, aN, h, Y, Z int32
	var i, aa, ab, ac, ad, aO, j, ae, aP, af, aQ, aR, ag, k, aS, aT int32
	var aU, l, ah, ai, n, aj, ak, o, al, am, p, an, ao, ap, e int32
	var aq, aV, aW int64
	_, _, _ = aI, aL, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 69005
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27635
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = d + 6745
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124861, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ap = m.G1
	Fn1615(m, ap+68952, 437, ap+1428)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 69005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+124861, b+32)
	a = m.M
	goto d
a:
	aM = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < X {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = X + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aO = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aO
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = m.G5
	if 1073741823 < ae {
		e = aP
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aQ = m.G5
	if af != 0 {
		e = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = m.G5
	e = aR
	goto c
j:
	K = 1
	switch l2 + -2 {
	case 0:
		P = K
		y = 0
		goto q
	case 1:
		N = K
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	at = m.G1
	au = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, r, at+69005)
	a = m.M
	if au < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		f = G
		goto A
	}
	av = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	f = I
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		ag = l2
		goto o
	}
	w = l2 + 1
	if w == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+w<<2)))
	if aC == 0 {
		ag = w
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	if y != 0 {
		B = y
		goto K
	}
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	B = T
K:
	if P == 0 {
		c = B
		goto a
	}
	aF = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < U {
		goto M
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = U + 1
M:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	c = B
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	P = N
	y = g
	goto q
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	N = 0
	goto r
u:
	V = d + 7219
	goto v
w:
	W = 2
	goto x
}
func Fn1748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, q, as, r, s, C, t, D, u, E, v, F, at, au, G int32
	var av, H, aw, I, f, ax, ay, J, az, aA, aB, w, aC, K, x, L int32
	var N, g, O, P, y, z, Q, A, R, aD, S, aE, T, B, aF, U int32
	var aG, aH, d, aI, V, W, aJ, aK, aL, c, aM, X, aN, h, Y, Z int32
	var i, aa, ab, ac, ad, aO, j, ae, aP, af, aQ, aR, ag, k, aS, aT int32
	var aU, l, ah, ai, n, aj, ak, o, al, am, p, an, ao, ap, e int32
	var aq, aV, aW int64
	_, _, _ = aI, aL, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 11456
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27635
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = d + 6745
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124861, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ap = m.G1
	Fn1615(m, ap+11407, 562, ap+1428)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 11456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+124861, b+32)
	a = m.M
	goto d
a:
	aM = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < X {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = X + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aO = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aO
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = m.G5
	if 1073741823 < ae {
		e = aP
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aQ = m.G5
	if af != 0 {
		e = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = m.G5
	e = aR
	goto c
j:
	K = 1
	switch l2 + -2 {
	case 0:
		P = K
		y = 0
		goto q
	case 1:
		N = K
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	at = m.G1
	au = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, r, at+11456)
	a = m.M
	if au < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		f = G
		goto A
	}
	av = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	f = I
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		ag = l2
		goto o
	}
	w = l2 + 1
	if w == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+w<<2)))
	if aC == 0 {
		ag = w
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	if y != 0 {
		B = y
		goto K
	}
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	B = T
K:
	if P == 0 {
		c = B
		goto a
	}
	aF = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < U {
		goto M
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = U + 1
M:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	c = B
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	P = N
	y = g
	goto q
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	N = 0
	goto r
u:
	V = d + 7219
	goto v
w:
	W = 2
	goto x
}
func Fn2059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, q, av, E, r, s, F, t, G, u, H, v, I, aw, ax int32
	var J, ay, K, az, L, f, aA, w, N, aB, x, aC, O, y, P, Q int32
	var g, R, S, z, A, T, B, U, aD, V, aE, W, C, D, X, d int32
	var aF, Y, Z, aG, aH, aI, c, aJ, aa, aK, h, ab, ac, i, ad, ae int32
	var af, ag, aL, j, ah, aM, ai, aN, aO, aj, k, aP, aQ, aR, l, ak int32
	var al, n, am, an, o, ao, ap, p, aq, ar, as, e int32
	var at, aS, aT int64
	_, _, _ = aF, aI, aR
	au = m.G0
	b = au - 112
	m.G0 = b
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	q = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aS = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 13311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27635
	aF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	Y = d + 6745
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto w
	}
	Z = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, d+124861, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	as = m.G1
	Fn1998(m, as+13100, 117, as+2914)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 13311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, k+124861, b+32)
	a = m.M
	goto d
a:
	aJ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aa {
		goto y
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aa + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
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
	aL = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aL
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = m.G5
	if 1073741823 < ah {
		e = aM
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	aN = m.G5
	if ai != 0 {
		e = aN
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aO = m.G5
	e = aO
	goto c
j:
	O = 1
	switch l2 + -2 {
	case 0:
		S = O
		z = 0
		goto q
	case 1:
		Q = O
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	aw = m.G1
	ax = Fn2049(m, l3, l1+l2<<2, b+64, b+96, l2, r, aw+13311)
	a = m.M
	if ax < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J != 0 {
		f = J
		goto A
	}
	ay = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < K {
		goto B
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = K + 1
B:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	f = L
A:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA != 0 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(E)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		aj = l2
		goto o
	}
	x = l2 + 1
	if x == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+x<<2)))
	if aC == 0 {
		aj = x
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	if z != 0 {
		C = z
		goto K
	}
	aD = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < V {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = V + 1
L:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	C = W
K:
	if S == 0 {
		c = C
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(E)+8))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	c = C
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	S = Q
	z = g
	goto q
z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	Q = 0
	goto r
u:
	Y = d + 7219
	goto v
w:
	Z = 2
	goto x
}
func Fn2060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, q, av, E, r, s, F, t, G, u, H, v, I, aw, ax int32
	var J, ay, K, az, L, f, aA, w, N, aB, x, aC, O, y, P, Q int32
	var g, R, S, z, A, T, B, U, aD, V, aE, W, C, D, X, d int32
	var aF, Y, Z, aG, aH, aI, c, aJ, aa, aK, h, ab, ac, i, ad, ae int32
	var af, ag, aL, j, ah, aM, ai, aN, aO, aj, k, aP, aQ, aR, l, ak int32
	var al, n, am, an, o, ao, ap, p, aq, ar, as, e int32
	var at, aS, aT int64
	_, _, _ = aF, aI, aR
	au = m.G0
	b = au - 112
	m.G0 = b
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	q = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aS = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 12686
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27635
	aF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	Y = d + 6745
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto w
	}
	Z = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, d+124861, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	as = m.G1
	Fn1998(m, as+12478, 145, as+2914)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 12686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, k+124861, b+32)
	a = m.M
	goto d
a:
	aJ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aa {
		goto y
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aa + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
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
	aL = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aL
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = m.G5
	if 1073741823 < ah {
		e = aM
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	aN = m.G5
	if ai != 0 {
		e = aN
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aO = m.G5
	e = aO
	goto c
j:
	O = 1
	switch l2 + -2 {
	case 0:
		S = O
		z = 0
		goto q
	case 1:
		Q = O
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	aw = m.G1
	ax = Fn2049(m, l3, l1+l2<<2, b+64, b+96, l2, r, aw+12686)
	a = m.M
	if ax < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J != 0 {
		f = J
		goto A
	}
	ay = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < K {
		goto B
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = K + 1
B:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	f = L
A:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA != 0 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(E)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		aj = l2
		goto o
	}
	x = l2 + 1
	if x == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+x<<2)))
	if aC == 0 {
		aj = x
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	if z != 0 {
		C = z
		goto K
	}
	aD = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < V {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = V + 1
L:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	C = W
K:
	if S == 0 {
		c = C
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(E)+8))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	c = C
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	S = Q
	z = g
	goto q
z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	Q = 0
	goto r
u:
	Y = d + 7219
	goto v
w:
	Z = 2
	goto x
}
func Fn2546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, q, as, r, s, C, t, D, u, E, v, F, at, au, G int32
	var av, H, aw, I, f, ax, ay, J, az, aA, aB, w, aC, K, x, L int32
	var N, g, O, P, y, z, Q, A, R, aD, S, aE, T, B, aF, U int32
	var aG, aH, d, aI, V, W, aJ, aK, aL, c, aM, X, aN, h, Y, Z int32
	var i, aa, ab, ac, ad, aO, j, ae, aP, af, aQ, aR, ag, k, aS, aT int32
	var aU, l, ah, ai, n, aj, ak, o, al, am, p, an, ao, ap, e int32
	var aq, aV, aW int64
	_, _, _ = aI, aL, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 7765
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27635
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = d + 6745
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124861, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ap = m.G1
	Fn2451(m, ap+7735, 108, ap+3214)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 7765
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+124861, b+32)
	a = m.M
	goto d
a:
	aM = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < X {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = X + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aO = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aO
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = m.G5
	if 1073741823 < ae {
		e = aP
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aQ = m.G5
	if af != 0 {
		e = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = m.G5
	e = aR
	goto c
j:
	K = 1
	switch l2 + -2 {
	case 0:
		P = K
		y = 0
		goto q
	case 1:
		N = K
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	at = m.G1
	au = Fn2537(m, l3, l1+l2<<2, b+64, b+96, l2, r, at+7765)
	a = m.M
	if au < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		f = G
		goto A
	}
	av = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	f = I
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		ag = l2
		goto o
	}
	w = l2 + 1
	if w == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+w<<2)))
	if aC == 0 {
		ag = w
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	if y != 0 {
		B = y
		goto K
	}
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	B = T
K:
	if P == 0 {
		c = B
		goto a
	}
	aF = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < U {
		goto M
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = U + 1
M:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	c = B
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	P = N
	y = g
	goto q
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	N = 0
	goto r
u:
	V = d + 7219
	goto v
w:
	W = 2
	goto x
}
func Fn2619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, q, as, r, s, C, t, D, u, E, v, F, at, au, G int32
	var av, H, aw, I, f, ax, ay, J, az, aA, aB, w, aC, K, x, L int32
	var N, g, O, P, y, z, Q, A, R, aD, S, aE, T, B, aF, U int32
	var aG, aH, d, aI, V, W, aJ, aK, aL, c, aM, X, aN, h, Y, Z int32
	var i, aa, ab, ac, ad, aO, j, ae, aP, af, aQ, aR, ag, k, aS, aT int32
	var aU, l, ah, ai, n, aj, ak, o, al, am, p, an, ao, ap, e int32
	var aq, aV, aW int64
	_, _, _ = aI, aL, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 7765
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27635
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = d + 6745
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124861, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ap = m.G1
	Fn2451(m, ap+7683, 547, ap+3214)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 7765
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+124861, b+32)
	a = m.M
	goto d
a:
	aM = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < X {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = X + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aO = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aO
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = m.G5
	if 1073741823 < ae {
		e = aP
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aQ = m.G5
	if af != 0 {
		e = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = m.G5
	e = aR
	goto c
j:
	K = 1
	switch l2 + -2 {
	case 0:
		P = K
		y = 0
		goto q
	case 1:
		N = K
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	at = m.G1
	au = Fn2537(m, l3, l1+l2<<2, b+64, b+96, l2, r, at+7765)
	a = m.M
	if au < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		f = G
		goto A
	}
	av = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	f = I
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		ag = l2
		goto o
	}
	w = l2 + 1
	if w == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+w<<2)))
	if aC == 0 {
		ag = w
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	if y != 0 {
		B = y
		goto K
	}
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	B = T
K:
	if P == 0 {
		c = B
		goto a
	}
	aF = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < U {
		goto M
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = U + 1
M:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	c = B
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	P = N
	y = g
	goto q
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	N = 0
	goto r
u:
	V = d + 7219
	goto v
w:
	W = 2
	goto x
}
func Fn3374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, N, aw, p, O, y, P, z, Q, A, ax, ay, B, R, C int32
	var S, q, az, aA, aB, D, aC, aD, T, E, F, U, aE, V, W, G int32
	var f, g, aF, aG, aH, aI, X, aJ, aK, Y, H, aL, aM, aN, Z, I int32
	var aO, aa, aP, aQ, c, ab, aR, J, aS, ac, aT, aU, aV, aW, e, ad int32
	var ae, r, s, aX, aY, j, k, af, ag, ah, ai, K, L, d, h, i int32
	var aj, ak, al, l, t, am, an, u, ao, ap, n, v, aZ, a0, a1, w int32
	var aq, ar, x, as, at, au, o int32
	var a2 int64
	_, _ = aB, a1
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	a2 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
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
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto k
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 13924
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+124861, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	au = m.G1
	Fn3199(m, au+13883, 154, au+2677)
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
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 13924
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27635
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, v+124861, b+32)
	a = m.M
	goto c
s:
	n = f + 2
	goto a
t:
	n = f + 3
	goto a
f:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[26])))
	aM = m.Env.PyObject_HasAttrWithError(m, H, aL)
	a = m.M
	switch aM + 1 {
	case 0:
		d = Y
		h = Y
		i = 156
		goto b
	case 1:
		goto u
	default:
	}
	ah = 0
	ai = Fn3351(m, H, aK, ah)
	a = m.M
	if ai != 0 {
		l = ai
		goto v
	}
	K = ah
	L = 159
l:
	d = 0
	h = K
	i = L
b:
	Fn3174(m, h)
	a = m.M
	aj = m.G1
	Fn3199(m, aj+13883, i, aj+2677)
	a = m.M
	if d == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	l = 0
v:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = l
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		o = l
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = l
	goto e
m:
	T = (2 - l2) & 3
	if T == 0 {
		G = l2
		goto w
	}
	E = l2
	F = b + 72 + l2<<2
	U = T
x:
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if aE == 0 {
		n = E
		goto a
	}
	V = E + 1
	W = U + -1
	if W != 0 {
		E = V
		F = F + 4
		U = W
		goto x
	}
	G = V
w:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = G
	g = b + 72 + G<<2
y:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF == 0 {
		n = f
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aG != 0 {
		goto z
	}
	n = f + 1
	goto a
p:
	D = 0
	aC = m.G1
	aD = Fn3314(m, l3, O, b+56, D, b+72, l2, p, aC+13924, D)
	a = m.M
	if aD < D {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	ax = m.G1
	ay = Fn3314(m, l3, O, b+56, A, b+72, l2, p, ax+13924, A)
	a = m.M
	if ay < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
z:
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aH == 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aI == 0 {
		goto t
	}
	X = f + 4
	if X != 2 {
		f = X
		g = g + 16
		goto y
	}
	goto f
u:
	aN = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[27])))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if aa == 0 {
		goto E
	}
	aP = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, I, Z)
	a = m.M
	c = aP
F:
	ab = 157
	if c != 0 {
		goto G
	}
	K = 0
	L = ab
	goto l
E:
	aQ = m.Env.PyObject_GetAttr(m, I, Z)
	a = m.M
	c = aQ
	goto F
G:
	aR = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[28])))
	aS = m.G5
	if J == aS {
		goto H
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	aU = m.G27
	if ac == aU {
		goto n
	}
	if aT&268435456 == 0 {
		goto n
	}
H:
	aV = m.Env.PyNumber_Remainder(m, J, c)
	a = m.M
	e = aV
I:
	if e == 0 {
		K = c
		L = ab
		goto l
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = 158
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	j = Fn3226(m, aY, b+60, -2147483647, r)
	a = m.M
	if j == r {
		d = e
		h = r
		i = s
		goto b
	}
	k = 0
	Fn3234(m, j, k, k)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		d = e
		h = k
		i = s
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		d = e
		h = k
		i = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = e
	h = k
	i = s
	goto b
n:
	aW = m.Env.PyUnicode_Format(m, J, c)
	a = m.M
	e = aW
	goto I
}
func Fn3663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ah, b, ai, u, v, y, w, aj, ak, f, n, al, am, an, o int32
	var z, c, ao, A, ap, B, aq, p, ar, as, at, C, D, au, j, av int32
	var E, aw, F, ax, ay, g, az, G, aA, H, aB, aC, d, aD, aE, aF int32
	var aG, I, J, K, q, L, N, O, aH, aI, aJ, aK, aL, aM, aN, k int32
	var aO, aP, P, Q, R, S, T, r, s, U, V, W, X, h, i, Y int32
	var Z, aa, ab, ac, ad, e, t, ae, af, ag, l int32
	var aQ int64
	_, _, _ = an, at, aL
	x = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	ai = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	if l3 == x {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 8056
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 125320
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+124861, b+16)
	a = m.M
a:
	ag = m.G1
	Fn3457(m, ag+8004, 384, ag+4472)
	a = m.M
	l = 0
b:
	m.G0 = b + 96
	return l
j:
	if j == 0 {
		goto t
	}
	av = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[31])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if F == 0 {
		goto u
	}
	ax = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	g = ax
v:
	if g != 0 {
		goto w
	}
	r = 0
	s = 388
d:
	U = m.G1
	Fn3457(m, U+8004, s, U+4472)
	a = m.M
	h = r
	i = 0
e:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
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
	if h == 0 {
		e = i
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		e = i
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		e = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = i
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		l = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		l = e
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = e
	goto b
x:
	au = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	j = au
	goto j
y:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	ao = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[30])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if B == 0 {
		goto x
	}
	aq = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	j = aq
	goto j
h:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto g
i:
	w = 0
	aj = m.G1
	ak = Fn3584(m, l3, l1+l2<<2, b+80, w, b+76, l2, u, aj+8056, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak < w {
		goto y
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 8056
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 125320
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124861, b+48)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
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
	X = m.G1
	Fn3457(m, X+8004, 392, X+4472)
	a = m.M
	h = d
	i = 0
	goto e
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if K != 0 {
		goto B
	}
	if 1073741823 < q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
C:
	h = d
	i = c
	goto e
t:
	J = m.G1
	Fn3457(m, J+8004, 387, J+4472)
	a = m.M
	e = 0
	goto c
u:
	ay = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	g = ay
	goto v
w:
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if H == 0 {
		goto D
	}
	aB = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = aB
E:
	if d != 0 {
		goto F
	}
	r = 0
	s = 389
	goto d
D:
	aC = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = aC
	goto E
F:
	aD = m.G18
	if d == aD {
		goto o
	}
	aE = m.G17
	if d == aE {
		goto o
	}
	aF = m.G5
	if d != aF {
		goto G
	}
o:
	aG = m.G18
	K = base.B2i32(d == aG)
	goto n
G:
	I = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= I {
		K = I
		goto n
	}
	r = d
	s = 390
	goto d
B:
	if 1073741823 < q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
H:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if N == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O != 0 {
		goto J
	}
I:
	aH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = m.G1
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, aI+65850, b)
	a = m.M
	goto l
J:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[33])))
	k = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, aN)
	a = m.M
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	P = m.Env.PyObject_VectorcallMethod(m, aP, b+80, int32(-2147483644), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if P != 0 {
		h = d
		i = P
		goto e
	}
	r = d
	s = 392
	goto d
}
func Fn3728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, q, b, aQ, aR, L, aS, aT, aU, aV, N, x, aW, O, aX, aY int32
	var f, p, P, aZ, Q, a0, R, a1, a2, y, S, T, a3, U, z, a4 int32
	var V, a5, a6, h, W, X, Y, Z, j, r, a7, a8, aa, ab, ac, s int32
	var a9, ad, t, ae, af, ag, ba, i, A, g, bb, ah, bc, B, ai, C int32
	var aj, ak, D, E, al, k, F, am, an, bd, be, bf, l, ao, ap, aq int32
	var ar, as, at, n, au, av, u, aw, ax, ay, G, bg, az, bh, bi, o int32
	var bj, aA, aB, aC, aD, aE, aF, aG, bk, bl, bm, bn, bo, bp, bq, aH int32
	var H, aI, aJ, I, aK, br, aL, v, aM, aN, c, d, e, J, bs, aO int32
	var w, K int32
	_ = bo
	aP = m.G0
	q = aP - 16
	m.G0 = q
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aQ {
	case 0:
		goto r
	case 1:
		goto s
	default:
		K = 0
	}
h:
	m.G0 = q + 16
	return K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3484(m, l0)
	a = m.M
	K = w
	goto h
a:
	Fn3438(m, e)
	a = m.M
	Fn3438(m, c)
	a = m.M
	J = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bs == J {
		w = J
		goto c
	}
	aO = m.G1
	Fn3599(m)
	a = m.M
	Fn3457(m, aO+54231, d, aO+4472)
	a = m.M
	w = J
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	if u == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	ay = 0
	G = 1018
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = m.Env.PyObject_Size(m, bg)
	a = m.M
	if az == -1 {
		c = n
		d = G
		e = ay
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az <= bh {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn3601(m, bi, -1, 1)
	a = m.M
	if o == 0 {
		c = n
		d = G
		e = ay
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = Fn3676(m, o, bj)
	a = m.M
	if 0 <= aA {
		goto t
	}
	c = n
	d = G
	e = o
	goto a
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		w = aq
		goto c
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	w = as
	goto c
k:
	am = m.T0[F].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if am != 0 {
		at = al
		n = k
		au = am
		av = F
		goto i
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		l = k
		goto d
	}
	bd = m.G25
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn3495(m, an, be)
	a = m.M
	if bf != 0 {
		goto u
	}
	c = k
	d = 1017
	e = 0
	goto a
f:
	bb = m.G14
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if A != bb {
		goto v
	}
	if ah <= i {
		l = g
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = *(*int32)(unsafe.Add(a, uint32(bc+i<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if ai < 1073741824 {
		ak = ai
		D = B
		goto l
	}
	E = B
m:
	at = i + 1
	n = g
	au = E
	av = 0
	goto i
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	if l2 != 0 {
		goto w
	}
	c = t
	d = 1020
	e = ae
	goto a
r:
	aR = m.G5
	if l2 == aR {
		goto x
	}
	L = 0
	if l2 == L {
		goto y
	}
	aS = m.G1
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+36591)
	a = m.M
y:
	c = L
	d = 1014
	e = 0
	goto a
x:
	aV = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[35])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if O == 0 {
		goto z
	}
	aX = m.T0[O].(func(*base.Module, int32, int32) int32)(m, x, N)
	a = m.M
	f = aX
A:
	p = 0
	P = 1015
	if f != 0 {
		goto B
	}
	c = 0
	d = P
	e = p
	goto a
z:
	aY = m.Env.PyObject_GetAttr(m, x, N)
	a = m.M
	f = aY
	goto A
B:
	aZ = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[36])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if R == 0 {
		goto C
	}
	a1 = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	y = a1
D:
	if y != 0 {
		goto E
	}
	c = 0
	d = P
	e = f
	goto a
C:
	a2 = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	y = a2
	goto D
E:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	a3 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[37])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if V == 0 {
		goto F
	}
	a5 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, z, U)
	a = m.M
	h = a5
G:
	W = 1016
	if h != 0 {
		goto H
	}
	c = 0
	d = W
	e = p
	goto a
F:
	a6 = m.Env.PyObject_GetAttr(m, z, U)
	a = m.M
	h = a6
	goto G
H:
	X = m.Env.PyObject_Size(m, h)
	a = m.M
	if X == -1 {
		c = h
		d = W
		e = p
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = m.G14
	if r == a7 {
		goto I
	}
	a8 = m.G13
	if r != a8 {
		goto J
	}
I:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		i = aa
		A = r
		g = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
	i = aa
	A = r
	g = j
	goto f
J:
	ac = 1017
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s == 0 {
		c = 0
		d = ac
		e = p
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+112))
	if ad == 0 {
		c = s
		d = ac
		e = p
		goto a
	}
	al = -1
	k = s
	F = ad
	goto k
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ag != 0 {
		al = af
		k = t
		F = ag
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = af
	A = ba
	g = t
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(D))) = ak + 1
	E = D
	goto m
v:
	if ah <= i {
		l = g
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+i<<2+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		E = C
		goto m
	}
	ak = aj
	D = C
	goto l
u:
	m.Env.PyErr_Clear(m)
	a = m.M
	l = k
	goto d
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		aL = I
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aK + 1
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = br
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = aL
	goto h
t:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if aA == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if aF == 0 {
		goto L
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG != 0 {
		goto M
	}
L:
	bk = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	bl = m.G1
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, bl+65850, q)
	a = m.M
q:
	c = n
	d = 1019
	e = 0
	goto a
N:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
M:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[33])))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, aD, bq)
	a = m.M
	if aH != 0 {
		goto N
	}
	goto q
	goto q
}
func Fn4110(m *base.Module) int32 {
	a := m.M
	var al, b, r, am, s, an, d, t, u, ao, v, e, ap, aq, w, x int32
	var ar, y, z, A, as, B, C, at, D, E, F, au, G, f, av, H int32
	var g, aw, ax, I, h, ay, az, J, i, aA, aB, K, j, aC, aD, L int32
	var k, aE, aF, N, l, aG, aH, O, P, aI, Q, aJ, aK, R, S, aL int32
	var T, aM, aN, U, n, aO, aP, aQ, V, W, aR, X, Y, Z, aS, aa int32
	var ab, o, aT, aU, ac, c, aV, aW, aX, aY, ad, ae, aZ, af, p, a0 int32
	var a1, ag, a2, a3, ah, a4, a5, ai, q, aj, ak int32
	var a6, a7, a8 int64
	al = m.G0
	b = al - 16
	m.G0 = b
	r = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39]))) = s
	if s == 0 {
		goto a
	}
	an = m.G1
	d = m.G5
	t = m.Env.PySlice_New(m, d, d, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[40]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[42]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	y = m.G5
	z = m.Env.PySlice_New(m, y, ar, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[50])))
	D = m.G5
	E = m.Env.PySlice_New(m, at, D, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[51]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	a6 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	J = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62]))) = J
	if J == 0 {
		goto a
	}
	i = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65]))) = K
	if K == 0 {
		goto a
	}
	j = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68]))) = L
	if L == 0 {
		goto a
	}
	k = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[76]))) = Q
	if Q == 0 {
		goto a
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = m.G1
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[77]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	T = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[79]))) = T
	if T == 0 {
		goto a
	}
	aM = m.G52
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = m.G1
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[80]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	aQ = m.G5
	V = m.Env.PySlice_New(m, aO, aP, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[82])))
	X = m.G5
	Y = m.Env.PySlice_New(m, aR, X, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[83]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[84])))
	aa = m.G5
	ab = m.Env.PySlice_New(m, aS, aa, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[85]))) = ab
	if ab == 0 {
		goto a
	}
	o = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88]))) = ac
	if ac == 0 {
		goto a
	}
	c = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	ad = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[94]))) = af
	if af == 0 {
		goto a
	}
	p = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97]))) = ag
	if ag == 0 {
		goto a
	}
	a2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = m.G1
	ah = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[98]))) = ah
	if ah == 0 {
		goto a
	}
	a4 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = m.G1
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[99]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	aj = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102]))) = aj
	if aj != 0 {
		ak = 0
		goto b
	}
a:
	ak = -1
b:
	m.G0 = b + 16
	return ak
}
func Fn4370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ak, b, al, q, r, u, am, an, f, k, ao, ap, aq, l, v int32
	var c, w, x, ar, as, e, y, z, A, B, C, at, au, av, aw, ax int32
	var n, ay, az, aA, D, E, aB, aC, i, F, G, H, aD, I, aE, aF int32
	var s, aG, aH, J, aI, K, aJ, aK, aL, aM, d, L, N, aN, aO, O int32
	var o, P, aP, aQ, aR, Q, p, R, S, aS, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, g, h, ai, aj, j int32
	var aT int64
	_, _, _ = aq, ax, aA
	t = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	al = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	if l3 == t {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 67256
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 125320
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+124861, b+16)
	a = m.M
a:
	aa = m.G1
	Fn4121(m, aa+67238, 1491, aa+3506)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
d:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		j = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto c
b:
	ah = m.G1
	Fn4121(m, ah+67238, 1492, ah+3506)
	a = m.M
	g = 0
	h = c
	goto d
i:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4121(m, ae+67238, 1492, ae+3506)
	a = m.M
	ag = 0
	if af != 0 {
		g = ag
		h = af
		goto d
	}
	j = ag
	goto c
j:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto b
	}
	ad = e
	goto i
t:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[47])))
	i = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	if i == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	I = b + 84
	aE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[106])))
	aF = m.G27
	s = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aE != s {
		goto u
	}
	J = 24
v:
	aI = m.G27
	K = *(*int32)(unsafe.Add(a, uint32(aI+J)))
	if K == 0 {
		goto l
	}
	aJ = m.G27
	aK = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, I, -2147483646, 0)
	a = m.M
	d = aK
w:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G14
	if aN != aO {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= o {
		goto n
	}
	if o <= O>>1 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + 1
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aP+o<<2))) = d
e:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		h = c
		goto d
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
	h = c
	goto d
z:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
A:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	e = m.Env.PyObject_VectorcallMethod(m, as, b+80, int32(-2147483647), x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto p
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if B == 0 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C != 0 {
		goto t
	}
B:
	at = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = m.G1
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, au+65850, b)
	a = m.M
	goto j
g:
	if l2 != 1 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto f
h:
	am = m.G1
	an = Fn4214(m, l3, l1+l2<<2, b+80, b+76, l2, q, am+67256)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < 0 {
		goto z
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 67256
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 125320
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, k+124861, b+48)
	a = m.M
	goto a
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
l:
	aL = m.G27
	aM = m.Env.PyObject_VectorcallDict(m, aL, I, int32(-2147483646), int32(0))
	a = m.M
	d = aM
	goto w
u:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+85)))
	if aG&8 == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)+28))
	J = aH
	goto v
q:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U == 0 {
		ad = d
		goto i
	}
	goto b
n:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto e
	}
	goto q
x:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Q = 0
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+80, int32(-2147483646), Q)
	a = m.M
	if p == Q {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
}
func Fn4408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ar, b, as, v, w, B, at, au, f, p, av, aw, ax, q, C int32
	var c, ay, D, az, E, aA, r, aB, aC, aD, F, G, aE, e, aF, aG int32
	var aH, aI, H, I, J, K, aJ, L, aK, N, aL, aM, d, s, aN, O int32
	var P, Q, k, x, R, S, t, aO, T, U, V, aP, aQ, aR, y, aS int32
	var aT, W, X, aU, aV, aW, g, Y, Z, aa, ab, aX, aY, u, ac, ad int32
	var ae, af, ag, ah, ai, aj, h, i, ak, al, j, am, z, an, l, n int32
	var ao, ap, aq, o int32
	var aZ int64
	_, _ = ax, aD
	A = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	as = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == A {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 45164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+124861, b)
	a = m.M
a:
	aq = m.G1
	Fn4121(m, aq+45146, 1735, aq+3506)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
l:
	if e != 0 {
		goto v
	}
	j = 1736
c:
	am = m.G1
	Fn4121(m, am+45146, j, am+3506)
	a = m.M
	z = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an == z {
		o = z
		goto e
	}
	l = an
	n = z
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		o = n
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		o = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
	goto e
w:
	aE = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	e = aE
	goto l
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
g:
	ay = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if E == 0 {
		goto w
	}
	aA = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	e = aA
	goto l
j:
	if l2 != 1 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto g
k:
	at = m.G1
	au = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, v, at+45164)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < 0 {
		goto x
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 45164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+124861, b+32)
	a = m.M
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto k
v:
	aF = m.G18
	if e == aF {
		goto n
	}
	aG = m.G17
	if e == aG {
		goto n
	}
	aH = m.G5
	if e != aH {
		goto A
	}
n:
	aI = m.G18
	I = base.B2i32(e == aI)
B:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if I == 0 {
		goto C
	}
	aJ = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[108])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if N == 0 {
		goto D
	}
	aL = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	d = aL
E:
	if d != 0 {
		goto F
	}
	j = 1737
	goto c
f:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		j = h
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = h
	goto c
A:
	H = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= H {
		I = H
		goto B
	}
	h = 1736
	i = e
	goto f
d:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		l = c
		n = ah
		goto m
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	l = c
	n = aj
	goto m
p:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
C:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
G:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483647), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if u != 0 {
		goto H
	}
	j = 1739
	goto c
D:
	aM = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	d = aM
	goto E
F:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+84))
	O = aN & 96
	if O == 32 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if P == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if Q == 0 {
		goto h
	}
	k = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if k != 0 {
		goto I
	}
	h = 1737
	i = d
	goto f
b:
	if 0 <= g {
		goto J
	}
	h = 1737
	i = d
	goto f
h:
	t = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if t == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aO == 0 {
		goto r
	}
	T = -1
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if U == 0 {
		y = T
		goto s
	}
	V = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if V < 0 {
		goto K
	}
	y = V + -1
s:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, d, y, 0)
	a = m.M
	g = aT
	goto b
I:
	x = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, d, k, 0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		g = x
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		g = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = x
	goto b
r:
	if O != 32 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if W == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X == 0 {
		goto i
	}
	aU = Fn4409(m, d, X, -1)
	a = m.M
	g = aU
	goto b
K:
	aP = m.G34
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_ExceptionMatches(m, aQ)
	a = m.M
	if aR == 0 {
		h = 1737
		i = d
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = T
	goto s
i:
	aV = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	aW = Fn4410(m, d, aV)
	a = m.M
	g = aW
	goto b
J:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z == 0 {
		ag = d
		goto p
	}
	goto d
H:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto d
	}
	ag = u
	goto p
}
func Fn5356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, s, t, y, ao, ap, f, k, aq, ar, as, l, z int32
	var c, g, at, au, av, n, aw, ax, ay, A, B, C, D, E, o, u int32
	var az, aA, aB, F, G, aC, aD, d, H, I, J, K, aE, aF, p, L int32
	var v, N, O, P, Q, R, aG, S, aH, T, aI, aJ, aK, aL, U, V int32
	var q, e, aM, W, aN, X, aO, aP, Y, r, Z, aQ, aa, aR, ab, aS int32
	var aT, aU, aV, ac, ad, ae, af, ag, h, ah, ai, aj, w, i, ak, al int32
	var j int32
	var aW int64
	_, _ = as, ay
	x = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	an = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == x {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125320
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124861, b)
	a = m.M
a:
	ai = m.G1
	Fn5316(m, ai+88977, 13, ai+3034)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
d:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		j = i
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto c
f:
	aj = m.G1
	Fn5316(m, aj+88977, 14, aj+3034)
	a = m.M
	w = 0
	if c == w {
		j = w
		goto c
	}
	i = w
	goto d
p:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	D = b + 68
	E = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	if u != az {
		goto r
	}
	F = 24
s:
	G = *(*int32)(unsafe.Add(a, uint32(o+F)))
	if G == 0 {
		goto j
	}
	aC = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, D, -2147483646, 0)
	a = m.M
	d = aC
t:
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
	if d == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
u:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aF, b+64, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto g
	}
	v = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		O = v
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto g
	}
	O = N
v:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if p == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aG = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[114])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if T == 0 {
		goto w
	}
	aI = m.G5
	aJ = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, aI)
	a = m.M
	U = aJ
x:
	V = 0
	if V <= U {
		goto y
	}
	h = 16
b:
	ah = m.G1
	Fn5316(m, ah+88977, h, ah+3034)
	a = m.M
	i = V
	goto d
z:
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto p
	}
	at = m.G1
	au = m.G6
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.Env.PyErr_SetString(m, av, at+51400)
	a = m.M
	goto f
h:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	c = l
	goto e
i:
	ao = m.G1
	ap = Fn5357(m, l3, l1+l2<<2, b+64, b+60, l2, s, ao+94045)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < 0 {
		goto z
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125320
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+124861, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto i
j:
	aD = m.Env.PyObject_VectorcallDict(m, o, D, int32(-2147483646), int32(0))
	a = m.M
	d = aD
	goto t
r:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+85)))
	if aA&8 == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)+28))
	F = aB
	goto s
w:
	aK = m.G5
	aL = m.Env.PyObject_SetAttr(m, c, S, aK)
	a = m.M
	U = aL
	goto x
y:
	q = 17
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		h = q
		goto b
	}
	aM = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[115])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aN)+76))
	if X == 0 {
		goto B
	}
	aO = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, e)
	a = m.M
	Y = aO
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y < 0 {
		goto D
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[116])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if ab == 0 {
		goto E
	}
	aS = m.G5
	aT = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, aS)
	a = m.M
	ac = aT
F:
	if 0 <= ac {
		goto G
	}
	h = 18
	goto b
B:
	aP = m.Env.PyObject_SetAttr(m, c, W, e)
	a = m.M
	Y = aP
	goto C
D:
	if 1073741823 < r {
		h = q
		goto b
	}
	ag = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		h = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = q
	goto b
E:
	aU = m.G5
	aV = m.Env.PyObject_SetAttr(m, c, aa, aU)
	a = m.M
	ac = aV
	goto F
G:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto d
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto d
}
func Fn5555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, at, b, w, x, y, J, z, K, A, L, au, av, N, aw, O int32
	var ax, P, c, Q, ay, R, az, S, d, aA, B, aB, C, aC, D, T int32
	var E, U, F, V, aD, h, aE, W, aF, G, i, aG, aH, aI, e, f int32
	var aJ, aK, aL, j, k, X, Y, l, Z, aa, n, ab, ac, o, ad, ae int32
	var p, af, ag, H, q, aM, aN, aO, r, ah, ai, s, aj, ak, t, al int32
	var am, u, an, ao, v, ap, aq, ar, g int32
	var as, aP, aQ, aR int64
	_, _ = aI, aO
	I = 0
	at = m.G0
	b = at - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	w = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == I {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 26331
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, i+124861, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ar = m.G1
	Fn5410(m, ar+26304, 276, ar+2478)
	a = m.M
	g = 0
c:
	m.G0 = b + 128
	return g
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 26331
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27635
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+124861, b+32)
	a = m.M
	goto d
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = Fn5556(m, aJ, aK, aL, f, e)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		g = j
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		g = j
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		g = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = j
	goto c
n:
	if l2 != 3 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	aD = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	if h < 1073741824 {
		goto x
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
r:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	e = G
	f = G
	goto a
o:
	au = m.G1
	av = Fn5520(m, l3, l1+l2<<2, b+64, b+96, l2, x, au+26331)
	a = m.M
	if av < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N != 0 {
		c = N
		goto y
	}
	aw = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < O {
		goto z
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = O + 1
z:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	c = P
y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q != 0 {
		d = Q
		goto A
	}
	ay = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < R {
		goto B
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = R + 1
B:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	d = S
A:
	if 2 < uint32(l2) {
		e = d
		f = c
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aA != 0 {
		goto C
	}
	H = l2
	goto i
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto o
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto p
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto q
C:
	B = l2 + 1
	if B == 3 {
		e = d
		f = c
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aB == 0 {
		H = B
		goto i
	}
	C = l2 + 2
	if C == 3 {
		e = d
		f = c
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aC == 0 {
		H = C
		goto i
	}
	e = d
	f = c
	goto a
x:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	if h == 1073741823 {
		goto r
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = h + 2
	goto r
}
func Fn6162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, au, b, r, av, aw, G, H, ax, ay, az, aA, I, w, aB, J int32
	var aC, aD, c, x, K, aE, aF, p, L, s, N, aG, O, aH, aI, aJ int32
	var y, t, P, Q, R, S, aK, T, aL, u, U, V, aM, l, W, aN int32
	var X, z, aO, Y, A, aP, Z, B, aQ, aa, aR, aS, d, ab, ac, aT int32
	var aU, ad, aV, ae, aW, aX, aY, aZ, a0, o, af, ag, ah, ai, aj, ak int32
	var al, C, e, a1, a2, am, a3, an, a4, a5, a6, a7, ao, a8, q, ap int32
	var aq, ar, as, a9, ba, bb, bc, bd, be, j, D, bf, bg, bh, bi, n int32
	var bj, bk, f, g, h, i, E, bl, at, v, F int32
	k = 0
	au = m.G0
	b = au - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch av {
	case 0:
		goto n
	case 1:
		goto o
	default:
		F = k
	}
f:
	m.G0 = b + 32
	return F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5713(m, l0)
	a = m.M
	F = v
	goto f
a:
	Fn5650(m, h)
	a = m.M
	Fn5650(m, g)
	a = m.M
	E = 0
	bl = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if bl == E {
		v = E
		goto b
	}
	at = m.G1
	Fn6048(m)
	a = m.M
	Fn5700(m, at+54161, i, at+3818)
	a = m.M
	v = E
	goto b
o:
	if l2 != 0 {
		goto p
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	Fn6014(m, l, b+8, b+4, b)
	a = m.M
	Fn6011(m, l, b+20, b+16, b+12)
	a = m.M
	aN = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if Y == W {
		goto q
	}
	A = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, z, X)
	a = m.M
	if A == 0 {
		D = A
		goto d
	}
	e = A
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = m.G14
	if a1 != a2 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if am <= a3>>1 {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+an<<2)))
	ao = a5
u:
	q = ao
v:
	if q == 0 {
		D = e
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn6015(m, l, a9, ba, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5725(m, l, bc, bd, be)
	a = m.M
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = l
	g = j
	h = j
	i = 3024
	goto a
n:
	aw = m.G5
	if l2 == aw {
		goto w
	}
	G = 3020
	H = 0
	if l2 != 0 {
		goto x
	}
	f = l1
	g = 0
	h = H
	i = G
	goto a
w:
	aA = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[120])))
	w = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if J == 0 {
		goto y
	}
	aC = m.T0[J].(func(*base.Module, int32, int32) int32)(m, w, I)
	a = m.M
	c = aC
z:
	x = 3022
	if c != 0 {
		goto A
	}
	K = 0
	f = l1
	g = K
	h = K
	i = x
	goto a
x:
	ax = m.G1
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+36591)
	a = m.M
	f = l1
	g = 0
	h = H
	i = G
	goto a
y:
	aD = m.Env.PyObject_GetAttr(m, w, I)
	a = m.M
	c = aD
	goto z
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G14
	p = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aE != aF {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= s {
		goto i
	}
	if s <= L>>1 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aG+s<<2))) = p
c:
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
	aK = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < T {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = T + 1
D:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aM = m.G5
	F = aM
	goto f
B:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	y = 0
	t = m.Env.PyObject_VectorcallMethod(m, aJ, b+24, int32(-2147483646), y)
	a = m.M
	if t == y {
		f = l1
		g = y
		h = c
		i = x
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
i:
	O = 0
	aH = m.Env.PyList_Append(m, c, p)
	a = m.M
	if O <= aH {
		goto c
	}
	f = l1
	g = O
	h = c
	i = x
	goto a
d:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn6015(m, l, bf, bg, bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5650(m, bi)
	a = m.M
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn5650(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5650(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	f = l
	g = D
	h = n
	i = 3026
	goto a
q:
	C = m.Env.PyObject_GetAttr(m, z, X)
	a = m.M
	if C == 0 {
		D = C
		goto d
	}
	e = C
	goto r
p:
	aP = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[120])))
	B = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if aa == 0 {
		goto E
	}
	aR = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, B, Z)
	a = m.M
	d = aR
F:
	ab = 3026
	ac = 0
	if d != 0 {
		goto G
	}
	f = l1
	g = ac
	h = 0
	i = ab
	goto a
E:
	aS = m.Env.PyObject_GetAttr(m, B, Z)
	a = m.M
	d = aS
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G14
	if aT != aU {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad <= aV>>1 {
		goto I
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+ae<<2)))
	o = aX
k:
	if o == 0 {
		f = l1
		g = ac
		h = d
		i = ab
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		v = aj
		goto b
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	v = al
	goto b
H:
	a0 = Fn6163(m, d)
	a = m.M
	o = a0
	goto k
I:
	aY = m.G1
	aZ = Fn6157(m, aY+1000332, d)
	a = m.M
	o = aZ
	goto k
s:
	a8 = Fn6163(m, e)
	a = m.M
	q = a8
	goto v
t:
	a6 = m.G1
	a7 = Fn6157(m, a6+1000332, e)
	a = m.M
	ao = a7
	goto u
}
func Fn6168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, au, b, r, av, aw, G, H, ax, ay, az, aA, I, w, aB, J int32
	var aC, aD, c, x, K, aE, aF, p, L, s, N, aG, O, aH, aI, aJ int32
	var y, t, P, Q, R, S, aK, T, aL, u, U, V, aM, l, W, aN int32
	var X, z, aO, Y, A, aP, Z, B, aQ, aa, aR, aS, d, ab, ac, aT int32
	var aU, ad, aV, ae, aW, aX, aY, aZ, a0, o, af, ag, ah, ai, aj, ak int32
	var al, C, e, a1, a2, am, a3, an, a4, a5, a6, a7, ao, a8, q, ap int32
	var aq, ar, as, a9, ba, bb, bc, bd, be, j, D, bf, bg, bh, bi, n int32
	var bj, bk, f, g, h, i, E, bl, at, v, F int32
	k = 0
	au = m.G0
	b = au - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch av {
	case 0:
		goto n
	case 1:
		goto o
	default:
		F = k
	}
f:
	m.G0 = b + 32
	return F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5713(m, l0)
	a = m.M
	F = v
	goto f
a:
	Fn5650(m, h)
	a = m.M
	Fn5650(m, g)
	a = m.M
	E = 0
	bl = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if bl == E {
		v = E
		goto b
	}
	at = m.G1
	Fn6048(m)
	a = m.M
	Fn5700(m, at+54161, i, at+3818)
	a = m.M
	v = E
	goto b
o:
	if l2 != 0 {
		goto p
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	Fn6014(m, l, b+8, b+4, b)
	a = m.M
	Fn6011(m, l, b+20, b+16, b+12)
	a = m.M
	aN = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	z = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if Y == W {
		goto q
	}
	A = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, z, X)
	a = m.M
	if A == 0 {
		D = A
		goto d
	}
	e = A
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = m.G14
	if a1 != a2 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if am <= a3>>1 {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+an<<2)))
	ao = a5
u:
	q = ao
v:
	if q == 0 {
		D = e
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn6015(m, l, a9, ba, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5725(m, l, bc, bd, be)
	a = m.M
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = l
	g = j
	h = j
	i = 3045
	goto a
n:
	aw = m.G5
	if l2 == aw {
		goto w
	}
	G = 3041
	H = 0
	if l2 != 0 {
		goto x
	}
	f = l1
	g = 0
	h = H
	i = G
	goto a
w:
	aA = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[120])))
	w = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if J == 0 {
		goto y
	}
	aC = m.T0[J].(func(*base.Module, int32, int32) int32)(m, w, I)
	a = m.M
	c = aC
z:
	x = 3043
	if c != 0 {
		goto A
	}
	K = 0
	f = l1
	g = K
	h = K
	i = x
	goto a
x:
	ax = m.G1
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+36591)
	a = m.M
	f = l1
	g = 0
	h = H
	i = G
	goto a
y:
	aD = m.Env.PyObject_GetAttr(m, w, I)
	a = m.M
	c = aD
	goto z
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G14
	p = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aE != aF {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= s {
		goto i
	}
	if s <= L>>1 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aG+s<<2))) = p
c:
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
	aK = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < T {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = T + 1
D:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aM = m.G5
	F = aM
	goto f
B:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	y = 0
	t = m.Env.PyObject_VectorcallMethod(m, aJ, b+24, int32(-2147483646), y)
	a = m.M
	if t == y {
		f = l1
		g = y
		h = c
		i = x
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
i:
	O = 0
	aH = m.Env.PyList_Append(m, c, p)
	a = m.M
	if O <= aH {
		goto c
	}
	f = l1
	g = O
	h = c
	i = x
	goto a
d:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn6015(m, l, bf, bg, bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5650(m, bi)
	a = m.M
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn5650(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5650(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	f = l
	g = D
	h = n
	i = 3047
	goto a
q:
	C = m.Env.PyObject_GetAttr(m, z, X)
	a = m.M
	if C == 0 {
		D = C
		goto d
	}
	e = C
	goto r
p:
	aP = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[120])))
	B = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if aa == 0 {
		goto E
	}
	aR = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, B, Z)
	a = m.M
	d = aR
F:
	ab = 3047
	ac = 0
	if d != 0 {
		goto G
	}
	f = l1
	g = ac
	h = 0
	i = ab
	goto a
E:
	aS = m.Env.PyObject_GetAttr(m, B, Z)
	a = m.M
	d = aS
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G14
	if aT != aU {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad <= aV>>1 {
		goto I
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+ae<<2)))
	o = aX
k:
	if o == 0 {
		f = l1
		g = ac
		h = d
		i = ab
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		v = aj
		goto b
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	v = al
	goto b
H:
	a0 = Fn6163(m, d)
	a = m.M
	o = a0
	goto k
I:
	aY = m.G1
	aZ = Fn6157(m, aY+1000332, d)
	a = m.M
	o = aZ
	goto k
s:
	a8 = Fn6163(m, e)
	a = m.M
	q = a8
	goto v
t:
	a6 = m.G1
	a7 = Fn6157(m, a6+1000332, e)
	a = m.M
	ao = a7
	goto u
}
func Fn6230(m *base.Module) int32 {
	a := m.M
	var L, b, s, d, g, N, O, P, Q, R, S, T, t, h, U, V int32
	var W, X, Y, Z, u, i, aa, ab, ac, ad, ae, af, v, j, ag, ah int32
	var ai, aj, ak, al, w, k, am, an, ao, ap, aq, x, l, ar, as, at int32
	var au, av, y, n, aw, ax, ay, az, aA, z, c, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, A, aO, aP, aQ, aR, aS, p, aT int32
	var aU, aV, aW, aX, aY, aZ, B, e, a0, a1, a2, a3, a4, a5, a6, C int32
	var D, a7, a8, a9, ba, E, f, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var F, G, H, q, I, r, J, K, o int32
	var bk, bl int64
	L = m.G0
	b = L - 160
	m.G0 = b
	s = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		o = s
		goto b
	}
	g = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	t = Fn6246(m, b+44, b+48, R, S, T, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	bk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(bk, int64(32))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	u = Fn6246(m, b+40, b+48, X, Y, Z, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	v = Fn6246(m, b+36, b+48, ad, ae, af, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	w = Fn6246(m, b+32, b+48, aj, ak, al, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	x = Fn6246(m, b+28, b+48, ao, ap, aq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	y = Fn6246(m, b+24, b+48, at, au, av, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	z = Fn6246(m, b+20, b+48, ay, az, aA, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158]))) = z
	if z == 0 {
		goto a
	}
	c = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	bl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bl
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	B = Fn6246(m, b+16, b+48, aY, aX, aW, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	E = Fn6246(m, b+12, b+48, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188]))) = E
	if E == 0 {
		goto a
	}
	f = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	F = Fn6246(m, b+8, b+48, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195]))) = F
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		o = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	q = 0
	if H == q {
		K = q
		goto c
	}
	o = q
b:
	m.G0 = b + 160
	return o
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = K
	goto b
a:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		o = s
		goto b
	}
	r = -1
	J = I + r
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		o = r
		goto b
	}
	K = r
	goto c
}
func Fn6697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, ap, s, t, C, u, aq, ar, g, j, as, at, au, k int32
	var D, v, h, av, aw, ax, l, ay, az, aA, E, F, G, H, I, n int32
	var w, aB, aC, aD, J, K, aE, aF, e, L, N, O, P, aG, aH, c int32
	var Q, x, R, S, T, aI, aJ, aK, U, V, W, y, z, o, X, d int32
	var Y, aL, aM, Z, aa, aN, p, ab, ac, ad, ae, af, ag, ah, ai, aO int32
	var A, q, aj, ak, al, f, r, am, an, i int32
	var aP int64
	_, _ = au, aA
	B = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ap = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == B {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 99904
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125320
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+124861, b)
	a = m.M
a:
	ak = m.G1
	Fn6546(m, ak+99833, 354, ak+2985)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		i = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		i = f
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = f
	goto c
k:
	f = 0
	goto b
e:
	al = m.G1
	Fn6546(m, al+99833, 355, al+2985)
	a = m.M
	goto k
s:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	H = b + 68
	I = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[197])))
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[198])))
	if w != aB {
		goto u
	}
	J = 24
v:
	K = *(*int32)(unsafe.Add(a, uint32(n+J)))
	if K == 0 {
		goto l
	}
	aE = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, H, -2147483646, 0)
	a = m.M
	e = aE
w:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if e == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
x:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aH, b+64, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto f
	}
	x = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		S = x
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto f
	}
	S = R
y:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if c == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G14
	if aI != aJ {
		goto n
	}
	aK = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if aK == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto z
	}
	d = c
g:
	Y = 0
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[200])))
	Z = m.Env.PySequence_Contains(m, d, aM)
	a = m.M
	if Y <= Z {
		goto A
	}
	ah = 356
B:
	ai = m.G1
	Fn6546(m, ai+99833, ah, ai+2985)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aO
	q = Y
C:
	if 1073741823 < A {
		f = q
		goto b
	}
	aj = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		f = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	goto b
D:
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
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto s
	}
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+51400)
	a = m.M
	goto e
i:
	if l2 != 1 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	v = k
	goto h
j:
	u = 0
	aq = m.G1
	ar = Fn6648(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, aq+99904, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar < u {
		goto D
	}
	if l2 != 0 {
		v = g
		goto h
	}
	if g != 0 {
		v = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 99904
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125320
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, j+124861, b+32)
	a = m.M
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto j
l:
	aF = m.Env.PyObject_VectorcallDict(m, n, H, int32(-2147483646), int32(0))
	a = m.M
	e = aF
	goto w
u:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aC&8 == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)+28))
	J = aD
	goto v
G:
	if 1073741823 < y {
		goto o
	}
	af = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ag = m.G1
	Fn6546(m, ag+99833, 355, ag+2985)
	a = m.M
	goto k
p:
	if 1073741823 < z {
		d = o
		goto g
	}
	X = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		d = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
	goto g
n:
	W = m.Env.PySequence_List(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if W == 0 {
		goto G
	}
	z = y
	o = W
	goto p
z:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	z = V
	o = c
	goto p
A:
	if Z != 1 {
		goto d
	}
	aa = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[200])))
	p = Fn6691(m, aa+1011252, d, aN)
	a = m.M
	if p != 0 {
		goto H
	}
	ah = 357
	goto B
d:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad <= 1073741823 {
		goto I
	}
	f = d
	goto b
H:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
I:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	A = ae
	q = d
	goto C
}
func Fn7441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, B, an, l, C, r, D, s, E, t, ao, ap, u, F, v int32
	var G, n, aq, ar, as, w, at, au, H, x, y, I, av, J, K, z int32
	var e, f, aw, ax, ay, az, L, c, N, g, aA, O, aB, P, aC, aD int32
	var d, Q, aE, aF, h, R, A, S, T, U, aG, aH, V, W, X, Y int32
	var Z, aa, ab, ac, i, ad, ae, af, ag, j, o, aI, aJ, aK, p, ah int32
	var ai, q, aj, ak, al, k int32
	var aL int64
	_, _ = as, aK
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aL = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 71951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+124861, b)
	a = m.M
c:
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
	Fn7353(m, al+71914, 184, al+2057)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 71951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+124861, b+32)
	a = m.M
	goto b
s:
	j = e + 2
	goto a
t:
	j = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aA = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[203])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if P == 0 {
		goto v
	}
	aC = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	d = aC
w:
	if d == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	h = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto h
	}
	A = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		T = A
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto h
	}
	T = S
y:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if V == 0 {
		goto f
	}
	i = V
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
o:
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
		goto e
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
p:
	w = 0
	at = m.G1
	au = Fn7404(m, l3, C, b+56, w, b+72, l2, l, at+71951, w)
	a = m.M
	if au < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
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
	goto e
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
	ap = Fn7404(m, l3, C, b+56, t, b+72, l2, l, ao+71951, t)
	a = m.M
	if ap < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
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
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if az == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto C
	}
	goto e
v:
	aD = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	d = aD
	goto w
f:
	ac = m.G1
	Fn7353(m, ac+71914, 189, ac+2057)
	a = m.M
	i = 0
	goto z
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn7450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, C, an, k, D, t, E, u, F, v, ao, ap, w, G, x int32
	var H, l, aq, ar, as, y, at, au, I, z, A, J, av, K, L, B int32
	var f, g, aw, ax, ay, az, N, aA, c, e, O, aB, aC, d, P, Q int32
	var n, aD, aE, aF, aG, R, S, T, U, V, W, aH, aI, X, Y, Z int32
	var aa, ab, h, ac, o, ad, ae, p, af, ag, i, q, aJ, aK, aL, r int32
	var ah, ai, s, aj, ak, al, j int32
	var aM int64
	_, _ = as, aL
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto i
	}
	D = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 59258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+124861, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	al = m.G1
	Fn7353(m, al+59221, 291, al+2057)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 59258
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27635
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+124861, b+32)
	a = m.M
	goto c
t:
	i = f + 2
	goto a
u:
	i = f + 3
	goto a
f:
	aA = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == e {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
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
	n = 293
	if d == 0 {
		h = n
		goto b
	}
	aD = m.G18
	if d == aD {
		goto l
	}
	aE = m.G17
	if d == aE {
		goto l
	}
	aF = m.G5
	if d != aF {
		goto x
	}
l:
	aG = m.G18
	S = base.B2i32(d == aG)
y:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if S == 0 {
		goto z
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
A:
	if c != 0 {
		o = e
		goto h
	}
	p = e
B:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		j = p
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		j = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = p
	goto e
n:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
D:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if av == 0 {
		i = z
		goto a
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto D
	}
	B = K
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = B
	g = b + 72 + B<<2
E:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw == 0 {
		i = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ax != 0 {
		goto F
	}
	i = f + 1
	goto a
q:
	y = 0
	at = m.G1
	au = Fn7404(m, l3, D, b+56, y, b+72, l2, k, at+59258, y)
	a = m.M
	if au < y {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	ao = m.G1
	ap = Fn7404(m, l3, D, b+56, v, b+72, l2, k, ao+59258, v)
	a = m.M
	if ap < v {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
F:
	ay = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ay == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if az == 0 {
		goto u
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto E
	}
	goto f
h:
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
	if e == 0 {
		j = o
		goto e
	}
	p = o
	goto B
b:
	ac = m.G1
	Fn7353(m, ac+59221, h, ac+2057)
	a = m.M
	o = 0
	goto h
K:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		h = n
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = n
	goto b
z:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	X = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if X != 0 {
		o = X
		goto h
	}
	h = 295
	goto b
x:
	R = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if R < 0 {
		goto K
	}
	S = R
	goto y
}
func Fn8079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, at, b, K, o, L, x, N, y, O, z, P, au, av, A, Q int32
	var B, R, C, S, p, aw, ax, ay, az, aA, T, U, D, E, aB, F int32
	var G, f, g, aC, aD, aE, aF, V, c, W, h, aG, aH, i, j, X int32
	var Y, H, I, Z, aa, d, e, q, r, k, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, s, ak, al, l, t, aI, aJ, aK, u, am, an, v, ao int32
	var ap, w, aq, ar, as, n int32
	var aL, aM int64
	_, _ = ay, aK
	J = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == J {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 60809
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+124861, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	as = m.G1
	Fn7921(m, as+60591, 242, as+2740)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 60809
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+124861, b+32)
	a = m.M
	goto b
t:
	l = g + 2
	goto a
u:
	l = g + 3
	goto a
v:
	l = l2 + E
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G12
	if aG == aH {
		goto x
	}
	d = 0
	e = c
	q = b + 68
	r = -2147483647
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = Fn7914(m, e, q, r)
	a = m.M
	if d == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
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
	if k != 0 {
		goto y
	}
	af = m.G1
	Fn7921(m, af+60591, 244, af+2740)
	a = m.M
y:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if h == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		n = k
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		n = k
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = k
	goto d
p:
	T = 3
	U = l2 & T
	if U == T {
		G = l2
		goto z
	}
	D = b + 80 + l2<<2
	E = 0
A:
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if aB == 0 {
		goto v
	}
	F = E + 1
	if U^F != 3 {
		D = D + 4
		E = F
		goto A
	}
	G = l2 + F
z:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + G<<2
	g = G
B:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		l = g
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto C
	}
	l = g + 1
	goto a
q:
	az = m.G1
	aA = Fn8050(m, l3, L, b+64, b+80, l2, o, az+60809)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto p
k:
	if l2 != 3 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	au = m.G1
	av = Fn8050(m, l3, L, b+64, b+80, l2, o, au+60809)
	a = m.M
	if av < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto l
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto m
C:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto u
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto B
	}
	goto e
x:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
J:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
K:
	H = 2
	I = b + 64
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		d = j
		e = i
		q = I
		r = H
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		d = j
		e = i
		q = I
		r = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	e = i
	q = I
	r = H
	goto h
}
func Fn8308(m *base.Module, l0 int32) int32 {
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
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, c, cs, d, ct, cu, e int32
	var f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(37))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[214])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[215])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[216])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[217])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[218])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[219])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[220])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[221])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[222])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[223])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[224])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[225])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[226])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[227])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[228])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[229])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[230])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[231])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[232])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[233])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[234])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[235])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[236])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[237])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[238])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[239])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[240])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[241])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[242])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[243])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[244])))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+140))
	cc = m.Env.PyDict_SetItem(m, b, b9, cb)
	a = m.M
	if cc < 0 {
		goto a
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[245])))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+144))
	ch = m.Env.PyDict_SetItem(m, b, ce, cg)
	a = m.M
	if ch < 0 {
		goto a
	}
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[246])))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+148))
	cm = m.Env.PyDict_SetItem(m, b, cj, cl)
	a = m.M
	if cm < 0 {
		goto a
	}
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[247])))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+152))
	cr = m.Env.PyDict_SetItem(m, b, co, cq)
	a = m.M
	if cr < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	cs = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < d {
		goto c
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cu
	return c
b:
	g = m.G1
	Fn8325(m, g+95069, 220, g+2515)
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
func Fn8320(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, d, h, i, j, k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(35))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[214])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = m.Env.PyDict_SetItem(m, b, w, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = m.Env.PyDict_SetItem(m, b, B, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[216])))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = m.Env.PyDict_SetItem(m, b, G, I)
	a = m.M
	if J < 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[217])))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	P = m.Env.PyDict_SetItem(m, b, L, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(S)+32))
	U = m.Env.PyDict_SetItem(m, b, R, T)
	a = m.M
	if U < 0 {
		goto a
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[219])))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	Z = m.Env.PyDict_SetItem(m, b, W, Y)
	a = m.M
	if Z < 0 {
		goto a
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[220])))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	ae = m.Env.PyDict_SetItem(m, b, ab, ad)
	a = m.M
	if ae < 0 {
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[221])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+44))
	aj = m.Env.PyDict_SetItem(m, b, ag, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[222])))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	an = *(*int32)(unsafe.Add(a, uint32(am)+48))
	ao = m.Env.PyDict_SetItem(m, b, al, an)
	a = m.M
	if ao < 0 {
		goto a
	}
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[223])))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	at = m.Env.PyDict_SetItem(m, b, aq, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[224])))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	ay = m.Env.PyDict_SetItem(m, b, av, ax)
	a = m.M
	if ay < 0 {
		goto a
	}
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[225])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+60))
	aD = m.Env.PyDict_SetItem(m, b, aA, aC)
	a = m.M
	if aD < 0 {
		goto a
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[226])))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	aI = m.Env.PyDict_SetItem(m, b, aF, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[227])))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	aN = m.Env.PyDict_SetItem(m, b, aK, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[228])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[229])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[230])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+80))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[231])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+84))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[232])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+88))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[233])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[235])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+96))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[234])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+100))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[236])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+104))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[237])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+108))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[238])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+112))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[239])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+116))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[240])))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+120))
	bQ = m.Env.PyDict_SetItem(m, b, bN, bP)
	a = m.M
	if bQ < 0 {
		goto a
	}
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[243])))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+124))
	bV = m.Env.PyDict_SetItem(m, b, bS, bU)
	a = m.M
	if bV < 0 {
		goto a
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[244])))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+128))
	b0 = m.Env.PyDict_SetItem(m, b, bX, bZ)
	a = m.M
	if b0 < 0 {
		goto a
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[245])))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+132))
	b5 = m.Env.PyDict_SetItem(m, b, b2, b4)
	a = m.M
	if b5 < 0 {
		goto a
	}
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[241])))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+136))
	ca = m.Env.PyDict_SetItem(m, b, b7, b9)
	a = m.M
	if ca < 0 {
		goto a
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[242])))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+140))
	cf = m.Env.PyDict_SetItem(m, b, cc, ce)
	a = m.M
	if cf < 0 {
		goto a
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[246])))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+144))
	ck = m.Env.PyDict_SetItem(m, b, ch, cj)
	a = m.M
	if ck < 0 {
		goto a
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[247])))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+148))
	cp = m.Env.PyDict_SetItem(m, b, cm, co)
	a = m.M
	if cp < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	l = m.G1
	Fn8325(m, l+95069, 1327, l+2515)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn8467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, aB, b, c, aC, B, s, t, C, aD, aE, h, u, D, v, E int32
	var i, aF, F, G, aG, aH, aI, H, I, w, J, q, x, g, K, aJ int32
	var aK, L, y, aL, aM, N, aN, aO, l, O, P, Q, R, S, aP, z int32
	var aQ, n, T, U, aR, aS, aT, V, d, e, W, X, aU, aV, aW, A int32
	var aX, aY, aZ, a0, a1, a2, Y, Z, a3, aa, a4, ab, a5, a6, ac, a7 int32
	var a8, a9, ba, ad, ae, af, ag, ah, ai, j, k, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, f, at, r, au, av, aw, ax, ay, az, aA, o int32
	var bb int64
	_ = aI
	p = 0
	aB = m.G0
	b = aB - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == p {
		o = p
		goto d
	}
	aC = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s <= -1 {
		goto b
	}
	if s == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 70306
	aF = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	if -1 < l2 {
		goto w
	}
	F = i + 7219
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if -1 < l2 {
		goto y
	}
	G = i + 27635
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, i+124861, b)
	a = m.M
b:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aA = m.G1
	Fn8325(m, aA+70280, 462, aA+2515)
	a = m.M
	o = p
d:
	m.G0 = b + 32
	return o
c:
	K = 0
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[211])))
	L = m.Env.PyDict_Contains(m, c, aK)
	a = m.M
	if K <= L {
		goto A
	}
	f = 486
a:
	at = m.G1
	Fn8325(m, at+70280, f, at+2515)
	a = m.M
	r = K
B:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		o = r
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		o = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = r
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
	g = q
	goto c
C:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= J {
		g = w
		goto c
	}
	q = w
	x = J
	goto f
D:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	switch l2 {
	case 0:
		goto E
	case 1:
		goto C
	default:
		goto v
	}
i:
	aD = m.G1
	aE = Fn8451(m, l3, l1+l2<<2, b+24, c, b+20, l2, s, aD+70306, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aE < 0 {
		goto D
	}
	if h != 0 {
		g = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if D < 1073741824 {
		q = u
		x = D
		goto f
	}
	g = u
	goto c
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	goto i
E:
	v = *(*int32)(unsafe.Add(a, uint32(B)+8))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if E < 1073741824 {
		q = v
		x = E
		goto f
	}
	g = v
	goto c
w:
	F = i + 6745
	goto x
y:
	G = i + 125320
	goto z
A:
	if L != 1 {
		goto G
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	N = 487
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	l = Fn8310(m, aO, b+28, -2147483647, y)
	a = m.M
	if l == y {
		f = N
		goto a
	}
	O = 0
	Fn8359(m, l, O, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		f = N
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	R = 487
	if Q == 0 {
		ar = R
		as = l
		goto l
	}
	f = R
	goto a
l:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	f = ar
	goto a
G:
	S = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[249])))
	z = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[250])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aP, z, aQ)
	a = m.M
	if n == 0 {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		d = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	d = n
m:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto I
	}
	W = 0
	j = W
	k = W
n:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if j == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	an = 488
	if k == 0 {
		f = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		f = an
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	aq = 488
	if ap != 0 {
		f = aq
		goto a
	}
	ar = aq
	as = k
	goto l
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto p
	}
	aR = m.G22
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, U, aS)
	a = m.M
	if aT != 0 {
		goto J
	}
	f = 488
	goto a
p:
	V = Fn8328(m, z)
	a = m.M
	if V != 0 {
		d = V
		goto m
	}
	f = 488
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
I:
	X = 0
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[212])))
	aW = m.Env.PyDict_SetItem(m, e, aV, g)
	a = m.M
	if !(X <= aW) {
		j = X
		k = e
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+84))
	aY = m.G35
	if A == aY {
		goto q
	}
	if aX&536870912 != 0 {
		goto q
	}
	aZ = m.G35
	a0 = m.Env.PyType_IsSubtype(m, A, aZ)
	a = m.M
	if a0 == 0 {
		goto K
	}
q:
	a1 = Fn8468(m, e, c)
	a = m.M
	Y = a1
L:
	Z = 0
	if Y < Z {
		goto e
	}
	a3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[252])))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+64))
	if ab == 0 {
		goto M
	}
	a5 = m.G1
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+12782)
	a = m.M
	if a6 != 0 {
		goto e
	}
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d, aa, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ac != 0 {
		ae = ac
		goto r
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 != 0 {
		goto e
	}
	a8 = m.G1
	a9 = m.G20
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+51519)
	a = m.M
e:
	j = e
	k = Z
	goto n
K:
	a2 = Fn8469(m, e, c)
	a = m.M
	Y = a2
	goto L
r:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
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
	r = ae
	goto B
M:
	ad = m.Env.PyObject_Call(m, d, aa, e)
	a = m.M
	if ad == 0 {
		goto e
	}
	ae = ad
	goto r
}
func Fn8489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, au, b, av, u, v, B, w, aw, ax, f, p, ay, az, aA, q int32
	var C, e, aB, D, aC, E, aD, r, aE, aF, aG, F, G, aH, h, H int32
	var I, aI, J, aJ, x, aK, l, K, L, aL, aM, aN, N, d, aO, O int32
	var aP, P, aQ, aR, c, s, Q, aS, R, aT, S, aU, aV, i, aW, aX int32
	var y, z, T, U, V, W, n, X, j, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, k, aq, g, t, ar int32
	var as, at, o int32
	var aY int64
	_, _ = aA, aG
	A = 0
	au = m.G0
	b = au - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	av = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 75204
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+124861, b)
	a = m.M
a:
	at = m.G1
	Fn8325(m, at+75178, 884, at+2515)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
j:
	if h != 0 {
		goto t
	}
	k = 890
b:
	aq = m.G1
	Fn8325(m, aq+75178, k, aq+2515)
	a = m.M
	g = 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = g
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		o = g
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = g
	goto c
u:
	aH = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	h = aH
	goto j
v:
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
e:
	aB = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[213])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if E == 0 {
		goto u
	}
	aD = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	h = aD
	goto j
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	e = q
	goto e
i:
	w = 0
	aw = m.G1
	ax = Fn8451(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, aw+75204, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ax < w {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 75204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+124861, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
t:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aI = m.G5
	if h == aI {
		goto y
	}
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[249])))
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[254])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, x, aK)
	a = m.M
	if l == 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	d = l
l:
	aO = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[255])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if P == 0 {
		goto A
	}
	aQ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	c = aQ
B:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto C
	}
	if 1073741823 < s {
		goto m
	}
	Q = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[213])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto D
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	i = aU
E:
	if i == 0 {
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G12
	if aW == aX {
		goto G
	}
	n = c
	X = b + 60
	j = 0
	Y = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	Z = 0
	aa = Fn8310(m, n, X, Y, Z)
	a = m.M
	if j == Z {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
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
	if aa != 0 {
		g = aa
		goto d
	}
g:
	k = 891
	goto b
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
F:
	am = 891
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		k = am
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		k = am
		goto b
	}
	ap = c
	goto p
C:
	ak = 891
	if 1073741823 < s {
		k = ak
		goto b
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		ap = d
		goto p
	}
	k = ak
	goto b
y:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		g = ah
		goto d
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	g = aj
	goto d
z:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto I
	}
	aL = m.G22
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, L, aM)
	a = m.M
	if aN == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	N = Fn8328(m, x)
	a = m.M
	if N == 0 {
		goto g
	}
	d = N
	goto l
A:
	aR = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	c = aR
	goto B
D:
	aV = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	i = aV
	goto E
G:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
J:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
K:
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
	X = b + 56
	j = z
	Y = 2
	goto H
}
func Fn9619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, e, c, aI, aJ, aK, aL, aM, i, L, aN, aO, aP, N, aQ, aR int32
	var O, P, q, aS, Q, R, w, aT, aU, b, n, x, g, aV, aW, S int32
	var aX, y, T, z, U, A, V, B, W, X, aY, aZ, a0, Y, Z, aa int32
	var ab, ac, ad, C, r, ae, af, ag, a1, D, a2, o, ah, ai, a3, a4 int32
	var a5, aj, f, a6, a7, E, F, ak, al, am, an, p, ao, ap, j, a8 int32
	var a9, ba, d, aq, ar, as, at, G, bb, bc, bd, be, au, av, aw, ax int32
	var bf, ay, H, bg, az, bh, bi, I, s, aA, aB, k, l, t, u, aC int32
	var aD, h, aE, aF, J, bj, aG, v, K int32
	_ = aP
	aH = m.G0
	e = aH - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
k:
	m.G0 = e + 16
	return K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9511(m, l0)
	a = m.M
	K = v
	goto k
a:
	J = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == J {
		v = J
		goto c
	}
	aG = m.G1
	Fn9624(m)
	a = m.M
	Fn9498(m, aG+35888, 112, aG+2696)
	a = m.M
	v = J
	goto c
d:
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
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		h = u
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		h = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto d
b:
	if k == 0 {
		h = l
		goto d
	}
	t = k
	u = l
	goto l
f:
	g = x
w:
	if n != 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.G14
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aV != aW {
		goto y
	}
	if S <= g {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aX+g<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if T < 1073741824 {
		A = y
		V = T
		goto m
	}
	B = y
n:
	ad = B
	C = g + 1
z:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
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
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[256])))
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[257])))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a1, D, a2)
	a = m.M
	if o == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		f = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	f = o
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G12
	if a6 == a7 {
		goto B
	}
	p = f
	ao = -2147483646
	ap = e + 8
	j = 0
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a8
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	d = Fn9493(m, p, ap, ao)
	a = m.M
	if j == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	G = 0
	if d == G {
		k = b
		l = G
		goto b
	}
	bb = m.G18
	if d == bb {
		goto q
	}
	bc = m.G17
	if d == bc {
		goto q
	}
	bd = m.G5
	if d != bd {
		goto D
	}
q:
	be = m.G18
	av = base.B2i32(d == be)
E:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if av == 0 {
		g = C
		goto w
	}
	bf = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[258])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if az == 0 {
		goto F
	}
	bh = m.T0[az].(func(*base.Module, int32, int32) int32)(m, H, ay)
	a = m.M
	I = bh
G:
	if I == 0 {
		k = b
		l = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = I
	goto k
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if l2 == w {
		k = R
		l = w
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = R
	n = aT
	x = aU
	goto f
u:
	aJ = m.G5
	if l2 == aJ {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+36591)
	a = m.M
	goto a
H:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = L + 117444
		aN = m.G41
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, L+9038, e)
		a = m.M
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = m.G14
	if N == aQ {
		goto I
	}
	aR = m.G13
	if N != aR {
		goto J
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		P = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	P = 0
K:
	b = i
	n = P
	x = 0
	goto f
J:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	if Q != 0 {
		b = q
		n = Q
		x = -1
		goto f
	}
	t = q
	u = 0
	goto l
j:
	k = b
	l = 0
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		v = aa
		goto c
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	v = ac
	goto c
x:
	W = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		C = g
		goto z
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto e
	}
	aY = m.G25
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn9522(m, X, aZ)
	a = m.M
	if a0 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	B = A
	goto n
y:
	if S <= g {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		B = z
		goto n
	}
	A = z
	V = U
	goto m
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto L
	}
	a3 = m.G22
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ai, a4)
	a = m.M
	if a5 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aj = Fn9501(m, D)
	a = m.M
	if aj != 0 {
		f = aj
		goto o
	}
	goto j
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
N:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	p = E
	ao = 3
	ap = e + 4
	j = F
	goto C
D:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		av = au
		goto E
	}
	k = b
	l = d
	goto b
F:
	bi = m.Env.PyObject_GetAttr(m, H, ay)
	a = m.M
	I = bi
	goto G
}
func Fn9621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, e, c, aI, aJ, aK, aL, aM, i, L, aN, aO, aP, N, aQ, aR int32
	var O, P, q, aS, Q, R, w, aT, aU, b, n, x, g, aV, aW, S int32
	var aX, y, T, z, U, A, V, B, W, X, aY, aZ, a0, Y, Z, aa int32
	var ab, ac, ad, C, r, ae, af, ag, a1, D, a2, o, ah, ai, a3, a4 int32
	var a5, aj, f, a6, a7, E, F, ak, al, am, an, p, ao, ap, j, a8 int32
	var a9, ba, d, aq, ar, as, at, G, bb, bc, bd, be, au, av, aw, ax int32
	var bf, ay, H, bg, az, bh, bi, I, s, aA, aB, k, l, t, u, aC int32
	var aD, h, aE, aF, J, bj, aG, v, K int32
	_ = aP
	aH = m.G0
	e = aH - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
k:
	m.G0 = e + 16
	return K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9511(m, l0)
	a = m.M
	K = v
	goto k
a:
	J = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == J {
		v = J
		goto c
	}
	aG = m.G1
	Fn9624(m)
	a = m.M
	Fn9498(m, aG+35888, 113, aG+2696)
	a = m.M
	v = J
	goto c
d:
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
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		h = u
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		h = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto d
b:
	if k == 0 {
		h = l
		goto d
	}
	t = k
	u = l
	goto l
f:
	g = x
w:
	if n != 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.G14
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aV != aW {
		goto y
	}
	if S <= g {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aX+g<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if T < 1073741824 {
		A = y
		V = T
		goto m
	}
	B = y
n:
	ad = B
	C = g + 1
z:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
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
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[256])))
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[257])))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a1, D, a2)
	a = m.M
	if o == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		f = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	f = o
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G12
	if a6 == a7 {
		goto B
	}
	p = f
	ao = -2147483646
	ap = e + 8
	j = 0
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a8
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	d = Fn9493(m, p, ap, ao)
	a = m.M
	if j == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	G = 0
	if d == G {
		k = b
		l = G
		goto b
	}
	bb = m.G18
	if d == bb {
		goto q
	}
	bc = m.G17
	if d == bc {
		goto q
	}
	bd = m.G5
	if d != bd {
		goto D
	}
q:
	be = m.G18
	av = base.B2i32(d == be)
E:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if av == 0 {
		g = C
		goto w
	}
	bf = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[259])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if az == 0 {
		goto F
	}
	bh = m.T0[az].(func(*base.Module, int32, int32) int32)(m, H, ay)
	a = m.M
	I = bh
G:
	if I == 0 {
		k = b
		l = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = I
	goto k
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if l2 == w {
		k = R
		l = w
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = R
	n = aT
	x = aU
	goto f
u:
	aJ = m.G5
	if l2 == aJ {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+36591)
	a = m.M
	goto a
H:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = L + 117444
		aN = m.G41
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, L+9038, e)
		a = m.M
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = m.G14
	if N == aQ {
		goto I
	}
	aR = m.G13
	if N != aR {
		goto J
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		P = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	P = 0
K:
	b = i
	n = P
	x = 0
	goto f
J:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	if Q != 0 {
		b = q
		n = Q
		x = -1
		goto f
	}
	t = q
	u = 0
	goto l
j:
	k = b
	l = 0
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		v = aa
		goto c
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	v = ac
	goto c
x:
	W = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		C = g
		goto z
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto e
	}
	aY = m.G25
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn9522(m, X, aZ)
	a = m.M
	if a0 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	B = A
	goto n
y:
	if S <= g {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		B = z
		goto n
	}
	A = z
	V = U
	goto m
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto L
	}
	a3 = m.G22
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ai, a4)
	a = m.M
	if a5 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aj = Fn9501(m, D)
	a = m.M
	if aj != 0 {
		f = aj
		goto o
	}
	goto j
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
N:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	p = E
	ao = 3
	ap = e + 4
	j = F
	goto C
D:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		av = au
		goto E
	}
	k = b
	l = d
	goto b
F:
	bi = m.Env.PyObject_GetAttr(m, H, ay)
	a = m.M
	I = bi
	goto G
}
func Fn9622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, e, c, aI, aJ, aK, aL, aM, i, L, aN, aO, aP, N, aQ, aR int32
	var O, P, q, aS, Q, R, w, aT, aU, b, n, x, g, aV, aW, S int32
	var aX, y, T, z, U, A, V, B, W, X, aY, aZ, a0, Y, Z, aa int32
	var ab, ac, ad, C, r, ae, af, ag, a1, D, a2, o, ah, ai, a3, a4 int32
	var a5, aj, f, a6, a7, E, F, ak, al, am, an, p, ao, ap, j, a8 int32
	var a9, ba, d, aq, ar, as, at, G, bb, bc, bd, be, au, av, aw, ax int32
	var bf, ay, H, bg, az, bh, bi, I, s, aA, aB, k, l, t, u, aC int32
	var aD, h, aE, aF, J, bj, aG, v, K int32
	_ = aP
	aH = m.G0
	e = aH - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
k:
	m.G0 = e + 16
	return K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9511(m, l0)
	a = m.M
	K = v
	goto k
a:
	J = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == J {
		v = J
		goto c
	}
	aG = m.G1
	Fn9624(m)
	a = m.M
	Fn9498(m, aG+35888, 114, aG+2696)
	a = m.M
	v = J
	goto c
d:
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
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		h = u
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		h = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto d
b:
	if k == 0 {
		h = l
		goto d
	}
	t = k
	u = l
	goto l
f:
	g = x
w:
	if n != 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.G14
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aV != aW {
		goto y
	}
	if S <= g {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aX+g<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if T < 1073741824 {
		A = y
		V = T
		goto m
	}
	B = y
n:
	ad = B
	C = g + 1
z:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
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
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[256])))
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[257])))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a1, D, a2)
	a = m.M
	if o == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		f = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	f = o
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G12
	if a6 == a7 {
		goto B
	}
	p = f
	ao = -2147483646
	ap = e + 8
	j = 0
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a8
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	d = Fn9493(m, p, ap, ao)
	a = m.M
	if j == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	G = 0
	if d == G {
		k = b
		l = G
		goto b
	}
	bb = m.G18
	if d == bb {
		goto q
	}
	bc = m.G17
	if d == bc {
		goto q
	}
	bd = m.G5
	if d != bd {
		goto D
	}
q:
	be = m.G18
	av = base.B2i32(d == be)
E:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if av == 0 {
		g = C
		goto w
	}
	bf = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[260])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if az == 0 {
		goto F
	}
	bh = m.T0[az].(func(*base.Module, int32, int32) int32)(m, H, ay)
	a = m.M
	I = bh
G:
	if I == 0 {
		k = b
		l = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = I
	goto k
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if l2 == w {
		k = R
		l = w
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = R
	n = aT
	x = aU
	goto f
u:
	aJ = m.G5
	if l2 == aJ {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+36591)
	a = m.M
	goto a
H:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = L + 117444
		aN = m.G41
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, L+9038, e)
		a = m.M
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = m.G14
	if N == aQ {
		goto I
	}
	aR = m.G13
	if N != aR {
		goto J
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		P = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	P = 0
K:
	b = i
	n = P
	x = 0
	goto f
J:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	if Q != 0 {
		b = q
		n = Q
		x = -1
		goto f
	}
	t = q
	u = 0
	goto l
j:
	k = b
	l = 0
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		v = aa
		goto c
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	v = ac
	goto c
x:
	W = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		C = g
		goto z
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto e
	}
	aY = m.G25
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn9522(m, X, aZ)
	a = m.M
	if a0 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	B = A
	goto n
y:
	if S <= g {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		B = z
		goto n
	}
	A = z
	V = U
	goto m
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto L
	}
	a3 = m.G22
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ai, a4)
	a = m.M
	if a5 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aj = Fn9501(m, D)
	a = m.M
	if aj != 0 {
		f = aj
		goto o
	}
	goto j
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
N:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	p = E
	ao = 3
	ap = e + 4
	j = F
	goto C
D:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		av = au
		goto E
	}
	k = b
	l = d
	goto b
F:
	bi = m.Env.PyObject_GetAttr(m, H, ay)
	a = m.M
	I = bi
	goto G
}
func Fn9623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, e, c, aI, aJ, aK, aL, aM, i, L, aN, aO, aP, N, aQ, aR int32
	var O, P, q, aS, Q, R, w, aT, aU, b, n, x, g, aV, aW, S int32
	var aX, y, T, z, U, A, V, B, W, X, aY, aZ, a0, Y, Z, aa int32
	var ab, ac, ad, C, r, ae, af, ag, a1, D, a2, o, ah, ai, a3, a4 int32
	var a5, aj, f, a6, a7, E, F, ak, al, am, an, p, ao, ap, j, a8 int32
	var a9, ba, d, aq, ar, as, at, G, bb, bc, bd, be, au, av, aw, ax int32
	var bf, ay, H, bg, az, bh, bi, I, s, aA, aB, k, l, t, u, aC int32
	var aD, h, aE, aF, J, bj, aG, v, K int32
	_ = aP
	aH = m.G0
	e = aH - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
k:
	m.G0 = e + 16
	return K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9511(m, l0)
	a = m.M
	K = v
	goto k
a:
	J = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == J {
		v = J
		goto c
	}
	aG = m.G1
	Fn9624(m)
	a = m.M
	Fn9498(m, aG+35888, 115, aG+2696)
	a = m.M
	v = J
	goto c
d:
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
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		h = u
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		h = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto d
b:
	if k == 0 {
		h = l
		goto d
	}
	t = k
	u = l
	goto l
f:
	g = x
w:
	if n != 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.G14
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aV != aW {
		goto y
	}
	if S <= g {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aX+g<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if T < 1073741824 {
		A = y
		V = T
		goto m
	}
	B = y
n:
	ad = B
	C = g + 1
z:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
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
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[256])))
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[257])))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a1, D, a2)
	a = m.M
	if o == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		f = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	f = o
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G12
	if a6 == a7 {
		goto B
	}
	p = f
	ao = -2147483646
	ap = e + 8
	j = 0
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a8
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	d = Fn9493(m, p, ap, ao)
	a = m.M
	if j == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	G = 0
	if d == G {
		k = b
		l = G
		goto b
	}
	bb = m.G18
	if d == bb {
		goto q
	}
	bc = m.G17
	if d == bc {
		goto q
	}
	bd = m.G5
	if d != bd {
		goto D
	}
q:
	be = m.G18
	av = base.B2i32(d == be)
E:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if av == 0 {
		g = C
		goto w
	}
	bf = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[261])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if az == 0 {
		goto F
	}
	bh = m.T0[az].(func(*base.Module, int32, int32) int32)(m, H, ay)
	a = m.M
	I = bh
G:
	if I == 0 {
		k = b
		l = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = I
	goto k
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if l2 == w {
		k = R
		l = w
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = R
	n = aT
	x = aU
	goto f
u:
	aJ = m.G5
	if l2 == aJ {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+36591)
	a = m.M
	goto a
H:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = L + 117444
		aN = m.G41
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, L+9038, e)
		a = m.M
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = m.G14
	if N == aQ {
		goto I
	}
	aR = m.G13
	if N != aR {
		goto J
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		P = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	P = 0
K:
	b = i
	n = P
	x = 0
	goto f
J:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	if Q != 0 {
		b = q
		n = Q
		x = -1
		goto f
	}
	t = q
	u = 0
	goto l
j:
	k = b
	l = 0
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		v = aa
		goto c
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	v = ac
	goto c
x:
	W = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		C = g
		goto z
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto e
	}
	aY = m.G25
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn9522(m, X, aZ)
	a = m.M
	if a0 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	B = A
	goto n
y:
	if S <= g {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		B = z
		goto n
	}
	A = z
	V = U
	goto m
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto L
	}
	a3 = m.G22
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ai, a4)
	a = m.M
	if a5 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aj = Fn9501(m, D)
	a = m.M
	if aj != 0 {
		f = aj
		goto o
	}
	goto j
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
N:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	p = E
	ao = 3
	ap = e + 4
	j = F
	goto C
D:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		av = au
		goto E
	}
	k = b
	l = d
	goto b
F:
	bi = m.Env.PyObject_GetAttr(m, H, ay)
	a = m.M
	I = bi
	goto G
}
func Fn11002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, at, b, d, t, u, g, v, w, au, r, s, x, y, z, av int32
	var aw, h, A, B, C, D, E, F, G, H, I, J, n, K, o, ax int32
	var ay, az, c, aA, L, aB, N, aC, aD, e, O, f, aE, P, aF, aG int32
	var Q, aH, aI, aJ, aK, R, l, S, T, U, V, W, aL, aM, p, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, j, ah, ai, aj, ak, al, am int32
	var an, q, aN, aO, aP, ao, ap, aq, ar, as, k int32
	var aQ int64
	_, _ = az, aP
	i = 0
	at = m.G0
	b = at - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		k = i
		goto b
	}
	t = 1
	if t < l2 {
		goto s
	}
	u = t
t:
	g = m.Env.PyTuple_FromArray(m, l1+4, u+-1)
	a = m.M
	if g != 0 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		k = i
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w == 0 {
		an = i
		goto g
	}
	k = i
b:
	m.G0 = b + 64
	return k
a:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	as = m.G1
	Fn10905(m, as+51444, 132, as+2645)
	a = m.M
	k = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 51484
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 125320
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+124861, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = an
	goto b
u:
	au = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	if l2 == 0 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
v:
	y = 1
	if l2 < y {
		goto x
	}
	z = y
y:
	av = m.G1
	aw = Fn10971(m, l3, l1+l2<<2, b+56, d, b+52, z, r, av+51484, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto z
	}
	if 0 < l2 {
		c = h
		goto c
	}
	A = (1 - l2) & 7
	if A == 0 {
		F = l2
		goto A
	}
	B = l2
	C = A
B:
	if h == 0 {
		goto j
	}
	D = B + 1
	E = C + -1
	if E != 0 {
		B = D
		C = E
		goto B
	}
	F = D
A:
	if uint32(l2+6) < 7 {
		c = h
		goto c
	}
	G = F + -1
C:
	if h == 0 {
		goto j
	}
	H = G + 8
	if H != 0 {
		G = H
		goto C
	}
	c = h
c:
	aA = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[263])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if N == 0 {
		goto D
	}
	aC = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	e = aC
E:
	if e != 0 {
		goto F
	}
	O = m.G1
	Fn10905(m, O+51444, 133, O+2645)
	a = m.M
	j = 0
d:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		k = j
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		k = j
		goto b
	}
	an = j
	goto g
s:
	u = l2
	goto t
k:
	if l2 < 1 {
		goto G
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		c = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
	c = n
	goto c
x:
	z = l2
	goto y
z:
	if h == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 51484
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125320
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+124861, b)
	a = m.M
	goto a
D:
	aD = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	e = aD
	goto E
F:
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	if P == 0 {
		goto H
	}
	aF = m.G1
	aG = m.Env.Py_EnterRecursiveCall(m, aF+12782)
	a = m.M
	if aG != 0 {
		goto e
	}
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, e, g, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Q != 0 {
		l = Q
		goto n
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH != 0 {
		goto e
	}
	aI = m.G1
	aJ = m.G20
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+51519)
	a = m.M
e:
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
	if f == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ag = m.G1
	Fn10905(m, ag+51444, 133, ag+2645)
	a = m.M
	j = 0
	goto d
n:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto q
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto r
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if p != 0 {
		goto J
	}
	Z = m.G1
	Fn10905(m, Z+51444, 134, Z+2645)
	a = m.M
J:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		j = p
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		j = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	j = p
	goto d
H:
	R = m.Env.PyObject_Call(m, e, g, f)
	a = m.M
	if R == 0 {
		goto e
	}
	l = R
	goto n
}
func Fn11051(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn11235(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn11344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aq, b, D, k, E, r, F, s, G, t, H, ar, as, u, I int32
	var v, J, w, K, l, at, au, av, aw, ax, L, N, x, y, ay, z int32
	var A, d, e, az, aA, aB, aC, O, aD, P, f, g, c, aE, Q, aF int32
	var aG, R, S, aH, T, aI, U, aJ, aK, V, aL, W, aM, X, aN, aO int32
	var aP, aQ, Y, Z, aa, ab, B, ac, h, ad, ae, af, ag, ah, ai, i int32
	var n, aR, aS, aT, o, aj, ak, p, al, am, q, an, ao, ap, j int32
	var aU, aV int64
	_, _ = av, aT
	C = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == C {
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
		goto p
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ap = m.G1
	Fn11235(m, ap+89682, 53, ap+1772)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, n+124861, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
u:
	i = l2 + y
	goto a
e:
	aD = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[275])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if Q == 0 {
		goto v
	}
	aF = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, g)
	a = m.M
	R = aF
w:
	S = 0
	if S <= R {
		goto x
	}
	B = 54
l:
	ac = m.G1
	Fn11235(m, ac+89682, B, ac+1772)
	a = m.M
	h = S
m:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		j = h
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	L = 3
	N = l2 & L
	if N == L {
		A = l2
		goto y
	}
	x = b + 80 + l2<<2
	y = 0
z:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay == 0 {
		goto u
	}
	z = y + 1
	if N^z != 3 {
		x = x + 4
		y = z
		goto z
	}
	A = l2 + z
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + A<<2
	e = A
A:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az == 0 {
		i = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aA != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	aw = m.G1
	ax = Fn11337(m, l3, E, b+64, b+80, l2, k, aw+94045)
	a = m.M
	if ax < 0 {
		goto b
	}
	goto o
i:
	if l2 != 3 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ar = m.G1
	as = Fn11337(m, l3, E, b+64, b+80, l2, k, ar+94045)
	a = m.M
	if as < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto o
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
B:
	aB = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aB == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aC == 0 {
		goto t
	}
	O = e + 4
	if O != 3 {
		d = d + 16
		e = O
		goto A
	}
	goto e
v:
	aG = m.Env.PyObject_SetAttr(m, c, P, g)
	a = m.M
	R = aG
	goto w
x:
	aH = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[276])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aI)+76))
	if U == 0 {
		goto I
	}
	aJ = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, f)
	a = m.M
	V = aJ
J:
	if 0 <= V {
		goto K
	}
	B = 55
	goto l
I:
	aK = m.Env.PyObject_SetAttr(m, c, T, f)
	a = m.M
	V = aK
	goto J
K:
	aL = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[277])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aM)+76))
	if X == 0 {
		goto L
	}
	aN = m.G5
	aO = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, aN)
	a = m.M
	Y = aO
M:
	if 0 <= Y {
		goto N
	}
	B = 56
	goto l
L:
	aP = m.G5
	aQ = m.Env.PyObject_SetAttr(m, c, W, aP)
	a = m.M
	Y = aQ
	goto M
N:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		h = Z
		goto m
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	h = ab
	goto m
}
func Fn11392(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[278])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[279])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[280])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[278])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[278]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[279]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[279])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[281])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[281]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[278]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[279])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[279])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[279]))) = aF + 1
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
func Fn11546(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn11784(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
