//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p116"
	"unsafe"
)

func Fn444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aF, b, I, w, x, J, y, K, z, L, A, aG, aH, N, aI int32
	var O, aJ, P, i, aK, B, aL, j, Q, C, D, R, k, S, aM, T int32
	var aN, U, g, aO, V, W, aP, aQ, aR, l, aS, f, n, h, d, aT int32
	var aU, aV, X, Y, Z, o, E, aW, aX, aY, aa, ab, aZ, a0, c, ac int32
	var ad, F, ae, G, a1, a2, e, af, a3, a4, ag, ah, ai, aj, ak, al int32
	var am, H, an, ao, ap, aq, p, ar, as, at, au, av, aw, ax, q, a5 int32
	var a6, a7, r, ay, az, s, aA, aB, t, aC, aD, aE, u int32
	var a8, a9 int64
	_, _, _ = aO, aR, a7
	v = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == v {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11922
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 20997
	aO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	V = g + 4790
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto z
	}
	W = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, g+99579, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	aE = m.G1
	Fn265(m, aE+11845, 434, aE+1573)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 11922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 20997
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, q+99579, b+32)
	a = m.M
	goto d
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto B
	}
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+41105)
	a = m.M
a:
	aq = m.G1
	Fn265(m, aq+11845, 436, aq+1573)
	a = m.M
	p = 0
C:
	if f == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		u = p
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		u = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = p
	goto g
c:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = aS
	n = l
	goto o
j:
	switch l2 + -2 {
	case 0:
		C = v
		goto p
	case 1:
		goto D
	default:
		goto w
	}
k:
	A = 0
	aG = m.G1
	aH = Fn393(m, l3, l1+l2<<2, b+64, A, b+80, l2, w, aG+11922, A)
	a = m.M
	if aH < A {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		i = N
		goto E
	}
	aI = m.G9
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < O {
		goto F
	}
	aJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O + 1
F:
	P = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	i = P
E:
	if 1 < uint32(l2) {
		l = i
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aK == 0 {
		ax = l2
		goto n
	}
	B = l2 + 1
	if B == 2 {
		l = i
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+B<<2)))
	if aL == 0 {
		ax = B
		goto n
	}
	l = i
	goto c
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto k
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto l
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto m
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	if C != 0 {
		f = k
		n = C
		goto o
	}
	aM = m.G9
	T = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < T {
		goto L
	}
	aN = m.G9
	*(*int32)(unsafe.Add(a, uint32(aN))) = T + 1
L:
	U = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	l = U
	goto c
D:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	C = j
	goto p
x:
	V = g + 5543
	goto y
z:
	W = 2
	goto A
B:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	if E != aW {
		goto O
	}
	aa = 24
P:
	ab = *(*int32)(unsafe.Add(a, uint32(o+aa)))
	if ab == 0 {
		goto q
	}
	aZ = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, Y, -2147483646, 0)
	a = m.M
	c = aZ
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto R
	}
	ae = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	G = ae
R:
	a1 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a2 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[4])))
	if e == 0 {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
T:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[5])))
	ag = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), e)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if ag == 0 {
		goto a
	}
	p = ag
	goto C
q:
	a0 = m.Env.PyObject_VectorcallDict(m, o, Y, int32(-2147483646), int32(0))
	a = m.M
	c = a0
	goto Q
O:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if aX&8 == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aa = aY
	goto P
S:
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ao = H
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto a
	}
	ao = an
U:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, aQ, aR, R, w, aS, aT, aU, aV, S, x, aW, T, aX, aY, d int32
	var e, f, aZ, a0, a1, a2, U, y, V, a3, z, a4, g, W, X, a5 int32
	var a6, a7, Y, A, Z, a8, B, a9, h, aa, ab, ba, bb, bc, ac, C int32
	var ad, bd, D, be, i, ae, af, bf, bg, bh, ag, E, ah, bi, F, bj int32
	var j, ai, aj, bk, bl, bm, ak, al, bn, am, G, bo, an, bp, bq, H int32
	var l, ao, ap, aq, ar, as, I, n, at, au, J, o, av, aw, K, p int32
	var ax, ay, L, q, az, aA, aB, aC, aD, br, aE, bs, N, bt, r, aF int32
	var aG, bu, bv, bw, aH, bx, O, by, s, aI, aJ, bz, bA, bB, aK, P int32
	var aL, k, t, aM, aN, b, c, u, bC, aO, v, aP int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aQ {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	default:
		aP = 0
	}
B:
	return aP
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn961(m, l0)
	a = m.M
	aP = v
	goto B
a:
	u = 0
	Fn894(m, u)
	a = m.M
	Fn894(m, c)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bC == u {
		v = u
		goto b
	}
	aO = m.G1
	Fn1165(m)
	a = m.M
	Fn942(m, aO+80491, b, aO+1742)
	a = m.M
	v = u
	goto b
n:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	br = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[7])))
	if aB == 0 {
		goto C
	}
	bs = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[9])))
	bt = *(*int32)(unsafe.Add(a, uint32(N)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aE, N, bt)
	a = m.M
	if r == 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= aF {
		k = r
		goto c
	}
	P = r
	aL = aF
E:
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + 1
	k = P
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return k
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return L
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return K
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	return J
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	return I
A:
	if l2 != 0 {
		goto F
	}
	b = 431
	c = 0
	goto a
z:
	al = 0
	if l2 != 0 {
		goto G
	}
	b = 430
	c = al
	goto a
y:
	E = 0
	if l2 != 0 {
		goto H
	}
	b = 429
	c = E
	goto a
x:
	C = 0
	if l2 != 0 {
		goto I
	}
	b = 428
	c = C
	goto a
w:
	A = 0
	if l2 != 0 {
		goto J
	}
	b = 427
	c = A
	goto a
v:
	y = 0
	if l2 != 0 {
		goto K
	}
	b = 426
	c = y
	goto a
u:
	aR = m.G5
	if l2 == aR {
		goto L
	}
	R = 424
	w = 0
	if l2 == w {
		b = R
		c = w
		goto a
	}
	aS = m.G1
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+25810)
	a = m.M
	b = R
	c = w
	goto a
L:
	aV = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[6])))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if T == 0 {
		goto M
	}
	aX = m.T0[T].(func(*base.Module, int32, int32) int32)(m, x, S)
	a = m.M
	d = aX
N:
	e = 426
	f = 0
	if d == f {
		b = e
		c = f
		goto a
	}
	aZ = m.G9
	if d == aZ {
		goto p
	}
	a0 = m.G10
	if d == a0 {
		goto p
	}
	a1 = m.G5
	if d != a1 {
		goto O
	}
p:
	a2 = m.G9
	aB = base.B2i32(d == a2)
	goto n
M:
	aY = m.Env.PyObject_GetAttr(m, x, S)
	a = m.M
	d = aY
	goto N
O:
	U = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= U {
		aB = U
		goto n
	}
	b = e
	c = d
	goto a
K:
	V = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, a3, z, a4)
	a = m.M
	if g == 0 {
		goto P
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		L = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	L = g
	goto e
P:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	a5 = m.G18
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, X, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	b = 427
	c = y
	goto a
q:
	Y = Fn945(m, z)
	a = m.M
	if Y != 0 {
		L = Y
		goto e
	}
	b = 427
	c = y
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
J:
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	B = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[11])))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, a8, B, a9)
	a = m.M
	if h == 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		K = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
	K = h
	goto g
R:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	ba = m.G18
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ab, bb)
	a = m.M
	if bc != 0 {
		goto S
	}
	b = 428
	c = A
	goto a
r:
	ac = Fn945(m, B)
	a = m.M
	if ac != 0 {
		K = ac
		goto g
	}
	b = 428
	c = A
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
I:
	ad = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	D = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[12])))
	be = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bd, D, be)
	a = m.M
	if i == 0 {
		goto T
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		J = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	J = i
	goto i
T:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	bf = m.G18
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, af, bg)
	a = m.M
	if bh != 0 {
		goto U
	}
	b = 429
	c = C
	goto a
s:
	ag = Fn945(m, D)
	a = m.M
	if ag != 0 {
		J = ag
		goto i
	}
	b = 429
	c = C
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
H:
	ah = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	bj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bi, F, bj)
	a = m.M
	if j == 0 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		I = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
	I = j
	goto k
V:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto t
	}
	bk = m.G18
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, aj, bl)
	a = m.M
	if bm != 0 {
		goto W
	}
	b = 430
	c = E
	goto a
t:
	ak = Fn945(m, F)
	a = m.M
	if ak != 0 {
		I = ak
		goto k
	}
	b = 430
	c = E
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
G:
	bn = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[14])))
	G = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if an == 0 {
		goto X
	}
	bp = m.T0[an].(func(*base.Module, int32, int32) int32)(m, G, am)
	a = m.M
	H = bp
Y:
	if H != 0 {
		goto Z
	}
	b = 431
	c = al
	goto a
X:
	bq = m.Env.PyObject_GetAttr(m, G, am)
	a = m.M
	H = bq
	goto Y
Z:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	return H
F:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		v = aq
		goto b
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	v = as
	goto b
C:
	bx = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[8])))
	by = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aE, O, by)
	a = m.M
	if s == 0 {
		goto aa
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if aI < 1073741824 {
		P = s
		aL = aI
		goto E
	}
	k = s
	goto c
D:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto ab
	}
	bu = m.G18
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, aG, bv)
	a = m.M
	if bw == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aH = Fn945(m, N)
	a = m.M
	if aH == 0 {
		b = e
		c = f
		goto a
	}
	k = aH
	goto c
aa:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ac
	}
	bz = m.G18
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aJ, bA)
	a = m.M
	if bB == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aK = Fn945(m, O)
	a = m.M
	if aK == 0 {
		b = e
		c = f
		goto a
	}
	k = aK
	goto c
}
func Fn1490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, ay, b, az, E, F, N, aA, aB, j, x, aC, aD, aE, y, O int32
	var k, aF, P, Q, R, z, aG, aH, aI, S, T, aJ, U, aK, V, aL int32
	var aM, g, t, W, aN, G, aO, u, X, Y, aP, aQ, aR, Z, h, aS int32
	var aa, aT, ab, aU, aV, l, ac, ad, c, ae, af, ag, ah, aW, aX, aY int32
	var aZ, ai, aj, ak, n, al, a0, a1, a2, a3, am, a4, a5, an, H, a6 int32
	var A, B, a7, ao, a8, I, a9, f, o, J, ba, bb, bc, bd, be, bf int32
	var bg, bh, ap, s, C, K, aq, i, e, ar, as, v, at, p, q, r int32
	var au, d, D, av, aw, ax, w int32
	var bi int64
	_, _ = aE, aI
	L = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	az = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == L {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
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
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 32330
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 100125
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, z+99579, b)
	a = m.M
b:
	ax = m.G1
	Fn1341(m, ax+32311, 504, ax+2240)
	a = m.M
	w = 0
e:
	m.G0 = b + 80
	return w
a:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		w = d
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		w = d
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aw
	if aw != 0 {
		w = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = d
	goto e
t:
	aJ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[16])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if V == 0 {
		goto u
	}
	aL = m.T0[V].(func(*base.Module, int32, int32) int32)(m, k, U)
	a = m.M
	g = aL
v:
	t = 0
	if g == t {
		p = t
		q = t
		r = t
		goto c
	}
	W = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[17])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[18])))
	aO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, aN, G, aO)
	a = m.M
	if u == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		h = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
	h = u
j:
	aS = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ab == 0 {
		goto x
	}
	aU = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, h, aa)
	a = m.M
	l = aU
y:
	if l != 0 {
		goto z
	}
	p = 0
	q = h
	r = g
c:
	Fn1327(m, r)
	a = m.M
	Fn1327(m, q)
	a = m.M
	Fn1327(m, p)
	a = m.M
	au = m.G1
	Fn1341(m, au+32311, 508, au+2240)
	a = m.M
	d = t
	goto a
A:
	if j == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	aF = m.G5
	if k != aF {
		goto t
	}
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		d = P
		goto a
	}
	R = m.G10
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	d = R
	goto a
h:
	if l2 != 1 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	k = y
	goto f
i:
	aA = m.G1
	aB = Fn1439(m, l3, l1+l2<<2, b+64, b+76, l2, E, aA+32330)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB < 0 {
		goto A
	}
	if l2 != 0 {
		k = j
		goto f
	}
	if j != 0 {
		k = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 32330
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 100125
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, x+99579, b+32)
	a = m.M
	goto b
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto i
u:
	aM = m.Env.PyObject_GetAttr(m, k, U)
	a = m.M
	g = aM
	goto v
k:
	at = 0
	p = at
	q = at
	r = g
	goto c
w:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto D
	}
	aP = m.G18
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, Y, aQ)
	a = m.M
	if aR == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Z = Fn1353(m, G)
	a = m.M
	if Z == 0 {
		goto k
	}
	h = Z
	goto j
x:
	aV = m.Env.PyObject_GetAttr(m, h, aa)
	a = m.M
	l = aV
	goto y
z:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	c = Fn1491(m, g, l)
	a = m.M
	if c == 0 {
		p = l
		q = 0
		r = g
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aW = m.G9
	if c == aW {
		goto o
	}
	aX = m.G10
	if c == aX {
		goto o
	}
	aY = m.G5
	if c != aY {
		goto E
	}
o:
	aZ = m.G9
	ak = base.B2i32(c == aZ)
F:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		goto G
	}
	if 1073741823 < n {
		goto p
	}
	al = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[19])))
	a2 = m.Env.PyObject_GetOptionalAttr(m, k, a1, b+64)
	a = m.M
	if a2 != 0 {
		goto H
	}
	a3 = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < am {
		goto I
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = am + 1
I:
	a5 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[18])))
	H = m.G5
	a6 = m.G9
	if an == H {
		i = H
		e = a6
		goto d
	}
	f = H
	o = an
J:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ba = m.G34
	if J != ba {
		goto K
	}
	s = f
	C = o
g:
	K = 0
	aq = m.Env.PyObject_RichCompare(m, s, C, int32(2))
	a = m.M
	if aq == K {
		p = K
		q = s
		r = K
		goto c
	}
	i = s
	e = aq
d:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v <= 1073741823 {
		goto L
	}
	d = e
	goto a
E:
	ai = 0
	aj = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ai <= aj {
		ak = aj
		goto F
	}
	p = 0
	q = c
	r = ai
	goto c
H:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == A {
		p = A
		q = A
		r = A
		goto c
	}
	a7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[18])))
	a8 = m.G5
	if ao != a8 {
		f = B
		o = ao
		goto J
	}
	I = m.G5
	a9 = m.G9
	if B == I {
		i = I
		e = a9
		goto d
	}
	s = B
	C = I
	goto g
G:
	if !(n <= 1073741823) {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		d = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto a
K:
	bb = m.G12
	if J != bb {
		goto M
	}
	bc = m.G9
	if f != o {
		s = f
		C = o
		goto g
	}
	i = f
	e = bc
	goto d
M:
	bd = m.G14
	if J != bd {
		s = f
		C = o
		goto g
	}
	be = m.G9
	if f == o {
		i = f
		e = be
		goto d
	}
	bf = m.G10
	bg = m.G9
	bh = m.Env.PyUnicode_Equal(m, f, o)
	a = m.M
	if bh != 0 {
		goto N
	}
	ap = bf
O:
	i = f
	e = ap
	goto d
N:
	ap = bg
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	if v == 1073741823 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = e
	goto a
}
func Fn1720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aF, b, aG, y, z, G, A, aH, aI, h, s, aJ, aK, aL, t int32
	var H, c, I, u, aM, aN, aO, J, K, L, aP, B, aQ, n, N, O int32
	var aR, aS, aT, P, Q, R, aU, aV, S, T, U, e, aW, aX, C, D int32
	var V, W, X, Y, k, o, Z, aa, ab, i, ac, ad, ae, af, v, d int32
	var ag, ah, aY, aZ, f, ai, E, aj, ak, al, am, an, ao, a0, a1, a2 int32
	var a3, a4, a5, a6, l, w, ap, aq, ar, as, p, at, au, q, av, aw int32
	var ax, ay, az, j, aA, aB, g, x, aC, aD, aE, r int32
	var a7 int64
	_, _, _ = aL, aO, a4
	F = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	aG = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	if l3 == F {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 41459
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 100125
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+99579, b+16)
	a = m.M
a:
	aE = m.G1
	Fn1535(m, aE+41441, 318, aE+1545)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		r = g
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		r = g
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = g
	goto e
c:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		g = j
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		g = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = j
	goto b
l:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if q == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	az = m.G1
	Fn1535(m, az+41441, 321, az+1545)
	a = m.M
	j = 0
	goto c
n:
	q = 0
	goto l
o:
	au = m.G1
	Fn1535(m, au+41441, 321, au+1545)
	a = m.M
	j = v
	goto c
d:
	at = m.G1
	Fn1535(m, at+41441, p, at+1545)
	a = m.M
	g = 0
	goto b
x:
	if I < 1 {
		goto y
	}
	L = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aP, B, aQ)
	a = m.M
	if n == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		e = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	e = n
p:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G23
	if aW == aX {
		goto A
	}
	k = 0
	o = e
	Z = b + 76
	aa = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	ab = 0
	i = Fn1528(m, o, Z, aa, ab)
	a = m.M
	if k == ab {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if i != 0 {
		goto C
	}
	p = 320
	goto d
D:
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
h:
	I = m.Env.PyObject_Size(m, c)
	a = m.M
	if I != -1 {
		goto x
	}
	p = 319
	goto d
j:
	if l2 != 1 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	c = t
	goto h
k:
	A = 0
	aH = m.G1
	aI = Fn1673(m, l3, l1+l2<<2, b+72, A, b+68, l2, y, aH+41459, A)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aI < A {
		goto D
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 41459
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 100125
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, s+99579, b+48)
	a = m.M
	goto a
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	goto k
y:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
G:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aV, b+72, int32(-2147483647), R)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto r
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if S != 0 {
		g = S
		goto b
	}
	p = 322
	goto d
z:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto s
	}
	aR = m.G18
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, O, aS)
	a = m.M
	if aT != 0 {
		goto H
	}
	p = 320
	goto d
