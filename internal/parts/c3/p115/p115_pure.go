//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p114"
	"unsafe"
)

func Fn591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, am, an, C, r, ao, ap, aq, ar, D, s, as, E, at, au, d int32
	var e, f, av, aw, ax, ay, F, t, G, az, u, aA, g, H, I, aB int32
	var aC, aD, J, v, K, aE, w, aF, h, L, N, aG, aH, aI, O, P int32
	var Q, R, x, j, S, T, y, k, U, V, W, X, Y, aJ, Z, aK int32
	var z, aL, l, aa, ab, aM, aN, aO, ac, aP, A, aQ, n, ad, ae, aR int32
	var aS, aT, af, B, ag, i, o, ah, ai, b, c, p, aU, aj, q, ak int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch al {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		ak = 0
	}
r:
	return ak
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn382(m, l0)
	a = m.M
	ak = q
	goto r
a:
	p = 0
	Fn315(m, p)
	a = m.M
	Fn315(m, c)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aU == p {
		q = p
		goto b
	}
	aj = m.G1
	Fn586(m)
	a = m.M
	Fn363(m, aj+71249, b, aj+1587)
	a = m.M
	q = p
	goto b
i:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aJ = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	if W == 0 {
		goto s
	}
	aK = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, Z, z, aL)
	a = m.M
	if l == 0 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= aa {
		i = l
		goto c
	}
	B = l
	ag = aa
u:
	*(*int32)(unsafe.Add(a, uint32(B))) = ag + 1
	i = B
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return i
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return y
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return x
q:
	if l2 != 0 {
		goto v
	}
	b = 225
	c = 0
	goto a
p:
	v = 0
	if l2 != 0 {
		goto w
	}
	b = 224
	c = v
	goto a
o:
	t = 0
	if l2 != 0 {
		goto x
	}
	b = 223
	c = t
	goto a
n:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = m.G5
	if l2 == an {
		goto y
	}
	C = 221
	r = 0
	if l2 == r {
		b = C
		c = r
		goto a
	}
	ao = m.G1
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+22475)
	a = m.M
	b = C
	c = r
	goto a
y:
	ar = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	s = *(*int32)(unsafe.Add(a, uint32(am)+8))
	as = *(*int32)(unsafe.Add(a, uint32(s)+4))
	E = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if E == 0 {
		goto z
	}
	at = m.T0[E].(func(*base.Module, int32, int32) int32)(m, s, D)
	a = m.M
	d = at
A:
	e = 223
	f = 0
	if d == f {
		b = e
		c = f
		goto a
	}
	av = m.G11
	if d == av {
		goto k
	}
	aw = m.G12
	if d == aw {
		goto k
	}
	ax = m.G5
	if d != ax {
		goto B
	}
k:
	ay = m.G11
	W = base.B2i32(d == ay)
	goto i
z:
	au = m.Env.PyObject_GetAttr(m, s, D)
	a = m.M
	d = au
	goto A
B:
	F = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= F {
		W = F
		goto i
	}
	b = e
	c = d
	goto a
x:
	G = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[1])))
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, az, u, aA)
	a = m.M
	if g == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		y = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
	y = g
	goto e
C:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto l
	}
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, I, aC)
	a = m.M
	if aD != 0 {
		goto D
	}
	b = 224
	c = t
	goto a
l:
	J = Fn366(m, u)
	a = m.M
	if J != 0 {
		y = J
		goto e
	}
	b = 224
	c = t
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
w:
	K = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aE, w, aF)
	a = m.M
	if h == 0 {
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		x = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	x = h
	goto g
E:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto m
	}
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, N, aH)
	a = m.M
	if aI != 0 {
		goto F
	}
	b = 225
	c = v
	goto a
m:
	O = Fn366(m, w)
	a = m.M
	if O != 0 {
		x = O
		goto g
	}
	b = 225
	c = v
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
v:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		q = P
		goto b
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	q = R
	goto b
s:
	aP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, Z, A, aQ)
	a = m.M
	if n == 0 {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if ad < 1073741824 {
		B = n
		ag = ad
		goto u
	}
	i = n
	goto c
t:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto H
	}
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, ab, aN)
	a = m.M
	if aO == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	ac = Fn366(m, z)
	a = m.M
	if ac == 0 {
		b = e
		c = f
		goto a
	}
	i = ac
	goto c
G:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto I
	}
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, ae, aS)
	a = m.M
	if aT == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	af = Fn366(m, A)
	a = m.M
	if af == 0 {
		b = e
		c = f
		goto a
	}
	i = af
	goto c
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+88888, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	X = m.G1
	Fn363(m, X+64319, 910, X+1587)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+88888, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn363(m, K+64319, 911, K+1587)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn574(m, l3, x, b+56, b+72, l2, j, af+68419)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn574(m, l3, x, b+56, b+72, l2, j, aa+68419)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+88888, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	X = m.G1
	Fn363(m, X+64237, 954, X+1587)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+88888, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn363(m, K+64237, 955, K+1587)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn574(m, l3, x, b+56, b+72, l2, j, af+68419)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn574(m, l3, x, b+56, b+72, l2, j, aa+68419)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ab, b, ac, r, s, y, ad, ae, g, o, af, ag, ah, p, z int32
	var c, A, ai, t, aj, i, B, q, ak, al, am, C, D, E, F, an int32
	var ao, ap, u, aq, v, j, G, H, I, J, K, L, ar, w, as, k int32
	var N, O, at, au, av, P, d, aw, Q, ax, R, ay, az, h, S, T int32
	var U, V, aA, aB, l, W, X, Y, aC, e, f, Z, aa, n int32
	var aD int64
	_, _ = ah, am
	x = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	ac = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == x {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 34410
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 89434
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, q+88888, b)
	a = m.M
a:
	K = m.G1
	Fn762(m, K+34391, 270, K+2085)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
b:
	if f == 0 {
		n = e
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		n = e
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = e
	goto c
j:
	Fn748(m, X)
	a = m.M
	Y = m.G1
	Fn762(m, Y+34391, 271, Y+2085)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = 0
	f = aC
	goto b
d:
	X = 0
	goto j
e:
	L = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[10])))
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[12])))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ar, w, as)
	a = m.M
	if k == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		d = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	d = k
k:
	aw = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[13])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if R == 0 {
		goto s
	}
	ay = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	h = ay
t:
	if h == 0 {
		X = d
		goto j
	}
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
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aA = m.G12
	aB = m.G11
	if c == h {
		goto u
	}
	l = aA
v:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		e = l
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	e = l
	f = c
	goto b
f:
	H = m.G11
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		e = H
		f = c
		goto b
	}
	J = m.G11
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	e = J
	f = c
	goto b
n:
	if 1073741823 < v {
		goto o
	}
	G = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	if c != j {
		goto e
	}
	goto f
w:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto x
	}
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, F, ao)
	a = m.M
	if ap == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	u = Fn774(m, t)
	a = m.M
	if u == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aq
	j = u
	goto n
y:
	E = B + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	v = E
	j = i
	goto n
z:
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	A = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[11])))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ai, t, aj)
	a = m.M
	if i == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B < 1073741824 {
		goto y
	}
	if c == i {
		goto f
	}
	goto e
h:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	c = p
	goto g
i:
	ad = m.G1
	ae = Fn860(m, l3, l1+l2<<2, b+64, b+76, l2, r, ad+34410)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < 0 {
		goto z
	}
	if l2 != 0 {
		c = g
		goto g
	}
	if g != 0 {
		c = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 34410
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+88888, b+32)
	a = m.M
	goto a
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
o:
	if c != j {
		goto e
	}
	goto f
r:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto C
	}
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, O, au)
	a = m.M
	if av == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	P = Fn774(m, w)
	a = m.M
	if P == 0 {
		goto d
	}
	d = P
	goto k
s:
	az = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	h = az
	goto t
u:
	l = aB
	goto v
}
func Fn1112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, Z, b, aa, q, r, z, s, ab, ac, f, n, ad, ae, af, o int32
	var A, d, B, ag, t, ah, h, C, p, ai, aj, ak, D, E, F, al int32
	var am, an, G, e, H, ao, u, ap, i, I, J, aq, ar, as, K, g int32
	var v, at, au, L, av, aw, ax, N, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, O, c, P, Q, R, S, T, w, U, x, V, j, k, W int32
	var X, Y, l int32
	var aI int64
	_, _ = af, ak
	y = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	aa = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == y {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 52307
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, p+88888, b)
	a = m.M
a:
	Y = m.G1
	Fn956(m, Y+52289, 158, Y+1451)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		l = j
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto c
e:
	Fn926(m, w)
	a = m.M
	U = m.G1
	Fn956(m, U+52289, 159, U+1451)
	a = m.M
	x = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == x {
		l = x
		goto c
	}
	j = x
	k = V
	goto d
j:
	w = 0
	goto e
f:
	H = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	u = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, u, ap)
	a = m.M
	if i == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	g = i
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(v)+84))
	au = m.G34
	L = m.G11
	if v == au {
		c = L
		goto b
	}
	if at&100663296 != 0 {
		c = L
		goto b
	}
	av = m.G11
	aw = m.G34
	ax = m.Env.PyType_IsSubtype(m, v, aw)
	a = m.M
	if ax != 0 {
		c = av
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = m.G35
	az = m.G11
	if N == ay {
		c = az
		goto b
	}
	aA = m.G11
	aB = m.G35
	aC = m.Env.PyType_IsSubtype(m, N, aB)
	a = m.M
	if aC != 0 {
		c = aA
		goto b
	}
	aD = m.G11
	aE = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	if aE != 0 {
		c = aD
		goto b
	}
	aF = m.G12
	aG = m.G11
	aH = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	if aH != 0 {
		goto q
	}
	O = aF
r:
	c = O
b:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		j = c
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	j = c
	k = d
	goto d
s:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto t
	}
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, F, am)
	a = m.M
	if an == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	G = Fn959(m, t)
	a = m.M
	if G == 0 {
		goto j
	}
	e = G
	goto f
u:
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
g:
	B = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ag, t, ah)
	a = m.M
	if h == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	e = h
	goto f
h:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto g
i:
	s = 0
	ab = m.G1
	ac = Fn1094(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, ab+52307, s)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac < s {
		goto u
	}
	if l2 != 0 {
		d = f
		goto g
	}
	if f != 0 {
		d = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 52307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+88888, b+32)
	a = m.M
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
p:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto x
	}
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, J, ar)
	a = m.M
	if as == 0 {
		w = e
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	K = Fn959(m, u)
	a = m.M
	if K == 0 {
		w = e
		goto e
	}
	g = K
	goto k
q:
	O = aG
	goto r
}
func Fn1158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, y, ab, j, z, p, A, q, B, r, ac, ad, s, C, t int32
	var D, k, ae, af, ag, u, ah, ai, E, v, w, F, aj, G, H, x int32
	var c, d, ak, al, am, an, I, ao, J, e, f, ap, K, aq, ar, L int32
	var N, O, P, Q, g, R, S, T, U, h, l, as, at, au, n, V int32
	var W, o, X, Y, Z, i int32
	var av int64
	_, _ = ag, au
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+88888, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Z = m.G1
	Fn956(m, Z+63868, 430, Z+1451)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+88888, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[20])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	if K == 0 {
		goto q
	}
	aq = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, f, J, e)
	a = m.M
	L = aq
r:
	if -1 < L {
		goto s
	}
	N = m.G1
	Fn956(m, N+63868, 431, N+1451)
	a = m.M
	g = 0
