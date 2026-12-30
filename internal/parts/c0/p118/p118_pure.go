//go:build !arm64 && !amd64

package p118

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p117"
	"unsafe"
)

func Fn605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aj, b, ak, q, r, C, s, al, am, h, n, an, ao, ap, o int32
	var D, d, aq, E, ar, F, as, p, at, au, av, G, H, aw, c, t int32
	var I, ax, J, u, ay, az, aA, aB, j, v, K, L, aC, N, aD, aE int32
	var aF, aG, aH, O, aI, P, aJ, k, aK, Q, i, R, S, aL, T, aM int32
	var U, aN, aO, e, V, aP, aQ, aR, aS, W, X, Y, Z, aT, w, aa int32
	var aU, aV, aW, x, ab, aX, aY, aZ, y, ac, a0, a1, ad, z, A, ae int32
	var af, f, g, ag, ah, ai, l int32
	var a2 int64
	_, _ = ap, av
	B = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ak = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == B {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+123345, b)
	a = m.M
a:
	ai = m.G1
	Fn388(m, ai+82, 777, ai+2422)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
j:
	t = 0
	I = 784
	if c == t {
		ad = I
		goto k
	}
	ax = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	if c != J {
		goto q
	}
	i = 1
c:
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
	if i == 0 {
		goto r
	}
	aL = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if U == 0 {
		goto s
	}
	aN = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	e = aN
t:
	V = 785
	if e == 0 {
		ad = V
		goto k
	}
	aP = m.G31
	if e == aP {
		goto m
	}
	aQ = m.G30
	if e == aQ {
		goto m
	}
	aR = m.G5
	if e != aR {
		goto u
	}
m:
	aS = m.G31
	X = base.B2i32(e == aS)
v:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if X == 0 {
		goto w
	}
	aT = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[5])))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		f = d
		g = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[5])))
	f = d
	g = aV
b:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		l = g
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = g
	goto d
x:
	aw = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	c = aw
	goto j
y:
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
f:
	aq = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if F == 0 {
		goto x
	}
	as = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	c = as
	goto j
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto f
i:
	s = 0
	al = m.G1
	am = Fn524(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, al+101, s)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am < s {
		goto y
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 123923
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+123345, b+32)
	a = m.M
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
g:
	Fn368(m, z)
	a = m.M
	ae = m.G1
	Fn388(m, ae+82, A, ae+2422)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		l = t
		goto d
	}
	f = af
	g = t
	goto b
k:
	z = 0
	A = ad
	goto g
q:
	u = 0
	ay = m.G5
	if c == ay {
		i = u
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G17
	if az != aA {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB != 1 {
		i = u
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = j & 32
	K = int32(uint32(j)>>2) & 7
	if K == 1 {
		goto C
	}
	if K != 2 {
		goto D
	}
	if v == 0 {
		goto E
	}
	if j&64 != 0 {
		goto F
	}
	L = 28
G:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+L))))
	k = aC
e:
	if k != 70 {
		i = u
		goto c
	}
	i = 1
	goto c
B:
	aK = m.Env.PyObject_RichCompare(m, c, J, int32(2))
	a = m.M
	Q = Fn423(m, aK)
	a = m.M
	if Q < 0 {
		z = c
		A = I
		goto g
	}
	i = Q
	goto c
D:
	if v == 0 {
		goto H
	}
	if j&64 != 0 {
		goto I
	}
	O = 28
J:
	P = c + O
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	k = aJ
	goto e
E:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	k = aH
	goto e
C:
	if v == 0 {
		goto L
	}
	if j&64 != 0 {
		goto M
	}
	N = 28
N:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+N))))
	k = aD
	goto e
F:
	L = 20
	goto G
L:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	k = aF
	goto e
M:
	N = 20
	goto N
H:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = aI
	goto K
I:
	O = 20
	goto J
r:
	aZ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		f = d
		g = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[3])))
	f = d
	g = a1
	goto b
s:
	aO = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	e = aO
	goto t
u:
	W = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if W < 0 {
		z = e
		A = V
		goto g
	}
	X = W
	goto v
w:
	aW = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[6])))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		f = d
		g = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[6])))
	f = d
	g = aY
	goto b
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, af, b, ag, t, u, z, v, ah, ai, h, k, aj, ak, al, l int32
	var A, c, B, C, am, an, d, D, E, F, G, H, ao, ap, e, I int32
	var w, J, K, L, aq, ar, as, at, n, au, av, aw, N, O, P, Q int32
	var R, S, T, x, ax, U, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, o, f, V, aJ, aK, aL, W, p, X, Y, Z, q, r, aa, ab int32
	var i, ac, g, s, ad, ae, j int32
	var aM int64
	_, _ = al, aw
	y = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ag = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == y {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 59533
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 123923
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+123345, b)
	a = m.M
a:
	Q = m.G1
	Fn1370(m, Q+59519, 1161, Q+2819)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		j = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		j = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = g
	goto d
b:
	ac = m.G1
	Fn1370(m, ac+59519, i, ac+2819)
	a = m.M
	g = 0
	goto c
i:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		i = r
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = r
	goto b
j:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if R == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G17
	if x != ax {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		f = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	f = c
l:
	V = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = Fn1544(m, b+64, 3, aL+6, W<<25>>31+int32(uint32(W)>>2)&7)
	a = m.M
	if p != 0 {
		goto t
	}
	q = f
	r = 1166
	goto i
u:
	P = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= P {
		R = P
		goto j
	}
	q = e
	r = 1165
	goto i
v:
	if h == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
w:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, an, b+64, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto m
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	F = 1165
	if d == 0 {
		i = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
x:
	H = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto f
	}
	w = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		K = w
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto f
	}
	K = J
y:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if e == 0 {
		i = F
		goto b
	}
	aq = m.G31
	if e == aq {
		goto n
	}
	ar = m.G30
	if e == ar {
		goto n
	}
	as = m.G5
	if e != as {
		goto u
	}
n:
	at = m.G31
	R = base.B2i32(e == at)
	goto j
g:
	if l2 != 1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	c = l
	goto e
h:
	v = 0
	ah = m.G1
	ai = Fn1495(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, ah+59533, v)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai < v {
		goto v
	}
	if l2 != 0 {
		c = h
		goto e
	}
	if h != 0 {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 59533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+123345, b+32)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto h
r:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
B:
	g = c
	goto c
s:
	ay = m.G36
	if x != ay {
		goto C
	}
	az = m.G36
	aA = *(*int32)(unsafe.Add(a, uint32(az)+44))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = aB
o:
	if o == 0 {
		i = 1166
		goto b
	}
	f = o
	goto l
C:
	aC = m.G35
	if x == aC {
		aD = m.G35
		aE = *(*int32)(unsafe.Add(a, uint32(aD)+44))
		aF = m.T0[aE].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		o = aF
		goto o
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[13])))
	aI = m.Env.PyObject_Format(m, c, aH)
	a = m.M
	o = aI
	goto o
t:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		g = p
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		g = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	goto c
}
func Fn2006(m *base.Module) int32 {
	a := m.M
	var S, b, u, c, i, T, U, V, W, X, v, w, o, Y, Z, aa int32
	var ab, x, f, ac, ad, ae, af, ag, ah, y, e, ai, aj, ak, al, am int32
	var an, ao, z, d, ap, aq, ar, as, at, au, av, aw, ax, ay, A, B int32
	var p, az, aA, aB, aC, C, D, q, aD, aE, aF, aG, E, g, aH, aI int32
	var aJ, aK, aL, aM, F, G, r, aN, aO, aP, aQ, H, h, aR, aS, aT int32
	var aU, aV, aW, I, j, aX, aY, aZ, a0, a1, J, k, a2, a3, a4, a5 int32
	var a6, K, l, a7, a8, a9, ba, bb, L, N, O, s, P, t, Q, R int32
	var n int32
	var bc int64
	S = m.G0
	b = S - 96
	m.G0 = b
	u = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = u
		goto b
	}
	i = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	v = Fn2023(m, b+60, b+64, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19]))) = v
	if v == 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	o = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	x = Fn2023(m, b+56, b+64, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23]))) = x
	if x == w {
		goto a
	}
	f = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	y = Fn2023(m, b+52, b+64, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	z = Fn2023(m, b+48, b+64, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))) = z
	if z == 0 {
		goto a
	}
	d = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	bc = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bc
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	A = Fn2023(m, b+44, b+64, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = A
	if A == 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	p = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	C = Fn2023(m, b+40, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50]))) = C
	if C == B {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	q = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	E = Fn2023(m, b+36, b+64, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54]))) = E
	if E == D {
		goto a
	}
	g = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	F = Fn2023(m, b+32, b+64, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60]))) = F
	if F == 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	r = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	H = Fn2023(m, b+28, b+64, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64]))) = H
	if H == G {
		goto a
	}
	h = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	I = Fn2023(m, b+24, b+64, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69]))) = I
	if I == 0 {
		goto a
	}
	j = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	J = Fn2023(m, b+20, b+64, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))) = J
	if J == 0 {
		goto a
	}
	k = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	K = Fn2023(m, b+16, b+64, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))) = K
	if K == 0 {
		goto a
	}
	l = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	L = Fn2023(m, b+12, b+64, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		n = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	s = 0
	if O == s {
		R = s
		goto c
	}
	n = s
b:
	m.G0 = b + 96
	return n
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		n = u
		goto b
	}
	t = -1
	Q = P + t
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		n = t
		goto b
	}
	R = t
	goto c
}
func Fn3023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[84])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 84626
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn2373(m, aq+84601, 758, aq+2299)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 84626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[85])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[86])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[86]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+uint32(_consts[87])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	p = Fn2885(m, aK, aJ+1415, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+84626)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+84626)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+84601, 758, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn3049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[94])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79194
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn2373(m, aq+79169, 878, aq+2299)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 79194
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[96])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[96]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+uint32(_consts[97])))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	p = Fn2885(m, aK, aJ+1427, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+79194)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+79194)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+79169, 878, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn3051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[94])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 84271
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn2373(m, aq+84246, 885, aq+2299)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 84271
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[101])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[102])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[102]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+uint32(_consts[103])))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	p = Fn2885(m, aK, aJ+1428, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+84271)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+84271)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+84246, 885, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn3060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[108])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 80008
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn2373(m, aq+79983, 935, aq+2299)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 80008
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[109])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[110])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[110]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+uint32(_consts[111])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	p = Fn2885(m, aK, aJ+1431, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+80008)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+80008)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+79983, 935, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn3082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[116])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 26762
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn2373(m, aq+26737, 1025, aq+2299)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 26762
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[117])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[118])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[118]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+uint32(_consts[119])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	p = Fn2885(m, aK, aJ+1437, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+26762)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+26762)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+26737, 1025, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn3695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, r, s, y, ao, ap, f, n, aq, ar, as, o, z int32
	var e, A, at, t, au, h, B, p, av, aw, ax, C, D, E, ay, az int32
	var aA, F, d, aB, aC, u, v, G, H, I, J, K, i, g, L, N int32
	var c, O, P, Q, R, S, T, U, aD, aE, j, V, W, aF, aG, X int32
	var Y, Z, aa, ab, ac, ad, ae, w, af, ag, ah, ai, k, q, aj, ak int32
	var al, l int32
	var aH int64
	_, _ = as, ax
	x = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	an = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == x {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 81882
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+123345, b)
	a = m.M
