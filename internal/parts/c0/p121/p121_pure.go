//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p120"
	"unsafe"
)

func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Z, c, aa, r, s, y, t, ab, ac, f, n, ad, ae, af, o int32
	var z, d, ag, A, ah, B, ai, p, aj, ak, al, C, D, am, b, an int32
	var E, ao, ap, aq, ar, g, u, F, G, as, H, at, au, av, aw, ax int32
	var I, ay, J, az, h, aA, v, aB, K, aC, aD, aE, i, w, L, N int32
	var aF, O, aG, aH, aI, aJ, aK, P, aL, Q, aM, j, aN, R, S, aO int32
	var aP, aQ, e, T, U, aR, aS, k, V, l, W, X, Y, q int32
	var aT int64
	_, _ = af, al
	x = 0
	Z = m.G0
	c = Z - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = x
	aa = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aT
	if l3 == x {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 52893
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 125401
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, p+124823, c)
	a = m.M
b:
	Y = m.G1
	Fn389(m, Y+52874, 3196, Y+2451)
	a = m.M
	q = 0
f:
	m.G0 = c + 80
	return q
k:
	if b == 0 {
		goto g
	}
	an = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	if b == E {
		e = 1
		goto a
	}
	ao = m.G5
	if b == ao {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = m.G17
	if ap != aq {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ar != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = g & 32
	F = int32(uint32(g)>>2) & 7
	if F == 1 {
		goto s
	}
	if F != 2 {
		goto t
	}
	if u == 0 {
		goto u
	}
	if g&64 != 0 {
		goto v
	}
	G = 28
w:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b+G))))
	h = as
c:
	if h != 110 {
		goto h
	}
	e = 1
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	aR = m.G30
	aS = m.G31
	if e != 0 {
		goto x
	}
	k = aR
y:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		l = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	l = k
m:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		q = l
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		q = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = l
	goto f
z:
	am = m.Env.PyObject_GetAttr(m, d, A)
	a = m.M
	b = am
	goto k
A:
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
d:
	ag = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if B == 0 {
		goto z
	}
	ai = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	b = ai
	goto k
i:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		d = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	d = o
	goto d
j:
	t = 0
	ab = m.G1
	ac = Fn526(m, l3, l1+l2<<2, c+64, t, c+76, l2, r, ab+52893, t)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ac < t {
		goto A
	}
	if l2 != 0 {
		d = f
		goto d
	}
	if f != 0 {
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n + 52893
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+124823, c+32)
	a = m.M
	goto b
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s
	goto j
q:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	aQ = m.G5
	e = base.B2i32(aP == aQ)
	goto a
g:
	Fn369(m, b)
	a = m.M
	S = m.G1
	Fn389(m, S+52874, 3198, S+2451)
	a = m.M
	l = 0
	goto m
h:
	aB = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3])))
	if b == K {
		e = 1
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = m.G17
	if aC != aD {
		goto C
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aE != 1 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = i & 32
	L = int32(uint32(i)>>2) & 7
	if L == 1 {
		goto D
	}
	if L != 2 {
		goto E
	}
	if w == 0 {
		goto F
	}
	if i&64 != 0 {
		goto G
	}
	N = 28
H:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b+N))))
	j = aF
e:
	if j != 78 {
		goto n
	}
	e = 1
	goto a
r:
	aA = m.Env.PyObject_RichCompare(m, b, E, int32(2))
	a = m.M
	v = Fn424(m, aA)
	a = m.M
	if v < 0 {
		goto g
	}
	if v != 0 {
		e = v
		goto a
	}
	goto h
t:
	if u == 0 {
		goto I
	}
	if g&64 != 0 {
		goto J
	}
	I = 28
K:
	J = b + I
L:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	h = az
	goto c
u:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	h = ax
	goto c
s:
	if u == 0 {
		goto M
	}
	if g&64 != 0 {
		goto N
	}
	H = 28
O:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+H))))
	h = at
	goto c
v:
	G = 20
	goto w
M:
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	h = av
	goto c
N:
	H = 20
	goto O
I:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = ay
	goto L
J:
	I = 20
	goto K
C:
	aN = m.Env.PyObject_RichCompare(m, b, K, int32(2))
	a = m.M
	R = Fn424(m, aN)
	a = m.M
	if 0 <= R {
		e = R
		goto a
	}
	goto g
n:
	e = 0
	goto a
E:
	if w == 0 {
		goto P
	}
	if i&64 != 0 {
		goto Q
	}
	P = 28
R:
	Q = b + P
S:
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = aM
	goto e
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	j = aK
	goto e
D:
	if w == 0 {
		goto T
	}
	if i&64 != 0 {
		goto U
	}
	O = 28
V:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+O))))
	j = aG
	goto e
G:
	N = 20
	goto H
T:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	j = aI
	goto e
U:
	O = 20
	goto V
P:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = aL
	goto S
Q:
	P = 20
	goto R
x:
	k = aS
	goto y
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aQ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 43477
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125401
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, q+124823, b)
	a = m.M
a:
	ah = m.G1
	Fn389(m, ah+43458, 4152, ah+2451)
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
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[5])))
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
	Fn369(m, z)
	a = m.M
	Fn369(m, y)
	a = m.M
	Fn369(m, x)
	a = m.M
	ae = m.G1
	Fn389(m, ae+43458, 4154, ae+2451)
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
	D = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4])))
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
	an = Fn526(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, am+43477, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 43477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125401
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, o+124823, b+32)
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
	i = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[6])))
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
	c = Fn395(m, g, h, 0)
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
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, ar, b, d, as, at, D, au, av, aw, E, F, ax, ay, az, o int32
	var aA, G, H, I, aB, c, w, k, J, aC, aD, aE, K, aF, aG, aH int32
	var aI, x, p, L, N, aJ, aK, O, aL, aM, aN, e, P, aO, aP, h int32
	var y, Q, R, S, aQ, aR, aS, aT, aU, aV, aW, aX, T, U, aY, g int32
	var V, W, X, Y, Z, l, aZ, aa, ab, z, a0, ac, a1, a2, n, a3 int32
	var ad, ae, af, ag, ah, q, ai, aj, a4, a5, a6, a7, a8, r, i, j int32
	var s, t, ak, al, f, u, am, an, A, a9, ao, v, B int32
	var ba, bb, ap, aq int64
	var bc float64
	_, _, _ = az, aN, a8
	C = 0
	ar = m.G0
	b = ar - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto s
	case 1:
		goto t
	default:
		B = C
	}
j:
	m.G0 = b + 48
	return B
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn430(m, l0)
	a = m.M
	B = v
	goto j
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	A = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == A {
		v = A
		goto d
	}
	ao = m.G1
	Fn797(m)
	a = m.M
	Fn389(m, ao+33882, f, ao+2451)
	a = m.M
	v = A
	goto d
k:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		f = s
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = s
	goto a
b:
	if j == 0 {
		f = i
		goto a
	}
	s = i
	t = j
	goto k
e:
	i = 6463
	j = r
	goto b
l:
	k = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k != 0 {
		goto u
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto m
	}
	aC = m.G22
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn441(m, J, aD)
	a = m.M
	if aE != 0 {
		goto v
	}
	i = 6464
	j = c
	goto b
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	if l2 == I {
		r = H
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = H
	w = aB
	goto l
s:
	at = m.G5
	if l2 == at {
		goto w
	}
	D = 6463
	if l2 == 0 {
		f = D
		goto a
	}
	au = m.G1
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+34698)
	a = m.M
	f = D
	goto a
w:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = F + 117654
		ax = m.G27
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, F+11197, b)
		a = m.M
		f = 6464
		goto a
	}
	o = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if o == 0 {
		f = 6464
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	if G != 0 {
		c = o
		w = G
		goto l
	}
	s = 6464
	t = o
	goto k
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if z == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a0 == 0 {
		goto o
	}
	ac = 6463
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = m.G5
	n = m.Env.PySlice_New(m, a1, l, a2)
	a = m.M
	if n == 0 {
		i = ac
		j = c
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ad = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, aa, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if ad == 0 {
		i = ac
		j = c
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = ad
	goto j
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		v = X
		goto d
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	v = Z
	goto d
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
u:
	K = m.G5
	if k == K {
		x = K
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = m.G36
	if aF == aG {
		x = k
		goto h
	}
	aH = Fn709(m, b+44)
	a = m.M
	if 0 <= aH {
		goto x
	}
	i = 6464
	j = c
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	if p == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK != 0 {
		goto y
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 9661
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, O+77819, b+16)
	a = m.M
	r = c
	goto e
x:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = aI
	goto h
y:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = m.G36
	aP = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
	if P != aO {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&1 == 0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	l = h
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g != 0 {
		l = g
		goto n
	}
	r = c
	goto e
C:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R != 0 {
		goto D
	}
	U = T
E:
	aY = m.Env.PyLong_FromLong(m, U+3)
	a = m.M
	g = aY
	goto c
z:
	aV = m.G35
	if P != aV {
		goto F
	}
	bc = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aW = m.Env.PyFloat_FromDouble(m, base.F64_add(bc, float64(3)))
	a = m.M
	g = aW
	goto c
A:
	R = y & 2
	S = int32(uint32(y) >> 3)
	if S == 1 {
		goto C
	}
	if S != 2 {
		goto G
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ap = ba<<30 | bb
	if R != 0 {
		goto H
	}
	aq = ap
I:
	aQ = m.Env.PyLong_FromLongLong(m, aq+3)
	a = m.M
	g = aQ
	goto c
G:
	aR = m.G36
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	g = aU
	goto c
H:
	aq = 0 - ap
	goto I
F:
	aX = m.Env.PyNumber_Add(m, e, h)
	a = m.M
	g = aX
	goto c
D:
	U = 0 - T
	goto E
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = m.G1
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+82676, b+32)
	a = m.M
	r = c
	goto e
}
func Fn1559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4880
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125401
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+124823, b)
	a = m.M
a:
	w = m.G1
	Fn1374(m, w+4828, 444, w+2848)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn1558(m, l0, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn1558(m, l0, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn1500(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+4880, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 4880
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125401
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+124823, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, b, as, y, at, z, au, av, aw, d, A, B, ax, s, ay, i int32
	var C, D, az, aA, aB, E, e, aC, F, aD, G, aE, aF, c, H, I int32
	var g, J, t, aG, aH, j, K, L, aI, aJ, u, v, N, O, P, Q int32
	var k, h, R, S, l, T, U, V, W, X, Y, aK, aL, Z, aa, ab int32
	var ac, ad, p, ae, af, ag, ah, ai, aj, n, o, ak, al, am, an, q int32
	var ao, ap, f, w, aM, aq, r, x int32
	ar = m.G0
	b = ar - 16
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto s
	case 1:
		goto t
	default:
		x = 0
	}
g:
	m.G0 = b + 16
	return x
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1385(m, l0)
	a = m.M
	x = r
	goto g
a:
	w = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aM == w {
		r = w
		goto b
	}
	aq = m.G1
	Fn1569(m)
	a = m.M
	Fn1374(m, aq+111905, f, aq+2848)
	a = m.M
	r = w
	goto b
h:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if o == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c:
	q = 527
	if n == 0 {
		f = q
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		f = q
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = q
	goto a
j:
	n = 0
	o = aj
	goto h
d:
	aj = 0
	goto j
t:
	if l2 != 0 {
		goto u
	}
	f = 527
	goto a
s:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = m.G5
	if l2 == at {
		goto v
	}
	z = 526
	if l2 == 0 {
		f = z
		goto a
	}
	au = m.G1
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+34698)
	a = m.M
	f = z
	goto a
v:
	d = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
w:
	B = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ax, s, ay)
	a = m.M
	if i == 0 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		e = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	e = i
k:
	aC = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[11])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if G == 0 {
		goto y
	}
	aE = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	c = aE
z:
	if c == 0 {
		aj = e
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	g = *(*int32)(unsafe.Add(a, uint32(y)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
A:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	j = m.Env.PyObject_VectorcallMethod(m, aH, b+8, int32(-2147483647), t)
	a = m.M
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
	if j == 0 {
		n = c
		o = t
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G43
	if aI == aJ {
		goto B
	}
	k = c
	h = 0
	R = b + 12
	S = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	l = Fn1366(m, k, R, S)
	a = m.M
	if h == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Z = m.Env.PyObject_VectorcallMethod(m, aL, b+8, int32(-2147483646), int32(0))
	a = m.M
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
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if Z != 0 {
		goto D
	}
	f = 527
	goto a
x:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto E
	}
	az = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, D, aA)
	a = m.M
	if aB == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	E = Fn1377(m, s)
	a = m.M
	if E == 0 {
		goto d
	}
	e = E
	goto k
y:
	aF = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	c = aF
	goto z
B:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
F:
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
G:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto r
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	k = u
	h = v
	R = b + 8
	S = 2
	goto C
D:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	x = Z
	goto g
u:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		r = ag
		goto b
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	r = ai
	goto b
}
func Fn2168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, af, b, ag, r, s, A, ah, ai, g, n, aj, ak, al, o, B int32
	var e, C, am, t, an, i, D, ao, p, ap, aq, ar, E, F, G, H int32
	var as, at, au, u, av, v, j, I, aw, ax, J, K, L, N, O, ay int32
	var w, az, k, P, Q, aA, aB, aC, R, d, aD, S, aE, T, aF, aG int32
	var c, q, U, V, aH, aI, W, X, x, Y, Z, aa, y, ab, f, ac int32
	var h, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	z = 0
	af = m.G0
	b = af - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == z {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 465
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+124823, b)
	a = m.M
b:
	N = m.G1
	Fn2025(m, N+442, 234, N+2220)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
d:
	if e == 0 {
		l = h
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		l = h
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		l = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = h
	goto c
a:
	ac = m.G1
	Fn2025(m, ac+442, f, ac+2220)
	a = m.M
	h = 0
	goto d
f:
	O = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	w = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ay, w, az)
	a = m.M
	if k == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		d = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	d = k
k:
	aD = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[17])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if T == 0 {
		goto t
	}
	aF = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	c = aF
u:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto v
	}
	if 1073741823 < q {
		goto l
	}
	U = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	W = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto g
	}
	x = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Z = x
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y
x:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if W != 0 {
		h = W
		goto d
	}
	f = 239
	goto a
h:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		h = J
		goto d
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	h = L
	goto d
m:
	if 1073741823 < v {
		goto n
	}
	I = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aw = m.G5
	if j != aw {
		goto f
	}
	goto h
y:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto o
	}
	as = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, H, at)
	a = m.M
	if au != 0 {
		goto z
	}
	f = 236
	goto a