i:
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
	if e == 0 {
		i = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		i = g
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto t
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
u:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto u
	}
	x = G
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = x
	d = b + 72 + x<<2
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == 0 {
		h = c
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if al != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	u = 0
	ah = m.G1
	ai = Fn1094(m, l3, z, b+56, u, b+72, l2, j, ah+68419, u)
	a = m.M
	if ai < u {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ac = m.G1
	ad = Fn1094(m, l3, z, b+56, r, b+72, l2, j, ac+68419, r)
	a = m.M
	if ad < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if am == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if an == 0 {
		goto p
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto v
	}
	goto e
q:
	ar = m.Env.PyObject_SetAttr(m, f, J, e)
	a = m.M
	L = ar
	goto r
s:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		g = O
		goto i
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	g = Q
	goto i
}
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, Z, b, aa, x, y, A, ab, ac, g, r, ad, ae, af, s, B int32
	var k, C, t, D, ag, E, F, l, ah, u, ai, aj, ak, G, H, al int32
	var I, J, K, L, N, O, c, P, v, d, Q, am, an, ao, R, ap int32
	var aq, ar, n, as, at, au, av, e, o, p, S, T, i, j, U, f int32
	var h, V, W, w, X, Y, q int32
	var aw int64
	_, _, _ = af, ah, ak
	z = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aa = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == z {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 24909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, u+88888, b)
	a = m.M
a:
	O = m.G1
	Fn1227(m, O+24886, 550, O+1069)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
c:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = f
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		q = f
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = f
	goto d
b:
	U = m.G1
	Fn1227(m, U+24886, j, U+1069)
	a = m.M
	f = 0
	h = i
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
o:
	v = 551
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		i = c
		j = v
		goto b
	}
	Q = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[24])))
	an = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[25])))
	ao = m.Env.PyDict_SetItem(m, d, am, an)
	a = m.M
	if ao < 0 {
		goto e
	}
	R = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[27])))
	ar = m.Env.PyDict_SetItem(m, d, ap, aq)
	a = m.M
	if ar < 0 {
		goto e
	}
	n = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	e = Fn1222(m, n+616588, as, c, at, au, av)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		f = e
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = c
	goto c
l:
	al = *(*int32)(unsafe.Add(a, uint32(t)+152))
	I = m.T0[al].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if I != 0 {
		c = I
		goto k
	}
	J = 550
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		i = K
		j = J
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	i = N
	j = J
	goto b
p:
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
g:
	C = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[23])))
	if D < 1 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ag != 12 {
		goto l
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23]))) = F
	l = *(*int32)(unsafe.Add(a, uint32(E+762676+F<<2)+2236))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	ah = m.Env.PyObject_Init(m, l, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
	goto k
h:
	if l2 != 1 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	k = s
	goto g
i:
	ab = m.G1
	ac = Fn1354(m, l3, l1+l2<<2, b+64, b+76, l2, x, ab+24909)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac < 0 {
		goto p
	}
	if l2 != 0 {
		k = g
		goto g
	}
	if g != 0 {
		k = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 24909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, r+88888, b+32)
	a = m.M
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = A + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto i
e:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		i = c
		j = v
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		i = c
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	j = v
	goto b
}
func Fn1443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, Z, b, aa, x, y, A, ab, ac, g, r, ad, ae, af, s, B int32
	var k, C, t, D, ag, E, F, l, ah, u, ai, aj, ak, G, H, al int32
	var I, J, K, L, N, O, c, P, v, d, Q, am, an, ao, R, ap int32
	var aq, ar, n, as, at, au, av, e, o, p, S, T, i, j, U, f int32
	var h, V, W, w, X, Y, q int32
	var aw int64
	_, _, _ = af, ah, ak
	z = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aa = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == z {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 23492
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, u+88888, b)
	a = m.M
a:
	O = m.G1
	Fn1227(m, O+23469, 559, O+1069)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
c:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = f
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		q = f
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = f
	goto d
b:
	U = m.G1
	Fn1227(m, U+23469, j, U+1069)
	a = m.M
	f = 0
	h = i
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
o:
	v = 560
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		i = c
		j = v
		goto b
	}
	Q = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[24])))
	an = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[25])))
	ao = m.Env.PyDict_SetItem(m, d, am, an)
	a = m.M
	if ao < 0 {
		goto e
	}
	R = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[34])))
	ar = m.Env.PyDict_SetItem(m, d, ap, aq)
	a = m.M
	if ar < 0 {
		goto e
	}
	n = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	e = Fn1222(m, n+616616, as, c, at, au, av)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		f = e
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = c
	goto c
l:
	al = *(*int32)(unsafe.Add(a, uint32(t)+152))
	I = m.T0[al].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if I != 0 {
		c = I
		goto k
	}
	J = 559
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		i = K
		j = J
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	i = N
	j = J
	goto b
p:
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
g:
	C = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[32])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[33])))
	if D < 1 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ag != 12 {
		goto l
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[33]))) = F
	l = *(*int32)(unsafe.Add(a, uint32(E+762676+F<<2)+2272))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	ah = m.Env.PyObject_Init(m, l, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
	goto k
h:
	if l2 != 1 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	k = s
	goto g
i:
	ab = m.G1
	ac = Fn1354(m, l3, l1+l2<<2, b+64, b+76, l2, x, ab+23492)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac < 0 {
		goto p
	}
	if l2 != 0 {
		k = g
		goto g
	}
	if g != 0 {
		k = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 23492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, r+88888, b+32)
	a = m.M
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = A + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto i
e:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		i = c
		j = v
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		i = c
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	j = v
	goto b
}
func Fn2043(m *base.Module) int32 {
	a := m.M
	var J, b, s, c, f, K, L, N, O, P, Q, t, g, R, S, T int32
	var U, V, W, u, d, X, Y, Z, aa, ab, ac, ad, ae, v, i, af int32
	var ag, ah, ai, aj, w, j, ak, al, am, an, ao, x, k, ap, aq, ar int32
	var as, at, y, h, au, av, aw, ax, ay, az, z, e, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, A, l, aJ, aK, aL, aM, aN, B, n, aO, aP int32
	var aQ, aR, aS, C, o, aT, aU, aV, aW, aX, D, E, F, q, G, r int32
	var H, I, p int32
	var aY int64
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
	f = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	t = Fn2055(m, b+44, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	u = Fn2055(m, b+40, b+48, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48]))) = u
	if u == 0 {
		goto a
	}
	d = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	aY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aY
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	v = Fn2055(m, b+36, b+48, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	w = Fn2055(m, b+32, b+48, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	x = Fn2055(m, b+28, b+48, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	y = Fn2055(m, b+24, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	z = Fn2055(m, b+20, b+48, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	A = Fn2055(m, b+16, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	B = Fn2055(m, b+12, b+48, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78]))) = B
	if B == 0 {
		goto a
	}
	n = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	C = Fn2055(m, b+8, b+48, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	D = Fn2055(m, b+4, b+48, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83]))) = D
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
func Fn2336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G27
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G27
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G26
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G26
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G26
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+89279, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G43
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+89279, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G27
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G26
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn2346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto g
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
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
f:
	U = m.G1
	Fn2215(m, U+43453, 308, U+741)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+88888, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2215(m, K+43453, 317, K+741)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto t
	}
	v = E
s:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2322(m, l3, x, b+56, b+72, l2, j, ac+43508)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2322(m, l3, x, b+56, b+72, l2, j, X+43508)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
v:
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto g
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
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
f:
	U = m.G1
	Fn2215(m, U+43371, 598, U+741)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+88888, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2215(m, K+43371, 603, K+741)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto t
	}
	v = E
s:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2322(m, l3, x, b+56, b+72, l2, j, ac+43508)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2322(m, l3, x, b+56, b+72, l2, j, X+43508)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
v:
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ac, b, z, r, s, A, t, B, u, C, ad, ae, D, af, E int32
	var ag, F, f, ah, v, ai, g, G, w, x, H, y, I, aj, J, ak int32
	var K, c, al, L, N, am, an, ao, d, ap, aq, h, i, O, P, j int32
	var Q, R, k, S, T, U, l, ar, as, at, n, V, W, o, X, Y int32
	var p, Z, aa, ab, e int32
	var au, av int64
	_, _, _ = al, ao, at
	q = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 38141
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 18628
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	L = c + 4318
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto s
	}
	N = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+88888, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn2215(m, ab+38082, 1178, ab+741)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 38141
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+88888, b+32)
	a = m.M
	goto d
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn2452(m, l0, ap, aq, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		e = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	ad = m.G1
	ae = Fn2322(m, l3, l1+l2<<2, b+64, b+80, l2, r, ad+38141)
	a = m.M
	if ae < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		f = D
		goto v
	}
	af = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < E {
		goto w
	}
	ag = m.G12
	*(*int32)(unsafe.Add(a, uint32(ag))) = E + 1
w:
	F = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	f = F
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ah == 0 {
		U = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if ai == 0 {
		U = v
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	aj = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < J {
		goto C
	}
	ak = m.G12
	*(*int32)(unsafe.Add(a, uint32(ak))) = J + 1
C:
	K = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	d = K
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	w = g
	goto n
q:
	L = c + 5029
	goto r
s:
	N = 2
	goto t
}
func Fn2597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aa, b, ab, q, r, w, ac, ad, d, l, ae, af, ag, n, x int32
	var g, y, ah, s, ai, h, z, o, aj, ak, al, A, B, C, am, an int32
	var ao, D, c, ap, E, aq, F, ar, as, e, at, au, t, u, G, H int32
	var I, J, f, i, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var j, p, X, Y, Z, k int32
	var av int64
	_, _ = ag, al
	v = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	ab = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == v {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 8731
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+88888, b)
	a = m.M
a:
	Z = m.G1
	Fn2503(m, Z+8673, 295, Z+2152)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		k = j
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		k = j
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = j
	goto c
b:
	W = m.G1
	Fn2503(m, W+8673, 296, W+2152)
	a = m.M
	j = 0
	goto i
d:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[92])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if F == 0 {
		goto o
	}
	ar = m.T0[F].(func(*base.Module, int32, int32) int32)(m, g, E)
	a = m.M
	e = ar
p:
	if e == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G28
	if at == au {
		goto r
	}
	f = 0
	i = c
	K = b + 60
	L = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn2517(m, i, K, L)
	a = m.M
	if f == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if N == 0 {
		goto b
	}
	j = N
	goto i
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto u
	}
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, C, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn2522(m, s)
	a = m.M
	if D == 0 {
		goto b
	}
	c = D
	goto d
v:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	y = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[91])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ah, s, ai)
	a = m.M
	if h == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	c = h
	goto d
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	g = n
	goto f
h:
	ac = m.G1
	ad = Fn2558(m, l3, l1+l2<<2, b+56, b+52, l2, q, ac+8731)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad < 0 {
		goto v
	}
	if l2 != 0 {
		g = d
		goto f
	}
	if d != 0 {
		g = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 8731
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+88888, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	as = m.Env.PyObject_GetAttr(m, g, E)
	a = m.M
	e = as
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = u
	i = t
	K = b + 56
	L = 2
	goto s
}
func Fn2713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ac, b, z, r, s, A, t, B, u, C, ad, ae, D, af, E int32
	var ag, F, f, ah, v, ai, g, G, w, x, H, y, I, aj, J, ak int32
	var K, c, al, L, N, am, an, ao, d, ap, aq, h, i, O, P, j int32
	var Q, R, k, S, T, U, l, ar, as, at, n, V, W, o, X, Y int32
	var p, Z, aa, ab, e int32
	var au, av int64
	_, _, _ = al, ao, at
	q = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 53555
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 18628
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	L = c + 4318
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto s
	}
	N = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+88888, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn2629(m, ab+53548, 112, ab+2013)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 53555
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+88888, b+32)
	a = m.M
	goto d
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn2714(m, ap, aq, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		e = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	ad = m.G1
	ae = Fn2685(m, l3, l1+l2<<2, b+64, b+80, l2, r, ad+53555)
	a = m.M
	if ae < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		f = D
		goto v
	}
	af = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < E {
		goto w
	}
	ag = m.G12
	*(*int32)(unsafe.Add(a, uint32(ag))) = E + 1
