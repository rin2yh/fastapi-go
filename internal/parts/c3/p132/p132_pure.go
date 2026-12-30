//go:build !arm64 && !amd64

package p132

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p131"
	"unsafe"
)

func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, e, b, aL, aM, B, aN, aO, aP, g, U, aQ, aR, aS, n, aT int32
	var aU, V, W, C, o, D, aV, X, p, Y, Z, aa, aW, h, E, f int32
	var aX, ab, aY, F, ac, G, ad, ae, H, I, af, j, J, ag, ah, aZ int32
	var a0, a1, ai, aj, i, ak, q, al, am, a2, c, an, a3, a4, a5, ao int32
	var ap, a6, K, a7, l, aq, ar, a8, a9, ba, as, d, bb, bc, at, au int32
	var k, av, aw, ax, ay, az, L, aA, aB, aC, aD, r, aE, N, aF, bd int32
	var aG, s, aH, aI, t, u, O, P, Q, v, R, w, x, y, z, S int32
	var be, aJ, A, T int32
	_, _ = aS, a5
	aK = m.G0
	e = aK - 32
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto t
	case 1:
		goto u
	default:
		T = 0
	}
j:
	m.G0 = e + 32
	return T
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn370(m, l0)
	a = m.M
	T = A
	goto j
b:
	Fn325(m, y)
	a = m.M
	Fn325(m, x)
	a = m.M
	Fn325(m, w)
	a = m.M
	Fn325(m, z)
	a = m.M
	S = 0
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == S {
		A = S
		goto a
	}
	aJ = m.G1
	Fn530(m)
	a = m.M
	Fn359(m, aJ+26275, 431, aJ+2146)
	a = m.M
	A = S
	goto a
c:
	R = 0
	w = R
	x = v
	y = R
	z = R
	goto b
f:
	w = O
	x = P
	y = Q
	z = 0
	goto b
d:
	O = 0
	P = t
	Q = u
	goto f
k:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r != 0 {
		goto v
	}
	aE = 0
	w = aE
	x = aE
	y = i
	z = L
	goto b
e:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		A = ax
		goto a
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	A = az
	goto a
w:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	if q == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if c != 0 {
		goto x
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an + 46674
	a3 = m.G18
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, an+55644, e+16)
	a = m.M
	t = 0
	u = i
	goto d
p:
	ag = m.T0[J].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ag != 0 {
		ai = af
		aj = ag
		i = j
		ak = J
		goto o
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		k = j
		goto e
	}
	aZ = m.G30
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = Fn383(m, ah, a0)
	a = m.M
	if a1 != 0 {
		goto w
	}
	t = 0
	u = j
	goto d
h:
	aX = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E != aX {
		goto y
	}
	if ab <= h {
		k = f
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(aY+h<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac < 1073741824 {
		ae = ac
		H = F
		goto q
	}
	I = F
r:
	ai = h + 1
	aj = I
	i = f
	ak = 0
	goto o
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	if l2 != 0 {
		goto z
	}
	O = Y
	P = 0
	Q = p
	goto f
t:
	aM = m.G5
	if l2 == aM {
		goto A
	}
	B = 0
	if l2 == B {
		v = B
		goto c
	}
	aN = m.G1
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+26685)
	a = m.M
	v = B
	goto c
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		U = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = U + 95682
		aQ = m.G43
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
		aS = m.Env.PyErr_Format(m, aR, U+7274, e)
		a = m.M
		v = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = m.G12
	if n == aT {
		goto B
	}
	aU = m.G29
	if n != aU {
		goto C
	}
B:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		h = V
		E = n
		f = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	h = V
	E = n
	f = g
	goto h
C:
	C = 0
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o == C {
		v = C
		goto c
	}
	D = 0
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aV)+112))
	if X == D {
		w = D
		x = C
		y = o
		z = D
		goto b
	}
	af = -1
	j = o
	J = X
	goto p
z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aa != 0 {
		af = Z
		j = p
		J = aa
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = Z
	E = aW
	f = p
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
	I = H
	goto r
y:
	if ab <= h {
		k = f
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+h<<2+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		I = G
		goto r
	}
	ae = ad
	H = G
	goto q
x:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
D:
	ap = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[0])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[1])))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a6, K, a7)
	a = m.M
	if l == 0 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		d = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	d = l
s:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = m.Env.PyObject_GetOptionalAttr(m, c, bb, e+28)
	a = m.M
	if bc != 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
G:
	L = d
	goto k
E:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto H
	}
	a8 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ar, a9)
	a = m.M
	if ba == 0 {
		t = c
		u = i
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	as = Fn362(m, K)
	a = m.M
	if as == 0 {
		t = c
		u = i
		goto d
	}
	d = as
	goto s
F:
	au = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if au == 0 {
		O = d
		P = c
		Q = i
		goto f
	}
	L = au
	goto k
v:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		aG = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = bd
I:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	T = r
	goto j
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ak, b, al, t, u, C, v, am, an, g, q, ao, ap, aq, r int32
	var D, e, f, E, ar, as, F, at, au, s, av, aw, ax, G, H, ay int32
	var c, I, az, n, aA, aB, w, aC, aD, aE, d, aF, aG, aH, aI, aJ int32
	var x, J, K, L, aK, o, N, O, P, y, Q, R, z, S, T, U int32
	var V, aL, h, W, aM, aN, aO, X, Y, i, j, Z, aa, ab, ac, ad int32
	var ae, af, A, ag, k, l, ah, ai, aj, p int32
	var aP int64
	_, _ = aq, ax
	B = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	al = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == B {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 12164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+102398, b)
	a = m.M
a:
	aj = m.G1
	Fn632(m, aj+12135, 411, aj+1605)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
d:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		p = l
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		p = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = l
	goto c
b:
	af = m.G1
	Fn632(m, af+12135, 413, af+1605)
	a = m.M
	A = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == A {
		p = A
		goto c
	}
	k = ag
	l = A
	goto d
l:
	I = 0
	if c != 0 {
		goto t
	}
	i = I
	j = 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if j == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
u:
	ay = m.Env.PyObject_GetItem(m, e, F)
	a = m.M
	c = ay
	goto l
v:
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
i:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = m.G9
	as = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	if E == ar {
		goto w
	}
	at = m.G33
	if E != at {
		goto u
	}
w:
	au = Fn798(m, e, F)
	a = m.M
	c = au
	goto l
j:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	e = r
	goto i
k:
	v = 0
	am = m.G1
	an = Fn760(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, am+12164, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < v {
		goto v
	}
	if l2 != 0 {
		e = g
		goto i
	}
	if g != 0 {
		e = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, q+102398, b+32)
	a = m.M
	goto a
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
t:
	az = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4])))
	aA = m.G5
	if n != aA {
		goto z
	}
	aB = m.G5
	if c != aB {
		goto e
	}
	o = 1
f:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if o == 0 {
		goto A
	}
	P = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= Q {
		h = y
		goto o
	}
	T = y
	U = Q
	V = P + 864596
B:
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	h = aL
o:
	W = 0
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6])))
	aO = m.Env.PyDict_SetItem(m, f, aN, h)
	a = m.M
	if aO < W {
		i = h
		j = W
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		k = e
		l = f
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		k = e
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = e
	l = f
	goto d
C:
	aK = m.Env.PyUnicode_Equal(m, c, n)
	a = m.M
	o = base.B2i32(aK != 0)
	goto f
e:
	d = m.Env.PyObject_RichCompare(m, c, n, int32(2))
	a = m.M
	if d == 0 {
		i = I
		j = c
		goto g
	}
	aF = m.G23
	if d == aF {
		goto p
	}
	aG = m.G24
	if d == aG {
		goto p
	}
	aH = m.G5
	if d != aH {
		goto D
	}
p:
	aI = m.G23
	x = base.B2i32(d == aI)
E:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto q
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	L = 0
	if x < L {
		i = L
		j = c
		goto g
	}
	o = x
	goto f
z:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G22
	if w == aC {
		goto e
	}
	aD = m.G25
	if w != aD {
		goto F
	}
	if c != n {
		goto e
	}
	o = 1
	goto f
F:
	aE = m.G11
	if w != aE {
		goto e
	}
	if c != n {
		goto C
	}
	o = 1
	goto f
D:
	aJ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	x = aJ
	goto E
A:
	R = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		h = z
		goto o
	}
	T = z
	U = S
	V = R + 864588
	goto B
}
func Fn1635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ag, b, ah, t, u, A, ai, aj, f, n, ak, al, am, o, B int32
	var e, C, an, v, ao, j, D, p, ap, aq, ar, E, F, G, as, at int32
	var au, H, I, c, av, J, aw, K, ax, ay, d, q, L, az, aA, w int32
	var x, N, O, P, Q, k, i, R, S, aB, aC, aD, aE, T, r, U int32
	var V, W, X, Y, Z, aF, aG, aa, ab, y, ac, g, ad, h, s, ae int32
	var af, l int32
	var aH int64
	_, _ = am, ar
	z = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	ah = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	if l3 == z {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 3470
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+102398, b)
	a = m.M
b:
	I = m.G1
	Fn1309(m, I+3442, 919, I+1774)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		l = h
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		l = h
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		l = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto c
a:
	ad = m.G1
	Fn1309(m, ad+3442, g, ad+1774)
	a = m.M
	h = 0
	goto d
e:
	av = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[11])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if K == 0 {
		goto q
	}
	ax = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	d = ax
r:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto s
	}
	if 1073741823 < q {
		goto j
	}
	L = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = m.G28
	if az == aA {
		goto t
	}
	k = d
	i = 0
	R = b + 68
	S = -2147483646
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aB = m.G45
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	T = 0
	r = Fn1298(m, k, R, S, T)
	a = m.M
	if i == T {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if r != 0 {
		goto v
	}
	g = 920
	goto a
w:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto l
	}
	as = m.G17
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, G, at)
	a = m.M
	if au != 0 {
		goto x
	}
	g = 920
	goto a
y:
	if f == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, an, v, ao)
	a = m.M
	if j == 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	c = j
	goto e
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto g
i:
	ai = m.G1
	aj = Fn1520(m, l3, l1+l2<<2, b+64, b+60, l2, t, ai+3470)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj < 0 {
		goto y
	}
	if l2 != 0 {
		e = f
		goto g
	}
	if f != 0 {
		e = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 3470
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+102398, b+32)
	a = m.M
	goto b
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto i
l:
	H = Fn1312(m, v)
	a = m.M
	if H != 0 {
		c = H
		goto e
	}
	g = 920
	goto a
x:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
q:
	ay = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	d = ay
	goto r
s:
	y = 920
	if 1073741823 < q {
		g = y
		goto a
	}
	ac = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		g = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = y
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
B:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
C:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	k = w
	i = x
	R = b + 64
	S = 3
	goto u
v:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G11
	if aF != aG {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	h = e
	goto d
D:
	ab = m.Env.PyObject_Str(m, e)
	a = m.M
	if ab != 0 {
		h = ab
		goto d
	}
	g = 921
	goto a
}
func Fn1644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ag, b, ah, t, u, A, ai, aj, f, n, ak, al, am, o, B int32
	var e, C, an, v, ao, j, D, p, ap, aq, ar, E, F, G, as, at int32
	var au, H, I, c, av, J, aw, K, ax, ay, d, q, L, az, aA, w int32
	var x, N, O, P, Q, k, i, R, S, aB, aC, aD, aE, T, r, U int32
	var V, W, X, Y, Z, aF, aG, aa, ab, y, ac, g, ad, h, s, ae int32
	var af, l int32
	var aH int64
	_, _ = am, ar
	z = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	ah = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	if l3 == z {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 3470
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+102398, b)
	a = m.M
b:
	I = m.G1
	Fn1309(m, I+3404, 963, I+1774)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		l = h
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		l = h
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		l = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto c
a:
	ad = m.G1
	Fn1309(m, ad+3404, g, ad+1774)
	a = m.M
	h = 0
	goto d
e:
	av = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[11])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if K == 0 {
		goto q
	}
	ax = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	d = ax
r:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto s
	}
	if 1073741823 < q {
		goto j
	}
	L = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = m.G28
	if az == aA {
		goto t
	}
	k = d
	i = 0
	R = b + 68
	S = -2147483646
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aB = m.G45
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	T = 0
	r = Fn1298(m, k, R, S, T)
	a = m.M
	if i == T {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if r != 0 {
		goto v
	}
	g = 964
	goto a
w:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto l
	}
	as = m.G17
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, G, at)
	a = m.M
	if au != 0 {
		goto x
	}
	g = 964
	goto a
y:
	if f == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, an, v, ao)
	a = m.M
	if j == 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	c = j
	goto e
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto g
i:
	ai = m.G1
	aj = Fn1520(m, l3, l1+l2<<2, b+64, b+60, l2, t, ai+3470)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj < 0 {
		goto y
	}
	if l2 != 0 {
		e = f
		goto g
	}
	if f != 0 {
		e = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 3470
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+102398, b+32)
	a = m.M
	goto b
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto i
l:
	H = Fn1312(m, v)
	a = m.M
	if H != 0 {
		c = H
		goto e
	}
	g = 964
	goto a
x:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
q:
	ay = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	d = ay
	goto r
s:
	y = 964
	if 1073741823 < q {
		g = y
		goto a
	}
	ac = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		g = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = y
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
B:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
C:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	k = w
	i = x
	R = b + 64
	S = 3
	goto u
v:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G11
	if aF != aG {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	h = e
	goto d
D:
	ab = m.Env.PyObject_Str(m, e)
	a = m.M
	if ab != 0 {
		h = ab
		goto d
	}
	g = 965
	goto a
}
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, af, b, C, k, D, r, E, s, F, t, G, ag, ah, u, H int32
	var v, I, w, J, l, ai, aj, ak, al, am, K, L, x, y, an, z int32
	var A, d, e, ao, ap, aq, ar, N, f, g, c, O, as, at, h, P int32
	var Q, R, S, T, U, V, W, X, i, n, au, av, aw, o, Y, Z int32
	var p, aa, ab, q, ac, ad, ae, j int32
	var ax, ay int64
	_, _ = ak, aw
	B = 0
	af = m.G0
	b = af - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == B {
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
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 46711
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+102398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn1708(m, ae+46692, 60, ae+2326)
	a = m.M
	j = 0
e:
	m.G0 = b + 96
	return j
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 46711
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+102398, b+32)
	a = m.M
	goto c
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + y
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, at, b+64, int32(-2147483645), int32(0))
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
	if h != 0 {
		goto v
	}
	R = m.G1
	Fn1708(m, R+46692, 61, R+2326)
	a = m.M
v:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto e
n:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto w
	}
	x = b + 80 + l2<<2
	y = 0
x:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if an == 0 {
		goto t
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto x
	}
	A = l2 + z
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + A<<2
	e = A
y:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao == 0 {
		i = e
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ap != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	al = m.G1
	am = Fn1806(m, l3, D, b+64, b+80, l2, k, al+46711)
	a = m.M
	if am < 0 {
		goto c
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ag = m.G1
	ah = Fn1806(m, l3, D, b+64, b+80, l2, k, ag+46711)
	a = m.M
	if ah < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
z:
	aq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aq == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ar == 0 {
		goto s
	}
	N = e + 4
	if N != 3 {
		d = d + 16
		e = N
		goto y
	}
	goto b
	goto b
}
func Fn2062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, f, g, ay, u, h, az, H, v, I, w, J, aA, x, b, c int32
	var aB, d, K, k, y, aC, L, p, z, aD, aE, aF, N, O, aG, aH int32
	var l, P, Q, R, S, T, U, A, V, W, X, n, aI, i, e, aJ int32
	var Y, aK, aL, aM, aN, aO, B, Z, C, aa, aP, ab, D, ac, aQ, aR int32
	var E, aS, q, ad, r, ae, af, F, ag, ah, s, ai, aj, ak, al, am int32
	var an, ao, ap, G, j, aq, t, ar, as, at, au, av, aw, o int32
	ax = m.G0
	f = ax - 16
	m.G0 = f
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)+92))
	u = ay
