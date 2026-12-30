//go:build !arm64 && !amd64

package p133

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p132"
	"unsafe"
)

func Fn354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn321(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+872340+g<<2)+2988))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn280(m, l0)
	a = m.M
	T = A
	goto j
b:
	Fn235(m, y)
	a = m.M
	Fn235(m, x)
	a = m.M
	Fn235(m, w)
	a = m.M
	Fn235(m, z)
	a = m.M
	S = 0
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == S {
		A = S
		goto a
	}
	aJ = m.G1
	Fn441(m)
	a = m.M
	Fn269(m, aJ+26603, 431, aJ+2151)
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
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an + 47858
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, an+57119, e+16)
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
	aZ = m.G23
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = Fn293(m, ah, a0)
	a = m.M
	if a1 != 0 {
		goto w
	}
	t = 0
	u = j
	goto d
h:
	aX = m.G32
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
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+27013)
	a = m.M
	v = B
	goto c
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		U = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = U + 97487
		aQ = m.G38
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
		aS = m.Env.PyErr_Format(m, aR, U+7505, e)
		a = m.M
		v = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = m.G32
	if n == aT {
		goto B
	}
	aU = m.G31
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
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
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
	a8 = m.G16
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
	as = Fn272(m, K)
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
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 12486
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+104287, b)
	a = m.M
a:
	aj = m.G1
	Fn543(m, aj+12457, 411, aj+1637)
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
	Fn543(m, af+12457, 413, af+1637)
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
	ar = m.G11
	as = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[5])))
	if E == ar {
		goto w
	}
	at = m.G33
	if E != at {
		goto u
	}
w:
	au = Fn710(m, e, F)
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
	an = Fn672(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, am+12486, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, q+104287, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[6])))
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
	y = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= Q {
		h = y
		goto o
	}
	T = y
	U = Q
	V = P + 876052
B:
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	h = aL
o:
	W = 0
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[8])))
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
	aF = m.G9
	if d == aF {
		goto p
	}
	aG = m.G10
	if d == aG {
		goto p
	}
	aH = m.G5
	if d != aH {
		goto D
	}
p:
	aI = m.G9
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
	aC = m.G29
	if w == aC {
		goto e
	}
	aD = m.G28
	if w != aD {
		goto F
	}
	if c != n {
		goto e
	}
	o = 1
	goto f
F:
	aE = m.G27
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
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		h = z
		goto o
	}
	T = z
	U = S
	V = R + 876044
	goto B
}
func Fn1178(m *base.Module) int32 {
	a := m.M
	var ag, b, l, ah, n, c, ai, aj, ak, al, am, o, h, an, ao, p int32
	var f, ap, aq, ar, q, r, as, s, i, at, au, t, u, av, v, g int32
	var aw, ax, ay, w, x, az, y, z, aA, A, B, aB, C, D, E, aC int32
	var F, G, aD, H, I, aE, J, j, aF, aG, K, L, aH, N, O, aI int32
	var P, d, aJ, aK, aL, aM, aN, Q, R, aO, S, T, U, aP, V, W int32
	var k, aQ, aR, X, Y, aS, Z, aa, ab, aT, ac, e, aU, aV, aW, aX int32
	var ad, aY, aZ, ae, af int32
	ag = m.G0
	b = ag - 32
	m.G0 = b
	l = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11]))) = n
	if n == 0 {
		goto a
	}
	c = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	o = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = o
	if o == 0 {
		goto a
	}
	h = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	w = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	C = m.G5
	D = m.Env.PySlice_New(m, aB, C, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[47]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	Q = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	S = m.G5
	T = m.Env.PySlice_New(m, S, aO, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[51]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
	V = m.G5
	W = m.Env.PySlice_New(m, aP, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53]))) = W
	if W == 0 {
		goto a
	}
	k = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[57])))
	Z = m.G5
	aa = m.Env.PySlice_New(m, Z, aS, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[58]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[60]))) = ac
	if ac == 0 {
		goto a
	}
	e = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	ad = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))) = ad
	if ad == 0 {
		goto a
	}
	aY = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = m.G1
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[62]))) = ae
	if ae != 0 {
		af = 0
		goto b
	}
a:
	af = -1
b:
	m.G0 = b + 32
	return af
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, i, B, r, C, s, D, al, am, t, E, u, F int32
	var j, an, ao, ap, aq, ar, G, v, w, H, as, I, J, x, e, f int32
	var at, au, av, aw, K, c, y, L, z, N, ax, d, O, ay, az, k int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab, ac int32
	var ad, h, n, aA, aB, aC, o, ae, af, p, ag, ah, ai, q int32
	var aD int64
	_, _ = ap, aC
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	B = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+104287, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn1222(m, ai+95642, 180, ai+1806)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+104287, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	L = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	z = L
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	d = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[11])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	k = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483647), d)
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
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto y
	}
	x = I
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 72 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn1434(m, l3, B, b+56, b+72, l2, i, aq+96072)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	al = m.G1
	am = Fn1434(m, l3, B, b+56, b+72, l2, i, al+96072)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn1222(m, Z+95642, 182, Z+1806)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, i, B, r, C, s, D, al, am, t, E, u, F int32
	var j, an, ao, ap, aq, ar, G, v, w, H, as, I, J, x, e, f int32
	var at, au, av, aw, K, c, y, L, z, N, ax, d, O, ay, az, k int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab, ac int32
	var ad, h, n, aA, aB, aC, o, ae, af, p, ag, ah, ai, q int32
	var aD int64
	_, _ = ap, aC
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	B = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+104287, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn1222(m, ai+95896, 794, ai+1806)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+104287, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	L = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	z = L
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	d = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	k = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483647), d)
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
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto y
	}
	x = I
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 72 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn1434(m, l3, B, b+56, b+72, l2, i, aq+96072)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	al = m.G1
	am = Fn1434(m, l3, B, b+56, b+72, l2, i, al+96072)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn1222(m, Z+95896, 796, Z+1806)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, i, B, r, C, s, D, al, am, t, E, u, F int32
	var j, an, ao, ap, aq, ar, G, v, w, H, as, I, J, x, e, f int32
	var at, au, av, aw, K, c, y, L, z, N, ax, d, O, ay, az, k int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab, ac int32
	var ad, h, n, aA, aB, aC, o, ae, af, p, ag, ah, ai, q int32
	var aD int64
	_, _ = ap, aC
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	B = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+104287, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn1222(m, ai+95846, 812, ai+1806)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+104287, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	L = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	z = L
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	d = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	k = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483647), d)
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
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto y
	}
	x = I
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 72 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn1434(m, l3, B, b+56, b+72, l2, i, aq+96072)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	al = m.G1
	am = Fn1434(m, l3, B, b+56, b+72, l2, i, al+96072)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn1222(m, Z+95846, 814, Z+1806)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, B, ak, i, C, r, D, s, E, al, am, t, F, u, G int32
	var j, an, ao, ap, aq, ar, H, v, w, I, as, J, K, x, e, f int32
	var at, au, av, aw, L, c, y, N, z, A, ax, ay, d, O, az, aA int32
	var k, P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab int32
	var ac, ad, h, n, aB, aC, aD, o, ae, af, p, ag, ah, ai, q int32
	var aE int64
	_, _ = ap, aD
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	aE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+104287, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn1222(m, ai+95555, 850, ai+1806)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+104287, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	N = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	z = N
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	d = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[66])))
	k = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483647), d)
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
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	H = (2 - l2) & 3
	if H == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	I = H
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	J = v + 1
	K = I + -1
	if K != 0 {
		v = J
		w = w + 4
		I = K
		goto y
	}
	x = J
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 56 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn1434(m, l3, C, b+64, b+56, l2, i, aq+96072)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	al = m.G1
	am = Fn1434(m, l3, C, b+64, b+56, l2, i, al+96072)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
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
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn1222(m, Z+95555, 852, Z+1806)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 3538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+104287, b)
	a = m.M