w:
	F = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	f = F
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ah == 0 {
		U = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if ai == 0 {
		U = v
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	aj = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < J {
		goto C
	}
	ak = m.G12
	*(*int32)(unsafe.Add(a, uint32(ak))) = J + 1
C:
	K = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	d = K
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	w = g
	goto n
q:
	L = c + 5029
	goto r
s:
	N = 2
	goto t
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, aj, v, w, c, e, j, x, y, k, ak, al, z, A, B int32
	var l, n, o, C, D, p, E, q, am, F, G, an, ao, r, H, s int32
	var I, J, ap, aq, K, L, N, O, P, Q, R, S, T, t, U, f int32
	var ar, as, at, V, au, av, aw, ax, d, u, W, X, Y, g, Z, aa int32
	var ab, ac, h, ay, az, aA, i, ad, ae, af, ag, ah int32
	var aB int64
	_, _ = at, aA
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aj = m.G1
	v = 1
	if v < l2 {
		goto k
	}
	w = v
l:
	c = m.Env.PyTuple_FromArray(m, l1+4, w+-1)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	if l3 == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto b
	}
	if e == 0 {
		goto g
	}
	if l2 == 0 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
m:
	y = 1
	if l2 < y {
		goto o
	}
	k = y
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+87)))
	if al&4 == 0 {
		goto q
	}
	z = 2
	A = l1 + l2<<(uint(z)%32)
	B = k << (uint(z) % 32)
	l = b + 72 + B
	n = 0
r:
	o = n << 2
	C = *(*int32)(unsafe.Add(a, uint32(l3+16+o)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if D == 0 {
		goto s
	}
	p = l + 4
	E = D
	q = b + 64 + B
t:
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if am == C {
		goto u
	}
	F = 4
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if G != 0 {
		p = p + F
		E = G
		q = q + F
		goto t
	}
s:
	an = m.G1
	ao = Fn2841(m, C, b+72, l, b+68, an+56880)
	a = m.M
	switch ao + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto v
	}
h:
	J = n + 1
	if J != e {
		n = J
		goto r
	}
w:
	if 0 < l2 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = (1 - l2) & 7
	if L == 0 {
		R = l2
		goto x
	}
	N = L
	O = l2
y:
	if K == 0 {
		goto i
	}
	P = O + 1
	Q = N + -1
	if Q != 0 {
		N = Q
		O = P
		goto y
	}
	R = P
x:
	if uint32(l2+6) < 7 {
		goto c
	}
	S = R + -1
z:
	if K == 0 {
		goto i
	}
	T = S + 8
	if T != 0 {
		S = T
		goto z
	}
c:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aw = m.G59
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	d = Fn2741(m, ax, b+76, -2147483647)
	a = m.M
	if d == V {
		goto d
	}
	u = 0
	Fn2788(m, d, u, u, u)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	Y = m.G1
	Fn2755(m, Y+56860, 930, Y+1948)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	m.G0 = b + 80
	return 0
k:
	w = l2
	goto l
a:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ah = m.G1
	Fn2755(m, ah+56860, 928, ah+1948)
	a = m.M
	goto f
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 56880
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 89434
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, h+88888, b+32)
	a = m.M
	goto b
g:
	if l2 < 1 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	goto c
o:
	k = l2
	goto p
q:
	ap = m.G1
	aq = Fn2842(m, l3, b+72, b+64, k, e, ap+56880, 1)
	a = m.M
	if aq < 0 {
		goto b
	}
	goto w
v:
	s = *(*int32)(unsafe.Add(a, uint32(A+o)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	goto h
u:
	r = *(*int32)(unsafe.Add(a, uint32(A+o)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 56880
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 89434
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, f+88888, b)
	a = m.M
	goto a
}
func Fn3162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aj, b, ak, p, q, A, al, am, e, r, B, s, C, f, an int32
	var D, E, ao, ap, aq, F, G, t, H, u, n, h, I, J, ar, v int32
	var as, i, K, L, at, au, av, N, d, aw, ax, w, x, O, P, Q int32
	var R, g, j, S, T, c, U, V, W, X, Y, Z, ay, az, aa, ab int32
	var y, ac, ad, ae, af, k, o, ag, ah, ai, l int32
	var aA int64
	_ = aq
	z = 0
	aj = m.G0
	b = aj - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	ak = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	if l3 == z {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p <= -1 {
		goto a
	}
	if p == 0 {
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3245
	an = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if -1 < l2 {
		goto p
	}
	D = f + 5029
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if -1 < l2 {
		goto r
	}
	E = f + 18628
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, f+88888, b)
	a = m.M
a:
	ai = m.G1
	Fn3115(m, ai+3237, 47, ai+926)
	a = m.M
	l = 0
b:
	m.G0 = b + 32
	return l
j:
	J = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	v = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	as = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ar, v, as)
	a = m.M
	if i == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	d = i
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G28
	if aw == ax {
		goto u
	}
	g = 0
	j = d
	S = b + 28
	T = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn3113(m, j, S, T)
	a = m.M
	if g == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if c == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
w:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, az, b+24, int32(-2147483647), Z)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto f
	}
	y = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ad = y
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac
x:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if aa != 0 {
		k = aa
		goto y
	}
e:
	af = m.G1
	Fn3115(m, af+3237, 58, af+926)
	a = m.M
	k = 0
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		l = k
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		l = k
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		l = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = k
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	I = h
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
	h = n
	goto c
z:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= H {
		h = t
		goto c
	}
	u = H
	n = t
	goto g
A:
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	switch l2 {
	case 0:
		goto B
	case 1:
		goto z
	default:
		goto o
	}
i:
	al = m.G1
	am = Fn3155(m, l3, l1+l2<<2, b+24, b+20, l2, p, al+3245)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if am < 0 {
		goto A
	}
	if e != 0 {
		I = e
		goto j
	}
	r = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if B < 1073741824 {
		u = B
		n = r
		goto g
	}
	h = r
	goto c
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	goto i
B:
	s = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if C < 1073741824 {
		u = C
		n = s
		goto g
	}
	h = s
	goto c
p:
	D = f + 4318
	goto q
r:
	E = f + 89434
	goto s
t:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto D
	}
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, L, au)
	a = m.M
	if av == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	N = Fn3117(m, v)
	a = m.M
	if N == 0 {
		goto e
	}
	d = N
	goto k
u:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
F:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	g = x
	j = w
	S = b + 24
	T = 2
	goto v
}
func Fn3640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G27
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G27
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G26
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G26
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G26
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+89279, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G43
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+89279, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G27
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G26
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn3709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, ae, b, B, C, t, u, D, v, E, w, F, af, G, ag, H int32
	var f, I, g, ah, x, ai, h, J, y, z, K, A, L, i, N, c int32
	var aj, O, P, ak, al, am, d, an, ao, j, k, Q, R, l, S, T int32
	var n, U, V, W, o, ap, aq, ar, p, X, Y, q, Z, aa, r, ab int32
	var ac, ad, e int32
	var as, at int64
	_, _, _ = aj, am, ar
	s = 0
	ae = m.G0
	b = ae - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == s {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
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
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 41250
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 18628
	aj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	O = c + 4318
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l2 < 2 {
		goto s
	}
	P = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, c+88888, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ad = m.G1
	Fn3477(m, ad+41243, 883, ad+1979)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 41250
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 18628
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+88888, b+32)
	a = m.M
	goto d
a:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j = Fn3710(m, an, ao, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		e = j
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		e = j
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = j
	goto c
i:
	switch l2 + -2 {
	case 0:
		y = s
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	af = m.G1
	G = 0
	ag = Fn3620(m, l3, l1+l2<<2, b+64, b+80, l2, t, af+41250, G)
	a = m.M
	if ag < G {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		g = H
		goto v
	}
	f = *(*int32)(unsafe.Add(a, uint32(C)+8))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	g = f
v:
	if 1 < uint32(l2) {
		d = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ah == 0 {
		W = l2
		goto m
	}
	x = l2 + 1
	if x == 2 {
		d = g
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+x<<2)))
	if ai == 0 {
		W = x
		goto m
	}
	d = g
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto j
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto k
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	if y != 0 {
		d = y
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(C)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	d = i
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	y = h
	goto n
q:
	O = c + 5029
	goto r
s:
	P = 2
	goto t
}
func Fn4009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G27
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G27
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G26
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G26
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G26
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+89279, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G43
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+89279, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G27
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G26
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn4025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, w, ac, x, q, r, y, s, z, ad, ae, A, g, B, t int32
	var af, h, ag, ah, ai, i, C, D, j, E, u, v, F, k, G, c int32
	var aj, H, ak, al, l, I, J, K, L, N, O, P, d, am, Q, R int32
	var S, an, ao, ap, n, T, U, V, W, e, o, X, Y, p, Z, aa int32
	var f int32
	var aq int64
	_, _, _ = ai, am, ap
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	aq = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 45030
	am = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto p
	}
	Q = d + 4318
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 1 {
		goto r
	}
	R = 2
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l2 < 1 {
		goto t
	}
	S = d + 18628
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, d+88888, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	V = m.G1
	Fn3895(m, V+45016, 512, V+820)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		f = e
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		f = e
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = e
	goto b
v:
	W = m.G1
	Fn3895(m, W+45016, 514, W+820)
	a = m.M
	e = 0
	goto f
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if l == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		e = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	e = P
	goto f
h:
	switch l2 + -1 {
	case 0:
		u = 0
		goto m
	case 1:
		goto x
	default:
		goto o
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	ad = m.G1
	ae = Fn3974(m, l3, l1+l2<<2, b+56, b+72, l2, q, ad+45030)
	a = m.M
	if ae < 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A != 0 {
		t = A
		goto y
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	t = g
y:
	if l2 != 0 {
		c = t
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af != 0 {
		c = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 45030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 89434
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+88888, b+32)
	a = m.M
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto i
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	if u != 0 {
		c = u
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto c
x:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = j
	goto m
p:
	Q = d + 5029
	goto q
r:
	R = 1
	goto s
t:
	S = d + 89434
	goto u
}
func Fn4609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, y, Y, i, z, r, A, s, B, Z, aa, t, C, u, D int32
	var j, ab, ac, ad, ae, af, E, v, w, F, ag, G, H, x, e, f int32
	var ah, ai, aj, ak, I, c, al, am, J, k, an, ao, ap, g, K, L int32
	var N, d, l, O, P, Q, R, h, n, aq, ar, as, o, S, T, p int32
	var U, V, W, q int32
	var at int64
	_, _ = ad, as
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	at = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	if l3 == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto j
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto k
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, j+88888, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	W = m.G1
	Fn4549(m, W+5264, 58, W+1018)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+88888, b+32)
	a = m.M
	goto b
p:
	h = e + 2
	goto a
q:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = m.G27
	if al != am {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		d = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	d = c
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		q = d
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		q = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = d
	goto h
l:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto s
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
t:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if ag == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto t
	}
	x = G
s:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 72 + x<<2
u:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if ah == 0 {
		h = e
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ai != 0 {
		goto v
	}
	h = e + 1
	goto a
m:
	ae = m.G1
	af = Fn4594(m, l3, z, b+56, b+72, l2, i, ae+5591)
	a = m.M
	if af < 0 {
		goto b
	}
	goto l
j:
	if l2 != 2 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	Z = m.G1
	aa = Fn4594(m, l3, z, b+56, b+72, l2, i, Z+5591)
	a = m.M
	if aa < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto k
v:
	aj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aj == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ak == 0 {
		goto q
	}
	I = e + 4
	if I != 2 {
		e = I
		f = f + 16
		goto u
	}
	goto d
r:
	k = Fn4610(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	if k == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ao = m.G27
	if an == ao {
		d = k
		goto e
	}
	ap = Fn4611(m, b+56)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if -1 < ap {
		d = g
		goto e
	}
	if g == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	N = m.G1
	Fn4549(m, N+5264, 59, N+1018)
	a = m.M
	d = 0
	goto e
}
func Fn4817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, y, ab, j, z, p, A, q, B, r, ac, ad, s, C, t int32
	var D, k, ae, af, ag, u, ah, ai, E, v, w, F, aj, G, H, x int32
	var c, d, ak, al, am, an, I, ao, J, e, f, ap, K, aq, ar, L int32
	var N, O, P, Q, g, R, S, T, U, h, l, as, at, au, n, V int32
	var W, o, X, Y, Z, i int32
	var av int64
	_, _ = ag, au
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+88888, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Z = m.G1
	Fn4649(m, Z+63764, 235, Z+1526)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+88888, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[110])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	if K == 0 {
		goto q
	}
	aq = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, f, J, e)
	a = m.M
	L = aq
r:
	if -1 < L {
		goto s
	}
	N = m.G1
	Fn4649(m, N+63764, 236, N+1526)
	a = m.M
	g = 0
i:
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
	if e == 0 {
		i = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		i = g
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto t
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
u:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto u
	}
	x = G
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = x
	d = b + 72 + x<<2
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == 0 {
		h = c
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if al != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	u = 0
	ah = m.G1
	ai = Fn4767(m, l3, z, b+56, u, b+72, l2, j, ah+68419, u)
	a = m.M
	if ai < u {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ac = m.G1
	ad = Fn4767(m, l3, z, b+56, r, b+72, l2, j, ac+68419, r)
	a = m.M
	if ad < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if am == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if an == 0 {
		goto p
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto v
	}
	goto e
q:
	ar = m.Env.PyObject_SetAttr(m, f, J, e)
	a = m.M
	L = ar
	goto r
s:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		g = O
		goto i
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	g = Q
	goto i
}
func Fn4861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, ad, b, ae, p, q, v, r, af, ag, f, h, ah, ai, aj, i int32
	var w, c, ak, x, al, y, am, j, an, ao, ap, z, A, aq, d, B int32
	var C, D, ar, as, k, E, s, F, G, H, I, J, at, K, au, L int32
	var av, aw, e, N, O, P, ax, ay, l, Q, t, R, S, T, U, V int32
	var W, X, Y, n, Z, g, aa, ab, ac, o int32
	var az int64
	_, _ = aj, ap
	u = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	ae = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == u {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 28800
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+88888, b)
	a = m.M
a:
	ac = m.G1
	Fn4649(m, ac+28765, 368, ac+1526)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
i:
	B = 369
	if d == 0 {
		n = B
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
o:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	k = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483647), D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto e
	}
	s = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		G = s
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto e
	}
	G = F