s:
	P = Fn1538(m, B)
	a = m.M
	if P != 0 {
		e = P
		goto p
	}
	p = 320
	goto d
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
A:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
J:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto t
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	k = D
	o = C
	Z = b + 72
	aa = 2
	goto B
C:
	v = 0
	d = Fn1668(m, i, v, v)
	a = m.M
	if d == v {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
K:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aZ, b+72, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto i
	}
	E = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		ak = E
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj
L:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if f == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+56))
	if an == 0 {
		goto M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao != 0 {
		goto N
	}
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = m.G1
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, a1+58385, b)
	a = m.M
	goto n
N:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[24])))
	l = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, a6)
	a = m.M
	if l == 0 {
		goto n
	}
	w = Fn1721(m, f, l)
	a = m.M
	if w == 0 {
		q = l
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		j = w
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		j = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	j = w
	goto c
}
func Fn1939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aD, b, aE, x, y, I, aF, aG, j, p, aH, aI, aJ, q, J int32
	var c, z, aK, K, r, aL, aM, aN, L, N, aO, aP, aQ, aR, O, aS int32
	var aT, P, Q, aU, aV, R, S, T, U, aW, A, aX, k, V, W, aY int32
	var aZ, a0, X, f, Y, a1, a2, a3, a4, a5, a6, Z, aa, s, a7, a8 int32
	var g, a9, ab, ba, ac, bb, ad, ae, bc, bd, af, ag, be, h, t, ah int32
	var bf, bg, B, C, ai, aj, ak, al, l, am, D, an, n, ao, ap, aq int32
	var ar, as, at, au, av, i, E, u, v, aw, ax, ay, F, G, d, az int32
	var e, w, aA, aB, aC, o int32
	var bh int64
	_, _ = aJ, aN
	H = 0
	aD = m.G0
	b = aD - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aE = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == H {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 27097
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 100125
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+99579, b)
	a = m.M
c:
	aC = m.G1
	Fn1806(m, aC+27074, 81, aC+1136)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		o = e
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		o = e
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		o = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = e
	goto d
u:
	aO = m.G36
	if z == aO {
		goto v
	}
	aP = m.G36
	aQ = m.Env.PyType_IsSubtype(m, z, aP)
	a = m.M
	if aQ == 0 {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aR = m.G13
	O = Fn1802(m, aR, b+60, -2147483647)
	a = m.M
	if O != 0 {
		e = O
		goto b
	}
	d = 85
a:
	az = m.G1
	Fn1806(m, az+27074, d, az+1136)
	a = m.M
	e = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	e = c
	goto b
y:
	if j == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if aK&8 == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K <= 1073741823 {
		goto x
	}
	e = c
	goto b
j:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto f
k:
	aF = m.G1
	aG = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, x, aF+27097)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aG < 0 {
		goto y
	}
	if l2 != 0 {
		c = j
		goto f
	}
	if j != 0 {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 27097
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 100125
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+99579, b+32)
	a = m.M
	goto c
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto k
w:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+87)))
	if aT&16 == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
C:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	R = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), Q)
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
	if R != 0 {
		e = R
		goto b
	}
	d = 87
	goto a
B:
	U = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[26])))
	A = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27])))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aW, A, aX)
	a = m.M
	if k == 0 {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		f = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	f = k
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = m.G34
	if Y == a1 {
		goto g
	}
	a2 = m.G34
	a3 = m.Env.PyType_IsSubtype(m, Y, a2)
	a = m.M
	if a3 != 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if a5&1 != 0 {
		goto g
	}
	a6 = m.Env.PyObject_IsInstance(m, c, f)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if a6 != 0 {
		goto e
	}
	s = 91
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[29])))
	g = Fn1799(m, a8)
	a = m.M
	if g == 0 {
		d = s
		goto a
	}
	a9 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[30])))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ac == 0 {
		goto E
	}
	bb = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, g, ab)
	a = m.M
	h = bb
F:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto G
	}
	if 1073741823 < t {
		goto o
	}
	ah = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = m.G23
	if bf == bg {
		goto H
	}
	l = h
	am = b + 60
	D = 0
	an = -2147483648
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	n = Fn1802(m, l, am, an)
	a = m.M
	Fn1782(m, D)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		d = s
		goto a
	}
	aq = 0
	Fn1843(m, n, aq, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		d = s
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	at = 91
	if as == 0 {
		F = at
		G = n
		goto h
	}
	d = at
	goto a
D:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto q
	}
	aY = m.G18
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, W, aZ)
	a = m.M
	if a0 != 0 {
		goto J
	}
	d = 88
	goto a
q:
	X = Fn1809(m, A)
	a = m.M
	if X != 0 {
		f = X
		goto m
	}
	d = 88
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
h:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	d = F
	goto a
i:
	E = 0
	u = m.Env.PyUnicode_AsEncodedString(m, i, E, E)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == E {
		goto K
	}
	if 1073741823 < v {
		e = u
		goto b
	}
	aw = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		e = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = u
	goto b
E:
	be = m.Env.PyObject_GetAttr(m, g, ab)
	a = m.M
	h = be
	goto F
e:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G14
	if bc != bd {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		i = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
	i = c
	goto i
g:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
L:
	ag = m.Env.PyObject_Str(m, c)
	a = m.M
	if ag != 0 {
		i = ag
		goto i
	}
	d = 89
	goto a
G:
	if 1073741823 < t {
		d = s
		goto a
	}
	au = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	av = 91
	if au != 0 {
		d = av
		goto a
	}
	F = av
	G = g
	goto h
H:
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ai + 1
M:
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aj + 1
N:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	l = B
	am = b + 56
	D = C
	an = 1
	goto I
K:
	if !(v <= 1073741823) {
		d = 89
		goto a
	}
	ax = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 89
	if ax != 0 {
		d = ay
		goto a
	}
	F = ay
	G = i
	goto h
}
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aI, b, aJ, x, y, I, aK, aL, j, r, aM, aN, aO, s, J int32
	var c, K, aP, aQ, aR, L, t, aS, aT, aU, N, O, P, aV, z, aW int32
	var l, Q, R, aX, aY, aZ, S, f, a0, a1, A, B, T, U, V, W int32
	var X, n, k, Y, e, Z, aa, ab, ac, ad, a2, a3, a4, a5, ae, af int32
	var ag, ah, a6, a7, ai, aj, u, a8, a9, g, ba, ak, bb, al, bc, bd int32
	var h, v, am, be, bf, C, D, an, ao, ap, aq, ar, o, E, as, p int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, F, G, d, aE, i int32
	var w, aF, aG, aH, q int32
	var bg int64
	_, _ = aO, aU
	H = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aJ = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == H {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 26146
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+99579, b)
	a = m.M
b:
	aH = m.G1
	Fn1806(m, aH+26123, 289, aH+1136)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = i
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		q = i
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		q = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = i
	goto d
u:
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[26])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	aW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aV, z, aW)
	a = m.M
	if l == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		f = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	f = l
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = m.G23
	if a0 == a1 {
		goto w
	}
	X = b + 60
	n = f
	k = 0
	Y = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	e = Fn1802(m, n, X, Y)
	a = m.M
	if k == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ad = 292
	if e == 0 {
		d = ad
		goto a
	}
	a2 = m.G9
	if e == a2 {
		goto l
	}
	a3 = m.G10
	if e == a3 {
		goto l
	}
	a4 = m.G5
	if e != a4 {
		goto y
	}
l:
	a5 = m.G9
	af = base.B2i32(e == a5)
z:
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
	if af == 0 {
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G45
	if a6 != a7 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
	i = c
	goto c
C:
	if j == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G45
	if K == aP {
		goto D
	}
	aQ = m.G45
	aR = m.Env.PyType_IsSubtype(m, K, aQ)
	a = m.M
	if aR == 0 {
		goto u
	}
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	i = c
	goto c
h:
	if l2 != 1 {
		goto t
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
	goto f
i:
	aK = m.G1
	aL = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, x, aK+26146)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < 0 {
		goto C
	}
	if l2 != 0 {
		c = j
		goto f
	}
	if j != 0 {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 26146
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+99579, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto i
a:
	aE = m.G1
	Fn1806(m, aE+26123, d, aE+1136)
	a = m.M
	i = 0
	goto c
v:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto n
	}
	aX = m.G18
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, R, aY)
	a = m.M
	if aZ != 0 {
		goto G
	}
	d = 292
	goto a
n:
	S = Fn1809(m, z)
	a = m.M
	if S != 0 {
		f = S
		goto j
	}
	d = 292
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
w:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
H:
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	X = b + 56
	n = A
	k = B
	Y = 2
	goto x
g:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	d = G
	goto a
J:
	if 1073741823 < v {
		d = u
		goto a
	}
	aC = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	aD = 295
	if aC != 0 {
		d = aD
		goto a
	}
	F = g
	G = aD
	goto g
K:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		d = ad
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	aB = 292
	if aA == 0 {
		F = e
		G = aB
		goto g
	}
	d = aB
	goto a
y:
	ae = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ae < 0 {
		goto K
	}
	af = ae
	goto z
A:
	u = 295
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[29])))
	g = Fn1799(m, a9)
	a = m.M
	if g == 0 {
		d = u
		goto a
	}
	ba = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[32])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if al == 0 {
		goto L
	}
	bc = m.T0[al].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	h = bc
M:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto J
	}
	if 1073741823 < v {
		goto p
	}
	am = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	be = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bf = m.G23
	if be == bf {
		goto N
	}
	ar = b + 60
	o = h
	E = 0
	as = -2147483648
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	p = Fn1802(m, o, ar, as)
	a = m.M
	Fn1782(m, E)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if p == 0 {
		d = u
		goto a
	}
	av = 0
	Fn1843(m, p, av, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		d = u
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	ay = 295
	if ax == 0 {
		F = p
		G = ay
		goto g
	}
	d = ay
	goto a
B:
	aj = m.Env.PyFrozenSet_New(m, c)
	a = m.M
	if aj != 0 {
		i = aj
		goto c
	}
	d = 293
	goto a
L:
	bd = m.Env.PyObject_GetAttr(m, g, ak)
	a = m.M
	h = bd
	goto M
N:
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = an + 1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ao + 1
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	ar = b + 56
	o = C
	E = D
	as = 1
	goto O
}
func Fn2011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aK, b, aL, B, C, K, aM, aN, h, t, aO, aP, aQ, u, L int32
	var d, N, aR, D, aS, o, O, v, aT, aU, aV, P, Q, R, aW, aX int32
	var aY, S, T, g, U, w, V, W, X, Y, aZ, E, a0, p, Z, aa int32
	var a1, a2, a3, ab, ac, ad, e, a4, ae, a5, af, a6, a7, f, x, ag int32
	var a8, a9, k, i, ah, ai, aj, ak, ba, al, F, bb, am, j, an, q int32
	var r, ao, ap, s, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, l, aF, aG, aH, y, z, c, aI, G, bc, A, H, I int32
	var aJ, n int32
	var bd int64
	_, _ = aQ, aV
	J = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aL = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == J {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 27345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+99579, b)
	a = m.M
b:
	T = m.G1
	Fn1806(m, T+27322, 467, T+1136)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
l:
	if 1073741823 < I {
		n = A
		goto c
	}
	aJ = I + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	if aJ != 0 {
		n = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	n = A
	goto c
a:
	aI = m.G1
	Fn1806(m, aI+27322, c, aI+1136)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G != 0 {
		goto v
	}
	n = 0
	goto c
f:
	U = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if U == -1 {
		goto w
	}
	if 1073741823 < w {
		goto m
	}
	V = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if U == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		n = d
		goto c
	}
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	A = d
	H = d
	I = X
	goto l
y:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto n
	}
	aW = m.G18
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, R, aX)
	a = m.M
	if aY != 0 {
		goto z
	}
	c = 468
	goto a
A:
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	N = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[26])))
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aR, D, aS)
	a = m.M
	if o == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		g = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
	g = o
	goto f
j:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto g
k:
	aM = m.G1
	aN = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, B, aM+27345)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto A
	}
	if l2 != 0 {
		d = h
		goto g
	}
	if h != 0 {
		d = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 27345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+99579, b+32)
	a = m.M
	goto b
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
n:
	S = Fn1809(m, D)
	a = m.M
	if S != 0 {
		g = S
		goto f
	}
	c = 468
	goto a
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
d:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = y
	goto a
h:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[34])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto D
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	f = a6
E:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto F
	}
	if 1073741823 < x {
		goto o
	}
	ag = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = m.G23
	if a8 != a9 {
		goto G
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
H:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
I:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[35])))
	if al == 0 {
		goto J
	}
	j = al
	an = b + 56
	q = k
	r = i
	ao = 1
K:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
L:
	s = m.Env.PyObject_Vectorcall(m, q, an, ao, j)
	a = m.M
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	aw = 471
	if s == 0 {
		c = aw
		goto a
	}
	ax = 0
	Fn1843(m, s, ax, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		c = aw
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	aA = 471
	if az == 0 {
		y = aA
		z = s
		goto d
	}
	c = aA
	goto a
w:
	if w <= 1073741823 {
		goto M
	}
	c = 468
	goto a
x:
	Y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[26])))
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[29])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, E, a0)
	a = m.M
	if p == 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		e = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	e = p
	goto h
N:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto s
	}
	a1 = m.G18
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, aa, a2)
	a = m.M
	if a3 != 0 {
		goto O
	}
	c = 471
	goto a
s:
	ab = Fn1809(m, E)
	a = m.M
	if ab != 0 {
		e = ab
		goto h
	}
	c = 471
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
M:
	ac = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	ad = 468
	if ac == 0 {
		y = ad
		z = g
		goto d
	}
	c = ad
	goto a
D:
	a7 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	f = a7
	goto E
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF <= 1073741823 {
		goto P
	}
	c = 471
	goto a
Q:
	l = f
	goto e
F:
	if x <= 1073741823 {
		goto R
	}
	c = 471
	goto a
J:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB <= 1073741823 {
		goto S
	}
	l = k
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	bb = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[35])))
	if am == F {
		goto Q
	}
	j = am
	an = b + 60
	q = f
	r = F
	ao = -2147483648
	goto K
S:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		l = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = k
	goto e
R:
	aD = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 471
	if aD == 0 {
		y = aE
		z = e
		goto d
	}
	c = aE
	goto a
P:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	aH = 471
	if aG != 0 {
		c = aH
		goto a
	}
	y = aH
	z = l
	goto d
v:
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	A = 0
	H = G
	I = bc
	goto l
}
func Fn2012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aK, b, aL, B, C, K, aM, aN, h, t, aO, aP, aQ, u, L int32
	var d, N, aR, D, aS, o, O, v, aT, aU, aV, P, Q, R, aW, aX int32
	var aY, S, T, g, U, w, V, W, X, Y, aZ, E, a0, p, Z, aa int32
	var a1, a2, a3, ab, ac, ad, e, a4, ae, a5, af, a6, a7, f, x, ag int32
	var a8, a9, k, i, ah, ai, aj, ak, ba, al, F, bb, am, j, an, q int32
	var r, ao, ap, s, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, l, aF, aG, aH, y, z, c, aI, G, bc, A, H, I int32
	var aJ, n int32
	var bd int64
	_, _ = aQ, aV
	J = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aL = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == J {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 27303
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+99579, b)
	a = m.M
b:
	T = m.G1
	Fn1806(m, T+27280, 474, T+1136)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
l:
	if 1073741823 < I {
		n = A
		goto c
	}
	aJ = I + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	if aJ != 0 {
		n = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	n = A
	goto c
a:
	aI = m.G1
	Fn1806(m, aI+27280, c, aI+1136)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G != 0 {
		goto v
	}
	n = 0
	goto c
f:
	U = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if U == -1 {
		goto w
	}
	if 1073741823 < w {
		goto m
	}
	V = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if U == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		n = d
		goto c
	}
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	A = d
	H = d
	I = X
	goto l
y:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto n
	}
	aW = m.G18
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, R, aX)
	a = m.M
	if aY != 0 {
		goto z
	}
	c = 475
	goto a
A:
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	N = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[26])))
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[36])))
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aR, D, aS)
	a = m.M
	if o == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		g = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
	g = o
	goto f
j:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto g
k:
	aM = m.G1
	aN = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, B, aM+27303)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto A
	}
	if l2 != 0 {
		d = h
		goto g
	}
	if h != 0 {
		d = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 27303
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+99579, b+32)
	a = m.M
	goto b
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
n:
	S = Fn1809(m, D)
	a = m.M
	if S != 0 {
		g = S
		goto f
	}
	c = 475
	goto a
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
d:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = y
	goto a
h:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[37])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto D
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	f = a6
E:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto F
	}
	if 1073741823 < x {
		goto o
	}
	ag = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = m.G23
	if a8 != a9 {
		goto G
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
H:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
I:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[35])))
	if al == 0 {
		goto J
	}
	j = al
	an = b + 56
	q = k
	r = i
	ao = 1
K:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
L:
	s = m.Env.PyObject_Vectorcall(m, q, an, ao, j)
	a = m.M
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	aw = 478
	if s == 0 {
		c = aw
		goto a
	}
	ax = 0
	Fn1843(m, s, ax, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		c = aw
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	aA = 478
	if az == 0 {
		y = aA
		z = s
		goto d
	}
	c = aA
	goto a
w:
	if w <= 1073741823 {
		goto M
	}
	c = 475
	goto a
x:
	Y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[26])))
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[29])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, E, a0)
	a = m.M
	if p == 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		e = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	e = p
	goto h
N:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto s
	}
	a1 = m.G18
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, aa, a2)
	a = m.M
	if a3 != 0 {
		goto O
	}
	c = 478
	goto a
s:
	ab = Fn1809(m, E)
	a = m.M
	if ab != 0 {
		e = ab
		goto h
	}
	c = 478
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
M:
	ac = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	ad = 475
	if ac == 0 {
		y = ad
		z = g
		goto d
	}
	c = ad
	goto a
D:
	a7 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	f = a7
	goto E
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF <= 1073741823 {
		goto P
	}
	c = 478
	goto a
Q:
	l = f
	goto e
F:
	if x <= 1073741823 {
		goto R
	}
	c = 478
	goto a
J:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB <= 1073741823 {
		goto S
	}
	l = k
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	bb = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[35])))
	if am == F {
		goto Q
	}
	j = am
	an = b + 60
	q = f
	r = F
	ao = -2147483648
	goto K
S:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		l = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = k
	goto e
R:
	aD = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 478
	if aD == 0 {
		y = aE
		z = e
		goto d
	}
	c = aE
	goto a
P:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	aH = 478
	if aG != 0 {
		c = aH
		goto a
	}
	y = aH
	z = l
	goto d
v:
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	A = 0
	H = G
	I = bc
	goto l
}
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aG, b, aH, z, A, L, aI, aJ, h, r, aK, aL, aM, s, N int32
	var g, B, f, O, aN, aO, aP, t, aQ, aR, aS, P, Q, R, S, u int32
	var T, U, V, W, aT, C, aU, l, X, Y, aV, aW, aX, Z, D, aa int32
	var e, aY, ab, aZ, ac, a0, a1, d, v, ad, ae, af, a2, a3, a4, a5 int32
	var a6, w, i, ag, ah, ai, aj, a7, a8, ak, E, a9, al, n, o, j int32
	var am, an, ao, p, ap, aq, ar, as, at, au, x, av, aw, ax, ay, az int32
	var F, aA, q, G, aB, aC, c, aD, H, ba, I, J, y, aE, aF, k int32
	var bb int64
	_, _, _, _ = aM, aP, aS, a4
	K = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	aH = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	if l3 == K {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 28371
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+99579, b+32)
	a = m.M
b:
	aF = m.G1
	Fn1806(m, aF+28318, 551, aF+1136)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
i:
	if 1073741823 < J {
		k = y
		goto c
	}
	aE = J + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	if aE != 0 {
		k = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = y
	goto c
a:
	aD = m.G1
	Fn1806(m, aD+28318, c, aD+1136)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H != 0 {
		goto t
	}
	k = 0
	goto c
u:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
v:
	S = m.Env.PyObject_IsInstance(m, g, f)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if S == -1 {
		goto w
	}
	if 1073741823 < u {
		goto j
	}
	T = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if S == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		k = g
		goto c
	}
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	I = g
	J = V
	y = g
	goto i
y:
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if f != 0 {
		goto u
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 70010
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, O+54049, b)
	a = m.M
	c = 552
	goto a
g:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	g = s
	goto d
h:
	aI = m.G1
	aJ = Fn1933(m, l3, l1+l2<<2, b+88, b+84, l2, z, aI+28371)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aJ < 0 {
		goto y
	}
	if l2 != 0 {
		g = h
		goto d
	}
	if h != 0 {
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 28371
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 100125
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+99579, b+64)
	a = m.M
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto h
e:
	aY = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[38])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ac == 0 {
		goto B
	}
	a0 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, ab)
	a = m.M
	d = a0
C:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto D
	}
	if 1073741823 < v {
		goto k
	}
	ad = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ae != 0 {
		goto E
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af + 70010
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, af+54049, b+16)
	a = m.M
	q = d
l:
	G = 554
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		c = G
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		c = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = G
	goto a
w:
	D = 552
	if 1073741823 < u {
		c = D
		goto a
	}
	aa = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = D
	goto a
x:
	W = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[26])))
	C = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[29])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aT, C, aU)
	a = m.M
	if l == 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	e = l
	goto e
F:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto m
	}
	aV = m.G18
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, Y, aW)
	a = m.M
	if aX != 0 {
		goto G
	}
	c = 554
	goto a
m:
	Z = Fn1809(m, C)
	a = m.M
	if Z != 0 {
		e = Z
		goto e
	}
	c = 554
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
B:
	a1 = m.Env.PyObject_GetAttr(m, e, ab)
	a = m.M
	d = a1
	goto C
D:
	F = 554
	if 1073741823 < v {
		c = F
		goto a
	}
	aA = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = F
	goto a
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G23
	if a5 != a6 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
I:
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
J:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	a8 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[39])))
	if ak == 0 {
		goto K
	}
	n = i
	o = w
	j = ak
	am = b + 88
	an = 1
L:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
M:
	p = m.Env.PyObject_Vectorcall(m, o, am, an, j)
	a = m.M
	if n == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	x = 554
	if p == 0 {
		c = x
		goto a
	}
	av = 0
	Fn1843(m, p, av, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		c = x
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = x
	goto a
K:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	q = w
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	a9 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[39])))
	if al == E {
		q = d
		goto l
	}
	n = E
	o = d
	j = al
	am = b + 92
	an = -2147483648
	goto L
t:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	I = H
	J = ba
	y = 0
	goto i
}
func Fn2249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aM, b, aN, l, u, K, aO, aP, v, L, w, x, y, z, N int32
	var A, O, B, aQ, P, Q, R, C, S, D, T, U, aR, i, V, W int32
	var X, Y, Z, aa, ab, ac, n, ad, c, ae, af, aS, aT, h, ag, ah int32
	var ai, e, o, aj, ak, al, aU, aV, j, am, E, an, ao, ap, aW, aq int32
	var ar, p, F, aX, q, aY, aZ, a0, a1, a2, as, at, a3, a4, d, au int32
	var av, a5, a6, aw, ax, ay, G, r, H, az, aA, aB, aC, aD, aE, aF int32
	var I, f, g, aG, aH, s, a7, a8, a9, aI, ba, bb, bc, t, aJ, aK int32
	var aL, k int32
	var bd int64
	_, _, _ = a0, a9, bc
	J = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aN = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	if l3 == J {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 38356
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 100125
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+99579, b)
	a = m.M
d:
	aL = m.G1
	Fn2157(m, aL+38339, 101, aL+2030)
	a = m.M
	k = 0
e:
	m.G0 = b + 96
	return k
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI + 38356
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, aI+100081, b+64)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 38356
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 100125
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, s+99579, b+32)
	a = m.M
	goto c
b:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		k = g
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		k = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
	goto e
k:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2157(m, aE+38339, 113, aE+2030)
	a = m.M
	I = 0
	if aF == I {
		k = I
		goto e
	}
	f = aF
	g = I
	goto b
a:
	aC = m.G1
	Fn2157(m, aC+38339, 113, aC+2030)
	a = m.M
	f = c
	g = 0
	goto b
v:
	if 1073741823 < o {
		goto a
	}
	aB = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB == 0 {
		aD = h
		goto k
	}
	goto a
l:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if d == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G32
	if a5 != a6 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto x
	}
	f = c
	g = d
	goto b
n:
	a4 = m.Env.PyObject_VectorcallDict(m, p, aq, int32(-2147483646), int32(0))
	a = m.M
	d = a4
	goto l
o:
	at = *(*int32)(unsafe.Add(a, uint32(p+as)))
	if at == 0 {
		goto n
	}
	a3 = m.T0[at].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, aq, -2147483646, 0)
	a = m.M
	d = a3
	goto l
y:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if a1&8 == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	as = a2
	goto o
z:
	if R != -1 {
		goto u
	}
	goto c
f:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
A:
	af = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	h = m.Env.PyObject_VectorcallMethod(m, aT, b+80, int32(-2147483646), int32(0))
	a = m.M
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
	if h == 0 {
		goto a
	}
	ai = 0
	e = Fn2235(m, h, ai)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == ai {
		goto v
	}
	if 1073741823 < o {
		goto q
	}
	aj = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
B:
	al = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	j = m.Env.PyObject_VectorcallMethod(m, aV, b+80, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto g
	}
	E = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ao = E
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto g
	}
	ao = an
C:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	aW = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aq = b + 84
	ar = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[45])))
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[46])))
	if F != aX {
		goto y
	}
	as = 24
	goto o
h:
	if l2 != 1 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	c = n
	goto f
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+87)))
	if aP&4 == 0 {
		goto E
	}
	v = l2 << 2
	L = l1 + v
	w = b + 80 + v
	x = 0
F:
	y = x << 2
	z = *(*int32)(unsafe.Add(a, uint32(l3+16+y)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N == 0 {
		goto G
	}
	A = w + 4
	O = N
	B = b + 72 + v
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aQ == z {
		goto I
	}
	P = 4
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if Q != 0 {
		A = A + P
		O = Q
		B = B + P
		goto H
	}
G:
	R = Fn2250(m, z, b+80, w, b+76)
	a = m.M
	if R != 1 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(L+y)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
K:
	U = x + 1
	if U != l {
		x = U
		goto F
	}
L:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 0 < l2 {
		c = i
		goto f
	}
	V = (1 - l2) & 7
	if V == 0 {
		aa = l2
		goto M
	}
	W = l2
	X = V
N:
	if i == 0 {
		goto j
	}
	Y = W + 1
	Z = X + -1
	if Z != 0 {
		W = Y
		X = Z
		goto N
	}
	aa = Y
M:
	if uint32(l2+6) < 7 {
		c = i
		goto f
	}
	ab = aa + -1
O:
	if i == 0 {
		goto j
	}
	ac = ab + 8
	if ac != 0 {
		ab = ac
		goto O
	}
	c = i
	goto f
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto i
E:
	aR = Fn2251(m, l3, b+80, b+72, l2, l)
	a = m.M
	if aR < 0 {
		goto c
	}
	goto L
I:
	D = *(*int32)(unsafe.Add(a, uint32(L+y)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	goto K
R:
	if 1073741823 < G {
		goto a
	}
	aA = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto a
	}
	aD = d
	goto k
r:
	if 1073741823 < H {
		f = c
		g = r
		goto b
	}
	az = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		f = c
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = r
	goto b
w:
	ay = m.Env.PySequence_Tuple(m, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		goto R
	}
	r = ay
	H = G
	goto r
x:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	r = d
	H = ax
	goto r
}
func Fn2510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, w, aO, x, n, aP, aQ, h, aR, I, aS, J, y, K, aT int32
	var L, aU, N, z, O, aV, P, aW, Q, A, R, aX, S, aY, T, aZ int32
	var e, a0, U, a1, V, a2, W, a3, i, o, a4, a5, a6, X, Y, p int32
	var Z, aa, q, ab, ac, r, ad, ae, af, B, C, D, E, ag, a7, F int32
	var a8, j, ah, ai, a9, ba, bb, aj, d, bc, bd, G, H, ak, al, am int32
	var an, c, f, ao, ap, aq, be, g, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, k, s, aE, aF, t, aG, aH, u, aI, aJ, v int32
	var aK, aL, l int32
	var aM, bf, bg int64
	_ = a6
	aN = m.G0
	b = aN - 80
	m.G0 = b
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	w = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bf = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x <= -1 {
		goto a
	}
	if x == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	n = 0
	aP = m.G1
	aQ = Fn2467(m, l3, l1+l2<<2, b+48, n, b+32, n, x, aP+66605, n)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ < n {
		goto t
	}
	if h != 0 {
		y = h
		goto u
	}
	aR = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < I {
		goto v
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = I + 1
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	y = J
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K != 0 {
		z = K
		goto w
	}
	aT = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < L {
		goto x
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = L + 1
x:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	z = N
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O != 0 {
		A = O
		goto y
	}
	aV = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < P {
		goto z
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = P + 1
z:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	A = Q
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R != 0 {
		B = y
		C = R
		D = z
		E = A
		goto n
	}
	aX = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < S {
		goto A
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = S + 1
A:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	B = y
	C = T
	D = z
	E = A
n:
	ag = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[50])))
	F = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[51])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if j == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
	d = j
o:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G23
	if bc == bd {
		goto C
	}
	c = 0
	f = d
	ao = b + 48 | 4
	ap = -2147483648
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aq = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	g = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[53])))
	if g == 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
F:
	as = m.Env.PyObject_Vectorcall(m, f, ao, ap, g)
	a = m.M
	if c == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if as == 0 {
		goto b
	}
	k = as
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if u == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v == 0 {
		l = k
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		l = k
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = k
c:
	m.G0 = b + 80
	return l
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	af = m.G1
	Fn2362(m, af+66579, 913, af+2486)
	a = m.M
	l = 0
	goto c
t:
	if h == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66605
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, o+99579, b)
	a = m.M
	goto a
l:
	if l2 != 0 {
		goto m
	}
	aZ = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if e < 1073741824 {
		goto H
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
I:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
J:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
r:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	B = i
	C = i
	D = i
	E = i
	goto n
K:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = e + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	if e == 1073741821 {
		goto r
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = e + 4
	goto r
L:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	if e < 1073741822 {
		goto K
	}
	goto J
H:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	if e != 1073741823 {
		goto L
	}
	goto I
b:
	aD = m.G1
	Fn2362(m, aD+66579, 938, aD+2486)
	a = m.M
	k = 0
	goto G
B:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto M
	}
	a9 = m.G18
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ai, ba)
	a = m.M
	if bb == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aj = Fn2378(m, F)
	a = m.M
	if aj == 0 {
		goto b
	}
	d = aj
	goto o
C:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
N:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
O:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	c = H
	f = G
	ao = b + 48
	ap = 1
	goto D
E:
	if c == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aD, b, aE, C, D, Q, aF, aG, j, t, aH, aI, aJ, u, R int32
	var e, aK, S, aL, T, aM, v, aN, aO, aP, U, V, aQ, g, q, aR int32
	var W, aS, X, aT, aU, c, E, Y, Z, F, aV, aa, ab, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, w, G, a7, H, x, ac, d, a8 int32
	var ad, a9, ae, ba, bb, k, af, bc, y, bd, be, bf, ag, f, ah, ai int32
	var bg, aj, bh, ak, bi, bj, h, bk, z, bl, bm, bn, al, i, am, an int32
	var I, bo, bp, bq, ao, br, bs, bt, A, J, K, L, ap, aq, ar, N int32
	var O, as, at, au, av, aw, ax, ay, l, n, o, p, az, r, B, aA int32
	var aB, aC, s int32
	var bu int64
	_, _ = aJ, aP
	P = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aE = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == P {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+99579, b)
	a = m.M
a:
	aC = m.G1
	Fn2794(m, aC+83881, 652, aC+779)
	a = m.M
	s = 0
c:
	m.G0 = b + 96
	return s
h:
	q = 0
	if g == q {
		l = q
		n = q
		o = q
		p = q
		goto b
	}
	aR = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[56])))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if X == 0 {
		goto v
	}
	aT = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = aT
w:
	if c != 0 {
		goto x
	}
	E = 0
	l = E
	n = E
	o = E
	p = g
b:
	Fn2762(m, p)
	a = m.M
	Fn2762(m, n)
	a = m.M
	Fn2762(m, l)
	a = m.M
	Fn2762(m, o)
	a = m.M
	az = m.G1
	Fn2794(m, az+83881, 653, az+779)
	a = m.M
	r = q
y:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		s = r
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		s = r
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = r
	goto c
z:
	aQ = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	g = aQ
	goto h
A:
	if j == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[55])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto z
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	g = aM
	goto h
f:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	e = u
	goto d
g:
	aF = m.G1
	aG = Fn2901(m, l3, l1+l2<<2, b+64, b+60, l2, C, aF+84038)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG < 0 {
		goto A
	}
	if l2 != 0 {
		e = j
		goto d
	}
	if j != 0 {
		e = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+99579, b+32)
	a = m.M
	goto a
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto g
v:
	aU = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = aU
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G14
	if F != aV {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa <= 1073741823 {
		goto E
	}
	d = c
e:
	a8 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[58])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ae == 0 {
		goto F
	}
	ba = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	k = ba
G:
	if k != 0 {
		goto H
	}
	af = 0
	N = af
	O = af
j:
	l = N
	n = 0
	o = O
	p = d
	goto b
k:
	if 1073741823 < H {
		d = x
		goto e
	}
	ac = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		d = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	goto e
D:
	aW = m.G12
	if F != aW {
		goto I
	}
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = aZ
l:
	if w != 0 {
		goto J
	}
	G = 0
	l = G
	n = c
	o = G
	p = G
	goto b
E:
	ab = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	H = ab
	x = c
	goto k
I:
	a0 = m.G34
	if F == a0 {
		a1 = m.G34
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
		a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		w = a3
		goto l
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[57])))
	a6 = m.Env.PyObject_Format(m, c, a5)
	a = m.M
	w = a6
	goto l
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	H = a7
	x = w
	goto k
F:
	bb = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	k = bb
	goto G
m:
	ay = 0
	l = ay
	n = k
	o = ay
	p = d
	goto b
K:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	r = ar
	goto y
H:
	bc = m.G1
	y = m.Env.PyObject_Repr(m, k)
	a = m.M
	if y == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[57])))
	be = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bf = m.G14
	if be == bf {
		f = y
		goto L
	}
	ag = Fn2941(m, y, bd)
	a = m.M
	if ag == 0 {
		goto m
	}
	f = ag
L:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[59])))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto M
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	h = bi
N:
	if h != 0 {
		goto O
	}
	N = f
	O = 0
	goto j
M:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	h = bj
	goto N
O:
	bk = m.G1
	z = m.Env.PyObject_Repr(m, h)
	a = m.M
	if z == 0 {
		l = f
		n = h
		o = 0
		p = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[57])))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = m.G14
	if bm == bn {
		i = z
		goto r
	}
	al = Fn2941(m, z, bl)
	a = m.M
	if al != 0 {
		i = al
		goto r
	}
	l = f
	n = h
	o = 0
	p = d
	goto b
r:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	I = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	A = 25
	J = 31
	K = 2
	L = 7
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ar = Fn2942(m, b+64, 6, br+bs+bt+A, ao<<(uint(A)%32)>>(uint(J)%32)+int32(uint32(ao)>>(uint(K)%32))&L|(ap<<(uint(A)%32)>>(uint(J)%32)+int32(uint32(ap)>>(uint(K)%32))&L)|(aq<<(uint(A)%32)>>(uint(J)%32)+int32(uint32(aq)>>(uint(K)%32))&L))
	a = m.M
	if ar != 0 {
		goto K
	}
	N = f
	O = i
	goto j
}
func Fn3058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aA, b, I, p, J, w, K, x, L, y, N, aB, aC, z, O int32
	var A, P, B, Q, q, aD, aE, aF, aG, aH, R, S, C, D, aI, E int32
	var F, e, f, aJ, aK, aL, aM, T, i, j, g, U, V, W, aN, aO int32
	var aP, aQ, X, aR, aS, aT, Y, Z, aa, G, aU, aV, k, aW, c, ab int32
	var ac, l, ad, r, ae, aX, aY, af, ag, ah, ai, aj, ak, al, aZ, a0 int32
	var a1, a2, a3, am, h, an, ao, d, ap, aq, ar, as, n, s, a4, a5 int32
	var a6, t, at, au, u, av, aw, v, ax, ay, az, o int32
	var a7, a8 int64
	_, _, _, _, _ = aF, aP, aT, a3, a6
	H = 0
	aA = m.G0
	b = aA - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	I = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	if l3 == H {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 63169
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 20997
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+99579, b+48)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	az = m.G1
	Fn2794(m, az+63122, 2022, az+779)
	a = m.M
	o = 0