A:
	G = D + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	v = G
	j = i
	goto m
B:
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	C = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16])))
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, am, t, an)
	a = m.M
	if i == 0 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D < 1073741824 {
		goto A
	}
	ao = m.G5
	if i == ao {
		goto h
	}
	goto f
i:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	e = o
	goto e
j:
	ah = m.G1
	ai = Fn2136(m, l3, l1+l2<<2, b+56, b+52, l2, r, ah+465)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai < 0 {
		goto B
	}
	if l2 != 0 {
		e = g
		goto e
	}
	if g != 0 {
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 465
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+124823, b+32)
	a = m.M
	goto b
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto j
o:
	u = Fn2032(m, t)
	a = m.M
	if u != 0 {
		goto D
	}
	f = 236
	goto a
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
D:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	v = av
	j = u
	goto m
n:
	ax = m.G5
	if j != ax {
		goto f
	}
	goto h
s:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto p
	}
	aA = m.G11
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_GivenExceptionMatches(m, Q, aB)
	a = m.M
	if aC != 0 {
		goto E
	}
	f = 239
	goto a
p:
	R = Fn2032(m, w)
	a = m.M
	if R != 0 {
		d = R
		goto k
	}
	f = 239
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
t:
	aG = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	c = aG
	goto u
v:
	y = 239
	if 1073741823 < q {
		f = y
		goto a
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		f = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = y
	goto a
}
func Fn2897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 92653
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = f + 6360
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
	T = f + 30796
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+124823, b)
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
	Fn2382(m, W+92623, 121, W+2328)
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
	Fn2382(m, af+92623, 121, af+2328)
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
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	s = Fn2895(m, aI, aH+1377, aJ, c, aK, aL, aM)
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
	q = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[23])))
	if O < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[23]))) = Q
	g = *(*int32)(unsafe.Add(a, uint32(P+933860+Q<<2)+3496))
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
	at = Fn2878(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+92653)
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
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92653
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+124823, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[21])))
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
	R = f + 7330
	goto s
t:
	S = 1
	goto u
v:
	T = f + 125401
	goto w
}
func Fn2899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 117215
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = f + 6360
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
	T = f + 30796
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+124823, b)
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
	Fn2382(m, W+117185, 124, W+2328)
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
	Fn2382(m, af+117185, 124, af+2328)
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
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	s = Fn2895(m, aI, aH+1378, aJ, c, aK, aL, aM)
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
	q = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	if O < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[30]))) = Q
	g = *(*int32)(unsafe.Add(a, uint32(P+933860+Q<<2)+3532))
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
	at = Fn2878(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+117215)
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
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 117215
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+124823, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[21])))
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
	R = f + 7330
	goto s
t:
	S = 1
	goto u
v:
	T = f + 125401
	goto w
}
func Fn2921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 72766
	aE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = f + 6360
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
	T = f + 30796
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, f+124823, b)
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
	Fn2382(m, W+72736, 161, W+2328)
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
	Fn2382(m, af+72736, 161, af+2328)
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	q = Fn2895(m, aK, aJ+1389, aL, c, aM, aN, aO)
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
	o = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[35])))
	if O < 1 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aC != 16 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[35]))) = Q
	g = *(*int32)(unsafe.Add(a, uint32(P+933860+Q<<2)+3928))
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
	at = Fn2878(m, l3, l1+l2<<2, b+56, b+72, l2, t, as+72766)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 72766
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, k+124823, b+32)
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
	R = f + 7330
	goto s
t:
	S = 1
	goto u
v:
	T = f + 125401
	goto w
}
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, C, at, D, v, w, E, x, F, au, av, G, j, H, y int32
	var aw, k, ax, ay, az, l, I, J, n, K, z, A, L, o, N, e int32
	var O, p, B, P, aA, Q, R, g, aB, f, aC, S, T, U, aD, aE int32
	var aF, q, V, W, X, aG, Y, Z, aa, ab, c, ac, ad, aH, r, aI int32
	var aJ, ae, aK, s, af, ag, h, ah, ai, aj, ak, al, am, d, t, an int32
	var ao, u, ap, aq, i int32
	var aL, ar int64
	_, _, _, _ = az, aB, aC, aF
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aL = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4419
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = f + 6360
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
	U = f + 30796
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+124823, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	X = m.G1
	Fn3449(m, X+4351, 290, X+1025)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		i = d
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		i = d
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = am
	goto a
h:
	ah = m.G1
	Fn3449(m, ah+4351, 290, ah+1025)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		d = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	ak = 0
	if aj != 0 {
		d = ak
		goto a
	}
	al = h
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
y:
	aH = m.G2
	r = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	s = Fn3656(m, aI, aH+2114, aJ, c, ae, ae, aK)
	a = m.M
	if s == 0 {
		h = c
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		d = s
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag == 0 {
		al = c
		am = s
		goto l
	}
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Y = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, p, 0)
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
	p = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[41])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	if P < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aA != 16 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[42]))) = R
	g = *(*int32)(unsafe.Add(a, uint32(Q+942068+R<<2)+2132))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aB = m.Env.PyObject_Init(m, g, p)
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
	av = Fn3645(m, l3, l1+l2<<2, b+56, b+72, l2, v, au+4419)
	a = m.M
	if av < 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		y = G
		goto A
	}
	j = *(*int32)(unsafe.Add(a, uint32(D)+8))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	y = j
A:
	if l2 != 0 {
		e = y
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 4419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, k+124823, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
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
		e = z
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(D)+8))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	e = o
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
	S = f + 7330
	goto s
t:
	T = 1
	goto u
v:
	U = f + 125401
	goto w
}
func Fn4270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, ag, b, ah, q, r, w, ai, aj, g, k, ak, al, am, l, x int32
	var c, an, y, ao, z, ap, n, aq, ar, as, A, B, at, i, C, D int32
	var au, E, av, s, aw, j, F, G, ax, ay, az, H, aA, I, aB, J int32
	var aC, aD, d, K, L, N, aE, aF, O, P, t, Q, R, S, e, aG int32
	var T, aH, U, aI, aJ, V, aK, aL, aM, aN, W, X, o, Y, Z, u int32
	var aa, ab, f, ac, h, ad, ae, af, p int32
	var aO int64
	_, _ = am, as
	v = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	ah = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == v {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 30445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+124823, b)
	a = m.M
b:
	af = m.G1
	Fn4009(m, af+29976, 266, af+2358)
	a = m.M
	p = 0
e:
	m.G0 = b + 64
	return p
j:
	if i != 0 {
		goto q
	}
	f = 273
a:
	ac = m.G1
	Fn4009(m, ac+29976, f, ac+2358)
	a = m.M
	h = 0
c:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		p = h
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = h
	goto e
r:
	at = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	i = at
	goto j
s:
	if g == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	an = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[48])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if z == 0 {
		goto r
	}
	ap = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	i = ap
	goto j
h:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	c = l
	goto d
i:
	ai = m.G1
	aj = Fn4222(m, l3, l1+l2<<2, b+56, b+52, l2, q, ai+30445)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < 0 {
		goto s
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 30445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124823, b+32)
	a = m.M
	goto b
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto i
q:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto k
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	au = m.G5
	if i != au {
		goto u
	}
	E = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[51])))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, av, s, aw)
	a = m.M
	if j == 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		e = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
	e = j
l:
	aG = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[52])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	if U == 0 {
		goto w
	}
	aI = m.G1
	aJ = m.Env.Py_EnterRecursiveCall(m, aI+19531)
	a = m.M
	if aJ != 0 {
		goto f
	}
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, e, T, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if V != 0 {
		o = V
		goto m
	}
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK != 0 {
		goto f
	}
	aL = m.G1
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+56327)
	a = m.M
f:
	u = 274
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		f = u
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = u
	goto a
u:
	aA = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[48])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if J == 0 {
		goto x
	}
	aC = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	d = aC
y:
	K = 276
	if d == 0 {
		f = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
z:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	O = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483647), N)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto g
	}
	t = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		R = t
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto g
	}
	R = Q
A:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if O != 0 {
		h = O
		goto c
	}
	f = K
	goto a
v:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto n
	}
	ax = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, G, ay)
	a = m.M
	if az != 0 {
		goto B
	}
	f = 274
	goto a
n:
	H = Fn4012(m, s)
	a = m.M
	if H != 0 {
		e = H
		goto l
	}
	f = 274
	goto a
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
x:
	aD = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	d = aD
	goto y
m:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		h = o
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = o
	goto c
w:
	W = 0
	X = m.Env.PyObject_Call(m, e, T, W)
	a = m.M
	if X == W {
		goto f
	}
	o = X
	goto m
}
func Fn4356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, av, K, h, f, aw, L, ax, ay, c, N, az int32
	var aA, n, O, y, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, i, o, aB, aC, aD, p, ac, ad, q, ae, af, ag, j int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 12627
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124823, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ag = m.G1
	Fn4009(m, ag+12502, 721, ag+2358)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 12627
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30796
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+124823, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[55])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto t
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = ax
u:
	if c == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	y = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		Q = y
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
w:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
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
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
l:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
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
o:
	ao = m.G1
	ap = Fn4222(m, l3, A, b+56, b+72, l2, k, ao+12627)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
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
	ak = Fn4222(m, l3, A, b+56, b+72, l2, k, aj+12627)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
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
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto s
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	ay = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = ay
	goto u