b:
	I = m.G1
	Fn1222(m, I+3510, 919, I+1806)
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
	Fn1222(m, ad+3510, g, ad+1806)
	a = m.M
	h = 0
	goto d
e:
	av = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[74])))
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
	aA = m.G21
	if az == aA {
		goto t
	}
	k = d
	i = 0
	R = b + 68
	S = -2147483646
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aB = m.G42
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	T = 0
	r = Fn1211(m, k, R, S, T)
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
	as = m.G16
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
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72])))
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73])))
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
	aj = Fn1434(m, l3, l1+l2<<2, b+64, b+60, l2, t, ai+3538)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 3538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	ak = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+104287, b+32)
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
	H = Fn1225(m, v)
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
	aG = m.G27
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
func Fn1558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 3538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+104287, b)
	a = m.M
b:
	I = m.G1
	Fn1222(m, I+3472, 963, I+1806)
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
	Fn1222(m, ad+3472, g, ad+1806)
	a = m.M
	h = 0
	goto d
e:
	av = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[74])))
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
	aA = m.G21
	if az == aA {
		goto t
	}
	k = d
	i = 0
	R = b + 68
	S = -2147483646
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aB = m.G42
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	T = 0
	r = Fn1211(m, k, R, S, T)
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
	as = m.G16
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
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72])))
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73])))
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
	aj = Fn1434(m, l3, l1+l2<<2, b+64, b+60, l2, t, ai+3538)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 3538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	ak = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+104287, b+32)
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
	H = Fn1225(m, v)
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
	aG = m.G27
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
func Fn1720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 47895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+104287, b)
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
	Fn1622(m, ae+47876, 60, ae+2331)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 47895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+104287, b+32)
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
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[79])))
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
	Fn1622(m, R+47876, 61, R+2331)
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
	am = Fn1721(m, l3, D, b+64, b+80, l2, k, al+47895)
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
	ah = Fn1721(m, l3, D, b+64, b+80, l2, k, ag+47895)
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
func Fn2022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, an, b, D, t, u, E, v, F, w, G, x, ao, ap, H, aq int32
	var I, ar, J, i, as, y, at, j, K, z, A, L, B, N, au, O int32
	var av, P, f, aw, Q, R, ax, ay, az, c, aA, S, aB, C, aC, T int32
	var aD, aE, d, aF, U, V, g, W, X, Y, e, k, Z, aa, l, ab int32
	var ac, n, ad, ae, af, o, aG, aH, aI, p, ag, ah, q, ai, aj, r int32
	var ak, al, am, h int32
	var aJ, aK int64
	_, _, _ = aw, az, aI
	s = 0
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == s {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 10089
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 21920
	aw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	Q = f + 5130
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 2 {
		goto v
	}
	R = 3
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	ax = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, f+104287, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	am = m.G1
	Fn1817(m, am+9988, 439, am+1609)
	a = m.M
	h = 0
c:
	m.G0 = b + 96
	return h
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10089
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+104287, b+32)
	a = m.M
	goto d
a:
	aA = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[82])))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if T == 0 {
		goto x
	}
	aD = m.T0[T].(func(*base.Module, int32, int32) int32)(m, C, S)
	a = m.M
	d = aD
y:
	if d == 0 {
		goto o
	}
	aF = m.Env.PyObject_GetOptionalAttr(m, d, aB, b+64)
	a = m.M
	if aF != 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		g = c
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	g = c
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		e = g
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		e = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = g
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		h = e
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		h = e
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = e
	goto c
j:
	switch l2 + -2 {
	case 0:
		z = s
		goto q
	case 1:
		goto A
	default:
		goto s
	}
k:
	x = 0
	ao = m.G1
	ap = Fn1956(m, l3, l1+l2<<2, b+64, x, b+80, l2, t, ao+10089, x)
	a = m.M
	if ap < x {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		i = H
		goto B
	}
	aq = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < I {
		goto C
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = I + 1
C:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	i = J
B:
	if 1 < uint32(l2) {
		c = i
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if as == 0 {
		af = l2
		goto n
	}
	y = l2 + 1
	if y == 2 {
		c = i
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if at == 0 {
		af = y
		goto n
	}
	c = i
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto k
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto l
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto m
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if z != 0 {
		c = z
		goto a
	}
	au = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < O {
		goto I
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = O + 1
I:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	c = P
	goto a
A:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	z = j
	goto q
t:
	Q = f + 5883
	goto u
v:
	R = 2
	goto w
x:
	aE = m.Env.PyObject_GetAttr(m, C, S)
	a = m.M
	d = aE
	goto y
o:
	Fn1787(m, d)
	a = m.M
	Y = m.G1
	Fn1817(m, Y+9988, 440, Y+1609)
	a = m.M
	e = 0
	goto g
z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto o
	}
	g = V
	goto p
}
func Fn2032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 84394
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aj = m.G12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+104287, b)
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
	Fn1817(m, ae+84262, 470, ae+1609)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 84394
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21920
	ax = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, p+104287, b+32)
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
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[85])))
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
	av = m.G10
	aw = m.G9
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
	an = Fn1956(m, l3, C, b+56, x, b+72, l2, l, am+84394, x)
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
	ai = Fn1956(m, l3, C, b+56, u, b+72, l2, l, ah+84394, u)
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
	Fn1817(m, V+84262, 471, V+1609)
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
func Fn2035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[86])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+104287, b)
	a = m.M