e:
	m.G0 = b + 144
	return o
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s + 63169
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 20997
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, s+99579, b+80)
	a = m.M
	goto c
x:
	n = f + 2
	goto b
y:
	n = f + 3
	goto b
z:
	n = l2 + D
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if V != 0 {
		goto A
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 55463
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, W+54049, b)
	a = m.M
B:
	Y = m.G1
	Fn2794(m, Y+63122, 2023, Y+779)
	a = m.M
	Z = 0
	if g != 0 {
		h = Z
		goto g
	}
	d = Z
j:
	if j == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		o = d
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		o = d
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		o = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = d
	goto e
o:
	R = 3
	S = l2 & R
	if S == R {
		F = l2
		goto C
	}
	C = b + 128 + l2<<2
	D = 0
D:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if aI == 0 {
		goto z
	}
	E = D + 1
	if S^E != 3 {
		C = C + 4
		D = E
		goto D
	}
	F = l2 + E
C:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 128 + F<<2
	f = F
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == 0 {
		n = f
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aK != 0 {
		goto F
	}
	n = f + 1
	goto b
u:
	aG = m.G1
	aH = Fn2901(m, l3, J, b+112, b+128, l2, p, aG+63169)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto o
l:
	if l2 != 3 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	aB = m.G1
	aC = Fn2901(m, l3, J, b+112, b+128, l2, p, aB+63169)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	goto m
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	goto n
F:
	aL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aL == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aM == 0 {
		goto y
	}
	T = f + 4
	if T != 3 {
		e = e + 16
		f = T
		goto E
	}
	goto f
g:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		d = h
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		d = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = h
	goto j
M:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if G == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aU == 0 {
		goto p
	}
	aV = m.G5
	k = m.Env.PySlice_New(m, j, i, aV)
	a = m.M
	if k == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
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
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(U)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ad <= r {
		goto r
	}
	if r <= ad>>1 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(aX+r<<2))) = c
s:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		h = ah
		goto g
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	h = aj
	goto g
A:
	aQ = m.G5
	if V != aQ {
		goto M
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 62175
	aR = m.G4
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, X+99830, b+16)
	a = m.M
	goto B
a:
	am = m.G1
	Fn2794(m, am+63122, 2023, am+779)
	a = m.M
	h = 0
	goto g
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = m.G1
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, a0+58385, b+32)
	a = m.M
	goto a
O:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
r:
	aY = m.Env.PyList_Append(m, l, c)
	a = m.M
	if aY == -1 {
		goto O
	}
	goto s
	goto s
}
func Fn3059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aA, b, I, p, J, w, K, x, L, y, N, aB, aC, z, O int32
	var A, P, B, Q, q, aD, aE, aF, aG, aH, R, S, C, D, aI, E int32
	var F, e, f, aJ, aK, aL, aM, T, i, j, g, U, V, W, aN, aO int32
	var aP, aQ, X, aR, aS, aT, Y, Z, aa, G, aU, aV, k, aW, c, ab int32
	var ac, l, ad, r, ae, aX, aY, af, ag, ah, ai, aj, ak, al, aZ, a0 int32
	var a1, a2, a3, am, h, an, ao, d, ap, aq, ar, as, n, s, a4, a5 int32
	var a6, t, at, au, u, av, aw, v, ax, ay, az, o int32
	var a7, a8 int64
	_, _, _, _, _ = aF, aP, aT, a3, a6
	H = 0
	aA = m.G0
	b = aA - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	I = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	if l3 == H {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 47109
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 20997
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+99579, b+48)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	az = m.G1
	Fn2794(m, az+47062, 2025, az+779)
	a = m.M
	o = 0
e:
	m.G0 = b + 144
	return o
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s + 47109
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 20997
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, s+99579, b+80)
	a = m.M
	goto c
x:
	n = f + 2
	goto b
y:
	n = f + 3
	goto b
z:
	n = l2 + D
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if V != 0 {
		goto A
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 47112
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, W+54049, b)
	a = m.M
B:
	Y = m.G1
	Fn2794(m, Y+47062, 2026, Y+779)
	a = m.M
	Z = 0
	if g != 0 {
		h = Z
		goto g
	}
	d = Z
j:
	if j == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		o = d
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		o = d
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		o = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = d
	goto e
o:
	R = 3
	S = l2 & R
	if S == R {
		F = l2
		goto C
	}
	C = b + 128 + l2<<2
	D = 0
D:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if aI == 0 {
		goto z
	}
	E = D + 1
	if S^E != 3 {
		C = C + 4
		D = E
		goto D
	}
	F = l2 + E
C:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 128 + F<<2
	f = F
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == 0 {
		n = f
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aK != 0 {
		goto F
	}
	n = f + 1
	goto b
u:
	aG = m.G1
	aH = Fn2901(m, l3, J, b+112, b+128, l2, p, aG+47109)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto o
l:
	if l2 != 3 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	aB = m.G1
	aC = Fn2901(m, l3, J, b+112, b+128, l2, p, aB+47109)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	goto m
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	goto n
F:
	aL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aL == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aM == 0 {
		goto y
	}
	T = f + 4
	if T != 3 {
		e = e + 16
		f = T
		goto E
	}
	goto f
g:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		d = h
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		d = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = h
	goto j
M:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if G == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aU == 0 {
		goto p
	}
	aV = m.G5
	k = m.Env.PySlice_New(m, j, i, aV)
	a = m.M
	if k == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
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
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(U)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ad <= r {
		goto r
	}
	if r <= ad>>1 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(aX+r<<2))) = c
s:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		h = ah
		goto g
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	h = aj
	goto g
A:
	aQ = m.G5
	if V != aQ {
		goto M
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 62175
	aR = m.G4
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, X+99830, b+16)
	a = m.M
	goto B
a:
	am = m.G1
	Fn2794(m, am+47062, 2026, am+779)
	a = m.M
	h = 0
	goto g
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = m.G1
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, a0+58385, b+32)
	a = m.M
	goto a
O:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
r:
	aY = m.Env.PyList_Append(m, l, c)
	a = m.M
	if aY == -1 {
		goto O
	}
	goto s
	goto s
}
func Fn3067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aD, b, aE, B, C, Q, aF, aG, j, t, aH, aI, aJ, u, R int32
	var e, aK, S, aL, T, aM, v, aN, aO, aP, U, V, aQ, g, q, aR int32
	var W, aS, X, aT, aU, c, D, Y, Z, E, aV, aa, ab, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, w, F, a7, G, x, ac, d, a8 int32
	var ad, a9, ae, ba, bb, k, af, bc, y, bd, be, bf, ag, f, ah, ai int32
	var bg, aj, bh, ak, bi, bj, h, bk, z, bl, bm, bn, al, i, am, an int32
	var H, bo, bp, bq, ao, br, bs, bt, I, J, K, L, ap, aq, ar, N int32
	var O, as, at, au, av, aw, ax, ay, l, n, o, p, az, r, A, aA int32
	var aB, aC, s int32
	var bu int64
	_, _ = aJ, aP
	P = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aE = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == P {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+99579, b)
	a = m.M
a:
	aC = m.G1
	Fn2794(m, aC+82809, 2142, aC+779)
	a = m.M
	s = 0
c:
	m.G0 = b + 96
	return s
h:
	q = 0
	if g == q {
		l = q
		n = q
		o = q
		p = q
		goto b
	}
	aR = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[56])))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if X == 0 {
		goto v
	}
	aT = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = aT
w:
	if c != 0 {
		goto x
	}
	D = 0
	l = D
	n = D
	o = D
	p = g
b:
	Fn2762(m, p)
	a = m.M
	Fn2762(m, n)
	a = m.M
	Fn2762(m, l)
	a = m.M
	Fn2762(m, o)
	a = m.M
	az = m.G1
	Fn2794(m, az+82809, 2143, az+779)
	a = m.M
	r = q
y:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		s = r
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
z:
	aQ = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	g = aQ
	goto h
A:
	if j == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[55])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto z
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	g = aM
	goto h
f:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	e = u
	goto d
g:
	aF = m.G1
	aG = Fn2901(m, l3, l1+l2<<2, b+64, b+60, l2, B, aF+84038)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG < 0 {
		goto A
	}
	if l2 != 0 {
		e = j
		goto d
	}
	if j != 0 {
		e = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+99579, b+32)
	a = m.M
	goto a
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto g
v:
	aU = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = aU
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G14
	if E != aV {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa <= 1073741823 {
		goto E
	}
	d = c
e:
	a8 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[65])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ae == 0 {
		goto F
	}
	ba = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	k = ba
G:
	if k != 0 {
		goto H
	}
	af = 0
	N = af
	O = af
j:
	l = N
	n = 0
	o = O
	p = d
	goto b
k:
	if 1073741823 < G {
		d = x
		goto e
	}
	ac = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		d = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	goto e
D:
	aW = m.G12
	if E != aW {
		goto I
	}
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = aZ
l:
	if w != 0 {
		goto J
	}
	F = 0
	l = F
	n = c
	o = F
	p = F
	goto b
E:
	ab = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	G = ab
	x = c
	goto k
I:
	a0 = m.G34
	if E == a0 {
		a1 = m.G34
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
		a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		w = a3
		goto l
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[57])))
	a6 = m.Env.PyObject_Format(m, c, a5)
	a = m.M
	w = a6
	goto l
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	G = a7
	x = w
	goto k
F:
	bb = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	k = bb
	goto G
m:
	ay = 0
	l = ay
	n = k
	o = ay
	p = d
	goto b
K:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	r = ar
	goto y
H:
	bc = m.G1
	y = m.Env.PyObject_Repr(m, k)
	a = m.M
	if y == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[57])))
	be = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bf = m.G14
	if be == bf {
		f = y
		goto L
	}
	ag = Fn2941(m, y, bd)
	a = m.M
	if ag == 0 {
		goto m
	}
	f = ag
L:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[66])))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto M
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	h = bi
N:
	if h != 0 {
		goto O
	}
	N = f
	O = 0
	goto j
M:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	h = bj
	goto N
O:
	bk = m.G1
	z = m.Env.PyObject_Repr(m, h)
	a = m.M
	if z == 0 {
		l = f
		n = h
		o = 0
		p = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[57])))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = m.G14
	if bm == bn {
		i = z
		goto r
	}
	al = Fn2941(m, z, bl)
	a = m.M
	if al != 0 {
		i = al
		goto r
	}
	l = f
	n = h
	o = 0
	p = d
	goto b
r:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	H = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = 25
	J = 31
	K = 2
	L = 7
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ar = Fn2942(m, b+64, 6, br+bs+bt+24, ao<<(uint(I)%32)>>(uint(J)%32)+int32(uint32(ao)>>(uint(K)%32))&L|(ap<<(uint(I)%32)>>(uint(J)%32)+int32(uint32(ap)>>(uint(K)%32))&L)|(aq<<(uint(I)%32)>>(uint(J)%32)+int32(uint32(aq)>>(uint(K)%32))&L))
	a = m.M
	if ar != 0 {
		goto K
	}
	N = f
	O = i
	goto j
}
func Fn4337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bg, b, bh, q, i, U, bi, bj, bk, V, bl, bm, W, X, w, bn int32
	var Y, c, C, Z, h, bo, bp, aa, bq, D, ab, E, ac, F, ad, G int32
	var ae, af, br, bs, bt, ag, ah, ai, aj, ak, al, am, x, an, ao, bu int32
	var g, ap, bv, bw, bx, aq, j, ar, as, by, bz, r, at, au, bA, bB int32
	var f, av, aw, ax, ay, bC, bD, bE, bF, az, aA, aB, aC, aD, bG, aE int32
	var bH, aF, bI, aG, bJ, bK, y, aH, k, l, s, aI, aJ, aK, aL, aM int32
	var aN, bL, aO, aP, bM, d, bN, e, bO, bP, bQ, bR, aQ, bS, aR, H int32
	var aS, I, J, aT, aU, K, aV, bT, t, aW, L, N, aX, bU, aY, O int32
	var n, bV, bW, bX, z, P, aZ, Q, a0, bY, a1, R, a2, bZ, a3, u int32
	var S, b0, T, A, a4, a5, B, a6, a7, a8, b1, b2, o, v, a9, ba int32
	var b3, b4, bb, bc, bd, be, p, bf int32
	_, _ = bk, bx
	bg = m.G0
	b = bg - 64
	m.G0 = b
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bh != 0 {
		bf = 0
		goto B
	}
	if l2 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if i != 0 {
		goto C
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + 93017
	bi = m.G39
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, U+7102, b+16)
	a = m.M
a:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bL == 0 {
		goto D
	}
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	if aP != 0 {
		goto E
	}
	d = 0
F:
	bN = m.G27
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	if d == e {
		goto G
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+84))
	if -1 < bP {
		goto h
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if bQ&64 == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)+84))
	if -1 < aQ {
		goto n
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if bS&64 == 0 {
		goto n
	}
	aR = 1
	if d == e {
		t = aR
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if H == 0 {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 1 <= aS {
		goto I
	}
	aW = 0
J:
	T = aW
o:
	if T == 0 {
		goto b
	}
G:
	Fn4057(m, aO, b+48, b+60, b+56)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 37669
	b1 = m.G6
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	o = m.Env.PyObject_CallFunction(m, b2, a8+20997, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 0 {
		goto K
	}
	if v == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba == 0 {
		bd = v
		goto p
	}
b:
	be = m.G1
	Fn4056(m, be+25400, 1635, be+2134)
	a = m.M
D:
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4089(m, l0)
	a = m.M
	bf = p
B:
	m.G0 = b + 64
	return bf
C:
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = m.G31
	if V == bl {
		goto L
	}
	bm = m.G32
	if V != bm {
		goto M
	}
L:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		X = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	X = 0
N:
	c = i
	C = X
	Z = 0
O:
	h = Z
P:
	if C != 0 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G31
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo != bp {
		goto R
	}
	if aa <= h {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(bq+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if ab < 1073741824 {
		F = D
		ad = ab
		goto q
	}
	G = D
r:
	al = G
	am = h + 1
S:
	x = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = al
	if x == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	bu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if g != 0 {
		goto T
	}
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 62798
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, ap+54049, b+32)
	a = m.M
	y = c
l:
	aH = 0
	k = aH
	l = aH
	s = y
s:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if l == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
M:
	w = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if w == 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bn)+112))
	if Y == 0 {
		y = w
		goto l
	}
	c = w
	C = Y
	Z = -1
	goto O
U:
	bG = m.G9
	aE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aE {
		goto V
	}
	bH = m.G9
	*(*int32)(unsafe.Add(a, uint32(bH))) = aE + 1
V:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = m.G9
	if 1073741823 < aF {
		p = bI
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	bJ = m.G9
	if aG != 0 {
		p = bJ
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bK = m.G9
	p = bK
	goto d
g:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		p = ai
		goto d
	}
	ak = m.G10
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	p = ak
	goto d
Q:
	ae = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		al = ae
		am = h
		goto S
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto g
	}
	br = m.G27
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = Fn4100(m, af, bs)
	a = m.M
	if bt == 0 {
		y = c
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
	G = F
	goto r
R:
	if aa <= h {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		G = E
		goto r
	}
	F = E
	ad = ac
	goto q
T:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
W:
	j = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
X:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	r = m.Env.PyObject_VectorcallMethod(m, bz, b+48, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if r == 0 {
		k = g
		l = 0
		s = c
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	f = m.Env.PyObject_VectorcallMethod(m, bB, b+48, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if f == 0 {
		y = c
		goto l
	}
	bC = m.G9
	if f == bC {
		goto y
	}
	bD = m.G10
	if f == bD {
		goto y
	}
	bE = m.G5
	if f != bE {
		goto Y
	}
y:
	bF = m.G9
	aB = base.B2i32(f == bF)
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aB == 0 {
		h = am
		goto P
	}
	goto U
Y:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aA < az {
		k = az
		l = f
		s = c
		goto s
	}
	aB = aA
	goto Z
E:
	bM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	d = bM
	goto F
h:
	b0 = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	T = b0
	goto o
n:
	if aQ&67108864 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= L {
		goto aa
	}
	S = 0
A:
	T = S
	goto o
c:
	aW = t
	goto J
H:
	K = d
ab:
	if K == 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if aV != e {
		K = aV
		goto ab
	}
	t = aR
	goto c
I:
	I = H + 16
	J = aS + -1
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	aU = base.B2i32(aT == e)
	if aT == e {
		t = aU
		goto c
	}
	if J != 0 {
		I = I + 4
		J = J + -1
		goto ad
	}
	t = aU
	goto c
ac:
	bT = m.G21
	t = base.B2i32(e == bT)
	goto c
aa:
	N = e + 16
	aX = L
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if d == bU {
		goto af
	}
	aY = aX + -1
	if aY != 0 {
		N = N + 4
		aX = aY
		goto ae
	}
	O = 0
ag:
	n = *(*int32)(unsafe.Add(a, uint32(e+16+O<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if bX&64 == 0 {
		goto e
	}
	z = 1
	if d == n {
		u = z
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if P == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aZ < 1 {
		goto e
	}
	Q = P + 16
	a0 = aZ
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bY == n {
		u = z
		goto f
	}
	a1 = a0 + -1
	if a1 == 0 {
		goto e
	}
	Q = Q + 4
	a0 = a1
	goto ai
af:
	S = 1
	goto A
f:
	S = u
	goto A
aj:
	u = 0
	goto f
e:
	a3 = O + 1
	if a3 != L {
		O = a3
		goto ag
	}
	goto aj
ah:
	R = d
ak:
	if R == 0 {
		goto al
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+128))
	if a2 != n {
		R = a2
		goto ak
	}
	u = z
	goto f
al:
	bZ = m.G21
	if n == bZ {
		u = z
		goto f
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto b
K:
	m.Env.PyException_SetCause(m, o, v)
	a = m.M
	b3 = m.G6
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m.Env.PyErr_SetObject(m, b4, o)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto b
	}
	bd = o
	goto p
}
func Fn4603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aB, b, aC, v, w, A, aD, aE, h, n, aF, aG, aH, o, B int32
	var c, aI, C, aJ, D, aK, p, aL, aM, aN, E, F, aO, i, aP, aQ int32
	var G, H, I, aR, J, aS, K, aT, aU, d, L, aV, aW, N, x, aX int32
	var O, P, aY, aZ, a0, a1, a2, a3, a4, a5, Q, R, a6, e, S, T int32
	var a7, U, a8, V, a9, ba, W, X, Y, bb, Z, bc, aa, bd, be, f int32
	var bf, bg, bh, bi, ab, ac, ad, ae, af, ag, bj, bk, q, ah, ai, aj int32
	var ak, al, am, an, r, s, ao, ap, t, u, aq, ar, as, at, g, au int32
	var y, av, j, k, aw, ax, ay, l int32
	var bl, bm, bn, az, aA int64
	var bo float64
	_, _ = aH, aN
	z = 0
	aB = m.G0
	b = aB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	aC = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == z {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14696
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 100125
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+99579, b)
	a = m.M
b:
	ay = m.G1
	Fn4474(m, ay+14682, 506, ay+858)
	a = m.M
	l = 0
d:
	m.G0 = b + 64
	return l
j:
	if i != 0 {
		goto t
	}
	g = 507
a:
	au = m.G1
	Fn4474(m, au+14682, g, au+858)
	a = m.M
	y = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av == y {
		l = y
		goto d
	}
	j = av
	k = y
k:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		l = k
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = k
	goto d
u:
	aO = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	i = aO
	goto j
v:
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
g:
	aI = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[72])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if D == 0 {
		goto u
	}
	aK = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	i = aK
	goto j
h:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto g
i:
	aD = m.G1
	aE = Fn4553(m, l3, l1+l2<<2, b+56, b+52, l2, v, aD+14696)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE < 0 {
		goto v
	}
	if l2 != 0 {
		c = h
		goto g
	}
	if h != 0 {
		c = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 14696
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 100125
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+99579, b+32)
	a = m.M
	goto b
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
t:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[73])))
	G = Fn4589(m, i, aQ)
	a = m.M
	if 0 <= G {
		goto y
	}
	t = 507
	u = i
z:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		g = t
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		g = t
		goto a
	}
	as = t
	at = u
A:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	g = as
	goto a
y:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if G == 0 {
		goto e
	}
	aR = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[72])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if K == 0 {
		goto B
	}
	aT = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	d = aT
C:
	if d != 0 {
		goto D
	}
	g = 508
	goto a
m:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		g = r
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		g = r
		goto a
	}
	as = r
	at = s
	goto A
e:
	bb = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[74])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if aa == 0 {
		goto E
	}
	bd = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	f = bd