r:
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	if h == 0 {
		goto s
	}
	az = m.G5
	if h != az {
		goto t
	}
s:
	H = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if H != 0 {
		u = H
		goto r
	}
	v = 0
	x = v
	b = v
	c = v
u:
	aB = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[17])))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
v:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	y = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aC
	L = f | 4
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	if z != aD {
		goto x
	}
	N = 24
y:
	O = *(*int32)(unsafe.Add(a, uint32(p+N)))
	if O == 0 {
		goto k
	}
	aG = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, L, -2147483645, 0)
	a = m.M
	l = aG
z:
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
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if l == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	A = m.G23
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= V {
		j = A
		goto o
	}
	ap = V
	G = A
A:
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
	j = G
o:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+92))
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = x
	if t == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	if b == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	if c == 0 {
		o = j
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		o = j
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		o = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = j
b:
	m.G0 = f + 16
	return o
t:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
B:
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	aA = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	x = h
	b = w
	c = aA
	goto u
a:
	n = *(*int32)(unsafe.Add(a, uint32(g)+88))
	aI = m.G18
	if n == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	if i != e {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = 0
	r = n
E:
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
	F = m.G24
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if ag < 1073741824 {
		ap = ag
		G = F
		goto A
	}
	j = F
	goto o
w:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
k:
	aH = m.Env.PyObject_VectorcallDict(m, p, L, int32(-2147483645), int32(0))
	a = m.M
	l = aH
	goto z
x:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+85)))
	if aE&8 == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)+28))
	N = aF
	goto y
c:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+92))
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	if s == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	if b == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	if c == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ao = m.G1
	Fn1902(m, ao+39932, 195, ao+1577)
	a = m.M
	o = 0
	goto b
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if Y&67108864 == 0 {
		goto F
	}
	aK = Fn2048(m, i, e)
	a = m.M
	E = aK
p:
	if E == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+88))
	q = aS
q:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = ad
	if q == ad {
		goto g
	}
	r = q
	goto E
F:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto d
	}
	if -1 < Y {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if aN&1073741824 == 0 {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if aO&64 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if B == 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if Z < 1 {
		goto c
	}
	C = B + 16
	aa = Z
H:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == e {
		q = n
		goto q
	}
	ab = aa + -1
	if ab == 0 {
		goto c
	}
	C = C + 4
	aa = ab
	goto H
d:
	aR = m.Env.PyErr_GivenExceptionMatches(m, i, e)
	a = m.M
	E = aR
	goto p
G:
	D = i
I:
	if D == 0 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if ac != e {
		D = ac
		goto I
	}
	q = n
	goto q
J:
	aQ = m.G20
	E = base.B2i32(e == aQ)
	goto p
}
func Fn2116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, B, ag, l, C, s, D, t, E, u, ah, ai, v, F, w int32
	var G, n, aj, ak, al, x, am, an, H, y, z, I, ao, J, K, A int32
	var e, f, ap, aq, ar, as, L, c, N, h, O, at, au, d, P, Q int32
	var R, o, S, av, aw, i, T, U, V, g, W, X, Y, Z, j, p int32
	var ax, ay, az, q, aa, ab, r, ac, ad, ae, k int32
	var aA int64
	_, _ = al, az
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 82777
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+102398, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ae = m.G1
	Fn1902(m, ae+82645, 470, ae+1577)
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
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 82777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21592
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, p+102398, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
t:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483647), O)
	a = m.M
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
	if d == 0 {
		goto f
	}
	R = m.Env.PySequence_Contains(m, d, h)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if R < 0 {
		goto u
	}
	if 1073741823 < o {
		goto k
	}
	S = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	av = m.G24
	aw = m.G23
	if R == 1 {
		goto v
	}
	i = av
w:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		g = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	g = i
l:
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
	if h == 0 {
		k = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		k = g
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
n:
	H = (2 - l2) & 3
	if H == 0 {
		A = l2
		goto x
	}
	y = l2
	z = b + 72 + l2<<2
	I = H
y:
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if ao == 0 {
		j = y
		goto a
	}
	J = y + 1
	K = I + -1
	if K != 0 {
		y = J
		z = z + 4
		I = K
		goto y
	}
	A = J
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = A
	f = b + 72 + A<<2
z:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if ap == 0 {
		j = e
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aq != 0 {
		goto A
	}
	j = e + 1
	goto a
o:
	x = 0
	am = m.G1
	an = Fn2040(m, l3, C, b+56, x, b+72, l2, l, am+82777, x)
	a = m.M
	if an < x {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	ah = m.G1
	ai = Fn2040(m, l3, C, b+56, u, b+72, l2, l, ah+82777, u)
	a = m.M
	if ai < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ar == 0 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if as == 0 {
		goto s
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto z
	}
	goto e
f:
	V = m.G1
	Fn1902(m, V+82645, 471, V+1577)
	a = m.M
	g = 0
	goto l
u:
	if 1073741823 < o {
		goto f
	}
	U = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
v:
	i = aw
	goto w
}
func Fn2119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ai, b, aj, w, x, D, y, ak, al, f, l, am, an, ao, n int32
	var E, i, F, ap, z, aq, j, G, o, ar, as, at, H, I, J, au int32
	var av, aw, K, e, ax, L, ay, N, az, aA, g, O, P, c, Q, R int32
	var S, T, A, aB, U, V, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, p, aN, B, q, W, d, X, aO, aP, aQ, Y, r, Z, aa, ab int32
	var ac, ad, s, t, u, ae, h, v, af, ag, ah, k int32
	var aR int64
	_, _ = ao, at
	C = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	aj = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == C {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 92987
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+102398, b)
	a = m.M
a:
	ah = m.G1
	Fn1902(m, ah+92911, 479, ah+1577)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		k = h
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		k = h
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = h
	goto b
d:
	Fn1872(m, t)
	a = m.M
	Fn1872(m, u)
	a = m.M
	Fn1872(m, s)
	a = m.M
	ae = m.G1
	Fn1902(m, ae+92911, 480, ae+1577)
	a = m.M
	h = 0
	goto c
j:
	ad = 0
	s = ac
	t = ad
	u = ad
	goto d
k:
	ac = 0
	goto j
e:
	ax = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[26])))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if N == 0 {
		goto r
	}
	az = m.T0[N].(func(*base.Module, int32, int32) int32)(m, i, L)
	a = m.M
	g = az
s:
	if g != 0 {
		goto t
	}
	O = 0
	s = O
	t = e
	u = O
	goto d
u:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto v
	}
	au = m.G17
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, J, av)
	a = m.M
	if aw == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	K = Fn1905(m, z)
	a = m.M
	if K == 0 {
		goto k
	}
	e = K
	goto e
w:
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
f:
	F = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17])))
	z = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25])))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ap, z, aq)
	a = m.M
	if j == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = j
	goto e
h:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	i = n
	goto f
i:
	y = 0
	ak = m.G1
	al = Fn2040(m, l3, l1+l2<<2, b+64, y, b+60, l2, w, ak+92987, y)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al < y {
		goto w
	}
	if l2 != 0 {
		i = f
		goto f
	}
	if f != 0 {
		i = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92987
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+102398, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto i
r:
	aA = m.Env.PyObject_GetAttr(m, i, L)
	a = m.M
	g = aA
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	c = Fn1895(m, e, b+68, -2147483647, P)
	a = m.M
	if c == 0 {
		s = 0
		t = e
		u = g
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G11
	if A != aB {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto A
	}
	d = c
g:
	X = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = Fn2044(m, b+64, 3, aQ+12, Y<<25>>31+int32(uint32(Y)>>2)&7)
	a = m.M
	if r != 0 {
		goto B
	}
	Z = 0
	s = Z
	t = Z
	u = d
	goto d
n:
	if 1073741823 < B {
		d = q
		goto g
	}
	W = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		d = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = q
	goto g
z:
	aC = m.G25
	if A != aC {
		goto C
	}
	aD = m.G25
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+44))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = aF
o:
	if p == 0 {
		ac = c
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aN
	q = p
	goto n
A:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	B = V
	q = c
	goto n
C:
	aG = m.G22
	if A == aG {
		aH = m.G22
		aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
		aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aJ
		goto o
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[27])))
	aM = m.Env.PyObject_Format(m, c, aL)
	a = m.M
	p = aM
	goto o
B:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		h = r
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = r
	goto c
}
func Fn2318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, af, b, ag, s, t, y, ah, ai, f, o, aj, ak, al, p, z int32
	var c, am, an, ao, ap, A, q, aq, ar, as, B, C, D, at, u, au int32
	var j, E, F, av, aw, ax, G, d, ay, H, az, I, aA, aB, e, r int32
	var J, aC, aD, v, w, K, L, N, O, g, k, P, Q, R, l, S int32
	var T, U, V, W, X, Y, Z, aa, ab, aE, h, i, ac, ad, ae, n int32
	var aF int64
	_, _ = al, as
	x = 0
	af = m.G0
	b = af - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ag = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	if l3 == x {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 26898
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 102944
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, q+102398, b)
	a = m.M
b:
	ae = m.G1
	Fn2173(m, ae+26875, 147, ae+1168)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	if i == 0 {
		n = h
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		n = h
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = h
	goto c
e:
	D = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[31])))
	u = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	au = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, at, u, au)
	a = m.M
	if j == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		d = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	d = j
j:
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if I == 0 {
		goto r
	}
	aA = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	e = aA
s:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto t
	}
	if 1073741823 < r {
		goto k
	}
	J = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = m.G28
	if aC == aD {
		goto u
	}
	g = 0
	k = e
	P = b + 60
	Q = -2147483648
v:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	l = Fn2169(m, k, P, Q)
	a = m.M
	if g == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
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
	if l == 0 {
		goto a
	}
	W = 0
	Fn2210(m, l, W, W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y == 0 {
		aa = l
		goto m
	}
a:
	ab = m.G1
	Fn2173(m, ab+26875, 150, ab+1168)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = 0
	i = aE
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	h = c
	i = c
	goto d
x:
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if an&1 == 0 {
		goto e
	}
	ao = m.G23
	if c == ao {
		goto e
	}
	ap = m.G24
	if c == ap {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A <= 1073741823 {
		goto w
	}
	h = c
	i = c
	goto d
h:
	if l2 != 1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto g
i:
	ah = m.G1
	ai = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, s, ah+26898)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai < 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 26898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+102398, b+32)
	a = m.M
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto i
q:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto A
	}
	av = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, F, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	G = Fn2176(m, u)
	a = m.M
	if G == 0 {
		goto a
	}
	d = G
	goto j
r:
	aB = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	e = aB
	goto s
m:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
t:
	if 1073741823 < r {
		goto a
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto a
	}
	aa = d
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
C:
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
	g = w
	k = v
	P = b + 56
	Q = 1
	goto v
}
func Fn2325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, aj, r, s, A, ak, al, f, l, am, an, ao, n, B int32
	var e, C, ap, aq, ar, D, E, o, as, at, au, F, G, H, av, t int32
	var aw, i, I, J, ax, ay, az, K, c, aA, L, aB, N, aC, aD, d int32
	var p, O, aE, aF, u, v, P, Q, R, S, g, j, T, U, V, k int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, w, aG, x, y, q, ag int32
	var ah, h int32
	var aH int64
	_, _ = ao, au
	z = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	aj = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == z {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 27370
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+102398, b)
	a = m.M
b:
	ah = m.G1
	Fn2173(m, ah+27347, 163, ah+1168)
	a = m.M
	h = 0
c:
	m.G0 = b + 64
	return h
h:
	if 1073741823 < y {
		h = q
		goto c
	}
	ag = y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		h = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = q
	goto c
p:
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
	t = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[32])))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, av, t, aw)
	a = m.M
	if i == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		c = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	c = i
i:
	aA = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[34])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if N == 0 {
		goto r
	}
	aC = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	d = aC
s:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto t
	}
	if 1073741823 < p {
		goto j
	}
	O = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = m.G28
	if aE == aF {
		goto u
	}
	g = 0
	j = d
	T = b + 60
	U = -2147483648
v:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	k = Fn2169(m, j, T, U)
	a = m.M
	if g == V {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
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
	if k == 0 {
		goto a
	}
	aa = 0
	Fn2210(m, k, aa, aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac == 0 {
		ae = k
		goto l
	}
a:
	af = m.G1
	Fn2173(m, af+27347, 166, af+1168)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w != 0 {
		goto w
	}
	h = 0
	goto c
x:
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
e:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = m.G22
	if C == ap {
		goto y
	}
	aq = m.G22
	ar = m.Env.PyType_IsSubtype(m, C, aq)
	a = m.M
	if ar == 0 {
		goto p
	}
y:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		h = e
		goto c
	}
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	x = e
	y = E
	q = e
	goto h
f:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	e = n
	goto e
g:
	ak = m.G1
	al = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, r, ak+27370)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < 0 {
		goto x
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 27370
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+102398, b+32)
	a = m.M
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
q:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto B
	}
	ax = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, J, ay)
	a = m.M
	if az == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	K = Fn2176(m, t)
	a = m.M
	if K == 0 {
		goto a
	}
	c = K
	goto i
r:
	aD = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	d = aD
	goto s
l:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto a
t:
	if 1073741823 < p {
		goto a
	}
	ad = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto a
	}
	ae = c
	goto l
u:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
D:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	g = v
	j = u
	T = b + 56
	U = 1
	goto v
w:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	x = w
	y = aG
	q = 0
	goto h
}
func Fn2611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, af, n, ag, f, A, B, ah, ai, aj, C, c, D, ak, o, al int32
	var g, E, F, am, an, ao, G, b, h, ap, H, aq, ar, as, p, at int32
	var au, I, av, aw, J, ax, l, q, K, L, N, O, i, ay, P, r int32
	var s, t, az, aA, u, Q, aB, v, aC, aD, R, aE, aF, aG, aH, aI int32
	var aJ, aK, S, aL, aM, T, aN, w, aO, aP, aQ, aR, aS, U, aT, aU int32
	var aV, aW, aX, aY, V, aZ, a0, a1, a2, a3, a4, W, x, a5, a6, e int32
	var X, d, Y, Z, aa, ab, y, ac, ad, ae int32
	var a7, a8, j, k float64
	z = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, af, n, ag)
	a = m.M
	if f == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		c = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	c = f
h:
	D = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[35])))
	o = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[37])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ak, o, al)
	a = m.M
	if g == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		b = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
	b = g
i:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = m.G22
	if h != ap {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = m.G22
	if H != aq {
		goto q
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ar = m.G23
	if base.F64_ne(a8, a7) != 0 {
		goto a
	}
	d = ar
b:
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
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	return d
l:
	Fn2513(m, ac)
	a = m.M
	Fn2513(m, ad)
	a = m.M
	ae = m.G1
	Fn2524(m, ae+39677, 79, ae+2089)
	a = m.M
	return 0
d:
	ac = y
	ad = 0
	goto l
m:
	y = 0
	goto d
n:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto r
	}
	ah = m.G17
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_GivenExceptionMatches(m, B, ai)
	a = m.M
	if aj == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	C = Fn2548(m, n)
	a = m.M
	if C == 0 {
		goto m
	}
	c = C
	goto h
o:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto s
	}
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, F, an)
	a = m.M
	if ao == 0 {
		y = c
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	G = Fn2548(m, o)
	a = m.M
	if G == 0 {
		y = c
		goto d
	}
	b = G
	goto i
e:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
	d = e
	goto b
f:
	a6 = m.G24
	e = a6
	goto e
g:
	a5 = m.G23
	if x == 0 {
		e = a5
		goto e
	}
	goto f
c:
	W = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if W == 0 {
		ac = c
		ad = b
		goto l
	}
	d = W
	goto b
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = a3 - a4
	goto g
u:
	aX = m.G26
	if h != aX {
		goto c
	}
	aY = m.G23
	if c == b {
		d = aY
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = m.G26
	if V != aZ {
		goto v
	}
	a0 = Fn2613(m, c, b)
	a = m.M
	d = a0
	goto b
w:
	aV = m.G26
	if T != aV {
		goto c
	}
	aW = Fn2612(m, c, b)
	a = m.M
	d = aW
	goto b
a:
	aU = m.G24
	d = aU
	goto b
p:
	av = m.G25
	if h != av {
		goto x
	}
	aw = m.G23
	if c == b {
		d = aw
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = m.G25
	if J != ax {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != q {
		goto z
	}
	i = int32(uint32(l) >> 3)
A:
	ay = m.G23
	if i == 0 {
		e = ay
		goto e
	}
	if i == 1 {
		goto t
	}
	P = i<<2 + 8
	r = c + P
	s = i
	t = b + P
B:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	u = az - aA
	if uint32(s) < 2 {
		x = u
		goto g
	}
	Q = -4
	if u == 0 {
		r = r + Q
		s = s + -1
		t = t + Q
		goto B
	}
	x = u
	goto g
q:
	as = m.G25
	if H != as {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(p) {
		goto C
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = m.G23
	if base.F64_ne(j, base.F64_convert_i32_s(at*(1-p&3))) != 0 {
		goto a
	}
	d = au
	goto b
C:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(j)<<1) {
		goto a
	}
	I = p & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto D
	}
	if 1 < uint32(I) {
		goto a
	}
	if base.F64_lt(j, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto a
D:
	if I == 0 {
		goto a
	}
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto a
x:
	aE = m.G11
	if h != aE {
		goto E
	}
	aF = m.G23
	if c == b {
		d = aF
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = m.G11
	if aG != aH {
		goto c
	}
	aI = m.G24
	aJ = m.G23
	aK = m.Env.PyUnicode_Equal(m, c, b)
	a = m.M
	if aK != 0 {
		goto F
	}
	S = aI
G:
	d = S
	goto b
y:
	aB = m.G22
	if J != aB {
		goto c
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(v) {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = m.G23
	if base.F64_ne(k, base.F64_convert_i32_s(aC*(1-v&3))) != 0 {
		goto a
	}
	d = aD
	goto b
z:
	K = 3
	L = l & K
	if L != q&K {
		goto f
	}
	N = 3
	O = int32(uint32(l) >> (uint(N) % 32))
	if base.B2i32(O-int32(uint32(q)>>(uint(N)%32)) != 0)&base.B2i32(L != 1) != 0 {
		goto f
	}
	i = O
	goto A
H:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(k)<<1) {
		goto a
	}
	R = v & 3
	if base.F64_ge(k, float64(0)) == 0 {
		goto I
	}
	if 1 < uint32(R) {
		goto a
	}
	if base.F64_lt(k, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto c
I:
	if R == 0 {
		goto a
	}
	if base.F64_gt(k, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto a
E:
	aL = m.G10
	if h != aL {
		goto u
	}
	aM = m.G23
	if c == b {
		d = aM
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = m.G10
	if T != aN {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != aO {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aP != aQ {
		goto a
	}
	aR = m.G23
	if w == 1 {
		d = aR
		goto b
	}
	aS = m.G23
	U = 16
	aT = m.Env.Memcmp(m, c+U, b+U, w)
	a = m.M
	if aT == 0 {
		d = aS
		goto b
	}
	goto a
F:
	S = aJ
	goto G
v:
	a1 = m.G10
	if V != a1 {
		goto c
	}
	a2 = Fn2614(m, c, b)
	a = m.M
	d = a2
	goto b
}
func Fn2894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, z, ap, r, k, aq, ar, g, as, A, at, B, s, C, au int32
	var D, av, E, aw, l, ax, F, ay, t, n, az, aA, aB, G, H, o int32
	var I, J, K, u, v, L, aC, w, aD, h, N, O, aE, aF, aG, P int32
	var d, aH, aI, x, y, Q, R, S, T, e, c, U, V, W, aJ, f int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, i, p, ak int32
	var al, q, am, an, j int32
	var aK int64
	_ = aB
	ao = m.G0
	b = ao - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	z = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	if l3 == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r <= -1 {
		goto a
	}
	if r == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	k = 0
	aq = m.G1
	ar = Fn2834(m, l3, l1+l2<<2, b+32, k, b+24, k, r, aq+69872, k)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ar < k {
		goto p
	}
	if g != 0 {
		s = g
		goto q
	}
	as = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < A {
		goto r
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = A + 1
r:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	s = B
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C != 0 {
		u = s
		v = C
		goto j
	}
	au = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < D {
		goto s
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = D + 1
s:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	u = s
	v = E
j:
	L = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[40])))
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[41])))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aC, w, aD)
	a = m.M
	if h == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		d = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	d = h
k:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = m.G28
	if aH == aI {
		goto u
	}
	e = d
	c = 0
	U = b + 32 | 4
	V = -2147483648
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	W = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	f = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	if f == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
x:
	Y = m.Env.PyObject_Vectorcall(m, e, U, V, f)
	a = m.M
	if c == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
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
	if Y == 0 {
		goto b
	}
	i = Y
y:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q == 0 {
		j = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		j = i
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = i
c:
	m.G0 = b + 48
	return j
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	K = m.G1
	Fn2729(m, K+69846, 1699, K+2572)
	a = m.M
	j = 0
	goto c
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
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 69872
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+102398, b)
	a = m.M
	goto a
h:
	if l2 != 0 {
		goto i
	}
	aw = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(aw)))
	if l < 1073741824 {
		goto z
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
n:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = t
	v = t
	goto j
z:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if l == 1073741823 {
		goto n
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = l + 2
	goto n
b:
	aj = m.G1
	Fn2729(m, aj+69846, 1700, aj+2572)
	a = m.M
	i = 0
	goto y
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto A
	}
	aE = m.G17
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, O, aF)
	a = m.M
	if aG == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	P = Fn2745(m, w)
	a = m.M
	if P == 0 {
		goto b
	}
	d = P
	goto k
u:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
B:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
C:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	e = x
	c = y
	U = b + 32
	V = 1
	goto v
w:
	if c == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn2903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, z, ap, r, k, aq, ar, g, as, A, at, B, s, C, au int32
	var D, av, E, aw, l, ax, F, ay, t, n, az, aA, aB, G, H, o int32
	var I, J, K, u, v, L, aC, w, aD, h, N, O, aE, aF, aG, P int32
	var d, aH, aI, x, y, Q, R, S, T, e, c, U, V, W, aJ, f int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, i, p, ak int32
	var al, q, am, an, j int32
	var aK int64
	_ = aB
	ao = m.G0
	b = ao - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	z = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	if l3 == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r <= -1 {
		goto a
	}
	if r == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	k = 0
	aq = m.G1
	ar = Fn2834(m, l3, l1+l2<<2, b+32, k, b+24, k, r, aq+68652, k)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ar < k {
		goto p
	}
	if g != 0 {
		s = g
		goto q
	}
	as = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < A {
		goto r
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = A + 1
r:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	s = B
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C != 0 {
		u = s
		v = C
		goto j
	}
	au = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < D {
		goto s
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = D + 1
s:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	u = s
	v = E
j:
	L = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[40])))
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[41])))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aC, w, aD)
	a = m.M
	if h == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		d = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	d = h
k:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = m.G28
	if aH == aI {
		goto u
	}
	e = d
	c = 0
	U = b + 32 | 4
	V = -2147483648
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	W = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	f = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	if f == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
x:
	Y = m.Env.PyObject_Vectorcall(m, e, U, V, f)
	a = m.M
	if c == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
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
	if Y == 0 {
		goto b
	}
	i = Y
y:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q == 0 {
		j = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		j = i
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = i
c:
	m.G0 = b + 48
	return j
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	K = m.G1
	Fn2729(m, K+68626, 2167, K+2572)
	a = m.M
	j = 0
	goto c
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
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68652
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+102398, b)
	a = m.M
	goto a
h:
	if l2 != 0 {
		goto i
	}
	aw = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(aw)))
	if l < 1073741824 {
		goto z
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
n:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = t
	v = t
	goto j
z:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if l == 1073741823 {
		goto n
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = l + 2
	goto n
b:
	aj = m.G1
	Fn2729(m, aj+68626, 2168, aj+2572)
	a = m.M
	i = 0
	goto y
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto A
	}
	aE = m.G17
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, O, aF)
	a = m.M
	if aG == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	P = Fn2745(m, w)
	a = m.M
	if P == 0 {
		goto b
	}
	d = P
	goto k
u:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
B:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
C:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	e = x
	c = y
	U = b + 32
	V = 1
	goto v
w:
	if c == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, i, b, az, aA, N, aB, aC, aD, B, O, aE, aF, n, aG, aH int32
	var aI, aJ, o, aK, aL, P, Q, aM, aN, aO, aP, aQ, c, C, R, aR int32
	var aS, S, T, U, r, aT, V, aU, s, t, D, u, W, X, Y, Z int32
	var aa, ab, aV, aW, p, d, j, k, e, aX, aY, ac, aZ, E, ad, F int32
	var ae, af, G, H, ag, ah, a0, a1, a2, l, ai, aj, ak, al, am, I int32
	var v, an, J, w, ao, ap, q, a3, a4, K, aq, f, g, h, L, a5 int32
	var ar, x, as, at, au, a6, av, y, aw, ax, z, A int32
	ay = m.G0
	i = ay - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch az {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
		A = 0
	}
f:
	m.G0 = i + 16
	return A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2757(m, l0)
	a = m.M
	A = z
	goto f
u:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		av = q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = a6
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	A = av
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	A = aq
	goto f
a:
	Fn2714(m, h)
	a = m.M
	Fn2714(m, f)
	a = m.M
	L = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a5 == L {
		z = L
		goto c
	}
	ar = m.G1
	Fn2960(m)
	a = m.M
	Fn2729(m, ar+20580, g, ar+2572)
	a = m.M
	z = L
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if w == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if a4&4 == 0 {
		goto u
	}
	K = 0
	aq = Fn2829(m, q, K, K)
	a = m.M
	if aq != 0 {
		goto w
	}
	f = v
	g = 5021
	h = K
	goto a
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		z = ak
		goto c
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	z = am
	goto c
x:
	ag = m.T0[j].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ag != 0 {
		I = p
		v = d
		an = ag
		J = j
		goto j
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		l = d
		goto d
	}
	a0 = m.G30
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = Fn2768(m, ah, a1)
	a = m.M
	if a2 != 0 {
		goto y
	}
	f = d
	g = 5019
	h = 0
	goto a
l:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aX != aY {
		goto z
	}
	if ac <= k {
		l = e
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(aZ+k<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if ad < 1073741824 {
		af = ad
		G = E
		goto m
	}
	H = E
n:
	I = k + 1
	v = e
	an = H
	J = 0
	goto j
e:
	if j != 0 {
		goto x
	}
	k = p
	e = d
	goto l
o:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = aW
	d = ab
	j = aV
	goto e
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	if l2 != 0 {
		ab = Z
		goto o
	}
	f = Z
	g = 5023
	h = aa
	goto a
s:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	if l2 != 0 {
		ab = X
		goto o
	}
	f = X
	g = 5021
	h = Y
	goto a
r:
	aA = m.G5
	if l2 == aA {
		goto A
	}
	N = 0
	if l2 == N {
		goto B
	}
	aB = m.G1
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+26685)
	a = m.M
B:
	f = N
	g = 5017
	h = 0
	goto a
A:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aE = m.G9
	aF = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[45])))
	if O == aE {
		goto C
	}
	aG = m.G33
	if O != aG {
		goto D
	}
C:
	aH = m.Env.PyDict_GetItemRef(m, B, n, i+12)
	a = m.M
	if aH != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if aJ&4 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	o = m.Env.PyTuple_Pack(m, int32(1), i)
	a = m.M
	if o == 0 {
		goto b
	}
	aK = m.G31
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetObject(m, aL, o)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = aM
p:
	C = 5019
	if c != 0 {
		goto F
	}
	f = 0
	g = C
	h = 0
	goto a
D:
	aQ = m.Env.PyObject_GetItem(m, B, n)
	a = m.M
	c = aQ
	goto p
b:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = aP
	goto p
E:
	aN = m.G31
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetObject(m, aO, n)
	a = m.M
	goto b
F:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = m.G12
	if R == aR {
		goto G
	}
	aS = m.G29
	if R != aS {
		goto H
	}
G:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto I
	}
	k = 0
	e = c
	goto l
q:
	if 1073741823 < D {
		p = s
		d = t
		j = u
		goto e
	}
	W = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		p = s
		d = t
		j = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = s
	d = t
	j = u
	goto e
H:
	r = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if r != 0 {
		goto J
	}
	f = 0
	g = C
	h = c
	goto a
I:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = 0
	s = U
	t = c
	D = T
	u = U
	goto q
J:
	aT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	if V == 0 {
		f = r
		g = C
		h = c
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	s = -1
	t = r
	D = aU
	u = V
	goto q
m:
	*(*int32)(unsafe.Add(a, uint32(G))) = af + 1
	H = G
	goto n
z:
	if ac <= k {
		l = e
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+k<<2+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		H = F
		goto n
	}
	af = ae
	G = F
	goto m
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	l = d
	goto d
}
func Fn3294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, u, v, z, an, ao, e, o, ap, aq, ar, p, A int32
	var c, as, B, at, C, au, q, av, aw, ax, D, E, ay, f, F, az int32
	var w, aA, j, G, H, aB, aC, aD, I, i, J, K, L, N, aE, O int32
	var aF, P, aG, aH, d, Q, aI, aJ, g, r, R, aK, S, aL, T, aM int32
	var aN, U, V, W, X, Y, Z, aa, ab, s, t, ac, ad, ae, af, h int32
	var ag, x, ah, k, l, ai, aj, ak, n int32
	var aO int64
	_, _ = ar, ax
	y = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	am = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 64237
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 102944
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+102398, b)
	a = m.M
a:
	ak = m.G1
	Fn3161(m, ak+64204, 333, ak+811)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	if f != 0 {
		goto p
	}
	h = 335
b:
	ag = m.G1
	Fn3161(m, ag+64204, h, ag+811)
	a = m.M
	x = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == x {
		n = x
		goto c
	}
	k = x
	l = ah
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		n = k
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = k
	goto c
q:
	ay = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	f = ay
	goto h
r:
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
e:
	as = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[47])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if C == 0 {
		goto q
	}
	au = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	f = au
	goto h
f:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	c = p
	goto e