b:
	al = m.G1
	Fn3437(m, al+81861, 705, al+1025)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		l = k
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		l = k
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = k
	goto c
a:
	ai = m.G1
	Fn3437(m, ai+81861, 725, ai+1025)
	a = m.M
	k = 0
	goto i
d:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = m.G43
	if aB == aC {
		goto r
	}
	K = b + 60
	i = d
	g = 0
	L = -2147483648
s:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = Fn3427(m, i, K, L)
	a = m.M
	if g == N {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if c == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
t:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
u:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	j = m.Env.PyObject_VectorcallMethod(m, aE, b+56, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if j == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	X = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if X == 0 {
		goto a
	}
	k = X
	goto i
w:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto x
	}
	ay = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, E, az)
	a = m.M
	if aA == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	F = Fn3440(m, t)
	a = m.M
	if F == 0 {
		goto a
	}
	d = F
	goto d
y:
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
f:
	A = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124])))
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
	au = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, at, t, au)
	a = m.M
	if h == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	d = h
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	e = o
	goto f
h:
	ao = m.G1
	ap = Fn3632(m, l3, l1+l2<<2, b+56, b+52, l2, r, ao+81882)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < 0 {
		goto y
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 81882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 123923
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+123345, b+32)
	a = m.M
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
B:
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	K = b + 56
	i = u
	g = v
	L = 1
	goto s
v:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	w = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		ag = w
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto a
	}
	ag = af
D:
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn3696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, r, s, y, ao, ap, f, n, aq, ar, as, o, z int32
	var e, A, at, t, au, h, B, p, av, aw, ax, C, D, E, ay, az int32
	var aA, F, d, aB, aC, u, v, G, H, I, J, K, i, g, L, N int32
	var c, O, P, Q, R, S, T, U, aD, aE, j, V, W, aF, aG, X int32
	var Y, Z, aa, ab, ac, ad, ae, w, af, ag, ah, ai, k, q, aj, ak int32
	var al, l int32
	var aH int64
	_, _ = as, ax
	x = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	an = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == x {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 81220
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+123345, b)
	a = m.M
b:
	al = m.G1
	Fn3437(m, al+81199, 728, al+1025)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		l = k
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		l = k
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = k
	goto c
a:
	ai = m.G1
	Fn3437(m, ai+81199, 751, ai+1025)
	a = m.M
	k = 0
	goto i
d:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = m.G43
	if aB == aC {
		goto r
	}
	K = b + 60
	i = d
	g = 0
	L = -2147483648
s:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = Fn3427(m, i, K, L)
	a = m.M
	if g == N {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if c == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
t:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
u:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	j = m.Env.PyObject_VectorcallMethod(m, aE, b+56, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if j == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	X = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if X == 0 {
		goto a
	}
	k = X
	goto i
w:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto x
	}
	ay = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, E, az)
	a = m.M
	if aA == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	F = Fn3440(m, t)
	a = m.M
	if F == 0 {
		goto a
	}
	d = F
	goto d
y:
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
f:
	A = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124])))
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
	au = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, at, t, au)
	a = m.M
	if h == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	d = h
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	e = o
	goto f
h:
	ao = m.G1
	ap = Fn3632(m, l3, l1+l2<<2, b+56, b+52, l2, r, ao+81220)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < 0 {
		goto y
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 81220
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 123923
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+123345, b+32)
	a = m.M
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
B:
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	K = b + 56
	i = u
	g = v
	L = 1
	goto s
v:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	w = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		ag = w
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto a
	}
	ag = af
D:
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, r, ah, s, t, y, u, z, ai, aj, A, ak, B, al, C int32
	var h, am, an, D, ao, ap, aq, v, ar, w, E, x, F, as, G, at int32
	var au, av, H, aw, ax, ay, i, az, aA, aB, c, aC, e, d, I, aD int32
	var aE, f, J, K, L, N, O, j, P, Q, R, S, k, T, U, V int32
	var l, aF, aG, aH, n, W, X, o, Y, Z, p, aa, ab, q, ac, ad int32
	var ae, g int32
	var af, aI, aJ int64
	_, _ = aB, aH
	ag = m.G0
	b = ag - 112
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	r = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	aI = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 94662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30434
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, i+123345, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ae = m.G1
	Fn3995(m, ae+94222, 477, ae+2329)
	a = m.M
	g = 0
b:
	m.G0 = b + 112
	return g
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 94662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, l+123345, b+32)
	a = m.M
	goto d
c:
	aC = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[132])))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aE, b+64, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto n
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if f != 0 {
		goto s
	}
	L = m.G1
	Fn3995(m, L+94222, 484, L+2329)
	a = m.M
s:
	if e == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		g = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		g = f
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = f
	goto b
j:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	as = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < G {
		goto v
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = G + 1
v:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	av = m.G30
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto w
	}
	aw = m.G30
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
w:
	ax = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	ay = m.G5
	c = ay
	goto c
k:
	ai = m.G1
	aj = Fn4207(m, l3, l1+l2<<2, b+64, b+96, l2, s, ai+94662)
	a = m.M
	if aj < 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A != 0 {
		h = A
		goto x
	}
	ak = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < B {
		goto y
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = B + 1
y:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	h = C
x:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		goto z
	}
	an = m.G30
	D = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < D {
		goto A
	}
	ao = m.G30
	*(*int32)(unsafe.Add(a, uint32(ao))) = D + 1
A:
	ap = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
z:
	if 1 < uint32(l2) {
		c = h
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aq == 0 {
		V = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		c = h
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+96+v<<2)))
	if ar == 0 {
		V = v
		goto m
	}
	c = h
	goto c
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	goto k
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	goto l
}
func Fn4324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[135])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 66401
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn3995(m, aq+66356, 615, aq+2329)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 66401
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[136])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[137])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[137]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+929780+T<<2)+2892))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	p = Fn4219(m, aK, aJ+2458, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn4207(m, l3, F, b+56, b+72, l2, l, az+66401)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4207(m, l3, F, b+56, b+72, l2, l, au+66401)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn3995(m, ac+66356, 615, ac+2329)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn4344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[135])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 66401
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn3995(m, aq+66283, 727, aq+2329)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 66401
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[144]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+929780+T<<2)+3036))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	p = Fn4219(m, aK, aJ+2462, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn4207(m, l3, F, b+56, b+72, l2, l, az+66401)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4207(m, l3, F, b+56, b+72, l2, l, au+66401)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn3995(m, ac+66283, 727, ac+2329)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn4350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, at, b, au, w, x, D, av, aw, g, p, ax, ay, az, q, E int32
	var c, aA, F, aB, G, aC, r, aD, aE, aF, H, I, aG, d, J, aH int32
	var aI, aJ, aK, K, L, N, O, s, aL, aM, e, aN, P, aO, Q, aP int32
	var aQ, i, aR, aS, j, k, R, S, y, z, T, U, h, l, t, u int32
	var n, V, W, X, Y, Z, aa, ab, ac, aT, ad, aU, ae, aV, aW, aX int32
	var aY, af, ag, ah, ai, aj, ak, al, am, an, ao, A, B, f, ap, o int32
	var aq, ar, as, v int32
	var aZ int64
	_, _ = az, aF
	C = 0
	at = m.G0
	b = at - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	au = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == C {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 109839
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 123923
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+123345, b)
	a = m.M
b:
	as = m.G1
	Fn3995(m, as+109796, 768, as+2329)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
i:
	J = 769
	if d == 0 {
		f = J
		goto a
	}
	aH = m.G31
	if d == aH {
		goto j
	}
	aI = m.G30
	if d == aI {
		goto j
	}
	aJ = m.G5
	if d != aJ {
		goto q
	}
j:
	aK = m.G31
	L = base.B2i32(d == aK)
r:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if L == 0 {
		goto s
	}
	s = 770
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[149])))
	e = Fn3985(m, aM)
	a = m.M
	if e == 0 {
		f = s
		goto a
	}
	aN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[150])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if Q == 0 {
		goto t
	}
	aP = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	i = aP
u:
	if i == 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = m.G43
	if aR == aS {
		goto w
	}
	h = e
	l = 0
	t = b + 60
	u = -2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	n = Fn3987(m, h, t, u)
	a = m.M
	Fn3951(m, l)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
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
	if n == 0 {
		f = s
		goto a
	}
	Z = 0
	Fn4028(m, n, Z, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		f = s
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	ac = 770
	if ab == 0 {
		A = n
		B = ac
		goto f
	}
	f = ac
a:
	ap = m.G1
	Fn3995(m, ap+109796, f, ap+2329)
	a = m.M
	o = 0
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		v = o
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		v = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = o
	goto d
x:
	aG = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = aG
	goto i
y:
	if g == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
c:
	aA = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[148])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if G == 0 {
		goto x
	}
	aC = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = aC
	goto i