a:
	ah = m.G1
	Fn1817(m, ah+94748, 479, ah+1609)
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
	Fn1787(m, t)
	a = m.M
	Fn1787(m, u)
	a = m.M
	Fn1787(m, s)
	a = m.M
	ae = m.G1
	Fn1817(m, ae+94748, 480, ae+1609)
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
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[82])))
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
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, J, av)
	a = m.M
	if aw == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	K = Fn1820(m, z)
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
	ap = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
	z = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88])))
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
	al = Fn1956(m, l3, l1+l2<<2, b+64, y, b+60, l2, w, ak+94824, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 94824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+104287, b+32)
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
	c = Fn1810(m, e, b+68, -2147483647, P)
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
	aB = m.G27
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
	aO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = Fn1960(m, b+64, 3, aQ+12, Y<<25>>31+int32(uint32(Y)>>2)&7)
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
	aC = m.G28
	if A != aC {
		goto C
	}
	aD = m.G28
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
	aG = m.G29
	if A == aG {
		aH = m.G29
		aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
		aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aJ
		goto o
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[89])))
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
func Fn2530(m *base.Module, l0 int32, l1 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	o = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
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
	ap = m.G29
	if h != ap {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = m.G29
	if H != aq {
		goto q
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ar = m.G9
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
	Fn2431(m, ac)
	a = m.M
	Fn2431(m, ad)
	a = m.M
	ae = m.G1
	Fn2442(m, ae+40376, 79, ae+2094)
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
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_GivenExceptionMatches(m, B, ai)
	a = m.M
	if aj == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	C = Fn2466(m, n)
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
	am = m.G16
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
	G = Fn2466(m, o)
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
	a6 = m.G10
	e = a6
	goto e
g:
	a5 = m.G9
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
	aX = m.G36
	if h != aX {
		goto c
	}
	aY = m.G9
	if c == b {
		d = aY
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = m.G36
	if V != aZ {
		goto v
	}
	a0 = Fn2532(m, c, b)
	a = m.M
	d = a0
	goto b
w:
	aV = m.G36
	if T != aV {
		goto c
	}
	aW = Fn2531(m, c, b)
	a = m.M
	d = aW
	goto b
a:
	aU = m.G10
	d = aU
	goto b
p:
	av = m.G28
	if h != av {
		goto x
	}
	aw = m.G9
	if c == b {
		d = aw
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = m.G28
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
	ay = m.G9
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
	as = m.G28
	if H != as {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(p) {
		goto C
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = m.G9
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
	aE = m.G27
	if h != aE {
		goto E
	}
	aF = m.G9
	if c == b {
		d = aF
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = m.G27
	if aG != aH {
		goto c
	}
	aI = m.G10
	aJ = m.G9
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
	aB = m.G29
	if J != aB {
		goto c
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(v) {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = m.G9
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
	aL = m.G35
	if h != aL {
		goto u
	}
	aM = m.G9
	if c == b {
		d = aM
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = m.G35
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
	aR = m.G9
	if w == 1 {
		d = aR
		goto b
	}
	aS = m.G9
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
	a1 = m.G35
	if V != a1 {
		goto c
	}
	a2 = Fn2533(m, c, b)
	a = m.M
	d = a2
	goto b
}
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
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
	ar = Fn2754(m, l3, l1+l2<<2, b+32, k, b+24, k, r, aq+71355, k)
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
	aC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[97])))
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98])))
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
	aI = m.G21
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
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	f = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[100])))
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
	Fn2648(m, K+71329, 1699, K+2613)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 71355
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+104287, b)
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
	Fn2648(m, aj+71329, 1700, aj+2613)
	a = m.M
	i = 0
	goto y
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto A
	}
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, O, aF)
	a = m.M
	if aG == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	P = Fn2664(m, w)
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
func Fn2823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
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
	ar = Fn2754(m, l3, l1+l2<<2, b+32, k, b+24, k, r, aq+70135, k)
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
	aC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[97])))
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98])))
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
	aI = m.G21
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
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	f = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[100])))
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
	Fn2648(m, K+70109, 2167, K+2613)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70135
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+104287, b)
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
	Fn2648(m, aj+70109, 2168, aj+2613)
	a = m.M
	i = 0
	goto y
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto A
	}
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, O, aF)
	a = m.M
	if aG == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	P = Fn2664(m, w)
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
func Fn2879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2676(m, l0)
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
	Fn2633(m, h)
	a = m.M
	Fn2633(m, f)
	a = m.M
	L = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a5 == L {
		z = L
		goto c
	}
	ar = m.G1
	Fn2880(m)
	a = m.M
	Fn2648(m, ar+20902, g, ar+2613)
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
	aq = Fn2749(m, q, K, K)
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
	a0 = m.G23
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = Fn2687(m, ah, a1)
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
	aY = m.G32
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
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+27013)
	a = m.M
B:
	f = N
	g = 5017
	h = 0
	goto a
A:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aE = m.G11
	aF = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[102])))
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
	aK = m.G34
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
	aN = m.G34
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetObject(m, aO, n)
	a = m.M
	goto b
F:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = m.G32
	if R == aR {
		goto G
	}
	aS = m.G31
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
func Fn3215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aO = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[103])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 65712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104833
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+104287, b)
	a = m.M
a:
	ak = m.G1
	Fn3081(m, ak+65679, 333, ak+843)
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
	Fn3081(m, ag+65679, h, ag+843)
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
	B = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[104])))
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
	ao = Fn3189(m, l3, l1+l2<<2, b+64, b+76, l2, u, an+65712)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 65712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+104287, b+32)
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
	az = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105])))
	w = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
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
	O = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[107])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[108])))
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
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[104])))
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
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, H, aC)
	a = m.M
	if aD == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	I = Fn3084(m, w)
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
func Fn3927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	aA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[110])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 26690
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+104287, b)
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
	Fn3858(m, ac+26677, 70, ac+2595)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 26690
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	ax = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+104287, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[111])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[112])))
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
	al = Fn3913(m, l3, y, b+64, b+56, l2, k, ak+26690)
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
	ag = Fn3913(m, l3, y, b+64, b+56, l2, k, af+26690)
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
	Fn3858(m, T+26677, 71, T+2595)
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
func Fn3969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, am, b, an, w, x, E, ao, ap, g, p, aq, ar, as, q, F int32
	var c, G, h, at, y, i, au, H, z, r, av, aw, ax, I, J, K int32
	var A, L, ay, l, e, f, j, az, N, s, O, P, Q, R, S, T int32
	var aA, aB, aC, U, V, k, W, X, B, Y, Z, C, aa, ab, t, ac int32
	var ad, n, u, ae, af, v, ag, ah, ai, d, aj, ak, al, o int32
	var aD int64
	_, _ = as, ax
	D = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	an = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == D {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 66830
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104833
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, r+104287, b)
	a = m.M
a:
	al = m.G1
	Fn3858(m, al+66822, 220, al+2595)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
l:
	j = m.Env.PySequence_List(m, c)
	a = m.M
	if j == 0 {
		goto m
	}
	az = m.Env.PyList_Sort(m, j)
	a = m.M
	if az < 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+92))
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	if s == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if e == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		d = j
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		d = j
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		d = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = j
b:
	if c == 0 {
		o = d
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		o = d
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		o = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	goto c
s:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
u:
	ay = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	l = i
	e = A
	f = ay
	goto l
v:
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
d:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)+92))
	y = at
w:
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if i == 0 {
		goto x
	}
	au = m.G5
	if i != au {
		goto s
	}
x:
	H = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if H != 0 {
		y = H
		goto w
	}
	z = 0
	l = z
	e = z
	f = z
	goto l
j:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		c = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	c = q
	goto d
k:
	ao = m.G1
	ap = Fn3913(m, l3, l1+l2<<2, b+56, b+68, l2, w, ao+66830)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap < 0 {
		goto v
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 66830
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104833
	aq = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+104287, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	goto k
m:
	Fn3841(m, j)
	a = m.M
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = Fn3945(m, h, aB)
	a = m.M
	if aC != 0 {
		goto z
	}
	Fn3923(m, h, e, l, f)
	a = m.M
	n = 225
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	ai = m.G1
	Fn3858(m, ai+66822, n, ai+2595)
	a = m.M
	d = 0
	goto b
z:
	U = m.G1
	Fn3858(m, U+66822, 225, U+2595)
	a = m.M
	Fn3922(m, h, b+56, b+76, b+72)
	a = m.M
	V = m.Env.PySequence_List(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	Fn3923(m, h, e, l, f)
	a = m.M
	d = V
	goto b
A:
	Fn3923(m, h, e, l, f)
	a = m.M
	t = 227
	if k == 0 {
		n = t
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		n = t
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		n = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = t
	goto e
}
func Fn4557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 44704
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+104287, b)
	a = m.M
b:
	ai = m.G1
	Fn4346(m, ai+44697, 665, ai+2225)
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
	Fn4346(m, af+44697, 666, af+2225)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[117])))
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
	K = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[118])))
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
	aH = m.G21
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
	U = Fn4371(m, j, R, S, T)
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
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, F, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	G = Fn4370(m, u)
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
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[115])))
	u = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[116])))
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
	am = Fn4490(m, l3, l1+l2<<2, b+56, b+52, l2, s, al+44704, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 44704
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+104287, b+32)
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
func Fn4901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, s, t, y, al, am, f, n, an, ao, ap, o, z int32
	var e, A, aq, u, ar, h, B, p, as, at, au, C, D, E, av, aw int32
	var ax, F, d, ay, G, az, H, aA, aB, c, q, I, J, K, aC, aD int32
	var i, L, N, aE, aF, v, w, O, P, Q, R, j, S, g, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k, r, ag, ah, ai int32
	var l int32
	var aG int64
	_, _ = ap, au
	x = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ak = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[119])))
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 61279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+104287, b)
	a = m.M
b:
	ai = m.G1
	Fn4766(m, ai+61265, 545, ai+922)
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
	Fn4766(m, af+61265, 546, af+922)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[122])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if H == 0 {
		goto r
	}
	aA = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = aA
s:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto t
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
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
u:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if i == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G21
	if aE == aF {
		goto w
	}
	j = c
	S = b + 60
	g = 0
	T = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	U = Fn4772(m, j, S, T)
	a = m.M
	if g == 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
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
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, E, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn4790(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	d = F
	goto d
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
f:
	A = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aq, u, ar)
	a = m.M
	if h == 0 {
		goto y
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
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	e = o
	goto f
h:
	al = m.G1
	am = Fn4845(m, l3, l1+l2<<2, b+56, b+52, l2, s, al+61279)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < 0 {
		goto A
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 61279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+104287, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
r:
	aB = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = aB
	goto s
n:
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
	goto n
t:
	if 1073741823 < q {
		goto a
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab == 0 {
		ae = d
		goto n
	}
	goto a
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	j = v
	S = b + 56
	g = w
	T = 2
	goto x
}
func Fn4903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, s, t, y, al, am, f, n, an, ao, ap, o, z int32
	var e, A, aq, u, ar, h, B, p, as, at, au, C, D, E, av, aw int32
	var ax, F, d, ay, G, az, H, aA, aB, c, q, I, J, K, aC, aD int32
	var i, L, N, aE, aF, v, w, O, P, Q, R, j, S, g, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k, r, ag, ah, ai int32
	var l int32
	var aG int64
	_, _ = ap, au
	x = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ak = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[119])))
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 61279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+104287, b)
	a = m.M
b:
	ai = m.G1
	Fn4766(m, ai+61265, 550, ai+922)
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
	Fn4766(m, af+61265, 551, af+922)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[124])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if H == 0 {
		goto r
	}
	aA = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = aA
s:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto t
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
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
u:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if i == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G21
	if aE == aF {
		goto w
	}
	j = c
	S = b + 60
	g = 0
	T = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	U = Fn4772(m, j, S, T)
	a = m.M
	if g == 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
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
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, E, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn4790(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	d = F
	goto d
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
f:
	A = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aq, u, ar)
	a = m.M
	if h == 0 {
		goto y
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
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	e = o
	goto f
h:
	al = m.G1
	am = Fn4845(m, l3, l1+l2<<2, b+56, b+52, l2, s, al+61279)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < 0 {
		goto A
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 61279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+104287, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
r:
	aB = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = aB
	goto s
n:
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
	goto n
t:
	if 1073741823 < q {
		goto a
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab == 0 {
		ae = d
		goto n
	}
	goto a
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	j = v
	S = b + 56
	g = w
	T = 2
	goto x
}
func Fn5356(m *base.Module) int32 {
	a := m.M
	var I, b, r, c, g, J, K, L, N, O, P, Q, R, s, e, S int32
	var T, U, V, W, X, Y, Z, aa, t, d, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, u, n, ao, ap, aq, ar, as, v, j int32
	var at, au, av, aw, ax, ay, az, w, h, aA, aB, aC, aD, aE, aF, aG int32
	var aH, x, k, aI, y, aJ, aK, aL, aM, aN, z, i, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, A, l, aW, aX, aY, aZ, a0, a1, a2, B, f, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, C, D, E, p, F, q, G int32
	var H, o int32
	var bd, be int64
	I = m.G0
	b = I - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	g = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	s = Fn5367(m, b+44, b+48, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	bd = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bd
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	t = Fn5367(m, b+40, b+48, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	be = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = be
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	u = Fn5367(m, b+36, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152]))) = u
	if u == 0 {
		goto a
	}
	n = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	v = Fn5367(m, b+32, b+48, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	w = Fn5367(m, b+28, b+48, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	x = Fn5367(m, b+24, b+48, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	z = Fn5367(m, b+20, b+48, aM, y, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	A = Fn5367(m, b+16, b+48, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	B = Fn5367(m, b+12, b+48, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181]))) = B
	if B == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	C = Fn5367(m, b+8, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188]))) = C
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		o = 0
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	p = 0
	if E == p {
		H = p
		goto c
	}
	o = p
b:
	m.G0 = b + 96
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = H
	goto b
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		o = r
		goto b
	}
	q = -1
	G = F + q
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		o = q
		goto b
	}
	H = q
	goto c
}
func Fn5774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, aw, b, c, w, x, d, y, z, ax, u, v, A, B, C, ay int32
	var az, e, D, E, F, G, H, I, J, K, n, L, j, N, o, O int32
	var aA, P, Q, k, aB, p, aC, aD, aE, R, S, aF, T, U, V, W int32
	var f, X, Y, Z, aG, q, aH, aI, aa, aJ, r, ab, ac, l, ad, ae int32
	var af, ag, ah, ai, h, s, aj, ak, al, am, an, ao, ap, t, aK, aL int32
	var aM, aq, ar, as, at, au, i int32
	var aN, av int64
	_, _, _ = aB, aE, aM
	g = 0
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == g {
		i = g
		goto b
	}
	w = 1
	if w < l2 {
		goto o
	}
	x = w
p:
	d = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if d != 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		i = g
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		ap = g
		goto g
	}
	i = g
b:
	m.G0 = b + 80
	return i
a:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	au = m.G1
	Fn5623(m, au+42910, 32, au+752)
	a = m.M
	i = g
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 42932
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, t+104287, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = ap
	goto b
q:
	ax = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto k
	}
	if l2 == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
r:
	B = 1
	if l2 < B {
		goto t
	}
	C = B
u:
	ay = m.G1
	az = Fn5767(m, l3, l1+l2<<2, b+64, c, b+76, C, u, ay+42932, 1)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az < 0 {
		goto v
	}
	if 0 < l2 {
		j = e
		goto d
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto w
	}
	E = l2
	F = D
x:
	if e == 0 {
		goto j
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto x
	}
	I = G
w:
	if uint32(l2+6) < 7 {
		j = e
		goto d
	}
	J = I + -1
y:
	if e == 0 {
		goto j
	}
	K = J + 8
	if K != 0 {
		J = K
		goto y
	}
	j = e
d:
	N = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[190])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[191])))
	if O < 1 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aA != 20 {
		goto l
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[191]))) = Q
	k = *(*int32)(unsafe.Add(a, uint32(P+923956+Q<<2)+584))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	av = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(k))) = av
	aB = m.Env.PyObject_Init(m, k, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	f = k
z:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
C:
	aG = m.G2
	q = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192])))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193])))
	aa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	r = Fn5758(m, aH, aG+3034, aI, f, aa, aa, aJ)
	a = m.M
	if r == 0 {
		l = f
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		h = r
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac == 0 {
		ah = f
		ai = r
		goto m
	}
	h = r
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		i = h
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		i = h
		goto b
	}
	ap = h
	goto g
o:
	x = l2
	goto p
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	h = ai
	goto c
e:
	ad = m.G1
	Fn5623(m, ad+42910, 32, ad+752)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		h = 0
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	ag = 0
	if af != 0 {
		h = ag
		goto c
	}
	ah = l
	ai = ag
	goto m
l:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+152))
	T = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if T != 0 {
		f = T
		goto z
	}
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		l = U
		goto e
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	l = W
	goto e
v:
	if e == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 42932
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+104287, b)
	a = m.M
	goto a
k:
	if l2 < 1 {
		goto D
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	j = n
	goto d
t:
	C = l2
	goto u
}
func Fn5776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ak, b, al, x, y, F, z, am, an, d, n, ao, ap, aq, o int32
	var G, c, H, i, ar, A, e, as, I, B, p, at, au, av, J, K int32
	var L, C, N, aw, q, f, g, O, P, j, Q, r, R, S, T, U int32
	var V, W, ax, ay, az, aA, aB, aC, aD, aE, D, aF, k, X, Y, Z int32
	var s, t, aa, ab, l, u, ac, ad, v, ae, af, ag, h, ah, ai, aj int32
	var w int32
	var aG int64
	_, _, _ = aq, av, aB
	E = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	al = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	if l3 == E {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 4958
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 104833
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+104287, b+16)
	a = m.M