g:
	an = m.G1
	ao = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, u, an+64237)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao < 0 {
		goto r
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 64237
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+102398, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
p:
	F = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[48])))
	w = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[49])))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, az, w, aA)
	a = m.M
	if j == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		i = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	i = j
j:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if f != i {
		goto d
	}
	aE = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[50])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if P == 0 {
		goto v
	}
	aG = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	d = aG
w:
	Q = 336
	if d == 0 {
		h = Q
		goto b
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[51])))
	g = m.Env.PyBytes_Join(m, aJ, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto x
	}
	if 1073741823 < r {
		goto m
	}
	R = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[47])))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+76))
	if T == 0 {
		goto y
	}
	aM = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, g)
	a = m.M
	U = aM
z:
	if 0 <= U {
		goto A
	}
	s = g
	t = 336
B:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		h = t
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		h = t
		goto b
	}
	ae = s
	af = t
C:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	h = af
	goto b
u:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto D
	}
	aB = m.G17
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, H, aC)
	a = m.M
	if aD == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	I = Fn3164(m, w)
	a = m.M
	if I != 0 {
		i = I
		goto j
	}
E:
	s = f
	t = 335
	goto B
x:
	if 1073741823 < r {
		h = Q
		goto b
	}
	aa = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	ab = 336
	if aa != 0 {
		h = ab
		goto b
	}
	ae = d
	af = ab
	goto C
d:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		k = X
		l = c
		goto i
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	k = Z
	l = c
	goto i
v:
	aH = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	d = aH
	goto w
y:
	aN = m.Env.PyObject_SetAttr(m, c, S, g)
	a = m.M
	U = aN
	goto z
A:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
}
func Fn3533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, z, ae, k, A, q, B, r, C, af, ag, s, D, t, E int32
	var l, ah, ai, aj, ak, al, F, u, v, G, am, H, I, w, e, f int32
	var an, ao, ap, aq, J, g, c, x, K, y, ar, as, d, L, at, au int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, n, av, aw int32
	var ax, o, Y, Z, p, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 8991
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+102398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn3449(m, ac+8979, 217, ac+2393)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 8991
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+102398, b+32)
	a = m.M
	goto b
q:
	i = e + 2
	goto a
r:
	i = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		y = x
		goto s
	}
	K = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	y = K
s:
	ar = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	as = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54])))
	if d == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
u:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[55])))
	N = m.Env.PyObject_VectorcallMethod(m, au, b+64, int32(-2147483646), d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if N == 0 {
		goto f
	}
	h = N
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
m:
	F = (2 - l2) & 3
	if F == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 56 + l2<<2
	G = F
x:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		i = u
		goto a
	}
	H = u + 1
	I = G + -1
	if I != 0 {
		u = H
		v = v + 4
		G = I
		goto x
	}
	w = H
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = w
	f = b + 56 + w<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an == 0 {
		i = e
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ao != 0 {
		goto z
	}
	i = e + 1
	goto a
n:
	ak = m.G1
	al = Fn3504(m, l3, A, b+64, b+56, l2, k, ak+8991)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	af = m.G1
	ag = Fn3504(m, l3, A, b+64, b+56, l2, k, af+8991)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aq == 0 {
		goto r
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn3449(m, T+8979, 223, T+2393)
	a = m.M
	h = 0
	goto v
t:
	if 1073741823 < y {
		goto f
	}
	S = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn3540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, A, ag, k, B, t, C, u, D, ah, ai, v, E, w, F int32
	var l, aj, ak, al, am, an, G, x, y, H, ao, I, J, z, f, g int32
	var ap, aq, ar, as, K, d, n, c, at, L, au, N, av, aw, O, o int32
	var P, Q, R, S, T, U, V, h, W, X, e, p, Y, Z, i, q int32
	var ax, ay, az, r, aa, ab, s, ac, ad, ae, j int32
	var aA int64
	_, _ = al, az
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aA = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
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
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto j
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 8361
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+102398, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ae = m.G1
	Fn3449(m, ae+8301, 286, ae+2393)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 8361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21592
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+102398, b+32)
	a = m.M
	goto b
q:
	i = f + 2
	goto a
r:
	i = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = 0
	c = m.Env.PyList_New(m, n)
	a = m.M
	if c == n {
		goto s
	}
	at = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[58])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(au)+76))
	if N == 0 {
		goto t
	}
	av = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, L, c)
	a = m.M
	O = av
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if O < 0 {
		goto v
	}
	if 1073741823 < o {
		goto k
	}
	P = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
g:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		e = h
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		e = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = h
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		j = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = e
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = e
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if ao == 0 {
		i = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto x
	}
	z = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
y:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap == 0 {
		i = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aq != 0 {
		goto z
	}
	i = f + 1
	goto a
n:
	am = m.G1
	an = Fn3504(m, l3, B, b+56, b+72, l2, k, am+8361)
	a = m.M
	if an < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ah = m.G1
	ai = Fn3504(m, l3, B, b+56, b+72, l2, k, ah+8361)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
z:
	ar = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ar == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if as == 0 {
		goto r
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto y
	}
	goto e
s:
	V = m.G1
	Fn3449(m, V+8301, 287, V+2393)
	a = m.M
	if d == 0 {
		e = n
		goto h
	}
	h = n
	goto g
t:
	aw = m.Env.PyObject_SetAttr(m, d, L, c)
	a = m.M
	O = aw
	goto u
v:
	if 1073741823 < o {
		goto m
	}
	T = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	U = m.G1
	Fn3449(m, U+8301, 287, U+2393)
	a = m.M
	h = 0
	goto g
}
func Fn3544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, A, ag, k, B, t, C, u, D, ah, ai, v, E, w, F int32
	var l, aj, ak, al, am, an, G, x, y, H, ao, I, J, z, f, g int32
	var ap, aq, ar, as, K, d, n, c, at, L, au, N, av, aw, O, o int32
	var P, Q, R, S, T, U, V, h, W, X, e, p, Y, Z, i, q int32
	var ax, ay, az, r, aa, ab, s, ac, ad, ae, j int32
	var aA int64
	_, _ = al, az
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aA = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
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
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto j
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 8361
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+102398, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ae = m.G1
	Fn3449(m, ae+8327, 302, ae+2393)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 8361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21592
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+102398, b+32)
	a = m.M
	goto b
q:
	i = f + 2
	goto a
r:
	i = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = 0
	c = m.Env.PyList_New(m, n)
	a = m.M
	if c == n {
		goto s
	}
	at = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[58])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(au)+76))
	if N == 0 {
		goto t
	}
	av = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, L, c)
	a = m.M
	O = av
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if O < 0 {
		goto v
	}
	if 1073741823 < o {
		goto k
	}
	P = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
g:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		e = h
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		e = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = h
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		j = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = e
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = e
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if ao == 0 {
		i = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto x
	}
	z = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
y:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap == 0 {
		i = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aq != 0 {
		goto z
	}
	i = f + 1
	goto a
n:
	am = m.G1
	an = Fn3504(m, l3, B, b+56, b+72, l2, k, am+8361)
	a = m.M
	if an < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ah = m.G1
	ai = Fn3504(m, l3, B, b+56, b+72, l2, k, ah+8361)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
z:
	ar = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ar == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if as == 0 {
		goto r
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto y
	}
	goto e
s:
	V = m.G1
	Fn3449(m, V+8327, 303, V+2393)
	a = m.M
	if d == 0 {
		e = n
		goto h
	}
	h = n
	goto g
t:
	aw = m.Env.PyObject_SetAttr(m, d, L, c)
	a = m.M
	O = aw
	goto u
v:
	if 1073741823 < o {
		goto m
	}
	T = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	U = m.G1
	Fn3449(m, U+8327, 303, U+2393)
	a = m.M
	h = 0
	goto g
}
func Fn3556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, z, ae, k, A, q, B, r, C, af, ag, s, D, t, E int32
	var l, ah, ai, aj, ak, al, F, u, v, G, am, H, I, w, e, f int32
	var an, ao, ap, aq, J, g, c, x, K, y, ar, as, d, L, at, au int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, n, av, aw int32
	var ax, o, Y, Z, p, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 8991
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+102398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn3449(m, ac+8947, 357, ac+2393)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 8991
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+102398, b+32)
	a = m.M
	goto b
q:
	i = e + 2
	goto a
r:
	i = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		y = x
		goto s
	}
	K = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	y = K
s:
	ar = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	as = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54])))
	if d == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
u:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[55])))
	N = m.Env.PyObject_VectorcallMethod(m, au, b+64, int32(-2147483646), d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if N == 0 {
		goto f
	}
	h = N
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
m:
	F = (2 - l2) & 3
	if F == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 56 + l2<<2
	G = F
x:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		i = u
		goto a
	}
	H = u + 1
	I = G + -1
	if I != 0 {
		u = H
		v = v + 4
		G = I
		goto x
	}
	w = H
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = w
	f = b + 56 + w<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an == 0 {
		i = e
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ao != 0 {
		goto z
	}
	i = e + 1
	goto a
n:
	ak = m.G1
	al = Fn3504(m, l3, A, b+64, b+56, l2, k, ak+8991)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	af = m.G1
	ag = Fn3504(m, l3, A, b+64, b+56, l2, k, af+8991)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aq == 0 {
		goto r
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn3449(m, T+8947, 363, T+2393)
	a = m.M
	h = 0
	goto v
t:
	if 1073741823 < y {
		goto f
	}
	S = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn4005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, k, y, q, z, r, A, af, ag, s, B, t, C int32
	var l, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, c, I, g, ar, J, as, K, at, au, f, av int32
	var aw, L, N, O, P, Q, R, S, T, h, U, V, W, X, i, n int32
	var ax, ay, az, o, Y, Z, p, aa, ab, ac, j int32
	var aA int64
	_, _ = aj, az
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	aA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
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
	y = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 26362
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+102398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn3936(m, ac+26349, 70, ac+2554)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 26362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+102398, b+32)
	a = m.M
	goto b
q:
	i = d + 2
	goto a
r:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ar = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[61])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if K == 0 {
		goto t
	}
	at = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	f = at
u:
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, aw, b+64, int32(-2147483645), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if L == 0 {
		goto f
	}
	h = L
w:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto x
	}
	u = l2
	v = b + 56 + l2<<2
	E = D
y:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		i = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto y
	}
	w = F
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 56 + w<<2
z:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto A
	}
	i = d + 1
	goto a
n:
	ak = m.G1
	al = Fn3991(m, l3, y, b+64, b+56, l2, k, ak+26362)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	af = m.G1
	ag = Fn3991(m, l3, y, b+64, b+56, l2, k, af+26362)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto i
A:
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
		goto z
	}
	goto e
t:
	au = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	f = au
	goto u
f:
	T = m.G1
	Fn3936(m, T+26349, 71, T+2554)
	a = m.M
	h = 0
	goto w
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn4633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, s, t, y, al, z, am, e, n, an, ao, ap, o int32
	var A, h, B, aq, u, ar, i, C, p, as, at, au, D, E, F, av int32
	var aw, ax, G, d, ay, H, az, I, aA, aB, c, q, J, aC, K, aD int32
	var L, aE, aF, f, aG, aH, v, w, N, O, P, Q, g, j, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k, r, ag int32
	var ah, ai, l int32
	var aI int64
	_, _ = ap, au
	x = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ak = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 43630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+102398, b)
	a = m.M
b:
	ai = m.G1
	Fn4423(m, ai+43623, 665, ai+2220)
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
	Fn4423(m, af+43623, 666, af+2220)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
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
	K = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[67])))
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
	aH = m.G28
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
	U = Fn4448(m, j, R, S, T)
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
	av = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, F, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	G = Fn4447(m, u)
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
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	u = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aq, u, ar)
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
	al = m.G1
	z = 0
	am = Fn4566(m, l3, l1+l2<<2, b+56, b+52, l2, s, al+43630, z)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < z {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 43630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+102398, b+32)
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
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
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
	g = w
	j = v
	R = b + 56
	S = 2
	goto x
}
func Fn4810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, S, b, T, r, s, z, U, V, g, n, W, X, Y, o, A int32
	var c, B, Z, i, aa, ab, p, ac, ad, ae, C, D, t, af, ag, ah int32
	var ai, d, aj, ak, al, am, an, u, E, F, v, ao, j, ap, aq, w int32
	var ar, as, at, au, e, av, aw, ax, ay, az, x, G, H, f, I, J int32
	var aA, aB, k, K, L, N, O, h, q, P, Q, R, l int32
	var aC int64
	_, _ = Y, ae
	y = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	T = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	if l3 == y {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 95666
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, p+102398, b)
	a = m.M
b:
	R = m.G1
	Fn4721(m, R+95611, 16, R+2237)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		l = h
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		l = h
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		l = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = h
	goto c
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	O = m.G1
	Fn4721(m, O+95611, 16, O+2237)
	a = m.M
	h = 0
	goto g
a:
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
	aA = m.G24
	aB = m.G23
	if f != 0 {
		goto t
	}
	k = aA
u:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		h = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	h = k
	goto g
m:
	if v != 0 {
		f = v
		goto a
	}
	ao = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[70])))
	ap = m.G5
	if j != ap {
		goto v
	}
	aq = m.G5
	if c != aq {
		goto e
	}
	f = 1
	goto a
f:
	d = m.Env.PyObject_RichCompare(m, c, i, int32(2))
	a = m.M
	if d == 0 {
		goto d
	}
	aj = m.G23
	if d == aj {
		goto n
	}
	ak = m.G24
	if d == ak {
		goto n
	}
	al = m.G5
	if d != al {
		goto w
	}
n:
	am = m.G23
	u = base.B2i32(d == am)
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto o
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if u < 0 {
		goto d
	}
	v = u
	goto m
y:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = m.G22
	if t == af {
		goto f
	}
	ag = m.G25
	if t != ag {
		goto z
	}
	if c != i {
		goto f
	}
	f = 1
	goto a
A:
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
B:
	Z = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[69])))
	aa = m.G5
	if i != aa {
		goto y
	}
	ab = m.G5
	if c != ab {
		goto f
	}
	f = 1
	goto a
i:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto h
j:
	U = m.G1
	V = Fn4805(m, l3, l1+l2<<2, b+64, b+76, l2, r, U+95666)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < 0 {
		goto A
	}
	if l2 != 0 {
		c = g
		goto h
	}
	if g != 0 {
		c = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 95666
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, n+102398, b+32)
	a = m.M
	goto b
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
z:
	ah = m.G11
	if t != ah {
		goto f
	}
	if c == i {
		f = 1
		goto a
	}
	ai = m.Env.PyUnicode_Equal(m, c, i)
	a = m.M
	v = base.B2i32(ai != 0)
	goto m
w:
	an = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	u = an
	goto x
e:
	e = m.Env.PyObject_RichCompare(m, c, j, int32(2))
	a = m.M
	if e == 0 {
		goto d
	}
	av = m.G23
	if e == av {
		goto p
	}
	aw = m.G24
	if e == aw {
		goto p
	}
	ax = m.G5
	if e != ax {
		goto E
	}
p:
	ay = m.G23
	x = base.B2i32(e == ay)
F:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto q
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if x < 0 {
		goto d
	}
	f = x
	goto a
v:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = m.G22
	if w == ar {
		goto e
	}
	as = m.G25
	if w != as {
		goto G
	}
	if c != j {
		goto e
	}
	f = 1
	goto a
G:
	at = m.G11
	if w != at {
		goto e
	}
	if c == j {
		f = 1
		goto a
	}
	au = m.Env.PyUnicode_Equal(m, c, j)
	a = m.M
	f = base.B2i32(au != 0)
	goto a