g:
	if l2 != 1 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		c = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	c = q
	goto c
h:
	av = m.G1
	aw = Fn4207(m, l3, l1+l2<<2, b+56, b+52, l2, w, av+109839)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto y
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 109839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 123923
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, p+123345, b+32)
	a = m.M
	goto b
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
f:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f = B
	goto a
v:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		f = s
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	ao = 770
	if an != 0 {
		f = ao
		goto a
	}
	A = e
	B = ao
	goto f
A:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		f = J
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	al = 769
	if ak == 0 {
		A = d
		B = al
		goto f
	}
	f = al
	goto a
q:
	K = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if K < 0 {
		goto A
	}
	L = K
	goto r
s:
	aT = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[148])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aU)+76))
	if ae == 0 {
		goto B
	}
	aV = m.G31
	aW = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, aV)
	a = m.M
	af = aW
C:
	if 0 <= af {
		goto D
	}
	f = 772
	goto a
t:
	aQ = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	i = aQ
	goto u
w:
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
E:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
F:
	y = 2
	z = b + 56
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		h = j
		l = k
		t = z
		u = y
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		h = j
		l = k
		t = z
		u = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = j
	l = k
	t = z
	u = y
	goto e
B:
	aX = m.G31
	aY = m.Env.PyObject_SetAttr(m, c, ad, aX)
	a = m.M
	af = aY
	goto C
D:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		o = ag
		goto n
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	o = ai
	goto n
}
func Fn4727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[152])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn4407(m, aq+70532, 406, aq+2647)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[153])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[154]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+932916+T<<2)+2192))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	p = Fn4676(m, aK, aJ+2775, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn4667(m, l3, F, b+56, b+72, l2, l, az+70611)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4667(m, l3, F, b+56, b+72, l2, l, au+70611)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn4407(m, ac+70532, 406, ac+2647)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn4729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[152])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn4407(m, aq+70532, 408, aq+2647)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[160])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[161])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[161]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+932916+T<<2)+2228))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	p = Fn4676(m, aK, aJ+2776, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn4667(m, l3, F, b+56, b+72, l2, l, az+70611)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4667(m, l3, F, b+56, b+72, l2, l, au+70611)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn4407(m, ac+70532, 408, ac+2647)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn4733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[164])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 28607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn4407(m, aq+28523, 431, aq+2647)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 28607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[165])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[166])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[166]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+932916+T<<2)+2300))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	p = Fn4676(m, aK, aJ+2778, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn4667(m, l3, F, b+56, b+72, l2, l, az+28607)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4667(m, l3, F, b+56, b+72, l2, l, au+28607)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn4407(m, ac+28523, 431, ac+2647)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn4735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[164])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 28607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn4407(m, aq+28523, 435, aq+2647)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 28607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[170])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[171]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+932916+T<<2)+2336))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	p = Fn4676(m, aK, aJ+2779, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn4667(m, l3, F, b+56, b+72, l2, l, az+28607)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4667(m, l3, F, b+56, b+72, l2, l, au+28607)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn4407(m, ac+28523, 435, ac+2647)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn5912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[174])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn5753(m, aq+86038, 64, aq+1449)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[175])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[176])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[176]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+941956+T<<2)+852))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	p = Fn5905(m, aK, aJ+3640, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn5898(m, l3, F, b+56, b+72, l2, l, az+86156)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn5898(m, l3, F, b+56, b+72, l2, l, au+86156)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn5753(m, ac+86038, 64, ac+1449)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn5921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[174])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn5753(m, aq+86089, 156, aq+1449)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[182])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[183])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[183]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+941956+T<<2)+996))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	p = Fn5905(m, aK, aJ+3644, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn5898(m, l3, F, b+56, b+72, l2, l, az+86156)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn5898(m, l3, F, b+56, b+72, l2, l, au+86156)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn5753(m, ac+86089, 156, ac+1449)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, k, F, v, G, w, H, av, aw, x, I, y, J int32
	var l, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, e, f int32
	var aD, aE, aF, aG, P, Q, n, C, D, R, aH, S, T, g, aI, aJ int32
	var U, V, W, X, c, Y, Z, aK, o, aL, aM, aa, aN, p, ab, ac int32
	var h, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, i, s int32
	var aO, aP, aQ, t, an, ao, u, ap, aq, ar, j int32
	var aR, as int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[187])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 90487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+123345, b)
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
	Fn6832(m, ar+90471, 146, ar+1506)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 90487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+123345, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	Q = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[188])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[189])))
	if R < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[189]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+948980+T<<2)+1668))
	as = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	aI = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aK = m.G2
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[190])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[192])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	p = Fn7086(m, aL, aK+4327, aM, c, aa, aa, aN)
	a = m.M
	if p == 0 {
		h = c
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
		j = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		j = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		i = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	aA = m.G1
	aB = Fn7084(m, l3, F, b+56, b+72, l2, k, aA+90487)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn7084(m, l3, F, b+56, b+72, l2, k, av+90487)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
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
	Fn6832(m, ad+90471, 146, ad+1506)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	U = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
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
func Fn7120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, E, as, j, F, v, G, w, H, at, au, x, I, y, J int32
	var k, av, aw, ax, ay, az, K, z, A, L, aA, N, O, B, e, f int32
	var aB, aC, aD, aE, P, Q, l, C, D, R, aF, S, T, n, aG, aH int32
	var U, V, W, X, c, Y, Z, aI, o, aJ, aK, aL, aM, p, aa, ab int32
	var g, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, h, s int32
	var aN, aO, aP, t, am, an, u, ao, ap, aq, i int32
	var aQ int64
	_, _, _ = ax, aG, aP
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto j
	}
	F = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 81587
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30434
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, k+123345, b)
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
	Fn6832(m, aq+81565, 207, aq+1506)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 81587
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+123345, b+32)
	a = m.M
	goto b
r:
	h = e + 2
	goto a
s:
	h = e + 3
	goto a
e:
	Q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[196])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[197])))
	if R < 1 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aF != 88 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[197]))) = T
	n = *(*int32)(unsafe.Add(a, uint32(S+948980+T<<2)+1776))
	base.MemoryFill(m, n, int32(0), int32(88))
	aG = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
t:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aI = m.G2
	o = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198])))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199])))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	p = Fn7111(m, aI+4330, aJ, c, aK, aL, aM)
	a = m.M
	if p == 0 {
		g = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
		i = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		i = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if aA == 0 {
		h = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if aB == 0 {
		h = e
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aC != 0 {
		goto z
	}
	h = e + 1
	goto a
o:
	ay = m.G1
	az = Fn7084(m, l3, F, b+56, b+72, l2, j, ay+81587)
	a = m.M
	if az < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	at = m.G1
	au = Fn7084(m, l3, F, b+56, b+72, l2, j, at+81587)
	a = m.M
	if au < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aD = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aD == 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aE == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn6832(m, ac+81565, 207, ac+1506)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = g
	goto m
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+152))
	U = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
	goto h
}
func Fn7527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[202])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn7375(m, aq+85897, 186, aq+2679)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[203])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[204])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[204]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+953124+T<<2)+984))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	p = Fn7497(m, aK, aJ+4654, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn7495(m, l3, F, b+56, b+72, l2, l, az+86156)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7495(m, l3, F, b+56, b+72, l2, l, au+86156)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7375(m, ac+85897, 186, ac+2679)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[211])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn7739(m, aq+85944, 49, aq+2712)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[212])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[213])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[213]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+955492+T<<2)+844))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	p = Fn7879(m, aK, aJ+4870, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn7877(m, l3, F, b+56, b+72, l2, l, az+86156)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7877(m, l3, F, b+56, b+72, l2, l, au+86156)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7739(m, ac+85944, 49, ac+2712)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[211])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn7739(m, aq+85850, 85, aq+2712)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[220])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[220]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+955492+T<<2)+988))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	p = Fn7879(m, aK, aJ+4874, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn7877(m, l3, F, b+56, b+72, l2, l, az+86156)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7877(m, l3, F, b+56, b+72, l2, l, au+86156)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7739(m, ac+85850, 85, ac+2712)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn8152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[224])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn7957(m, aq+86128, 274, aq+1478)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[225])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[226])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[226]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+956708+T<<2)+1628))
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
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	p = Fn8128(m, aK, aJ+5018, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn8126(m, l3, F, b+56, b+72, l2, l, az+86156)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn8126(m, l3, F, b+56, b+72, l2, l, au+86156)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7957(m, ac+86128, 274, ac+1478)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn8163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[233])))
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 34948
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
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
	Fn7957(m, aq+34918, 341, aq+1478)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 34948
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[234])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[235])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[235]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+956708+T<<2)+1736))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	p = Fn8128(m, aK, aJ+5020, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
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
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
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
		goto x
	}
	B = N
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
	aA = Fn8126(m, l3, F, b+56, b+72, l2, l, az+34948)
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
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn8126(m, l3, F, b+56, b+72, l2, l, au+34948)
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
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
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
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7957(m, ac+34918, 341, ac+1478)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn8172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, as, b, at, A, B, E, au, av, g, v, aw, ax, ay, w, F int32
	var p, G, x, H, az, I, J, q, aA, y, aB, aC, aD, K, L, aE int32
	var N, O, P, Q, R, S, c, T, r, e, U, aF, C, aG, s, V int32
	var W, aH, aI, aJ, X, d, aK, Y, aL, Z, aM, aN, f, aa, ab, t int32
	var aO, aP, aQ, aR, k, aS, ac, ad, ae, af, ag, l, n, ah, ai, aj int32
	var ak, al, am, h, i, an, o, j, ao, ap, z, aq, ar, u int32
	var aT int64
	_, _, _ = ay, aA, aD
	D = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	at = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == D {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 27508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 123923
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, y+123345, b)
	a = m.M