p:
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if k == 0 {
		n = B
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	at = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[114])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if L == 0 {
		goto q
	}
	av = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	e = av
r:
	N = 370
	if e == 0 {
		n = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
s:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	l = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto f
	}
	t = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		S = t
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto f
	}
	S = R
t:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if l == 0 {
		n = N
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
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
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		o = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = g
	goto d
u:
	aq = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	d = aq
	goto i
v:
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	ak = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[112])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if y == 0 {
		goto u
	}
	am = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	d = am
	goto i
g:
	if l2 != 1 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	c = i
	goto c
h:
	r = 0
	af = m.G1
	ag = Fn4767(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, af+28800, r)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < r {
		goto v
	}
	if l2 != 0 {
		c = f
		goto c
	}
	if f != 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 28800
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 89434
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, h+88888, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto h
b:
	Z = m.G1
	Fn4649(m, Z+28765, n, Z+1526)
	a = m.M
	g = 0
	goto l
q:
	aw = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	e = aw
	goto r
}
func Fn4867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ac, b, ad, q, r, x, s, ae, af, d, l, ag, ah, ai, n int32
	var y, g, z, aj, t, ak, h, A, o, al, am, an, B, C, D, ao int32
	var ap, aq, E, c, ar, F, as, G, at, au, e, av, aw, u, v, H int32
	var I, J, K, f, i, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, j, p, Z, aa, ab, k int32
	var ax int64
	_, _ = ai, an
	w = 0
	ac = m.G0
	b = ac - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ad = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == w {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+88888, b)
	a = m.M
a:
	ab = m.G1
	Fn4649(m, ab+72163, 425, ab+1526)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		k = j
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		k = j
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = j
	goto c
b:
	Y = m.G1
	Fn4649(m, Y+72163, 426, Y+1526)
	a = m.M
	j = 0
	goto i
d:
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[114])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if G == 0 {
		goto o
	}
	at = m.T0[G].(func(*base.Module, int32, int32) int32)(m, g, F)
	a = m.M
	e = at
p:
	if e == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G28
	if av == aw {
		goto r
	}
	f = 0
	i = c
	L = b + 60
	N = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	O = 0
	P = Fn4644(m, i, L, N, O)
	a = m.M
	if f == O {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if P == 0 {
		goto b
	}
	j = P
	goto i
t:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, D, ap)
	a = m.M
	if aq == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn4652(m, t)
	a = m.M
	if E == 0 {
		goto b
	}
	c = E
	goto d
v:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	z = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aj, t, ak)
	a = m.M
	if h == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	c = h
	goto d
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	g = n
	goto f
h:
	s = 0
	ae = m.G1
	af = Fn4767(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ae+72712, s)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af < s {
		goto v
	}
	if l2 != 0 {
		g = d
		goto f
	}
	if d != 0 {
		g = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 72712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+88888, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	au = m.Env.PyObject_GetAttr(m, g, F)
	a = m.M
	e = au
	goto p
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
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
	f = v
	i = u
	L = b + 56
	N = 2
	goto s
}
func Fn5119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+88888, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	X = m.G1
	Fn5010(m, X+65738, 68, X+1176)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+88888, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[119])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn5010(m, K+65738, 69, K+1176)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn5114(m, l3, x, b+56, b+72, l2, j, af+68419)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn5114(m, l3, x, b+56, b+72, l2, j, aa+68419)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn5144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ad, b, ae, r, s, x, af, ag, e, l, ah, ai, aj, n, y int32
	var h, z, ak, t, al, i, A, o, am, an, ao, B, C, D, ap, aq int32
	var ar, E, c, as, at, u, v, F, G, H, I, f, j, J, K, L int32
	var d, N, O, P, Q, au, R, av, S, aw, ax, T, p, U, V, W int32
	var X, Y, Z, g, q, aa, ab, ac, k int32
	var ay int64
	_, _ = aj, ao
	w = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ae = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == w {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 34870
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+88888, b)
	a = m.M
a:
	ac = m.G1
	Fn5010(m, ac+34771, 164, ac+1176)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = g
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		k = g
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = g
	goto c
b:
	Z = m.G1
	Fn5010(m, Z+34771, 165, Z+1176)
	a = m.M
	g = 0
	goto d
e:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = m.G28
	if as == at {
		goto o
	}
	f = 0
	j = c
	J = b + 60
	K = -2147483648
p:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = Fn5017(m, j, J, K)
	a = m.M
	if f == L {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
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
	if d == 0 {
		goto b
	}
	au = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[123])))
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = *(*int32)(unsafe.Add(a, uint32(av)+76))
	if S == 0 {
		goto q
	}
	aw = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, h, R, d)
	a = m.M
	T = aw
r:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if T < 0 {
		goto s
	}
	if 1073741823 < p {
		goto k
	}
	U = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto d
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
	goto d
t:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, D, aq)
	a = m.M
	if ar == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn5021(m, t)
	a = m.M
	if E == 0 {
		goto b
	}
	c = E
	goto e
v:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ak, t, al)
	a = m.M
	if i == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	h = n
	goto g
i:
	af = m.G1
	ag = Fn5114(m, l3, l1+l2<<2, b+56, b+52, l2, r, af+34870)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < 0 {
		goto v
	}
	if l2 != 0 {
		h = e
		goto g
	}
	if e != 0 {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 34870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+88888, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
o:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
y:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
z:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = v
	j = u
	J = b + 56
	K = 1
	goto p
q:
	ax = m.Env.PyObject_SetAttr(m, h, R, d)
	a = m.M
	T = ax
	goto r
s:
	if 1073741823 < p {
		goto b
	}
	Y = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn5694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G27
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G27
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G26
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G26
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G26
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+89279, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G43
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+89279, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G27
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G26
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn6041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, e, j, k, l, n, c, o, f, d, g, p, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		j = m.G5
		if l2 == j {
			d = *(*int32)(unsafe.Add(a, uint32(e)+8))
			g = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < g {
				b = d
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
				p = *(*int32)(unsafe.Add(a, uint32(e)+8))
				b = p
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G13
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+48817)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				f = m.G1
				Fn6017(m)
				a = m.M
				Fn5875(m, f+33893, 179, f+1686)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5886(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn6051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ac, b, ad, t, u, A, ae, af, e, n, ag, ah, ai, o, B int32
	var d, C, p, D, aj, E, F, f, ak, q, al, am, an, G, H, ao int32
	var I, J, K, L, N, g, O, ap, j, aq, ar, as, at, au, c, P int32
	var Q, av, aw, R, k, S, v, T, U, V, W, ax, r, w, X, s int32
	var Y, x, Z, h, i, aa, ab, l int32
	var ay, y int64
	_, _, _ = ai, ak, an
	z = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ad = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == z {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 16824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 89434
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, q+88888, b)
	a = m.M
a:
	N = m.G1
	Fn5875(m, N+16798, 229, N+1686)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		l = i
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = i
	goto c
d:
	Fn5847(m, s)
	a = m.M
	Y = m.G1
	Fn5875(m, Y+16798, 230, Y+1686)
	a = m.M
	x = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == x {
		l = x
		goto c
	}
	h = Z
	i = x
	goto b
i:
	if 1073741823 < w {
		h = d
		i = r
		goto b
	}
	X = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		h = d
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = d
	i = r
	goto b
o:
	W = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if W == 0 {
		s = c
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	r = W
	w = ax
	goto i
p:
	V = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	r = c
	w = V
	goto i
e:
	S = m.G1
	Fn5875(m, S+20825, 230, S+1686)
	a = m.M
	v = 0
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		s = v
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		s = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = v
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
q:
	ap = m.G2
	j = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	c = Fn6014(m, aq, ap+3175, ar, g, as, at, au)
	a = m.M
	if c == 0 {
		k = g
		goto e
	}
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
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G21
	if av != aw {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R <= 1073741823 {
		goto p
	}
	h = d
	i = c
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+152))
	I = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if I != 0 {
		g = I
		goto j
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		k = J
		goto e
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	k = L
	goto e
r:
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	C = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[125])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	if D < 1 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aj != 28 {
		goto l
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[126]))) = F
	f = *(*int32)(unsafe.Add(a, uint32(E+803732+F<<2)+1252))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	ak = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
	goto j
g:
	if l2 != 1 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto f
h:
	ae = m.G1
	af = Fn6007(m, l3, l1+l2<<2, b+64, b+76, l2, t, ae+16824)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < 0 {
		goto r
	}
	if l2 != 0 {
		d = e
		goto f
	}
	if e != 0 {
		d = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 16824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 89434
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+88888, b+32)
	a = m.M
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto h
}
func Fn6479(m *base.Module, l0 int32) {
	a := m.M
	var ai, aj, ak, al, am, an, ao, b, v, w, c, x, y, d, z, A int32
	var e, B, C, f, D, E, g, F, G, h, H, I, i, J, K, j int32
	var L, N, k, O, P, l, Q, R, n, S, T, o, U, V, p, W int32
	var X, q, Y, Z, r, aa, ab, s, ac, ad, t, ae, af, ap, ag, u int32
	var aq, ah, ar int32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+196))
	if aj == 0 {
		goto a
	}
	ak = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ak != 0 {
		goto a
	}
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != al+3436 {
		goto a
	}
	ao = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ao != 0 {
		goto t
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	ap = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[132])))
	if 7 < u {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if aq != 84 {
		goto u
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[132]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ah+806180+u<<2+3116))) = l0
	return
t:
	return