a:
	aj = m.G1
	Fn5623(m, aj+4911, 41, aj+752)
	a = m.M
	w = 0
e:
	m.G0 = b + 96
	return w
m:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+112))
	if P == 0 {
		goto p
	}
	j = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if j != 0 {
		goto q
	}
	Fn5777(m)
	a = m.M
r:
	aC = m.G23
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn5778(m, i, aD)
	a = m.M
	if aE != 0 {
		goto s
	}
	Fn5765(m, i, f, q, g)
	a = m.M
	l = 46
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if u == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ag = m.G1
	Fn5623(m, ag+4911, l, ag+752)
	a = m.M
	h = 0
c:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		w = h
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		w = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = h
	goto e
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
u:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
v:
	aw = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	q = e
	f = C
	g = aw
	goto m
w:
	if d == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(i)+92))
	A = ar
x:
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if e == 0 {
		goto y
	}
	as = m.G5
	if e != as {
		goto t
	}
y:
	I = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if I != 0 {
		A = I
		goto x
	}
	B = 0
	q = B
	f = B
	g = B
	goto m
k:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		c = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
	c = o
	goto d
l:
	z = 0
	am = m.G1
	an = Fn5767(m, l3, l1+l2<<2, b+72, z, b+84, l2, x, am+4958, z)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an < z {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 4958
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 104833
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104287, b+48)
	a = m.M
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto l
p:
	ax = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, ay+26848, b)
	a = m.M
	goto r
q:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+92))
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	if r == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		h = j
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		h = j
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		h = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = j
	goto c
s:
	D = m.G1
	Fn5623(m, D+4911, 46, D+752)
	a = m.M
	Fn5762(m, i, b+72, b+92, b+88)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[197])))
	k = Fn5616(m, aF)
	a = m.M
	if k == 0 {
		goto j
	}
	X = 0
	Fn5656(m, k, X, X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5765(m, i, f, q, g)
	a = m.M
	t = 48
	if s == 0 {
		l = t
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		l = t
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		l = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = t
	goto b
}
func Fn6016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[199])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 80351
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	ah = d + 5130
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
	aj = d + 21920
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, d+104287, b)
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
	Fn5898(m, aq+79928, 28, aq+1745)
	a = m.M
	e = f
a:
	m.G0 = b + 96
	return e
c:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = Fn6018(m, aE, n, o, c)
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
	at = Fn6017(m, l3, l1+l2<<2, b+64, c, b+80, l2, u, as+80351, 1)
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
	g = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[200])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, h+104287, b+32)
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
	l = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[200])))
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
	ah = d + 5883
	goto t
u:
	ai = 1
	goto v
w:
	aj = d + 104833
	goto x
}
func Fn6061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, E, ao, p, F, v, G, w, H, x, ap, aq, y, I, z int32
	var J, q, ar, as, at, A, au, av, K, B, C, L, aw, N, O, D int32
	var g, h, ax, ay, az, aA, P, i, c, aB, aC, Q, R, S, d, aD int32
	var aE, T, U, V, W, X, Y, e, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var Z, aN, j, aa, ab, ac, ad, k, l, ae, af, f, r, ag, ah, n int32
	var s, aO, aP, aQ, t, ai, aj, u, ak, al, am, o int32
	var aR int64
	_, _ = at, aQ
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto j
	}
	F = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21920
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	am = m.G1
	Fn5898(m, am+89982, 182, am+1745)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+104287, b+32)
	a = m.M
	goto b
t:
	n = g + 2
	goto a
u:
	n = g + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G27
	if aB != aC {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		d = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
	d = c
l:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aE = m.G27
	if aD != aE {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		e = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	e = i
m:
	aF = m.G5
	if d != aF {
		goto x
	}
	aG = m.G5
	aH = m.G9
	if e == aG {
		j = aH
		goto g
	}
y:
	aN = m.G10
	j = aN
g:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		k = j
		l = c
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		k = j
		l = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = j
	l = c
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		f = k
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		f = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		o = f
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		o = f
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		o = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = f
	goto d
o:
	K = (2 - l2) & 3
	if K == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 72 + l2<<2
	L = K
A:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if aw == 0 {
		n = B
		goto a
	}
	N = B + 1
	O = L + -1
	if O != 0 {
		B = N
		C = C + 4
		L = O
		goto A
	}
	D = N
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 72 + D<<2
B:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		n = g
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ay != 0 {
		goto C
	}
	n = g + 1
	goto a
q:
	A = 0
	au = m.G1
	av = Fn6017(m, l3, F, b+56, A, b+72, l2, p, au+90028, A)
	a = m.M
	if av < A {
		goto b
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	ap = m.G1
	aq = Fn6017(m, l3, F, b+56, x, b+72, l2, p, ap+90028, x)
	a = m.M
	if aq < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
C:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aA == 0 {
		goto u
	}
	P = g + 4
	if P != 2 {
		g = P
		h = h + 16
		goto B
	}
	goto e
p:
	Fn5873(m, V)
	a = m.M
	W = m.G1
	Fn5898(m, W+89982, 183, W+1745)
	a = m.M
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y != 0 {
		k = X
		l = Y
		goto h
	}
	f = X
	goto i
v:
	R = 0
	S = m.Env.PyObject_Str(m, c)
	a = m.M
	if S == R {
		V = R
		goto p
	}
	d = S
	goto l
w:
	U = m.Env.PyObject_Str(m, i)
	a = m.M
	if U != 0 {
		e = U
		goto m
	}
	V = d
	goto p
x:
	aI = m.G5
	if e == aI {
		goto y
	}
	aJ = m.G9
	if d == e {
		j = aJ
		goto g
	}
	aK = m.G10
	aL = m.G9
	aM = m.Env.PyUnicode_Equal(m, d, e)
	a = m.M
	if aM != 0 {
		goto H
	}
	Z = aK
I:
	j = Z
	goto g
H:
	Z = aL
	goto I
}
func Fn6132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, D, as, v, w, E, x, F, y, at, au, G, av, k, H int32
	var z, aw, l, ax, ay, az, n, I, J, o, K, A, B, L, aA, p int32
	var N, e, O, q, C, P, aB, Q, R, g, aC, f, aD, S, T, U int32
	var aE, aF, aG, r, V, W, X, aH, Y, Z, aa, ab, c, ac, ad, aI int32
	var h, aJ, aK, aL, aM, aN, s, ae, af, i, ag, ah, ai, aj, ak, al int32
	var d, t, am, an, u, ao, ap, j int32
	var aO, aq int64
	_, _, _, _ = az, aC, aD, aG
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 68338
	aD = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = f + 5130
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
	U = f + 21920
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, f+104287, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	X = m.G1
	Fn5898(m, X+68257, 485, X+1745)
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
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		j = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
h:
	ag = m.G1
	Fn5898(m, ag+68257, 485, ag+1745)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		d = 0
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto a
	}
	ak = i
	al = aj
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
y:
	aI = m.G2
	h = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	s = Fn6080(m, aJ, aI+3192, aK, c, aL, aM, aN)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = s
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = c
		al = s
		goto l
	}
	d = s
	goto a
n:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Y = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		i = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	i = ab
	goto h
d:
	O = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[206])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[207])))
	if P < 1 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != 16 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[207]))) = R
	g = *(*int32)(unsafe.Add(a, uint32(Q+925908+R<<2)+2796))
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(g))) = aq
	aC = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto m
i:
	switch l2 + -1 {
	case 0:
		A = 0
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
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	y = 0
	at = m.G1
	au = Fn6017(m, l3, l1+l2<<2, b+56, y, b+72, l2, v, at+68338, y)
	a = m.M
	if au < y {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		z = G
		goto A
	}
	av = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[205])))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	z = k