b:
	S = m.G1
	Fn7957(m, S+27136, 399, S+1478)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
d:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = j
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aq {
		u = j
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	if ar != 0 {
		u = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = j
	goto c
a:
	an = m.G1
	Fn7957(m, an+27136, i, an+1478)
	a = m.M
	o = h
	j = 0
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = T + 1
u:
	r = 402
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		h = c
		i = r
		goto a
	}
	U = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[242])))
	C = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[243])))
	aG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aF, C, aG)
	a = m.M
	if s == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		d = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = V + 1
	d = s
k:
	aK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[244])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if Z == 0 {
		goto w
	}
	aM = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	f = aM
x:
	if f == 0 {
		ag = d
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	t = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[245])))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[231])))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[242])))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	k = Fn7955(m, t+794376, 0, aO, c, aP, aQ, aR)
	a = m.M
	if k != 0 {
		goto y
	}
	l = f
	n = 0
n:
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
	if l == 0 {
		h = c
		i = r
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		h = c
		i = r
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		h = c
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = c
	i = r
	goto a
p:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+152))
	N = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if N != 0 {
		c = N
		goto j
	}
	O = 399
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		h = P
		i = O
		goto a
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	h = R
	i = O
	goto a
z:
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	G = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[240])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[241])))
	if H < 1 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if az != 12 {
		goto p
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[241]))) = J
	q = *(*int32)(unsafe.Add(a, uint32(I+956708+J<<2)+1880))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	aA = m.Env.PyObject_Init(m, q, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
	goto j
g:
	if l2 != 1 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	p = w
	goto f
h:
	au = m.G1
	av = Fn8126(m, l3, l1+l2<<2, b+64, b+76, l2, A, au+27508)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av < 0 {
		goto z
	}
	if l2 != 0 {
		p = g
		goto f
	}
	if g != 0 {
		p = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 27508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, v+123345, b+32)
	a = m.M
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto h
l:
	l = 0
	n = ag
	goto n
q:
	ag = 0
	goto l
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto C
	}
	aH = m.G11
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, W, aI)
	a = m.M
	if aJ == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	X = Fn7960(m, C)
	a = m.M
	if X == 0 {
		goto q
	}
	d = X
	goto k
w:
	aN = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	f = aN
	goto x
y:
	aS = m.Env.PyDict_SetItem(m, e, f, k)
	a = m.M
	if aS < 0 {
		l = f
		n = k
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		o = c
		j = e
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		o = c
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = c
	j = e
	goto d
}
func Fn9308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, e, b, aN, aO, aP, aQ, aR, g, O, aS, aT, aU, q, aV, aW int32
	var P, Q, r, aX, R, s, B, S, T, aY, h, C, f, aZ, U, a0 int32
	var D, V, E, W, X, F, G, Y, j, H, Z, aa, a1, a2, a3, k int32
	var ab, ac, ad, ae, af, ag, l, ah, ai, t, aj, ak, al, a4, I, a5 int32
	var o, am, an, a6, a7, a8, ao, c, a9, ap, ba, aq, bb, bc, d, ar int32
	var as, bd, be, J, K, at, au, av, aw, ax, p, n, ay, bf, az, aA int32
	var aB, aC, aD, aE, u, aF, aG, v, w, x, y, z, aH, aI, i, aJ int32
	var aK, L, bg, aL, A, N int32
	_ = aU
	aM = m.G0
	e = aM - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aN {
	case 0:
		goto v
	case 1:
		goto w
	default:
		N = 0
	}
k:
	m.G0 = e + 16
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	N = A
	goto k
a:
	L = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bg == L {
		A = L
		goto b
	}
	aL = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, aL+33520, 336, aL+967)
	a = m.M
	A = L
	goto b
c:
	if i == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		i = y
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		i = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = y
	goto c
f:
	if x == 0 {
		i = w
		goto c
	}
	y = w
	z = x
	goto l
d:
	w = 0
	x = v
	goto f
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	if t == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	al = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[247])))
	I = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[248])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if o == 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		c = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	c = o
n:
	a9 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[249])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if aq == 0 {
		goto y
	}
	bb = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	d = bb
z:
	if d == 0 {
		w = c
		x = l
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G43
	if bd == be {
		goto A
	}
	ax = e + 12
	p = d
	n = 0
	ay = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bf
	az = 0
	aA = Fn8957(m, p, ax, ay, az)
	a = m.M
	if n == az {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if aA == 0 {
		v = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = aA
	goto k
e:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		A = ad
		goto b
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	A = af
	goto b
r:
	Z = m.T0[H].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Z != 0 {
		ag = Y
		l = j
		ah = Z
		ai = H
		goto m
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		k = j
		goto e
	}
	a1 = m.G22
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = Fn8997(m, aa, a2)
	a = m.M
	if a3 == 0 {
		v = j
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto e
j:
	aZ = m.G20
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C != aZ {
		goto C
	}
	if U <= h {
		k = f
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, uint32(a0+h<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if V < 1073741824 {
		X = V
		F = D
		goto s
	}
	G = D
t:
	ag = h + 1
	l = f
	ah = G
	ai = 0
	goto m
w:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	if l2 == B {
		w = B
		x = s
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if T != 0 {
		Y = S
		j = s
		H = T
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = S
	C = aY
	f = s
	goto j
v:
	aO = m.G5
	if l2 == aO {
		goto D
	}
	if l2 == 0 {
		goto a
	}
	aP = m.G1
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+34336)
	a = m.M
	goto a
D:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = O + 116176
		aS = m.G27
		aT = *(*int32)(unsafe.Add(a, uint32(aS)))
		aU = m.Env.PyErr_Format(m, aT, O+11168, e)
		a = m.M
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = m.G20
	if q == aV {
		goto E
	}
	aW = m.G21
	if q != aW {
		goto F
	}
E:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		h = P
		C = q
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	h = P
	C = q
	f = g
	goto j
F:
	r = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if r == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+112))
	if R != 0 {
		Y = -1
		j = r
		H = R
		goto r
	}
	y = 0
	z = r
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
	G = F
	goto t
C:
	if U <= h {
		k = f
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f+h<<2+16)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		G = E
		goto t
	}
	X = W
	F = E
	goto s
x:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto G
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, an, a7)
	a = m.M
	if a8 == 0 {
		v = l
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	ao = Fn8967(m, I)
	a = m.M
	if ao == 0 {
		v = l
		goto d
	}
	c = ao
	goto n
y:
	bc = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	d = bc
	goto z
A:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
H:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < au {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au + 1
I:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ax = e + 8
	p = J
	n = K
	ay = 2
	goto B
}
func Fn9463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, A, am, j, B, r, C, s, D, t, an, ao, u, E, v int32
	var F, k, ap, aq, ar, w, as, at, G, x, y, H, au, I, J, z int32
	var d, e, av, aw, ax, ay, K, g, c, L, az, aA, l, N, O, P int32
	var Q, R, S, aB, aC, n, T, U, V, W, X, Y, Z, aa, ab, f int32
	var ac, ad, ae, af, h, o, aD, aE, aF, p, ag, ah, q, ai, aj, ak int32
	var i int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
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
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto h
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 82221
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30434
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+123345, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ak = m.G1
	Fn8947(m, ak+82187, 1980, ak+967)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 82221
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30434
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+123345, b+32)
	a = m.M
	goto b
s:
	h = d + 2
	goto a
t:
	h = d + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l != 0 {
		goto v
	}
	aa = 1982
w:
	ab = m.G1
	Fn8947(m, ab+82187, aa, ab+967)
	a = m.M
	f = 0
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
		i = f
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		i = f
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = f
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto y
	}
	z = I
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = z
	e = b + 72 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av == 0 {
		h = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aw != 0 {
		goto A
	}
	h = d + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn9245(m, l3, B, b+56, w, b+72, l2, j, as+82221, w)
	a = m.M
	if at < w {
		goto b
	}
	goto l
g:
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
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	an = m.G1
	ao = Fn9245(m, l3, B, b+56, t, b+72, l2, j, an+82221, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
A:
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ay == 0 {
		goto t
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto z
	}
	goto e
v:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
F:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483647), S)
	a = m.M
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
	if n == 0 {
		aa = 1983
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		f = X
		goto j
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	f = Z
	goto j
}
func Fn10248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aj, b, ak, t, u, x, al, am, f, n, an, ao, ap, o, y int32
	var d, aq, z, ar, A, as, p, at, au, av, B, C, aw, c, h, D int32
	var ax, ay, i, v, E, F, G, az, aA, aB, aC, aD, aE, aF, aG, H int32
	var I, aH, j, e, J, K, aI, L, aJ, N, aK, aL, O, q, P, Q int32
	var R, aM, aN, r, S, T, U, V, W, X, Y, Z, aa, ab, ac, g int32
	var ad, k, s, ae, af, ag, l int32
	var aO, aP, aQ, ah, ai int64
	var aR float64
	_, _ = ap, av
	w = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ak = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == w {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 74811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+123345, b)
	a = m.M
a:
	ag = m.G1
	Fn10022(m, ag+74740, 428, ag+1738)
	a = m.M
	l = 0
d:
	m.G0 = b + 64
	return l
h:
	h = 434
	if c == 0 {
		g = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G36
	ay = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[256])))
	if D != ax {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&1 == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		e = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	e = i
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aI = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[255])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	if N == 0 {
		goto t
	}
	aK = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, L, e)
	a = m.M
	O = aK
u:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if O < 0 {
		goto v
	}
	if 1073741823 < q {
		goto k
	}
	P = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	r = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483647), R)
	a = m.M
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
	if r != 0 {
		goto x
	}
	g = 435