E:
	az = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	x = az
	goto F
t:
	k = aB
	goto u
}
func Fn5327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, e, x, f, y, z, A, B, g, C int32
	var h, i, j, d, D, E, c, F, G, H, k, l, n, o, I, p int32
	var q int32
	_ = A
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch s {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = l1
	d = t
e:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+70)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	E = Fn5265(m, d, j, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch E {
	case 0:
		goto f
	case 1:
		o = c
		goto g
	default:
	}
a:
	o = 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = Fn5291(m, I, o, l2)
	a = m.M
	if p != 0 {
		q = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
b:
	q = 0
h:
	m.G0 = b + 16
	return q
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+70)))
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4716
	y = m.G6
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, f+46093, b)
	a = m.M
	goto b
d:
	u = m.G1
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+102600)
	a = m.M
	goto b
i:
	if l1 == 0 {
		goto j
	}
	B = m.G5
	if l1 != B {
		i = l1
		goto k
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G5
	if g != 0 {
		goto l
	}
	h = C
m:
	i = h
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	j = i
	d = e
	goto e
l:
	h = g
	goto m
f:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71])))
	k = 0
	Fn5272(m, c, base.B2i32(G == H), k)
	a = m.M
	if c == k {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn5762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, A, ah, k, B, r, C, s, D, ai, aj, t, E, u, F int32
	var l, ak, al, am, an, ao, G, v, w, H, ap, I, J, x, d, e int32
	var aq, ar, as, at, K, L, au, y, av, z, aw, h, N, O, ax, ay int32
	var az, P, c, aA, Q, R, S, T, U, V, W, aB, f, g, X, Y int32
	var n, Z, aa, i, o, aC, aD, aE, p, ab, ac, q, ad, ae, af, j int32
	var aF int64
	_, _ = am, aE
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	B = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 26388
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	af = m.G1
	Fn5690(m, af+26367, 88, af+1117)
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
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 26388
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+102398, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	L = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[74])))
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[75])))
	aw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, z, aw)
	a = m.M
	if h == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	c = h
j:
	aA = m.Env.PyObject_SetItem(m, c, y, au)
	a = m.M
	if aA < 0 {
		V = c
		goto k
	}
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
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		f = y
		g = S
		goto m
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	f = y
	g = U
m:
	if f == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		j = g
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = g
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
v:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap == 0 {
		i = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto v
	}
	x = I
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
w:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq == 0 {
		i = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ar != 0 {
		goto x
	}
	i = d + 1
	goto a
o:
	an = m.G1
	ao = Fn5735(m, l3, B, b+56, b+72, l2, k, an+26388)
	a = m.M
	if ao < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ai = m.G1
	aj = Fn5735(m, l3, B, b+56, b+72, l2, k, ai+26388)
	a = m.M
	if aj < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
x:
	as = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if at == 0 {
		goto s
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto w
	}
	goto e
k:
	Fn5676(m, V)
	a = m.M
	W = m.G1
	Fn5690(m, W+26367, 89, W+1117)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = aB
	g = 0
	goto m
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto C
	}
	ax = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	P = Fn5692(m, z)
	a = m.M
	if P != 0 {
		c = P
		goto j
	}
D:
	V = 0
	goto k
}
func Fn5769(m *base.Module) int32 {
	a := m.M
	var ac, b, e, ad, ae, l, af, n, ag, o, f, ah, ai, p, q, r int32
	var g, aj, ak, s, h, al, am, t, c, an, ao, ap, aq, ar, u, v int32
	var as, w, x, i, at, au, y, z, av, A, B, aw, C, D, ax, E int32
	var d, ay, az, aA, F, G, aB, H, I, aC, J, aD, K, aE, L, aF int32
	var j, N, O, aG, P, Q, aH, R, aI, S, aJ, T, U, V, W, aK int32
	var aL, X, Y, aM, Z, k, aN, aa, ab int32
	var aO, aP int64
	ac = m.G0
	b = ac - 32
	m.G0 = b
	e = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))) = l
	if l == 0 {
		goto a
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	n = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))) = o
	if o == 0 {
		goto a
	}
	f = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	u = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	w = m.G5
	x = m.Env.PySlice_New(m, as, w, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[98]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[104]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[106]))) = E
	if E == 0 {
		goto a
	}
	d = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	F = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[109]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[111]))) = J
	if J == 0 {
		goto a
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	K = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[113]))) = L
	if L == 0 {
		goto a
	}
	aF = m.G1
	j = m.G5
	N = m.Env.PySlice_New(m, j, j, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[114]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[116]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[118]))) = R
	if R == 0 {
		goto a
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	S = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[120]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[121]))) = W
	if W == 0 {
		goto a
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = m.G1
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[122]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	Z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[124]))) = Z
	if Z == 0 {
		goto a
	}
	k = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aP = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aa = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127]))) = aa
	if aa != 0 {
		ab = 0
		goto b
	}
a:
	ab = -1
b:
	m.G0 = b + 32
	return ab
}
func Fn5907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, ar, b, c, G, u, v, H, w, I, x, J, as, at, K, au int32
	var g, L, y, N, av, O, aw, P, z, ax, h, ay, az, aA, i, Q int32
	var R, A, j, S, T, k, U, B, C, D, V, aB, l, W, E, aC int32
	var X, aD, Y, n, o, aE, F, p, Z, aa, q, ab, ac, r, ad, ae int32
	var af, ag, d, aF, ah, ai, aj, aG, aH, aI, s, ak, al, t, am, an int32
	var ao, ap, aq, e int32
	var aJ, aK int64
	_, _, _ = aA, aF, aI
	f = 0
	ar = m.G0
	b = ar - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == f {
		e = f
		goto a
	}
	G = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 78734
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	ah = d + 4913
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto u
	}
	ai = 3
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto w
	}
	aj = d + 21592
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, d+102398, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aq = m.G1
	Fn5790(m, aq+78311, 28, aq+1713)
	a = m.M
	e = f
a:
	m.G0 = b + 96
	return e
c:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = Fn5909(m, aE, n, o, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= af {
		e = F
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		e = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = F
	goto a
j:
	A = 0
	switch l2 + -1 {
	case 0:
		B = A
		C = A
		goto o
	case 1:
		T = A
		goto p
	case 2:
		goto y
	default:
		goto r
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
k:
	as = m.G1
	at = Fn5908(m, l3, l1+l2<<2, b+64, c, b+80, l2, u, as+78734, 1)
	a = m.M
	if at < 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K != 0 {
		y = K
		goto z
	}
	au = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[119])))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	y = g
z:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		z = N
		goto B
	}
	av = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < O {
		goto C
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = O + 1
C:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	z = P
B:
	if l2 != 0 {
		n = y
		o = z
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ax != 0 {
		n = y
		o = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 102944
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, h+102398, b+32)
	a = m.M
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto k
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto l
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	if B != 0 {
		E = B
		goto H
	}
	aB = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[119])))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	E = l
H:
	if C != 0 {
		n = E
		o = C
		goto c
	}
	aC = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < X {
		goto J
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = X + 1
J:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	n = E
	o = Y
	goto c
p:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	B = k
	C = T
	goto o
y:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	T = j
	goto p
s:
	ah = d + 5666
	goto t
u:
	ai = 1
	goto v
w:
	aj = d + 102944
	goto x
}
func Fn5935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, S, b, T, r, s, A, t, U, V, h, n, W, X, Y, o int32
	var B, d, Z, C, aa, D, ab, p, ac, ad, ae, E, F, af, c, ag int32
	var i, ah, ai, u, aj, ak, al, am, e, an, ao, ap, aq, ar, v, G int32
	var H, w, as, j, at, au, x, av, aw, ax, ay, f, az, aA, aB, aC int32
	var aD, y, I, J, g, K, L, aE, aF, k, N, O, l, P, Q, R int32
	var q int32
	var aG int64
	_, _ = Y, ae
	z = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	T = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == z {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 54332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, p+102398, b)
	a = m.M
b:
	R = m.G1
	Fn5790(m, R+54303, 116, R+1713)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
j:
	if c == 0 {
		goto c
	}
	ag = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[131])))
	ah = m.G5
	if i != ah {
		goto t
	}
	ai = m.G5
	if c != ai {
		goto d
	}
	g = 1
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aE = m.G24
	aF = m.G23
	if g != 0 {
		goto u
	}
	k = aE
v:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		l = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	l = k
l:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		q = l
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		q = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = l
	goto g
w:
	af = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	c = af
	goto j
x:
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	Z = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[76])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if D == 0 {
		goto w
	}
	ab = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	c = ab
	goto j
h:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		d = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	d = o
	goto e
i:
	t = 0
	U = m.G1
	V = Fn5908(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, U+54332, t)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < t {
		goto x
	}
	if l2 != 0 {
		d = h
		goto e
	}
	if h != 0 {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 54332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, n+102398, b+32)
	a = m.M
	goto b
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
c:
	Fn5765(m, c)
	a = m.M
	O = m.G1
	Fn5790(m, O+54303, 118, O+1713)
	a = m.M
	l = 0
	goto l
m:
	if w != 0 {
		g = w
		goto a
	}
	as = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[132])))
	at = m.G5
	if j != at {
		goto z
	}
	au = m.G5
	if c != au {
		goto f
	}
	g = 1
	goto a
d:
	e = m.Env.PyObject_RichCompare(m, c, i, int32(2))
	a = m.M
	if e == 0 {
		goto c
	}
	an = m.G23
	if e == an {
		goto n
	}
	ao = m.G24
	if e == ao {
		goto n
	}
	ap = m.G5
	if e != ap {
		goto A
	}
n:
	aq = m.G23
	v = base.B2i32(e == aq)
B:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto o
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if v < 0 {
		goto c
	}
	w = v
	goto m
t:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G22
	if u == aj {
		goto d
	}
	ak = m.G25
	if u != ak {
		goto C
	}
	if c != i {
		goto d
	}
	g = 1
	goto a
C:
	al = m.G11
	if u != al {
		goto d
	}
	if c == i {
		g = 1
		goto a
	}
	am = m.Env.PyUnicode_Equal(m, c, i)
	a = m.M
	w = base.B2i32(am != 0)
	goto m
A:
	ar = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	v = ar
	goto B
f:
	f = m.Env.PyObject_RichCompare(m, c, j, int32(2))
	a = m.M
	if f == 0 {
		goto c
	}
	az = m.G23
	if f == az {
		goto p
	}
	aA = m.G24
	if f == aA {
		goto p
	}
	aB = m.G5
	if f != aB {
		goto D
	}
p:
	aC = m.G23
	y = base.B2i32(f == aC)
E:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto q
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if y < 0 {
		goto c
	}
	g = y
	goto a
z:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = m.G22
	if x == av {
		goto f
	}
	aw = m.G25
	if x != aw {
		goto F
	}
	if c != j {
		goto f
	}
	g = 1
	goto a
F:
	ax = m.G11
	if x != ax {
		goto f
	}
	if c == j {
		g = 1
		goto a
	}
	ay = m.Env.PyUnicode_Equal(m, c, j)
	a = m.M
	g = base.B2i32(ay != 0)
	goto a
D:
	aD = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	y = aD
	goto E
u:
	k = aF
	goto v
}
func Fn5969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aj, b, ak, u, v, D, w, al, am, e, o, an, ao, ap, p int32
	var E, d, F, q, G, aq, H, I, j, ar, r, as, at, au, J, K int32
	var av, L, N, O, P, Q, f, R, aw, k, ax, ay, az, aA, aB, c int32
	var S, T, aC, aD, x, U, aE, aF, aG, aH, V, l, W, y, X, Y int32
	var aI, Z, aJ, g, aa, ab, aK, aL, s, ac, ad, t, z, A, ae, B int32
	var af, h, i, ag, ah, n int32
	var aM, ai int64
	_, _, _, _ = ap, ar, au, aJ
	C = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ak = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == C {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, r+102398, b)
	a = m.M
a:
	Q = m.G1
	Fn5790(m, Q+83611, 273, Q+1713)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		n = i
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn5765(m, z)
	a = m.M
	Fn5765(m, A)
	a = m.M
	ae = m.G1
	Fn5790(m, ae+83611, 274, ae+1713)
	a = m.M
	B = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == B {
		n = B
		goto b
	}
	h = af
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aI = m.G5
	Z = 0
	aJ = Fn5811(m, c, aI, b+64, Z)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(Z)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	W = m.G1
	Fn5790(m, W+26082, 274, W+1713)
	a = m.M
	y = 0
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		t = y
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	aw = m.G2
	k = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	c = Fn5971(m, ax, aw+3103, ay, f, az, aA, aB)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aD)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if aC == x {
		goto p
	}
	U = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[141])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G35
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aF == aE {
		goto s
	}
	V = 45484
t:
	m.Env.PyErr_SetString(m, aH, U+V)
	a = m.M
	z = c
	A = x
	goto e
l:
	av = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[av].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
u:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[133])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134])))
	if G < 1 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aq != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+913092+I<<2)+2724))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(j))) = ai
	ar = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	al = m.G1
	am = Fn5908(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, al+84154, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am < w {
		goto u
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+102398, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
s:
	V = 45512
	goto t
q:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[140])))
	s = m.Env.PyUnicode_Join(m, aL, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		h = d
		i = s
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
func Fn6387(m *base.Module) int32 {
	a := m.M
	var J, b, s, c, e, K, L, N, O, P, Q, R, S, T, t, d int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, u, i, af, ag, ah int32
	var ai, aj, ak, v, f, al, am, an, ao, ap, aq, ar, w, k, as, at int32
	var au, av, aw, x, g, ax, ay, az, aA, aB, aC, aD, y, h, aE, aF int32
	var aG, aH, aI, aJ, aK, z, l, aL, aM, aN, aO, aP, A, n, aQ, aR int32
	var aS, aT, aU, B, o, aV, aW, aX, aY, aZ, C, j, a0, a1, a2, a3 int32
	var a4, a5, D, E, F, q, G, r, H, I, p int32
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
	e = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	t = Fn6404(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	u = Fn6404(m, b+40, b+48, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	v = Fn6404(m, b+36, b+48, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	w = Fn6404(m, b+32, b+48, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	x = Fn6404(m, b+28, b+48, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169]))) = x
	if x == 0 {
		goto a
	}
	g = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	y = Fn6404(m, b+24, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	z = Fn6404(m, b+20, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177]))) = z
	if z == 0 {
		goto a
	}
	l = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143])))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	A = Fn6404(m, b+16, b+48, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	B = Fn6404(m, b+12, b+48, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183]))) = B
	if B == 0 {
		goto a
	}
	o = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	C = Fn6404(m, b+8, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186]))) = C
	if C == 0 {
		goto a
	}
	j = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	D = Fn6404(m, b+4, b+48, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191]))) = D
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
func Fn6508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ad, b, ae, p, q, x, af, ag, e, j, ah, ai, aj, k, y int32
	var d, f, ak, al, am, l, an, ao, ap, z, A, B, C, D, n, r int32
	var aq, ar, as, E, F, at, au, c, G, H, s, I, t, u, av, aw int32
	var g, J, ax, ay, o, K, L, N, O, P, Q, R, S, T, U, V int32
	var v, W, X, Y, Z, h, aa, ab, ac, i int32
	var az int64
	_, _ = aj, ap
	w = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ae = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	if l3 == w {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+102398, b)
	a = m.M
b:
	ac = m.G1
	Fn6403(m, ac+77913, 22, ac+848)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