A:
	if l2 != 0 {
		e = z
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		e = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68338
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	ax = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+104287, b+32)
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
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		e = A
		goto d
	}
	aA = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[205])))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	A = o
	goto o
r:
	S = f + 5883
	goto s
t:
	T = 1
	goto u
v:
	U = f + 104833
	goto w
}
func Fn8041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[213])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 64164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+104287, b)
	a = m.M
b:
	ai = m.G1
	Fn7816(m, ai+64137, 227, ai+1028)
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
	Fn7816(m, af+64137, 229, af+1028)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[216])))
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
	aC = m.G11
	aD = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[217])))
	if I == aC {
		goto t
	}
	aE = m.G33
	if I != aE {
		goto u
	}
t:
	aF = Fn8014(m, d, J)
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
	aI = m.G21
	if aH == aI {
		goto w
	}
	g = 0
	j = c
	R = b + 68
	S = -2147483646
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aJ = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	T = 0
	U = Fn7827(m, j, R, S, T)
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
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, E, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn7832(m, u)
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
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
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
	am = Fn8002(m, l3, l1+l2<<2, b+64, t, b+60, l2, r, al+64164, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 64164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+104287, b+32)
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
func Fn9033(m *base.Module, l0 int32, l1 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[218])))
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[219])))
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
	aL = m.G32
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
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[220])))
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
	U = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[221])))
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
	aY = m.G21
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
	d = Fn9007(m, n, ac, ad)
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
	a0 = m.G32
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
	Fn8987(m, aC+88128, 211, aC+1001)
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
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, J, aI)
	a = m.M
	if aJ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	K = Fn9029(m, v)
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
	aQ = m.G16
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
	T = Fn9029(m, x)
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
func Fn9318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, D, ar, v, w, E, x, F, as, at, G, au, k, H, y int32
	var av, l, aw, ax, ay, n, I, J, o, K, z, A, L, az, p, N int32
	var e, O, q, B, P, aA, Q, R, f, aB, g, aC, S, T, U, aD int32
	var aE, aF, r, V, W, X, aG, Y, Z, aa, ab, c, ac, ad, aH, h int32
	var aI, aJ, aK, aL, aM, s, ae, af, i, ag, ah, ai, aj, ak, al, d int32
	var t, am, an, u, ao, ap, j int32
	var aN, C int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[223])))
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 37231
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 5130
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
	U = g + 21920
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, g+104287, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	X = m.G1
	Fn9085(m, X+37200, 136, X+1075)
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
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		j = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
h:
	ag = m.G1
	Fn9085(m, ag+37200, 136, ag+1075)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		d = 0
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto a
	}
	ak = i
	al = aj
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	s = Fn9290(m, aI, aH+5096, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = s
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = c
		al = s
		goto l
	}
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Y = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		i = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	i = ab
	goto h
d:
	O = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[225])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[226])))
	if P < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 24 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[226]))) = R
	f = *(*int32)(unsafe.Add(a, uint32(Q+951316+R<<2)+1228))
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	aB = m.Env.PyObject_Init(m, f, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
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
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn9277(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+37231)
	a = m.M
	if at < 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		y = G
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[224])))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 37231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+104287, b+32)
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
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[224])))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	S = g + 5883
	goto s
t:
	T = 1
	goto u
v:
	U = g + 104833
	goto w
}
func Fn9432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[233])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 80578
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 21920
	au = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	N = e + 5130
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto v
	}
	O = 3
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, e+104287, b)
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
	Fn9364(m, aj+80477, 57, aj+2775)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80578
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+104287, b+32)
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
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[234])))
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
	Fn9364(m, V+80477, 60, V+2775)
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
	am = Fn9426(m, l3, l1+l2<<2, b+64, w, b+80, l2, s, al+80578, w)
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
	N = e + 5883
	goto u
v:
	O = 2
	goto w
}
func Fn9433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[235])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 81279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104833
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, k+104287, b)
	a = m.M
a:
	aa = m.G1
	Fn9364(m, aa+81263, 78, aa+2775)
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
	Fn9364(m, ab+81263, 79, ab+2775)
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
	l = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[236])))
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[237])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[238])))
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
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[234])))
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
	Fn9364(m, U+81263, 80, U+2775)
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
	m.Env.PyErr_SetString(m, an, al+43478)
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
	ah = Fn9426(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, ag+81279, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 81279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104833
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, i+104287, b+32)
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
func Fn10230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[240])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 55871
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21920
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, k+104287, b)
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
	Fn10080(m, aj+55817, 319, aj+2360)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 55871
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+104287, b+32)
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
	N = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[241])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[242])))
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
	as = Fn10172(m, l3, C, b+56, w, b+72, l2, j, ar+55871, w)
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
	an = Fn10172(m, l3, C, b+56, t, b+72, l2, j, am+55871, t)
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
	Fn10080(m, aa+55817, 320, aa+2360)
	a = m.M
	g = 0
	goto l
}
func Fn10231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[243])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 67452
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+104287, b)
	a = m.M
b:
	ai = m.G1
	Fn10080(m, ai+67405, 322, ai+2360)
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
	ax = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[242])))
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
	aA = m.G9
	if d == aA {
		goto k
	}
	aB = m.G10
	if d == aB {
		goto k
	}
	aC = m.G5
	if d != aC {
		goto r
	}
k:
	aD = m.G9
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
	L = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[241])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[244])))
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
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto c
	}
	Z = m.G10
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
	y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[241])))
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
	am = Fn10172(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, al+67452, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 67452
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104287, b+32)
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
	Fn10080(m, af+67405, h, af+2360)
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
	aa = m.G9
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto c
	}
	ac = m.G9
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto c
u:
	aH = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	f = aH
	goto v
}
func Fn10550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, av, b, C, aw, w, x, D, E, ax, ay, F, az, G, aA, H int32
	var y, I, aB, i, J, z, K, aC, L, aD, aE, aF, j, N, aG, k int32
	var aH, aI, aJ, l, O, P, n, Q, R, o, S, T, U, e, f, V int32
	var p, A, W, aK, X, Y, q, aL, aM, Z, aa, ab, ac, c, ad, ae int32
	var af, aN, r, aO, aP, ag, aQ, s, ah, ai, g, aj, ak, al, am, an int32
	var ao, d, t, ap, aq, u, ar, as, v, at, au, h int32
	var aR int64
	_, _ = aJ, aL
	B = 0
	av = m.G0
	b = av - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	C = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	if l3 == B {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w <= -1 {
		goto a
	}
	if w == 0 {
		goto i
	}
	if l2 != 1 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	E = 0
	ax = m.G1
	ay = Fn10551(m, l3, l1+l2<<2, b+32, b+48|4, E, w, ax+18492)
	a = m.M
	if ay < E {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F != 0 {
		y = F
		goto p
	}
	az = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < G {
		goto q
	}
	aA = m.G10
	*(*int32)(unsafe.Add(a, uint32(aA))) = G + 1
q:
	H = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	y = H
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I != 0 {
		e = I
		f = y
		goto k
	}
	aB = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[247])))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	e = i
	f = y
k:
	V = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[248])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[249])))
	if W < 1 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aK != 80 {
		goto l
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[249]))) = Y
	q = *(*int32)(unsafe.Add(a, uint32(X+964852+Y<<2)+936))
	base.MemoryFill(m, q, int32(0), int32(80))
	aL = m.Env.PyObject_Init(m, q, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
v:
	aN = m.G2
	r = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[250])))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[251])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[252])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[253])))
	s = Fn10553(m, aO, aN+5864, aP, c, ag, ag, aQ)
	a = m.M
	if s == 0 {
		g = c
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = s
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai == 0 {
		an = s
		ao = c
		goto m
	}
	d = s
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		h = d
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		h = d
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = d
c:
	m.G0 = b + 64
	return h
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	U = m.G1
	Fn10448(m, U+18460, 108, U+1987)
	a = m.M
	h = 0
	goto c
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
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
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 18492
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104833
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+104287, b)
	a = m.M
	goto a