F:
	if f != 0 {
		goto G
	}
	g = 509
	goto a
B:
	aU = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	d = aU
	goto C
D:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G12
	aW = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[76])))
	if L != aV {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x&1 == 0 {
		goto I
	}
	aX = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = aX
c:
	if e != 0 {
		goto J
	}
	t = 508
	u = d
	goto z
K:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != 0 {
		goto L
	}
	R = Q
M:
	a6 = m.Env.PyLong_FromLong(m, R+-1)
	a = m.M
	e = a6
	goto c
H:
	a3 = m.G34
	if L != a3 {
		goto N
	}
	bo = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a4 = m.Env.PyFloat_FromDouble(m, base.F64_add(bo, float64(-1)))
	a = m.M
	e = a4
	goto c
I:
	O = x & 2
	P = int32(uint32(x) >> 3)
	if P == 1 {
		goto K
	}
	if P != 2 {
		goto O
	}
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	az = bm<<30 | bn
	if O != 0 {
		goto P
	}
	aA = az
Q:
	aY = m.Env.PyLong_FromLongLong(m, aA+-1)
	a = m.M
	e = aY
	goto c
O:
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+48))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	e = a2
	goto c
P:
	aA = 0 - az
	goto Q
N:
	a5 = m.Env.PyNumber_InPlaceSubtract(m, d, N)
	a = m.M
	e = a5
	goto c
L:
	R = 0 - Q
	goto M
J:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a7 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[72])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if V == 0 {
		goto R
	}
	a9 = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, e)
	a = m.M
	W = a9
S:
	if 0 <= W {
		goto T
	}
	r = 508
	s = e
	goto m
R:
	ba = m.Env.PyObject_SetAttr(m, c, U, e)
	a = m.M
	W = ba
	goto S
T:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
E:
	be = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	f = be
	goto F
G:
	bf = m.G9
	if f == bf {
		goto o
	}
	bg = m.G10
	if f == bg {
		goto o
	}
	bh = m.G5
	if f != bh {
		goto U
	}
o:
	bi = m.G9
	ac = base.B2i32(f == bi)
V:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if ac == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
W:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483647), ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if q != 0 {
		goto X
	}
	g = 510
	goto a
U:
	ab = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto V
	}
	r = 509
	s = f
	goto m
f:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		j = c
		k = al
		goto k
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	j = c
	k = an
	goto k
X:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto f
}
func Fn4607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aE, b, aF, w, x, F, aG, aH, e, r, aI, aJ, aK, s, G int32
	var y, H, aL, z, aM, l, I, t, aN, aO, aP, J, K, L, aQ, aR int32
	var aS, N, c, f, aT, aU, aV, O, P, Q, R, u, A, aW, aX, aY int32
	var S, T, aZ, a0, d, U, V, W, a1, X, a2, Y, a3, a4, g, Z int32
	var aa, ab, a5, B, a6, n, ac, ad, a7, a8, a9, ae, j, ba, bb, C int32
	var D, af, ag, ah, ai, k, aj, o, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, h, i, au, av, aw, ax, ay, az, aA, p, v, aB, aC, aD int32
	var q int32
	var bc int64
	_, _ = aK, aP
	E = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aF = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == E {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 2915
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+99579, b)
	a = m.M
b:
	aD = m.G1
	Fn4474(m, aD+2901, 532, aD+858)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		q = p
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = p
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = p
	goto c
a:
	aA = m.G1
	Fn4474(m, aA+2901, 536, aA+858)
	a = m.M
	p = 0
	goto k
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto x
	}
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+41105)
	a = m.M
	O = 0
	h = O
	i = O
e:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if i == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if h == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
y:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto z
	}
	aQ = m.G18
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, L, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	N = Fn4498(m, z)
	a = m.M
	if N == 0 {
		goto a
	}
	c = N
	goto d
A:
	if e == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	H = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if l == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	c = l
	goto d
i:
	if l2 != 1 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	y = s
	goto g
j:
	aG = m.G1
	aH = Fn4553(m, l3, l1+l2<<2, b+64, b+60, l2, w, aG+2915)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH < 0 {
		goto A
	}
	if l2 != 0 {
		y = e
		goto g
	}
	if e != 0 {
		y = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 2915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+99579, b+32)
	a = m.M
	goto b
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
x:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = b + 68
	R = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[79])))
	A = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[80])))
	if A != aW {
		goto E
	}
	S = 24
F:
	T = *(*int32)(unsafe.Add(a, uint32(u+S)))
	if T == 0 {
		goto m
	}
	aZ = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, Q, -2147483646, 0)
	a = m.M
	d = aZ
G:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	W = 0
	if d != 0 {
		goto H
	}
	h = W
	i = 0
	goto e
m:
	a0 = m.Env.PyObject_VectorcallDict(m, u, Q, int32(-2147483646), int32(0))
	a = m.M
	d = a0
	goto G
E:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+85)))
	if aX&8 == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)+28))
	S = aY
	goto F
H:
	a1 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[81])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if Y == 0 {
		goto I
	}
	a3 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	g = a3
J:
	if g == 0 {
		h = W
		i = d
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[77])))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[82])))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, B, a6)
	a = m.M
	if n == 0 {
		goto K
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		j = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
	j = n
p:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G23
	if ba == bb {
		goto L
	}
	k = 0
	aj = b + 68
	o = c
	ak = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	al = Fn4480(m, o, aj, ak)
	a = m.M
	if k == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if al != 0 {
		p = al
		goto k
	}
	goto a
I:
	a4 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	g = a4
	goto J
t:
	h = g
	i = 0
	goto e
K:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto N
	}
	a7 = m.G18
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ae = Fn4498(m, B)
	a = m.M
	if ae == 0 {
		goto t
	}
	j = ae
	goto p
L:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = af + 1
O:
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
P:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	k = D
	aj = b + 64
	o = C
	ak = 3
	goto M
}
func Fn5763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, aK, b, aL, G, H, V, aM, aN, j, w, aO, aP, aQ, x, W int32
	var e, aR, X, aS, Y, aT, y, aU, aV, aW, Z, aa, aX, g, ab, ac int32
	var t, aY, ad, aZ, ae, a0, a1, c, z, af, ag, I, a2, ah, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, A, J, d, be, ai, bf, aj int32
	var bg, bh, k, u, bi, B, bj, bk, bl, ak, f, al, am, bm, an, bn int32
	var ao, bo, bp, h, ap, bq, C, br, bs, bt, aq, i, ar, as, K, bu int32
	var bv, bw, at, bx, by, bz, L, N, O, P, au, av, aw, ax, ay, az int32
	var aA, aB, aC, Q, R, S, T, aD, o, l, p, q, r, s, aE, D int32
	var E, aF, aG, n, F, aH, aI, aJ, v int32
	var bA int64
	_, _ = aQ, aW
	U = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aL = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == U {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 100125
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, y+99579, b)
	a = m.M
a:
	aJ = m.G1
	Fn5715(m, aJ+83312, 18, aJ+1349)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
h:
	ab = 19
	ac = 0
	if g != 0 {
		goto v
	}
	t = 0
	o = t
	l = t
	p = t
	q = t
	r = t
	s = ab
b:
	Fn5702(m, p)
	a = m.M
	Fn5702(m, r)
	a = m.M
	Fn5702(m, q)
	a = m.M
	Fn5702(m, o)
	a = m.M
	aE = m.G1
	Fn5715(m, aE+83312, s, aE+1349)
	a = m.M
	if l == 0 {
		n = ac
		goto d
	}
	D = l
	E = ac
w:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		n = E
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aG
	if aG != 0 {
		n = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = E
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		v = n
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		v = n
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	if aI != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = n
	goto c
x:
	aX = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	g = aX
	goto h
y:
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
e:
	aR = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[84])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if Y == 0 {
		goto x
	}
	aT = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	g = aT
	goto h
f:
	if l2 != 1 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	e = x
	goto e
g:
	aM = m.G1
	aN = Fn5755(m, l3, l1+l2<<2, b+64, b+60, l2, G, aM+84038)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < 0 {
		goto y
	}
	if l2 != 0 {
		e = j
		goto e
	}
	if j != 0 {
		e = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 100125
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+99579, b+32)
	a = m.M
	goto a
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto g
v:
	aY = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[85])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ae == 0 {
		goto B
	}
	a0 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	c = a0
C:
	if c != 0 {
		goto D
	}
	z = 0
	o = z
	l = z
	p = g
	q = z
	r = z
	s = ab
	goto b
B:
	a1 = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	c = a1
	goto C
D:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G14
	if I != a2 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	d = c
j:
	be = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[87])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aj == 0 {
		goto F
	}
	bg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	k = bg
G:
	u = 20
	if k != 0 {
		goto H
	}
	ap = 0
I:
	Q = 0
	R = ap
	S = d
	T = u
k:
	o = Q
	l = c
	p = 0
	q = R
	r = S
	s = T
	goto b
l:
	aD = 0
	o = aD
	l = c
	p = k
	q = aD
	r = d
	s = u
	goto b
E:
	a3 = m.G12
	if I != a3 {
		goto J
	}
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+44))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = a6
m:
	if A != 0 {
		d = A
		goto j
	}
	J = 0
	Q = J
	R = J
	S = J
	T = 20
	goto k
J:
	a7 = m.G34
	if I == a7 {
		a8 = m.G34
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
		ba = m.T0[a9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		A = ba
		goto m
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[86])))
	bd = m.Env.PyObject_Format(m, c, bc)
	a = m.M
	A = bd
	goto m
F:
	bh = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	k = bh
	goto G
K:
	bq = m.G1
	C = m.Env.PyObject_Repr(m, h)
	a = m.M
	if C != 0 {
		goto L
	}
	o = 0
	l = c
	p = h
	q = f
	r = d
	s = u
	goto b
H:
	bi = m.G1
	B = m.Env.PyObject_Repr(m, k)
	a = m.M
	if B == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[86])))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bl = m.G14
	if bk == bl {
		f = B
		goto M
	}
	ak = Fn5764(m, B, bj)
	a = m.M
	if ak == 0 {
		goto l
	}
	f = ak
M:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bm = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[88])))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ao == 0 {
		goto N
	}
	bo = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	h = bo
O:
	if h != 0 {
		goto K
	}
	ap = f
	goto I
N:
	bp = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	h = bp
	goto O
L:
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[86])))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bt = m.G14
	if bs == bt {
		i = C
		goto o
	}
	aq = Fn5764(m, C, br)
	a = m.M
	if aq != 0 {
		i = aq
		goto o
	}
	o = 0
	l = c
	p = h
	q = f
	r = d
	s = u
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	K = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = 25
	N = 31
	O = 2
	P = 7
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aw = Fn5762(m, b+64, 6, bx+by+bz+23, at<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(at)>>(uint(O)%32))&P|(au<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(au)>>(uint(O)%32))&P)|(av<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(av)>>(uint(O)%32))&P))
	a = m.M
	if aw == 0 {
		Q = i
		R = f
		S = d
		T = u
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	D = c
	E = aw
	goto w
}
func Fn5767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, aK, b, aL, G, H, V, aM, aN, j, w, aO, aP, aQ, x, W int32
	var e, aR, X, aS, Y, aT, y, aU, aV, aW, Z, aa, aX, g, ab, ac int32
	var t, aY, ad, aZ, ae, a0, a1, c, z, af, ag, I, a2, ah, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, A, J, d, be, ai, bf, aj int32
	var bg, bh, k, u, bi, B, bj, bk, bl, ak, f, al, am, bm, an, bn int32
	var ao, bo, bp, h, ap, bq, C, br, bs, bt, aq, i, ar, as, K, bu int32
	var bv, bw, at, bx, by, bz, L, N, O, P, au, av, aw, ax, ay, az int32
	var aA, aB, aC, Q, R, S, T, aD, o, l, p, q, r, s, aE, D int32
	var E, aF, aG, n, F, aH, aI, aJ, v int32
	var bA int64
	_, _ = aQ, aW
	U = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aL = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == U {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 100125
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, y+99579, b)
	a = m.M
a:
	aJ = m.G1
	Fn5715(m, aJ+83263, 31, aJ+1349)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
h:
	ab = 32
	ac = 0
	if g != 0 {
		goto v
	}
	t = 0
	o = t
	l = t
	p = t
	q = t
	r = t
	s = ab
b:
	Fn5702(m, p)
	a = m.M
	Fn5702(m, r)
	a = m.M
	Fn5702(m, q)
	a = m.M
	Fn5702(m, o)
	a = m.M
	aE = m.G1
	Fn5715(m, aE+83263, s, aE+1349)
	a = m.M
	if l == 0 {
		n = ac
		goto d
	}
	D = l
	E = ac
w:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		n = E
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aG
	if aG != 0 {
		n = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = E
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		v = n
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		v = n
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	if aI != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = n
	goto c
x:
	aX = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	g = aX
	goto h
y:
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
e:
	aR = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[84])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if Y == 0 {
		goto x
	}
	aT = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	g = aT
	goto h
f:
	if l2 != 1 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	e = x
	goto e
g:
	aM = m.G1
	aN = Fn5755(m, l3, l1+l2<<2, b+64, b+60, l2, G, aM+84038)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < 0 {
		goto y
	}
	if l2 != 0 {
		e = j
		goto e
	}
	if j != 0 {
		e = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 100125
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+99579, b+32)
	a = m.M
	goto a
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto g
v:
	aY = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[85])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ae == 0 {
		goto B
	}
	a0 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	c = a0
C:
	if c != 0 {
		goto D
	}
	z = 0
	o = z
	l = z
	p = g
	q = z
	r = z
	s = ab
	goto b
B:
	a1 = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	c = a1
	goto C
D:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G14
	if I != a2 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	d = c
j:
	be = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[92])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aj == 0 {
		goto F
	}
	bg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	k = bg
G:
	u = 33
	if k != 0 {
		goto H
	}
	ap = 0
I:
	Q = 0
	R = ap
	S = d
	T = u
k:
	o = Q
	l = c
	p = 0
	q = R
	r = S
	s = T
	goto b
l:
	aD = 0
	o = aD
	l = c
	p = k
	q = aD
	r = d
	s = u
	goto b
E:
	a3 = m.G12
	if I != a3 {
		goto J
	}
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+44))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = a6
m:
	if A != 0 {
		d = A
		goto j
	}
	J = 0
	Q = J
	R = J
	S = J
	T = 33
	goto k
J:
	a7 = m.G34
	if I == a7 {
		a8 = m.G34
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
		ba = m.T0[a9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		A = ba
		goto m
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[86])))
	bd = m.Env.PyObject_Format(m, c, bc)
	a = m.M
	A = bd
	goto m
F:
	bh = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	k = bh
	goto G
K:
	bq = m.G1
	C = m.Env.PyObject_Repr(m, h)
	a = m.M
	if C != 0 {
		goto L
	}
	o = 0
	l = c
	p = h
	q = f
	r = d
	s = u
	goto b
H:
	bi = m.G1
	B = m.Env.PyObject_Repr(m, k)
	a = m.M
	if B == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[86])))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bl = m.G14
	if bk == bl {
		f = B
		goto M
	}
	ak = Fn5764(m, B, bj)
	a = m.M
	if ak == 0 {
		goto l
	}
	f = ak
M:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bm = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[93])))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ao == 0 {
		goto N
	}
	bo = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	h = bo
O:
	if h != 0 {
		goto K
	}
	ap = f
	goto I
N:
	bp = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	h = bp
	goto O