e:
	if d == 0 {
		i = h
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		i = h
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = h
	goto c
a:
	Z = m.G1
	Fn6403(m, Z+77913, 23, Z+848)
	a = m.M
	h = 0
	goto e
p:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	C = b + 68
	D = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[193])))
	r = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[194])))
	if r != aq {
		goto r
	}
	E = 24
s:
	F = *(*int32)(unsafe.Add(a, uint32(n+E)))
	if F == 0 {
		goto h
	}
	at = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, C, -2147483646, 0)
	a = m.M
	c = at
t:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if c == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		t = s
		goto u
	}
	I = s + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	t = I
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	g = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	if g == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
w:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[167])))
	o = m.Env.PyObject_VectorcallMethod(m, ay, b+64, int32(-2147483647), g)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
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
	if o == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		h = T
		goto e
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	h = V
	goto e
x:
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto p
	}
	ak = m.G1
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetString(m, am, ak+42410)
	a = m.M
	goto a
f:
	if l2 != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	d = k
	goto d
g:
	af = m.G1
	ag = Fn6509(m, l3, l1+l2<<2, b+64, b+60, l2, p, af+78734)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag < 0 {
		goto x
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+102398, b+32)
	a = m.M
	goto b
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto g
h:
	au = m.Env.PyObject_VectorcallDict(m, n, C, int32(-2147483646), int32(0))
	a = m.M
	c = au
	goto t
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r)+85)))
	if ar&8 == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)+28))
	E = as
	goto s
v:
	if 1073741823 < t {
		goto a
	}
	v = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		X = v
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto a
	}
	X = W
z:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn6833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, ag, c, l, ah, ai, x, aj, ak, al, q, y, am, an, z, ao int32
	var ap, aq, b, n, ar, h, as, at, r, au, av, aw, ax, e, ay, az int32
	var aA, aB, aC, s, A, B, i, C, D, E, o, F, aD, aE, aF, G int32
	var aG, aH, f, aI, aJ, t, u, H, I, J, K, g, j, L, N, aK int32
	var k, O, P, Q, R, S, T, U, V, v, W, X, p, Y, Z, aa int32
	var ab, d, aL, ac, ad, ae, aM, aN, af int32
	_ = aF
	w = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ah {
	case 0:
		goto p
	case 1:
		goto q
	default:
		af = w
	}
r:
	m.G0 = c + 16
	return af
h:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = aN
	goto r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6716(m, l0)
	a = m.M
	goto h
c:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		goto b
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = ae + 1
	goto b
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL == 0 {
		goto b
	}
	ac = m.G1
	Fn6829(m)
	a = m.M
	Fn6706(m, ac+63569, d, ac+1201)
	a = m.M
	goto b
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		d = n
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
q:
	if l2 != 0 {
		goto c
	}
	d = 161
	goto a
p:
	ai = m.G5
	if l2 == ai {
		goto s
	}
	x = 156
	if l2 == 0 {
		d = x
		goto a
	}
	aj = m.G1
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.Env.PyErr_SetString(m, al, aj+56199)
	a = m.M
	d = x
	goto a
s:
	q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = m.G9
	an = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[198])))
	if y == am {
		goto t
	}
	ao = m.G33
	if y != ao {
		goto u
	}
t:
	ap = Fn6823(m, q, z)
	a = m.M
	b = ap
v:
	n = 159
	if b == 0 {
		d = n
		goto a
	}
	ar = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[199])))
	as = m.G5
	if h != as {
		goto w
	}
	at = m.G5
	if b != at {
		goto d
	}
	i = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = 1
x:
	o = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if o != 0 {
		goto y
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 63749
	aD = m.G18
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, F+55644, c)
	a = m.M
	d = 161
	goto a
u:
	aq = m.Env.PyObject_GetItem(m, q, z)
	a = m.M
	b = aq
	goto v
d:
	e = m.Env.PyObject_RichCompare(m, b, h, int32(2))
	a = m.M
	if e == 0 {
		goto i
	}
	ay = m.G23
	if e == ay {
		goto k
	}
	az = m.G24
	if e == az {
		goto k
	}
	aA = m.G5
	if e != aA {
		goto z
	}
k:
	aB = m.G23
	s = base.B2i32(e == aB)
A:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if s < 0 {
		goto i
	}
	i = s
	goto e
w:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = m.G22
	if r == au {
		goto d
	}
	av = m.G25
	if r != av {
		goto B
	}
	if b != h {
		goto d
	}
	i = 1
	goto e
B:
	aw = m.G11
	if r != aw {
		goto d
	}
	if b == h {
		i = 1
		goto e
	}
	ax = m.Env.PyUnicode_Equal(m, b, h)
	a = m.M
	i = base.B2i32(ax != 0)
	goto e
z:
	aC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	s = aC
	goto A
y:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		f = o
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+40))
	f = aH
C:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G28
	if aI == aJ {
		goto D
	}
	g = 0
	j = f
	L = -2147483647
	N = c + 8
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	k = Fn6733(m, j, N, L)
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
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	S = 161
	if k == 0 {
		d = S
		goto a
	}
	T = Fn6824(m, l0, k, c+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if T == 1 {
		goto F
	}
	if T != 0 {
		d = S
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
D:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
G:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
H:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	g = u
	j = t
	L = 2
	N = c + 4
	goto E
F:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn7677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, r, s, y, t, al, am, e, n, an, ao, ap, o int32
	var z, h, A, aq, u, ar, i, B, p, as, at, au, C, D, E, av int32
	var aw, ax, F, c, ay, G, az, H, aA, aB, d, I, aC, aD, J, aE int32
	var aF, aG, f, K, L, aH, aI, v, w, N, O, P, Q, g, j, R int32
	var S, aJ, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k int32
	var q, ag, ah, ai, l int32
	var aK int64
	_, _ = ap, au
	x = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ak = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 62689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+102398, b)
	a = m.M
b:
	ai = m.G1
	Fn7453(m, ai+62662, 227, ai+996)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		l = k
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		l = k
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = k
	goto c
a:
	af = m.G1
	Fn7453(m, af+62662, 229, af+996)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[203])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if H == 0 {
		goto r
	}
	aA = m.T0[H].(func(*base.Module, int32, int32) int32)(m, h, G)
	a = m.M
	d = aA
s:
	if d == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = m.G9
	aD = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[204])))
	if I == aC {
		goto t
	}
	aE = m.G33
	if I != aE {
		goto u
	}
t:
	aF = Fn7650(m, d, J)
	a = m.M
	f = aF
v:
	if f == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G28
	if aH == aI {
		goto w
	}
	g = 0
	j = c
	R = b + 68
	S = -2147483646
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aJ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	T = 0
	U = Fn7464(m, j, R, S, T)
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
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if U == 0 {
		goto a
	}
	k = U
	goto i
y:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto z
	}
	av = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, E, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn7469(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	c = F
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
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[201])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[202])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aq, u, ar)
	a = m.M
	if i == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	c = i
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	h = o
	goto f
h:
	t = 0
	al = m.G1
	am = Fn7638(m, l3, l1+l2<<2, b+64, t, b+60, l2, r, al+62689, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am < t {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 62689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+102398, b+32)
	a = m.M
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto h
r:
	aB = m.Env.PyObject_GetAttr(m, h, G)
	a = m.M
	d = aB
	goto s
j:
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
	if d == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
u:
	aG = m.Env.PyObject_GetItem(m, d, J)
	a = m.M
	f = aG
	goto v
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	g = w
	j = v
	R = b + 64
	S = 3
	goto x
}
func Fn8666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, h, H, aF, v, aG, k, I, J, aH, aI, aJ, K, b, aK, aL int32
	var aM, L, N, O, aN, w, p, P, c, Q, aO, x, aP, l, R, S int32
	var aQ, aR, aS, T, e, aT, U, aU, V, aV, aW, f, W, X, aX, aY int32
	var y, z, Y, Z, aa, ab, ac, i, n, ad, ae, d, af, ag, ah, ai int32
	var A, aZ, a0, a1, aj, ak, al, a2, q, B, am, g, j, an, ao, ap int32
	var aq, r, ar, s, C, as, at, D, E, F, o, t, G, au, av, aw int32
	var ax, ay, az, a3, u, aA, aB, aC, aD int32
	aE = m.G0
	h = aE - 16
	m.G0 = h
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[205])))
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[206])))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aF, v, aG)
	a = m.M
	if k == 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		b = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	b = k
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = m.G12
	if aK != aL {
		goto g
	}
	aM = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, b)
	a = m.M
	if aM == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L <= 1073741823 {
		goto x
	}
	c = b
b:
	Q = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[205])))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[207])))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aO, x, aP)
	a = m.M
	if l == 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		e = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	e = l
h:
	aT = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[208])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if V == 0 {
		goto z
	}
	aV = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	f = aV
A:
	if f == 0 {
		E = e
		F = c
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = m.G28
	if aX == aY {
		goto B
	}
	ac = h + 12
	i = 0
	n = f
	ad = -2147483648
C:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	d = Fn8640(m, n, ac, ad)
	a = m.M
	if i == ae {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	A = 0
	if d == A {
		E = A
		F = c
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G12
	if aZ != a0 {
		goto l
	}
	a1 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if a1 == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= 1073741823 {
		goto D
	}
	g = d
d:
	j = m.Env.PyNumber_Add(m, c, g)
	a = m.M
	if j == 0 {
		o = A
		t = c
		G = g
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	r = m.Env.PySequence_List(m, j)
	a = m.M
	if r != 0 {
		goto F
	}
	ar = j
G:
	s = ar
	C = 0
H:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if C == 0 {
		goto a
	}
	D = C
p:
	E = 0
	F = D
i:
	o = E
	t = F
	G = 0
E:
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if o == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	if G != 0 {
		u = G
		goto r
	}
a:
	aC = m.G1
	Fn8620(m, aC+86511, 211, aC+969)
	a = m.M
	aD = 0
I:
	m.G0 = h + 16
	return aD
w:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto J
	}
	aH = m.G17
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, J, aI)
	a = m.M
	if aJ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	K = Fn8662(m, v)
	a = m.M
	if K == 0 {
		goto a
	}
	b = K
	goto f
r:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
F:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	a3 = m.Env.PyList_Sort(m, r)
	a = m.M
	if 0 <= a3 {
		aD = r
		goto I
	}
	u = r
	goto r
t:
	if 1073741823 < w {
		c = p
		goto b
	}
	P = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		c = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = p
	goto b
g:
	O = m.Env.PySequence_List(m, b)
	a = m.M
	if O == 0 {
		ar = b
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	w = aN
	p = O
	goto t
x:
	N = L + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	w = N
	p = b
	goto t
y:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto K
	}
	aQ = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, S, aR)
	a = m.M
	if aS == 0 {
		D = c
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	T = Fn8662(m, x)
	a = m.M
	if T == 0 {
		D = c
		goto p
	}
	e = T
	goto h
z:
	aW = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	f = aW
	goto A
B:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
L:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto u
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	ac = h + 8
	i = z
	n = y
	ad = 1
	goto C
v:
	if 1073741823 < B {
		g = q
		goto d
	}
	am = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		g = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = q
	goto d
l:
	al = m.Env.PySequence_List(m, d)
	a = m.M
	if al == 0 {
		s = d
		C = c
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	q = al
	B = a2
	goto v
D:
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	q = d
	B = ak
	goto v
}
func Fn8971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, an, d, l, ao, ap, x, aq, ar, as, p, y, at, b, c, q int32
	var z, au, av, aw, ax, A, r, ay, B, az, aA, g, aB, aC, aD, C int32
	var D, aE, E, s, aF, F, aG, aH, h, aI, aJ, aK, G, H, aL, aM int32
	var t, u, I, J, K, L, j, i, N, O, k, P, Q, R, S, T int32
	var U, V, W, X, Y, v, Z, aa, n, ab, ac, ad, ae, aN, f, af int32
	var ag, ah, ai, o, aj, ak, e, aO, al, aP, am int32
	w = 0
	an = m.G0
	d = an - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ao {
	case 0:
		goto q
	case 1:
		goto r
	default:
		am = w
	}
s:
	m.G0 = d + 16
	return am
i:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = aP
	goto s
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8732(m, l0)
	a = m.M
	goto i
a:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aO == 0 {
		goto c
	}
	Fn8926(m, 0)
	a = m.M
	al = m.G1
	Fn8718(m, al+92072, e, al+1043)
	a = m.M
	goto c
b:
	if b == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	if c == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	o = 202
	if f == 0 {
		e = o
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		e = o
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto a
j:
	f = 0
	goto b
d:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		goto c
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = ae + 1
	goto c
r:
	if l2 != 0 {
		goto d
	}
	e = 202
	goto a
q:
	ap = m.G5
	if l2 == ap {
		goto t
	}
	x = 201
	if l2 == 0 {
		e = x
		goto a
	}
	aq = m.G1
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+56199)
	a = m.M
	e = x
	goto a
t:
	p = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		b = p
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	at = *(*int32)(unsafe.Add(a, uint32(l)+20))
	b = at
u:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto j
	}
	q = 0
	z = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	av = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[210])))
	aw = m.Env.PyDict_SetItem(m, c, au, av)
	a = m.M
	if aw < q {
		f = q
		goto b
	}
	ax = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[211])))
	r = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if B == 0 {
		goto v
	}
	az = m.T0[B].(func(*base.Module, int32, int32) int32)(m, r, A)
	a = m.M
	g = az
w:
	if g == 0 {
		f = q
		goto b
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[211])))
	aD = m.Env.PyDict_SetItem(m, c, aC, g)
	a = m.M
	if 0 <= aD {
		goto x
	}
	f = g
	goto b
v:
	aA = m.Env.PyObject_GetAttr(m, r, A)
	a = m.M
	g = aA
	goto w
x:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto k
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aE = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[212])))
	s = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if F == 0 {
		goto y
	}
	aG = m.T0[F].(func(*base.Module, int32, int32) int32)(m, s, E)
	a = m.M
	h = aG
z:
	if h == 0 {
		goto j
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[212])))
	aK = m.Env.PyDict_SetItem(m, c, aJ, h)
	a = m.M
	if aK < 0 {
		f = h
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G28
	if aL == aM {
		goto A
	}
	j = b
	i = 0
	N = d + 8
	O = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	k = Fn8722(m, j, N, O)
	a = m.M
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
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	V = 202
	if k == 0 {
		e = V
		goto a
	}
	W = Fn8924(m, l0, k, d+12)
	a = m.M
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
	if W == 1 {
		goto C
	}
	if W != 0 {
		e = V
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
y:
	aH = m.Env.PyObject_GetAttr(m, s, E)
	a = m.M
	h = aH
	goto z
A:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
D:
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
E:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto p
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	j = t
	i = u
	N = d + 4
	O = 2
	goto B
C:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
}
func Fn9064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, ak, b, B, s, t, C, u, D, v, E, w, al, am, F, an int32
	var G, ao, H, g, ap, x, aq, h, I, y, z, J, A, K, ar, L int32
	var as, at, e, au, N, O, av, aw, ax, c, ay, i, P, Q, R, az int32
	var aA, S, T, U, V, d, j, W, X, k, Y, Z, l, aa, ab, ac int32
	var n, aB, aC, aD, o, ad, ae, p, af, ag, q, ah, ai, aj, f int32
	var aE, aF int64
	_, _, _ = au, ax, aD
	r = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == r {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 78961
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 21592
	au = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	N = e + 4913
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto v
	}
	O = 3
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, e+102398, b)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aj = m.G1
	Fn8996(m, aj+78860, 57, aj+2734)
	a = m.M
	f = 0