u:
	ar = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto t
}
func Fn6557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G27
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G27
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G26
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G26
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G26
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+89279, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G43
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+89279, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G27
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G26
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn6625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, y, ab, j, z, p, A, q, B, r, ac, ad, s, C, t int32
	var D, k, ae, af, ag, u, ah, ai, E, v, w, F, aj, G, H, x int32
	var c, d, ak, al, am, an, I, ao, J, e, f, ap, K, aq, ar, L int32
	var N, O, P, Q, g, R, S, T, U, h, l, as, at, au, n, V int32
	var W, o, X, Y, Z, i int32
	var av int64
	_, _ = ag, au
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+88888, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Z = m.G1
	Fn6328(m, Z+65302, 559, Z+2057)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+88888, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[135])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	if K == 0 {
		goto q
	}
	aq = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, f, J, e)
	a = m.M
	L = aq
r:
	if -1 < L {
		goto s
	}
	N = m.G1
	Fn6328(m, N+65302, 560, N+2057)
	a = m.M
	g = 0
i:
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
	if e == 0 {
		i = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		i = g
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto t
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
u:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto u
	}
	x = G
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = x
	d = b + 72 + x<<2
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == 0 {
		h = c
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if al != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	u = 0
	ah = m.G1
	ai = Fn6525(m, l3, z, b+56, u, b+72, l2, j, ah+68419, u)
	a = m.M
	if ai < u {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ac = m.G1
	ad = Fn6525(m, l3, z, b+56, r, b+72, l2, j, ac+68419, r)
	a = m.M
	if ad < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if am == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if an == 0 {
		goto p
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto v
	}
	goto e
q:
	ar = m.Env.PyObject_SetAttr(m, f, J, e)
	a = m.M
	L = ar
	goto r
s:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		g = O
		goto i
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	g = Q
	goto i
}
func Fn6632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, y, ab, j, z, p, A, q, B, r, ac, ad, s, C, t int32
	var D, k, ae, af, ag, u, ah, ai, E, v, w, F, aj, G, H, x int32
	var c, d, ak, al, am, an, I, ao, J, e, f, ap, K, aq, ar, L int32
	var N, O, P, Q, g, R, S, T, U, h, l, as, at, au, n, V int32
	var W, o, X, Y, Z, i int32
	var av int64
	_, _ = ag, au
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+88888, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Z = m.G1
	Fn6328(m, Z+65910, 587, Z+2057)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+88888, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[138])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	if K == 0 {
		goto q
	}
	aq = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, f, J, e)
	a = m.M
	L = aq
r:
	if -1 < L {
		goto s
	}
	N = m.G1
	Fn6328(m, N+65910, 588, N+2057)
	a = m.M
	g = 0
i:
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
	if e == 0 {
		i = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		i = g
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto t
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
u:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto u
	}
	x = G
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = x
	d = b + 72 + x<<2
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == 0 {
		h = c
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if al != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	u = 0
	ah = m.G1
	ai = Fn6525(m, l3, z, b+56, u, b+72, l2, j, ah+68419, u)
	a = m.M
	if ai < u {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ac = m.G1
	ad = Fn6525(m, l3, z, b+56, r, b+72, l2, j, ac+68419, r)
	a = m.M
	if ad < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if am == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if an == 0 {
		goto p
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto v
	}
	goto e
q:
	ar = m.Env.PyObject_SetAttr(m, f, J, e)
	a = m.M
	L = ar
	goto r
s:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		g = O
		goto i
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	g = Q
	goto i
}
func Fn6635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, an, b, v, w, c, ao, t, u, x, y, z, ap, A, aq, d int32
	var B, C, D, E, F, G, H, I, l, J, g, K, n, L, ar, N int32
	var O, h, as, o, at, au, av, P, Q, aw, R, S, T, U, e, V int32
	var W, ax, i, ay, az, aA, aB, aC, p, X, Y, j, Z, aa, ab, ac int32
	var ad, ae, f, q, af, ag, ah, ai, r, aD, aE, aF, aj, ak, al, k int32
	var aG, am int64
	_, _, _ = as, av, aF
	s = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	v = 1
	if v < l2 {
		goto l
	}
	w = v
m:
	c = m.Env.PyTuple_FromArray(m, l1+4, w+-1)
	a = m.M
	if c == 0 {
		k = s
		goto b
	}
	ao = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	y = 1
	if l2 < y {
		goto p
	}
	z = y
q:
	ap = m.G1
	A = 0
	aq = Fn6525(m, l3, l1+l2<<2, b+64, 0, b+76, z, t, ap+63173, A)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq < A {
		goto r
	}
	if 0 < l2 {
		g = d
		goto d
	}
	B = (1 - l2) & 7
	if B == 0 {
		G = l2
		goto s
	}
	C = l2
	D = B
t:
	if d == 0 {
		goto h
	}
	E = C + 1
	F = D + -1
	if F != 0 {
		C = E
		D = F
		goto t
	}
	G = E
s:
	if uint32(l2+6) < 7 {
		g = d
		goto d
	}
	H = G + -1
u:
	if d == 0 {
		goto h
	}
	I = H + 8
	if I != 0 {
		H = I
		goto u
	}
	g = d
d:
	K = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[140])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[141])))
	if L < 1 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ar != 16 {
		goto i
	}
	N = m.G1
	O = L + -1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[141]))) = O
	h = *(*int32)(unsafe.Add(a, uint32(N+806180+O<<2)+3044))
	am = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(h))) = am
	as = m.Env.PyObject_Init(m, h, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
x:
	ax = m.G2
	i = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	p = Fn6535(m, ay, ax+3456, az, e, aA, aB, aC)
	a = m.M
	if p == 0 {
		j = e
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		f = p
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y == 0 {
		ad = e
		ae = p
		goto j
	}
	f = p
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		k = f
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
b:
	m.G0 = b + 80
	return k
l:
	w = l2
	goto m
a:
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
	al = m.G1
	Fn6328(m, al+63138, 593, al+2057)
	a = m.M
	k = s
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 63173
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+88888, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = ae
	goto c
e:
	Z = m.G1
	Fn6328(m, Z+63138, 593, Z+2057)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		f = 0
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	ac = 0
	if ab != 0 {
		f = ac
		goto c
	}
	ad = j
	ae = ac
	goto j
i:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+152))
	R = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if R != 0 {
		e = R
		goto v
	}
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		j = S
		goto e
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	j = U
	goto e
r:
	if d == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 63173
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+88888, b)
	a = m.M
	goto a
g:
	if l2 < 1 {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto d
p:
	z = l2
	goto q
}
func Fn7139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, f, T, h, U, V, W, X, Y, Z, o, p, aa, q, r, ab int32
	var ac, ad, s, t, ae, u, v, af, ag, w, x, y, ah, ai, aj, ak int32
	var z, al, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, d, aA, k, aB, aC, aD, aE, aF, l, A, B, aG, aH, aI, aJ int32
	var aK, aL, n, C, D, b, aM, E, aN, aO, aP, aQ, aR, aS, F, G int32
	var aT, H, I, g, J, K, aU, L, aV, N, O, aW, aX, j, P, Q int32
	var R, e, c int32
	_, _ = az, aF
	S = m.G0
	f = S - 32
	m.G0 = f
	T = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[147])))
	if h != U {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if V == 0 {
		goto k
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+2970)
	a = m.M
	c = -1
a:
	m.G0 = f + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	c = 1
	goto a
j:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[148])))
	if h != ac {
		goto l
	}
	ad = m.G5
	s = Fn7014(m, l1, ad, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if u == 0 {
		e = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	e = l1
	goto b
k:
	Z = m.G5
	o = Fn6952(m, l1, Z, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if q == 0 {
		e = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	e = l1
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto e
	}
	ah = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = ah
c:
	if d != 0 {
		goto p
	}
	Fn7146(m, l1)
	a = m.M
	c = -1
	goto a
m:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = Fn6969(m, af, l2)
	a = m.M
	if ag != 0 {
		goto q
	}
	w = 0
r:
	c = w
	goto a
q:
	w = -1
	goto r
d:
	aM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[147])))
	if E != aN {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO == 0 {
		goto t
	}
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+2970)
	a = m.M
	g = -1
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = g
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		R = g
		goto g
	}
	c = g
	goto a
e:
	ai = m.G72
	if h != ai {
		goto h
	}
	aj = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+25)))
	if ak&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= z {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[149])))
	i = m.Env.PyObject_VectorcallMethod(m, am, f+28, int32(-2147483647), int32(0))
	a = m.M
	if i != 0 {
		d = i
		goto c
	}
	an = m.G4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_ExceptionMatches(m, ao)
	a = m.M
	if ap == 0 {
		d = i
		goto c
	}
	aq = m.G1
	ar = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[149])))
	at = m.Env.PyObject_HasAttr(m, l1, as)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ar)
	a = m.M
	if at != 0 {
		d = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aw = m.G1
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+33611, f+16)
	a = m.M
	c = -1
	goto a
p:
	aA = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = m.G1
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, aC+89228, f)
	a = m.M
	l = -1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		c = l
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
u:
	aG = m.G73
	aH = m.G1
	if k == aG {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[147])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+48944)
	a = m.M
	n = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		c = n
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = R
	goto a
s:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+112))
	L = m.T0[aU].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	if L == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if N == 0 {
		e = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = b
	goto b
t:
	aS = m.G5
	F = Fn6952(m, b, aS, l2)
	a = m.M
	if F != 1 {
		g = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
w:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = Fn6969(m, aW, l2)
	a = m.M
	if aX != 0 {
		goto y
	}
	j = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = j
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = j
		goto a
	}
	R = j
	goto g
y:
	j = -1
	goto z
}
func Fn7283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, y, ab, j, z, p, A, q, B, r, ac, ad, s, C, t int32
	var D, k, ae, af, ag, u, ah, ai, E, v, w, F, aj, G, H, x int32
	var c, d, ak, al, am, an, I, ao, J, e, f, ap, K, aq, ar, L int32
	var N, O, P, Q, g, R, S, T, U, h, l, as, at, au, n, V int32
	var W, o, X, Y, Z, i int32
	var av int64
	_, _ = ag, au
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+88888, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Z = m.G1
	Fn7211(m, Z+66671, 111, Z+2436)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+88888, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[152])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	if K == 0 {
		goto q
	}
	aq = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, f, J, e)
	a = m.M
	L = aq
r:
	if -1 < L {
		goto s
	}
	N = m.G1
	Fn7211(m, N+66671, 112, N+2436)
	a = m.M
	g = 0
i:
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
	if e == 0 {
		i = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		i = g
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto t
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
u:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto u
	}
	x = G
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = x
	d = b + 72 + x<<2
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == 0 {
		h = c
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if al != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	u = 0
	ah = m.G1
	ai = Fn7273(m, l3, z, b+56, u, b+72, l2, j, ah+68419, u)
	a = m.M
	if ai < u {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ac = m.G1
	ad = Fn7273(m, l3, z, b+56, r, b+72, l2, j, ac+68419, r)
	a = m.M
	if ad < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if am == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if an == 0 {
		goto p
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto v
	}
	goto e
q:
	ar = m.Env.PyObject_SetAttr(m, f, J, e)
	a = m.M
	L = ar
	goto r
s:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		g = O
		goto i
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	g = Q
	goto i
}
func Fn7463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ab, b, ac, p, q, x, ad, ae, e, k, af, ag, ah, l, y int32
	var r, z, ai, s, aj, g, A, n, ak, al, am, B, C, D, an, ao int32
	var ap, E, d, aq, ar, t, u, F, G, H, I, f, J, h, K, L int32
	var c, N, O, P, Q, R, as, at, S, T, v, U, V, W, X, i int32
	var o, Y, Z, aa, j int32
	var au int64
	_, _ = ah, am
	w = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ac = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == w {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 28703
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+88888, b)
	a = m.M
a:
	aa = m.G1
	Fn7350(m, aa+28693, 633, aa+2462)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		j = i
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		j = i
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto b
c:
	X = m.G1
	Fn7350(m, X+28693, 639, X+2462)
	a = m.M
	i = 0
	goto j
d:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = m.G28
	if aq == ar {
		goto o
	}
	f = 0
	J = b + 60
	h = d
	K = -2147483648
p:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = Fn7342(m, h, J, K)
	a = m.M
	if f == L {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	S = m.Env.PyObject_VectorcallMethod(m, at, b+56, int32(-2147483646), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto f
	}
	v = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		V = v
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto f
	}
	V = U
r:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if S != 0 {
		i = S
		goto j
	}
	goto c
s:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto t
	}
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, D, ao)
	a = m.M
	if ap == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	E = Fn7352(m, s)
	a = m.M
	if E == 0 {
		goto c
	}
	d = E
	goto d
u:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	s = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[155])))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ai, s, aj)
	a = m.M
	if g == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	d = g
	goto d
h:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	r = l
	goto g
i:
	ad = m.G1
	ae = Fn7406(m, l3, l1+l2<<2, b+56, b+52, l2, p, ad+28703)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < 0 {
		goto u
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 28703
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+88888, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto i
o:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
x:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	f = u
	J = b + 56
	h = t
	K = 1
	goto p
}
func Fn8070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, ad, b, ae, p, q, v, r, af, ag, f, h, ah, ai, aj, i int32
	var w, c, ak, x, al, y, am, j, an, ao, ap, z, A, aq, d, B int32
	var C, D, ar, as, k, E, s, F, G, H, I, J, at, K, au, L int32
	var av, aw, e, N, O, P, ax, ay, l, Q, t, R, S, T, U, V int32
	var W, X, Y, n, Z, g, aa, ab, ac, o int32
	var az int64
	_, _ = aj, ap
	u = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	ae = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == u {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 7297
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+88888, b)
	a = m.M
a:
	ac = m.G1
	Fn7925(m, ac+7244, 303, ac+2114)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
i:
	B = 304
	if d == 0 {
		n = B
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
o:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	k = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483647), D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto e
	}
	s = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		G = s
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto e
	}
	G = F
p:
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if k == 0 {
		n = B
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	at = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[160])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if L == 0 {
		goto q
	}
	av = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	e = av
r:
	N = 305
	if e == 0 {
		n = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
s:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	l = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto f
	}
	t = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		S = t
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto f
	}
	S = R
t:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if l == 0 {
		n = N
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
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
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		o = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = g
	goto d
u:
	aq = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	d = aq
	goto i
v:
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	ak = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[158])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if y == 0 {
		goto u
	}
	am = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	d = am
	goto i
g:
	if l2 != 1 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	c = i
	goto c
h:
	r = 0
	af = m.G1
	ag = Fn8017(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, af+7297, r)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < r {
		goto v
	}
	if l2 != 0 {
		c = f
		goto c
	}
	if f != 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 7297
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 89434
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, h+88888, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto h
b:
	Z = m.G1
	Fn7925(m, Z+7244, n, Z+2114)
	a = m.M
	g = 0
	goto l
q:
	aw = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	e = aw
	goto r
}
func Fn8082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G27
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G27
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G26
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G26
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G26
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+89279, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G43
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+89279, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G27
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G26
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn8107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Y, b, Z, p, q, y, r, aa, ab, e, j, ac, ad, ae, k int32
	var z, c, s, af, ag, d, A, l, ah, ai, aj, B, C, t, D, u int32
	var ak, al, v, am, an, f, E, ao, ap, n, F, G, H, I, J, K int32
	var L, N, aq, ar, O, P, Q, w, R, h, S, o, T, U, g, V int32
	var W, X, i int32
	var as int64
	_, _ = ae, aj
	x = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	Z = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == x {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 8919
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+88888, b)
	a = m.M
a:
	X = m.G1
	Fn7925(m, X+8903, 614, X+2114)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
c:
	if c == 0 {
		i = g
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		i = g
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		u = t
		goto o
	}
	D = t + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	u = D
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ak = m.G44
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	v = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[165])))
	if f == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
q:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[166])))
	n = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483645), f)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if n != 0 {
		goto r
	}
	h = 621
d:
	S = m.G1
	Fn7925(m, S+8903, h, S+2114)
	a = m.M
	o = 0
s:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		g = o
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		g = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = o
	goto c
t:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	s = 0
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[162])))
	d = Fn7921(m, ag, s, s)
	a = m.M
	if d != 0 {
		goto n
	}
	A = m.G1
	Fn7925(m, A+8903, 620, A+2114)
	a = m.M
	g = s
	goto c
f:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
	c = k
	goto e
g:
	r = 0
	aa = m.G1
	ab = Fn8017(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, aa+8919, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab < r {
		goto t
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 8919
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+88888, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto g
p:
	w = 621
	if 1073741823 < u {
		h = w
		goto d
	}
	R = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		h = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = w
	goto d
r:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
v:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	O = m.Env.PyObject_VectorcallMethod(m, ar, b+64, int32(-2147483647), N)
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
	if O != 0 {
		o = O
		goto s
	}
	h = 623
	goto d
}
func Fn8390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, h, v, ag, r, ah, k, w, x, ai, aj, ak, y, c, al, z int32
	var am, A, an, ao, d, p, B, ap, aq, s, t, C, D, E, F, G int32
	var l, i, H, b, I, J, K, L, ar, as, at, au, N, O, f, P int32
	var Q, av, u, aw, n, R, S, ax, ay, az, T, U, e, aA, V, aB int32
	var W, aC, aD, j, X, Y, Z, aa, aE, aF, o, ab, q, ac, ad, ae int32
	var g int32
	af = m.G0
	h = af - 16
	m.G0 = h
	v = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168])))
	r = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169])))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ag, r, ah)
	a = m.M
	if k == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	c = k
d:
	al = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[170])))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if A == 0 {
		goto o
	}
	an = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	d = an
p:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto q
	}
	if 1073741823 < p {
		goto e
	}
	B = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = m.G28
	if ap == aq {
		goto r
	}
	G = h + 12
	l = d
	i = 0
	H = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	b = Fn8288(m, l, G, H)
	a = m.M
	if i == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	if b == 0 {
		goto a
	}
	ar = m.G11
	if b == ar {
		goto g
	}
	as = m.G12
	if b == as {
		goto g
	}
	at = m.G5
	if b != at {
		goto t
	}
g:
	au = m.G11
	O = base.B2i32(b == au)
u:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != 0 {
		goto v
	}
	if 1073741823 < f {
		goto h
	}
	P = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	Q = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[168])))
	u = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	aw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, av, u, aw)
	a = m.M
	if n == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		e = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	e = n
i:
	aA = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[172])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if W == 0 {
		goto x
	}
	aC = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	j = aC
y:
	if j == 0 {
		q = e
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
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
	aE = m.G12
	aF = m.G11
	if l1 == j {
		goto z
	}
	o = aE
A:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		g = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	g = o
b:
	m.G0 = h + 16
	return g
a:
	ae = m.G1
	Fn8293(m, ae+34664, 91, ae+1768)
	a = m.M
	g = 0
	goto b
n:
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == 0 {
		goto B
	}
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, x, aj)
	a = m.M
	if ak == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	y = Fn8296(m, r)
	a = m.M
	if y == 0 {
		goto a
	}
	c = y
	goto d
o:
	ao = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	d = ao
	goto p
j:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
q:
	if 1073741823 < p {
		goto a
	}
	U = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
C:
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
D:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto m
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	G = h + 8
	l = s
	i = t
	H = 2
	goto s
t:
	N = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if N < 0 {
		q = b
		goto j
	}
	O = N
	goto u
v:
	if 1073741823 < f {
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	if f == 1073741823 {
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		g = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = b
	goto b
w:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto E
	}
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, S, ay)
	a = m.M
	if az == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	T = Fn8296(m, u)
	a = m.M
	if T != 0 {
		e = T
		goto i
	}
	goto a
x:
	aD = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	j = aD
	goto y
z:
	o = aF
	goto A
}
func Fn8764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ad, b, A, r, s, B, t, C, u, D, v, ae, af, E, ag int32
	var F, ah, G, f, ai, w, aj, g, H, x, y, I, z, J, ak, K int32
	var al, L, c, am, N, O, an, ao, ap, d, aq, ar, h, i, P, Q int32
	var j, R, S, k, T, U, V, l, as, at, au, n, W, X, o, Y int32
	var Z, p, aa, ab, ac, e int32
	var av, aw int64
	_, _, _ = am, ap, au
	q = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 34466
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 18628
	am = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	N = c + 4318
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto s
	}
	O = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, c+88888, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn8555(m, ac+34453, 697, ac+2168)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 34466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+88888, b+32)
	a = m.M
	goto d
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn8765(m, aq, ar, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		e = h
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		x = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	v = 0
	ae = m.G1
	af = Fn8685(m, l3, l1+l2<<2, b+64, v, b+80, l2, r, ae+34466, v)
	a = m.M
	if af < v {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E != 0 {
		f = E
		goto v
	}
	ag = m.G11
	F = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < F {
		goto w
	}
	ah = m.G11
	*(*int32)(unsafe.Add(a, uint32(ah))) = F + 1
w:
	G = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	f = G
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ai == 0 {
		V = l2
		goto m
	}
	w = l2 + 1
	if w == 2 {
		d = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+80+w<<2)))
	if aj == 0 {
		V = w
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	if x != 0 {
		d = x
		goto a
	}
	ak = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < K {
		goto C
	}
	al = m.G11
	*(*int32)(unsafe.Add(a, uint32(al))) = K + 1
C:
	L = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	d = L
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	x = g
	goto n
q:
	N = c + 5029
	goto r
s:
	O = 2
	goto t
}
func Fn8805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aa, b, ab, r, s, z, t, ac, ad, e, l, ae, af, ag, n int32
	var A, u, B, ah, v, ai, h, C, o, aj, ak, al, D, E, F, am int32
	var an, ao, G, c, ap, aq, w, x, H, I, J, K, g, i, L, N int32
	var d, O, P, Q, R, ar, S, as, T, at, au, j, p, U, V, W int32
	var f, q, X, Y, Z, k int32
	var av int64
	_, _ = ag, al
	y = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ab = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == y {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+88888, b)
	a = m.M
a:
	Z = m.G1
	Fn8555(m, Z+253, 1092, Z+2168)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = f
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		k = f
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto c
b:
	W = m.G1
	Fn8555(m, W+253, 1094, W+2168)
	a = m.M
	f = 0
	goto d
e:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G28
	if ap == aq {
		goto n
	}
	g = 0
	i = c
	L = b + 60
	N = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = Fn8545(m, i, L, N)
	a = m.M
	if g == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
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
	if d == 0 {
		goto b
	}
	ar = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[178])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if T == 0 {
		goto p
	}
	at = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	j = at
q:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto r
	}
	if 1073741823 < p {
		f = j
		goto d
	}
	U = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto d
s:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto t
	}
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, F, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	G = Fn8562(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
u:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	B = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ah, v, ai)
	a = m.M
	if h == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	u = n
	goto g
i:
	t = 0
	ac = m.G1
	ad = Fn8685(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ac+266, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad < t {
		goto u
	}
	if l2 != 0 {
		u = e
		goto g
	}
	if e != 0 {
		u = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+88888, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
y:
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
	g = x
	i = w
	L = b + 56
	N = 2
	goto o
p:
	au = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	j = au
	goto q
r:
	if 1073741823 < p {
		goto b
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn9044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ad, b, ae, u, v, z, af, ag, f, k, ah, ai, aj, l, A int32
	var d, ak, B, al, C, am, n, an, ao, ap, D, E, aq, c, o, F int32
	var ar, as, G, H, I, J, K, at, au, av, aw, w, ax, p, x, L int32
	var e, ay, az, g, N, O, aA, P, aB, Q, aC, aD, h, R, S, T int32
	var U, V, W, X, Y, q, r, s, Z, i, t, aa, ab, ac, j int32
	var aE int64
	_, _ = aj, ap
	y = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ae = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == y {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 28820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+88888, b)
	a = m.M
a:
	ac = m.G1
	Fn8860(m, ac+28810, 389, ac+2241)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
h:
	o = 391
	if c != 0 {
		goto q
	}
	F = 0
	q = F
	r = F
	s = o
c:
	Fn8835(m, r)
	a = m.M
	Fn8835(m, q)
	a = m.M
	Z = m.G1
	Fn8860(m, Z+28810, s, Z+2241)
	a = m.M
	i = 0
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		j = i
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		j = i
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = i
	goto b
s:
	aq = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	c = aq
	goto h
t:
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
d:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[180])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if C == 0 {
		goto s
	}
	am = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	c = am
	goto h
f:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	d = l
	goto d
g:
	af = m.G1
	ag = Fn8960(m, l3, l1+l2<<2, b+64, b+76, l2, u, af+28820)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < 0 {
		goto t
	}
	if l2 != 0 {
		d = f
		goto d
	}
	if f != 0 {
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 28820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+88888, b+32)
	a = m.M
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
q:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = m.G26
	if ar != as {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G&1 == 0 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto y
	}
	e = c
e:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[182])))
	g = Fn8973(m, e, az, 8)
	a = m.M
	if g != 0 {
		goto z
	}
	q = e
	r = 0
	s = o
	goto c