j:
	X = m.G1
	Fn4009(m, X+12502, 722, X+2358)
	a = m.M
	g = 0
	goto l
}
func Fn4362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, av, K, h, f, aw, L, ax, ay, c, N, az int32
	var aA, n, O, y, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, i, o, aB, aC, aD, p, ac, ad, q, ae, af, ag, j int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 66871
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124823, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ag = m.G1
	Fn4009(m, ag+66753, 733, ag+2358)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 66871
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30796
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+124823, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[55])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto t
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = ax
u:
	if c == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	y = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		Q = y
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
w:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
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
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
l:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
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
o:
	ao = m.G1
	ap = Fn4222(m, l3, A, b+56, b+72, l2, k, ao+66871)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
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
	ak = Fn4222(m, l3, A, b+56, b+72, l2, k, aj+66871)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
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
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto s
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	ay = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = ay
	goto u
j:
	X = m.G1
	Fn4009(m, X+66753, 734, X+2358)
	a = m.M
	g = 0
	goto l
}
func Fn4570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aj, b, ak, w, x, D, al, am, d, l, an, ao, ap, n, E int32
	var c, F, h, aq, y, e, ar, G, z, o, as, at, au, H, I, J int32
	var A, K, av, p, f, g, aw, L, ax, N, ay, az, i, aA, aB, aC int32
	var O, q, P, Q, R, S, T, U, B, V, aD, aE, aF, j, W, aG int32
	var X, Y, r, s, Z, aa, k, t, ab, ac, u, ad, ae, af, ag, ah int32
	var ai, v int32
	var aH int64
	_, _ = ap, au
	C = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	ak = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == C {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 70271
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+124823, b)
	a = m.M
a:
	ai = m.G1
	Fn4395(m, ai+70241, 432, ai+1687)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
m:
	aw = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[59])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if N == 0 {
		goto p
	}
	ay = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	i = ay
q:
	if i != 0 {
		goto r
	}
	aA = m.G4
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = Fn4555(m, h, aB)
	a = m.M
	if aC != 0 {
		goto s
	}
	Fn4538(m, h, f, p, g)
	a = m.M
	k = 441
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	af = m.G1
	Fn4395(m, af+70241, k, af+1687)
	a = m.M
c:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		v = i
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		v = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = i
	goto e
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
u:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
v:
	av = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	p = e
	f = A
	g = av
	goto m
w:
	if d == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(h)+92))
	y = aq
x:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	if e == 0 {
		goto y
	}
	ar = m.G5
	if e != ar {
		goto t
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if G != 0 {
		y = G
		goto x
	}
	z = 0
	p = z
	f = z
	g = z
	goto m
k:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < E {
		c = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
	c = n
	goto d
l:
	al = m.G1
	am = Fn4519(m, l3, l1+l2<<2, b+56, b+52, l2, w, al+70271)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < 0 {
		goto w
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 70271
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+124823, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto l
p:
	az = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	i = az
	goto q
s:
	B = m.G1
	Fn4395(m, B+70241, 441, B+1687)
	a = m.M
	Fn4537(m, h, b+76, b+72, b+68)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	aD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = m.G6
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	j = Fn4386(m, aF, b+60, -2147483647)
	a = m.M
	if j == V {
		goto h
	}
	W = 0
	aG = m.G5
	Fn4429(m, j, W, W, aG)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4538(m, h, f, p, g)
	a = m.M
	s = 443
	if r == 0 {
		k = s
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		k = s
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = s
	goto b
r:
	O = *(*int32)(unsafe.Add(a, uint32(h)+92))
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	if q == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
}
func Fn4979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, an, b, p, ao, ap, w, aq, ar, as, x, at, q, au, i, y int32
	var z, av, aw, ax, A, B, e, ay, C, az, D, aA, aB, c, E, F int32
	var G, aC, r, aD, j, H, I, aE, aF, aG, J, f, aH, K, aI, L int32
	var aJ, aK, g, N, O, aL, aM, s, t, P, Q, R, S, k, h, T int32
	var U, aN, aO, l, V, W, X, Y, Z, aa, ab, ac, ad, ae, n, af int32
	var ag, o, ah, ai, u, aj, ak, d, aP, al, aQ, am int32
	var aR int64
	v = 0
	an = m.G0
	b = an - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ao {
	case 0:
		goto r
	case 1:
		goto s
	default:
		am = v
	}
t:
	m.G0 = b + 32
	return am
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	am = aQ
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto g
a:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aP == 0 {
		goto b
	}
	al = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, al+44422, d, al+2676)
	a = m.M
	goto b
c:
	ay = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[63])))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if D == 0 {
		goto u
	}
	aA = m.T0[D].(func(*base.Module, int32, int32) int32)(m, e, C)
	a = m.M
	c = aA
v:
	if c == 0 {
		o = e
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	G = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[61])))
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aC, r, aD)
	a = m.M
	if j == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	f = j
j:
	aH = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[65])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if L == 0 {
		goto x
	}
	aJ = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	g = aJ
y:
	if g == 0 {
		o = f
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G43
	if aL == aM {
		goto z
	}
	k = c
	h = 0
	T = b | 4
	U = -2147483643
A:
	aR = *(*int64)(unsafe.Add(a, uint32(p)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(aR, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	l = Fn4629(m, k, T, U)
	a = m.M
	if h == 0 {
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
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	ab = 564
	if l == 0 {
		d = ab
		goto a
	}
	ac = Fn4904(m, l0, l, b+28)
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
	if ac == 1 {
		goto B
	}
	if ac != 0 {
		d = ab
		goto a
	}
	goto b
s:
	if l2 != 0 {
		goto C
	}
	d = 564
	goto a
r:
	ap = m.G5
	if l2 == ap {
		goto D
	}
	w = 545
	if l2 == 0 {
		d = w
		goto a
	}
	aq = m.G1
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+79133)
	a = m.M
	d = w
	goto a
D:
	x = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[61])))
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, at, q, au)
	a = m.M
	if i == 0 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	e = i
	goto c
E:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto o
	}
	av = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, z, aw)
	a = m.M
	if ax != 0 {
		goto F
	}
	d = 564
	goto a
o:
	A = Fn4636(m, q)
	a = m.M
	if A != 0 {
		e = A
		goto c
	}
	d = 564
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
u:
	aB = m.Env.PyObject_GetAttr(m, e, C)
	a = m.M
	c = aB
	goto v
e:
	u = 564
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = u
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = u
	goto a
h:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if c != 0 {
		goto e
	}
	d = 564
	goto a
w:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto H
	}
	aE = m.G11
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, I, aF)
	a = m.M
	if aG == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	J = Fn4636(m, r)
	a = m.M
	if J == 0 {
		goto e
	}
	f = J
	goto j
x:
	aK = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	g = aK
	goto y
z:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
I:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
J:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto q
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	k = s
	h = t
	T = b
	U = 6
	goto A
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn5960(m *base.Module) int32 {
	a := m.M
	var O, b, u, c, h, P, Q, R, S, T, v, i, U, V, W, X int32
	var Y, w, e, Z, aa, ab, ac, ad, ae, x, j, af, ag, ah, ai, aj int32
	var y, k, ak, al, am, an, ao, z, f, ap, aq, ar, as, at, au, A int32
	var g, av, aw, ax, ay, az, aA, B, l, aB, aC, aD, aE, aF, C, d int32
	var aG, aH, aI, aJ, aK, aL, aM, D, n, aN, aO, aP, aQ, aR, E, o int32
	var aS, aT, aU, aV, aW, F, p, aX, aY, aZ, a0, a1, G, q, a2, a3 int32
	var a4, a5, a6, H, I, J, s, K, t, L, N, r int32
	O = m.G0
	b = O - 64
	m.G0 = b
	u = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		r = u
		goto b
	}
	h = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	v = Fn5985(m, b+48, b+52, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	w = Fn5985(m, b+44, b+52, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	x = Fn5985(m, b+40, b+52, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	y = Fn5985(m, b+36, b+52, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	z = Fn5985(m, b+32, b+52, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))) = z
	if z == 0 {
		goto a
	}
	f = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	A = Fn5985(m, b+28, b+52, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))) = A
	if A == 0 {
		goto a
	}
	g = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	B = Fn5985(m, b+24, b+52, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	C = Fn5985(m, b+20, b+52, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95]))) = C
	if C == 0 {
		goto a
	}
	d = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	D = Fn5985(m, b+16, b+52, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))) = D
	if D == 0 {
		goto a
	}
	n = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	E = Fn5985(m, b+12, b+52, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	F = Fn5985(m, b+8, b+52, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	G = Fn5985(m, b+4, b+52, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110]))) = G
	if G == 0 {
		goto a
	}
	q = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	H = Fn5985(m, b, b+52, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[112]))) = H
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
	m.G0 = b + 64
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
func Fn6151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 70083
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = f + 6360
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
	T = f + 30796
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+124823, b)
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
	Fn5984(m, W+69962, 137, W+1449)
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
	Fn5984(m, af+69962, 137, af+1449)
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
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	s = Fn6137(m, aI, aH+3788, aJ, c, aK, aL, aM)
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
	q = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[116])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	if O < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[117]))) = Q
	g = *(*int32)(unsafe.Add(a, uint32(P+959476+Q<<2)+960))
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
	at = Fn6130(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+70083)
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
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 70083
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+124823, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[115])))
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
	R = f + 7330
	goto s
t:
	S = 1
	goto u
v:
	T = f + 125401
	goto w
}
func Fn6750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 43453
	aE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = f + 6360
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
	T = f + 30796
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, f+124823, b)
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
	Fn6553(m, W+43420, 226, W+2799)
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
	Fn6553(m, af+43420, 226, af+2799)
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
y:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	q = Fn6728(m, aK, aJ+4140, aL, c, aM, aN, aO)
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
	o = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[123])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[124])))
	if O < 1 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aC != 16 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[124]))) = Q
	g = *(*int32)(unsafe.Add(a, uint32(P+962772+Q<<2)+1896))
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
	at = Fn6710(m, l3, l1+l2<<2, b+56, b+72, l2, t, as+43453)
	a = m.M
	if at < 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		w = D
		goto A
	}
	au = m.G30
	E = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < E {
		goto B
	}
	av = m.G30
	*(*int32)(unsafe.Add(a, uint32(av))) = E + 1
B:
	F = m.G30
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 43453
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, k+124823, b+32)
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
	aA = m.G30
	K = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < K {
		goto F
	}
	aB = m.G30
	*(*int32)(unsafe.Add(a, uint32(aB))) = K + 1
F:
	L = m.G30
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
	R = f + 7330
	goto s
t:
	S = 1
	goto u
v:
	T = f + 125401
	goto w
}
func Fn6771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, am, b, A, B, c, C, s, t, D, u, E, F, G, an, ao int32
	var H, ap, I, aq, J, i, K, v, w, L, ar, N, O, x, d, e int32
	var as, at, au, av, P, y, Q, z, R, aw, S, ax, T, f, ay, U int32
	var az, j, V, W, k, X, Y, Z, aa, ab, aA, ac, aB, aC, l, aD int32
	var aE, aF, g, n, aG, aH, aI, o, ad, ae, p, af, ag, q, ah, ai int32
	var aj, ak, al, h int32
	var aJ, aK int64
	_, _ = aF, aI
	r = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = 2
	if A < l2 {
		goto m
	}
	B = A
n:
	c = m.Env.PyTuple_FromArray(m, l1+8, B+-2)
	a = m.M
	if c == 0 {
		h = r
		goto a
	}
	C = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto j
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
o:
	F = 2
	if l2 < F {
		goto s
	}
	G = F