b:
	m.G0 = b + 96
	return f
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 78961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+102398, b+32)
	a = m.M
	goto e
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		f = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		f = d
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = d
	goto b
x:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
y:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483647), R)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if S != 0 {
		d = S
		goto c
	}
	V = m.G1
	Fn8996(m, V+78860, 60, V+2734)
	a = m.M
	d = 0
	goto c
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
	d = i
	goto c
d:
	ay = m.G5
	if c != ay {
		goto x
	}
	goto p
j:
	switch l2 + -2 {
	case 0:
		y = r
		goto q
	case 1:
		goto z
	default:
		goto s
	}
k:
	w = 0
	al = m.G1
	am = Fn9058(m, l3, l1+l2<<2, b+64, w, b+80, l2, s, al+78961, w)
	a = m.M
	if am < w {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F != 0 {
		g = F
		goto A
	}
	an = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < G {
		goto B
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	g = H
A:
	if 1 < uint32(l2) {
		c = g
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ap == 0 {
		ac = l2
		goto n
	}
	x = l2 + 1
	if x == 2 {
		c = g
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+80+x<<2)))
	if aq == 0 {
		ac = x
		goto n
	}
	c = g
	goto d
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto l
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto m
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	if y != 0 {
		c = y
		goto d
	}
	ar = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < L {
		goto H
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = L + 1
H:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	goto p
z:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	y = h
	goto q
t:
	N = e + 5666
	goto u
v:
	O = 2
	goto w
}
func Fn9065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, ae, b, af, p, q, w, r, ag, ah, e, i, ai, aj, ak, j int32
	var x, c, f, al, am, an, k, ao, ap, aq, y, z, A, B, C, l int32
	var s, ar, as, at, D, E, au, av, d, F, G, H, I, aw, ax, n int32
	var J, t, K, L, N, O, P, Q, R, ay, az, o, S, T, U, V int32
	var W, X, Y, Z, aa, ab, u, g, ac, ad, h int32
	var aA int64
	_, _ = ak, aq
	v = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	af = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == v {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 79662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 102944
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, k+102398, b)
	a = m.M
a:
	aa = m.G1
	Fn8996(m, aa+79646, 78, aa+2734)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
c:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		h = g
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = g
	goto b
e:
	ab = m.G1
	Fn8996(m, ab+79646, 79, ab+2734)
	a = m.M
	u = 0
	if c == u {
		h = u
		goto b
	}
	g = u
	goto c
p:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	B = b + 68
	C = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[217])))
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[218])))
	if s != ar {
		goto r
	}
	D = 24
s:
	E = *(*int32)(unsafe.Add(a, uint32(l+D)))
	if E == 0 {
		goto i
	}
	au = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, B, -2147483646, 0)
	a = m.M
	d = au
t:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if d == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
u:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	n = m.Env.PyObject_VectorcallMethod(m, ax, b+64, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto f
	}
	t = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		L = t
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto f
	}
	L = K
v:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if n == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
w:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, az, b+64, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if o != 0 {
		goto x
	}
	U = m.G1
	Fn8996(m, U+79646, 80, U+2734)
	a = m.M
	g = 0
	goto c
y:
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto p
	}
	al = m.G1
	am = m.G6
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	m.Env.PyErr_SetString(m, an, al+42410)
	a = m.M
	goto e
g:
	if l2 != 1 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
	c = j
	goto d
h:
	r = 0
	ag = m.G1
	ah = Fn9058(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, ag+79662, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah < r {
		goto y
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 79662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 102944
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, i+102398, b+32)
	a = m.M
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < w {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto h
i:
	av = m.Env.PyObject_VectorcallDict(m, l, B, int32(-2147483646), int32(0))
	a = m.M
	d = av
	goto t
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s)+85)))
	if as&8 == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+28))
	D = at
	goto s
x:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto c
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
	goto c
}
func Fn9425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ab, b, ac, q, r, u, ad, ae, f, j, af, ag, ah, k, v int32
	var d, ai, w, aj, x, ak, l, al, am, an, y, z, ao, c, A, ap int32
	var B, aq, C, ar, as, e, D, at, g, E, au, av, h, F, G, H int32
	var I, J, K, L, N, aw, ax, n, o, O, P, Q, s, R, S, T int32
	var U, V, W, X, i, Y, Z, aa, p int32
	var ay int64
	_, _ = ah, an
	t = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	ac = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 72502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+102398, b)
	a = m.M
b:
	aa = m.G1
	Fn9284(m, aa+72473, 155, aa+2460)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
i:
	if c == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
r:
	ap = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[222])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if C == 0 {
		goto s
	}
	ar = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	e = ar
t:
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	g = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	if g == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
u:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[225])))
	h = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483646), g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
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
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto n
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if h == 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[226])))
	n = m.Env.PyUnicode_Join(m, ax, h)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto v
	}
	if 1073741823 < o {
		i = n
		goto e
	}
	O = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		i = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = n
e:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		p = i
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		p = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = i
	goto d
w:
	ao = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	c = ao
	goto i
x:
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
c:
	ai = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[221])))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if x == 0 {
		goto w
	}
	ak = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	c = ak
	goto i
g:
	if l2 != 1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		d = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	d = k
	goto c
h:
	ad = m.G1
	ae = Fn9409(m, l3, l1+l2<<2, b+64, b+60, l2, q, ad+72502)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae < 0 {
		goto x
	}
	if l2 != 0 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 72502
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+102398, b+32)
	a = m.M
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto h
a:
	X = m.G1
	Fn9284(m, X+72473, 156, X+2460)
	a = m.M
	i = 0
	goto e
s:
	as = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	e = as
	goto t
o:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto a
j:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto f
	}
	s = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		S = s
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R
z:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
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
	W = e
	goto o
v:
	if 1073741823 < o {
		goto a
	}
	P = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P == 0 {
		W = h
		goto o
	}
	goto a
	goto a
}
func Fn9860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, B, al, j, C, r, D, s, E, t, am, an, u, F, v int32
	var G, k, ao, ap, aq, w, ar, as, H, x, y, I, at, J, K, z int32
	var d, e, au, av, aw, ax, L, ay, N, f, az, O, aA, aB, c, P int32
	var Q, aC, aD, l, R, A, S, T, U, V, W, X, Y, Z, aa, g int32
	var ab, ac, n, ad, ae, h, o, aE, aF, aG, p, af, ag, q, ah, ai int32
	var aj, i int32
	var aH int64
	_, _ = aq, aG
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 54396
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, k+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aj = m.G1
	Fn9710(m, aj+54342, 319, aj+2355)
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
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 54396
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+102398, b+32)
	a = m.M
	goto b
r:
	h = d + 2
	goto a
s:
	h = d + 3
	goto a
e:
	ay = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[229])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if O == 0 {
		goto t
	}
	aA = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	c = aA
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
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto g
	}
	A = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		T = A
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto g
	}
	T = S
w:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if l == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto l
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
l:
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		i = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		i = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = g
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
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at == 0 {
		h = x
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
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au == 0 {
		h = d
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if av != 0 {
		goto A
	}
	h = d + 1
	goto a
o:
	w = 0
	ar = m.G1
	as = Fn9802(m, l3, C, b+56, w, b+72, l2, j, ar+54396, w)
	a = m.M
	if as < w {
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
	am = m.G1
	an = Fn9802(m, l3, C, b+56, t, b+72, l2, j, am+54396, t)
	a = m.M
	if an < t {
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
	aw = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aw == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ax == 0 {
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
	aB = m.Env.PyObject_GetAttr(m, f, N)
	a = m.M
	c = aB
	goto u
j:
	aa = m.G1
	Fn9710(m, aa+54342, 320, aa+2355)
	a = m.M
	g = 0
	goto l
}
func Fn9861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aj, b, ak, q, r, w, s, al, am, g, k, an, ao, ap, l int32
	var x, c, aq, y, ar, z, as, n, at, au, av, A, B, aw, e, j int32
	var C, ax, ay, az, d, D, t, E, F, G, aA, aB, aC, aD, H, I int32
	var J, K, aE, L, aF, N, aG, aH, f, O, P, Q, aI, aJ, o, R int32
	var u, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, h, af int32
	var i, ag, ah, ai, p int32
	var aK int64
	_, _ = ap, av
	v = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	ak = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 65977
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 102944
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+102398, b)
	a = m.M
b:
	ai = m.G1
	Fn9710(m, ai+65930, 322, ai+2355)
	a = m.M
	p = 0
e:
	m.G0 = b + 64
	return p
j:
	j = 325
	if e == 0 {
		h = j
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
p:
	ax = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483646), int32(0))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	t = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		F = t
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E
q:
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if d == 0 {
		h = j
		goto a
	}
	aA = m.G23
	if d == aA {
		goto k
	}
	aB = m.G24
	if d == aB {
		goto k
	}
	aC = m.G5
	if d != aC {
		goto r
	}
k:
	aD = m.G23
	I = base.B2i32(d == aD)
s:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if I == 0 {
		goto t
	}
	aE = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[229])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if N == 0 {
		goto u
	}
	aG = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	f = aG
v:
	O = 326
	if f == 0 {
		h = O
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
w:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	o = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto g
	}
	u = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		T = u
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto g
	}
	T = S
x:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if o == 0 {
		h = O
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	X = m.G24
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto c
	}
	Z = m.G24
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
c:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		p = i
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = i
	goto e
y:
	aw = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	e = aw
	goto j
z:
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
	aq = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[229])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if z == 0 {
		goto y
	}
	as = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	e = as
	goto j
h:
	if l2 != 1 {
		goto o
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
	s = 0
	al = m.G1
	am = Fn9802(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, al+65977, s)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < s {
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 65977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+102398, b+32)
	a = m.M
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto i
a:
	af = m.G1
	Fn9710(m, af+65930, h, af+2355)
	a = m.M
	i = 0
	goto c
B:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		h = j
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		h = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = j
	goto a
r:
	H = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if H < 0 {
		goto B
	}
	I = H
	goto s
t:
	aa = m.G23
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto c
	}
	ac = m.G23
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto c
u:
	aH = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	f = aH
	goto v
}
func Fn9872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ac, b, ad, p, q, x, r, ae, af, e, j, ag, ah, ai, k int32
	var y, c, s, aj, ak, d, z, l, al, am, an, A, B, t, C, u int32
	var ao, ap, v, aq, ar, f, D, as, at, n, E, F, G, H, I, J int32
	var K, L, au, av, o, N, O, P, Q, R, S, T, U, V, W, h int32
	var X, Y, g, Z, aa, ab, i int32
	var aw int64
	_, _ = ai, an
	w = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ad = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == w {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42624
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+102398, b)
	a = m.M
a:
	ab = m.G1
	Fn9710(m, ab+42604, 442, ab+2355)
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
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		i = g
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	goto b
q:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		u = t
		goto r
	}
	C = t + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	u = C
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ao = m.G45
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	v = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[236])))
	if f == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
t:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[237])))
	n = m.Env.PyObject_VectorcallMethod(m, at, b+64, int32(-2147483645), f)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if n == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483647), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if o == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		h = R
		goto m
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	h = T
m:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		g = h
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = h
	goto c
w:
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	s = 0
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[233])))
	d = Fn9706(m, ak, s, s)
	a = m.M
	if d != 0 {
		goto q
	}
	z = m.G1
	Fn9710(m, z+42604, 448, z+2355)
	a = m.M
	g = s
	goto c
f:
	if l2 != 1 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	c = k
	goto e
g:
	r = 0
	ae = m.G1
	af = Fn9802(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, ae+42624, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af < r {
		goto w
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 42624
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+102398, b+32)
	a = m.M
	goto a
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto g
n:
	h = 0
	goto m
v:
	W = m.G1
	Fn9710(m, W+42604, 451, W+2355)
	a = m.M
	goto n
d:
	V = m.G1
	Fn9710(m, V+42604, 449, V+2355)
	a = m.M
	goto n
s:
	if 1073741823 < u {
		goto d
	}
	U = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
}
func Fn10468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, c, B, ax, s, ay, j, C, D, az, aA, aB, E, d, aC, F int32
	var aD, G, aE, aF, f, o, H, aG, aH, t, u, I, J, K, L, h int32
	var k, N, O, P, p, Q, R, S, T, U, V, W, aI, v, aJ, l int32
	var X, Y, aK, aL, aM, Z, w, aa, e, aN, ab, aO, ac, aP, aQ, g int32
	var q, ad, aR, aS, x, y, ae, af, ag, ah, i, n, ai, aj, ak, r int32
	var al, am, an, ao, ap, aq, ar, as, at, z, au, b, av, A int32
	aw = m.G0
	c = aw - 16
	m.G0 = c
	B = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[239])))
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[240])))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ax, s, ay)
	a = m.M
	if j == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		d = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	d = j
e:
	aC = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[241])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if G == 0 {
		goto r
	}
	aE = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	f = aE
s:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto t
	}
	if 1073741823 < o {
		goto f
	}
	H = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = m.G28
	if aG == aH {
		goto u
	}
	h = 0
	k = f
	N = c + 12
	O = -2147483648
v:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	p = Fn10330(m, k, N, O)
	a = m.M
	if h == P {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if p != 0 {
		goto w
	}
	b = 96
a:
	av = m.G1
	Fn10340(m, av+60349, b, av+2409)
	a = m.M
	A = 0
h:
	m.G0 = c + 16
	return A
q:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto i
	}
	az = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, D, aA)
	a = m.M
	if aB != 0 {
		goto x
	}
	b = 96
	goto a
i:
	E = Fn10347(m, s)
	a = m.M
	if E != 0 {
		d = E
		goto e
	}
	b = 96
	goto a
x:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
r:
	aF = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	f = aF
	goto s
c:
	aN = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[241])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if ac == 0 {
		goto y
	}
	aP = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, ab)
	a = m.M
	g = aP
z:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto A
	}
	if 1073741823 < q {
		goto j
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = m.G28
	if aR == aS {
		goto B
	}
	i = 0
	n = g
	ai = c + 12
	aj = -2147483648
C:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	r = Fn10330(m, n, ai, aj)
	a = m.M
	if i == ak {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if r != 0 {
		goto D
	}
	b = 97
	goto a
t:
	w = 96
	if 1073741823 < o {
		b = w
		goto a
	}
	aa = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		b = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = w
	goto a
u:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
E:
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
F:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	h = u
	k = t
	N = c + 8
	O = 1
	goto v
w:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	W = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[239])))
	v = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[242])))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aI, v, aJ)
	a = m.M
	if l == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		e = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	e = l
	goto c
G:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto n
	}
	aK = m.G17
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, Y, aL)
	a = m.M
	if aM != 0 {
		goto H
	}
	b = 97
	goto a
n:
	Z = Fn10347(m, v)
	a = m.M
	if Z != 0 {
		e = Z
		goto c
	}
	b = 97
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
y:
	aQ = m.Env.PyObject_GetAttr(m, e, ab)
	a = m.M
	g = aQ
	goto z
A:
	z = 97
	if 1073741823 < q {
		b = z
		goto a
	}
	au = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		b = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = z
	goto a
B:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ae + 1
I:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af + 1
J:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	i = y
	n = x
	ai = c + 8
	aj = 1
	goto C
D:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		A = ar
		goto h
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	A = at
	goto h
}
func Fn10476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, aq, b, H, i, w, x, I, y, J, z, K, A, ar, as, L int32
	var j, N, B, O, k, P, C, at, l, au, av, aw, n, Q, R, o int32
	var S, T, p, U, D, E, F, V, q, W, G, r, X, d, s, c int32
	var Y, ax, ay, f, Z, aa, ab, ac, ad, ae, af, t, ag, ah, e, az int32
	var ai, aj, ak, aA, aB, aC, u, al, am, v, an, ao, ap, g int32
	var aD, aE int64
	_, _, _ = aw, az, aC
	h = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == h {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 7722
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	ai = e + 4913
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 1 {
		goto t
	}
	aj = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	if l2 < 1 {
		goto v
	}
	ak = e + 21592
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, e+102398, b)
	a = m.M
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	ap = m.G1
	Fn10340(m, ap+7709, 109, ap+2409)
	a = m.M
	g = 0
b:
	m.G0 = b + 96
	return g
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, ay, b+64, int32(-2147483645), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if f != 0 {
		goto y
	}
	ab = m.G1
	Fn10340(m, ab+7709, 111, ab+2409)
	a = m.M
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		g = f
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		g = f
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = f
	goto b
g:
	switch l2 + -1 {
	case 0:
		D = 0
		E = h
		goto n
	case 1:
		T = h
		goto o
	case 2:
		goto z
	default:
		goto q
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
h:
	A = 0
	ar = m.G1
	as = Fn10470(m, l3, l1+l2<<2, b+64, A, b+80, l2, w, ar+7722, A)
	a = m.M
	if as < A {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L != 0 {
		B = L
		goto A
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	B = j
A:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O != 0 {
		C = O
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	C = k
C:
	if l2 != 0 {
		d = B
		s = C
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at != 0 {
		d = B
		s = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+102398, b+32)
	a = m.M
	goto d
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto h
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto i
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto j
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		G = D
		goto I
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	G = q
I:
	if E != 0 {
		d = G
		s = E
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	d = G
	s = r
	goto c
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	D = p
	E = T
	goto n
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	T = o
	goto o
r:
	ai = e + 5666
	goto s
t:
	aj = 1
	goto u
v:
	ak = e + 102944
	goto w
}
func Fn10580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ag, b, ah, r, s, z, t, ai, aj, g, l, ak, al, am, n int32
	var A, u, B, o, an, v, ao, i, C, p, ap, aq, ar, D, E, F int32
	var as, at, au, G, c, av, H, aw, ax, ay, az, I, aA, aB, aC, aD int32
	var aE, w, x, J, K, L, N, O, d, e, P, aF, aG, aH, h, Q int32
	var R, S, T, U, V, W, X, Y, Z, f, aa, ab, ac, j, q, ad int32
	var ae, af, k int32
	var aI int64
	_, _, _, _ = am, ar, ay, aC
	y = 0
	ag = m.G0
	b = ag - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	ah = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 49173
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 102944
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+102398, b+32)
	a = m.M
a:
	af = m.G1
	Fn10340(m, af+49150, 937, af+2409)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if q == 0 {
		k = j
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		k = j
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = j
	goto d
b:
	ac = m.G1
	Fn10340(m, ac+49150, 938, ac+2409)
	a = m.M
	j = 0
	goto j
e:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if av != 0 {
		goto p
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 46308
	aw = m.G18
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, H+55644, b)
	a = m.M
	f = c
c:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
q:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto r
	}
	as = m.G17
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, F, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	G = Fn10347(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
s:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	B = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[239])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[247])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, an, v, ao)
	a = m.M
	if i == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	u = n
	goto f
i:
	t = 0
	ai = m.G1
	aj = Fn10470(m, l3, l1+l2<<2, b+96, t, b+92, l2, r, ai+49173, t)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj < t {
		goto s
	}
	if l2 != 0 {
		u = g
		goto f
	}
	if g != 0 {
		u = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 49173
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 102944
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+102398, b+64)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	goto i
p:
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if az == 0 {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 14389
		aA = m.G18
		aB = *(*int32)(unsafe.Add(a, uint32(aA)))
		aC = m.Env.PyErr_Format(m, aB, I+55644, b+16)
		a = m.M
		f = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = m.G28
	if aD == aE {
		goto v
	}
	O = b + 96 | 4
	d = 0
	e = c
	P = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aH = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[248])))
	if h == 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
y:
	R = m.Env.PyObject_Vectorcall(m, e, O, P, h)
	a = m.M
	if d == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if R == 0 {
		goto b
	}
	j = R
	goto j
v:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
z:
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	O = b + 96
	d = x
	e = w
	P = 2
	goto w
x:
	if d == 0 {
		f = e
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		f = e
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		f = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
	goto c
}
func Fn10818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, B, g, C, q, D, r, E, s, F, ag, ah, t, G int32
	var u, H, v, I, h, ai, aj, ak, al, am, J, K, w, x, an, y int32
	var z, c, d, ao, ap, aq, ar, L, N, as, at, au, av, e, O, P int32
	var Q, R, i, S, T, j, U, V, k, W, X, f, l, aw, ax, ay int32
	var n, Y, Z, o, aa, ab, p, ac, ad, ae int32
	var az, aA int64
	_, _ = ak, ay
	A = 0
	af = m.G0
	b = af - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == A {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto k
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21592
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, h+102398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ae = m.G1
	Fn10645(m, ae+83181, 328, ae+2510)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 83191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+102398, b+32)
	a = m.M
	goto c
r:
	f = d + 2
	goto a
s:
	f = d + 3
	goto a
t:
	f = l2 + x
	goto a
b:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	e = Fn10635(m, av, b+68, -2147483647)
	a = m.M
	if e == N {
		goto h
	}
	O = 0
	Fn10682(m, e, O, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	R = m.G1
	Fn10645(m, R+83181, 329, R+2510)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
n:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if an == 0 {
		goto t
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao == 0 {
		f = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ap != 0 {
		goto x
	}
	f = d + 1
	goto a
o:
	al = m.G1
	am = Fn10745(m, l3, C, b+64, b+80, l2, g, al+83191)
	a = m.M
	if am < 0 {
		goto c
	}
	goto n
k:
	if l2 != 3 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ag = m.G1
	ah = Fn10745(m, l3, C, b+64, b+80, l2, g, ag+83191)
	a = m.M
	if ah < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto l
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto m
x:
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aq == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ar == 0 {
		goto s
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn10954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, aq, b, w, x, d, ar, q, r, y, z, A, as, at, B, C int32
	var D, E, F, G, H, I, J, j, K, L, s, N, k, au, av, aw int32
	var O, ax, t, ay, f, P, Q, az, aA, aB, R, c, aC, aD, u, v int32
	var S, T, U, V, e, g, W, X, Y, l, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, h, n, aj, ak, al, am, o, aE, aF, aG, an, ao int32
	var ap, i int32
	var aH int64
	_, _ = aw, aG
	p = 0
	aq = m.G0
	b = aq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	w = 1
	if w < l2 {
		goto o
	}
	x = w
p:
	d = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if d == 0 {
		i = p
		goto b
	}
	ar = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	if l2 == 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
q:
	z = 1
	if l2 < z {
		goto s
	}
	A = z
t:
	as = m.G1
	at = Fn10949(m, l3, l1+l2<<2, b+56, b+52, A, q, as+73147)
	a = m.M
	if at < 0 {
		goto u
	}
	if 0 < l2 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = (1 - l2) & 7
	if C == 0 {
		H = l2
		goto v
	}
	D = l2
	E = C
w:
	if B == 0 {
		goto h
	}
	F = D + 1
	G = E + -1
	if G != 0 {
		D = F
		E = G
		goto w
	}
	H = F
v:
	if uint32(l2+6) < 7 {
		goto c
	}
	I = H + -1
x:
	if B == 0 {
		goto h
	}
	J = I + 8
	if J != 0 {
		I = J
		goto x
	}
c:
	O = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[253])))
	t = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[254])))
	ay = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ax, t, ay)
	a = m.M
	if f == 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		c = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	c = f
i:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = m.G28
	if aC == aD {
		goto z
	}
	e = 0
	g = c
	W = b + 60
	X = -2147483648
A:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	l = Fn10900(m, g, W, X)
	a = m.M
	if e == Y {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if l == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		h = af
		goto l
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	h = ah
l:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		i = h
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = h
b:
	m.G0 = b + 64
	return i
o:
	x = l2
	goto p
a:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ap = m.G1
	Fn10902(m, ap+73013, 84, ap+1636)
	a = m.M
	i = p
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+102398, b+32)
	a = m.M
	goto a
g:
	if l2 < 1 {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto c
u:
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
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
s:
	A = l2
	goto t
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, k+102398, b)
	a = m.M
	goto a
e:
	ai = m.G1
	Fn10902(m, ai+73013, 85, ai+1636)
	a = m.M
	h = 0
	goto l
y:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto D
	}
	az = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, Q, aA)
	a = m.M
	if aB == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	R = Fn10911(m, t)
	a = m.M
	if R == 0 {
		goto e
	}
	c = R
	goto i
z:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
E:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = T + 1
F:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	e = v
	g = u
	W = b + 56
	X = 1
	goto A
}
func Fn11410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ak, b, A, r, s, B, t, C, u, D, al, am, E, an, F int32
	var ao, G, g, ap, v, aq, h, H, w, x, I, y, J, ar, K, as int32
	var L, e, at, N, O, au, av, aw, c, ax, P, z, ay, Q, az, aA int32
	var R, S, T, U, V, d, i, W, X, j, Y, Z, k, aa, ab, ac int32
	var l, aB, aC, aD, n, ad, ae, o, af, ag, p, ah, ai, aj, f int32
	var aE, aF int64
	_, _, _ = at, aw, aD
	q = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 21592
	at = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	N = e + 4913
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto t
	}
	O = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, e+102398, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	aj = m.G1
	Fn11252(m, aj+78262, 205, aj+2891)
	a = m.M
	f = 0
c:
	m.G0 = b + 96
	return f
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, l+102398, b+32)
	a = m.M
	goto d
a:
	ax = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[257])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ay = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	if Q == 0 {
		goto v
	}
	az = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, z, P, c)
	a = m.M
	R = az
w:
	if -1 < R {
		goto x
	}
	S = m.G1
	Fn11252(m, S+78262, 206, S+2891)
	a = m.M
	d = 0
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = d
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		f = d
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		f = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = d
	goto c
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto o
	case 1:
		goto y
	default:
		goto q
	}
j:
	al = m.G1
	am = Fn11405(m, l3, l1+l2<<2, b+64, b+80, l2, r, al+78734)
	a = m.M
	if am < 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E != 0 {
		g = E
		goto z
	}
	an = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < F {
		goto A
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = F + 1
A:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	g = G
z:
	if 1 < uint32(l2) {
		c = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ap == 0 {
		ac = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		c = g
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if aq == 0 {
		ac = v
		goto m
	}
	c = g
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		c = w
		goto a
	}
	ar = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < K {
		goto G
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = K + 1
G:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	c = L
	goto a
y:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	w = h
	goto o
r:
	N = e + 5666
	goto s
t:
	O = 2
	goto u
v:
	aA = m.Env.PyObject_SetAttr(m, z, P, c)
	a = m.M
	R = aA
	goto w
x:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		d = T
		goto n
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	d = V
	goto n
}
func Fn11792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, z, ag, k, A, q, B, r, C, s, ah, ai, t, D, u int32
	var E, l, aj, ak, al, v, am, an, F, w, x, G, ao, H, I, y int32
	var d, e, ap, aq, ar, as, J, c, K, g, at, L, au, N, av, aw int32
	var f, ax, ay, O, P, Q, R, S, T, U, V, h, W, X, Y, Z int32
	var i, n, az, aA, aB, o, aa, ab, p, ac, ad, ae, j int32
	var aC int64
	_, _ = al, aB
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	aC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 4741
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+102398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ae = m.G1
	Fn11657(m, ae+4722, 392, ae+2701)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 4741
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+102398, b+32)
	a = m.M
	goto b
q:
	i = d + 2
	goto a
r:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	at = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[260])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if N == 0 {
		goto t
	}
	av = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	f = av
u:
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	O = m.Env.PyObject_VectorcallMethod(m, ay, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	if O == 0 {
		goto f
	}
	h = O
w:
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
	if g == 0 {
		j = h
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		j = h
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
m:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto x
	}
	w = l2
	x = b + 56 + l2<<2
	G = F
y:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if ao == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto y
	}
	y = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = y
	e = b + 56 + y<<2
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap == 0 {
		i = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aq != 0 {
		goto A
	}
	i = d + 1
	goto a
n:
	v = 0
	am = m.G1
	an = Fn11740(m, l3, A, b+64, v, b+56, l2, k, am+4741, v)
	a = m.M
	if an < v {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = 0
	ah = m.G1
	ai = Fn11740(m, l3, A, b+64, s, b+56, l2, k, ah+4741, s)
	a = m.M
	if ai < s {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto i
A:
	ar = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ar == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if as == 0 {
		goto r
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	aw = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	f = aw
	goto u
f:
	V = m.G1
	Fn11657(m, V+4722, 393, V+2701)
	a = m.M
	h = 0
	goto w
v:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn11982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, B, ag, j, C, t, D, u, E, ah, ai, v, F, w, G int32
	var k, aj, ak, al, am, an, H, x, y, I, ao, J, K, z, f, g int32
	var ap, aq, ar, as, L, d, A, at, N, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, l, O, c, P, aF, aG, aH, Q, R, n, S, T int32
	var U, V, e, o, W, X, p, Y, Z, h, q, aI, aJ, aK, r, aa int32
	var ab, s, ac, ad, ae, i int32
	var aL int64
	_, _ = al, aK
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	B = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	aL = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto j
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 62969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+102398, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ae = m.G1
	Fn11890(m, ae+62939, 32, ae+2525)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 62969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21592
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+102398, b+32)
	a = m.M
	goto b
q:
	h = f + 2
	goto a
r:
	h = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = m.G11
	if A != at {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		c = d
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	c = d
k:
	P = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = 7
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = Fn11983(m, b+64, aH+Q, R<<25>>31+int32(uint32(R)>>2)&Q)
	a = m.M
	if n != 0 {
		goto t
	}
	S = c
u:
	Fn11875(m, S)
	a = m.M
	T = m.G1
	Fn11890(m, T+62939, 41, T+2525)
	a = m.M
	e = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		i = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		i = e
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = e
	goto d
l:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 56 + l2<<2
	I = H
w:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if ao == 0 {
		h = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto w
	}
	z = J
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 56 + z<<2
x:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap == 0 {
		h = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aq != 0 {
		goto y
	}
	h = f + 1
	goto a
n:
	am = m.G1
	an = Fn11975(m, l3, C, b+64, b+56, l2, j, am+62969)
	a = m.M
	if an < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	ah = m.G1
	ai = Fn11975(m, l3, C, b+64, b+56, l2, j, ah+62969)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto j
y:
	ar = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ar == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if as == 0 {
		goto r
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto x
	}
	goto e
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		e = n
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		e = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = n
	goto g
s:
	au = m.G25
	if A != au {
		goto D
	}
	av = m.G25
	aw = *(*int32)(unsafe.Add(a, uint32(av)+44))
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	l = ax
m:
	O = 0
	if l == O {
		S = O
		goto u
	}
	c = l
	goto k
D:
	ay = m.G22
	if A == ay {
		az = m.G22
		aA = *(*int32)(unsafe.Add(a, uint32(az)+44))
		aB = m.T0[aA].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		l = aB
		goto m
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[266])))
	aE = m.Env.PyObject_Format(m, d, aD)
	a = m.M
	l = aE
	goto m
}