b:
	ad = m.G1
	Fn10022(m, ad+74740, g, ad+1738)
	a = m.M
	k = 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		l = k
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		l = k
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto d
y:
	aw = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	c = aw
	goto h
z:
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aq = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[255])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if A == 0 {
		goto y
	}
	as = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	c = as
	goto h
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	d = o
	goto e
g:
	al = m.G1
	am = Fn10194(m, l3, l1+l2<<2, b+56, b+52, l2, t, al+74811)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < 0 {
		goto z
	}
	if l2 != 0 {
		d = f
		goto e
	}
	if f != 0 {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 74811
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 123923
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+123345, b+32)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = x + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto g
n:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	g = h
	goto b
v:
	if 1073741823 < q {
		g = h
		goto b
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		g = h
		goto b
	}
	ac = e
	goto n
C:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		g = h
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa == 0 {
		ac = c
		goto n
	}
	g = h
	goto b
c:
	if j == 0 {
		goto C
	}
	e = j
	goto i
D:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != 0 {
		goto E
	}
	I = H
F:
	aH = m.Env.PyLong_FromLong(m, I+1)
	a = m.M
	j = aH
	goto c
r:
	aE = m.G35
	if D != aE {
		goto G
	}
	aR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aF = m.Env.PyFloat_FromDouble(m, base.F64_add(aR, float64(1)))
	a = m.M
	j = aF
	goto c
s:
	F = v & 2
	G = int32(uint32(v) >> 3)
	if G == 1 {
		goto D
	}
	if G != 2 {
		goto H
	}
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ah = aP<<30 | aQ
	if F != 0 {
		goto I
	}
	ai = ah
J:
	az = m.Env.PyLong_FromLongLong(m, ai+1)
	a = m.M
	j = az
	goto c
H:
	aA = m.G36
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	j = aD
	goto c
I:
	ai = 0 - ah
	goto J
G:
	aG = m.Env.PyNumber_InPlaceAdd(m, c, i)
	a = m.M
	j = aG
	goto c
E:
	I = 0 - H
	goto F
t:
	aL = m.Env.PyObject_SetAttr(m, d, L, e)
	a = m.M
	O = aL
	goto u
x:
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		k = W
		goto m
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	k = Y
	goto m
}
func Fn10612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, B, ar, C, s, t, D, u, E, as, at, F, j, G, v int32
	var au, k, av, aw, ax, l, H, I, n, J, w, x, K, o, L, c int32
	var y, N, ay, O, az, P, aA, d, aB, Q, R, S, aC, aD, aE, p int32
	var T, U, V, aF, e, aG, aH, z, A, W, X, Y, Z, f, aa, g int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, h, q, am, an, r int32
	var ao, ap, i int32
	var aI int64
	_, _, _ = ax, aB, aE
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aI = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 18107
	aB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	Q = d + 6331
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 1 {
		goto u
	}
	R = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l2 < 1 {
		goto w
	}
	S = d + 30434
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, d+123345, b)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	V = m.G1
	Fn10459(m, V+18022, 295, V+1804)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
l:
	if e == 0 {
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G43
	if aG == aH {
		goto z
	}
	f = 0
	aa = b + 60
	g = c
	ab = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ac = Fn10456(m, g, aa, ab)
	a = m.M
	if f == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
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
	if ac == 0 {
		goto c
	}
	h = ac
B:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = h
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		i = h
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = h
	goto b
C:
	aF = m.Env.PyObject_GetAttr(m, y, O)
	a = m.M
	e = aF
	goto l
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
D:
	ay = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[260])))
	az = *(*int32)(unsafe.Add(a, uint32(y)+4))
	P = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if P == 0 {
		goto C
	}
	aA = m.T0[P].(func(*base.Module, int32, int32) int32)(m, y, O)
	a = m.M
	e = aA
	goto l
i:
	switch l2 + -1 {
	case 0:
		w = 0
		goto o
	case 1:
		goto E
	default:
		goto r
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
j:
	as = m.G1
	at = Fn10565(m, l3, l1+l2<<2, b+56, b+72, l2, s, as+18107)
	a = m.M
	if at < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		v = F
		goto F
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	v = j
F:
	if l2 != 0 {
		c = v
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au != 0 {
		c = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 18107
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, k+123345, b+32)
	a = m.M
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto j
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if w != 0 {
		c = w
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(C)+8))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto d
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	w = n
	goto o
s:
	Q = d + 7301
	goto t
u:
	R = 1
	goto v
w:
	S = d + 123923
	goto x
c:
	al = m.G1
	Fn10459(m, al+18022, 296, al+1804)
	a = m.M
	h = 0
	goto B
y:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
z:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
M:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
N:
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
	f = A
	aa = b + 56
	g = z
	ab = 2
	goto A
}
func Fn11194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, am, b, A, r, s, B, t, C, u, D, an, ao, E, ap, F int32
	var aq, G, h, ar, v, as, i, H, w, x, I, y, J, at, K, au int32
	var L, f, av, N, O, aw, ax, ay, d, az, P, g, e, aA, Q, aB int32
	var aC, c, R, aD, aE, S, T, z, U, V, W, X, j, Y, Z, aa int32
	var ab, ac, ad, ae, k, aF, aG, aH, l, af, ag, n, ah, ai, o, aj int32
	var ak, al, p int32
	var aI, aJ int64
	_, _, _ = av, ay, aH
	q = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 48294
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 30434
	av = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	N = f + 6331
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto t
	}
	O = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, f+123345, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	al = m.G1
	Fn11106(m, al+48207, 93, al+2272)
	a = m.M
	p = 0
f:
	m.G0 = b + 96
	return p
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 48294
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30434
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, k+123345, b+32)
	a = m.M
	goto c
a:
	az = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[263])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if Q == 0 {
		goto v
	}
	aB = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	c = aB
w:
	if c == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aE, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto g
	}
	z = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		V = z
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto g
	}
	V = U
z:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if S != 0 {
		j = S
		goto A
	}
x:
	X = m.G1
	Fn11106(m, X+48207, 95, X+2272)
	a = m.M
	j = 0
A:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if g == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		p = j
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		p = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = j
	goto f
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto o
	case 1:
		goto B
	default:
		goto q
	}
j:
	an = m.G1
	ao = Fn11177(m, l3, l1+l2<<2, b+64, b+80, l2, r, an+48294)
	a = m.M
	if ao < 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E != 0 {
		h = E
		goto C
	}
	ap = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < F {
		goto D
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = F + 1
D:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	h = G
C:
	if 1 < uint32(l2) {
		d = h
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ar == 0 {
		ae = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = h
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if as == 0 {
		ae = v
		goto m
	}
	d = h
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	at = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < K {
		goto J
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = K + 1
J:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	d = L
	goto a
B:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	w = i
	goto o
r:
	N = f + 7301
	goto s
t:
	O = 2
	goto u
v:
	aC = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	c = aC
	goto w
}
func Fn11893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, A, ao, r, s, B, t, ap, aq, C, ar, D, as, E, u int32
	var at, j, au, av, aw, k, F, G, v, H, ax, I, ay, J, w, K int32
	var az, aA, x, aB, f, L, l, aC, aD, aE, n, N, O, P, Q, aF int32
	var aG, aH, R, c, aI, S, aJ, T, aK, aL, d, o, U, aM, aN, y int32
	var z, V, W, X, Y, Z, g, e, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, h, p, aj, ak, q, al, am, i int32
	var aO int64
	_, _ = aw, aE
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	A = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	aO = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 59509
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 123923
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, l+123345, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	P = m.G1
	Fn11698(m, P+59490, 158, P+1714)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		i = h
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		i = h
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = h
	goto c
a:
	ai = m.G1
	Fn11698(m, ai+59490, 179, ai+1714)
	a = m.M
	h = 0
	goto l
g:
	aI = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[269])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if T == 0 {
		goto r
	}
	aK = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	d = aK
s:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto t
	}
	if 1073741823 < o {
		goto m
	}
	U = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = m.G43
	if aM == aN {
		goto u
	}
	Z = b + 68
	g = d
	e = 0
	aa = -2147483646
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ab = 0
	ac = Fn11686(m, g, Z, aa, ab)
	a = m.M
	if e == ab {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ac == 0 {
		goto a
	}
	h = ac
	goto l
w:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto x
	}
	aF = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_GivenExceptionMatches(m, Q, aG)
	a = m.M
	if aH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	R = Fn11701(m, x)
	a = m.M
	if R == 0 {
		goto a
	}
	c = R
	goto g
i:
	K = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[267])))
	x = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[268])))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aA, x, aB)
	a = m.M
	if f == 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 1
	c = f
	goto g
j:
	if l2 != 1 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	ax = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto z
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = I + 1
z:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	w = J
	goto i
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
k:
	t = 0
	ap = m.G1
	aq = Fn11866(m, l3, l1+l2<<2, b+64, t, b+56, l2, r, ap+59509, t)
	a = m.M
	if aq < t {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C != 0 {
		u = C
		goto A
	}
	ar = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < D {
		goto B
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = D + 1
B:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	u = E
A:
	if l2 != 0 {
		w = u
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at != 0 {
		w = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 59509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, j+123345, b+32)
	a = m.M
	goto d
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	goto k
r:
	aL = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	d = aL
	goto s
t:
	if 1073741823 < o {
		goto a
	}
	ah = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
u:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
D:
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
E:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	Z = b + 64
	g = y
	e = z
	aa = 3
	goto v
}
func Fn12282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, am, b, A, r, s, B, t, C, u, D, an, ao, E, ap, F int32
	var aq, G, h, ar, v, as, i, H, w, x, I, y, J, at, K, au int32
	var L, f, av, N, O, aw, ax, ay, d, az, P, g, e, aA, Q, aB int32
	var aC, c, R, aD, aE, S, T, z, U, V, W, X, j, Y, Z, aa int32
	var ab, ac, ad, ae, k, aF, aG, aH, l, af, ag, n, ah, ai, o, aj int32
	var ak, al, p int32
	var aI, aJ int64
	_, _, _ = av, ay, aH
	q = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 48294
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 30434
	av = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	N = f + 6331
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto t
	}
	O = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, f+123345, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	al = m.G1
	Fn12236(m, al+48261, 19, al+874)
	a = m.M
	p = 0
f:
	m.G0 = b + 96
	return p
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 48294
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30434
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, k+123345, b+32)
	a = m.M
	goto c