t:
	an = m.G1
	ao = Fn6710(m, l3, l1+l2<<2, b+64, b+80, G, s, an+49886)
	a = m.M
	if ao < 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		i = H
		goto u
	}
	ap = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < I {
		goto v
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = I + 1
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	i = J
u:
	if 1 < l2 {
		f = i
		goto b
	}
	K = (2 - l2) & 3
	if K == 0 {
		x = l2
		goto w
	}
	v = b + 80 + l2<<2
	w = l2
	L = K
x:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if ar == 0 {
		g = w
		goto c
	}
	N = w + 1
	O = L + -1
	if O != 0 {
		v = v + 4
		w = N
		L = O
		goto x
	}
	x = N
w:
	if uint32(l2+1) < 3 {
		f = i
		goto b
	}
	d = b + 80 + x<<2
	e = x
y:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as == 0 {
		g = e
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if at != 0 {
		goto z
	}
	g = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 49886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+124823, b+32)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aj {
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
	al = m.G1
	Fn6553(m, al+49853, 443, al+2799)
	a = m.M
	h = r
a:
	m.G0 = b + 96
	return h
m:
	B = l2
	goto n
A:
	g = e + 2
	goto c
B:
	g = e + 3
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, l+124823, b)
	a = m.M
	goto d
b:
	ay = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < U {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = U + 1
D:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = m.G5
	if 1073741824 <= ab {
		h = aA
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	aB = m.G5
	if ac != 0 {
		h = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = m.G5
	h = aC
	goto a
i:
	if l2 < 2 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	aw = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < S {
		goto G
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = S + 1
G:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	f = T
	goto b
s:
	G = l2
	goto t
z:
	au = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if au == 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if av == 0 {
		goto B
	}
	P = e + 4
	if P != 2 {
		d = d + 16
		e = P
		goto y
	}
	f = i
	goto b
}
func Fn6772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, am, b, A, B, c, C, s, t, D, u, E, F, G, an, ao int32
	var H, ap, I, aq, J, i, K, v, w, L, ar, N, O, x, d, e int32
	var as, at, au, av, P, y, Q, z, R, aw, S, ax, T, f, ay, U int32
	var az, j, V, W, k, X, Y, Z, aa, ab, aA, ac, aB, aC, l, aD int32
	var aE, aF, g, n, aG, aH, aI, o, ad, ae, p, af, ag, q, ah, ai int32
	var aj, ak, al, h int32
	var aJ, aK int64
	_, _ = aF, aI
	r = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = 2
	if A < l2 {
		goto m
	}
	B = A
n:
	c = m.Env.PyTuple_FromArray(m, l1+8, B+-2)
	a = m.M
	if c == 0 {
		h = r
		goto a
	}
	C = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto j
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
o:
	F = 2
	if l2 < F {
		goto s
	}
	G = F
t:
	an = m.G1
	ao = Fn6710(m, l3, l1+l2<<2, b+64, b+80, G, s, an+49886)
	a = m.M
	if ao < 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		i = H
		goto u
	}
	ap = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < I {
		goto v
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = I + 1
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	i = J
u:
	if 1 < l2 {
		f = i
		goto b
	}
	K = (2 - l2) & 3
	if K == 0 {
		x = l2
		goto w
	}
	v = b + 80 + l2<<2
	w = l2
	L = K
x:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if ar == 0 {
		g = w
		goto c
	}
	N = w + 1
	O = L + -1
	if O != 0 {
		v = v + 4
		w = N
		L = O
		goto x
	}
	x = N
w:
	if uint32(l2+1) < 3 {
		f = i
		goto b
	}
	d = b + 80 + x<<2
	e = x
y:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as == 0 {
		g = e
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if at != 0 {
		goto z
	}
	g = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 49886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+124823, b+32)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aj {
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
	al = m.G1
	Fn6553(m, al+49853, 451, al+2799)
	a = m.M
	h = r
a:
	m.G0 = b + 96
	return h
m:
	B = l2
	goto n
A:
	g = e + 2
	goto c
B:
	g = e + 3
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, l+124823, b)
	a = m.M
	goto d
b:
	ay = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < U {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = U + 1
D:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = m.G5
	if 1073741824 <= ab {
		h = aA
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	aB = m.G5
	if ac != 0 {
		h = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = m.G5
	h = aC
	goto a
i:
	if l2 < 2 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	aw = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < S {
		goto G
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = S + 1
G:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	f = T
	goto b
s:
	G = l2
	goto t
z:
	au = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if au == 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if av == 0 {
		goto B
	}
	P = e + 4
	if P != 2 {
		d = d + 16
		e = P
		goto y
	}
	f = i
	goto b
}
func Fn7368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, H, ax, A, B, I, C, J, ay, az, e, aA, o, K, p int32
	var L, aB, q, N, r, O, D, g, P, aC, s, Q, E, aD, t, R int32
	var h, aE, S, T, aF, aG, aH, U, V, u, W, X, Y, v, i, j int32
	var k, Z, w, aa, aI, ab, ac, f, aJ, aK, ad, ae, af, ag, c, ah int32
	var ai, aL, F, aM, aj, aN, x, ak, al, l, am, an, ao, ap, aq, ar int32
	var d, y, as, at, z, au, av, n int32
	var aO, G int64
	_, _, _ = aE, aH, aJ
	aw = m.G0
	b = aw - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	H = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	aO = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	if l3 == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A <= -1 {
		goto a
	}
	if A == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 10237
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	aE = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto r
	}
	S = h + 6360
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 0 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, h+124823, b)
	a = m.M
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	Y = m.G1
	Fn7068(m, Y+10221, 274, Y+1506)
	a = m.M
	n = 0
b:
	m.G0 = b + 48
	return n
f:
	Z = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[136])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[137])))
	if aa < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aI != 24 {
		goto l
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[137]))) = ac
	f = *(*int32)(unsafe.Add(a, uint32(ab+966500+ac<<2)+1920))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	aJ = m.Env.PyObject_Init(m, f, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
x:
	aL = m.G2
	F = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[138])))
	aj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[139])))
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[140])))
	x = Fn7348(m, aL+4484, aM, c, aj, aj, aN)
	a = m.M
	if x == 0 {
		l = c
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		d = x
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al == 0 {
		aq = c
		ar = x
		goto m
	}
	d = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		n = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		n = d
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		n = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = d
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	j = v
	k = i
	goto f
y:
	if e == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
i:
	switch l2 {
	case 0:
		goto z
	case 1:
		D = 0
		goto n
	case 2:
		goto A
	default:
		goto q
	}
j:
	ay = m.G1
	az = Fn7321(m, l3, l1+l2<<2, b+24, b+40, l2, A, ay+10237)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if az < 0 {
		goto y
	}
	if e != 0 {
		p = e
		goto B
	}
	aA = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[134])))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	p = o
B:
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if L != 0 {
		j = p
		k = L
		goto f
	}
	aB = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[135])))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		v = p
		i = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
	v = p
	i = q
	goto d
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	goto j
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	goto k
o:
	aD = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[135])))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		v = E
		i = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
	v = E
	i = t
	goto d
z:
	aC = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[134])))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	E = s
	goto o
n:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if D != 0 {
		j = g
		k = D
		goto f
	}
	E = g
	goto o
A:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	D = r
	goto n
r:
	S = h + 7330
	goto s
t:
	T = 0
	goto u
m:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	d = ar
	goto c
g:
	am = m.G1
	Fn7068(m, am+10221, 274, am+1506)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		d = 0
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	ap = 0
	if ao != 0 {
		d = ap
		goto c
	}
	aq = l
	ar = ap
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(w)+152))
	ad = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if ad != 0 {
		c = ad
		goto v
	}
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		l = ae
		goto g
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	l = ag
	goto g
}
func Fn7378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, A, ar, s, t, B, u, C, as, at, D, au, E, av, F int32
	var v, aw, i, ax, ay, az, j, G, H, k, I, w, x, J, aA, K int32
	var aB, L, e, N, l, y, O, aC, P, Q, n, aD, f, aE, R, S int32
	var T, aF, aG, aH, o, U, V, W, aI, X, Y, Z, aa, c, ab, ac int32
	var aJ, z, aK, ad, aL, p, ae, af, g, ag, ah, ai, aj, ak, al, d int32
	var q, am, an, r, ao, ap, h int32
	var aM int64
	_, _, _, _ = az, aD, aE, aH
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aM = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4122
	aE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = f + 6360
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
	T = f + 30796
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, f+124823, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	W = m.G1
	Fn7068(m, W+4106, 349, W+1506)
	a = m.M
	h = 0
c:
	m.G0 = b + 80
	return h
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		h = d
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		h = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
h:
	ag = m.G1
	Fn7068(m, ag+4106, 349, ag+1506)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		d = 0
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto a
	}
	ak = g
	al = aj
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
y:
	aJ = m.G2
	z = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	p = Fn7348(m, aJ+4488, aK, c, ad, ad, aL)
	a = m.M
	if p == 0 {
		g = c
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = p
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = c
		al = p
		goto l
	}
	d = p
	goto a
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+152))
	X = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if X != 0 {
		c = X
		goto m
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	goto h
d:
	N = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[143])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144])))
	if O < 1 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aC != 68 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[144]))) = Q
	n = *(*int32)(unsafe.Add(a, uint32(P+966500+Q<<2)+2064))
	base.MemoryFill(m, n, int32(0), int32(68))
	aD = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
	goto m
i:
	switch l2 + -1 {
	case 0:
		w = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn7321(m, l3, l1+l2<<2, b+56, b+72, l2, s, as+4122)
	a = m.M
	if at < 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		v = D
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
	v = F
A:
	if l2 != 0 {
		e = v
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		e = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 4122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125401
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, i+124823, b+32)
	a = m.M
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto j
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if w != 0 {
		e = w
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = k
	goto o
r:
	R = f + 7330
	goto s
t:
	S = 1
	goto u
v:
	T = f + 125401
	goto w
}
func Fn7409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, A, as, s, t, B, u, C, at, au, D, av, E, aw, F int32
	var v, ax, j, ay, az, aA, k, G, H, l, I, w, x, J, aB, K int32
	var aC, L, e, N, n, y, O, aD, P, Q, f, aE, g, aF, R, S int32
	var T, aG, aH, aI, o, U, V, W, aJ, X, Y, Z, aa, c, ab, ac int32
	var aK, z, aL, ad, aM, p, ae, af, h, ag, ah, ai, aj, ak, al, d int32
	var q, am, an, r, ao, ap, i int32
	var aN, aq int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aN = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 20304
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = g + 6360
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
	T = g + 30796
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+124823, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	W = m.G1
	Fn7068(m, W+20288, 525, W+1506)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		i = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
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
	Fn7068(m, ag+20288, 525, ag+1506)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
y:
	aK = m.G2
	z = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[151])))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[152])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	p = Fn7348(m, aK+4493, aL, c, ad, ad, aM)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = p
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = c
		al = p
		goto l
	}
	d = p
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	X = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if X != 0 {
		c = X
		goto m
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		h = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	h = aa
	goto h
d:
	N = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[149])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[150])))
	if O < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aD != 20 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[150]))) = Q
	f = *(*int32)(unsafe.Add(a, uint32(P+966500+Q<<2)+2244))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(f))) = aq
	aE = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto m
i:
	switch l2 + -1 {
	case 0:
		w = 0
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
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	at = m.G1
	au = Fn7321(m, l3, l1+l2<<2, b+56, b+72, l2, s, at+20304)
	a = m.M
	if au < 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		v = D
		goto A
	}
	av = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < E {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = E + 1
B:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	v = F
A:
	if l2 != 0 {
		e = v
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		e = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 20304
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, j+124823, b+32)
	a = m.M
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto j
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if w != 0 {
		e = w
		goto d
	}
	aB = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < K {
		goto F
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = K + 1
F:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	e = L
	goto d
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = l
	goto o
r:
	R = g + 7330
	goto s
t:
	S = 1
	goto u
v:
	T = g + 125401
	goto w
}
func Fn8117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[154])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 70083
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	R = f + 6360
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
	T = f + 30796
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+124823, b)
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
	Fn7979(m, W+70007, 43, W+2741)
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
	Fn7979(m, af+70007, 43, af+2741)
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
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	s = Fn8120(m, aI, aH+5023, aJ, c, aK, aL, aM)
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
	q = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[156])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[157])))
	if O < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157]))) = Q
	g = *(*int32)(unsafe.Add(a, uint32(P+973012+Q<<2)+808))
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
	at = Fn8118(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+70083)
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
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[155])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 70083
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+124823, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[155])))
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
	R = f + 7330
	goto s