i:
	if l2 != 1 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	aC = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < L {
		goto x
	}
	aD = m.G10
	*(*int32)(unsafe.Add(a, uint32(aD))) = L + 1
x:
	aE = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[247])))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aG = m.G10
	e = j
	f = aG
	goto k
m:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = an
	goto b
d:
	aj = m.G1
	Fn10448(m, aj+18460, 108, aj+1987)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		d = 0
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	am = 0
	if al != 0 {
		d = am
		goto b
	}
	an = am
	ao = g
	goto m
l:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Z = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto s
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		g = aa
		goto d
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	g = ac
	goto d
}
func Fn10840(m *base.Module, l0 int32, l1 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[254])))
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[255])))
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
	F = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[256])))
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
	aH = m.G21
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
	p = Fn10701(m, k, N, O)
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
	Fn10711(m, av+61824, b, av+2414)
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
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, D, aA)
	a = m.M
	if aB != 0 {
		goto x
	}
	b = 96
	goto a
i:
	E = Fn10718(m, s)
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
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[256])))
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
	aS = m.G21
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
	r = Fn10701(m, n, ai, aj)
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
	aI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[254])))
	v = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[257])))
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
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, Y, aL)
	a = m.M
	if aM != 0 {
		goto H
	}
	b = 97
	goto a
n:
	Z = Fn10718(m, v)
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
func Fn10848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[259])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 7953
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	ai = e + 5130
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
	ak = e + 21920
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, e+104287, b)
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
	Fn10711(m, ap+7940, 109, ap+2414)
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[260])))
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
	Fn10711(m, ab+7940, 111, ab+2414)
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
	as = Fn10842(m, l3, l1+l2<<2, b+64, A, b+80, l2, w, ar+7953, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7953
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+104287, b+32)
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
	ai = e + 5883
	goto s
t:
	aj = 1
	goto u
v:
	ak = e + 104833
	goto w
}
func Fn10952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[261])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 50476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104833
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+104287, b+32)
	a = m.M
a:
	af = m.G1
	Fn10711(m, af+50453, 937, af+2414)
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
	Fn10711(m, ac+50453, 938, ac+2414)
	a = m.M
	j = 0
	goto j
e:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if av != 0 {
		goto p
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 47492
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, H+57119, b)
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
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, F, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	G = Fn10718(m, v)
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[254])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[262])))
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
	aj = Fn10842(m, l3, l1+l2<<2, b+96, t, b+92, l2, r, ai+50476, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 50476
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 104833
	ak = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+104287, b+64)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 14711
		aA = m.G13
		aB = *(*int32)(unsafe.Add(a, uint32(aA)))
		aC = m.Env.PyErr_Format(m, aB, I+57119, b+16)
		a = m.M
		f = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = m.G21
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
	h = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[263])))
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
func Fn11188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, al, b, am, w, x, A, an, ao, g, q, ap, aq, ar, r, B int32
	var c, as, C, at, D, au, s, av, aw, ax, E, F, ay, d, j, az int32
	var G, aA, H, aB, aC, h, I, J, K, aD, t, aE, aF, aG, L, e int32
	var N, O, aH, aI, P, Q, i, aJ, u, aK, aL, aM, R, f, S, T int32
	var U, aN, aO, V, aP, aQ, y, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, k, l, n, ah, o, v, ai, aj, ak, p int32
	var aR int64
	_, _ = ar, ax
	z = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	am = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == z {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+104287, b)
	a = m.M
a:
	ak = m.G1
	Fn11017(m, ak+87806, 325, ak+2551)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	j = 0
	if d == j {
		k = j
		l = j
		n = j
		goto c
	}
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[266])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if H == 0 {
		goto r
	}
	aB = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	h = aB
s:
	if h != 0 {
		goto t
	}
	I = 0
	k = I
	l = d
	n = I
c:
	Fn10992(m, l)
	a = m.M
	Fn10992(m, n)
	a = m.M
	Fn10992(m, k)
	a = m.M
	ah = m.G1
	Fn11017(m, ah+87806, 326, ah+2551)
	a = m.M
	o = j
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		p = o
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto b
v:
	ay = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = ay
	goto g
w:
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
d:
	as = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[265])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if D == 0 {
		goto v
	}
	au = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = au
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto d
f:
	an = m.G1
	ao = Fn11118(m, l3, l1+l2<<2, b+64, b+60, l2, w, an+87816)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto w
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+104287, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
r:
	aC = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	h = aC
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aD = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[267])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aG = m.G27
	if aF == aG {
		e = t
		goto z
	}
	L = Fn11189(m, t, aE)
	a = m.M
	if L == 0 {
		goto i
	}
	e = L
z:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G27
	if aH != aI {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		i = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
	i = c
k:
	aJ = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[267])))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aM = m.G27
	if aL == aM {
		f = u
		goto B
	}
	R = Fn11189(m, u, aK)
	a = m.M
	if R == 0 {
		goto l
	}
	f = R
B:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	U = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = 2
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = 25
	Y = 31
	Z = 7
	aa = Fn11190(m, b+64, 4, aP+aQ+y, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(y)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(y)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
D:
	k = ab
	l = e
	n = 0
	goto c
i:
	ag = 0
	k = ag
	l = ag
	n = h
	goto c
l:
	k = 0
	l = e
	n = i
	goto c
C:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	o = aa
	goto u
A:
	Q = m.Env.PyObject_Str(m, c)
	a = m.M
	if Q != 0 {
		i = Q
		goto k
	}
	ab = 0
	goto D
}
func Fn11191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[271])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 84808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21920
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, h+104287, b)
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
	Fn11017(m, ae+84798, 328, ae+2551)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 84808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21920
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+104287, b+32)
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
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	e = Fn11007(m, av, b+68, -2147483647)
	a = m.M
	if e == N {
		goto h
	}
	O = 0
	Fn11054(m, e, O, O)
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
	Fn11017(m, R+84798, 329, R+2551)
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
	am = Fn11118(m, l3, C, b+64, b+80, l2, g, al+84808)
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
	ah = Fn11118(m, l3, C, b+64, b+80, l2, g, ag+84808)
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
func Fn11591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ah, b, ai, t, u, F, v, aj, ak, f, l, al, am, an, n int32
	var G, i, ao, H, ap, I, aq, o, ar, as, at, J, K, au, d, L int32
	var N, av, aw, O, c, P, w, Q, R, S, ax, ay, az, aA, T, x int32
	var aB, aC, y, z, U, e, aD, V, aE, aF, W, aG, X, aH, aI, g int32
	var j, aJ, Y, Z, aa, p, A, B, ab, C, D, q, r, ac, ad, h int32
	var s, ae, af, ag, k int32
	var aK int64
	_, _ = an, at
	E = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	ai = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == E {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 8267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+104287, b)
	a = m.M
a:
	ag = m.G1
	Fn11364(m, ag+8250, 515, ag+2380)
	a = m.M
	k = 0
b:
	m.G0 = b + 64
	return k
j:
	L = 518
	if d != 0 {
		goto q
	}
	A = 0
	B = L
k:
	ab = m.G1
	Fn11364(m, ab+8250, B, ab+2380)
	a = m.M
	C = A
	D = 0
r:
	if C == 0 {
		h = D
		goto c
	}
	q = C
	r = D
s:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		h = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = r
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		k = h
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		k = h
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = h
	goto b
t:
	au = m.Env.PyObject_GetAttr(m, i, H)
	a = m.M
	d = au
	goto j