a:
	az = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[272])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if Q == 0 {
		goto v
	}
	aB = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	c = aB
w:
	if c == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aE, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto g
	}
	z = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		V = z
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto g
	}
	V = U
z:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if S != 0 {
		j = S
		goto A
	}
x:
	X = m.G1
	Fn12236(m, X+48261, 21, X+874)
	a = m.M
	j = 0
A:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if g == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		p = j
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		p = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = j
	goto f
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto o
	case 1:
		goto B
	default:
		goto q
	}
j:
	an = m.G1
	ao = Fn12277(m, l3, l1+l2<<2, b+64, b+80, l2, r, an+48294)
	a = m.M
	if ao < 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E != 0 {
		h = E
		goto C
	}
	ap = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < F {
		goto D
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = F + 1
D:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	h = G
C:
	if 1 < uint32(l2) {
		d = h
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ar == 0 {
		ae = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = h
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if as == 0 {
		ae = v
		goto m
	}
	d = h
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	at = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < K {
		goto J
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = K + 1
J:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	d = L
	goto a
B:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	w = i
	goto o
r:
	N = f + 7301
	goto s
t:
	O = 2
	goto u
v:
	aC = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	c = aC
	goto w
}
func Fn13140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, as, b, at, t, u, D, v, au, av, h, o, aw, ax, ay, p int32
	var E, d, F, G, az, aA, c, H, I, J, aB, aC, aD, aE, q, aF int32
	var aG, aH, K, L, N, O, P, Q, r, aI, aJ, f, aK, R, aL, S int32
	var aM, aN, g, s, T, aO, aP, w, x, U, V, W, X, Y, i, y int32
	var Z, aQ, aR, j, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, z, A, e, an, B, ao, k, l, ap, aq, ar, n int32
	var aS int64
	_, _ = ay, aH
	C = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	at = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == C {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 91299
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+123345, b)
	a = m.M
b:
	ar = m.G1
	Fn13086(m, ar+91259, 16, ar+1379)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		n = k
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = k
	goto c
a:
	an = m.G1
	Fn13086(m, an+91259, e, an+1379)
	a = m.M
	B = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao == B {
		n = B
		goto c
	}
	k = B
	l = ao
	goto d
e:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = z
	goto a
r:
	if 1073741823 < s {
		e = r
		goto a
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	am = 18
	if al != 0 {
		e = am
		goto a
	}
	z = am
	A = f
	goto e
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		e = J
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	ak = 17
	if aj == 0 {
		z = ak
		A = c
		goto e
	}
	e = ak
	goto a
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if O != 0 {
		goto t
	}
	r = 18
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[276])))
	f = Fn13078(m, aJ)
	a = m.M
	if f == 0 {
		e = r
		goto a
	}
	aK = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[277])))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if S == 0 {
		goto u
	}
	aM = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	g = aM
v:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto r
	}
	if 1073741823 < s {
		goto k
	}
	T = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = m.G43
	if aO == aP {
		goto w
	}
	Y = b + 60
	i = g
	y = 0
	Z = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	j = Fn13089(m, i, Y, Z)
	a = m.M
	Fn13069(m, y)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if j == 0 {
		e = r
		goto a
	}
	Fn13134(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		e = r
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	ae = 18
	if ad == 0 {
		z = ae
		A = j
		goto e
	}
	e = ae
	goto a
y:
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < 0 {
		goto s
	}
	O = N
	goto i
z:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
A:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	J = 17
	if c == 0 {
		e = J
		goto a
	}
	aB = m.G31
	if c == aB {
		goto n
	}
	aC = m.G30
	if c == aC {
		goto n
	}
	aD = m.G5
	if c != aD {
		goto y
	}
n:
	aE = m.G31
	O = base.B2i32(c == aE)
	goto i
g:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto f
h:
	v = 0
	au = m.G1
	av = Fn13133(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, au+91299, v)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av < v {
		goto z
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 91299
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 123923
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+123345, b+32)
	a = m.M
	goto b
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto h
t:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		k = af
		l = d
		goto d
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	k = ah
	l = d
	goto d
u:
	aN = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	g = aN
	goto v
w:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
D:
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
E:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	Y = b + 56
	i = w
	y = x
	Z = 2
	goto x
}
func Fn13141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, as, b, at, t, u, D, v, au, av, h, o, aw, ax, ay, p int32
	var E, d, F, G, az, aA, c, H, I, J, aB, aC, aD, aE, q, aF int32
	var aG, aH, K, L, N, O, P, Q, r, aI, aJ, f, aK, R, aL, S int32
	var aM, aN, g, s, T, aO, aP, w, x, U, V, W, X, Y, i, y int32
	var Z, aQ, aR, j, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, z, A, e, an, B, ao, k, l, ap, aq, ar, n int32
	var aS int64
	_, _ = ay, aH
	C = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	at = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == C {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 70033
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+123345, b)
	a = m.M
b:
	ar = m.G1
	Fn13086(m, ar+69993, 20, ar+1379)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		n = k
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = k
	goto c
a:
	an = m.G1
	Fn13086(m, an+69993, e, an+1379)
	a = m.M
	B = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao == B {
		n = B
		goto c
	}
	k = B
	l = ao
	goto d
e:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = z
	goto a
r:
	if 1073741823 < s {
		e = r
		goto a
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	am = 22
	if al != 0 {
		e = am
		goto a
	}
	z = am
	A = f
	goto e
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		e = J
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	ak = 21
	if aj == 0 {
		z = ak
		A = c
		goto e
	}
	e = ak
	goto a
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if O != 0 {
		goto t
	}
	r = 22
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[276])))
	f = Fn13078(m, aJ)
	a = m.M
	if f == 0 {
		e = r
		goto a
	}
	aK = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[277])))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if S == 0 {
		goto u
	}
	aM = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	g = aM
v:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto r
	}
	if 1073741823 < s {
		goto k
	}
	T = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = m.G43
	if aO == aP {
		goto w
	}
	Y = b + 60
	i = g
	y = 0
	Z = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	j = Fn13089(m, i, Y, Z)
	a = m.M
	Fn13069(m, y)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if j == 0 {
		e = r
		goto a
	}
	Fn13134(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		e = r
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	ae = 22
	if ad == 0 {
		z = ae
		A = j
		goto e
	}
	e = ae
	goto a
y:
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < 0 {
		goto s
	}
	O = N
	goto i
z:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
A:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	J = 21
	if c == 0 {
		e = J
		goto a
	}
	aB = m.G31
	if c == aB {
		goto n
	}
	aC = m.G30
	if c == aC {
		goto n
	}
	aD = m.G5
	if c != aD {
		goto y
	}
n:
	aE = m.G31
	O = base.B2i32(c == aE)
	goto i
g:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto f
h:
	v = 0
	au = m.G1
	av = Fn13133(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, au+70033, v)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av < v {
		goto z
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 70033
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 123923
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+123345, b+32)
	a = m.M
	goto b
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto h
t:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		k = af
		l = d
		goto d
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	k = ah
	l = d
	goto d
u:
	aN = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	g = aN
	goto v
w:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
D:
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
E:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	Y = b + 56
	i = w
	y = x
	Z = 2
	goto x
}
func Fn13329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, z, ak, k, A, s, B, t, C, al, D, am, u, E, v int32
	var F, l, an, ao, ap, aq, G, ar, H, w, x, I, as, J, K, y int32
	var e, f, at, au, av, aw, L, ax, N, d, g, ay, O, az, aA, c int32
	var aB, aC, P, n, Q, aD, aE, aF, R, o, S, T, aG, U, V, W int32
	var X, Y, Z, h, aa, ab, ac, ad, i, p, aH, aI, aJ, q, ae, af int32
	var r, ag, ah, ai, j int32
	var aK int64
	_, _ = ap, aJ
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+123345, b)
	a = m.M
c:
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
	Fn13203(m, ai+11745, 59, ai+2568)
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 11778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+123345, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[283])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto u
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = az
v:
	if c == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G20
	if aB != aC {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= n {
		goto k
	}
	if n <= P>>1 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+n<<2))) = d
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto m
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		j = h
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
z:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		i = w
		goto a
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto z
	}
	y = J
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		i = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	aq = m.G1
	G = 0
	ar = Fn13324(m, l3, A, b+56, b+72, l2, k, aq+11778, G)
	a = m.M
	if ar < G {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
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
	al = m.G1
	D = 0
	am = Fn13324(m, l3, A, b+56, b+72, l2, k, al+11778, D)
	a = m.M
	if am < D {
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
		goto A
	}
	goto e
u:
	aA = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aA
	goto v
h:
	Fn13174(m, c)
	a = m.M
	U = m.G1
	Fn13203(m, U+11745, 60, U+2568)
	a = m.M
	h = 0
	goto m
k:
	aG = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aG {
		goto f
	}
	goto h
w:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	R = 0
	o = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), R)
	a = m.M
	if o == R {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
}
func Fn13330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, z, ak, k, A, s, B, t, C, al, D, am, u, E, v int32
	var F, l, an, ao, ap, aq, G, ar, H, w, x, I, as, J, K, y int32
	var e, f, at, au, av, aw, L, ax, N, d, g, ay, O, az, aA, c int32
	var aB, aC, P, n, Q, aD, aE, aF, R, o, S, T, aG, U, V, W int32
	var X, Y, Z, h, aa, ab, ac, ad, i, p, aH, aI, aJ, q, ae, af int32
	var r, ag, ah, ai, j int32
	var aK int64
	_, _ = ap, aJ
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49602
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+123345, b)
	a = m.M