t:
	S = 1
	goto u
v:
	T = f + 125401
	goto w
}
func Fn8850(m *base.Module) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	K = m.Env.PyObject_GetOptionalAttr(m, J, p, b+140)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165]))) = q
		S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
		r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
		T = m.Env.PyObject_GetOptionalAttr(m, S, r, b+140)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if s != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))) = s
			aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
			t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
			ab = m.Env.PyObject_GetOptionalAttr(m, aa, t, b+140)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(b)+140))
			if u != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169]))) = u
				ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
				v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
				aj = m.Env.PyObject_GetOptionalAttr(m, ai, v, b+140)
				a = m.M
				w = *(*int32)(unsafe.Add(a, uint32(b)+140))
				if w != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171]))) = w
					aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
					x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
					ar = m.Env.PyObject_GetOptionalAttr(m, aq, x, b+140)
					a = m.M
					y = *(*int32)(unsafe.Add(a, uint32(b)+140))
					if y != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173]))) = y
						ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
						z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
						az = m.Env.PyObject_GetOptionalAttr(m, ay, z, b+140)
						a = m.M
						A = *(*int32)(unsafe.Add(a, uint32(b)+140))
						if A != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175]))) = A
							aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
							B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
							aH = m.Env.PyObject_GetOptionalAttr(m, aG, B, b+140)
							a = m.M
							C = *(*int32)(unsafe.Add(a, uint32(b)+140))
							if C != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177]))) = C
								aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
								E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
								aO = m.Env.PyObject_GetOptionalAttr(m, aN, E, b+140)
								a = m.M
								F = *(*int32)(unsafe.Add(a, uint32(b)+140))
								if F != 0 {
									l = m.G1
									*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179]))) = F
									aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
									G = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
									aW = m.Env.PyObject_GetOptionalAttr(m, aV, G, b+140)
									a = m.M
									H = *(*int32)(unsafe.Add(a, uint32(b)+140))
									if H != 0 {
										d = m.G1
										n = m.G9
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181]))) = n
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182]))) = n
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183]))) = n
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184]))) = H
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185]))) = d + 980428
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186]))) = d + 980272
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187]))) = d + 980072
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
											a1 = m.Env.PyErr_Format(m, a0, aY+90162, b+128)
											a = m.M
										}
										a2 = m.G1
										*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[184]))) = 0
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
										aT = m.Env.PyErr_Format(m, aS, aQ+90162, b+112)
										a = m.M
									}
									aU = m.G1
									*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[179]))) = 0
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
									aM = m.Env.PyErr_Format(m, aL, aJ+90162, b+96)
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
								aE = m.Env.PyErr_Format(m, aD, aB+90162, b+80)
								a = m.M
							}
							aF = m.G1
							*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[175]))) = 0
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
							aw = m.Env.PyErr_Format(m, av, at+90162, b+64)
							a = m.M
						}
						ax = m.G1
						*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[173]))) = 0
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
						ao = m.Env.PyErr_Format(m, an, al+90162, b+48)
						a = m.M
					}
					ap = m.G1
					*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[171]))) = 0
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
					ag = m.Env.PyErr_Format(m, af, ad+90162, b+32)
					a = m.M
				}
				ah = m.G1
				*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[169]))) = 0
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
				Y = m.Env.PyErr_Format(m, X, V+90162, b+16)
				a = m.M
			}
			Z = m.G1
			*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[167]))) = 0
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
			Q = m.Env.PyErr_Format(m, P, N+90162, b)
			a = m.M
		}
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[165]))) = 0
		c = -1
	}
	m.G0 = b + 144
	return c
}
func Fn9530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, am, b, an, w, x, E, y, ao, ap, d, r, aq, ar, as, s int32
	var F, k, G, at, z, au, l, H, av, t, aw, ax, ay, I, J, K int32
	var L, az, aA, aB, A, aC, B, n, N, aD, aE, O, aF, C, aG, o int32
	var P, Q, aH, aI, aJ, R, c, aK, S, aL, T, aM, aN, e, U, V int32
	var W, X, Y, Z, u, aO, aP, v, aQ, aR, p, f, aa, ab, g, h int32
	var ac, ad, ae, af, aS, ag, ah, ai, aj, i, j, ak, al, q int32
	var aT int64
	_, _ = as, ay
	D = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	an = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 17782
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, t+124823, b)
	a = m.M
a:
	ag = m.G1
	Fn9193(m, ag+17762, 204, ag+967)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
f:
	if j == 0 {
		q = i
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		q = i
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		q = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = i
	goto c
d:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		i = ah
		j = k
		goto f
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	i = aj
	j = k
	goto f
k:
	Fn9145(m, ad)
	a = m.M
	Fn9145(m, ac)
	a = m.M
	af = m.G1
	Fn9193(m, af+17762, ae, af+967)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = 0
	j = aS
	goto f
b:
	ac = 0
	ad = g
	ae = h
	goto k
e:
	g = 0
	h = 205
	goto b
g:
	O = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[189])))
	C = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[190])))
	aG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aF, C, aG)
	a = m.M
	if o == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		c = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	c = o
l:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[191])))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto t
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	e = aM
u:
	U = 205
	if e == 0 {
		g = c
		h = U
		goto b
	}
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
	X = m.Env.PyObject_IsInstance(m, k, e)
	a = m.M
	if X != -1 {
		goto v
	}
	ac = e
	ad = 0
	ae = U
	goto k
n:
	if 1073741823 < B {
		goto o
	}
	N = B + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aD = m.G5
	if n == aD {
		goto d
	}
	goto g
w:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto x
	}
	az = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, L, aA)
	a = m.M
	if aB == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	A = Fn9213(m, z)
	a = m.M
	if A == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aC
	n = A
	goto n
y:
	K = H + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	B = K
	n = l
	goto n
z:
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
h:
	G = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[189])))
	z = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[190])))
	au = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, at, z, au)
	a = m.M
	if l == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H < 1073741824 {
		goto y
	}
	av = m.G5
	if l != av {
		goto g
	}
	goto d
i:
	if l2 != 1 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	k = s
	goto h
j:
	y = 0
	ao = m.G1
	ap = Fn9492(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, ao+17782, y)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < y {
		goto z
	}
	if l2 != 0 {
		k = d
		goto h
	}
	if d != 0 {
		k = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 17782
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125401
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, r+124823, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto j
o:
	aE = m.G5
	if n == aE {
		goto d
	}
	goto g
s:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto C
	}
	aH = m.G11
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, Q, aI)
	a = m.M
	if aJ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	R = Fn9213(m, C)
	a = m.M
	if R == 0 {
		goto e
	}
	c = R
	goto l
t:
	aN = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	e = aN
	goto u
v:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if X == 0 {
		goto d
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	v = 206
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	p = Fn9203(m, aR, b+60, -2147483647, u)
	a = m.M
	if p == u {
		g = u
		h = v
		goto b
	}
	f = 0
	Fn9242(m, p, f, f, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		g = f
		h = v
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		g = f
		h = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = f
	h = v
	goto b
}
func Fn9538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 62938
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+124823, b)
	a = m.M
b:
	ah = m.G1
	Fn9193(m, ah+62804, 247, ah+967)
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
	Fn9193(m, ae+62804, g, ae+967)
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
	z = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[194])))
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
	al = Fn9492(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ak+62938, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 62938
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+124823, b+32)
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
	I = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[195])))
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
	K = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[196])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[197])))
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
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[194])))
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
func Fn9580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, C, ai, n, D, s, E, t, F, u, aj, ak, v, G, w int32
	var H, o, al, am, an, x, ao, ap, I, y, z, J, aq, K, L, A int32
	var f, g, ar, as, at, au, N, av, d, c, aw, ax, i, ay, az, aA int32
	var aB, j, B, O, P, Q, aC, R, aD, S, aE, aF, T, U, V, W int32
	var X, h, Y, Z, e, aa, ab, k, p, aG, aH, aI, q, ac, ad, r int32
	var ae, af, ag, l int32
	var aJ int64
	_, _ = an, aI
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aJ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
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
	D = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30796
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+124823, b)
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
	Fn9193(m, ag+113, 484, ag+967)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30796
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, p+124823, b+32)
	a = m.M
	goto b
q:
	k = f + 2
	goto a
r:
	k = f + 3
	goto a
e:
	av = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == c {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+64))
	if ax != 0 {
		goto l
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	j = Fn9203(m, aB, b+60, -2147483647, i)
	a = m.M
	if j == i {
		goto h
	}
	B = 0
	Fn9242(m, j, B, B, B)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	Q = m.G1
	Fn9193(m, Q+113, 496, Q+967)
	a = m.M
	if d != 0 {
		h = i
		goto f
	}
	e = i
i:
	if c == 0 {
		l = e
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		l = e
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = e
	goto d
m:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto s
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
t:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if aq == 0 {
		k = y
		goto a
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto t
	}
	A = K
s:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = A
	g = b + 72 + A<<2
u:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar == 0 {
		k = f
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if as != 0 {
		goto v
	}
	k = f + 1
	goto a
n:
	x = 0
	ao = m.G1
	ap = Fn9492(m, l3, D, b+56, x, b+72, l2, n, ao+147, x)
	a = m.M
	if ap < x {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	aj = m.G1
	ak = Fn9492(m, l3, D, b+56, u, b+72, l2, n, aj+147, u)
	a = m.M
	if ak < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto k
v:
	at = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if at == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if au == 0 {
		goto r
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto u
	}
	goto e
f:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		e = h
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		e = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = h
	goto i
l:
	aC = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[201])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aD)+76))
	if S == 0 {
		goto A
	}
	aE = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, R, c)
	a = m.M
	T = aE
B:
	if -1 < T {
		goto C
	}
	U = m.G1
	Fn9193(m, U+113, 497, U+967)
	a = m.M
	h = 0
	goto f
A:
	aF = m.Env.PyObject_SetAttr(m, d, R, c)
	a = m.M
	T = aF
	goto B
C:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto f
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto f
}
func Fn9598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[203])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 34196
	aE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = f + 6360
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
	U = f + 30796
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, f+124823, b)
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
	Fn9193(m, X+34162, 600, X+967)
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
	Fn9193(m, ag+34162, 600, ag+967)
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
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	q = Fn9518(m, aK, aJ+5773, aL, c, aM, aN, aO)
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
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[204])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[205])))
	if P < 1 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aC != 68 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[205]))) = R
	o = *(*int32)(unsafe.Add(a, uint32(Q+981428+R<<2)+uint32(_consts[211])))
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
	at = Fn9492(m, l3, l1+l2<<2, b+56, w, b+72, l2, t, as+34196, w)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 34196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, j+124823, b+32)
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
	S = f + 7330
	goto s
t:
	T = 1
	goto u
v:
	U = f + 125401
	goto w
}
func Fn9640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, c, aB, F, aC, G, aD, aE, aF, H, aG, v, aH, k, I, J int32
	var aI, aJ, aK, K, f, aL, L, aM, N, aN, aO, b, O, P, aP, Q int32
	var w, aQ, r, aR, aS, aT, R, e, aU, S, aV, s, aW, aX, aY, T int32
	var g, x, aZ, a0, a1, U, a2, a3, V, W, X, Y, Z, l, aa, ab int32
	var ac, ad, a4, a5, y, z, ae, af, ag, ah, j, ai, aj, n, ak, o int32
	var al, am, an, ao, ap, aq, t, A, ar, as, B, C, u, D, E, at int32
	var au, p, q, av, aw, h, i, ax, ay, d, a6, az int32
	aA = m.G0
	c = aA - 48
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aB != 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = m.G5
	if l2 == aC {
		goto p
	}
	G = 963
	if l2 == 0 {
		d = G
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+79133)
	a = m.M
	d = G
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a6 == 0 {
		goto q
	}
	az = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, az+69093, d, az+967)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