A:
	T = 0
	U = Fn8974(m, g, h, T)
	a = m.M
	if U == T {
		q = h
		r = g
		s = o
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	i = U
	goto r
k:
	q = 0
	r = R
	s = S
	goto c
l:
	if 1073741823 < x {
		e = p
		goto e
	}
	L = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = p
	goto e
m:
	if w == 0 {
		R = c
		S = o
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	p = w
	x = ax
	goto l
w:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[181])))
	aw = m.Env.PyNumber_And(m, c, av)
	a = m.M
	w = aw
	goto m
x:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G&2 == 0 {
		K = J
		goto B
	}
	K = 1073741824 - J
B:
	at = m.Env.PyLong_FromLong(m, K&63)
	a = m.M
	w = at
	goto m
y:
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	p = c
	x = I
	goto l
z:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aA = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[183])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if Q == 0 {
		goto C
	}
	aC = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	h = aC
D:
	if h != 0 {
		goto A
	}
	R = g
	S = 392
	goto k
C:
	aD = m.Env.PyObject_GetAttr(m, d, P)
	a = m.M
	h = aD
	goto D
}
func Fn9394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, Y, b, Z, o, p, w, q, aa, ab, g, i, ac, ad, ae, j int32
	var x, f, af, y, ag, z, ah, k, ai, aj, ak, A, B, al, d, C int32
	var D, am, an, e, E, r, F, G, H, I, J, ao, ap, c, K, s int32
	var L, N, O, aq, ar, as, P, Q, R, t, l, u, S, T, U, h int32
	var V, W, X, n int32
	var at int64
	_, _ = ae, ak
	v = 0
	Y = m.G0
	b = Y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	Z = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	if l3 == v {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 15262
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, k+88888, b)
	a = m.M
a:
	X = m.G1
	Fn9206(m, X+15234, 245, X+2134)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
j:
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
o:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = m.Env.PyObject_VectorcallMethod(m, an, b+56, int32(-2147483647), D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto f
	}
	r = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		G = r
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto f
	}
	G = F
p:
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
q:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483647), J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	s = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		N = s
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto g
	}
	N = L
r:
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if c == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = m.G20
	if aq != ar {
		goto k
	}
	as = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if as == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P <= 1073741823 {
		goto s
	}
	h = c
c:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		n = h
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = h
	goto e
t:
	al = m.Env.PyObject_GetAttr(m, f, y)
	a = m.M
	d = al
	goto j
u:
	if g == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	af = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[185])))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if z == 0 {
		goto t
	}
	ah = m.T0[z].(func(*base.Module, int32, int32) int32)(m, f, y)
	a = m.M
	d = ah
	goto j
h:
	if l2 != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
	f = j
	goto d
i:
	q = 0
	aa = m.G1
	ab = Fn9333(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, aa+15262, q)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab < q {
		goto u
	}
	if l2 != 0 {
		f = g
		goto d
	}
	if g != 0 {
		f = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 15262
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 89434
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, i+88888, b+32)
	a = m.M
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto i
b:
	U = m.G1
	Fn9206(m, U+15234, 255, U+2134)
	a = m.M
	h = 0
	goto c
w:
	if 1073741823 < t {
		goto b
	}
	T = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
l:
	if 1073741823 < u {
		h = l
		goto c
	}
	S = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		h = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = l
	goto c
k:
	R = m.Env.PySequence_List(m, c)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if R == 0 {
		goto w
	}
	l = R
	u = t
	goto l
s:
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	l = c
	u = Q
	goto l
}
func Fn9636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, i, c, av, aw, I, ax, ay, az, j, J, aA, aB, aC, K, aD int32
	var aE, L, N, p, aF, O, P, w, aG, aH, x, b, o, f, aI, aJ int32
	var Q, aK, y, R, z, S, T, A, B, U, V, aL, aM, aN, W, X int32
	var Y, Z, aa, C, ab, q, ac, ad, aO, ae, D, aP, af, aQ, aR, d int32
	var E, aS, ag, ah, aT, aU, aV, ai, aj, ak, F, al, aW, am, r, an int32
	var ao, k, l, n, s, t, u, ap, aq, g, h, ar, as, e, G, aX int32
	var at, v, H int32
	_, _ = aC, aV
	au = m.G0
	i = au - 32
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch av {
	case 0:
		goto p
	case 1:
		goto q
	default:
		H = 0
	}
i:
	m.G0 = i + 32
	return H
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9496(m, l0)
	a = m.M
	H = v
	goto i
a:
	G = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aX == G {
		v = G
		goto c
	}
	at = m.G1
	Fn9634(m)
	a = m.M
	Fn9467(m, at+22065, e, at+2593)
	a = m.M
	v = G
	goto c
d:
	if g == 0 {
		e = h
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		e = h
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = h
	goto a
j:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		g = s
		h = t
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		g = s
		h = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = s
	h = t
	goto d
b:
	if n == 0 {
		g = k
		h = l
		goto d
	}
	s = k
	t = l
	u = n
	goto j
f:
	f = x
r:
	if o != 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = m.G20
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aI != aJ {
		goto t
	}
	if Q <= f {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aK+f<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if R < 1073741824 {
		T = R
		A = y
		goto k
	}
	B = y
l:
	C = f + 1
	ab = B
u:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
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
	aO = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[188])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if af == 0 {
		goto v
	}
	aQ = m.T0[af].(func(*base.Module, int32, int32) int32)(m, D, ae)
	a = m.M
	d = aQ
w:
	E = 231
	if d != 0 {
		goto x
	}
	k = 0
	l = E
	n = b
	goto b
q:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	if l2 == w {
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = aH
	b = P
	o = aG
	goto f
p:
	aw = m.G5
	if l2 == aw {
		goto z
	}
	I = 229
	if l2 == 0 {
		e = I
		goto a
	}
	ax = m.G1
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+22475)
	a = m.M
	e = I
	goto a
z:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(i))) = J + 82728
		aA = m.G42
		aB = *(*int32)(unsafe.Add(a, uint32(aA)))
		aC = m.Env.PyErr_Format(m, aB, J+6390, i)
		a = m.M
		e = 230
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = m.G20
	if K == aD {
		goto A
	}
	aE = m.G21
	if K != aE {
		goto B
	}
A:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		N = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	N = 0
C:
	x = 0
	b = j
	o = N
	goto f
B:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p == 0 {
		e = 230
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aF)+112))
	if O != 0 {
		x = -1
		b = p
		o = O
		goto f
	}
	s = 0
	t = 230
	u = p
	goto j
y:
	k = w
	l = 229
	n = P
	goto b
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < al {
		am = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = aW
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	H = am
	goto i
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
s:
	U = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if U != 0 {
		C = f
		ab = U
		goto u
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto e
	}
	aL = m.G37
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = Fn9507(m, V, aM)
	a = m.M
	if aN != 0 {
		goto E
	}
	k = 0
	l = 230
	n = b
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
	B = A
	goto l
t:
	if Q <= f {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		B = z
		goto l
	}
	T = S
	A = z
	goto k
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
v:
	aR = m.Env.PyObject_GetAttr(m, D, ae)
	a = m.M
	d = aR
	goto w
x:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if ag == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = ah + 17850
		aT = m.G19
		aU = *(*int32)(unsafe.Add(a, uint32(aT)))
		aV = m.Env.PyErr_Format(m, aU, ah+48262, i+16)
		a = m.M
		k = d
		l = E
		n = b
		goto b
	}
	ai = m.Env.PySequence_Contains(m, ag, d)
	a = m.M
	if ai < 0 {
		k = d
		l = E
		n = b
		goto b
	}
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
	if ai != 0 {
		f = C
		goto r
	}
	goto m
	goto m
}
func Fn9667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G27
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G27
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G26
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G26
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G26
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+89279, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G43
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+89279, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G27
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G26
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn9750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Y, b, Z, q, r, v, aa, ab, e, k, ac, ad, ae, l, w int32
	var c, af, x, ag, y, ah, n, ai, aj, ak, z, A, al, f, B, C int32
	var am, an, D, ao, E, ap, aq, d, ar, F, as, G, at, au, av, aw int32
	var H, I, ax, ay, o, J, K, L, N, i, O, P, Q, R, s, t int32
	var S, g, h, T, U, p, V, W, X, j int32
	var az int64
	_, _ = ae, ak
	u = 0
	Y = m.G0
	b = Y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	Z = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == u {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+88888, b)
	a = m.M
a:
	X = m.G1
	Fn9467(m, X+45816, 937, X+2593)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
h:
	if f != 0 {
		goto o
	}
	R = 938
p:
	s = 0
	t = R
i:
	S = m.G1
	Fn9467(m, S+45816, t, S+2593)
	a = m.M
	g = 0
	h = s
j:
	if h == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		j = g
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		j = g
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		j = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = g
	goto b
q:
	al = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	f = al
	goto h
r:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	af = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[190])))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if y == 0 {
		goto q
	}
	ah = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	f = ah
	goto h
f:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	c = l
	goto d
g:
	aa = m.G1
	ab = Fn9620(m, l3, l1+l2<<2, b+56, b+52, l2, q, aa+46041)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab < 0 {
		goto r
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+88888, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto g
o:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto k
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	am = m.G5
	if f != am {
		goto u
	}
	i = 0
e:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		g = O
		h = i
		goto j
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	g = Q
	h = i
	goto j
u:
	an = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[190])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if E == 0 {
		goto v
	}
	ap = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = ap
w:
	if d != 0 {
		goto x
	}
	R = 939
	goto p
v:
	aq = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = aq
	goto w
x:
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[190])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(as)+76))
	if G == 0 {
		goto y
	}
	at = m.G5
	au = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, c, F, at)
	a = m.M
	H = au
z:
	if 0 <= H {
		goto A
	}
	s = d
	t = 940
	goto i
y:
	av = m.G5
	aw = m.Env.PyObject_SetAttr(m, c, F, av)
	a = m.M
	H = aw
	goto z
A:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if o == 0 {
		s = d
		t = 941
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		i = d
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		i = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = d
	goto e
}
func Fn9973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, l, b, aB, aC, x, aD, aE, aF, e, N, aG, aH, aI, n, aJ int32
	var aK, O, P, y, o, Q, aL, R, p, z, S, T, aM, f, A, d int32
	var aN, U, aO, B, V, C, W, X, D, E, Y, h, F, Z, aa, aP int32
	var aQ, aR, ab, i, ac, ad, q, ae, af, ag, aS, G, aT, k, ah, ai int32
	var aU, aV, aW, aj, c, aX, ak, aY, al, aZ, a0, g, am, an, a1, ao int32
	var ap, aq, r, ar, as, j, at, au, av, aw, ax, H, I, J, s, ay int32
	var t, u, v, K, a2, az, w, L int32
	_ = aI
	aA = m.G0
	l = aA - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		L = 0
	}
j:
	m.G0 = l + 16
	return L
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9883(m, l0)
	a = m.M
	L = w
	goto j