L:
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[86])))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bt = m.G14
	if bs == bt {
		i = C
		goto o
	}
	aq = Fn5764(m, C, br)
	a = m.M
	if aq != 0 {
		i = aq
		goto o
	}
	o = 0
	l = c
	p = h
	q = f
	r = d
	s = u
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	K = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = 25
	N = 31
	O = 2
	P = 7
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aw = Fn5762(m, b+64, 6, bx+by+bz+16, at<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(at)>>(uint(O)%32))&P|(au<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(au)>>(uint(O)%32))&P)|(av<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(av)>>(uint(O)%32))&P))
	a = m.M
	if aw == 0 {
		Q = i
		R = f
		S = d
		T = u
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	D = c
	E = aw
	goto w
}
func Fn6447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, w, aP, x, y, K, z, L, A, N, B, O, aQ, aR, P int32
	var aS, Q, aT, R, i, S, aU, T, aV, U, j, aW, C, aX, D, k int32
	var V, W, l, X, E, F, G, Y, H, Z, aY, aa, aZ, ab, I, a0 int32
	var ac, a1, ad, g, a2, ae, af, a3, a4, a5, d, e, a6, ag, ah, c int32
	var a7, ai, a8, a9, aj, ak, ba, al, bb, am, bc, bd, an, be, ao, bf int32
	var ap, bg, bh, aq, ar, as, at, J, au, f, n, av, aw, o, ax, ay int32
	var p, az, aA, q, aB, aC, aD, r, bi, bj, bk, s, aE, aF, t, aG int32
	var aH, u, aI, aJ, v, aK, aL, aM, h int32
	var aN, bl, bm int64
	_, _, _ = a2, a5, bk
	aO = m.G0
	b = aO - 112
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	w = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	bl = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 20997
	a2 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	ae = g + 4790
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 2 {
		goto y
	}
	af = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, g+99579, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aM = m.G1
	Fn6339(m, aM+75392, 139, aM+1169)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 20997
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, r+99579, b+32)
	a = m.M
	goto d
a:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[99])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if ai == 0 {
		goto A
	}
	a8 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, ah)
	a = m.M
	aj = a8
B:
	ak = 0
	if ak <= aj {
		goto C
	}
	J = 145
q:
	au = m.G1
	Fn6339(m, au+75392, J, au+1169)
	a = m.M
	f = ak
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		h = f
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		h = f
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = f
	goto c
k:
	D = 0
	switch l2 + -2 {
	case 0:
		E = D
		F = D
		goto s
	case 1:
		W = D
		goto t
	case 2:
		goto D
	default:
		goto v
	}
l:
	aQ = m.G1
	aR = Fn6448(m, l3, l1+l2<<2, b+64, b+96, l2, x, aQ+76841)
	a = m.M
	if aR < 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P != 0 {
		i = P
		goto E
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto F
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
F:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	i = R
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		j = S
		goto G
	}
	aU = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < T {
		goto H
	}
	aV = m.G10
	*(*int32)(unsafe.Add(a, uint32(aV))) = T + 1
H:
	U = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	j = U
G:
	if 1 < uint32(l2) {
		d = j
		e = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aW == 0 {
		aD = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		d = j
		e = i
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aX == 0 {
		aD = C
		goto p
	}
	d = j
	e = i
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto n
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto o
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if F != 0 {
		I = F
		goto O
	}
	aY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aa {
		goto P
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	I = ab
O:
	if E != 0 {
		d = E
		e = I
		goto a
	}
	a0 = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ac {
		goto Q
	}
	a1 = m.G10
	*(*int32)(unsafe.Add(a, uint32(a1))) = ac + 1
Q:
	ad = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	d = ad
	e = I
	goto a
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	E = W
	F = l
	goto s
D:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	W = k
	goto t
w:
	ae = g + 5543
	goto x
y:
	af = 2
	goto z
A:
	a9 = m.Env.PyObject_SetAttr(m, c, ag, ah)
	a = m.M
	aj = a9
	goto B
C:
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[100])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if am == 0 {
		goto T
	}
	bc = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, e)
	a = m.M
	an = bc
U:
	if 0 <= an {
		goto V
	}
	J = 146
	goto q
T:
	bd = m.Env.PyObject_SetAttr(m, c, al, e)
	a = m.M
	an = bd
	goto U
V:
	be = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[101])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ap == 0 {
		goto W
	}
	bg = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, d)
	a = m.M
	aq = bg
X:
	if 0 <= aq {
		goto Y
	}
	J = 147
	goto q
W:
	bh = m.Env.PyObject_SetAttr(m, c, ao, d)
	a = m.M
	aq = bh
	goto X
Y:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		f = ar
		goto r
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	f = at
	goto r
}
func Fn7340(m *base.Module) int32 {
	a := m.M
	var as, b, y, at, z, A, au, B, i, av, aw, C, D, ax, E, c int32
	var ay, az, aA, aB, aC, aD, aE, aF, F, j, aG, aH, G, d, aI, aJ int32
	var aK, aL, H, e, aM, aN, aO, aP, I, J, aQ, K, k, aR, aS, L int32
	var l, aT, aU, N, n, aV, O, o, aW, aX, P, Q, aY, R, S, aZ int32
	var T, p, a0, a1, U, V, a2, W, X, a3, Y, q, a4, a5, Z, aa int32
	var a6, ab, ac, r, a7, a8, ad, g, ae, a9, af, ba, bb, ag, s, t int32
	var h, bc, bd, be, ah, u, bf, v, bg, bh, ai, w, aj, bi, ak, al int32
	var am, bj, an, ao, bk, ap, f, x, bl, bm, aq, ar int32
	var bn int64
	as = m.G0
	b = as - 48
	m.G0 = b
	y = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[103]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	F = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122]))) = G
	if G == 0 {
		goto a
	}
	d = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	H = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	I = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[134]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140]))) = N
	if N == 0 {
		goto a
	}
	n = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	bn = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143]))) = O
	if O == 0 {
		goto a
	}
	o = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	T = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[149]))) = T
	if T == 0 {
		goto a
	}
	p = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))) = U
	if U == 0 {
		goto a
	}
	V = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[152]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	Y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[154]))) = Y
	if Y == 0 {
		goto a
	}
	q = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157]))) = Z
	if Z == 0 {
		goto a
	}
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[156])))
	ab = m.G5
	ac = m.Env.PySlice_New(m, a6, ab, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[158]))) = ac
	if ac == 0 {
		goto a
	}
	r = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160]))) = ad
	if ad == 0 {
		goto a
	}
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	ae = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	af = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[162]))) = af
	if af == 0 {
		goto a
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = m.G1
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[163]))) = ag
	if ag == 0 {
		goto a
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	h = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be
	ah = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167]))) = ah
	if ah == 0 {
		goto a
	}
	u = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	ai = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168]))) = ai
	if ai == 0 {
		goto a
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	aj = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	ak = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[169]))) = ak
	if ak == 0 {
		goto a
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	am = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	an = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[171]))) = an
	if an == 0 {
		goto a
	}
	ao = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	ap = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[173]))) = ap
	if ap == 0 {
		goto a
	}
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	x = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	aq = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175]))) = aq
	if aq != 0 {
		ar = 0
		goto b
	}
a:
	ar = -1
b:
	m.G0 = b + 48
	return ar
}
func Fn8019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aE, b, aF, B, C, R, D, aG, aH, j, t, aI, aJ, aK, u int32
	var S, e, aL, T, aM, U, aN, v, aO, aP, aQ, V, W, aR, g, q int32
	var aS, X, aT, Y, aU, aV, c, E, Z, aa, F, aW, ab, ac, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, w, G, a8, H, x, ad, d int32
	var a9, ae, ba, af, bb, bc, k, ag, bd, y, be, bf, bg, ah, f, ai int32
	var aj, bh, ak, bi, al, bj, bk, h, bl, z, bm, bn, bo, am, i, an int32
	var ao, I, bp, bq, br, ap, bs, bt, bu, J, K, L, N, aq, ar, as int32
	var O, P, at, au, av, aw, ax, ay, az, l, n, o, p, aA, r, A int32
	var aB, aC, aD, s int32
	var bv int64
	_, _ = aK, aQ
	Q = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aF = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == Q {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, v+99579, b)
	a = m.M
a:
	aD = m.G1
	Fn7746(m, aD+83602, 382, aD+2212)
	a = m.M
	s = 0
c:
	m.G0 = b + 96
	return s
h:
	q = 0
	if g == q {
		l = q
		n = q
		o = q
		p = q
		goto b
	}
	aS = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[178])))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if Y == 0 {
		goto v
	}
	aU = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, g, X)
	a = m.M
	c = aU
w:
	if c != 0 {
		goto x
	}
	E = 0
	l = E
	n = E
	o = E
	p = g
b:
	Fn7707(m, p)
	a = m.M
	Fn7707(m, n)
	a = m.M
	Fn7707(m, l)
	a = m.M
	Fn7707(m, o)
	a = m.M
	aA = m.G1
	Fn7746(m, aA+83602, 383, aA+2212)
	a = m.M
	r = q
y:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		s = r
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
z:
	aR = m.Env.PyObject_GetAttr(m, e, T)
	a = m.M
	g = aR
	goto h
A:
	if j == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	aL = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[177])))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if U == 0 {
		goto z
	}
	aN = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, T)
	a = m.M
	g = aN
	goto h
f:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	e = u
	goto d
g:
	D = 0
	aG = m.G1
	aH = Fn7943(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aG+84038, D)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH < D {
		goto A
	}
	if l2 != 0 {
		e = j
		goto d
	}
	if j != 0 {
		e = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+99579, b+32)
	a = m.M
	goto a
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto g
v:
	aV = m.Env.PyObject_GetAttr(m, g, X)
	a = m.M
	c = aV
	goto w
x:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G14
	if F != aW {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab <= 1073741823 {
		goto E
	}
	d = c
e:
	a9 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[180])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if af == 0 {
		goto F
	}
	bb = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	k = bb
G:
	if k != 0 {
		goto H
	}
	ag = 0
	O = ag
	P = ag
j:
	l = O
	n = 0
	o = P
	p = d
	goto b
k:
	if 1073741823 < H {
		d = x
		goto e
	}
	ad = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		d = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	goto e
D:
	aX = m.G12
	if F != aX {
		goto I
	}
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+44))
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = a0
l:
	if w != 0 {
		goto J
	}
	G = 0
	l = G
	n = c
	o = G
	p = G
	goto b
E:
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	H = ac
	x = c
	goto k
I:
	a1 = m.G34
	if F == a1 {
		a2 = m.G34
		a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
		a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		w = a4
		goto l
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[179])))
	a7 = m.Env.PyObject_Format(m, c, a6)
	a = m.M
	w = a7
	goto l
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	H = a8
	x = w
	goto k
F:
	bc = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	k = bc
	goto G
m:
	az = 0
	l = az
	n = k
	o = az
	p = d
	goto b
K:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	r = as
	goto y
H:
	bd = m.G1
	y = m.Env.PyObject_Repr(m, k)
	a = m.M
	if y == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[179])))
	bf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bg = m.G14
	if bf == bg {
		f = y
		goto L
	}
	ah = Fn8012(m, y, be)
	a = m.M
	if ah == 0 {
		goto m
	}
	f = ah
L:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bh = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[181])))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if al == 0 {
		goto M
	}
	bj = m.T0[al].(func(*base.Module, int32, int32) int32)(m, e, ak)
	a = m.M
	h = bj
N:
	if h != 0 {
		goto O
	}
	O = f
	P = 0
	goto j
M:
	bk = m.Env.PyObject_GetAttr(m, e, ak)
	a = m.M
	h = bk
	goto N
O:
	bl = m.G1
	z = m.Env.PyObject_Repr(m, h)
	a = m.M
	if z == 0 {
		l = f
		n = h
		o = 0
		p = d
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[179])))
	bn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bo = m.G14
	if bn == bo {
		i = z
		goto r
	}
	am = Fn8012(m, z, bm)
	a = m.M
	if am != 0 {
		i = am
		goto r
	}
	l = f
	n = h
	o = 0
	p = d
	goto b
r:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	I = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = 25
	K = 31
	L = 2
	N = 7
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	as = Fn7944(m, b+64, 6, bs+bt+bu+14, ap<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(ap)>>(uint(L)%32))&N|(aq<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(aq)>>(uint(L)%32))&N)|(ar<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(ar)>>(uint(L)%32))&N))
	a = m.M
	if as != 0 {
		goto K
	}
	O = f
	P = i
	goto j
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aH, b, aI, A, B, O, aJ, aK, k, s, aL, aM, aN, t, P int32
	var c, l, aO, C, n, aP, Q, D, u, aQ, aR, aS, R, S, T, E int32
	var U, aT, p, f, g, aU, V, aV, W, aW, aX, e, aY, X, aZ, Y int32
	var a0, a1, o, Z, aa, ab, v, ac, ad, ae, af, ag, ah, F, a2, a3 int32
	var a4, G, ai, a5, aj, a6, a7, d, ak, a8, a9, al, ba, bb, bc, H int32
	var am, an, I, ao, ap, J, aq, ar, K, as, at, w, x, au, av, q int32
	var h, y, aw, ax, z, ay, az, aA, aB, aC, L, aD, i, j, aE, aF int32
	var aG, r int32
	var bd int64
	_, _ = aN, aS
	N = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	aI = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == N {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 59841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 100125
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+99579, b)
	a = m.M
a:
	aG = m.G1
	Fn8917(m, aG+59763, 860, aG+2374)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
m:
	aU = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[186])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if W == 0 {
		goto w
	}
	aW = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	e = aW
x:
	if e == 0 {
		goto n
	}
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[187])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto y
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	o = a0
z:
	if o == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = p
	if v == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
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
	if g == 0 {
		i = c
		j = o
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		i = c
		j = o
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		i = c
		j = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = c
	j = o
b:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		r = j
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		r = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = j
	goto c
A:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
B:
	E = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
C:
	aT = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	p = n
	f = E
	g = aT
	goto m
D:
	if k == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l)+92))
	C = aO
E:
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	if n == 0 {
		goto F
	}
	aP = m.G5
	if n != aP {
		goto A
	}
F:
	Q = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if Q != 0 {
		C = Q
		goto E
	}
	D = 0
	p = D
	f = D
	g = D
	goto m
k:
	if l2 != 1 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	c = t
	goto g
l:
	aJ = m.G1
	aK = Fn9042(m, l3, l1+l2<<2, b+56, b+68, l2, A, aJ+59841)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK < 0 {
		goto D
	}
	if l2 != 0 {
		c = k
		goto g
	}
	if k != 0 {
		c = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 59841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 100125
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+99579, b+32)
	a = m.M
	goto a
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto l
w:
	aX = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	e = aX
	goto x
n:
	Fn8892(m, e)
	a = m.M
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a2 = m.G4
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn8916(m, l, a3)
	a = m.M
	if a4 != 0 {
		goto I
	}
	Fn8919(m, l, f, p, g)
	a = m.M
	q = 863
	h = F
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aC = m.G1
	Fn8917(m, aC+59763, q, aC+2374)
	a = m.M
	L = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == L {
		r = L
		goto c
	}
	i = aD
	j = L
	goto b
y:
	a1 = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	o = a1
	goto z
I:
	G = m.G1
	Fn8917(m, G+59763, 863, G+2374)
	a = m.M
	Fn8918(m, l, b+76, b+56, b+72)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[188])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if aj == 0 {
		goto J
	}
	a6 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = a6
K:
	if d == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G11
	a9 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[187])))
	if ak == a8 {
		goto L
	}
	ba = m.G33
	if ak != ba {
		goto M
	}
L:
	bb = Fn9094(m, d, al)
	a = m.M
	H = bb
N:
	if H == 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	Fn8919(m, l, f, p, g)
	a = m.M
	i = c
	j = H
	goto b
J:
	a7 = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	d = a7
	goto K
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8919(m, l, f, p, g)
	a = m.M
	x = 865
	if w == 0 {
		q = x
		h = d
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		q = x
		h = d
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		q = x
		h = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = x
	h = d
	goto d
M:
	bc = m.Env.PyObject_GetItem(m, d, al)
	a = m.M
	H = bc
	goto N
}
func Fn9311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, E, ay, n, F, v, G, w, H, x, az, aA, y, I, z int32
	var J, o, aB, aC, aD, A, aE, aF, K, B, C, L, aG, N, O, D int32
	var f, g, aH, aI, aJ, aK, P, j, c, Q, aL, aM, h, R, S, aN int32
	var T, aO, U, aP, aQ, d, p, aR, aS, aT, aU, V, W, X, Y, Z int32
	var aV, aW, q, aa, ab, ac, ad, ae, aX, aY, af, ag, ah, ai, aj, i int32
	var ak, r, al, am, an, e, ao, ap, aq, ar, k, s, aZ, a0, a1, t int32
	var as, at, u, au, av, aw, l int32
	var a2 int64
	_, _ = aD, a1
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a2 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 34056
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+99579, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aw = m.G1
	Fn9184(m, aw+33969, 347, aw+1877)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 34056
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, s+99579, b+32)
	a = m.M
	goto c
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if h == 0 {
		goto y
	}
	aN = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[192])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if U == 0 {
		goto z
	}
	aP = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	d = aP
A:
	p = 357
	if d == 0 {
		i = p
		goto b
	}
	aR = m.G9
	if d == aR {
		goto m
	}
	aS = m.G10
	if d == aS {
		goto m
	}
	aT = m.G5
	if d != aT {
		goto B
	}
m:
	aU = m.G9
	W = base.B2i32(d == aU)
C:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if W == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aW, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if q != 0 {
		goto E
	}
	i = 358
b:
	ak = m.G1
	Fn9184(m, ak+33969, i, ak+1877)
	a = m.M
	r = 0
F:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		e = r
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		e = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = r
i:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if j == 0 {
		l = e
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		l = e
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		l = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto e
q:
	K = (2 - l2) & 3
	if K == 0 {
		D = l2
		goto G
	}
	B = l2
	C = b + 72 + l2<<2
	L = K
H:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if aG == 0 {
		k = B
		goto a
	}
	N = B + 1
	O = L + -1
	if O != 0 {
		B = N
		C = C + 4
		L = O
		goto H
	}
	D = N
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = D
	g = b + 72 + D<<2
I:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH == 0 {
		k = f
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aI != 0 {
		goto J
	}
	k = f + 1
	goto a
s:
	A = 0
	aE = m.G1
	aF = Fn9258(m, l3, F, b+56, A, b+72, l2, n, aE+34056, A)
	a = m.M
	if aF < A {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	az = m.G1
	aA = Fn9258(m, l3, F, b+56, x, b+72, l2, n, az+34056, x)
	a = m.M
	if aA < x {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aJ == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aK == 0 {
		goto w
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto I
	}
	goto f
y:
	an = m.G1
	Fn9184(m, an+33969, 356, an+1877)
	a = m.M
	e = 0
	goto i
z:
	aQ = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	d = aQ
	goto A
O:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		i = p
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = p
	goto b
B:
	V = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if V < 0 {
		goto O
	}
	W = V
	goto C
g:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if af != 0 {
		r = af
		goto F
	}
	i = 359
	goto b
E:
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
	goto g
}
func Fn9331(m *base.Module) int32 {
	a := m.M
	var P, b, k, Q, l, e, R, n, f, S, T, o, g, U, V, p int32
	var q, W, r, h, X, Y, s, t, Z, u, aa, v, ab, w, ac, ad int32
	var x, y, ae, z, A, B, C, D, i, af, ag, E, F, ah, G, c int32
	var ai, aj, ak, H, d, I, al, J, j, am, an, K, L, ao, N, O int32
	var ap, aq, ar int64
	P = m.G0
	b = P - 32
	m.G0 = b
	k = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	ap = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	n = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199]))) = n
	if n == 0 {
		goto a
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202]))) = o
	if o == 0 {
		goto a
	}
	g = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[206]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[210]))) = u
	if u == 0 {
		goto a
	}
	aa = m.G9
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	v = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[212]))) = w
	if w == 0 {
		goto a
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = m.G1
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[213]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[215]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[217]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[219]))) = D
	if D == 0 {
		goto a
	}
	i = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[224]))) = G
	if G == 0 {
		goto a
	}
	c = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228]))) = H
	if H == 0 {
		goto a
	}
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	I = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	J = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[230]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[235]))) = N
	if N != 0 {
		O = 0
		goto b
	}
a:
	O = -1
b:
	m.G0 = b + 32
	return O
}
func Fn9521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aN, b, aO, B, C, N, D, aP, aQ, h, u, aR, aS, aT, v int32
	var O, e, P, aU, E, aV, n, Q, w, aW, aX, aY, R, S, T, aZ int32
	var a0, a1, U, c, V, a2, F, a3, o, W, X, a4, a5, a6, Y, d int32
	var a7, a8, G, H, Z, aa, ab, ac, k, p, ad, ae, af, q, ag, ah int32
	var ai, aj, a9, ba, r, s, ak, al, I, J, am, an, i, f, x, y int32
	var g, ao, ap, aq, ar, as, at, K, bb, au, bc, av, bd, be, aw, z int32
	var ax, bf, ay, bg, az, bh, bi, bj, bk, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, j, aJ, l, A, aK, aL, aM, t int32
	var bl int64
	_, _ = aT, aY
	L = 0
	aN = m.G0
	b = aN - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	aO = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == L {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, w+99579, b)
	a = m.M
b:
	aM = m.G1
	Fn9343(m, aM+71587, 597, aM+2269)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		t = l
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		t = l
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		t = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = l
	goto c
a:
	aJ = m.G1
	Fn9343(m, aJ+71587, j, aJ+2269)
	a = m.M
	l = 0
	goto d
e:
	j = 598
	goto a
f:
	V = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[237])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[239])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a2, F, a3)
	a = m.M
	if o == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		d = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	d = o
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G23
	if a7 == a8 {
		goto x
	}
	k = 0
	p = d
	ad = b + 60
	ae = -2147483648
y:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	q = Fn9355(m, p, ad, ae)
	a = m.M
	if k == af {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if q == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G23
	if a9 == ba {
		goto z
	}
	i = c
	f = 0
	x = b + 60
	y = -2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = Fn9355(m, i, x, y)
	a = m.M
	if f == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	K = 598
	if g == 0 {
		j = K
		goto a
	}
	bb = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[240])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if av == 0 {
		goto A
	}
	bd = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, e, au, g)
	a = m.M
	aw = bd
B:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw < 0 {
		goto C
	}
	if 1073741823 < z {
		goto r
	}
	ax = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bf = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[241])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bg)+76))
	if az == 0 {
		goto D
	}
	bh = m.G10
	bi = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, e, ay, bh)
	a = m.M
	aA = bi
E:
	if 0 <= aA {
		goto F
	}
	j = 599
	goto a
G:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto H
	}
	aZ = m.G18
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, T, a0)
	a = m.M
	if a1 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	U = Fn9362(m, E)
	a = m.M
	if U == 0 {
		goto e
	}
	c = U
	goto f
I:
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
	goto b
k:
	P = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[237])))
	E = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[238])))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aU, E, aV)
	a = m.M
	if n == 0 {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		c = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	c = n
	goto f
l:
	if l2 != 1 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e = v
	goto k
m:
	D = 0
	aP = m.G1
	aQ = Fn9435(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aP+76841, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aQ < D {
		goto I
	}
	if l2 != 0 {
		e = h
		goto k
	}
	if h != 0 {
		e = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+99579, b+32)
	a = m.M
	goto b
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto m
s:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto e
h:
	aF = 598
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = aF
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = aF
		goto a
	}
	aI = c
	goto s
w:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto L
	}
	a4 = m.G18
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, X, a5)
	a = m.M
	if a6 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	Y = Fn9362(m, F)
	a = m.M
	if Y == 0 {
		goto h
	}
	d = Y
	goto n
x:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto t
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	k = H
	p = G
	ad = b + 56
	ae = 1
	goto y
z:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
O:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
P:
	I = 2
	J = b + 56
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		i = r
		f = s
		x = J
		y = I
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		i = r
		f = s
		x = J
		y = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = r
	f = s
	x = J
	y = I
	goto i
A:
	be = m.Env.PyObject_SetAttr(m, e, au, g)
	a = m.M
	aw = be
	goto B
C:
	if 1073741823 < z {
		j = K
		goto a
	}
	aE = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE == 0 {
		aI = g
		goto s
	}
	j = K
	goto a
D:
	bj = m.G10
	bk = m.Env.PyObject_SetAttr(m, e, ay, bj)
	a = m.M
	aA = bk
	goto E
F:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		l = aB
		goto d
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	l = aD
	goto d
}
func Fn9543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, L, aM, q, N, z, O, A, P, B, aN, aO, C, Q, D int32
	var R, r, aP, aQ, aR, E, aS, aT, S, F, G, T, aU, U, V, H int32
	var g, h, aV, aW, aX, aY, W, i, aZ, d, a0, X, a1, Y, a2, a3 int32
	var Z, aa, ab, ac, a4, I, a5, l, ad, ae, a6, a7, a8, af, c, a9 int32
	var ba, J, K, ag, ah, ai, aj, n, j, ak, al, am, e, an, ao, ap int32
	var aq, bb, ar, bc, as, bd, be, at, au, av, aw, ax, ay, s, t, az int32
	var aA, f, aB, k, u, aC, aD, v, aE, aF, o, w, bf, bg, bh, x int32
	var aG, aH, y, aI, aJ, aK, p int32
	var bi int64
	_, _ = aR, bh
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bi = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto j
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+99579, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aK = m.G1
	Fn9343(m, aK+72331, 868, aK+2269)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 20997
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+99579, b+32)
	a = m.M
	goto c
w:
	o = g + 2
	goto b
x:
	o = g + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = m.Env.PyObject_GetIter(m, aZ)
	a = m.M
	if d != 0 {
		goto y
	}
	f = 869
a:
	aB = m.G1
	Fn9343(m, aB+72331, f, aB+2269)
	a = m.M
	k = 0
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = k
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		p = k
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		p = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = k
	goto e
m:
	S = (2 - l2) & 3
	if S == 0 {
		H = l2
		goto z
	}
	F = l2
	G = b + 72 + l2<<2
	T = S
A:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if aU == 0 {
		o = F
		goto b
	}
	U = F + 1
	V = T + -1
	if V != 0 {
		F = U
		G = G + 4
		T = V
		goto A
	}
	H = U
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 72 + H<<2
B:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if aV == 0 {
		o = g
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aW != 0 {
		goto C
	}
	o = g + 1
	goto b
t:
	E = 0
	aS = m.G1
	aT = Fn9435(m, l3, N, b+56, E, b+72, l2, q, aS+76841, E)
	a = m.M
	if aT < E {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aN = m.G1
	aO = Fn9435(m, l3, N, b+56, B, b+72, l2, q, aN+76841, B)
	a = m.M
	if aO < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto k
C:
	aX = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aX == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aY == 0 {
		goto x
	}
	W = g + 4
	if W != 2 {
		g = W
		h = h + 16
		goto B
	}
	goto f
y:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[220])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if Y == 0 {
		goto H
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, i, X, d)
	a = m.M
	Z = a2
I:
	if 0 <= Z {
		goto J
	}
	s = 869
	t = d
K:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		f = s
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = s
	goto a
H:
	a3 = m.Env.PyObject_SetAttr(m, i, X, d)
	a = m.M
	Z = a3
	goto I
J:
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
	ac = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[237])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[239])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if l == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		c = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	c = l
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G23
	if a9 == ba {
		goto M
	}
	n = c
	j = 0
	ak = b + 60
	al = -2147483648
N:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	e = Fn9355(m, n, ak, al)
	a = m.M
	if j == am {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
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
	if e != 0 {
		goto O
	}
	f = 870
	goto a
L:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto q
	}
	a6 = m.G18
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ae, a7)
	a = m.M
	if a8 != 0 {
		goto P
	}
	f = 870
	goto a
q:
	af = Fn9362(m, I)
	a = m.M
	if af != 0 {
		c = af
		goto o
	}
	f = 870
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
M:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
R:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	n = J
	j = K
	ak = b + 56
	al = 1
	goto N
O:
	bb = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[221])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if as == 0 {
		goto S
	}
	bd = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, i, ar, e)
	a = m.M
	at = bd
T:
	if 0 <= at {
		goto U
	}
	s = 870
	t = e
	goto K
S:
	be = m.Env.PyObject_SetAttr(m, i, ar, e)
	a = m.M
	at = be
	goto T
U:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		k = aw
		goto l
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	k = ay
	goto l
}
func Fn9693(m *base.Module) int32 {
	a := m.M
	var T, b, x, c, l, U, V, W, X, Y, y, g, Z, aa, ab, ac int32
	var ad, ae, z, h, af, ag, ah, ai, aj, ak, A, d, al, am, an, ao int32
	var ap, aq, ar, as, at, u, au, av, aw, ax, B, n, ay, az, aA, aB int32
	var aC, C, o, aD, aE, aF, aG, aH, D, p, aI, aJ, aK, aL, aM, E int32
	var i, aN, aO, aP, aQ, aR, aS, F, q, aT, aU, aV, aW, aX, G, j int32
	var aY, aZ, a0, a1, a2, a3, H, r, a4, a5, a6, a7, a8, I, s, a9 int32
	var ba, bb, bc, bd, J, f, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var K, e, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, L int32
	var k, bB, bC, bD, bE, bF, bG, N, O, P, v, Q, w, R, S, t int32
	var bH int64
	T = m.G0
	b = T - 128
	m.G0 = b
	x = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = x
		goto b
	}
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[246])))
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[247])))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[248])))
	y = Fn9712(m, b+60, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	z = Fn9712(m, b+56, b+64, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	A = Fn9712(m, b+52, b+64, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	B = Fn9712(m, b+48, b+64, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269]))) = B
	if B == 0 {
		goto a
	}
	n = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[272])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[273])))
	C = Fn9712(m, b+44, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[274]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[246])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[272])))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[276])))
	D = Fn9712(m, b+40, b+64, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[277]))) = D
	if D == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[246])))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[280])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[281])))
	E = Fn9712(m, b+36, b+64, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[282]))) = E
	if E == 0 {
		goto a
	}
	i = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285])))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[286])))
	F = Fn9712(m, b+32, b+64, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287]))) = F
	if F == 0 {
		goto a
	}
	q = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290])))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	G = Fn9712(m, b+28, b+64, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292]))) = G
	if G == 0 {
		goto a
	}
	j = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[295])))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	H = Fn9712(m, b+24, b+64, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297]))) = H
	if H == 0 {
		goto a
	}
	r = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[246])))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[299])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[300])))
	I = Fn9712(m, b+20, b+64, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[301]))) = I
	if I == 0 {
		goto a
	}
	s = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[246])))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[303])))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[304])))
	J = Fn9712(m, b+16, b+64, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[305]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	K = Fn9712(m, b+12, b+64, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313]))) = K
	if K == 0 {
		goto a
	}
	e = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[319])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
	L = Fn9712(m, b+8, b+64, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[321]))) = L
	if L == 0 {
		goto a
	}
	k = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[246])))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[323])))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[324])))
	N = Fn9712(m, b+4, b+64, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[325]))) = N
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		t = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	v = 0
	if P == v {
		S = v
		goto c
	}
	t = v
b:
	m.G0 = b + 128
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = S
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		t = x
		goto b
	}
	w = -1
	R = Q + w
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		t = w
		goto b
	}
	S = w
	goto c
}
func Fn10216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, K, aI, o, L, x, N, y, O, z, aJ, aK, A, P, B int32
	var Q, p, aL, aM, aN, C, aO, aP, R, D, E, S, aQ, T, U, F int32
	var f, g, aR, aS, aT, aU, V, W, aV, G, aW, H, aX, j, X, Y int32
	var aY, aZ, a0, Z, c, a1, aa, a2, ab, a3, a4, d, q, ac, a5, a6 int32
	var I, J, ad, ae, af, ag, k, ah, h, ai, e, aj, ak, al, am, a7 int32
	var an, a8, ao, a9, ba, ap, r, aq, ar, as, at, au, av, aw, ax, i int32
	var s, ay, az, t, aA, aB, l, u, bb, bc, bd, v, aC, aD, w, aE int32
	var aF, aG, n int32
	var be int64
	_, _ = aN, bd
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	be = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 20997
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+99579, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aG = m.G1
	Fn9973(m, aG+72556, 1007, aG+2323)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, u+99579, b+32)
	a = m.M
	goto c
w:
	l = f + 2
	goto b
x:
	l = f + 3
	goto b
f:
	W = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[328])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[329])))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aW, H, aX)
	a = m.M
	if j == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		c = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	c = j
l:
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[330])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ab == 0 {
		goto z
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a3
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto B
	}
	if 1073741823 < q {
		goto m
	}
	ac = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G23
	if a5 == a6 {
		goto C
	}
	k = d
	ah = b + 60
	h = 0
	ai = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn9963(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if e == 0 {
		goto a
	}
	a7 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[331])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ao == 0 {
		goto E
	}
	a9 = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, G, an, e)
	a = m.M
	ap = a9
F:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap < 0 {
		goto G
	}
	if 1073741823 < r {
		goto o
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		i = ar
		goto p
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	i = at
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = i
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		n = i
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = i
	goto e
q:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	S = R
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aQ == 0 {
		l = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto I
	}
	F = T
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 72 + F<<2
J:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if aR == 0 {
		l = f
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aS != 0 {
		goto K
	}
	l = f + 1
	goto b
t:
	C = 0
	aO = m.G1
	aP = Fn10103(m, l3, L, b+56, C, b+72, l2, o, aO+76841, C)
	a = m.M
	if aP < C {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aJ = m.G1
	aK = Fn10103(m, l3, L, b+56, z, b+72, l2, o, aJ+76841, z)
	a = m.M
	if aK < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aU == 0 {
		goto x
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto J
	}
	goto f
a:
	ax = m.G1
	Fn9973(m, ax+72556, 1009, ax+2323)
	a = m.M
	i = 0
	goto p
y:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto P
	}
	aY = m.G18
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, Y, aZ)
	a = m.M
	if a0 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Z = Fn9980(m, H)
	a = m.M
	if Z == 0 {
		goto a
	}
	c = Z
	goto l
z:
	a4 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a4
	goto A
r:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
B:
	if 1073741823 < q {
		goto a
	}
	av = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto a
	}
	aw = c
	goto r
C:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
R:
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
	k = I
	ah = b + 56
	h = J
	ai = 2
	goto D
E:
	ba = m.Env.PyObject_SetAttr(m, G, an, e)
	a = m.M
	ap = ba
	goto F
G:
	if 1073741823 < r {
		goto a
	}
	au = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		aw = e
		goto r
	}
	goto a
	goto a
}
func Fn10807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, aY, b, c, aZ, a0, Q, a1, a2, a3, R, a4, S, z, a5, T int32
	var a6, a7, e, U, V, W, a8, a9, d, X, A, Y, Z, aa, ab, ba int32
	var ac, bb, bc, bd, ad, be, bf, ae, bg, af, ag, ah, ai, i, aj, bh int32
	var bi, B, C, ak, al, bj, s, t, p, D, E, am, an, bk, bl, bm int32
	var ao, ap, aq, ar, as, g, F, G, bn, u, bo, at, au, H, av, bp int32
	var h, bq, br, I, J, aw, ax, ay, az, q, aA, j, aB, K, r, aC int32
	var aD, aE, aF, v, aG, aH, bs, k, bt, aI, bu, aJ, bv, w, aK, aL int32
	var aM, aN, aO, aP, aQ, l, n, aR, aS, L, aT, aU, f, x, aV, aW int32
	var o, N, bw, aX, y, O int32
	_ = bd
	P = 0
	aY = m.G0
	b = aY - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aZ {
	case 0:
		goto v
	case 1:
		goto w
	default:
		O = P
	}
l:
	m.G0 = b + 32
	return O
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10635(m, l0)
	a = m.M
	O = y
	goto l