o:
	m.G0 = c + 48
	return 0
p:
	H = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[189])))
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[212])))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aG, v, aH)
	a = m.M
	if k == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		f = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	f = k
d:
	aL = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[213])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if N == 0 {
		goto s
	}
	aN = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	b = aN
t:
	if b != 0 {
		goto u
	}
	B = f
	C = 966
e:
	u = B
	D = C
	E = 0
v:
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	if b == 0 {
		h = D
		i = E
		goto b
	}
	p = D
	q = E
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < av {
		h = p
		i = q
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		h = p
		i = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = p
	i = q
b:
	if i == 0 {
		d = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		d = h
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto a
r:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto h
	}
	aI = m.G11
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, J, aJ)
	a = m.M
	if aK != 0 {
		goto w
	}
	d = 966
	goto a
h:
	K = Fn9213(m, v)
	a = m.M
	if K != 0 {
		f = K
		goto d
	}
	d = 966
	goto a
w:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
s:
	aO = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	b = aO
	goto t
u:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aP = m.G1
	Q = 967
	w = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+24))
	r = m.Env.PyObject_Repr(m, aQ)
	a = m.M
	if r == w {
		p = Q
		q = w
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[214])))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = m.G17
	if aS == aT {
		e = r
		goto x
	}
	R = Fn9546(m, r, aR)
	a = m.M
	if R == 0 {
		p = Q
		q = w
		goto g
	}
	e = R
x:
	aU = m.G1
	S = 968
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.PyObject_Repr(m, aV)
	a = m.M
	if s == 0 {
		B = e
		C = S
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[214])))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aY = m.G17
	if aX == aY {
		g = s
		goto y
	}
	T = Fn9546(m, s, aW)
	a = m.M
	if T == 0 {
		B = e
		C = S
		goto e
	}
	g = T
y:
	x = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	W = 25
	X = 31
	Y = 2
	Z = 7
	l = Fn9547(m, c+16, 5, a2+a3+67, V<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(V)>>(uint(Y)%32))&Z|(U<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(U)>>(uint(Y)%32))&Z))
	a = m.M
	if l == 0 {
		u = e
		D = 967
		E = g
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = m.G43
	if a4 == a5 {
		goto z
	}
	j = 0
	ai = -2147483647
	aj = c + 12
	n = b
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	ak = 0
	o = Fn9203(m, n, aj, ai, ak)
	a = m.M
	if j == ak {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	t = 966
	if o == 0 {
		d = t
		goto a
	}
	A = 0
	Fn9242(m, o, A, A, A)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		d = t
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		d = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = t
	goto a
z:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ae {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ae + 1
B:
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
C:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	j = z
	ai = 2
	aj = c + 8
	n = y
	goto A
}
func Fn10489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, z, al, t, u, A, v, B, am, an, C, ao, j, D, w int32
	var ap, k, aq, ar, as, l, E, F, n, G, x, y, H, at, o, I int32
	var d, au, e, J, av, K, f, aw, L, N, O, ax, ay, az, p, P int32
	var Q, R, S, aA, aB, q, aC, aD, h, T, U, V, aE, W, aF, X int32
	var aG, aH, aI, aJ, Y, aK, Z, aL, aa, aM, aN, ab, ac, ad, ae, c int32
	var af, g, r, ag, ah, s, ai, aj, i int32
	var aO int64
	_, _, _ = as, aw, az
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aO = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 104311
	aw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	L = f + 6360
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 1 {
		goto q
	}
	N = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	if l2 < 1 {
		goto s
	}
	O = f + 30796
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, f+124823, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	R = m.G1
	Fn10270(m, R+103664, 367, R+1767)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		i = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		i = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = g
	goto c
a:
	af = m.G1
	Fn10270(m, af+103664, c, af+1767)
	a = m.M
	g = J
	goto g
u:
	if K == 0 {
		goto v
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	q = 369
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = Fn10269(m, aD, b+60, -2147483647)
	a = m.M
	if h == S {
		c = q
		goto a
	}
	T = 0
	Fn10303(m, h, T, T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		c = q
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = q
	goto a
d:
	au = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = 0
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[221])))
	K = Fn10490(m, d, av)
	a = m.M
	if J <= K {
		goto u
	}
	c = 368
	goto a
i:
	switch l2 + -1 {
	case 0:
		x = 0
		goto l
	case 1:
		goto w
	default:
		goto n
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	am = m.G1
	an = Fn10443(m, l3, l1+l2<<2, b+56, b+72, l2, t, am+104311)
	a = m.M
	if an < 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C != 0 {
		w = C
		goto x
	}
	ao = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[220])))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	w = j
x:
	if l2 != 0 {
		d = w
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap != 0 {
		d = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+124823, b+32)
	a = m.M
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto j
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if x != 0 {
		d = x
		goto d
	}
	at = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[220])))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = n
	goto l
o:
	L = f + 7330
	goto p
q:
	N = 1
	goto r
s:
	O = f + 125401
	goto t
v:
	aE = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[222])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if X == 0 {
		goto E
	}
	aG = m.G5
	aH = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, e, W, aG)
	a = m.M
	Y = aH
F:
	if 0 <= Y {
		goto G
	}
	c = 370
	goto a
E:
	aI = m.G5
	aJ = m.Env.PyObject_SetAttr(m, e, W, aI)
	a = m.M
	Y = aJ
	goto F
G:
	aK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[223])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+76))
	if aa == 0 {
		goto H
	}
	aM = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, e, Z, d)
	a = m.M
	ab = aM
I:
	if 0 <= ab {
		goto J
	}
	c = 371
	goto a
H:
	aN = m.Env.PyObject_SetAttr(m, e, Z, d)
	a = m.M
	ab = aN
	goto I
J:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		g = ac
		goto g
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	g = ae
	goto g
}
func Fn10493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, e, aE, f, i, F, aF, aG, aH, aI, aJ, aK, aL, G, H, w int32
	var I, J, x, K, aM, aN, aO, L, N, O, P, Q, y, c, R, aP int32
	var aQ, S, T, U, p, aR, V, aS, z, q, r, s, W, t, b, k int32
	var g, aT, aU, X, aV, A, Y, B, Z, C, aa, D, ab, ac, aW, aX int32
	var aY, ad, ae, af, ag, ah, ai, aj, u, ak, al, j, am, an, aZ, a0 int32
	var d, ao, ap, a1, a2, a3, a4, aq, ar, as, at, a5, au, a6, av, a7 int32
	var aw, a8, a9, l, n, ax, ay, o, v, az, aA, E, ba, aB, h, aC int32
	_, _ = aH, aO
	aD = m.G0
	e = aD - 32
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aE != 0 {
		aC = 0
		goto s
	}
	if l2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i != 0 {
		goto t
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 117654
	aF = m.G27
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, F+11197, e)
	a = m.M
a:
	E = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == E {
		h = E
		goto b
	}
	aB = m.G1
	Fn10451(m)
	a = m.M
	Fn10270(m, aB+33882, 384, aB+1767)
	a = m.M
	h = E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10281(m, l0)
	a = m.M
	aC = h
s:
	m.G0 = e + 32
	return aC
t:
	aI = m.G31
	if i == aI {
		goto h
	}
	aJ = m.G30
	if i == aJ {
		goto h
	}
	aK = m.G5
	if i != aK {
		goto u
	}
h:
	aL = m.G31
	H = base.B2i32(i == aL)
v:
	if H == 0 {
		goto w
	}
	w = f + 8
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J < 1073741824 {
		O = I
		P = w
		Q = J
		goto i
	}
	y = w
j:
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G20
	if R == aP {
		goto x
	}
	aQ = m.G21
	if R != aQ {
		goto y
	}
x:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto z
	}
	t = 0
	b = c
	k = 0
e:
	g = t
A:
	if k != 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = m.G20
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT != aU {
		goto C
	}
	if X <= g {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aV+g<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if Y < 1073741824 {
		C = A
		aa = Y
		goto k
	}
	D = A
l:
	ai = D
	aj = g + 1
D:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai
	if u == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
E:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	d = m.Env.PyObject_VectorcallMethod(m, a0, e+24, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if d == 0 {
		o = b
		goto d
	}
	a1 = m.G31
	if d == a1 {
		goto n
	}
	a2 = m.G30
	if d == a2 {
		goto n
	}
	a3 = m.G5
	if d != a3 {
		goto F
	}
n:
	a4 = m.G31
	ar = base.B2i32(d == a4)
G:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if ar != 0 {
		g = aj
		goto A
	}
	a5 = m.G31
	au = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < au {
		goto H
	}
	a6 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a6))) = au + 1
H:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = m.G31
	if 1073741823 < av {
		h = a7
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	a8 = m.G31
	if aw != 0 {
		h = a8
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a9 = m.G31
	h = a9
	goto b
u:
	G = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if G < 0 {
		goto a
	}
	H = G
	goto v
i:
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 1
	y = P
	goto j
w:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = K + 117515
		aM = m.G27
		aN = *(*int32)(unsafe.Add(a, uint32(aM)))
		aO = m.Env.PyErr_Format(m, aN, K+11197, e+16)
		a = m.M
		goto a
	}
	L = f + 12
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		y = L
		goto j
	}
	O = x
	P = L
	Q = N
	goto i
p:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
d:
	if o == 0 {
		goto a
	}
	v = o
	goto p
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		o = n
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
	goto d
q:
	if 1073741823 < z {
		t = q
		b = r
		k = s
		goto e
	}
	W = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		t = q
		b = r
		k = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = q
	b = r
	k = s
	goto e
y:
	p = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if p != 0 {
		goto I
	}
	l = c
	n = 0
	goto g
z:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = 0
	z = T
	q = U
	r = c
	s = U
	goto q
I:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if V == 0 {
		l = c
		n = p
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aS
	q = -1
	r = p
	s = V
	goto q
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	af = m.G30
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		h = af
		goto b
	}
	ah = m.G30
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	h = ah
	goto b
B:
	ab = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ab != 0 {
		ai = ab
		aj = g
		goto D
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto c
	}
	aW = m.G22
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = Fn10304(m, ac, aX)
	a = m.M
	if aY == 0 {
		v = b
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
	D = C
	goto l
C:
	if X <= g {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		D = B
		goto l
	}
	C = B
	aa = Z
	goto k
F:
	aq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aq < 0 {
		l = d
		n = b
		goto g
	}
	ar = aq
	goto G
}
func Fn11245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, j, y, q, z, r, A, af, ag, s, B, t, C int32
	var k, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, ar, as, l, J, K, L, N, O int32
	var at, au, P, Q, R, S, T, g, U, V, W, X, h, n, av, aw int32
	var ax, o, Y, Z, p, aa, ab, ac, i int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 41977
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+124823, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ac = m.G1
	Fn11032(m, ac+41931, 356, ac+933)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 41977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+124823, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l != 0 {
		goto t
	}
	S = 358
u:
	T = m.G1
	Fn11032(m, T+41931, S, T+933)
	a = m.M
	g = 0
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
x:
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
		goto x
	}
	w = F
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn11199(m, l3, y, b+56, b+72, l2, j, ak+41977)
	a = m.M
	if al < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn11199(m, l3, y, b+56, b+72, l2, j, af+41977)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
z:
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
		goto y
	}
	goto e
t:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if P != 0 {
		g = P
		goto v
	}
	S = 359
	goto u
}
func Fn11247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, j, y, q, z, r, A, af, ag, s, B, t, C int32
	var k, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, ar, as, l, J, K, L, N, O int32
	var at, au, P, Q, R, S, T, g, U, V, W, X, h, n, av, aw int32
	var ax, o, Y, Z, p, aa, ab, ac, i int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 37037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+124823, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ac = m.G1
	Fn11032(m, ac+36991, 366, ac+933)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 37037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+124823, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l != 0 {
		goto t
	}
	S = 368