u:
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	ao = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[274])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if I == 0 {
		goto t
	}
	aq = m.T0[I].(func(*base.Module, int32, int32) int32)(m, i, H)
	a = m.M
	d = aq
	goto j
h:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	i = n
	goto d
i:
	v = 0
	aj = m.G1
	ak = Fn11492(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, aj+8267, v)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak < v {
		goto u
	}
	if l2 != 0 {
		i = f
		goto d
	}
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 8267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	al = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104287, b+32)
	a = m.M
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
q:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	O = 0
	c = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483646), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto e
	}
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		R = w
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto e
	}
	R = Q
y:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if c == 0 {
		A = O
		B = L
		goto k
	}
	ax = m.G9
	if c == ax {
		goto l
	}
	ay = m.G10
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G9
	x = base.B2i32(c == aA)
A:
	aB = m.G10
	aC = m.G9
	if x != 0 {
		goto B
	}
	y = aB
C:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		e = z
		goto D
	}
	U = z + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	e = U
D:
	if x == 0 {
		goto E
	}
	if 1073741823 < e {
		goto m
	}
	aD = m.G9
	V = e + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = V
	if V != 0 {
		goto m
	}
	aE = m.G9
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[276])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if X == 0 {
		goto F
	}
	aH = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	g = aH
G:
	if g == 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j <= 1073741823 {
		goto H
	}
f:
	q = c
	r = g
	goto s
n:
	A = c
	B = 519
	goto k
z:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto n
	}
	x = T
	goto A
B:
	y = aC
	goto C
H:
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
	if j == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if j != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
E:
	aJ = m.G10
	if 1073741823 < e {
		p = aJ
		goto g
	}
	Y = m.G10
	*(*int32)(unsafe.Add(a, uint32(Y))) = e + 1
	if e == 1073741823 {
		p = Y
		goto g
	}
	Z = m.G10
	*(*int32)(unsafe.Add(a, uint32(Z))) = e
	if e != 0 {
		p = Z
		goto g
	}
	aa = m.G10
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	p = aa
g:
	C = c
	D = p
	goto r
F:
	aI = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	g = aI
	goto G
}
func Fn12168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	aC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[278])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 4958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	aj = m.G12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+104287, b)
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
	Fn12032(m, ae+4939, 392, ae+2742)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 4958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+104287, b+32)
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
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[279])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[280])))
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
	an = Fn12116(m, l3, A, b+64, v, b+56, l2, k, am+4958, v)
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
	ai = Fn12116(m, l3, A, b+64, s, b+56, l2, k, ah+4958, s)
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
	Fn12032(m, V+4939, 393, V+2742)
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
func Fn12359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	aL = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[282])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 64444
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21920
	aj = m.G12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+104287, b)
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
	Fn12266(m, ae+64414, 32, ae+2566)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 64444
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+104287, b+32)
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
	at = m.G27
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
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = 7
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = Fn12360(m, b+64, aH+Q, R<<25>>31+int32(uint32(R)>>2)&Q)
	a = m.M
	if n != 0 {
		goto t
	}
	S = c
u:
	Fn12251(m, S)
	a = m.M
	T = m.G1
	Fn12266(m, T+64414, 41, T+2566)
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
	an = Fn12352(m, l3, C, b+64, b+56, l2, j, am+64444)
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
	ai = Fn12352(m, l3, C, b+64, b+56, l2, j, ah+64444)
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
	au = m.G28
	if A != au {
		goto D
	}
	av = m.G28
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
	ay = m.G29
	if A == ay {
		az = m.G29
		aA = *(*int32)(unsafe.Add(a, uint32(az)+44))
		aB = m.T0[aA].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		l = aB
		goto m
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[285])))
	aE = m.Env.PyObject_Format(m, d, aD)
	a = m.M
	l = aE
	goto m
}
func Fn12578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, b, j, p, v, ac, ad, ae, af, ag, ah, ai, w, x, h, y int32
	var aj, ak, al, z, A, am, an, c, B, C, q, D, ao, ap, aq, E int32
	var r, ar, i, as, k, at, f, F, G, H, I, au, av, g, J, s int32
	var K, L, N, t, O, aw, ax, ay, az, aA, aB, aC, aD, P, Q, l int32
	var u, R, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, n, aO, aP, S int32
	var T, aQ, aR, U, aS, aT, aU, aV, aW, V, W, d, e, X, o, Y int32
	var Z, aa int32
	_, _, _, _, _, _ = ae, al, aq, ay, aG, aW
	ab = m.G0
	b = ab - 112
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p != 0 {
		goto k
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 17197
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, v+57119, b)
	a = m.M
l:
	d = 0
	e = 106
a:
	X = m.G1
	Fn12457(m, X+33663, e, X+1960)
	a = m.M
	o = d
	Y = 0
m:
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	m.G0 = b + 112
	return Y
n:
	w = 0
	x = m.Env.PyDict_Contains(m, p, l1)
	a = m.M
	if w <= x {
		goto o
	}
	d = w
	e = 106
	goto a
k:
	af = m.G5
	if p != af {
		goto n
	}
	ag = m.G1
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+61332)
	a = m.M
	goto l
o:
	if x != 0 {
		l = 0
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if h != 0 {
		goto p
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 15325
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, y+57119, b+16)
	a = m.M
	d = 0
	e = 107
	goto a
e:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		d = c
		e = i
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		d = c
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = i
	goto a
g:
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = m.G1
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, aT+61493, b+48)
	a = m.M
	d = c
	e = 108
	goto a
c:
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if u != 0 {
		goto q
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R + 17197
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, R+57119, b+80)
	a = m.M
h:
	d = l
	e = 110
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	A = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	c = m.Env.PyObject_VectorcallMethod(m, an, b+100, int32(-2147483645), int32(0))
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if c == 0 {
		d = 0
		e = 107
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if q == 0 {
		D = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 15325
		ao = m.G13
		ap = *(*int32)(unsafe.Add(a, uint32(ao)))
		aq = m.Env.PyErr_Format(m, ap, D+57119, b+32)
		a = m.M
		d = c
		e = 108
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ar == 0 {
		goto g
	}
	i = 108
	as = m.G5
	k = m.Env.PySlice_New(m, l1, c, as)
	a = m.M
	if k == 0 {
		d = c
		e = i
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = m.T0[at].(func(*base.Module, int32, int32) int32)(m, q, k)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if f == 0 {
		d = c
		e = i
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
s:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	g = m.Env.PyObject_VectorcallMethod(m, av, b+100, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto f
	}
	s = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		L = s
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto f
	}
	L = K
t:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if g == 0 {
		d = c
		e = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if t == 0 {
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = O + 17197
		aw = m.G13
		ax = *(*int32)(unsafe.Add(a, uint32(aw)))
		ay = m.Env.PyErr_Format(m, ax, O+57119, b+64)
		a = m.M
		goto e
	}
	az = m.G5
	if t == az {
		aA = m.G1
		aB = m.G12
		aC = *(*int32)(unsafe.Add(a, uint32(aB)))
		m.Env.PyErr_SetString(m, aC, aA+61101)
		a = m.M
		goto e
	}
	aD = m.Env.PyDict_SetItem(m, t, l1, g)
	a = m.M
	if aD < 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		l = c
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	goto c
q:
	aH = m.G5
	if u == aH {
		aI = m.G1
		aJ = m.G12
		aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
		m.Env.PyErr_SetString(m, aK, aI+61101)
		a = m.M
		goto h
	}
	aL = m.Env.PyDict_GetItemRef(m, u, l1, b+100)
	a = m.M
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+87)))
	if aN&4 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b+96)
	a = m.M
	if n == 0 {
		goto b
	}
	aO = m.G34
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetObject(m, aP, n)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U != 0 {
		o = l
		Y = U
		goto m
	}
	goto h
u:
	aQ = m.G34
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetObject(m, aR, l1)
	a = m.M
	goto b
}