b:
	N = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == N {
		y = N
		goto c
	}
	aX = m.G1
	Fn10800(m)
	a = m.M
	Fn10624(m, aX+18047, o, aX+2289)
	a = m.M
	y = N
	goto c
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 0 {
		o = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		o = f
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		o = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = f
	goto b
e:
	L = 199
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		f = L
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		f = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = L
	goto a
f:
	if n == 0 {
		f = l
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		f = l
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = l
	goto a
g:
	bn = Fn10790(m, g, F, b+28, 0, b+24, G)
	a = m.M
	switch bn + 1 {
	case 0:
		l = 199
		n = g
		goto f
	case 1:
		goto x
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo
	if u == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		h = H
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = bp
y:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G23
	if bq == br {
		goto z
	}
	q = h
	aA = -2147483648
	j = 0
	aB = b + 20
A:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	r = Fn10622(m, q, aB, aA, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if j == K {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if r != 0 {
		goto B
	}
	l = 200
	n = g
	goto f
n:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = ao
	F = ap
	G = aq
	goto g
p:
	ao = i
	ap = 0
	aq = ai
	goto n
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk
	if l2 == an {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = am
	F = bm
	G = bl
	goto g
v:
	a0 = m.G5
	if l2 == a0 {
		goto D
	}
	Q = 198
	if l2 == 0 {
		f = Q
		goto a
	}
	a1 = m.G1
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+25810)
	a = m.M
	f = Q
	goto a
D:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	a4 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[332])))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if T == R {
		goto E
	}
	a6 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, z, S)
	a = m.M
	e = a6
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	U = 199
	if e == 0 {
		o = U
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
G:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	d = m.Env.PyObject_VectorcallMethod(m, a9, b+16, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto j
	}
	A = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		Z = A
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y
H:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	if d == ab {
		o = U
		goto b
	}
	ba = m.G5
	if d != ba {
		goto I
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 18047
	bb = m.G4
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, ac+99830, b)
	a = m.M
	goto e
E:
	a7 = m.Env.PyObject_GetAttr(m, z, S)
	a = m.M
	e = a7
	goto F
I:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G11
	bf = m.G1
	if ad == be {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[334])))
	bg = m.G33
	if ad != bg {
		goto K
	}
J:
	af = m.Env.PyDict_Size(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag <= 1073741823 {
		goto L
	}
	p = d
	D = af
	E = 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto e
	}
	ao = p
	ap = D
	aq = E
	goto n
K:
	if ae == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ai = 0
	i = m.Env.PyObject_VectorcallMethod(m, ae, b+16, int32(-2147483647), ai)
	a = m.M
	if i != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto e
L:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + ah
	p = d
	D = af
	E = ah
	goto q
d:
	p = s
	D = t
	E = 0
	goto q
M:
	bj = m.Env.PyObject_GetIter(m, d)
	a = m.M
	s = bj
	t = 0
	goto d
N:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = m.G32
	if aj == bh {
		goto p
	}
	bi = m.G31
	if aj == bi {
		goto p
	}
	B = m.Env.PyObject_GetIter(m, i)
	a = m.M
	C = 0
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		s = B
		t = C
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		s = B
		t = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = B
	t = C
	goto d
C:
	l = 202
	n = am
	goto f
x:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		y = aO
		goto c
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	y = aQ
	goto c
s:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		aJ = k
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aI + 1
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = bu
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	bv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = aJ
	goto l
z:
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aw + 1
P:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	q = I
	aA = 1
	j = J
	aB = b + 16
	goto A
B:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if v == 0 {
		k = r
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		k = r
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = bs
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bt = m.G5
	if k == bt {
		goto g
	}
	goto s
	goto s
}
func Fn10822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, K, aK, q, L, x, N, y, O, z, aL, aM, A, P, B int32
	var Q, r, aN, aO, aP, C, aQ, aR, R, D, E, S, aS, T, U, F int32
	var g, h, aT, aU, aV, aW, V, aX, W, aY, G, aZ, X, a0, a1, c int32
	var Y, a2, H, a3, k, Z, aa, a4, a5, a6, ab, d, a7, a8, I, J int32
	var ac, ad, ae, af, i, l, ag, ah, ai, e, aj, ak, al, am, an, ao int32
	var ap, aq, a9, ba, bb, bc, j, ar, as, at, au, n, av, aw, ax, ay int32
	var az, f, s, aA, aB, t, aC, aD, o, u, bd, be, bf, v, aE, aF int32
	var w, aG, aH, aI, p int32
	var bg int64
	_, _ = aP, bf
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 87259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+99579, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aI = m.G1
	Fn10624(m, aI+86825, 325, aI+2289)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 87259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+99579, b+32)
	a = m.M
	goto c
z:
	o = g + 2
	goto a
A:
	o = g + 3
	goto a
f:
	aX = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[332])))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if X == 0 {
		goto B
	}
	a0 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, G, W)
	a = m.M
	c = a0
C:
	if c == 0 {
		goto b
	}
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[337])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[338])))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a2, H, a3)
	a = m.M
	if k == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	d = k
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G23
	if a7 == a8 {
		goto E
	}
	i = 0
	l = d
	ag = b + 60
	ah = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ai = 0
	e = Fn10622(m, l, ag, ah, ai)
	a = m.M
	if i == ai {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if e == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+56))
	if ap == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto p
	}
	a9 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	j = a9
q:
	if j == 0 {
		n = e
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		f = j
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		f = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = f
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		p = f
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = f
	goto e
t:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto G
	}
	D = l2
	E = b + 72 + l2<<2
	S = R
H:
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if aS == 0 {
		o = D
		goto a
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto H
	}
	F = T
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = F
	h = b + 72 + F<<2
I:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT == 0 {
		o = g
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aU != 0 {
		goto J
	}
	o = g + 1
	goto a
w:
	C = 0
	aQ = m.G1
	aR = Fn10751(m, l3, L, b+56, C, b+72, l2, q, aQ+87259, C)
	a = m.M
	if aR < C {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aL = m.G1
	aM = Fn10751(m, l3, L, b+56, z, b+72, l2, q, aL+87259, z)
	a = m.M
	if aM < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
x:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto m
J:
	aV = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aV == 0 {
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aW == 0 {
		goto A
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto I
	}
	goto f
B:
	a1 = m.Env.PyObject_GetAttr(m, G, W)
	a = m.M
	c = a1
	goto C
b:
	az = m.G1
	Fn10624(m, az+86825, 326, az+2289)
	a = m.M
	f = 0
	goto j
r:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if n == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	n = 0
	goto r
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto O
	}
	a4 = m.G18
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, aa, a5)
	a = m.M
	if a6 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ab = Fn10627(m, H)
	a = m.M
	if ab == 0 {
		goto i
	}
	d = ab
	goto n
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	i = J
	l = I
	ag = b + 56
	ah = 2
	goto F
p:
	if ao == 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if ba != 0 {
		bb = Fn10777(m, c, e)
		a = m.M
		j = bb
		goto q
	}
R:
	bc = Fn10778(m, c, e)
	a = m.M
	j = bc
	goto q
}
func Fn11223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, J, aC, q, K, z, L, A, N, aD, aE, B, O, C, P int32
	var r, aF, aG, aH, aI, aJ, Q, D, E, R, aK, S, T, F, i, j int32
	var aL, aM, aN, aO, U, aP, c, aQ, aR, e, V, aS, W, X, s, aT int32
	var aU, Y, aV, Z, aW, aX, d, g, aY, G, aZ, aa, a0, a1, a2, a3 int32
	var k, t, ab, a4, a5, n, ac, ad, H, ae, af, a6, ag, ah, ai, f int32
	var aj, I, ak, a7, u, a8, v, a9, ba, al, bb, bc, bd, be, am, an int32
	var ao, ap, aq, ar, l, as, at, h, au, av, o, w, bf, bg, bh, x int32
	var aw, ax, y, ay, az, aA, p int32
	var bi int64
	_, _ = aH, bh
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	bi = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 60785
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+99579, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aA = m.G1
	Fn10885(m, aA+60769, 1685, aA+2805)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 60785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 20997
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+99579, b+32)
	a = m.M
	goto c
w:
	o = i + 2
	goto b
x:
	o = i + 3
	goto b
f:
	aP = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = m.G10
	aR = m.G9
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = base.B2i32(c == aR) | (base.B2i32(c == aQ) | base.B2i32(c == aP))
	if V != 1 {
		goto y
	}
	aS = m.G9
	X = base.B2i32(c == aS)
z:
	if X == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if aT&8 != 0 {
		goto l
	}
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[341])))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if Z == 0 {
		goto A
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, s, Y)
	a = m.M
	d = aW
B:
	g = 1688
	if d == 0 {
		f = g
		goto a
	}
	aY = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[342])))
	aZ = m.G5
	if G == aZ {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	a1 = m.G14
	if aa == a1 {
		goto m
	}
	if a0&268435456 == 0 {
		goto m
	}
C:
	a2 = m.Env.PyNumber_Remainder(m, G, d)
	a = m.M
	k = a2
D:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		goto E
	}
	if 1073741823 < t {
		goto n
	}
	ab = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	n = Fn10894(m, a5, b+60, -2147483647)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if n == 0 {
		f = g
		goto a
	}
	H = 0
	Fn10935(m, n, H, H, H)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		f = g
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af == 0 {
		ai = n
		goto p
	}
	f = g
a:
	aj = m.G1
	Fn10885(m, aj+60769, f, aj+2805)
	a = m.M
	I = 0
	if e == I {
		h = I
		goto h
	}
	l = I
i:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		h = l
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		h = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = l
h:
	if c == 0 {
		p = h
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		p = h
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = h
	goto e
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto F
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
G:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if aK == 0 {
		o = D
		goto b
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto G
	}
	F = S
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
H:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if aL == 0 {
		o = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aM != 0 {
		goto I
	}
	o = i + 1
	goto b
t:
	aI = m.G1
	aJ = Fn11038(m, l3, K, b+56, b+72, l2, q, aI+60785)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aD = m.G1
	aE = Fn11038(m, l3, K, b+56, b+72, l2, q, aD+60785)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto k
I:
	aN = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aN == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aO == 0 {
		goto x
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto H
	}
	goto f
r:
	a7 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[343])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ak == 0 {
		goto N
	}
	if v == 0 {
		goto O
	}
	a9 = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, e, u, c)
	a = m.M
	al = a9
P:
	if 0 <= al {
		goto s
	}
	aq = 1690
Q:
	ar = m.G1
	Fn10885(m, ar+60769, aq, ar+2805)
	a = m.M
	l = 0
	goto i
y:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= W {
		X = W
		goto z
	}
	f = 1687
	goto a
p:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	f = g
	goto a
E:
	if 1073741823 < t {
		f = g
		goto a
	}
	ah = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		f = g
		goto a
	}
	ai = d
	goto p
l:
	if V == 0 {
		goto R
	}
	a6 = m.G9
	ak = base.B2i32(c == a6)
	goto r
A:
	aX = m.Env.PyObject_GetAttr(m, s, Y)
	a = m.M
	d = aX
	goto B
m:
	a3 = m.Env.PyUnicode_Format(m, G, d)
	a = m.M
	k = a3
	goto D
R:
	ag = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ag {
		ak = ag
		goto r
	}
	f = 1689
	goto a
s:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		l = an
		goto i
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	l = ap
	goto i
N:
	if v == 0 {
		goto S
	}
	bb = m.G5
	bc = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, e, u, bb)
	a = m.M
	am = bc
T:
	if 0 <= am {
		goto s
	}
	aq = 1692
	goto Q
O:
	ba = m.Env.PyObject_SetAttr(m, e, u, c)
	a = m.M
	al = ba
	goto P
S:
	bd = m.G5
	be = m.Env.PyObject_SetAttr(m, e, u, bd)
	a = m.M
	am = be
	goto T
}
func Fn11386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, J, aJ, p, K, x, L, y, N, z, aK, aL, A, O, B int32
	var P, q, aM, aN, aO, C, aP, aQ, Q, D, E, R, aR, S, T, F int32
	var f, g, aS, aT, aU, aV, U, V, aW, aX, aY, G, aZ, j, W, X int32
	var a0, a1, a2, Y, d, a3, Z, a4, aa, a5, a6, c, ab, ac, e, a7 int32
	var ad, a8, ae, a9, ba, h, af, ag, bb, bc, H, I, ah, ai, aj, ak int32
	var k, al, i, am, an, ao, ap, aq, ar, as, at, r, au, av, aw, ax int32
	var ay, l, s, az, aA, t, aB, aC, n, u, bd, be, bf, v, aD, aE int32
	var w, aF, aG, aH, o int32
	var bg int64
	_, _ = aO, bf
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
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
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 60208
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+99579, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aH = m.G1
	Fn11290(m, aH+60194, 76, aH+2615)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 60208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+99579, b+32)
	a = m.M
	goto c
y:
	n = f + 2
	goto b
z:
	n = f + 3
	goto b
f:
	V = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[346])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[347])))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aY, G, aZ)
	a = m.M
	if j == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	d = j
l:
	a3 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[348])))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if aa == 0 {
		goto B
	}
	a5 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	c = a5
C:
	if c == 0 {
		r = d
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	e = m.Env.PySet_New(m, aW)
	a = m.M
	if e == 0 {
		goto o
	}
	a7 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[349])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ae == 0 {
		goto D
	}
	a9 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	h = a9
E:
	if h == 0 {
		r = e
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G23
	if bb == bc {
		goto F
	}
	k = c
	al = b + 68
	i = 0
	am = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	an = Fn11284(m, k, al, am)
	a = m.M
	if i == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if an == 0 {
		goto a
	}
	l = an
H:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = l
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		o = l
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto I
	}
	D = l2
	E = b + 56 + l2<<2
	R = Q
J:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if aR == 0 {
		n = D
		goto b
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto J
	}
	F = S
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 56 + F<<2
K:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if aS == 0 {
		n = f
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aT != 0 {
		goto L
	}
	n = f + 1
	goto b
v:
	C = 0
	aP = m.G1
	aQ = Fn11373(m, l3, K, b+64, C, b+56, l2, p, aP+60208, C)
	a = m.M
	if aQ < C {
		goto c
	}
	goto s
j:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = 0
	aK = m.G1
	aL = Fn11373(m, l3, K, b+64, z, b+56, l2, p, aK+60208, z)
	a = m.M
	if aL < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
L:
	aU = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aU == 0 {
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aV == 0 {
		goto z
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto K
	}
	goto f
a:
	ay = m.G1
	Fn11290(m, ay+60194, 81, ay+2615)
	a = m.M
	l = 0
	goto H
A:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto Q
	}
	a0 = m.G18
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, X, a1)
	a = m.M
	if a2 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	Y = Fn11297(m, G)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto l
B:
	a6 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	c = a6
	goto C
o:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
m:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if c == 0 {
		goto a
	}
	goto o
D:
	ba = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	h = ba
	goto E
F:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
R:
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ai + 1
S:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	k = H
	al = b + 64
	i = I
	am = 3
	goto G
}
func Fn11417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aH, b, aI, z, A, H, B, aJ, aK, i, s, aL, aM, aN, t int32
	var I, g, J, aO, C, aP, n, K, u, aQ, aR, aS, L, N, O, aT int32
	var aU, aV, P, e, aW, Q, aX, R, aY, aZ, d, S, T, a0, U, a1 int32
	var V, a2, a3, f, a4, W, a5, X, a6, a7, k, Y, Z, a8, a9, o int32
	var p, aa, ab, D, E, ac, ad, h, j, v, w, c, ae, af, ag, ah int32
	var ai, aj, ak, ba, al, bb, am, bc, bd, l, be, bf, an, ao, ap, aq int32
	var ar, as, at, au, F, av, aw, ax, x, ay, az, aA, aB, aC, aD, q int32
	var y, aE, aF, aG, r int32
	var bg int64
	_, _ = aN, aS
	G = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aI = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == G {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 55358
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 100125
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+99579, b)
	a = m.M
b:
	aG = m.G1
	Fn11290(m, aG+55339, 376, aG+2615)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		r = q
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		r = q
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = q
	goto c
a:
	aD = m.G1
	Fn11290(m, aD+55339, 378, aD+2615)
	a = m.M
	q = 0
	goto j
d:
	aW = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[352])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if R == 0 {
		goto x
	}
	aY = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	d = aY
y:
	if d == 0 {
		x = e
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[353])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto z
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, g, U)
	a = m.M
	f = a2
A:
	if f == 0 {
		goto m
	}
	a4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[354])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if X == 0 {
		goto B
	}
	a6 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f, W)
	a = m.M
	k = a6
C:
	if k == 0 {
		x = f
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G23
	if a8 == a9 {
		goto D
	}
	h = 0
	j = d
	v = b + 60
	w = -2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c = Fn11284(m, j, v, w)
	a = m.M
	if h == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if c == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
E:
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[355])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if am == 0 {
		goto F
	}
	bc = m.T0[am].(func(*base.Module, int32, int32) int32)(m, g, al)
	a = m.M
	l = bc
G:
	if l == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if an == 0 {
		goto a
	}
	q = an
	goto j
I:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto J
	}
	aT = m.G18
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, O, aU)
	a = m.M
	if aV == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	P = Fn11297(m, C)
	a = m.M
	if P == 0 {
		goto a
	}
	e = P
	goto d
K:
	if i == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	J = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[346])))
	C = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[351])))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aO, C, aP)
	a = m.M
	if n == 0 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		e = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
	e = n
	goto d
h:
	if l2 != 1 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	g = t
	goto g
i:
	B = 0
	aJ = m.G1
	aK = Fn11373(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aJ+55358, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < B {
		goto K
	}
	if l2 != 0 {
		g = i
		goto g
	}
	if i != 0 {
		g = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 55358
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 100125
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+99579, b+32)
	a = m.M
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto i
x:
	aZ = m.Env.PyObject_GetAttr(m, e, Q)
	a = m.M
	d = aZ
	goto y
t:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto a
m:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto a
	}
	aC = d
	goto t
k:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if d == 0 {
		goto a
	}
	goto m
z:
	a3 = m.Env.PyObject_GetAttr(m, g, U)
	a = m.M
	f = a3
	goto A
B:
	a7 = m.Env.PyObject_GetAttr(m, f, W)
	a = m.M
	k = a7
	goto C
D:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
O:
	D = 2
	E = b + 56
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		h = p
		j = o
		v = E
		w = D
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		h = p
		j = o
		v = E
		w = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = p
	j = o
	v = E
	w = D
	goto e
F:
	bd = m.Env.PyObject_GetAttr(m, g, al)
	a = m.M
	l = bd
	goto G
H:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	F = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		aw = F
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av
P:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax == 0 {
		aC = c
		goto t
	}
	goto a
	goto a
}