u:
	T = m.G1
	Fn11032(m, T+36991, S, T+933)
	a = m.M
	g = 0
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
x:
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
		goto x
	}
	w = F
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn11199(m, l3, y, b+56, b+72, l2, j, ak+37037)
	a = m.M
	if al < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn11199(m, l3, y, b+56, b+72, l2, j, af+37037)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
z:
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
		goto y
	}
	goto e
t:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if P != 0 {
		g = P
		goto v
	}
	S = 369
	goto u
}
func Fn11447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, av, K, h, f, aw, L, ax, ay, c, N, az int32
	var aA, n, O, y, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, i, o, aB, aC, aD, p, ac, ad, q, ae, af, ag, j int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 54267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124823, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ag = m.G1
	Fn11358(m, ag+54069, 97, ag+2301)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 54267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30796
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+124823, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[233])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto t
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = ax
u:
	if c == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	y = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		Q = y
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
w:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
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
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
l:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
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
o:
	ao = m.G1
	ap = Fn11429(m, l3, A, b+56, b+72, l2, k, ao+54267)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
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
	ak = Fn11429(m, l3, A, b+56, b+72, l2, k, aj+54267)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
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
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto s
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	ay = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = ay
	goto u
j:
	X = m.G1
	Fn11358(m, X+54069, 98, X+2301)
	a = m.M
	g = 0
	goto l
}
func Fn11450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ad, b, ae, q, r, u, af, ag, g, i, ah, ai, aj, j, v int32
	var c, ak, w, al, x, am, k, an, ao, ap, y, z, aq, d, l, ar int32
	var as, at, au, A, B, C, D, av, n, aw, E, ax, ay, az, aA, F int32
	var aB, G, aC, H, aD, aE, e, I, J, K, aF, aG, o, L, s, N int32
	var O, P, Q, R, aH, S, aI, aJ, aK, aL, T, U, V, f, W, X int32
	var Y, Z, h, aa, ab, ac, p int32
	var aM int64
	_, _ = aj, ap
	t = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	ae = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == t {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125401
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+124823, b)
	a = m.M
b:
	ac = m.G1
	Fn11358(m, ac+74367, 106, ac+2301)
	a = m.M
	p = 0
e:
	m.G0 = b + 64
	return p
i:
	l = 114
	if d == 0 {
		f = l
		goto a
	}
	ar = m.G31
	if d == ar {
		goto j
	}
	as = m.G30
	if d == as {
		goto j
	}
	at = m.G5
	if d != at {
		goto o
	}
j:
	au = m.G31
	B = base.B2i32(d == au)
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto k
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(av)+76))
	if B != 0 {
		goto q
	}
	aw = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[236])))
	if n == 0 {
		goto r
	}
	ax = m.G31
	ay = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, c, E, ax)
	a = m.M
	F = ay
s:
	if 0 <= F {
		goto t
	}
	f = 115
a:
	W = m.G1
	Fn11358(m, W+74367, f, W+2301)
	a = m.M
	h = 0
l:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		p = h
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = h
	goto e
u:
	aq = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	d = aq
	goto i
v:
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
c:
	ak = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[236])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if x == 0 {
		goto u
	}
	am = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	d = am
	goto i
g:
	if l2 != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	c = j
	goto c
h:
	af = m.G1
	ag = Fn11429(m, l3, l1+l2<<2, b+56, b+52, l2, q, af+74971)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < 0 {
		goto v
	}
	if l2 != 0 {
		c = g
		goto c
	}
	if g != 0 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125401
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, i+124823, b+32)
	a = m.M
	goto b
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
d:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto l
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto l
x:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		f = l
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = l
	goto a
o:
	A = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if A < 0 {
		goto x
	}
	B = A
	goto p
q:
	aH = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[233])))
	if n == 0 {
		goto y
	}
	aI = m.G5
	aJ = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, c, S, aI)
	a = m.M
	T = aJ
z:
	if 0 <= T {
		goto d
	}
	f = 118
	goto a
r:
	az = m.G31
	aA = m.Env.PyObject_SetAttr(m, c, E, az)
	a = m.M
	F = aA
	goto s
t:
	aB = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[233])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if H == 0 {
		goto A
	}
	aD = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	e = aD
B:
	I = 116
	if e == 0 {
		f = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
C:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	o = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto f
	}
	s = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		O = s
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto f
	}
	O = N
D:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if o == 0 {
		f = I
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
A:
	aE = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	e = aE
	goto B
y:
	aK = m.G5
	aL = m.Env.PyObject_SetAttr(m, c, S, aK)
	a = m.M
	T = aL
	goto z
}
func Fn11463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, av, K, h, f, aw, L, ax, ay, c, N, az int32
	var aA, n, O, y, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, i, o, aB, aC, aD, p, ac, ad, q, ae, af, ag, j int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 28963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124823, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ag = m.G1
	Fn11358(m, ag+28784, 224, ag+2301)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 28963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30796
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+124823, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[233])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto t
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = ax
u:
	if c == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	y = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		Q = y
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
w:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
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
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
l:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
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
o:
	ao = m.G1
	ap = Fn11429(m, l3, A, b+56, b+72, l2, k, ao+28963)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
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
	ak = Fn11429(m, l3, A, b+56, b+72, l2, k, aj+28963)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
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
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto s
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	ay = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = ay
	goto u
j:
	X = m.G1
	Fn11358(m, X+28784, 230, X+2301)
	a = m.M
	g = 0
	goto l
}
func Fn11478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, x, ai, j, y, q, z, r, A, aj, ak, s, B, t, C int32
	var k, al, am, an, ao, ap, D, u, v, E, aq, F, G, w, d, e int32
	var ar, as, at, au, H, av, I, f, c, aw, J, ax, ay, K, L, N int32
	var O, az, aA, l, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, h, n, aB, aC, aD, o, ac, ad, p, ae, af, ag, i int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 84440
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+124823, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ag = m.G1
	Fn11358(m, ag+84411, 385, ag+2301)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 84440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+124823, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	av = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[243])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if J == 0 {
		goto s
	}
	ax = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, c, I, f)
	a = m.M
	K = ax
t:
	L = 0
	if L <= K {
		goto u
	}
	W = 390
v:
	X = m.G1
	Fn11358(m, X+84411, W, X+2301)
	a = m.M
	g = L
i:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		i = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
x:
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if aq == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto x
	}
	w = F
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		h = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto z
	}
	h = d + 1
	goto a
n:
	ao = m.G1
	ap = Fn11429(m, l3, y, b+56, b+72, l2, j, ao+84440)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aj = m.G1
	ak = Fn11429(m, l3, y, b+56, b+72, l2, j, aj+84440)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
z:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto y
	}
	goto e
s:
	ay = m.Env.PyObject_SetAttr(m, c, I, f)
	a = m.M
	K = ay
	goto t
u:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
E:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		W = 391
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		g = T
		goto i
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	g = V
	goto i
}
func Fn11740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[246])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 57811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+124823, b)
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
	Fn11585(m, ai+57740, 139, ai+1119)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 57811
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30796
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+124823, b+32)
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
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[247])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[248])))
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
	ar = Fn11713(m, l3, C, b+56, w, b+72, l2, k, aq+57811, w)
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
	am = Fn11713(m, l3, C, b+56, t, b+72, l2, k, al+57811, t)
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
	Fn11585(m, Z+57740, 140, Z+1119)
	a = m.M
	g = 0
	goto l
}
func Fn12145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, C, ak, k, D, s, E, t, F, u, al, am, v, G, w int32
	var H, l, an, ao, ap, x, aq, ar, I, y, z, J, as, K, L, A int32
	var f, g, at, au, av, aw, N, e, c, ax, ay, O, P, d, az, Q int32
	var aA, R, aB, aC, S, n, T, U, V, W, X, Y, Z, B, h, aa int32
	var ab, i, ac, ad, j, o, aD, aE, aF, p, ae, af, q, ag, ah, ai int32
	var r int32
	var aG int64
	_, _ = ap, aF
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+124823, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	ai = m.G1
	Fn11952(m, ai+80152, 149, ai+1743)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 80171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30796
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+124823, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G17
	if ax != ay {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		d = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	d = c
k:
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[251])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	if R == 0 {
		goto u
	}
	aB = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, e, Q, d)
	a = m.M
	S = aB
v:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if S < 0 {
		goto w
	}
	if 1073741823 < n {
		goto l
	}
	T = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		h = U
		goto g
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	h = W
g:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		i = h
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		i = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = h
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		r = i
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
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
		goto x
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
y:
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if as == 0 {
		j = y
		goto a
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto y
	}
	A = K
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = A
	g = b + 72 + A<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		j = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto A
	}
	j = f + 1
	goto a
o:
	x = 0
	aq = m.G1
	ar = Fn12121(m, l3, D, b+56, x, b+72, l2, k, aq+80171, x)
	a = m.M
	if ar < x {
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
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto d
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	al = m.G1
	am = Fn12121(m, l3, D, b+56, u, b+72, l2, k, al+80171, u)
	a = m.M
	if am < u {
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
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto s
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto z
	}
	goto d
F:
	Z = m.G1
	Fn11952(m, Z+80152, 150, Z+1743)
	a = m.M
	B = 0
	if e == B {
		i = B
		goto h
	}
	h = B
	goto g
t:
	P = m.Env.PyObject_Str(m, c)
	a = m.M
	if P == 0 {
		goto F
	}
	d = P
	goto k
u:
	aC = m.Env.PyObject_SetAttr(m, e, Q, d)
	a = m.M
	S = aC
	goto v
w:
	if 1073741823 < n {
		goto n
	}
	X = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	Y = m.G1
	Fn11952(m, Y+80152, 150, Y+1743)
	a = m.M
	h = 0
	goto g
}
func Fn12552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, B, aj, n, C, t, D, u, E, ak, al, v, F, w, G int32
	var o, am, an, ao, ap, aq, H, x, y, I, ar, J, K, z, e, f int32
	var as, at, au, av, L, aw, c, ax, h, i, N, ay, az, p, O, P int32
	var Q, R, S, T, U, V, j, W, X, Y, A, g, Z, aa, d, ab int32
	var ac, k, q, aA, aB, aC, r, ad, ae, s, af, ag, ah, l int32
	var aD int64
	_, _ = ao, aC
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aD = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 28963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30796
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+124823, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ah = m.G1
	Fn12493(m, ah+28834, 116, ah+874)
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
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 28963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30796
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+124823, b+32)
	a = m.M
	goto b
r:
	k = e + 2
	goto a
s:
	k = e + 3
	goto a
e:
	aw = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[254])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = m.Env.PyBytes_Join(m, ax, h)
	a = m.M
	if i == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if p == 0 {
		goto v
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
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		j = S
		goto m
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	j = U
m:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		g = j
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = j
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		d = g
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		d = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = g
h:
	if h == 0 {
		l = d
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		l = d
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = d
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
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if ar == 0 {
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
	e = z
	f = b + 72 + z<<2
y:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as == 0 {
		k = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if at != 0 {
		goto z
	}
	k = e + 1
	goto a
o:
	ap = m.G1
	aq = Fn12534(m, l3, C, b+56, b+72, l2, n, ap+28963)
	a = m.M
	if aq < 0 {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto q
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
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ak = m.G1
	al = Fn12534(m, l3, C, b+56, b+72, l2, n, ak+28963)
	a = m.M
	if al < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
z:
	au = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if au == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if av == 0 {
		goto s
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto y
	}
	goto e
t:
	Y = m.G1
	Fn12493(m, Y+28834, 122, Y+874)
	a = m.M
	A = 0
	if c == A {
		d = A
		goto h
	}
	g = A
	goto g
v:
	V = m.G1
	Fn12493(m, V+28834, 123, V+874)
	a = m.M
	j = 0
	goto m
}
func Fn12663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[257])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49368
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+124823, b)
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
	Fn12603(m, ai+49264, 65, ai+2472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 49368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30796
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+124823, b+32)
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
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[258])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[259])))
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
	ar = Fn12643(m, l3, C, b+56, w, b+72, l2, k, aq+49368, w)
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
	am = Fn12643(m, l3, C, b+56, t, b+72, l2, k, al+49368, t)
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
	Fn12603(m, Z+49264, 68, Z+2472)
	a = m.M
	g = 0
	goto l
}
func Fn13796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aj, b, ak, s, t, z, u, al, am, e, n, an, ao, ap, o int32
	var A, h, B, aq, v, ar, i, C, p, as, at, au, D, E, F, av int32
	var aw, ax, G, d, ay, H, az, I, aA, aB, c, q, J, aC, K, aD int32
	var L, aE, aF, f, aG, aH, w, x, N, O, P, Q, g, j, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k, r, ag int32
	var ah, ai, l int32
	var aI int64
	_, _ = ap, au
	y = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ak = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == y {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 64100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+124823, b)
	a = m.M