b:
	Fn9851(m, u)
	a = m.M
	Fn9851(m, t)
	a = m.M
	Fn9851(m, v)
	a = m.M
	K = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a2 == K {
		w = K
		goto a
	}
	az = m.G1
	Fn9966(m)
	a = m.M
	Fn9872(m, az+22065, 115, az+2403)
	a = m.M
	w = K
	goto a
c:
	ay = 0
	t = s
	u = ay
	v = ay
	goto b
e:
	t = I
	u = J
	v = 0
	goto b
f:
	I = 0
	J = H
	goto e
d:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		w = av
		goto a
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	w = ax
	goto a
u:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = h
	goto d
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[192])))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[193])))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aS, G, aT)
	a = m.M
	if k == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		c = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	c = k
m:
	aX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[194])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if al == 0 {
		goto w
	}
	aZ = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	g = aZ
x:
	if g == 0 {
		I = c
		J = i
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = Fn9974(m, a1, g)
	a = m.M
	if ao != 0 {
		goto y
	}
	t = 0
	u = i
	v = g
	goto b
o:
	Z = m.T0[F].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if Z != 0 {
		ab = Y
		i = h
		ac = Z
		ad = F
		goto l
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		j = h
		goto d
	}
	aP = m.G37
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn9894(m, aa, aQ)
	a = m.M
	if aR != 0 {
		goto u
	}
	H = h
	goto f
h:
	aN = m.G20
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != aN {
		goto z
	}
	if U <= f {
		j = d
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aO+f<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V < 1073741824 {
		X = V
		D = B
		goto p
	}
	E = B
q:
	ab = f + 1
	i = d
	ac = E
	ad = 0
	goto l
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if l2 == z {
		I = z
		J = p
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if T != 0 {
		Y = S
		h = p
		F = T
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = S
	A = aM
	d = p
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto A
	}
	x = 0
	if l2 == x {
		s = x
		goto c
	}
	aD = m.G1
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+22475)
	a = m.M
	s = x
	goto c
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = N + 82728
		aG = m.G42
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, N+6390, l)
		a = m.M
		s = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = m.G20
	if n == aJ {
		goto B
	}
	aK = m.G21
	if n != aK {
		goto C
	}
B:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		f = O
		A = n
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	f = O
	A = n
	d = e
	goto h
C:
	y = 0
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o == y {
		s = y
		goto c
	}
	Q = 0
	aL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if R == Q {
		t = y
		u = o
		v = Q
		goto b
	}
	Y = -1
	h = o
	F = R
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
	E = D
	goto q
z:
	if U <= f {
		j = d
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		E = C
		goto q
	}
	X = W
	D = C
	goto p
v:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto D
	}
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		H = i
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	aj = Fn9879(m, G)
	a = m.M
	if aj == 0 {
		H = i
		goto f
	}
	c = aj
	goto m
w:
	a0 = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	g = a0
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = ao
	goto j
}
func Fn10008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, V, b, W, o, p, t, q, X, Y, h, j, Z, aa, ab, k int32
	var u, d, ac, v, ad, w, ae, l, af, ag, ah, x, y, ai, c, aj int32
	var ak, al, am, z, A, B, C, D, E, F, an, G, ao, H, ap, aq int32
	var e, I, J, ar, as, f, K, r, L, N, O, i, P, Q, R, g int32
	var S, T, U, n int32
	var at int64
	_, _ = ab, ah
	s = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	W = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	if l3 == s {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 26210
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+88888, b)
	a = m.M
a:
	U = m.G1
	Fn9872(m, U+26191, 395, U+2403)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
i:
	if c == 0 {
		goto b
	}
	aj = m.G11
	if c == aj {
		goto j
	}
	ak = m.G12
	if c == ak {
		goto j
	}
	al = m.G5
	if c != al {
		goto n
	}
j:
	am = m.G11
	A = base.B2i32(c == am)
o:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto k
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if A != 0 {
		goto p
	}
	D = m.G11
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		g = D
		goto c
	}
	F = m.G11
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	g = F
c:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		n = g
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = g
	goto e
q:
	ai = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	c = ai
	goto i
r:
	if h == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	ac = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[196])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if w == 0 {
		goto q
	}
	ae = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	c = ae
	goto i
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	d = k
	goto d
h:
	q = 0
	X = m.G1
	Y = Fn9955(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, X+26210, q)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < q {
		goto r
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 26210
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, j+88888, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
b:
	R = m.G1
	Fn9872(m, R+26191, 396, R+2403)
	a = m.M
	g = 0
	goto c
t:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
n:
	z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if z < 0 {
		goto t
	}
	A = z
	goto o
p:
	an = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[196])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if H == 0 {
		goto u
	}
	ap = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	e = ap
v:
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
w:
	J = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto f
	}
	r = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		N = r
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto f
	}
	N = L
x:
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
	if i == 1073741823 {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		g = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = f
	goto c
u:
	aq = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	e = aq
	goto v
}
func Fn10010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, X, b, Y, p, q, v, r, Z, aa, f, k, ab, ac, ad, l int32
	var w, c, ae, x, af, y, ag, n, ah, ai, aj, z, A, ak, e, al int32
	var B, am, C, an, ao, d, D, s, ap, aq, g, E, t, F, G, H int32
	var I, J, K, L, N, ar, as, i, O, h, P, Q, R, S, T, j int32
	var U, V, W, o int32
	var at int64
	_, _ = ad, aj
	u = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	Y = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	if l3 == u {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 10600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, n+88888, b)
	a = m.M
a:
	W = m.G1
	Fn9872(m, W+10581, 401, W+2403)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
h:
	if e == 0 {
		goto b
	}
	al = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[199])))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if C == 0 {
		goto p
	}
	an = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = an
q:
	if d != 0 {
		goto r
	}
	h = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	T = m.G1
	Fn9872(m, T+10581, 402, T+2403)
	a = m.M
	j = 0
k:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		o = j
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		o = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = j
	goto d
s:
	ak = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	e = ak
	goto h
t:
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	ae = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[196])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if y == 0 {
		goto s
	}
	ag = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	e = ag
	goto h
f:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	c = l
	goto c
g:
	r = 0
	Z = m.G1
	aa = Fn9955(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, Z+10600, r)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < r {
		goto t
	}
	if l2 != 0 {
		c = f
		goto c
	}
	if f != 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+88888, b+32)
	a = m.M
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
p:
	ao = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = ao
	goto q
r:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
v:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	g = m.Env.PyObject_VectorcallMethod(m, aq, b+56, int32(-2147483647), s)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto e
	}
	t = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		G = t
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto e
	}
	G = F
w:
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if g == 0 {
		h = s
		goto i
	}
	I = m.Env.PySequence_Contains(m, g, e)
	a = m.M
	if !(0 <= I) {
		h = g
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ar = m.G12
	as = m.G11
	if I == 1 {
		goto x
	}
	i = ar
y:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		j = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	j = i
	goto k
x:
	i = as
	goto y
}
func Fn10207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, o, p, v, X, Y, e, i, Z, aa, ab, j, w int32
	var d, x, y, ac, ad, c, z, A, B, k, ae, af, ag, C, D, ah int32
	var E, ai, aj, ak, al, g, q, F, G, am, H, an, ao, ap, aq, ar int32
	var I, as, J, at, h, K, au, L, av, r, N, aw, ax, O, s, ay int32
	var P, Q, l, t, R, f, S, T, U, n int32
	var az int64
	_, _ = ab, ag
	u = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	W = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == u {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 6558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+88888, b)
	a = m.M
a:
	U = m.G1
	Fn10105(m, U+6513, 96, U+2256)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
b:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		n = f
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = f
	goto e
o:
	ah = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[204])))
	if c == E {
		goto f
	}
	ai = m.G5
	if c == ai {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G10
	if aj != ak {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al != 1 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = g & 32
	F = int32(uint32(g)>>2) & 7
	if F == 1 {
		goto q
	}
	if F != 2 {
		goto r
	}
	if q == 0 {
		goto s
	}
	if g&64 != 0 {
		goto t
	}
	G = 28
u:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+G))))
	h = am
c:
	if h == 42 {
		goto f
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P <= 1073741823 {
		goto v
	}
	f = c
	goto b
w:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
x:
	y = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, ad, b+56, int32(-2147483646), int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto k
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c != 0 {
		goto o
	}
	B = m.G1
	Fn10105(m, B+6513, 97, B+2256)
	a = m.M
	f = 0
	goto b
i:
	if l2 != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	d = j
	goto d
j:
	X = m.G1
	Y = Fn10190(m, l3, l1+l2<<2, b+56, b+52, l2, o, X+6558)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < 0 {
		goto w
	}
	if l2 != 0 {
		d = e
		goto d
	}
	if e != 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 6558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, i+88888, b+32)
	a = m.M
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto j
l:
	if 1073741823 < t {
		f = l
		goto b
	}
	R = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = l
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	l = s
	t = ay
	goto l
z:
	O = m.G1
	Fn10105(m, O+6513, 98, O+2256)
	a = m.M
	s = K
	goto h
f:
	av = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[205])))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		s = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[205])))
	s = ax
	goto h
p:
	K = 0
	au = m.Env.PyObject_RichCompare(m, c, E, int32(2))
	a = m.M
	L = Fn10191(m, au)
	a = m.M
	if L < K {
		goto z
	}
	if L == 0 {
		goto g
	}
	goto f
r:
	if q == 0 {
		goto A
	}
	if g&64 != 0 {
		goto B
	}
	I = 28
C:
	J = c + I
D:
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	h = at
	goto c
s:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	h = ar
	goto c
q:
	if q == 0 {
		goto E
	}
	if g&64 != 0 {
		goto F
	}
	H = 28
G:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+H))))
	h = an
	goto c
t:
	G = 20
	goto u
E:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	h = ap
	goto c
F:
	H = 20
	goto G
A:
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = as
	goto D
B:
	I = 20
	goto C
v:
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	l = c
	t = Q
	goto l
}
func Fn10208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, Z, b, aa, q, r, x, ab, ac, e, k, ad, ae, af, l, y int32
	var s, z, ag, t, ah, g, A, n, ai, aj, ak, B, C, D, al, am int32
	var an, E, c, ao, F, ap, G, aq, ar, d, o, H, as, at, u, v int32
	var I, J, K, L, h, f, N, O, au, av, P, Q, R, S, T, U int32
	var V, i, p, W, X, Y, j int32
	var aw int64
	_, _ = af, ak
	w = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	aa = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == w {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 43669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+88888, b)
	a = m.M
a:
	Y = m.G1
	Fn10105(m, Y+43650, 104, Y+2256)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		j = i
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		j = i
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = i
	goto c
b:
	V = m.G1
	Fn10105(m, V+43650, 113, V+2256)
	a = m.M
	i = 0
	goto i
d:
	ao = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[209])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if G == 0 {
		goto o
	}
	aq = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = aq
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto q
	}
	if 1073741823 < o {
		goto j
	}
	H = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = m.G28
	if as == at {
		goto r
	}
	h = d
	f = 0
	N = b + 68
	O = -2147483646
s:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	P = Fn10130(m, h, N, O)
	a = m.M
	if f == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if P == 0 {
		goto b
	}
	i = P
	goto i
t:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, D, am)
	a = m.M
	if an == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn10108(m, t)
	a = m.M
	if E == 0 {
		goto b
	}
	c = E
	goto d
v:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ag, t, ah)
	a = m.M
	if g == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	c = g
	goto d
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	s = l
	goto f
h:
	ab = m.G1
	ac = Fn10190(m, l3, l1+l2<<2, b+64, b+60, l2, q, ab+43669)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac < 0 {
		goto v
	}
	if l2 != 0 {
		s = e
		goto f
	}
	if e != 0 {
		s = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 43669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+88888, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto h
o:
	ar = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = ar
	goto p
q:
	if 1073741823 < o {
		goto b
	}
	U = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
z:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	h = u
	f = v
	N = b + 64
	O = 3
	goto s
}