c:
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
	Fn13203(m, ai+49569, 62, ai+2568)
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 49602
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+123345, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[283])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto u
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = az
v:
	if c == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G20
	if aB != aC {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= n {
		goto k
	}
	if n <= P>>1 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+n<<2))) = d
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto m
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		j = h
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
z:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		i = w
		goto a
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto z
	}
	y = J
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		i = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	aq = m.G1
	G = 0
	ar = Fn13324(m, l3, A, b+56, b+72, l2, k, aq+49602, G)
	a = m.M
	if ar < G {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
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
	al = m.G1
	D = 0
	am = Fn13324(m, l3, A, b+56, b+72, l2, k, al+49602, D)
	a = m.M
	if am < D {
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
		goto A
	}
	goto e
u:
	aA = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aA
	goto v
h:
	Fn13174(m, c)
	a = m.M
	U = m.G1
	Fn13203(m, U+49569, 63, U+2568)
	a = m.M
	h = 0
	goto m
k:
	aG = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aG {
		goto f
	}
	goto h
w:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	R = 0
	o = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), R)
	a = m.M
	if o == R {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
}
func Fn13331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, z, ak, k, A, s, B, t, C, al, D, am, u, E, v int32
	var F, l, an, ao, ap, aq, G, ar, H, w, x, I, as, J, K, y int32
	var e, f, at, au, av, aw, L, ax, N, d, g, ay, O, az, aA, c int32
	var aB, aC, P, n, Q, aD, aE, aF, R, o, S, T, aG, U, V, W int32
	var X, Y, Z, h, aa, ab, ac, ad, i, p, aH, aI, aJ, q, ae, af int32
	var r, ag, ah, ai, j int32
	var aK int64
	_, _ = ap, aJ
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 89778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+123345, b)
	a = m.M
c:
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
	Fn13203(m, ai+89745, 65, ai+2568)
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 89778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+123345, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[283])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto u
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = az
v:
	if c == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G20
	if aB != aC {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= n {
		goto k
	}
	if n <= P>>1 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+n<<2))) = d
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto m
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		j = h
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
z:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		i = w
		goto a
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto z
	}
	y = J
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		i = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	aq = m.G1
	G = 0
	ar = Fn13324(m, l3, A, b+56, b+72, l2, k, aq+89778, G)
	a = m.M
	if ar < G {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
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
	al = m.G1
	D = 0
	am = Fn13324(m, l3, A, b+56, b+72, l2, k, al+89778, D)
	a = m.M
	if am < D {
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
		goto A
	}
	goto e
u:
	aA = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aA
	goto v
h:
	Fn13174(m, c)
	a = m.M
	U = m.G1
	Fn13203(m, U+89745, 66, U+2568)
	a = m.M
	h = 0
	goto m
k:
	aG = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aG {
		goto f
	}
	goto h
w:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	R = 0
	o = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), R)
	a = m.M
	if o == R {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
}
func Fn13346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, B, an, n, C, u, D, v, E, ao, F, ap, w, G, x int32
	var H, o, aq, ar, as, at, I, au, J, y, z, K, av, L, N, A int32
	var g, h, aw, ax, ay, az, O, d, j, p, P, aA, e, Q, aB, aC int32
	var c, R, S, T, aD, U, aE, V, aF, aG, W, q, X, Y, Z, aa int32
	var ab, ac, i, ad, ae, f, af, ag, k, r, aH, aI, aJ, s, ah, ai int32
	var t, aj, ak, al, l int32
	var aK int64
	_, _ = as, aJ
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	aK = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+123345, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	al = m.G1
	Fn13203(m, al+99817, 138, al+2568)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30434
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+123345, b+32)
	a = m.M
	goto b
r:
	k = g + 2
	goto a
s:
	k = g + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	P = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	e = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[288])))
	if e == p {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
u:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[289])))
	c = m.Env.PyObject_Vectorcall(m, aC, b+68, int32(-2147483647), e)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if c != 0 {
		goto v
	}
t:
	T = m.G1
	Fn13203(m, T+99817, 139, T+2568)
	a = m.M
	if d != 0 {
		i = p
		goto f
	}
	f = p
h:
	if j == 0 {
		l = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		l = f
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto d
l:
	J = (2 - l2) & 3
	if J == 0 {
		A = l2
		goto w
	}
	y = l2
	z = b + 56 + l2<<2
	K = J
x:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if av == 0 {
		k = y
		goto a
	}
	L = y + 1
	N = K + -1
	if N != 0 {
		y = L
		z = z + 4
		K = N
		goto x
	}
	A = L
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = A
	h = b + 56 + A<<2
y:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if aw == 0 {
		k = g
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ax != 0 {
		goto z
	}
	k = g + 1
	goto a
o:
	at = m.G1
	I = 0
	au = Fn13324(m, l3, C, b+64, b+56, l2, n, at+103078, I)
	a = m.M
	if au < I {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	ao = m.G1
	F = 0
	ap = Fn13324(m, l3, C, b+64, b+56, l2, n, ao+103078, F)
	a = m.M
	if ap < F {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto j
z:
	ay = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ay == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if az == 0 {
		goto s
	}
	O = g + 4
	if O != 2 {
		g = O
		h = h + 16
		goto y
	}
	goto e
f:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		f = i
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		f = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = i
	goto h
v:
	aD = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[290])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if V == 0 {
		goto E
	}
	aF = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	W = aF
F:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if W < 0 {
		goto G
	}
	if 1073741823 < q {
		goto m
	}
	X = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto f
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto f
E:
	aG = m.Env.PyObject_SetAttr(m, d, U, c)
	a = m.M
	W = aG
	goto F
G:
	if 1073741823 < q {
		goto n
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ac = m.G1
	Fn13203(m, ac+99817, 139, ac+2568)
	a = m.M
	i = 0
	goto f
}
func Fn13351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, r, c, aP, aQ, C, aR, aS, aT, i, T, aU, aV, aW, s, aX int32
	var aY, U, V, D, t, W, aZ, X, u, Y, Z, aa, a0, j, E, h int32
	var a1, ab, a2, F, ac, G, ad, ae, H, I, af, n, J, ag, ah, a3 int32
	var a4, a5, ai, d, aj, ak, v, al, am, a6, an, K, a7, ao, a8, a9 int32
	var b, L, ap, ba, N, bb, p, aq, ar, bc, bd, be, as, k, at, au int32
	var av, aw, bf, O, bg, q, ax, ay, bh, bi, bj, az, o, aA, aB, aC int32
	var aD, aE, l, w, aF, aG, x, aH, aI, bk, bl, y, aJ, z, aK, aL int32
	var P, Q, A, aM, e, f, g, R, bm, aN, B, S int32
	_ = aW
	aO = m.G0
	r = aO - 16
	m.G0 = r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aP {
	case 0:
		goto t
	case 1:
		goto u
	default:
		S = 0
	}
k:
	m.G0 = r + 16
	return S
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13214(m, l0)
	a = m.M
	S = B
	goto k
a:
	Fn13174(m, f)
	a = m.M
	Fn13174(m, e)
	a = m.M
	Fn13174(m, g)
	a = m.M
	R = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == R {
		B = R
		goto b
	}
	aN = m.G1
	Fn13359(m)
	a = m.M
	Fn13203(m, aN+33520, 156, aN+2568)
	a = m.M
	B = R
	goto b
c:
	aM = 0
	e = A
	f = aM
	g = aM
	goto a
f:
	e = P
	f = Q
	g = 0
	goto a
d:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	bk = m.G30
	bl = m.G31
	if x != 0 {
		goto v
	}
	y = bk
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = y
	goto k
h:
	w = Fn13358(m, b, l)
	a = m.M
	if w < 0 {
		e = b
		f = d
		g = l
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		x = w
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		x = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = w
	goto d
e:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		B = aC
		goto b
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	B = aE
	goto b
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	o = n
	goto e
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	if v == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	a6 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[291])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ao == 0 {
		goto z
	}
	a8 = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	b = a8
A:
	L = 0
	if b != 0 {
		goto B
	}
	e = 0
	f = d
	g = L
	goto a
o:
	ag = m.T0[J].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ag != 0 {
		ai = af
		d = n
		aj = ag
		ak = J
		goto n
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		o = n
		goto e
	}
	a3 = m.G22
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = Fn13226(m, ah, a4)
	a = m.M
	if a5 != 0 {
		goto y
	}
	P = 0
	Q = n
	goto f
j:
	a1 = m.G20
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if E != a1 {
		goto C
	}
	if ab <= j {
		o = h
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a2+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac < 1073741824 {
		ae = ac
		H = F
		goto p
	}
	I = F
q:
	ai = j + 1
	d = h
	aj = I
	ak = 0
	goto n
u:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	if l2 != 0 {
		goto D
	}
	e = 0
	f = u
	g = Y
	goto a
t:
	aQ = m.G5
	if l2 == aQ {
		goto E
	}
	C = 0
	if l2 == C {
		A = C
		goto c
	}
	aR = m.G1
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+34336)
	a = m.M
	A = C
	goto c
E:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(r))) = T + 116176
		aU = m.G27
		aV = *(*int32)(unsafe.Add(a, uint32(aU)))
		aW = m.Env.PyErr_Format(m, aV, T+11168, r)
		a = m.M
		A = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = m.G20
	if s == aX {
		goto F
	}
	aY = m.G21
	if s != aY {
		goto G
	}
F:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		j = U
		E = s
		h = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	j = U
	E = s
	h = i
	goto j
G:
	D = 0
	t = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if t == D {
		A = D
		goto c
	}
	W = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aZ)+112))
	if X == W {
		e = D
		f = t
		g = W
		goto a
	}
	af = -1
	n = t
	J = X
	goto o
D:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aa != 0 {
		af = Z
		n = u
		J = aa
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = Z
	E = a0
	h = u
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
	I = H
	goto q
C:
	if ab <= j {
		o = h
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(h+j<<2+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		I = G
		goto q
	}
	ae = ad
	H = G
	goto p
z:
	a9 = m.Env.PyObject_GetAttr(m, K, an)
	a = m.M
	b = a9
	goto A
B:
	ap = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[292])))
	N = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[293])))
	bb = *(*int32)(unsafe.Add(a, uint32(N)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ba, N, bb)
	a = m.M
	if p == 0 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		k = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
	k = p
r:
	at = Fn13358(m, b, k)
	a = m.M
	if 0 <= at {
		goto I
	}
	e = b
	f = d
	g = k
	goto a
H:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto J
	}
	bc = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ar, bd)
	a = m.M
	if be == 0 {
		e = b
		f = d
		g = L
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	as = Fn13206(m, N)
	a = m.M
	if as == 0 {
		e = b
		f = d
		g = L
		goto a
	}
	k = as
	goto r
I:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if at == 0 {
		x = 0
		goto d
	}
	aw = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[292])))
	O = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[294])))
	bg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bf, O, bg)
	a = m.M
	if q == 0 {
		goto K
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		l = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
	l = q
	goto h
K:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto L
	}
	bh = m.G11
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ay, bi)
	a = m.M
	if bj == 0 {
		P = b
		Q = d
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	az = Fn13206(m, O)
	a = m.M
	if az == 0 {
		P = b
		Q = d
		goto f
	}
	l = az
	goto h
v:
	y = bl
	goto w
}
func Fn13378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, x, aN, L, q, N, h, j, O, aO, aP, aQ, P, Q, aR, aS int32
	var R, S, T, U, y, V, aT, W, b, z, B, i, aU, aV, X, aW int32
	var C, Y, D, Z, aa, E, F, ab, ac, aX, aY, aZ, ad, ae, G, af int32
	var A, ag, ah, a0, ai, H, a1, aj, a2, a3, c, k, l, ak, a4, I int32
	var a5, r, al, am, a6, a7, a8, an, n, ao, ap, aq, ar, a9, J, ba int32
	var s, as, at, bb, bc, bd, au, o, av, aw, ax, ay, az, aA, aB, be int32
	var bf, t, u, v, d, e, f, g, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var p, K, bg, aK, w, aL int32
	_ = aQ
	aM = m.G0
	x = aM - 16
	m.G0 = x
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aN != 0 {
		aL = 0
		goto t
	}
	L = 218
	if l2 == 0 {
		p = L
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = 0
	h = m.Env.PySet_New(m, N)
	a = m.M
	if h == N {
		p = L
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if j != 0 {
		goto u
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 116176
	aO = m.G27
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, O+11168, x)
	a = m.M
	P = 0
	t = 218
	u = P
	v = P
d:
	d = t
	e = u
	f = v
	g = 0
a:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if e == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if g == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		p = d
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		p = d
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = d
b:
	K = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bg == K {
		w = K
		goto e
	}
	aK = m.G1
	Fn13359(m)
	a = m.M
	Fn13203(m, aK+33520, p, aK+2568)
	a = m.M
	w = K
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13214(m, l0)
	a = m.M
	aL = w
t:
	m.G0 = x + 16
	return aL
u:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = m.G20
	if Q == aR {
		goto v
	}
	aS = m.G21
	if Q != aS {
		goto w
	}
v:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R <= 1073741823 {
		goto x
	}
	b = j
	z = 0
	B = 0
k:
	i = B
l:
	if z != 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = m.G20
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aU != aV {
		goto z
	}
	if X <= i {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aW+i<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if Y < 1073741824 {
		aa = Y
		E = C
		goto m
	}
	F = C
n:
	G = i + 1
	af = F
A:
	A = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = af
	if A == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	a0 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[291])))
	H = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aj == 0 {
		goto B
	}
	a2 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, H, ai)
	a = m.M
	c = a2
C:
	k = 0
	l = 219
	if c == k {
		t = l
		u = b
		v = k
		goto d
	}
	ak = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[292])))
	I = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[293])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if r == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		n = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	n = r
o:
	ao = Fn13350(m, c, n)
	a = m.M
	if 0 <= ao {
		goto E
	}
	d = l
	e = b
	f = n
	g = c
	goto a
w:
	T = 218
	U = 0
	y = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if y != 0 {
		goto F
	}
	t = T
	u = 0
	v = U
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	S = 0
	b = j
	z = S
	B = S
	goto k
F:
	V = 0
	aT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	if W == V {
		d = T
		e = y
		f = U
		g = V
		goto a
	}
	b = y
	z = W
	B = -1
	goto k
G:
	t = 218
	u = b
	v = k
	goto d
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		w = h
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		w = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	w = h
	goto e
y:
	ab = m.T0[z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ab != 0 {
		G = i
		af = ab
		goto A
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto f
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = Fn13226(m, ac, aY)
	a = m.M
	if aZ != 0 {
		goto H
	}
	t = 218
	u = b
	v = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
	F = E
	goto n
z:
	if X <= i {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+16+i<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		F = D
		goto n
	}
	aa = Z
	E = D
	goto m
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	a3 = m.Env.PyObject_GetAttr(m, H, ai)
	a = m.M
	c = a3
	goto C
D:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto I
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, am, a7)
	a = m.M
	if a8 == 0 {
		d = l
		e = b
		f = k
		g = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	an = Fn13206(m, I)
	a = m.M
	if an == 0 {
		d = l
		e = b
		f = k
		g = c
		goto a
	}
	n = an
	goto o
E:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if ao != 0 {
		goto J
	}
	ar = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[292])))
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[294])))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a9, J, ba)
	a = m.M
	if s == 0 {
		goto K
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		o = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	o = s
q:
	av = Fn13350(m, c, o)
	a = m.M
	if 0 <= av {
		goto L
	}
	d = l
	e = b
	f = o
	g = c
	goto a
c:
	be = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bf = m.Env.PySet_Add(m, h, be)
	a = m.M
	if bf == 0 {
		i = G
		goto l
	}
	goto G
J:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
K:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto M
	}
	bb = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, at, bc)
	a = m.M
	if bd == 0 {
		d = l
		e = b
		f = k
		g = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	au = Fn13206(m, J)
	a = m.M
	if au == 0 {
		d = l
		e = b
		f = k
		g = c
		goto a
	}
	o = au
	goto q
L:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if av == 0 {
		i = G
		goto l
	}
	goto c
	goto c
}
func Fn14160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, Q, b, q, R, S, r, h, T, U, V, i, W, s, X, Y int32
	var Z, t, u, aa, ab, ac, ad, ae, af, ag, j, v, ah, ai, aj, ak int32
	var al, am, an, k, l, c, w, x, n, ao, y, ap, aq, z, ar, as int32
	var at, au, A, f, B, C, D, E, F, o, G, H, g, I, J, K int32
	var L, av, d, e, N, aw, O, ax, P int32
	_, _, _ = Z, ac, aj
	p = 0
	Q = m.G0
	b = Q - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch R {
	case 0:
		goto k
	case 1:
		goto l
	default:
		P = p
	}
m:
	m.G0 = b + 48
	return P
g:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	P = ax
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13817(m, l0)
	a = m.M
	goto g
a:
	Fn13761(m, e)
	a = m.M
	N = 0
	Fn13761(m, N)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aw == N {
		goto c
	}
	Fn14073(m, 0)
	a = m.M
	O = m.G1
	Fn13806(m, O+37878, d, O+2798)
	a = m.M
	goto c
d:
	d = k
	e = c
	goto a
e:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		goto c
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = L + 1
	goto c
b:
	d = 706
	e = 0
	goto a
l:
	if l2 != 0 {
		goto e
	}
	goto b
k:
	S = m.G5
	if l2 == S {
		goto n
	}
	r = 705
	h = 0
	if l2 == h {
		d = r
		e = h
		goto a
	}
	T = m.G1
	U = m.G10
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+78268)
	a = m.M
	d = r
	e = h
	goto a
n:
	i = *(*int32)(unsafe.Add(a, uint32(q)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if W == 0 {
		s = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = s + 60581
		X = m.G15
		Y = *(*int32)(unsafe.Add(a, uint32(X)))
		Z = m.Env.PyErr_Format(m, Y, s+76954, b)
		a = m.M
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if t == 0 {
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 26371
		aa = m.G15
		ab = *(*int32)(unsafe.Add(a, uint32(aa)))
		ac = m.Env.PyErr_Format(m, ab, u+76954, b+16)
		a = m.M
		goto b
	}
	ad = m.G5
	if t == ad {
		ae = m.G1
		af = m.G10
		ag = *(*int32)(unsafe.Add(a, uint32(af)))
		m.Env.PyErr_SetString(m, ag, ae+81601)
		a = m.M
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 29055
		ah = m.G15
		ai = *(*int32)(unsafe.Add(a, uint32(ah)))
		aj = m.Env.PyErr_Format(m, ai, v+76954, b+32)
		a = m.M
		goto b
	}
	ak = m.G5
	if j == ak {
		al = m.G1
		am = m.G10
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		m.Env.PyErr_SetString(m, an, al+76850)
		a = m.M
		goto b
	}
	k = 706
	l = 0
	c = m.Env.PyDict_Copy(m, j)
	a = m.M
	if c == l {
		d = k
		e = l
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	n = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	if y == 0 {
		goto o
	}
	ap = m.G1
	aq = m.Env.Py_EnterRecursiveCall(m, ap+19374)
	a = m.M
	if aq != 0 {
		goto d
	}
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, n, x, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if z != 0 {
		f = z
		goto h
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.G1
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	m.Env.PyErr_SetString(m, au, as+55649)
	a = m.M
	goto d
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	D = Fn14083(m, l0, f, b+44)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if D == 1 {
		goto p
	}
	if D != 0 {
		d = k
		e = l
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto e
o:
	A = m.Env.PyObject_Call(m, n, x, c)
	a = m.M
	if A == 0 {
		goto d
	}
	f = A
	goto h
p:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