b:
	ai = m.G1
	Fn13705(m, ai+63930, 180, ai+2899)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		l = k
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		l = k
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
a:
	af = m.G1
	Fn13705(m, af+63930, 182, af+2899)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[263])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if I == 0 {
		goto q
	}
	aA = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	c = aA
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto s
	}
	if 1073741823 < q {
		goto j
	}
	J = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aC = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[264])))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if L == 0 {
		goto t
	}
	aE = m.T0[L].(func(*base.Module, int32, int32) int32)(m, h, K)
	a = m.M
	f = aE
u:
	if f == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G43
	if aG == aH {
		goto w
	}
	g = 0
	j = c
	R = b + 60
	S = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	T = 0
	U = Fn13702(m, j, R, S, T)
	a = m.M
	if g == T {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if U == 0 {
		goto a
	}
	k = U
	goto i
y:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto z
	}
	av = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, F, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	G = Fn13707(m, v)
	a = m.M
	if G == 0 {
		goto a
	}
	d = G
	goto d
A:
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
f:
	B = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[261])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[262])))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aq, v, ar)
	a = m.M
	if i == 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	d = i
	goto d
g:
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
	h = o
	goto f
h:
	u = 0
	al = m.G1
	am = Fn13751(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, al+64100, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < u {
		goto A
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 64100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+124823, b+32)
	a = m.M
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
q:
	aB = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	c = aB
	goto r
m:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto a
v:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto a
	}
	ae = c
	goto m
s:
	if 1073741823 < q {
		goto a
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab == 0 {
		ae = d
		goto m
	}
	goto a
t:
	aF = m.Env.PyObject_GetAttr(m, h, K)
	a = m.M
	f = aF
	goto u
w:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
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
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	g = x
	j = w
	R = b + 56
	S = 2
	goto x
}
func Fn14005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ah, b, ai, s, t, y, aj, ak, e, n, al, am, an, o, z int32
	var h, A, ao, u, ap, i, B, p, aq, ar, as, C, D, E, at, au int32
	var av, F, d, aw, G, ax, H, ay, az, c, q, I, aA, J, aB, K int32
	var aC, aD, f, aE, aF, v, w, L, N, O, P, g, j, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, k, r, ae, af, ag int32
	var l int32
	var aG int64
	_, _ = an, as
	x = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ai = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == x {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 54838
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+124823, b)
	a = m.M
b:
	ag = m.G1
	Fn13916(m, ag+54774, 167, ag+1791)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		l = k
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		l = k
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
a:
	ad = m.G1
	Fn13916(m, ad+54774, 168, ad+1791)
	a = m.M
	k = 0
	goto i
d:
	aw = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[268])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if H == 0 {
		goto q
	}
	ay = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = ay
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto s
	}
	if 1073741823 < q {
		goto j
	}
	I = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aA = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[269])))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if K == 0 {
		goto t
	}
	aC = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	f = aC
u:
	if f == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G43
	if aE == aF {
		goto w
	}
	g = 0
	j = c
	Q = b + 60
	R = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	S = Fn13911(m, j, Q, R)
	a = m.M
	if g == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if S == 0 {
		goto a
	}
	k = S
	goto i
y:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto z
	}
	at = m.G11
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, E, au)
	a = m.M
	if av == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn13918(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	d = F
	goto d
A:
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
f:
	A = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[266])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[267])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, u, ap)
	a = m.M
	if i == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	d = i
	goto d
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	h = o
	goto f
h:
	aj = m.G1
	ak = Fn13962(m, l3, l1+l2<<2, b+56, b+52, l2, s, aj+54838)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak < 0 {
		goto A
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 54838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124823, b+32)
	a = m.M
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
q:
	az = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = az
	goto r
m:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto a
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto a
	}
	ac = c
	goto m
s:
	if 1073741823 < q {
		goto a
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z == 0 {
		ac = d
		goto m
	}
	goto a
t:
	aD = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	f = aD
	goto u
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
E:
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
	g = w
	j = v
	Q = b + 56
	R = 2
	goto x
}
func Fn14006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ah, b, ai, s, t, y, aj, ak, e, n, al, am, an, o, z int32
	var h, A, ao, u, ap, i, B, p, aq, ar, as, C, D, E, at, au int32
	var av, F, d, aw, G, ax, H, ay, az, c, q, I, aA, J, aB, K int32
	var aC, aD, f, aE, aF, v, w, L, N, O, P, g, j, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, k, r, ae, af, ag int32
	var l int32
	var aG int64
	_, _ = an, as
	x = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ai = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == x {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 67637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+124823, b)
	a = m.M
b:
	ag = m.G1
	Fn13916(m, ag+67572, 170, ag+1791)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		l = k
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		l = k
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
a:
	ad = m.G1
	Fn13916(m, ad+67572, 171, ad+1791)
	a = m.M
	k = 0
	goto i
d:
	aw = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[270])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if H == 0 {
		goto q
	}
	ay = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = ay
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto s
	}
	if 1073741823 < q {
		goto j
	}
	I = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aA = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[269])))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if K == 0 {
		goto t
	}
	aC = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	f = aC
u:
	if f == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G43
	if aE == aF {
		goto w
	}
	g = 0
	j = c
	Q = b + 60
	R = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	S = Fn13911(m, j, Q, R)
	a = m.M
	if g == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if S == 0 {
		goto a
	}
	k = S
	goto i
y:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto z
	}
	at = m.G11
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, E, au)
	a = m.M
	if av == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn13918(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	d = F
	goto d
A:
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
f:
	A = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[266])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[267])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, u, ap)
	a = m.M
	if i == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	d = i
	goto d
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	h = o
	goto f
h:
	aj = m.G1
	ak = Fn13962(m, l3, l1+l2<<2, b+56, b+52, l2, s, aj+67637)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak < 0 {
		goto A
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 67637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124823, b+32)
	a = m.M
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
q:
	az = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = az
	goto r
m:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto a
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto a
	}
	ac = c
	goto m
s:
	if 1073741823 < q {
		goto a
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z == 0 {
		ac = d
		goto m
	}
	goto a
t:
	aD = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	f = aD
	goto u
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
E:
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
	g = w
	j = v
	Q = b + 56
	R = 2
	goto x
}
func Fn14389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, C, am, l, D, t, E, u, F, v, an, ao, w, G, x int32
	var H, n, ap, aq, ar, y, as, at, I, z, A, J, au, K, L, B int32
	var e, f, av, aw, ax, ay, N, az, O, g, c, aA, P, aB, aC, Q int32
	var R, o, S, d, aD, T, aE, U, aF, aG, V, p, W, X, Y, Z int32
	var aa, i, ab, h, ac, ad, ae, af, j, q, aH, aI, aJ, r, ag, ah int32
	var s, ai, aj, ak, k int32
	var aK int64
	_, _ = ar, aJ
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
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
	D = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+124823, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn14065(m, ak+102873, 459, ak+2827)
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
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30796
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+124823, b+32)
	a = m.M
	goto b
q:
	j = e + 2
	goto a
r:
	j = e + 3
	goto a
e:
	az = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[273])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	if P == 0 {
		goto s
	}
	aB = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, g)
	a = m.M
	Q = aB
t:
	R = 0
	if R <= Q {
		goto u
	}
	i = 460
f:
	ab = m.G1
	Fn14065(m, ab+102873, i, ab+2827)
	a = m.M
	h = R
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		k = h
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		k = h
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = h
	goto d
l:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
w:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		j = z
		goto a
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto w
	}
	B = K
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
x:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto y
	}
	j = e + 1
	goto a
n:
	y = 0
	as = m.G1
	at = Fn14322(m, l3, D, b+56, y, b+72, l2, l, as+104311, y)
	a = m.M
	if at < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	an = m.G1
	ao = Fn14322(m, l3, D, b+56, v, b+72, l2, l, an+104311, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
y:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto r
	}
	N = e + 4
	if N != 2 {
		e = N
		f = f + 16
		goto x
	}
	goto e
s:
	aC = m.Env.PyObject_SetAttr(m, c, O, g)
	a = m.M
	Q = aC
	goto t
u:
	o = 462
	S = 0
	d = m.Env.PyList_New(m, S)
	a = m.M
	if d == S {
		i = o
		goto f
	}
	aD = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[274])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if U == 0 {
		goto D
	}
	aF = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, d)
	a = m.M
	V = aF
E:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if V < 0 {
		goto F
	}
	if 1073741823 < p {
		goto m
	}
	W = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto j
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto j
D:
	aG = m.Env.PyObject_SetAttr(m, c, T, d)
	a = m.M
	V = aG
	goto E
F:
	if 1073741823 < p {
		i = o
		goto f
	}
	aa = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		i = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = o
	goto f
}
func Fn14440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, C, am, l, D, t, E, u, F, v, an, ao, w, G, x int32
	var H, n, ap, aq, ar, y, as, at, I, z, A, J, au, K, L, B int32
	var e, f, av, aw, ax, ay, N, az, O, g, c, aA, P, aB, aC, Q int32
	var R, o, S, d, aD, T, aE, U, aF, aG, V, p, W, X, Y, Z int32
	var aa, i, ab, h, ac, ad, ae, af, j, q, aH, aI, aJ, r, ag, ah int32
	var s, ai, aj, ak, k int32
	var aK int64
	_, _ = ar, aJ
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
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
	D = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+124823, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn14065(m, ak+101343, 850, ak+2827)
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
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30796
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+124823, b+32)
	a = m.M
	goto b
q:
	j = e + 2
	goto a
r:
	j = e + 3
	goto a
e:
	az = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[277])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	if P == 0 {
		goto s
	}
	aB = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, g)
	a = m.M
	Q = aB
t:
	R = 0
	if R <= Q {
		goto u
	}
	i = 851
f:
	ab = m.G1
	Fn14065(m, ab+101343, i, ab+2827)
	a = m.M
	h = R
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		k = h
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		k = h
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = h
	goto d
l:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
w:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		j = z
		goto a
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto w
	}
	B = K
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
x:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto y
	}
	j = e + 1
	goto a
n:
	y = 0
	as = m.G1
	at = Fn14322(m, l3, D, b+56, y, b+72, l2, l, as+104311, y)
	a = m.M
	if at < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	an = m.G1
	ao = Fn14322(m, l3, D, b+56, v, b+72, l2, l, an+104311, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
y:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto r
	}
	N = e + 4
	if N != 2 {
		e = N
		f = f + 16
		goto x
	}
	goto e
s:
	aC = m.Env.PyObject_SetAttr(m, c, O, g)
	a = m.M
	Q = aC
	goto t
u:
	o = 852
	S = 0
	d = m.Env.PyList_New(m, S)
	a = m.M
	if d == S {
		i = o
		goto f
	}
	aD = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[278])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if U == 0 {
		goto D
	}
	aF = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, d)
	a = m.M
	V = aF
E:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if V < 0 {
		goto F
	}
	if 1073741823 < p {
		goto m
	}
	W = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto j
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto j
D:
	aG = m.Env.PyObject_SetAttr(m, c, T, d)
	a = m.M
	V = aG
	goto E
F:
	if 1073741823 < p {
		i = o
		goto f
	}
	aa = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		i = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = o
	goto f
}
