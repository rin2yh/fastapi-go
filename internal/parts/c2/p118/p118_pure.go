//go:build !arm64 && !amd64

package p118

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p117"
	"unsafe"
)

func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aO, b, aP, D, E, J, aQ, aR, j, x, aS, aT, aU, y, K int32
	var c, L, N, aV, F, aW, r, O, z, aX, aY, aZ, P, Q, R, a0 int32
	var a1, a2, S, h, a3, a4, G, H, T, U, V, W, X, s, n, Y int32
	var Z, g, aa, ab, ac, ad, ae, a5, a6, af, a7, a8, a9, e, ba, bb int32
	var bc, bd, ag, ah, ai, aj, ak, al, be, bf, am, A, an, ao, ap, aq int32
	var d, ar, bg, bh, as, bi, bj, bk, f, bl, bm, bn, bo, at, au, av int32
	var aw, bp, bq, B, ax, ay, az, aA, k, aB, o, p, q, aC, t, u int32
	var v, aD, aE, aF, aG, aH, aI, l, i, aJ, aK, C, aL, aM, aN, w int32
	var br int64
	_, _ = aU, aZ
	I = 0
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aP = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == I {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 58057
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 124857
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, z+124398, b)
	a = m.M
a:
	aN = m.G1
	Fn248(m, aN+58050, 306, aN+3496)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		w = i
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		w = i
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		w = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = i
	goto d
o:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if e == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if u == 0 {
		l = t
		i = v
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		l = t
		i = v
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		l = t
		i = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = t
	i = v
	goto c
b:
	aC = m.G1
	Fn248(m, aC+58050, q, aC+3496)
	a = m.M
	t = o
	u = p
	v = 0
	goto o
q:
	if aj != 0 {
		goto z
	}
	d = c
f:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = m.G16
	bh = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	if ar == bg {
		goto A
	}
	bi = m.G35
	if ar != bi {
		goto B
	}
A:
	bj = Fn393(m, g, as)
	a = m.M
	f = bj
C:
	if f != 0 {
		goto D
	}
	o = d
	p = 0
	q = 317
	goto b
g:
	ai = m.G1
	Fn248(m, ai+58050, 309, ai+3496)
	a = m.M
	l = c
	i = 0
	goto c
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a4 = m.G12
	if a3 == a4 {
		goto E
	}
	X = b + 68
	s = h
	n = 0
	Y = -2147483648
F:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	g = Fn252(m, s, X, Y)
	a = m.M
	if n == Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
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
	if g == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = m.G16
	a6 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	if ae == a5 {
		goto G
	}
	a7 = m.G35
	if ae != a7 {
		goto H
	}
G:
	a8 = Fn393(m, g, af)
	a = m.M
	e = a8
I:
	if e != 0 {
		goto J
	}
	o = c
	p = 0
	q = 312
	goto b
K:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto L
	}
	a0 = m.G22
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, R, a1)
	a = m.M
	if a2 == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	S = Fn268(m, F)
	a = m.M
	if S == 0 {
		goto g
	}
	h = S
	goto h
M:
	if j == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
N:
	N = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	F = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	aW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aV, F, aW)
	a = m.M
	if r == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		h = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	h = r
	goto h
l:
	if l2 != 1 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	c = y
	goto j
m:
	aQ = m.G1
	aR = Fn344(m, l3, l1+l2<<2, b+64, b+60, l2, D, aQ+58057)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR < 0 {
		goto M
	}
	if l2 != 0 {
		c = j
		goto j
	}
	if j != 0 {
		c = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 58057
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 124857
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, x+124398, b+32)
	a = m.M
	goto a
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto m
E:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = T + 1
Q:
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
R:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	X = b + 64
	s = G
	n = H
	Y = 1
	goto F
H:
	a9 = m.Env.PyObject_GetItem(m, g, af)
	a = m.M
	e = a9
	goto I
J:
	ba = m.G18
	if e == ba {
		goto t
	}
	bb = m.G17
	if e == bb {
		goto t
	}
	bc = m.G5
	if e != bc {
		goto S
	}
t:
	bd = m.G18
	aj = base.B2i32(e == bd)
	goto q
S:
	ag = 0
	ah = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ag <= ah {
		aj = ah
		goto q
	}
	o = c
	p = ag
	q = 313
	goto b
z:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	al = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	am = 0
	A = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483645), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if A == 0 {
		o = c
		p = am
		q = 314
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		d = A
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		d = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = A
	goto f
B:
	bk = m.Env.PyObject_GetItem(m, g, as)
	a = m.M
	f = bk
	goto C
D:
	bl = m.G18
	if f == bl {
		goto v
	}
	bm = m.G17
	if f == bm {
		goto v
	}
	bn = m.G5
	if f != bn {
		goto U
	}
v:
	bo = m.G18
	au = base.B2i32(f == bo)
V:
	if au != 0 {
		goto W
	}
	k = d
k:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
X:
	t = k
	u = f
	v = k
	goto o
U:
	at = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= at {
		au = at
		goto V
	}
	o = d
	p = f
	q = 318
	goto b
W:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aw = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	B = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483645), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if B == 0 {
		o = d
		p = f
		q = 319
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		k = B
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		k = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = B
	goto k
}
func Fn1722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, z, aZ, A, B, O, C, P, D, Q, E, R, a0, a1, S int32
	var a2, T, a3, U, n, V, a4, W, a5, X, o, a6, F, a7, G, p int32
	var Y, Z, q, aa, H, I, J, ab, K, ac, a8, ad, a9, ae, L, ba int32
	var af, bb, ag, i, bc, ah, ai, bd, be, bf, f, j, bg, aj, k, e int32
	var bh, ak, bi, bj, c, r, bk, bl, bm, bn, al, am, an, ao, bo, ap int32
	var bp, aq, bq, br, d, ar, as, bs, bt, s, at, N, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, g, aE, h, aF, aG, aH, aI, aJ, aK, t int32
	var aL, aM, aN, u, bu, bv, bw, v, aO, aP, w, aQ, aR, x, aS, aT int32
	var y, aU, aV, aW, l int32
	var aX, bx, by int64
	_, _, _ = bc, bf, bw
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bx = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ah = i + 6718
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto C
	}
	ai = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, i+124398, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aW = m.G1
	Fn1610(m, aW+71794, 266, aW+1428)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+124398, b+32)
	a = m.M
	goto e
b:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[11])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto E
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = bi
F:
	r = 272
	if c == 0 {
		g = r
		goto a
	}
	bk = m.G18
	if c == bk {
		goto r
	}
	bl = m.G17
	if c == bl {
		goto r
	}
	bm = m.G5
	if c != bm {
		goto G
	}
r:
	bn = m.G18
	am = base.B2i32(c == bn)
H:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if am == 0 {
		goto i
	}
	bo = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[11])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aq == 0 {
		goto I
	}
	bq = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	d = bq
J:
	ar = 273
	if d == 0 {
		g = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483644), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	N = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		av = N
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		g = ar
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		h = az
		goto t
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	h = aB
t:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = h
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		l = h
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = h
	goto d
l:
	G = 0
	switch l2 + -2 {
	case 0:
		H = G
		I = G
		goto w
	case 1:
		Z = G
		goto x
	case 2:
		goto M
	default:
		goto z
	}
m:
	a0 = m.G1
	a1 = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, A, a0+72198)
	a = m.M
	if a1 < 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		n = S
		goto N
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto O
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	n = U
N:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		o = V
		goto P
	}
	a4 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < W {
		goto Q
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
Q:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	o = X
P:
	if 1 < uint32(l2) {
		f = n
		j = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto q
	}
	F = l2 + 1
	if F == 2 {
		f = n
		j = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if a7 == 0 {
		aN = F
		goto q
	}
	f = n
	j = o
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto o
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto p
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		L = H
		goto X
	}
	a8 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ad {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ad + 1
Y:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
X:
	if I != 0 {
		f = L
		j = I
		goto b
	}
	ba = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < af {
		goto Z
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = af + 1
Z:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	f = L
	j = ag
	goto b
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	H = q
	I = Z
	goto w
M:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	Z = p
	goto x
A:
	ah = i + 7192
	goto B
C:
	ai = 2
	goto D
E:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = bj
	goto F
a:
	aE = m.G1
	Fn1610(m, aE+71794, g, aE+1428)
	a = m.M
	h = 0
	goto t
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		g = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = r
	goto a
G:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto ac
	}
	am = al
	goto H
I:
	br = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	d = br
	goto J
}
func Fn1727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, z, aZ, A, B, O, C, P, D, Q, E, R, a0, a1, S int32
	var a2, T, a3, U, n, V, a4, W, a5, X, o, a6, F, a7, G, p int32
	var Y, Z, q, aa, H, I, J, ab, K, ac, a8, ad, a9, ae, L, ba int32
	var af, bb, ag, i, bc, ah, ai, bd, be, bf, f, j, bg, aj, k, e int32
	var bh, ak, bi, bj, c, r, bk, bl, bm, bn, al, am, an, ao, bo, ap int32
	var bp, aq, bq, br, d, ar, as, bs, bt, s, at, N, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, g, aE, h, aF, aG, aH, aI, aJ, aK, t int32
	var aL, aM, aN, u, bu, bv, bw, v, aO, aP, w, aQ, aR, x, aS, aT int32
	var y, aU, aV, aW, l int32
	var aX, bx, by int64
	_, _, _ = bc, bf, bw
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bx = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ah = i + 6718
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto C
	}
	ai = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, i+124398, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aW = m.G1
	Fn1610(m, aW+71914, 329, aW+1428)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+124398, b+32)
	a = m.M
	goto e
b:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[11])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto E
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = bi
F:
	r = 335
	if c == 0 {
		g = r
		goto a
	}
	bk = m.G18
	if c == bk {
		goto r
	}
	bl = m.G17
	if c == bl {
		goto r
	}
	bm = m.G5
	if c != bm {
		goto G
	}
r:
	bn = m.G18
	am = base.B2i32(c == bn)
H:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if am == 0 {
		goto i
	}
	bo = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[11])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aq == 0 {
		goto I
	}
	bq = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	d = bq
J:
	ar = 336
	if d == 0 {
		g = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483644), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	N = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		av = N
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		g = ar
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		h = az
		goto t
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	h = aB
t:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = h
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		l = h
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = h
	goto d
l:
	G = 0
	switch l2 + -2 {
	case 0:
		H = G
		I = G
		goto w
	case 1:
		Z = G
		goto x
	case 2:
		goto M
	default:
		goto z
	}
m:
	a0 = m.G1
	a1 = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, A, a0+72198)
	a = m.M
	if a1 < 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		n = S
		goto N
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto O
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	n = U
N:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		o = V
		goto P
	}
	a4 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < W {
		goto Q
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
Q:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	o = X
P:
	if 1 < uint32(l2) {
		f = n
		j = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto q
	}
	F = l2 + 1
	if F == 2 {
		f = n
		j = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if a7 == 0 {
		aN = F
		goto q
	}
	f = n
	j = o
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto o
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto p
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		L = H
		goto X
	}
	a8 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ad {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ad + 1
Y:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
X:
	if I != 0 {
		f = L
		j = I
		goto b
	}
	ba = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < af {
		goto Z
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = af + 1
Z:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	f = L
	j = ag
	goto b
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	H = q
	I = Z
	goto w
M:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	Z = p
	goto x
A:
	ah = i + 7192
	goto B
C:
	ai = 2
	goto D
E:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = bj
	goto F
a:
	aE = m.G1
	Fn1610(m, aE+71914, g, aE+1428)
	a = m.M
	h = 0
	goto t
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		g = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = r
	goto a
G:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto ac
	}
	am = al
	goto H
I:
	br = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	d = br
	goto J
}
func Fn1738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, z, aZ, A, B, O, C, P, D, Q, E, R, a0, a1, S int32
	var a2, T, a3, U, n, V, a4, W, a5, X, o, a6, F, a7, G, p int32
	var Y, Z, q, aa, H, I, J, ab, K, ac, a8, ad, a9, ae, L, ba int32
	var af, bb, ag, i, bc, ah, ai, bd, be, bf, f, j, bg, aj, k, e int32
	var bh, ak, bi, bj, c, r, bk, bl, bm, bn, al, am, an, ao, bo, ap int32
	var bp, aq, bq, br, d, ar, as, bs, bt, s, at, N, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, g, aE, h, aF, aG, aH, aI, aJ, aK, t int32
	var aL, aM, aN, u, bu, bv, bw, v, aO, aP, w, aQ, aR, x, aS, aT int32
	var y, aU, aV, aW, l int32
	var aX, bx, by int64
	_, _, _ = bc, bf, bw
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bx = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 68760
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ah = i + 6718
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto C
	}
	ai = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, i+124398, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aW = m.G1
	Fn1610(m, aW+68577, 499, aW+1428)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 68760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+124398, b+32)
	a = m.M
	goto e
b:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[11])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto E
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = bi
F:
	r = 505
	if c == 0 {
		g = r
		goto a
	}
	bk = m.G18
	if c == bk {
		goto r
	}
	bl = m.G17
	if c == bl {
		goto r
	}
	bm = m.G5
	if c != bm {
		goto G
	}
r:
	bn = m.G18
	am = base.B2i32(c == bn)
H:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if am == 0 {
		goto i
	}
	bo = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[11])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aq == 0 {
		goto I
	}
	bq = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	d = bq
J:
	ar = 506
	if d == 0 {
		g = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483644), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	N = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		av = N
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		g = ar
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		h = az
		goto t
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	h = aB
t:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = h
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		l = h
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = h
	goto d
l:
	G = 0
	switch l2 + -2 {
	case 0:
		H = G
		I = G
		goto w
	case 1:
		Z = G
		goto x
	case 2:
		goto M
	default:
		goto z
	}
m:
	a0 = m.G1
	a1 = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, A, a0+68760)
	a = m.M
	if a1 < 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		n = S
		goto N
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto O
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	n = U
N:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		o = V
		goto P
	}
	a4 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < W {
		goto Q
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
Q:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	o = X
P:
	if 1 < uint32(l2) {
		f = n
		j = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto q
	}
	F = l2 + 1
	if F == 2 {
		f = n
		j = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if a7 == 0 {
		aN = F
		goto q
	}
	f = n
	j = o
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto o
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto p
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		L = H
		goto X
	}
	a8 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ad {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ad + 1
Y:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
X:
	if I != 0 {
		f = L
		j = I
		goto b
	}
	ba = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < af {
		goto Z
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = af + 1
Z:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	f = L
	j = ag
	goto b
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	H = q
	I = Z
	goto w
M:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	Z = p
	goto x
A:
	ah = i + 7192
	goto B
C:
	ai = 2
	goto D
E:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = bj
	goto F
a:
	aE = m.G1
	Fn1610(m, aE+68577, g, aE+1428)
	a = m.M
	h = 0
	goto t
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		g = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = r
	goto a
G:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto ac
	}
	am = al
	goto H
I:
	br = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	d = br
	goto J
}
func Fn1745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, z, aZ, A, B, O, C, P, D, Q, E, R, a0, a1, S int32
	var a2, T, a3, U, n, V, a4, W, a5, X, o, a6, F, a7, G, p int32
	var Y, Z, q, aa, H, I, J, ab, K, ac, a8, ad, a9, ae, L, ba int32
	var af, bb, ag, i, bc, ah, ai, bd, be, bf, f, j, bg, aj, k, e int32
	var bh, ak, bi, bj, c, r, bk, bl, bm, bn, al, am, an, ao, bo, ap int32
	var bp, aq, bq, br, d, ar, as, bs, bt, s, at, N, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, g, aE, h, aF, aG, aH, aI, aJ, aK, t int32
	var aL, aM, aN, u, bu, bv, bw, v, aO, aP, w, aQ, aR, x, aS, aT int32
	var y, aU, aV, aW, l int32
	var aX, bx, by int64
	_, _, _ = bc, bf, bw
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bx = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 11429
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ah = i + 6718
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto C
	}
	ai = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, i+124398, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aW = m.G1
	Fn1610(m, aW+11264, 607, aW+1428)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 11429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+124398, b+32)
	a = m.M
	goto e
b:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[11])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto E
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = bi
F:
	r = 613
	if c == 0 {
		g = r
		goto a
	}
	bk = m.G18
	if c == bk {
		goto r
	}
	bl = m.G17
	if c == bl {
		goto r
	}
	bm = m.G5
	if c != bm {
		goto G
	}
r:
	bn = m.G18
	am = base.B2i32(c == bn)
H:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if am == 0 {
		goto i
	}
	bo = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[11])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aq == 0 {
		goto I
	}
	bq = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	d = bq
J:
	ar = 614
	if d == 0 {
		g = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483644), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	N = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		av = N
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		g = ar
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		h = az
		goto t
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	h = aB
t:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = h
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		l = h
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = h
	goto d
l:
	G = 0
	switch l2 + -2 {
	case 0:
		H = G
		I = G
		goto w
	case 1:
		Z = G
		goto x
	case 2:
		goto M
	default:
		goto z
	}
m:
	a0 = m.G1
	a1 = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, A, a0+11429)
	a = m.M
	if a1 < 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		n = S
		goto N
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto O
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	n = U
N:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		o = V
		goto P
	}
	a4 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < W {
		goto Q
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
Q:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	o = X
P:
	if 1 < uint32(l2) {
		f = n
		j = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto q
	}
	F = l2 + 1
	if F == 2 {
		f = n
		j = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if a7 == 0 {
		aN = F
		goto q
	}
	f = n
	j = o
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto o
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto p
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		L = H
		goto X
	}
	a8 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ad {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ad + 1
Y:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
X:
	if I != 0 {
		f = L
		j = I
		goto b
	}
	ba = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < af {
		goto Z
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = af + 1
Z:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	f = L
	j = ag
	goto b
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	H = q
	I = Z
	goto w
M:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	Z = p
	goto x
A:
	ah = i + 7192
	goto B
C:
	ai = 2
	goto D
E:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = bj
	goto F
a:
	aE = m.G1
	Fn1610(m, aE+11264, g, aE+1428)
	a = m.M
	h = 0
	goto t
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		g = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = r
	goto a
G:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto ac
	}
	am = al
	goto H
I:
	br = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	d = br
	goto J
}
func Fn1886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, a5, b, S, T, B, C, U, D, V, E, W, a6, a7, X, a8 int32
	var Y, a9, Z, F, aa, n, ab, G, ba, o, bb, bc, bd, p, ac, ad int32
	var q, ae, af, r, ag, H, I, J, ah, be, ai, bf, aj, K, s, ak int32
	var t, u, al, bg, bh, L, bi, i, am, f, bj, an, ao, ap, bk, bl int32
	var bm, v, aq, ar, w, as, at, au, av, bn, bo, bp, aw, d, bq, br int32
	var N, O, ax, ay, az, aA, g, j, aB, aC, aD, c, aE, aF, aG, aH int32
	var P, aI, Q, bs, e, aJ, bt, bu, x, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, R, aV, aW, aX, aY, h, y, aZ, a0, z, a1, a2 int32
	var A, a3, a4, k int32
	var bv, bw int64
	_, _, _ = bd, bj, bm
	l = 0
	a5 = m.G0
	b = a5 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == l {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 12659
	bj = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	an = f + 6718
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 1 {
		goto C
	}
	ao = 3
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	if l2 < 1 {
		goto E
	}
	ap = f + 27538
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, f+124398, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	au = m.G1
	Fn1833(m, au+12635, 87, au+4294)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		k = h
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		k = h
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		k = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = h
	goto c
a:
	aY = m.G1
	Fn1833(m, aY+12635, 104, aY+4294)
	a = m.M
	h = 0
	goto h
k:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G12
	if bq == br {
		goto G
	}
	g = 0
	j = d
	aB = b + 84
	aC = -2147483648
H:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c = Fn1828(m, j, aB, aC)
	a = m.M
	if g == aD {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if c == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		Q = P
		goto I
	}
	aI = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	Q = aI
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bs = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[19])))
	if e == 0 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ + 1
K:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[20])))
	x = m.Env.PyObject_VectorcallMethod(m, bu, b+80, int32(-2147483646), e)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if x == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		h = aS
		goto h
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	h = aU
	goto h
L:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto M
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, av, bo)
	a = m.M
	if bp == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aw = Fn1835(m, L)
	a = m.M
	if aw == 0 {
		goto a
	}
	d = aw
	goto k
d:
	al = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[17])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[18])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bh, L, bi)
	a = m.M
	if i == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
	d = i
	goto k
m:
	switch l2 + -1 {
	case 0:
		H = 0
		I = l
		goto v
	case 1:
		af = l
		goto w
	case 2:
		goto N
	default:
		goto z
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	a6 = m.G1
	a7 = Fn1881(m, l3, l1+l2<<2, b+80, b+64, l2, B, a6+12659)
	a = m.M
	if a7 < 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X != 0 {
		F = X
		goto O
	}
	a8 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Y {
		goto P
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = Y + 1
P:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	F = Z
O:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa != 0 {
		G = aa
		goto Q
	}
	n = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	G = n
Q:
	if l2 != 0 {
		t = F
		u = G
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ba != 0 {
		t = F
		u = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 12659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, o+124398, b+32)
	a = m.M
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto n
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto o
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto p
v:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	if H != 0 {
		K = H
		goto W
	}
	be = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ai {
		goto X
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ai + 1
X:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	K = aj
W:
	if I != 0 {
		t = K
		u = I
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = K
	u = s
	goto d
w:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	H = r
	I = af
	goto v
N:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	af = q
	goto w
A:
	an = f + 7192
	goto B
C:
	ao = 1
	goto D
E:
	ap = f + 124857
	goto F
G:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
ac:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	g = O
	j = N
	aB = b + 80
	aC = 1
	goto H
J:
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		aW = R
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV
ad:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, D, bc, E, F, V, G, W, H, X, I, Y, J, bd, be int32
	var Z, bf, aa, bg, ab, K, ac, bh, ad, bi, ae, L, af, bj, ag, bk int32
	var ah, N, bl, o, bm, bn, bo, p, ai, aj, f, q, ak, al, r, am int32
	var an, ao, s, ap, O, P, Q, R, aq, bp, ar, bq, as, S, br, at int32
	var bs, au, T, bt, av, bu, aw, g, h, i, ax, t, U, ay, bv, az int32
	var aA, d, bw, j, bx, aB, aC, aD, by, bz, bA, u, aE, aF, v, aG int32
	var aH, w, aI, aJ, aK, bB, aL, aM, aN, aO, c, aP, aQ, aR, aS, bC int32
	var x, bD, bE, aT, bF, y, aU, aV, k, aW, aX, aY, aZ, a0, a1, e int32
	var z, a2, a3, A, a4, a5, B, a6, a7, C, a8, a9, l int32
	var ba, bG, bH, n int64
	_, _, _, _ = bo, bw, bx, bA
	bb = m.G0
	b = bb - 112
	m.G0 = b
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	D = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50255
	bx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aB = j + 6718
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto B
	}
	aC = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto D
	}
	aD = j + 27538
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, j+124398, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aK = m.G1
	Fn2087(m, aK+50235, 610, aK+4378)
	a = m.M
	l = 0
c:
	m.G0 = b + 112
	return l
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		l = e
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		l = e
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	l = e
	goto c
r:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	e = a1
	goto a
l:
	aW = m.G1
	Fn2087(m, aW+50235, 610, aW+4378)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		e = 0
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	aZ = 0
	if aY != 0 {
		e = aZ
		goto a
	}
	a0 = k
	a1 = aZ
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aP + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
I:
	bC = m.G2
	x = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[29])))
	y = Fn2213(m, bD, bC+1035, bE, c, aT, aT, bF)
	a = m.M
	if y == 0 {
		k = c
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		e = y
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV == 0 {
		a0 = c
		a1 = y
		goto r
	}
	e = y
	goto a
t:
	bB = *(*int32)(unsafe.Add(a, uint32(t)+152))
	aL = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if aL != 0 {
		c = aL
		goto s
	}
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		k = aM
		goto l
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	k = aO
	goto l
d:
	ax = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[24])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[25])))
	if ay < 1 {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bv != 44 {
		goto t
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[25]))) = aA
	d = *(*int32)(unsafe.Add(a, uint32(az+963700+aA<<2)+1336))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	bw = m.Env.PyObject_Init(m, d, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto s
m:
	f = 0
	switch l2 + -1 {
	case 0:
		O = f
		P = f
		Q = f
		goto u
	case 1:
		an = f
		ao = f
		goto v
	case 2:
		al = f
		goto w
	case 3:
		goto J
	default:
		goto y
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	J = 0
	bd = m.G1
	be = Fn2189(m, l3, l1+l2<<2, b+64, J, b+96, l2, E, bd+50255, J)
	a = m.M
	if be < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	bf = m.G17
	aa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < aa {
		goto L
	}
	bg = m.G17
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa + 1
L:
	ab = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	K = ab
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		L = ac
		goto M
	}
	bh = m.G18
	ad = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ad {
		goto N
	}
	bi = m.G18
	*(*int32)(unsafe.Add(a, uint32(bi))) = ad + 1
N:
	ae = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		N = af
		goto O
	}
	bj = m.G18
	ag = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ag {
		goto P
	}
	bk = m.G18
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag + 1
P:
	ah = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	N = ah
O:
	if l2 != 0 {
		g = L
		h = K
		i = N
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bl != 0 {
		g = L
		h = K
		i = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 50255
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, o+124398, b+32)
	a = m.M
	goto e
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto n
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto p
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto q
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if P != 0 {
		S = P
		goto V
	}
	bp = m.G17
	ar = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ar {
		goto W
	}
	bq = m.G17
	*(*int32)(unsafe.Add(a, uint32(bq))) = ar + 1
W:
	as = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	S = as
V:
	if O != 0 {
		T = O
		goto X
	}
	br = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < at {
		goto Y
	}
	bs = m.G18
	*(*int32)(unsafe.Add(a, uint32(bs))) = at + 1
Y:
	au = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	T = au
X:
	if Q != 0 {
		g = T
		h = S
		i = Q
		goto d
	}
	bt = m.G18
	av = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < av {
		goto Z
	}
	bu = m.G18
	*(*int32)(unsafe.Add(a, uint32(bu))) = av + 1
Z:
	aw = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	g = T
	h = S
	i = aw
	goto d
v:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	O = ao
	P = s
	Q = an
	goto u
w:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	an = al
	ao = r
	goto v
J:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	al = q
	goto w
z:
	aB = j + 7192
	goto A
B:
	aC = 1
	goto C
D:
	aD = j + 124857
	goto E
}
func Fn3722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, D, bb, E, F, V, G, W, H, X, I, Y, J, bc, bd int32
	var Z, be, aa, bf, ab, K, ac, bg, ad, bh, ae, L, af, bi, ag, bj int32
	var ah, N, bk, p, bl, bm, bn, q, ai, aj, g, r, ak, al, s, am int32
	var an, ao, t, ap, O, P, Q, R, aq, bo, ar, bp, as, S, bq, at int32
	var br, au, T, bs, av, bt, aw, h, i, j, ax, u, U, ay, bu, az int32
	var aA, c, bv, k, bw, aB, aC, aD, bx, by, bz, v, aE, aF, w, aG int32
	var aH, x, aI, aJ, aK, bA, aL, aM, aN, aO, d, aP, aQ, aR, aS, bB int32
	var l, bC, bD, bE, bF, bG, y, aT, aU, n, aV, aW, aX, aY, aZ, a0 int32
	var e, z, a1, a2, A, a3, a4, B, a5, a6, C, a7, a8, o int32
	var a9, bH, bI, f int64
	_, _, _, _ = bn, bv, bw, bz
	ba = m.G0
	b = ba - 112
	m.G0 = b
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	D = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52755
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aB = k + 6718
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto B
	}
	aC = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto D
	}
	aD = k + 27538
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, k+124398, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aK = m.G1
	Fn3445(m, aK+52742, 1081, aK+4445)
	a = m.M
	o = 0
c:
	m.G0 = b + 112
	return o
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		o = e
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		o = e
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = e
	goto c
r:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	e = a0
	goto a
l:
	aV = m.G1
	Fn3445(m, aV+52742, 1081, aV+4445)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		e = 0
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	aY = 0
	if aX != 0 {
		e = aY
		goto a
	}
	aZ = n
	a0 = aY
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aP + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
H:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
I:
	bB = m.G2
	l = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	y = Fn3583(m, bC, bB+1808, bD, d, bE, bF, bG)
	a = m.M
	if y == 0 {
		n = d
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = y
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU == 0 {
		aZ = d
		a0 = y
		goto r
	}
	e = y
	goto a
t:
	bA = *(*int32)(unsafe.Add(a, uint32(u)+152))
	aL = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if aL != 0 {
		d = aL
		goto s
	}
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		n = aM
		goto l
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	n = aO
	goto l
d:
	ax = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[34])))
	if ay < 1 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bu != 56 {
		goto t
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[34]))) = aA
	c = *(*int32)(unsafe.Add(a, uint32(az+972676+aA<<2)+3788))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	bv = m.Env.PyObject_Init(m, c, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto s
m:
	g = 0
	switch l2 + -1 {
	case 0:
		O = g
		P = g
		Q = g
		goto u
	case 1:
		an = g
		ao = g
		goto v
	case 2:
		al = g
		goto w
	case 3:
		goto J
	default:
		goto y
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
n:
	J = 0
	bc = m.G1
	bd = Fn3571(m, l3, l1+l2<<2, b+64, J, b+96, l2, E, bc+52755, J)
	a = m.M
	if bd < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	be = m.G18
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aa {
		goto L
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = aa + 1
L:
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	K = ab
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		L = ac
		goto M
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto N
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		N = af
		goto O
	}
	bi = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ag {
		goto P
	}
	bj = m.G17
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag + 1
P:
	ah = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	N = ah
O:
	if l2 != 0 {
		h = L
		i = K
		j = N
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bk != 0 {
		h = L
		i = K
		j = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 52755
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, p+124398, b+32)
	a = m.M
	goto e
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto n
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto p
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto q
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if P != 0 {
		S = P
		goto V
	}
	bo = m.G18
	ar = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ar {
		goto W
	}
	bp = m.G18
	*(*int32)(unsafe.Add(a, uint32(bp))) = ar + 1
W:
	as = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	S = as
V:
	if O != 0 {
		T = O
		goto X
	}
	bq = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < at {
		goto Y
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = at + 1
Y:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	T = au
X:
	if Q != 0 {
		h = T
		i = S
		j = Q
		goto d
	}
	bs = m.G17
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < av {
		goto Z
	}
	bt = m.G17
	*(*int32)(unsafe.Add(a, uint32(bt))) = av + 1
Z:
	aw = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	h = T
	i = S
	j = aw
	goto d
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	O = ao
	P = t
	Q = an
	goto u
w:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	an = al
	ao = s
	goto v
J:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	al = r
	goto w
z:
	aB = k + 7192
	goto A
B:
	aC = 1
	goto C
D:
	aD = k + 124857
	goto E
}
func Fn3727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, P, aW, A, B, Q, C, aX, aY, R, aZ, S, a0, T, D int32
	var a1, s, a2, a3, a4, t, U, V, E, W, a5, X, a6, Y, F, i int32
	var G, Z, aa, a7, j, ab, a8, a9, c, ac, ad, ae, af, ba, ag, bb int32
	var ah, bc, u, bd, be, bf, v, ai, aj, ak, bg, g, w, al, am, bh int32
	var H, bi, o, an, ao, bj, bk, bl, ap, d, bm, aq, bn, ar, bo, bp int32
	var e, I, as, bq, br, J, K, at, au, av, aw, p, ax, n, ay, az int32
	var f, aA, aB, aC, aD, bs, aE, bt, aF, bu, bv, q, x, aG, aH, aI int32
	var L, aJ, N, O, aK, aL, aM, aN, aO, k, l, aP, aQ, h, y, aR int32
	var aS, z, aT, aU, r int32
	var bw int64
	_, _ = a4, bf
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bw = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto g
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 41845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 124857
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+124398, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ak = m.G1
	Fn3445(m, ak+41832, 1140, ak+4445)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		r = h
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		r = h
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = h
	goto e
c:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		h = l
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto b
a:
	aO = m.G1
	Fn3445(m, aO+41832, 1145, aO+4445)
	a = m.M
	k = g
	l = 0
	goto c
z:
	if 1073741823 < x {
		goto a
	}
	aN = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	if 1073741823 < O {
		goto o
	}
	aK = O + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	aL = m.G1
	Fn3445(m, aL+41832, aJ, aL+4445)
	a = m.M
	aM = 0
	if L != 0 {
		k = L
		l = aM
		goto c
	}
	h = aM
	goto b
A:
	L = 0
	aJ = 1144
	N = i
	O = aa
	goto n
f:
	aI = m.G1
	Fn3445(m, aI+41832, 1144, aI+4445)
	a = m.M
	h = 0
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto B
	}
	if 1073741823 < w {
		goto q
	}
	al = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	am = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[45])))
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[46])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if o == 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		d = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	d = o
r:
	bm = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[47])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ar == 0 {
		goto D
	}
	bo = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, aq)
	a = m.M
	e = bo
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto F
	}
	L = g
	aJ = 1145
	N = d
	O = I
	goto n
G:
	bg = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = bg
	goto p
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		aa = G
		goto H
	}
	Z = G + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	aa = Z
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	a7 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[42])))
	if j == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
I:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[43])))
	c = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if c == 0 {
		goto f
	}
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[44])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto G
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = bc
	goto p
l:
	if l2 != 1 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	a5 = m.G18
	X = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < X {
		goto K
	}
	a6 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a6))) = X + 1
K:
	Y = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	F = Y
	goto j
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
m:
	C = 0
	aX = m.G1
	aY = Fn3571(m, l3, l1+l2<<2, b+56, C, b+72, l2, A, aX+41845, C)
	a = m.M
	if aY < C {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		D = R
		goto L
	}
	aZ = m.G18
	S = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < S {
		goto M
	}
	a0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a0))) = S + 1
M:
	T = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	D = T
L:
	if l2 != 0 {
		F = D
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1 != 0 {
		F = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 41845
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 124857
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+124398, b+32)
	a = m.M
	goto g
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto m
B:
	if 1073741823 < w {
		goto f
	}
	aH = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
C:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto O
	}
	bj = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ao, bk)
	a = m.M
	if bl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ap = Fn3464(m, H)
	a = m.M
	if ap == 0 {
		goto a
	}
	d = ap
	goto r
D:
	bp = m.Env.PyObject_GetAttr(m, d, aq)
	a = m.M
	e = bp
	goto E
F:
	if 1073741823 < I {
		goto u
	}
	as = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G12
	if bq == br {
		goto P
	}
	p = e
	ax = b + 60
	n = 0
	ay = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	az = 0
	f = Fn3456(m, p, ax, ay, az)
	a = m.M
	if n == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if f == 0 {
		goto a
	}
	bs = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[48])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aF == 0 {
		goto R
	}
	bu = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	q = bu
S:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto z
	}
	if 1073741823 < x {
		k = g
		l = q
		goto c
	}
	aG = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		k = g
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
	l = q
	goto c
P:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
T:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au + 1
U:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	p = J
	ax = b + 56
	n = K
	ay = 2
	goto Q
R:
	bv = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	q = bv
	goto S
}
func Fn3729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, P, aW, A, B, Q, C, aX, aY, R, aZ, S, a0, T, D int32
	var a1, s, a2, a3, a4, t, U, V, E, W, a5, X, a6, Y, F, i int32
	var G, Z, aa, a7, j, ab, a8, a9, c, ac, ad, ae, af, ba, ag, bb int32
	var ah, bc, u, bd, be, bf, v, ai, aj, ak, bg, g, w, al, am, bh int32
	var H, bi, o, an, ao, bj, bk, bl, ap, d, bm, aq, bn, ar, bo, bp int32
	var e, I, as, bq, br, J, K, at, au, av, aw, p, ax, n, ay, az int32
	var f, aA, aB, aC, aD, bs, aE, bt, aF, bu, bv, q, x, aG, aH, aI int32
	var L, aJ, N, O, aK, aL, aM, aN, aO, k, l, aP, aQ, h, y, aR int32
	var aS, z, aT, aU, r int32
	var bw int64
	_, _ = a4, bf
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bw = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto g
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 44832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 124857
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+124398, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ak = m.G1
	Fn3445(m, ak+44819, 1155, ak+4445)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		r = h
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		r = h
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = h
	goto e
c:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		h = l
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto b
a:
	aO = m.G1
	Fn3445(m, aO+44819, 1160, aO+4445)
	a = m.M
	k = g
	l = 0
	goto c
z:
	if 1073741823 < x {
		goto a
	}
	aN = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	if 1073741823 < O {
		goto o
	}
	aK = O + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	aL = m.G1
	Fn3445(m, aL+44819, aJ, aL+4445)
	a = m.M
	aM = 0
	if L != 0 {
		k = L
		l = aM
		goto c
	}
	h = aM
	goto b
A:
	L = 0
	aJ = 1159
	N = i
	O = aa
	goto n
f:
	aI = m.G1
	Fn3445(m, aI+44819, 1159, aI+4445)
	a = m.M
	h = 0
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto B
	}
	if 1073741823 < w {
		goto q
	}
	al = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	am = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[45])))
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[50])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if o == 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		d = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	d = o
r:
	bm = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[51])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ar == 0 {
		goto D
	}
	bo = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, aq)
	a = m.M
	e = bo
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto F
	}
	L = g
	aJ = 1160
	N = d
	O = I
	goto n
G:
	bg = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = bg
	goto p
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		aa = G
		goto H
	}
	Z = G + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	aa = Z
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	a7 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[42])))
	if j == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
I:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[43])))
	c = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if c == 0 {
		goto f
	}
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[49])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto G
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = bc
	goto p
l:
	if l2 != 1 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	a5 = m.G18
	X = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < X {
		goto K
	}
	a6 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a6))) = X + 1
K:
	Y = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	F = Y
	goto j
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
m:
	C = 0
	aX = m.G1
	aY = Fn3571(m, l3, l1+l2<<2, b+56, C, b+72, l2, A, aX+44832, C)
	a = m.M
	if aY < C {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		D = R
		goto L
	}
	aZ = m.G18
	S = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < S {
		goto M
	}
	a0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a0))) = S + 1
M:
	T = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	D = T
L:
	if l2 != 0 {
		F = D
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1 != 0 {
		F = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 44832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 124857
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+124398, b+32)
	a = m.M
	goto g
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto m
B:
	if 1073741823 < w {
		goto f
	}
	aH = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
C:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto O
	}
	bj = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ao, bk)
	a = m.M
	if bl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ap = Fn3464(m, H)
	a = m.M
	if ap == 0 {
		goto a
	}
	d = ap
	goto r
D:
	bp = m.Env.PyObject_GetAttr(m, d, aq)
	a = m.M
	e = bp
	goto E
F:
	if 1073741823 < I {
		goto u
	}
	as = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G12
	if bq == br {
		goto P
	}
	p = e
	ax = b + 60
	n = 0
	ay = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	az = 0
	f = Fn3456(m, p, ax, ay, az)
	a = m.M
	if n == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if f == 0 {
		goto a
	}
	bs = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[52])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aF == 0 {
		goto R
	}
	bu = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	q = bu
S:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto z
	}
	if 1073741823 < x {
		k = g
		l = q
		goto c
	}
	aG = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		k = g
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
	l = q
	goto c
P:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
T:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au + 1
U:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	p = J
	ax = b + 56
	n = K
	ay = 2
	goto Q
R:
	bv = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	q = bv
	goto S
}
func Fn3751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, S, aS, t, T, F, U, G, V, H, aT, aU, I, W, J int32
	var X, u, aV, aW, aX, K, aY, aZ, Y, L, N, Z, a0, aa, ab, O int32
	var i, j, a1, a2, a3, a4, ac, P, c, ad, a5, ae, a6, af, a7, a8 int32
	var d, v, a9, ba, bb, bc, ag, ah, bd, w, be, bf, bg, ai, l, bh int32
	var bi, n, Q, aj, ak, x, bj, bk, o, al, am, k, an, ao, bl, bm int32
	var bn, ap, aq, bo, bp, ar, as, at, au, y, av, bq, br, aw, ax, ay int32
	var e, f, z, az, aA, aB, R, aC, aD, p, q, aE, aF, g, h, aG int32
	var aH, A, aI, aJ, B, aK, aL, r, C, bs, bt, bu, D, aM, aN, E int32
	var aO, aP, aQ, s int32
	var bv int64
	_, _ = aX, bu
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	T = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 45665
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124398, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	aQ = m.G1
	Fn3445(m, aQ+45652, 1395, aQ+4445)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 45665
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27538
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, C+124398, b+32)
	a = m.M
	goto c
z:
	r = i + 2
	goto b
A:
	r = i + 3
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	a5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[55])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if af == ad {
		goto B
	}
	a7 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = a7
C:
	v = 0
	if d != 0 {
		goto D
	}
	e = v
	f = 1399
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aB = m.G1
	Fn3445(m, aB+45652, f, aB+4445)
	a = m.M
	R = 0
	if d == R {
		g = R
		h = e
		goto i
	}
	p = R
	q = e
n:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		g = p
		h = q
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		g = p
		h = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = p
	h = q
i:
	if h == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		s = g
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		s = g
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = g
	goto e
o:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto E
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a0 == 0 {
		r = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto F
	}
	O = aa
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = O
	j = b + 56 + O<<2
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		r = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto H
	}
	r = i + 1
	goto b
w:
	K = 0
	aY = m.G1
	aZ = Fn3571(m, l3, T, b+64, K, b+56, l2, t, aY+45665, K)
	a = m.M
	if aZ < K {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aT = m.G1
	aU = Fn3571(m, l3, T, b+64, H, b+56, l2, t, aT+45665, H)
	a = m.M
	if aU < H {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto m
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto A
	}
	ac = i + 4
	if ac != 2 {
		i = ac
		j = j + 16
		goto G
	}
	goto f
B:
	a8 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a8
	goto C
p:
	aC = m.G1
	Fn3445(m, aC+45652, 1401, aC+4445)
	a = m.M
	aD = 0
	p = aD
	q = aD
	goto n
D:
	a9 = m.G18
	if d == a9 {
		goto q
	}
	ba = m.G17
	if d == ba {
		goto q
	}
	bb = m.G5
	if d != bb {
		goto M
	}
q:
	bc = m.G18
	ah = base.B2i32(d == bc)
N:
	if ah != 0 {
		goto O
	}
	bd = m.G1
	w = m.Env.PyObject_Repr(m, c)
	a = m.M
	if w != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto p
M:
	ag = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ag {
		ah = ag
		goto N
	}
	e = 0
	f = 1400
	goto a
O:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[56])))
	bn = m.Env.PyObject_HasAttrWithError(m, P, bm)
	a = m.M
	switch bn + 1 {
	case 0:
		e = v
		f = 1402
		goto a
	case 1:
		goto Q
	default:
	}
	ap = m.Env.PyNumber_TrueDivide(m, P, d)
	a = m.M
	if ap != 0 {
		y = ap
		goto r
	}
	e = v
	f = 1403
	goto a
P:
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[57])))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bg = m.G27
	if bf != bg {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
S:
	l = 1401
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[58])))
	n = Fn3655(m, b+76, bi)
	a = m.M
	if n == 0 {
		e = v
		f = l
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bj = m.G9
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	o = Fn3456(m, bk, b+68, -2147483647, x)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if o == 0 {
		e = x
		f = l
		goto a
	}
	k = 0
	Fn3493(m, o, k, k, k)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		e = k
		f = l
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		e = k
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = k
	f = l
	goto a
R:
	ai = Fn3595(m, w, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	if ai == 0 {
		goto p
	}
	goto S
r:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if aw == 0 {
		goto U
	}
	p = aw
	q = y
	goto n
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ar = 0
	as = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483645), ar)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if as != 0 {
		y = as
		goto r
	}
	e = ar
	f = 1405
	goto a
U:
	e = y
	f = 1406
	goto a
}
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aO, b, aP, C, D, J, E, aQ, aR, i, v, aS, aT, aU, w int32
	var K, d, L, N, aV, aW, f, O, P, x, aX, aY, aZ, Q, R, a0 int32
	var a1, a2, a3, S, T, U, V, F, a4, a5, y, a6, a7, q, G, W int32
	var X, Y, a8, a9, n, ba, bb, c, r, Z, aa, ab, bc, bd, ac, ad int32
	var ae, e, be, bf, o, j, af, ag, ah, ai, bg, bh, aj, bi, H, bj int32
	var ak, al, k, s, t, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, g, l, az, aA, aB, aC, aD, z, aE, aF, A, aG, aH, aI int32
	var aJ, p, aK, h, B, aL, aM, aN, u int32
	var bk int64
	_, _ = aU, aZ
	I = 0
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aP = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == I {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 52969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 124857
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, x+124398, b)
	a = m.M
a:
	aN = m.G1
	Fn3445(m, aN+52956, 1465, aN+4445)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		u = h
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		u = h
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		u = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = h
	goto f
b:
	aK = m.G1
	Fn3445(m, aK+52956, p, aK+4445)
	a = m.M
	h = 0
	goto c
z:
	a0 = m.G18
	if f == a0 {
		goto l
	}
	a1 = m.G17
	if f == a1 {
		goto l
	}
	a2 = m.G5
	if f != a2 {
		goto A
	}
l:
	a3 = m.G18
	T = base.B2i32(f == a3)
B:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if T != 0 {
		goto C
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	y = 1468
	a6 = m.G9
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	q = Fn3456(m, a7, b+68, -2147483647, F)
	a = m.M
	if q == F {
		p = y
		goto b
	}
	G = 0
	Fn3493(m, q, G, G, G)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		p = y
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		p = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	p = y
	goto b
D:
	if i == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
g:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
E:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if f != 0 {
		goto z
	}
	p = 1467
	goto b
j:
	if l2 != 1 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	d = w
	goto g
k:
	E = 0
	aQ = m.G1
	aR = Fn3571(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, aQ+52969, E)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR < E {
		goto D
	}
	if l2 != 0 {
		d = i
		goto g
	}
	if i != 0 {
		d = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 52969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 124857
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+124398, b+32)
	a = m.M
	goto a
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto k
o:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	aJ = m.G1
	Fn3445(m, aJ+52956, aG, aJ+4445)
	a = m.M
	h = 0
	goto c
A:
	S = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= S {
		T = S
		goto B
	}
	A = f
	aG = 1467
	goto o
C:
	Y = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[63])))
	n = Fn3440(m, a9, b+64, 1)
	a = m.M
	if n == 0 {
		p = 1469
		goto b
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[62])))
	c = Fn3442(m, n, bb)
	a = m.M
	if c == 0 {
		A = n
		aG = 1469
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
H:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G27
	if bc != bd {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
	e = d
r:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G12
	if be != bf {
		goto J
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
L:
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
	bg = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bh = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[64])))
	if aj == 0 {
		goto M
	}
	al = b + 64
	k = aj
	s = o
	t = j
	am = 2
N:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
O:
	ao = m.Env.PyObject_Vectorcall(m, s, al, am, k)
	a = m.M
	if t == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if ao == 0 {
		goto d
	}
	z = ao
P:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		h = z
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		h = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = z
	goto c
d:
	aD = m.G1
	Fn3445(m, aD+52956, 1470, aD+4445)
	a = m.M
	z = 0
	goto P
e:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if g == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
I:
	ad = 0
	ae = m.Env.PyObject_Str(m, d)
	a = m.M
	if ae == ad {
		g = ad
		l = c
		goto e
	}
	e = ae
	goto r
Q:
	g = e
	l = c
	goto e
M:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if ax <= 1073741823 {
		goto R
	}
	g = e
	l = o
	goto e
J:
	bi = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[64])))
	if ak == H {
		goto Q
	}
	al = b + 68
	k = ak
	s = c
	t = H
	am = -2147483647
	goto N
R:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		g = e
		l = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = e
	l = o
	goto e
}
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, ba, N, O, i, r, y, P, Q, z, bb, bc, R, S, T int32
	var A, B, C, U, V, D, W, E, bd, X, Y, be, bf, F, Z, G int32
	var aa, ab, bg, bh, l, ac, ad, ae, af, ag, ah, ai, aj, s, ak, t int32
	var bi, bj, bk, j, al, bl, H, bm, n, am, an, bn, bo, bp, ao, c int32
	var bq, ap, br, aq, bs, bt, e, I, bu, u, bv, bw, bx, ar, f, as int32
	var at, au, by, bz, bA, av, o, aw, ax, bB, bC, J, K, ay, az, aA int32
	var aB, p, k, aC, aD, aE, q, aF, aG, aH, aI, aJ, aK, aL, L, aM int32
	var aN, aO, g, h, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, d, aZ int32
	var v, a0, a1, a2, a3, w, bD, bE, bF, x, a4, a5, a6, a7, a8 int32
	var bG int64
	_, _ = bk, bF
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ba = m.G1
	N = 1
	if N < l2 {
		goto v
	}
	O = N
w:
	i = m.Env.PyTuple_FromArray(m, l1+4, O+-1)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto j
	}
	if l2 == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
x:
	Q = 1
	if l2 < Q {
		goto z
	}
	z = Q
A:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&4 == 0 {
		goto B
	}
	R = 2
	S = l1 + l2<<(uint(R)%32)
	T = z << (uint(R) % 32)
	A = b + 64 + T
	B = 0
C:
	C = B << 2
	U = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V == 0 {
		goto D
	}
	D = A + 4
	W = V
	E = b + 52 + T
E:
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if bd == U {
		goto F
	}
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if Y != 0 {
		D = D + X
		W = Y
		E = E + X
		goto E
	}
D:
	be = m.G1
	bf = Fn3572(m, U, b+64, A, b+56, be+86903)
	a = m.M
	switch bf + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto G
	}
k:
	ab = B + 1
	if ab != r {
		B = ab
		goto C
	}
H:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < l2 {
		j = l
		goto d
	}
	ac = (1 - l2) & 7
	if ac == 0 {
		ah = l2
		goto I
	}
	ad = l2
	ae = ac
J:
	if l == 0 {
		goto l
	}
	af = ad + 1
	ag = ae + -1
	if ag != 0 {
		ad = af
		ae = ag
		goto J
	}
	ah = af
I:
	if uint32(l2+6) < 7 {
		j = l
		goto d
	}
	ai = ah + -1
K:
	if l == 0 {
		goto l
	}
	aj = ai + 8
	if aj != 0 {
		ai = aj
		goto K
	}
	j = l
d:
	al = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[45])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[67])))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bl, H, bm)
	a = m.M
	if n == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		c = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	c = n
m:
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[68])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aq == 0 {
		goto M
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, j, ap)
	a = m.M
	e = bs
N:
	I = 0
	if e != 0 {
		goto O
	}
	g = 0
	h = I
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aT = 1496
	if h == 0 {
		d = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		d = aT
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	aW = 1496
	if aV != 0 {
		d = aW
		goto a
	}
	aX = aW
	aY = h
P:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aX
a:
	aZ = m.G1
	Fn3445(m, aZ+86769, d, aZ+4445)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	m.G0 = b + 80
	return 0
v:
	O = l2
	goto w
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a8 = m.G1
	Fn3445(m, a8+86769, 1494, a8+4445)
	a = m.M
	goto h
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 124857
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, w+124398, b+32)
	a = m.M
	goto c
j:
	if l2 < 1 {
		goto Q
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	j = s
	goto d
z:
	z = l2
	goto A
B:
	bg = m.G1
	bh = Fn3574(m, l3, b+64, b+52, z, r, bg+86903, 1)
	a = m.M
	if bh < 0 {
		goto c
	}
	goto H
G:
	G = *(*int32)(unsafe.Add(a, uint32(S+C)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
F:
	F = *(*int32)(unsafe.Add(a, uint32(S+C)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 124857
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, t+124398, b)
	a = m.M
	goto b
L:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto p
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, an, bo)
	a = m.M
	if bp != 0 {
		goto U
	}
	d = 1495
	goto a
p:
	ao = Fn3464(m, H)
	a = m.M
	if ao != 0 {
		c = ao
		goto m
	}
	d = 1495
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	bt = m.Env.PyObject_GetAttr(m, j, ap)
	a = m.M
	e = bt
	goto N
O:
	bu = m.G1
	u = m.Env.PyObject_Repr(m, e)
	a = m.M
	if u == 0 {
		g = e
		h = I
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[57])))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = m.G27
	if bw == bx {
		f = u
		goto V
	}
	ar = Fn3595(m, u, bv)
	a = m.M
	if ar == 0 {
		g = e
		h = I
		goto e
	}
	f = ar
V:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	au = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = Fn3662(m, b+64, 3, bA+34, av<<25>>31+int32(uint32(av)>>2)&7)
	a = m.M
	if o == 0 {
		g = 0
		h = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G12
	if bB == bC {
		goto W
	}
	p = c
	k = 0
	aC = b + 60
	aD = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aE = 0
	q = Fn3456(m, p, aC, aD, aE)
	a = m.M
	if k == aE {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	aL = 1495
	if q == 0 {
		d = aL
		goto a
	}
	L = 0
	Fn3493(m, q, L, L, L)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		d = aL
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	aO = 1495
	if aN != 0 {
		d = aO
		goto a
	}
	aX = aO
	aY = q
	goto P
W:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	p = J
	k = K
	aC = b + 56
	aD = 2
	goto X
}
func Fn3761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, ba, N, O, i, r, y, P, Q, z, bb, bc, R, S, T int32
	var A, B, C, U, V, D, W, E, bd, X, Y, be, bf, F, Z, G int32
	var aa, ab, bg, bh, l, ac, ad, ae, af, ag, ah, ai, aj, s, ak, t int32
	var bi, bj, bk, j, al, bl, H, bm, n, am, an, bn, bo, bp, ao, c int32
	var bq, ap, br, aq, bs, bt, e, I, bu, u, bv, bw, bx, ar, f, as int32
	var at, au, by, bz, bA, av, o, aw, ax, bB, bC, J, K, ay, az, aA int32
	var aB, p, k, aC, aD, aE, q, aF, aG, aH, aI, aJ, aK, aL, L, aM int32
	var aN, aO, g, h, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, d, aZ int32
	var v, a0, a1, a2, a3, w, bD, bE, bF, x, a4, a5, a6, a7, a8 int32
	var bG int64
	_, _ = bk, bF
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ba = m.G1
	N = 1
	if N < l2 {
		goto v
	}
	O = N
w:
	i = m.Env.PyTuple_FromArray(m, l1+4, O+-1)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto j
	}
	if l2 == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
x:
	Q = 1
	if l2 < Q {
		goto z
	}
	z = Q
A:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&4 == 0 {
		goto B
	}
	R = 2
	S = l1 + l2<<(uint(R)%32)
	T = z << (uint(R) % 32)
	A = b + 64 + T
	B = 0
C:
	C = B << 2
	U = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V == 0 {
		goto D
	}
	D = A + 4
	W = V
	E = b + 52 + T
E:
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if bd == U {
		goto F
	}
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if Y != 0 {
		D = D + X
		W = Y
		E = E + X
		goto E
	}
D:
	be = m.G1
	bf = Fn3572(m, U, b+64, A, b+56, be+86903)
	a = m.M
	switch bf + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto G
	}
k:
	ab = B + 1
	if ab != r {
		B = ab
		goto C
	}
H:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < l2 {
		j = l
		goto d
	}
	ac = (1 - l2) & 7
	if ac == 0 {
		ah = l2
		goto I
	}
	ad = l2
	ae = ac
J:
	if l == 0 {
		goto l
	}
	af = ad + 1
	ag = ae + -1
	if ag != 0 {
		ad = af
		ae = ag
		goto J
	}
	ah = af
I:
	if uint32(l2+6) < 7 {
		j = l
		goto d
	}
	ai = ah + -1
K:
	if l == 0 {
		goto l
	}
	aj = ai + 8
	if aj != 0 {
		ai = aj
		goto K
	}
	j = l
d:
	al = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[45])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[67])))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bl, H, bm)
	a = m.M
	if n == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		c = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	c = n
m:
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[68])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aq == 0 {
		goto M
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, j, ap)
	a = m.M
	e = bs
N:
	I = 0
	if e != 0 {
		goto O
	}
	g = 0
	h = I
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aT = 1508
	if h == 0 {
		d = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		d = aT
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	aW = 1508
	if aV != 0 {
		d = aW
		goto a
	}
	aX = aW
	aY = h
P:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aX
a:
	aZ = m.G1
	Fn3445(m, aZ+86795, d, aZ+4445)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	m.G0 = b + 80
	return 0
v:
	O = l2
	goto w
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a8 = m.G1
	Fn3445(m, a8+86795, 1506, a8+4445)
	a = m.M
	goto h
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 124857
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, w+124398, b+32)
	a = m.M
	goto c
j:
	if l2 < 1 {
		goto Q
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	j = s
	goto d
z:
	z = l2
	goto A
B:
	bg = m.G1
	bh = Fn3574(m, l3, b+64, b+52, z, r, bg+86903, 1)
	a = m.M
	if bh < 0 {
		goto c
	}
	goto H
G:
	G = *(*int32)(unsafe.Add(a, uint32(S+C)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
F:
	F = *(*int32)(unsafe.Add(a, uint32(S+C)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 124857
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, t+124398, b)
	a = m.M
	goto b
L:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto p
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, an, bo)
	a = m.M
	if bp != 0 {
		goto U
	}
	d = 1507
	goto a
p:
	ao = Fn3464(m, H)
	a = m.M
	if ao != 0 {
		c = ao
		goto m
	}
	d = 1507
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	bt = m.Env.PyObject_GetAttr(m, j, ap)
	a = m.M
	e = bt
	goto N
O:
	bu = m.G1
	u = m.Env.PyObject_Repr(m, e)
	a = m.M
	if u == 0 {
		g = e
		h = I
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[57])))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = m.G27
	if bw == bx {
		f = u
		goto V
	}
	ar = Fn3595(m, u, bv)
	a = m.M
	if ar == 0 {
		g = e
		h = I
		goto e
	}
	f = ar
V:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	au = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = Fn3662(m, b+64, 3, bA+34, av<<25>>31+int32(uint32(av)>>2)&7)
	a = m.M
	if o == 0 {
		g = 0
		h = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G12
	if bB == bC {
		goto W
	}
	p = c
	k = 0
	aC = b + 60
	aD = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aE = 0
	q = Fn3456(m, p, aC, aD, aE)
	a = m.M
	if k == aE {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	aL = 1507
	if q == 0 {
		d = aL
		goto a
	}
	L = 0
	Fn3493(m, q, L, L, L)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		d = aL
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	aO = 1507
	if aN != 0 {
		d = aO
		goto a
	}
	aX = aO
	aY = q
	goto P
W:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	p = J
	k = K
	aC = b + 56
	aD = 2
	goto X
}
func Fn4073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, D, bb, E, F, V, G, W, H, X, I, Y, J, bc, bd int32
	var Z, be, aa, bf, ab, K, ac, bg, ad, bh, ae, L, af, bi, ag, bj int32
	var ah, N, bk, p, bl, bm, bn, q, ai, aj, f, r, ak, al, s, am int32
	var an, ao, t, ap, O, P, Q, R, aq, bo, ar, bp, as, S, bq, at int32
	var br, au, T, bs, av, bt, aw, g, h, i, ax, u, U, ay, bu, az int32
	var aA, c, bv, j, bw, aB, aC, aD, bx, by, bz, v, aE, aF, w, aG int32
	var aH, x, aI, aJ, aK, bA, aL, aM, aN, aO, d, aP, aQ, aR, aS, bB int32
	var l, bC, bD, bE, bF, bG, y, aT, aU, n, aV, aW, aX, aY, aZ, a0 int32
	var e, z, a1, a2, A, a3, a4, B, a5, a6, C, a7, a8, o int32
	var a9, bH, bI, k int64
	_, _, _, _ = bn, bv, bw, bz
	ba = m.G0
	b = ba - 112
	m.G0 = b
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	D = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 52755
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aB = j + 6718
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto B
	}
	aC = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto D
	}
	aD = j + 27538
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, j+124398, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aK = m.G1
	Fn3922(m, aK+52709, 343, aK+2454)
	a = m.M
	o = 0
c:
	m.G0 = b + 112
	return o
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		o = e
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		o = e
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = e
	goto c
r:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	e = a0
	goto a
l:
	aV = m.G1
	Fn3922(m, aV+52709, 343, aV+2454)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		e = 0
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	aY = 0
	if aX != 0 {
		e = aY
		goto a
	}
	aZ = n
	a0 = aY
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = U
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aP + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
H:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
I:
	bB = m.G2
	l = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	y = Fn4028(m, bC, bB+2076, bD, d, bE, bF, bG)
	a = m.M
	if y == 0 {
		n = d
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = y
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU == 0 {
		aZ = d
		a0 = y
		goto r
	}
	e = y
	goto a
t:
	bA = *(*int32)(unsafe.Add(a, uint32(u)+152))
	aL = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if aL != 0 {
		d = aL
		goto s
	}
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		n = aM
		goto l
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	n = aO
	goto l
d:
	ax = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[74])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[75])))
	if ay < 1 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bu != 52 {
		goto t
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[75]))) = aA
	c = *(*int32)(unsafe.Add(a, uint32(az+977460+aA<<2)+1540))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	bv = m.Env.PyObject_Init(m, c, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto s
m:
	f = 0
	switch l2 + -1 {
	case 0:
		O = f
		P = f
		Q = f
		goto u
	case 1:
		an = f
		ao = f
		goto v
	case 2:
		al = f
		goto w
	case 3:
		goto J
	default:
		goto y
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
n:
	J = 0
	bc = m.G1
	bd = Fn4005(m, l3, l1+l2<<2, b+64, J, b+96, l2, E, bc+52755, J)
	a = m.M
	if bd < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	be = m.G18
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aa {
		goto L
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = aa + 1
L:
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	K = ab
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		L = ac
		goto M
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto N
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		N = af
		goto O
	}
	bi = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ag {
		goto P
	}
	bj = m.G17
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag + 1
P:
	ah = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	N = ah
O:
	if l2 != 0 {
		g = L
		h = K
		i = N
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bk != 0 {
		g = L
		h = K
		i = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 52755
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, p+124398, b+32)
	a = m.M
	goto e
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto n
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto p
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto q
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if P != 0 {
		S = P
		goto V
	}
	bo = m.G18
	ar = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ar {
		goto W
	}
	bp = m.G18
	*(*int32)(unsafe.Add(a, uint32(bp))) = ar + 1
W:
	as = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	S = as
V:
	if O != 0 {
		T = O
		goto X
	}
	bq = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < at {
		goto Y
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = at + 1
Y:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	T = au
X:
	if Q != 0 {
		g = T
		h = S
		i = Q
		goto d
	}
	bs = m.G17
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < av {
		goto Z
	}
	bt = m.G17
	*(*int32)(unsafe.Add(a, uint32(bt))) = av + 1
Z:
	aw = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	g = T
	h = S
	i = aw
	goto d
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	O = ao
	P = t
	Q = an
	goto u
w:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	an = al
	ao = s
	goto v
J:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	al = r
	goto w
z:
	aB = j + 7192
	goto A
B:
	aC = 1
	goto C
D:
	aD = j + 124857
	goto E
}
func Fn4314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, J, aP, s, K, z, L, A, N, aQ, aR, B, O, C, P int32
	var t, aS, aT, aU, aV, aW, Q, D, E, R, aX, S, T, F, l, n int32
	var aY, aZ, a0, a1, U, a2, c, e, a3, V, a4, W, a5, f, X, a6 int32
	var a7, Y, Z, aa, ab, ac, ad, a8, a9, ba, G, ae, H, bb, af, bc int32
	var g, ag, bd, be, ah, ai, aj, ak, al, bf, u, bg, bh, am, bi, h int32
	var an, bj, bk, ao, ap, aq, ar, as, at, o, p, au, av, bl, bm, aw int32
	var ax, ay, az, aA, aB, aC, d, aD, I, aE, i, j, aF, aG, k, v int32
	var aH, aI, q, w, bn, bo, bp, x, aJ, aK, y, aL, aM, aN, r int32
	var bq int64
	_, _ = aU, bp
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	bq = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto k
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 61625
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+124398, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aN = m.G1
	Fn4106(m, aN+61609, 1255, aN+3479)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 61625
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, w+124398, b+32)
	a = m.M
	goto c
x:
	q = l + 2
	goto b
y:
	q = l + 3
	goto b
f:
	a2 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if e != a3 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	a4 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	W = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	f = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[84])))
	if f == 0 {
		ad = c
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
C:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[85])))
	Y = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483645), f)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Y != 0 {
		i = Y
		j = c
		goto g
	}
	ad = 0
B:
	o = 1257
	p = ad
D:
	if p == 0 {
		d = o
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		d = o
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av == 0 {
		aB = o
		aC = p
		goto n
	}
	d = o
a:
	aD = m.G1
	Fn4106(m, aD+61609, d, aD+3479)
	a = m.M
	I = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == I {
		k = I
		goto i
	}
	i = I
	j = aE
g:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		k = i
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		k = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		r = k
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		r = k
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		r = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = k
	goto e
o:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto E
	}
	D = l2
	E = b + 56 + l2<<2
	R = Q
F:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if aX == 0 {
		q = D
		goto b
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto F
	}
	F = S
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = F
	n = b + 56 + F<<2
G:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if aY == 0 {
		q = l
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aZ != 0 {
		goto H
	}
	q = l + 1
	goto b
u:
	aV = m.G1
	aW = Fn4198(m, l3, K, b+64, b+56, l2, s, aV+61625)
	a = m.M
	if aW < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aQ = m.G1
	aR = Fn4198(m, l3, K, b+64, b+56, l2, s, aQ+61625)
	a = m.M
	if aR < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a0 == 0 {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a1 == 0 {
		goto y
	}
	U = l + 4
	if U != 2 {
		l = U
		n = n + 16
		goto G
	}
	goto f
n:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = aB
	goto a
M:
	if H <= 1073741823 {
		goto N
	}
	d = 1259
	goto a
O:
	if 1073741823 < u {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if aw != 0 {
		i = aw
		j = c
		goto g
	}
	d = 1262
	goto a
z:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[87])))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if e != ba {
		goto Q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		H = G
		goto R
	}
	ae = G + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	H = ae
R:
	bb = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	af = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	g = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[84])))
	if g == 0 {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
S:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[85])))
	ah = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483645), g)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if ah != 0 {
		i = ah
		j = c
		goto g
	}
	d = 1259
	goto a
Q:
	bf = m.G52
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if e != bg {
		goto O
	}
	if 1073741823 < u {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
T:
	bh = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	am = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	h = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[84])))
	if h == 0 {
		at = c
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
V:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[85])))
	ao = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483645), h)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if ao != 0 {
		i = ao
		j = c
		goto g
	}
	at = 0
U:
	o = 1261
	p = at
	goto D
N:
	az = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aA = 1259
	if az != 0 {
		d = aA
		goto a
	}
	aB = aA
	aC = c
	goto n
}
func Fn4400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bc, b, bd, O, P, aa, be, bf, k, E, bg, bh, bi, F, ab int32
	var d, ac, ad, bj, bk, l, ae, af, ag, G, bl, bm, bn, ah, ai, aj int32
	var ak, al, bo, bp, bq, br, bs, am, bt, bu, e, an, ao, bv, bw, ap int32
	var aq, ar, bx, Q, H, as, c, by, bz, q, bA, u, R, at, S, au int32
	var av, aw, ax, v, ay, T, U, V, bB, bC, W, az, aA, bD, aB, aC int32
	var bE, bF, w, aD, I, aE, aF, bG, bH, aG, bI, bJ, x, X, aH, aI int32
	var aJ, bK, aK, bL, aL, bM, bN, n, o, aM, aN, bO, aO, bP, aP, bQ int32
	var bR, p, bS, aQ, aR, aS, aT, aU, aV, aW, aX, aY, J, y, K, L int32
	var aZ, a0, z, A, B, a1, a2, a3, a4, a5, i, f, g, a6, Y, r int32
	var s, t, a7, a8, j, h, N, a9, ba, bb, C, D int32
	var bT int64
	_, _, _ = bi, bn, bs
	Z = 0
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	bd = m.G1
	bT = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	if l3 == Z {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 6689
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 124857
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, G+124398, b+16)
	a = m.M
b:
	bb = m.G1
	Fn4106(m, bb+6671, 1777, bb+3479)
	a = m.M
	C = 0
	D = b
d:
	m.G0 = D + 80
	return C
c:
	N = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if N == 0 {
		C = j
		D = h
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		C = j
		D = h
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		C = j
		D = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	C = j
	D = h
	goto d
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if ak == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al != 0 {
		goto A
	}
z:
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = m.G1
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, bp+65605, b)
	a = m.M
	aX = 1778
	aY = 0
B:
	J = aX
	y = l
	K = 0
	L = aY
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	if L == 0 {
		i = J
		f = b
		g = K
		goto a
	}
	z = J
	A = K
	B = L
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		i = z
		f = b
		g = A
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		i = z
		f = b
		g = A
		goto a
	}
	a3 = z
	a4 = A
	a5 = B
C:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	i = a3
	f = b
	g = a4
a:
	a6 = m.G1
	Fn4106(m, a6+6671, i, a6+3479)
	a = m.M
	Y = 0
	if g == Y {
		j = Y
		h = f
		goto c
	}
	r = Y
	s = f
	t = g
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		j = r
		h = s
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		j = r
		h = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = r
	h = s
	goto c
D:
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
g:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
E:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	l = m.Env.PyObject_VectorcallMethod(m, bk, b+72, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if l != 0 {
		goto y
	}
	ag = m.G1
	Fn4106(m, ag+6671, 1778, ag+3479)
	a = m.M
	j = 0
	h = b
	goto c
j:
	if l2 != 1 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	d = F
	goto g
k:
	be = m.G1
	bf = Fn4198(m, l3, l1+l2<<2, b+72, b+68, l2, O, be+6689)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bf < 0 {
		goto D
	}
	if l2 != 0 {
		d = k
		goto g
	}
	if k != 0 {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 6689
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E + 124857
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, E+124398, b+48)
	a = m.M
	goto b
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto k
A:
	am = 0
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[92])))
	e = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l, bu)
	a = m.M
	if e == 0 {
		aX = 1778
		aY = am
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = m.G26
	if bv != bw {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap <= 1073741823 {
		goto I
	}
	c = e
h:
	by = m.G5
	bz = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[93])))
	if c == by {
		goto q
	}
	bA = m.G5
	if q == bA {
		goto q
	}
	if c == q {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if u != R {
		goto J
	}
	v = int32(uint32(u) >> 3)
K:
	if v == 0 {
		goto e
	}
	if v == 1 {
		goto L
	}
	ay = v<<2 + 8
	T = c + ay
	U = v
	V = q + ay
M:
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bB - bC
	if uint32(U) < 2 {
		w = W
		goto r
	}
	az = -4
	if W == 0 {
		T = T + az
		U = U + -1
		V = V + az
		goto M
	}
	w = W
r:
	if w == 0 {
		goto e
	}
	if u&2 != 0 {
		goto N
	}
	aD = w
O:
	I = aD
i:
	aE = int32(uint32(I) >> 31)
P:
	if aE == 0 {
		goto e
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	aG = 1780
	bI = m.G9
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	x = Fn4115(m, bJ, b+76, -2147483647)
	a = m.M
	if x == aF {
		i = aG
		f = b
		g = c
		goto a
	}
	X = 0
	Fn4154(m, x, X, X, X)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		i = aG
		f = b
		g = c
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	aJ = 1780
	if aI != 0 {
		i = aJ
		f = b
		g = c
		goto a
	}
	a3 = aJ
	a4 = c
	a5 = x
	goto C
s:
	if 1073741823 < Q {
		c = H
		goto h
	}
	as = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		c = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = H
	goto h
H:
	ar = m.Env.PyNumber_Long(m, e)
	a = m.M
	if ar != 0 {
		goto Q
	}
	z = 1778
	A = 0
	B = e
	goto n
I:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	Q = aq
	H = e
	goto s
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bx
	H = ar
	goto s
e:
	bK = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[95])))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aL == 0 {
		goto R
	}
	bM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	n = bM
S:
	if n != 0 {
		goto T
	}
	i = 1781
	f = b
	g = c
	goto a
L:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	w = bE - bF
	goto r
q:
	aA = 0
	bD = m.Env.PyObject_RichCompare(m, c, q, aA)
	a = m.M
	aB = Fn4208(m, bD)
	a = m.M
	if -1 < aB {
		aE = aB
		goto P
	}
	aC = m.G1
	Fn4106(m, aC+6671, 1779, aC+3479)
	a = m.M
	r = aA
	s = b
	t = c
	goto f
J:
	at = 3
	S = u & at
	au = R & at
	if !(uint32(S) <= uint32(au)) {
		I = -1
		goto i
	}
	if !(uint32(au) <= uint32(S)) {
		I = 1
		goto i
	}
	av = 3
	aw = int32(uint32(u) >> (uint(av) % 32))
	ax = (aw - int32(uint32(R)>>(uint(av)%32))) * (1 - S)
	if ax != 0 {
		I = ax
		goto i
	}
	v = aw
	goto K
N:
	aD = 0 - w
	goto O
R:
	bN = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	n = bN
	goto S
T:
	o = Fn4116(m, n, -1, 1)
	a = m.M
	if o == 0 {
		J = 1781
		y = n
		K = c
		L = am
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[96])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aP == 0 {
		goto U
	}
	bQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, d, aO)
	a = m.M
	p = bQ
V:
	if p != 0 {
		goto W
	}
	z = 1781
	A = c
	B = o
	goto n
U:
	bR = m.Env.PyObject_GetAttr(m, d, aO)
	a = m.M
	p = bR
	goto V
W:
	bS = m.Env.PyObject_SetItem(m, p, c, o)
	a = m.M
	if !(0 <= bS) {
		J = 1781
		y = p
		K = c
		L = o
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		r = aU
		s = b
		t = c
		goto f
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	r = aW
	s = b
	t = c
	goto f
}
func Fn5155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aS, b, aT, C, D, K, aU, aV, h, u, aW, aX, aY, v, L int32
	var d, N, aZ, E, a0, o, O, w, a1, a2, a3, P, Q, R, a4, a5 int32
	var a6, S, T, e, a7, a8, x, i, U, V, W, X, a9, ba, Y, bb int32
	var F, bc, Z, j, p, q, aa, ab, ac, l, ad, ae, af, ag, ah, ai int32
	var bd, be, aj, ak, al, am, bf, G, bg, r, an, ao, bh, bi, bj, ap int32
	var aq, ar, y, as, at, au, g, bk, bl, H, I, av, aw, ax, ay, s int32
	var az, n, aA, f, aB, aC, aD, aE, bm, bn, bo, bp, aF, aG, aH, aI int32
	var bq, br, aJ, aK, z, A, aL, aM, aN, aO, c, aP, k, B, aQ, aR int32
	var t int32
	var bs int64
	_, _ = aY, a3
	J = 0
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aT = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == J {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 61008
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 124857
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, w+124398, b)
	a = m.M
b:
	T = m.G1
	Fn5002(m, T+60977, 762, T+1555)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		t = k
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		t = k
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		t = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto c
a:
	aP = m.G1
	Fn5002(m, aP+60977, c, aP+1555)
	a = m.M
	k = 0
	goto d
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = m.G12
	if a7 != a8 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
D:
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
E:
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
	a9 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ba = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[100])))
	if Y == 0 {
		goto F
	}
	j = Y
	p = x
	q = i
	aa = b + 64
	ab = 2
G:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
H:
	l = m.Env.PyObject_Vectorcall(m, p, aa, ab, j)
	a = m.M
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
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if l != 0 {
		goto I
	}
	c = 772
	goto a
J:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto o
	}
	a4 = m.G22
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, R, a5)
	a = m.M
	if a6 != 0 {
		goto K
	}
	c = 772
	goto a
L:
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
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[98])))
	E = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, E, a0)
	a = m.M
	if o == 0 {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
	e = o
	goto e
j:
	if l2 != 1 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	d = v
	goto g
k:
	aU = m.G1
	aV = Fn5104(m, l3, l1+l2<<2, b+64, b+60, l2, C, aU+61008)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV < 0 {
		goto L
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 61008
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 124857
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+124398, b+32)
	a = m.M
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto k
o:
	S = Fn5005(m, E)
	a = m.M
	if S != 0 {
		e = S
		goto e
	}
	c = 772
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
p:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	c = aN
	goto a
q:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		c = z
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		c = z
		goto a
	}
	aN = z
	aO = A
	goto p
r:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
	k = d
	goto d
h:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = m.G12
	if bk == bl {
		goto O
	}
	s = g
	az = b + 68
	n = 0
	aA = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	f = Fn4996(m, s, az, aA)
	a = m.M
	if n == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if f != 0 {
		goto Q
	}
	c = 773
	goto a
t:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if as <= 1073741823 {
		goto R
	}
	c = 772
	goto a
F:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	y = x
	goto t
C:
	bb = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[100])))
	if Z == F {
		y = e
		goto t
	}
	j = Z
	p = e
	q = F
	aa = b + 68
	ab = -2147483647
	goto G
I:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[101])))
	aj = m.Env.PyObject_IsInstance(m, l, be)
	a = m.M
	if aj == -1 {
		z = 771
		A = l
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if aj != 0 {
		goto r
	}
	am = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[98])))
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[102])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bf, G, bg)
	a = m.M
	if r == 0 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		g = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	g = r
	goto h
S:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto w
	}
	bh = m.G22
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ao, bi)
	a = m.M
	if bj != 0 {
		goto T
	}
	c = 773
	goto a
w:
	ap = Fn5005(m, G)
	a = m.M
	if ap != 0 {
		g = ap
		goto h
	}
	c = 773
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
R:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	au = 772
	if at != 0 {
		c = au
		goto a
	}
	aN = au
	aO = y
	goto p
O:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = av + 1
U:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
V:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	s = H
	az = b + 64
	n = I
	aA = 2
	goto P
Q:
	bm = m.G18
	if f == bm {
		goto y
	}
	bn = m.G17
	if f == bn {
		goto y
	}
	bo = m.G5
	if f != bo {
		goto W
	}
y:
	bp = m.G18
	aG = base.B2i32(f == bp)
X:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aG == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[101])))
	aJ = Fn4996(m, br, b+68, -2147483647)
	a = m.M
	if aJ != 0 {
		k = aJ
		goto d
	}
	c = 774
	goto a
W:
	aF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aF {
		aG = aF
		goto X
	}
	z = 773
	A = f
	goto q
}
func Fn5160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, h, f, a7, a8, T, a9, ba, bb, s, U, bc, bd, be, V, W int32
	var E, F, bf, X, Y, b, y, z, G, bg, bh, H, Z, A, aa, ab int32
	var ac, bi, I, bj, t, ad, ae, bk, bl, bm, af, j, bn, bo, J, K int32
	var ag, ah, ai, aj, u, ak, al, p, bp, i, am, an, ao, ap, aq, q int32
	var bq, br, bs, bt, ar, as, at, au, av, aw, ax, ay, az, bu, aA, L int32
	var bv, aB, bw, bx, k, o, aC, by, N, bz, v, aD, aE, bA, bB, bC int32
	var aF, l, bD, aG, bE, aH, bF, bG, r, aI, aJ, aK, aL, aM, aN, bH int32
	var w, aO, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, B, aP, bR, aQ, aR int32
	var O, bS, P, x, aS, aT, bT, Q, aU, bU, bV, aV, C, aW, aX, aY int32
	var c, d, g, e, aZ, a0, a1, a2, a3, a4, n, R, bW, a5, D, S int32
	_, _ = be, bK
	a6 = m.G0
	h = a6 - 32
	m.G0 = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a7 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		S = 0
	}
k:
	m.G0 = h + 32
	return S
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5015(m, l0)
	a = m.M
	S = D
	goto k
b:
	R = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bW == R {
		D = R
		goto d
	}
	a5 = m.G1
	Fn5126(m)
	a = m.M
	Fn5002(m, a5+35791, n, a5+1555)
	a = m.M
	D = R
	goto d
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if c == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if e == 0 {
		n = d
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		n = d
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		n = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = d
	goto b
g:
	z = y
	G = y << 2
C:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg <= z {
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bh+G)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
E:
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	if A == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	ac = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[98])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[103])))
	bj = *(*int32)(unsafe.Add(a, uint32(I)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bi, I, bj)
	a = m.M
	if t == 0 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		j = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ad + 1
	j = t
m:
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bo = m.G12
	if bn == bo {
		goto G
	}
	u = j
	ak = -2147483647
	al = h + 28
	p = 0
H:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = p
	bp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bp
	i = Fn4996(m, u, al, ak)
	a = m.M
	if p == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	aq = 886
	q = 0
	if i != 0 {
		goto I
	}
	c = 0
	d = aq
	g = b
	e = q
	goto a
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	if l2 == F {
		goto J
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = E
	y = bf
	goto g
A:
	a8 = m.G5
	if l2 == a8 {
		goto K
	}
	T = 884
	if l2 == 0 {
		n = T
		goto b
	}
	a9 = m.G1
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.Env.PyErr_SetString(m, bb, a9+36494)
	a = m.M
	n = T
	goto b
K:
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s == 0 {
		U = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = U + 117058
		bc = m.G41
		bd = *(*int32)(unsafe.Add(a, uint32(bc)))
		be = m.Env.PyErr_Format(m, bd, U+9011, h)
		a = m.M
		n = 885
		goto b
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		b = s
		y = V
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
	b = s
	y = V
	goto g
J:
	X = 884
	Y = 0
	if E == Y {
		n = X
		goto b
	}
	c = F
	d = X
	g = E
	e = Y
	goto a
o:
	aY = 0
	c = aY
	d = 886
	g = b
	e = aY
	goto a
p:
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
	if ax == 0 {
		goto e
	}
	bu = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[104])))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aB == 0 {
		goto L
	}
	bw = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, L, aA)
	a = m.M
	k = bw
M:
	o = 890
	if k != 0 {
		goto N
	}
	c = 0
	d = o
	g = b
	e = q
	goto a
D:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		D = au
		goto d
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	D = aw
	goto d
F:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto O
	}
	bk = m.G22
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ae, bl)
	a = m.M
	if bm == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	af = Fn5005(m, I)
	a = m.M
	if af == 0 {
		goto o
	}
	j = af
	goto m
G:
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
P:
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	u = J
	ak = 2
	al = h + 24
	p = K
	goto H
I:
	bq = m.G18
	if i == bq {
		goto t
	}
	br = m.G17
	if i == br {
		goto t
	}
	bs = m.G5
	if i != bs {
		goto R
	}
t:
	bt = m.G18
	ax = base.B2i32(i == bt)
	goto p
R:
	ar = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ar {
		ax = ar
		goto p
	}
	c = i
	d = aq
	g = b
	e = 0
	goto a
e:
	z = z + 1
	G = G + 4
	goto C
L:
	bx = m.Env.PyObject_GetAttr(m, L, aA)
	a = m.M
	k = bx
	goto M
N:
	aC = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[98])))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[105])))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, by, N, bz)
	a = m.M
	if v == 0 {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		l = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	l = v
u:
	bD = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[106])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aH == 0 {
		goto T
	}
	bF = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l, aG)
	a = m.M
	r = bF
U:
	if r != 0 {
		goto V
	}
	c = k
	d = o
	g = b
	e = l
	goto a
S:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto W
	}
	bA = m.G22
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aE, bB)
	a = m.M
	if bC == 0 {
		c = k
		d = o
		g = b
		e = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aF = Fn5005(m, N)
	a = m.M
	if aF == 0 {
		c = k
		d = o
		g = b
		e = q
		goto a
	}
	l = aF
	goto u
T:
	bG = m.Env.PyObject_GetAttr(m, l, aG)
	a = m.M
	r = bG
	goto U
V:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if k == r {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if w != 0 {
		goto X
	}
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aO + 18311
	bI = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aO+62460, h+16)
	a = m.M
	c = 0
	d = o
	g = b
	e = q
	goto a
c:
	bT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[107])))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		aV = Q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[107])))
	aV = bV
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = aV
	goto k
X:
	bL = m.G5
	if w == bL {
		bM = m.G1
		bN = m.G15
		bO = *(*int32)(unsafe.Add(a, uint32(bN)))
		m.Env.PyErr_SetString(m, bO, bM+65442)
		a = m.M
		c = 0
		d = o
		g = b
		e = q
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bP == 0 {
		goto Z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	B = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if aP < 1073741824 {
		goto aa
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bR != B {
		goto e
	}
	goto c
y:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 1073741823 < P {
		goto z
	}
	aT = P + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	if aS == x {
		goto c
	}
	goto e
Z:
	aR = 0
	O = Fn5102(m, w, aR)
	a = m.M
	if O != 0 {
		goto ab
	}
	c = 0
	d = o
	g = b
	e = aR
	goto a
aa:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	P = aQ
	x = B
	goto y
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bS
	x = O
	goto y
z:
	if aS != x {
		goto e
	}
	goto c
	goto c
}
func Fn6018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, R, aU, t, S, B, T, C, U, aV, aW, D, V, E, W int32
	var u, aX, aY, aZ, a0, a1, X, F, G, Y, a2, Z, aa, H, o, p int32
	var a3, a4, a5, a6, ab, I, i, ac, a7, ad, a8, ae, a9, ba, c, af int32
	var ag, ah, bb, bc, j, ai, J, aj, ak, al, am, an, bd, be, bf, bg int32
	var f, g, bh, bi, K, L, ao, ap, aq, ar, h, as, at, k, N, bj int32
	var bk, l, au, q, av, aw, ax, ay, bl, O, az, bm, aA, bn, aB, aC int32
	var aD, aE, bo, aF, bp, aG, bq, aH, br, d, e, aI, bs, v, P, Q int32
	var aJ, n, w, aK, aL, x, aM, aN, r, y, bt, bu, bv, z, aO, aP int32
	var A, aQ, aR, aS, s int32
	var bw int64
	_, _ = aZ, bv
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto k
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 61590
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+124398, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aS = m.G1
	Fn5680(m, aS+61539, 1025, aS+3791)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 61590
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+124398, b+32)
	a = m.M
	goto c
w:
	r = o + 2
	goto b
x:
	r = o + 3
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
y:
	a7 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[110])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ae == 0 {
		goto z
	}
	a9 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, I, ad)
	a = m.M
	c = a9
A:
	af = 1026
	if c == 0 {
		d = i
		e = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
B:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto h
	}
	J = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		ak = J
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj
C:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if j == 0 {
		d = i
		e = af
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	bd = m.G5
	if j != bd {
		goto D
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[112])))
	bg = m.G5
	f = 1028
	g = Fn5661(m, bf)
	a = m.M
	if g == 0 {
		d = bg
		e = f
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G12
	if bh == bi {
		goto E
	}
	h = g
	as = -2147483647
	at = b + 68
	k = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	N = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	l = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	if l == 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
H:
	q = m.Env.PyObject_Vectorcall(m, h, at, as, l)
	a = m.M
	Fn5630(m, k)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bl = m.G5
	if q == 0 {
		d = bl
		e = f
		goto a
	}
	O = 0
	Fn5715(m, q, O, O, O)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	bm = m.G5
	if 1073741823 < az {
		d = bm
		e = f
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	bn = m.G5
	if aA == 0 {
		aH = q
		goto p
	}
	d = bn
	e = f
a:
	aI = m.G1
	Fn5680(m, aI+61539, e, aI+3791)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 0
	P = bs
	Q = d
I:
	if 1073741823 < P {
		n = v
		goto i
	}
	aJ = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ
	if aJ != 0 {
		n = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	n = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = n
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		s = n
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		s = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = n
	goto e
q:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto J
	}
	F = l2
	G = b + 56 + l2<<2
	Y = X
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a2 == 0 {
		r = F
		goto b
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto K
	}
	H = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = H
	p = b + 56 + H<<2
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a3 == 0 {
		r = o
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a4 != 0 {
		goto M
	}
	r = o + 1
	goto b
t:
	a0 = m.G1
	a1 = Fn5882(m, l3, S, b+64, b+56, l2, t, a0+61590)
	a = m.M
	if a1 < 0 {
		goto c
	}
	goto q
k:
	if l2 != 2 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aV = m.G1
	aW = Fn5882(m, l3, S, b+64, b+56, l2, t, aV+61590)
	a = m.M
	if aW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a5 == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a6 == 0 {
		goto x
	}
	ab = o + 4
	if ab != 2 {
		o = ab
		p = p + 16
		goto L
	}
	goto f
z:
	ba = m.Env.PyObject_GetAttr(m, I, ad)
	a = m.M
	c = ba
	goto A
p:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	br = m.G5
	d = br
	e = f
	goto a
G:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bo = m.G5
	if k == 0 {
		d = bo
		e = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	bp = m.G5
	if 1073741823 < aF {
		d = bp
		e = f
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	bq = m.G5
	if aG != 0 {
		d = bq
		e = f
		goto a
	}
	aH = k
	goto p
D:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		n = j
		goto i
	}
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	v = j
	P = aC
	Q = j
	goto I
E:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
R:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
S:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	h = K
	as = 2
	at = b + 64
	k = L
	goto F
}
func Fn6058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aY, b, aZ, x, N, C, O, a0, a1, a2, a3, a4, y, a5, a6 int32
	var a7, D, P, Q, a8, E, a9, r, R, z, ba, bb, bc, S, bd, be int32
	var bf, T, e, bg, U, bh, V, bi, bj, c, W, X, Y, bk, F, bl int32
	var s, Z, aa, bm, bn, bo, ab, f, bp, ac, bq, ad, br, bs, g, ae int32
	var af, ag, bt, bu, G, H, ah, ai, aj, ak, t, al, n, am, bv, h int32
	var an, ao, ap, aq, bw, bx, I, J, ar, as, at, au, i, av, d, aw int32
	var K, by, bz, k, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var o, l, aJ, aK, aL, aM, aN, u, p, q, aO, aP, aQ, aR, j, aS int32
	var v, A, aT, aU, B, aV, aW, aX, w int32
	var bA int64
	_, _ = a7, bc
	L = 0
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aZ = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == L {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 83007
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 124857
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, z+124398, b)
	a = m.M
b:
	aX = m.G1
	Fn5680(m, aX+82956, 1836, aX+3791)
	a = m.M
	w = 0
c:
	m.G0 = b + 80
	return w
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		w = v
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		w = v
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		w = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	w = v
	goto c
a:
	aS = m.G1
	Fn5680(m, aS+82956, j, aS+3791)
	a = m.M
	v = 0
	goto k
e:
	bg = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[119])))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if V == 0 {
		goto C
	}
	bi = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	c = bi
D:
	if c != 0 {
		goto E
	}
	o = 0
	l = e
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aL = 1837
	if o == 0 {
		j = aL
		goto a
	}
	aM = o
	aN = aL
F:
	u = aM
	p = 0
	q = aN
m:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if p == 0 {
		j = q
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		j = q
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		j = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto a
G:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto o
	}
	bd = m.G22
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, S, be)
	a = m.M
	if bf != 0 {
		goto H
	}
	j = 1837
	goto a
f:
	Q = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[117])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[118])))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a8, E, a9)
	a = m.M
	if r == 0 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		e = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	e = r
	goto e
i:
	if l2 != 1 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
z:
	a2 = m.G1
	a3 = Fn5882(m, l3, N, b+64, b+60, l2, x, a2+83007)
	a = m.M
	if a3 < 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a4 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 83007
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 124857
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, y+124398, b+32)
	a = m.M
	goto b
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	a0 = m.G1
	a1 = Fn5882(m, l3, N, b+64, b+60, l2, x, a0+83007)
	a = m.M
	if 0 <= a1 {
		goto f
	}
	goto j
o:
	T = Fn5683(m, E)
	a = m.M
	if T != 0 {
		e = T
		goto e
	}
	j = 1837
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
C:
	bj = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	c = bj
	goto D
p:
	u = c
	p = 0
	q = 1838
	goto m
E:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	Y = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[117])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[118])))
	bl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bk, F, bl)
	a = m.M
	if s == 0 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		f = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Z + 1
	f = s
r:
	bp = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[120])))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ad == 0 {
		goto L
	}
	br = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	g = br
M:
	ae = 1838
	if g == 0 {
		u = c
		p = f
		q = ae
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = m.G12
	if bt == bu {
		goto N
	}
	t = g
	al = b + 68
	n = 0
	am = -2147483647
O:
	bv = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	h = Fn5667(m, t, al, am)
	a = m.M
	if n == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if h == 0 {
		aM = c
		aN = ae
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G12
	if bw == bx {
		goto P
	}
	i = c
	av = b + 64 | 4
	d = 0
	aw = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	K = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	k = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
	if k == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
S:
	ay = m.Env.PyObject_Vectorcall(m, i, av, aw, k)
	a = m.M
	if d == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if ay != 0 {
		v = ay
		goto k
	}
	j = 1837
	goto a
K:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto T
	}
	bm = m.G22
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, aa, bn)
	a = m.M
	if bo == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ab = Fn5683(m, F)
	a = m.M
	if ab == 0 {
		goto p
	}
	f = ab
	goto r
L:
	bs = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	g = bs
	goto M
N:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
U:
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
V:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto x
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	t = G
	al = b + 64
	n = H
	am = 2
	goto O
P:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
W:
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
X:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	i = I
	av = b + 64
	d = J
	aw = 2
	goto Q
R:
	if d == 0 {
		o = i
		l = h
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		o = i
		l = h
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		o = i
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = i
	l = h
	goto d
}
func Fn8353(m *base.Module, l0 int32) {
	a := m.M
	var a1, a2, a3, a4, a5, a6, a7, b, K, L, c, N, O, d, P, Q int32
	var e, R, S, f, T, U, g, V, W, h, X, Y, i, Z, aa, j int32
	var ab, ac, k, ad, ae, l, af, ag, n, ah, ai, o, aj, ak, p, al int32
	var am, q, an, ao, r, ap, aq, s, ar, as, t, at, au, u, av, aw int32
	var v, ax, ay, w, az, aA, x, aB, aC, y, aD, aE, z, aF, aG, A int32
	var aH, aI, B, aJ, aK, C, aL, aM, D, aN, aO, E, aP, aQ, F, aR int32
	var aS, G, aT, aU, H, aV, aW, I, aX, aY, J, aZ, a0, a8, a9 int32
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+196))
	if a2 == 0 {
		goto a
	}
	a3 = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if a3 != 0 {
		goto a
	}
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	if a6 != a4+4468 {
		goto a
	}
	a7 = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if a7 != 0 {
		goto J
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto H
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aY
	if aY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+160))
	m.T0[a9].(func(*base.Module, int32))(m, l0)
	a = m.M
J:
	return
}
func Fn8468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a3, b, a4, O, P, Z, Q, a5, a6, p, B, a7, a8, a9, C int32
	var aa, f, g, D, ba, bb, bc, ab, ac, bd, ad, be, ae, bf, bg, q int32
	var E, af, bh, bi, bj, ag, ah, bk, ai, bl, aj, bm, bn, r, ak, bo int32
	var bp, bq, al, am, F, j, an, br, R, bs, x, ao, ap, bt, bu, bv int32
	var aq, d, ar, bw, bx, as, at, au, G, by, av, bz, H, S, I, J int32
	var aw, K, c, y, i, e, bA, bB, ax, bC, T, ay, U, az, aA, V int32
	var W, aB, aC, bD, bE, bF, aD, aE, aF, aG, aH, bG, bH, bI, aI, aJ int32
	var L, h, aK, aL, bJ, bK, bL, aM, bM, bN, s, bO, aN, aO, aP, u int32
	var v, w, aQ, X, k, l, n, o, aR, aS, aT, aU, aV, aW, aX, aY int32
	var z, aZ, t, N, a0, a1, a2, A int32
	var bP int64
	_, _ = a9, bc
	Y = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	a4 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == Y {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto a
	}
	if O == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 11989
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 124857
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, D+124398, b)
	a = m.M
a:
	a2 = m.G1
	Fn8298(m, a2+11963, 978, a2+2515)
	a = m.M
	A = 0
d:
	m.G0 = b + 80
	return A
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		A = t
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		A = t
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		A = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = t
	goto d
b:
	aZ = m.G1
	Fn8298(m, aZ+11963, z, aZ+2515)
	a = m.M
	t = 0
	goto e
D:
	bd = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[125])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ae == 0 {
		goto E
	}
	bf = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	q = bf
F:
	E = 988
	if q == 0 {
		aQ = E
		goto r
	}
	af = 0
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[125])))
	bj = m.Env.PyDict_SetItem(m, g, bi, q)
	a = m.M
	if af <= bj {
		goto G
	}
	k = af
	l = 0
	n = E
	o = q
f:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if o == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		z = n
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		z = n
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		z = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = n
	goto b
H:
	if p == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
j:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto D
	}
	z = 988
	goto b
p:
	if l2 != 1 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	f = C
	goto j
q:
	Q = 0
	a5 = m.G1
	a6 = Fn8423(m, l3, l1+l2<<2, b+64, Q, b+76, l2, O, a5+11989, Q)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a6 < Q {
		goto H
	}
	if l2 != 0 {
		f = p
		goto j
	}
	if p != 0 {
		f = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 11989
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 124857
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, B+124398, b+32)
	a = m.M
	goto a
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
E:
	bg = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	q = bg
	goto F
r:
	X = 0
	k = X
	l = X
	n = aQ
	o = X
	goto f
G:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	bk = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[126])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if aj == 0 {
		goto K
	}
	bm = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	r = bm
L:
	if r != 0 {
		goto M
	}
	aQ = 989
	goto r
K:
	bn = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	r = bn
	goto L
M:
	ak = 0
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[126])))
	bq = m.Env.PyDict_SetItem(m, g, bp, r)
	a = m.M
	if !(ak <= bq) {
		k = ak
		l = 0
		n = E
		o = r
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	F = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == F {
		goto k
	}
	an = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[127])))
	R = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[128])))
	bs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, br, R, bs)
	a = m.M
	if x == 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		d = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
	d = x
v:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G14
	if ar == bw {
		goto O
	}
	bx = m.G13
	if ar != bx {
		goto P
	}
O:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto Q
	}
	K = 0
	c = d
	y = 0
l:
	i = K
	e = 0
m:
	if y != 0 {
		goto R
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G14
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA != bB {
		goto S
	}
	if ax <= i {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bC+i<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if ay < 1073741824 {
		aA = ay
		V = T
		goto w
	}
	W = T
x:
	L = i + 1
	h = W
T:
	if e == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+87)))
	if bK&16 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aM == 0 {
		goto y
	}
	bM = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, h)
	a = m.M
	s = bM
U:
	if s != 0 {
		goto V
	}
	u = 0
	v = h
	w = c
c:
	Fn8254(m, v)
	a = m.M
	k = u
	l = w
	n = 990
	o = j
	goto f
k:
	aP = 0
	u = aP
	v = F
	w = aP
	goto c
N:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto W
	}
	bt = m.G22
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ap, bu)
	a = m.M
	if bv == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aq = Fn8301(m, R)
	a = m.M
	if aq == 0 {
		goto k
	}
	d = aq
	goto v
z:
	if 1073741823 < S {
		K = H
		c = I
		y = J
		goto l
	}
	aw = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		K = H
		c = I
		y = J
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = H
	c = I
	y = J
	goto l
P:
	G = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if G != 0 {
		goto X
	}
	u = d
	v = F
	w = 0
	goto c
Q:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = 0
	H = au
	S = at
	I = d
	J = au
	goto z
X:
	by = *(*int32)(unsafe.Add(a, uint32(G)+4))
	av = *(*int32)(unsafe.Add(a, uint32(by)+112))
	if av == 0 {
		u = d
		v = F
		w = G
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	H = -1
	S = bz
	I = G
	J = av
	goto z
g:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if e == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aH = 0
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[129])))
	bI = m.Env.PyDict_SetItem(m, g, bH, j)
	a = m.M
	if aH <= bI {
		goto Y
	}
	k = aH
	l = 0
	n = E
	o = j
	goto f
R:
	aB = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aB != 0 {
		L = i
		h = aB
		goto T
	}
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto g
	}
	bD = m.G25
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = Fn8321(m, aC, bE)
	a = m.M
	if bF != 0 {
		goto Z
	}
	u = 0
	v = e
	w = c
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
	W = V
	goto x
S:
	if ax <= i {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		W = U
		goto x
	}
	aA = az
	V = U
	goto w
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		t = g
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		t = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = g
	goto e
y:
	bN = m.Env.PyObject_GetAttr(m, f, h)
	a = m.M
	s = bN
	goto U
V:
	bO = m.Env.PyDict_SetItem(m, j, h, s)
	a = m.M
	if bO != 0 {
		u = s
		v = h
		w = c
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		i = L
		e = h
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		i = L
		e = h
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = L
	e = h
	goto m
}
func Fn8504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a7, b, T, U, D, E, V, F, a8, a9, g, t, W, G, X int32
	var ba, Y, bb, Z, H, bc, bd, aa, be, bf, I, ab, J, ac, K, ad int32
	var u, bg, ae, bh, bi, bj, af, bk, bl, bm, h, bn, ag, ah, bo, bp int32
	var bq, ai, aj, v, ak, al, w, am, an, ao, j, k, ap, br, L, bs int32
	var l, aq, ar, as, bt, bu, bv, N, bw, O, i, at, x, bx, P, by int32
	var bz, au, bA, bB, n, av, aw, ax, ay, az, bC, Q, bD, o, aA, aB int32
	var bE, bF, bG, aC, d, bH, bI, y, e, aD, aE, aF, aG, bJ, aH, R int32
	var bK, aI, p, q, f, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, z, aV, aW, aX, aY, aZ, c, a0, r, A, a1, a2, B, a3, a4 int32
	var C, a5, a6, s int32
	var bL, bM int64
	_ = bq
	S = 0
	a7 = m.G0
	b = a7 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	T = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == S {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D <= -1 {
		goto b
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 27741
	bn = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	if -1 < l2 {
		goto A
	}
	ag = h + 7192
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if -1 < l2 {
		goto C
	}
	ah = h + 27538
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, h+124398, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	ao = m.G1
	Fn8298(m, ao+27694, 1687, ao+2515)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
f:
	ap = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[127])))
	L = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[132])))
	bs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, br, L, bs)
	a = m.M
	if l == 0 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		x = l
		goto g
	}
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	O = ar
	i = l
F:
	if 1073741823 < O {
		x = i
		goto g
	}
	at = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		x = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	x = i
g:
	bx = m.G5
	if k == bx {
		goto n
	}
	if j == x {
		goto n
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bz
	au = 1717
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	n = Fn8283(m, bB, b+36, -2147483647, P)
	a = m.M
	if n == P {
		c = au
		goto a
	}
	av = 0
	Fn8332(m, n, av, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		c = au
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	ay = 1717
	if ax == 0 {
		aY = ay
		aZ = n
		goto o
	}
	c = ay
a:
	a0 = m.G1
	Fn8298(m, a0+27694, c, a0+2515)
	a = m.M
	r = 0
G:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		s = r
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		s = r
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = r
	goto c
H:
	if g == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
l:
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		goto z
	}
m:
	F = 0
	a8 = m.G1
	a9 = Fn8423(m, l3, l1+l2<<2, b+32, F, b+48, l2, D, a8+27741, F)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a9 < F {
		goto H
	}
	if g != 0 {
		G = g
		goto K
	}
	t = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	G = t
K:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X != 0 {
		H = X
		goto M
	}
	ba = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Y {
		goto N
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y + 1
N:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	H = Z
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc != 0 {
		j = G
		k = H
		goto f
	}
	bd = m.G17
	aa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < aa {
		goto O
	}
	be = m.G17
	*(*int32)(unsafe.Add(a, uint32(be))) = aa + 1
O:
	bf = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	j = G
	k = H
	goto f
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	bg = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ae {
		goto Q
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ae + 1
Q:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	bj = m.G17
	af = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < af {
		goto R
	}
	bk = m.G17
	*(*int32)(unsafe.Add(a, uint32(bk))) = af + 1
R:
	bl = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = m.G5
	j = u
	k = bm
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
	u = K
	goto j
I:
	J = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		u = J
		goto j
	}
	K = J
	ad = ac
	goto p
J:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if ab < 1073741824 {
		K = I
		ad = ab
		goto p
	}
	u = I
	goto j
A:
	ag = h + 6718
	goto B
C:
	ah = h + 124857
	goto D
E:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto q
	}
	bt = m.G22
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, as, bu)
	a = m.M
	if bv != 0 {
		goto S
	}
	c = 1716
	goto a
q:
	N = Fn8301(m, L)
	a = m.M
	if N != 0 {
		goto T
	}
	c = 1716
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
T:
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bw
	i = N
	goto F
o:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	c = aY
	goto a
n:
	az = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[127])))
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[133])))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bC, Q, bD)
	a = m.M
	if o == 0 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		d = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
	d = o
r:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = m.G12
	if bH != bI {
		goto V
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
W:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
X:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	bJ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[134])))
	if aH == 0 {
		goto Y
	}
	p = y
	q = e
	f = aH
	aJ = b + 32
	aK = 2
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
aa:
	aM = m.Env.PyObject_Vectorcall(m, p, aJ, aK, f)
	a = m.M
	if q == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if aM != 0 {
		r = aM
		goto G
	}
	c = 1719
	goto a
U:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	bE = m.G22
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, aB, bF)
	a = m.M
	if bG != 0 {
		goto ab
	}
	c = 1719
	goto a
v:
	aC = Fn8301(m, Q)
	a = m.M
	if aC != 0 {
		d = aC
		goto r
	}
	c = 1719
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
w:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if aV <= 1073741823 {
		goto ac
	}
	c = 1719
	goto a
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	z = y
	goto w
V:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	bK = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[134])))
	if aI == R {
		z = d
		goto w
	}
	p = d
	q = R
	f = aI
	aJ = b + 36
	aK = -2147483647
	goto Z
ac:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	aX = 1719
	if aW != 0 {
		c = aX
		goto a
	}
	aY = aX
	aZ = z
	goto o
}
func Fn8958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aL, b, X, w, Y, F, Z, G, aa, H, ab, aM, aN, I, ac int32
	var J, ad, K, ae, x, aO, aP, aQ, aR, aS, af, ag, L, N, aT, O int32
	var P, j, k, aU, aV, aW, aX, ah, aY, ai, l, aZ, o, a0, aj, a1 int32
	var a2, c, Q, a3, p, a4, a5, R, a6, a7, a8, d, a9, ba, bb, bc int32
	var bd, S, ak, al, be, q, am, an, bf, r, bg, bh, T, bi, bj, bk int32
	var bl, e, bm, bn, bo, bp, bq, U, ao, ap, aq, y, ar, br, bs, bt int32
	var n, as, at, bu, bv, bw, bx, by, bz, g, h, au, av, f, aw, V int32
	var ax, s, t, ay, az, i, z, aA, aB, A, aC, aD, u, B, bA, bB int32
	var bC, C, aE, aF, D, aG, aH, E, aI, aJ, aK, v int32
	var bD, bE int64
	_, _ = aQ, bC
	W = 0
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	X = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == W {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto p
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 80881
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, x+124398, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	aK = m.G1
	Fn8736(m, aK+80841, 899, aK+3760)
	a = m.M
	v = 0
f:
	m.G0 = b + 96
	return v
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 80881
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27538
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, B+124398, b+32)
	a = m.M
	goto d
D:
	u = k + 2
	goto b
E:
	u = k + 3
	goto b
F:
	u = l2 + N
	goto b
g:
	aY = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[138])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aj == 0 {
		goto G
	}
	a1 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, o, ai)
	a = m.M
	c = a1
H:
	Q = 902
	if c == 0 {
		f = Q
		goto a
	}
	a3 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[139])))
	a4 = m.G5
	if p != a4 {
		goto I
	}
	a5 = m.G5
	if c != a5 {
		goto h
	}
	q = 1
i:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if q == 0 {
		goto j
	}
	bf = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[140])))
	bg = m.G5
	if r != bg {
		goto J
	}
	bh = m.G5
	if l != bh {
		goto k
	}
j:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto K
	}
	f = 905
a:
	aw = m.G1
	Fn8736(m, aw+80841, f, aw+3760)
	a = m.M
	V = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ax == V {
		i = V
		goto n
	}
	s = V
	t = ax
t:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		i = s
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		i = s
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = s
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		v = i
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		v = i
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		v = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = i
	goto f
u:
	af = 3
	ag = l2 & af
	if ag == af {
		P = l2
		goto L
	}
	L = b + 80 + l2<<2
	N = 0
M:
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if aT == 0 {
		goto F
	}
	O = N + 1
	if ag^O != 3 {
		L = L + 4
		N = O
		goto M
	}
	P = l2 + O
L:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + P<<2
	k = P
N:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if aU == 0 {
		u = k
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aV != 0 {
		goto O
	}
	u = k + 1
	goto b
A:
	aR = m.G1
	aS = Fn8873(m, l3, Y, b+64, b+80, l2, w, aR+80881)
	a = m.M
	if aS < 0 {
		goto d
	}
	goto u
p:
	if l2 != 3 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto g
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aM = m.G1
	aN = Fn8873(m, l3, Y, b+64, b+80, l2, w, aM+80881)
	a = m.M
	if aN < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto q
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto r
O:
	aW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aW == 0 {
		goto D
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aX == 0 {
		goto E
	}
	ah = k + 4
	if ah != 3 {
		j = j + 16
		k = ah
		goto N
	}
	goto g
G:
	a2 = m.Env.PyObject_GetAttr(m, o, ai)
	a = m.M
	c = a2
	goto H
c:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		f = h
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = h
	goto a
V:
	be = m.Env.PyUnicode_Equal(m, c, p)
	a = m.M
	q = base.B2i32(be != 0)
	goto i
h:
	d = m.Env.PyObject_RichCompare(m, c, p, int32(2))
	a = m.M
	if d != 0 {
		goto W
	}
	g = c
	h = 902
	goto c
I:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G10
	if R == a6 {
		goto h
	}
	a7 = m.G26
	if R != a7 {
		goto X
	}
	if c != p {
		goto h
	}
	q = 1
	goto i
X:
	a8 = m.G27
	if R != a8 {
		goto h
	}
	if c != p {
		goto V
	}
	q = 1
	goto i
W:
	a9 = m.G18
	if d == a9 {
		goto v
	}
	ba = m.G17
	if d == ba {
		goto v
	}
	bb = m.G5
	if d != bb {
		goto Y
	}
v:
	bc = m.G18
	S = base.B2i32(d == bc)
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if 0 <= S {
		q = S
		goto i
	}
	g = c
	h = 902
	goto c
Y:
	bd = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	S = bd
	goto Z
x:
	if aq == 0 {
		goto j
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y != 0 {
		goto aa
	}
	f = 904
	goto a
k:
	e = m.Env.PyObject_RichCompare(m, l, r, int32(3))
	a = m.M
	if e == 0 {
		f = Q
		goto a
	}
	bm = m.G18
	if e == bm {
		goto y
	}
	bn = m.G17
	if e == bn {
		goto y
	}
	bo = m.G5
	if e != bo {
		goto ab
	}
y:
	bp = m.G18
	U = base.B2i32(e == bp)
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto z
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if U < 0 {
		f = Q
		goto a
	}
	aq = U
	goto x
J:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bi = m.G10
	if T == bi {
		goto k
	}
	bj = m.G26
	if T != bj {
		goto ad
	}
	if l == r {
		goto j
	}
	goto k
ad:
	bk = m.G27
	if T != bk {
		goto k
	}
	if l == r {
		goto j
	}
	bl = m.Env.PyUnicode_Equal(m, l, r)
	a = m.M
	aq = base.B2i32(bl == 0)
	goto x
ab:
	bq = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	U = bq
	goto ac
aa:
	ar = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[141])))
	bs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[142])))
	bt = m.Env.PyDict_SetItem(m, y, br, bs)
	a = m.M
	if 0 <= bt {
		s = y
		t = o
		goto t
	}
	g = y
	h = 904
	goto c
K:
	as = 905
	at = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[141])))
	bv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[143])))
	bw = m.Env.PyDict_SetItem(m, n, bu, bv)
	a = m.M
	if bw < 0 {
		g = n
		h = as
		goto c
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[144])))
	bz = m.Env.PyDict_SetItem(m, n, by, aZ)
	a = m.M
	if -1 < bz {
		s = n
		t = o
		goto t
	}
	g = n
	h = as
	goto c
}
func Fn8989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, N, aW, q, O, z, P, A, Q, aX, aY, B, R, C, S int32
	var r, aZ, a0, a1, a2, a3, T, D, E, U, a4, V, W, F, k, l int32
	var a5, a6, a7, a8, X, G, c, d, Y, a9, ba, bb, Z, aa, bc, bd int32
	var ab, be, bf, bg, n, bh, bi, e, ac, ad, ae, af, ag, f, bj, bk int32
	var bl, bm, bn, H, ah, ai, aj, ak, al, j, am, an, ao, bo, ap, bp int32
	var bq, aq, ar, as, at, au, av, aw, ax, ay, I, az, aA, aB, aC, aD int32
	var aE, g, h, aF, aG, aH, br, J, K, L, aI, s, t, aJ, aK, aL int32
	var i, u, aM, aN, v, aO, aP, o, w, bs, bt, bu, x, aQ, aR, y int32
	var aS, aT, aU, p int32
	var bv int64
	_, _ = a1, bu
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bv = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto l
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 83648
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27538
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+124398, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aU = m.G1
	Fn8736(m, aU+83608, 1392, aU+3760)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 83648
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+124398, b+32)
	a = m.M
	goto c
B:
	o = k + 2
	goto b
C:
	o = k + 3
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto g
	}
	Y = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[141])))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[147])))
	bb = m.Env.PyDict_SetItem(m, d, a9, ba)
	a = m.M
	if bb < 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
E:
	aa = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bc = m.G16
	bd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[148])))
	if aa == bc {
		goto F
	}
	be = m.G35
	if aa != be {
		goto G
	}
F:
	bf = Fn8894(m, G, ab)
	a = m.M
	n = bf
H:
	if n == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if e == 0 {
		goto o
	}
	ag = 1404
	f = m.Env.PyObject_RichCompare(m, e, d, int32(2))
	a = m.M
	if f == 0 {
		g = e
		h = ag
		goto a
	}
	bj = m.G18
	if f == bj {
		goto p
	}
	bk = m.G17
	if f == bk {
		goto p
	}
	bl = m.G5
	if f != bl {
		goto J
	}
p:
	bm = m.G18
	H = base.B2i32(f == bm)
K:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if H < 0 {
		g = e
		h = ag
		goto a
	}
	if H == 0 {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= 1073741823 {
		goto M
	}
	s = d
	t = e
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		i = s
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		i = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = s
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = i
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		p = i
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = i
	goto e
r:
	T = (2 - l2) & 3
	if T == 0 {
		F = l2
		goto O
	}
	D = l2
	E = b + 72 + l2<<2
	U = T
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a4 == 0 {
		o = D
		goto b
	}
	V = D + 1
	W = U + -1
	if W != 0 {
		D = V
		E = E + 4
		U = W
		goto P
	}
	F = V
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = F
	l = b + 72 + F<<2
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a5 == 0 {
		o = k
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a6 != 0 {
		goto R
	}
	o = k + 1
	goto b
y:
	a2 = m.G1
	a3 = Fn8873(m, l3, O, b+56, b+72, l2, q, a2+83648)
	a = m.M
	if a3 < 0 {
		goto c
	}
	goto r
k:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aX = m.G1
	aY = Fn8873(m, l3, O, b+56, b+72, l2, q, aX+83648)
	a = m.M
	if aY < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a7 == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a8 == 0 {
		goto C
	}
	X = k + 4
	if X != 2 {
		k = X
		l = l + 16
		goto Q
	}
	goto f
g:
	aL = m.G1
	Fn8736(m, aL+83608, 1401, aL+3760)
	a = m.M
	i = 0
	goto h
s:
	if 1073741823 < J {
		goto t
	}
	aI = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if L == 0 {
		i = K
		goto h
	}
	s = K
	t = L
	goto N
u:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	J = br
	K = aG
	L = aH
	goto s
a:
	aF = m.G1
	Fn8736(m, aF+83608, h, aF+3760)
	a = m.M
	aG = 0
	aH = g
	goto u
o:
	g = 0
	h = 1402
	goto a
v:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = aD
	h = aE
	goto a
W:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA <= 1073741823 {
		goto X
	}
	g = e
	h = 1407
	goto a
I:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	I = 0
	az = 1402
	if ay == I {
		aD = I
		aE = az
		goto v
	}
	g = I
	h = az
	goto a
D:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
G:
	bg = m.Env.PyObject_GetItem(m, G, ab)
	a = m.M
	n = bg
	goto H
J:
	bn = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	H = bn
	goto K
L:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
Y:
	j = m.Env.PyList_New(m, int32(2))
	a = m.M
	if j == 0 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(an))) = e
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		ap = an
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	bo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = bo
aa:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if aq != 0 {
		aG = aq
		aH = e
		goto u
	}
	g = e
	h = 1407
	goto a
M:
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	J = ak
	K = d
	L = e
	goto s
X:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = 1407
	if aB != 0 {
		g = e
		h = aC
		goto a
	}
	aD = e
	aE = aC
	goto v
}
func Fn9053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aQ, b, Q, p, R, z, S, A, T, B, U, aR, aS, C, V int32
	var D, W, E, X, q, aT, aU, aV, aW, aX, Y, Z, F, G, aY, H int32
	var I, f, g, aZ, a0, a1, a2, aa, ab, d, a3, J, a4, i, ac, ad int32
	var a5, a6, a7, ae, c, K, a8, af, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, r, ag, e, bk, bl, j, k, ah, ai, aj, ak, al, am int32
	var bm, bn, L, N, an, ao, ap, aq, l, h, ar, as, n, at, au, av int32
	var aw, ax, ay, O, az, aA, aB, aC, s, aD, aE, t, aF, aG, u, aH int32
	var aI, o, v, bo, bp, bq, w, aJ, aK, x, aL, aM, y, aN, aO, aP int32
	var br, bs int64
	_, _ = aV, bq
	P = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == P {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 79278
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, q+124398, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aP = m.G1
	Fn8736(m, aP+79238, 2665, aP+3760)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 79278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27538
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, v+124398, b+32)
	a = m.M
	goto c
B:
	o = g + 2
	goto b
C:
	o = g + 3
	goto b
D:
	o = l2 + G
	goto b
f:
	ab = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[153])))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[154])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if i == 0 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		c = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
	c = i
o:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G27
	if K != a8 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
	e = d
p:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[155])))
	j = m.Env.PyUnicode_Concat(m, bl, e)
	a = m.M
	if j != 0 {
		goto G
	}
	k = e
H:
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
	if k == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak == 0 {
		aB = k
		goto r
	}
a:
	aC = m.G1
	Fn8736(m, aC+79238, 2666, aC+3760)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
s:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		I = l2
		goto I
	}
	F = b + 80 + l2<<2
	G = 0
J:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if aY == 0 {
		goto D
	}
	H = G + 1
	if Z^H != 3 {
		F = F + 4
		G = H
		goto J
	}
	I = l2 + H
I:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + I<<2
	g = I
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aZ == 0 {
		o = g
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a0 != 0 {
		goto L
	}
	o = g + 1
	goto b
y:
	aW = m.G1
	aX = Fn8873(m, l3, R, b+64, b+80, l2, p, aW+79278)
	a = m.M
	if aX < 0 {
		goto c
	}
	goto s
l:
	if l2 != 3 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	aR = m.G1
	aS = Fn8873(m, l3, R, b+64, b+80, l2, p, aR+79278)
	a = m.M
	if aS < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a1 == 0 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a2 == 0 {
		goto C
	}
	aa = g + 4
	if aa != 3 {
		f = f + 16
		g = aa
		goto K
	}
	goto f
E:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto S
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ae = Fn8739(m, J)
	a = m.M
	if ae == 0 {
		goto a
	}
	c = ae
	goto o
r:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto a
G:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G12
	if bm == bn {
		goto T
	}
	l = c
	h = 0
	ar = b + 68
	as = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = Fn8729(m, l, ar, as)
	a = m.M
	if h == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if n == 0 {
		goto a
	}
	O = 0
	Fn8771(m, n, O, O, O)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto a
	}
	aB = n
	goto r
F:
	a9 = m.G26
	if K != a9 {
		goto V
	}
	ba = m.G26
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+44))
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = bc
w:
	ag = 0
	if r == ag {
		k = ag
		goto H
	}
	e = r
	goto p
V:
	bd = m.G10
	if K == bd {
		be = m.G10
		bf = *(*int32)(unsafe.Add(a, uint32(be)+44))
		bg = m.T0[bf].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = bg
		goto w
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[156])))
	bj = m.Env.PyObject_Format(m, d, bi)
	a = m.M
	r = bj
	goto w
T:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
W:
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	l = L
	h = N
	ar = b + 64
	as = 2
	goto U
}
func Fn11182(m *base.Module) int32 {
	a := m.M
	var ab, b, z, c, r, ac, ad, ae, af, ag, A, s, ah, ai, aj, ak int32
	var al, B, k, am, an, ao, ap, aq, ar, C, e, as, at, au, av, aw int32
	var ax, ay, az, aA, D, g, aB, aC, aD, aE, aF, aG, aH, E, t, aI int32
	var aJ, aK, aL, aM, F, u, aN, aO, aP, aQ, aR, G, h, aS, aT, aU int32
	var aV, aW, aX, aY, H, l, aZ, a0, a1, a2, a3, a4, I, n, a5, a6 int32
	var a7, a8, a9, ba, J, i, bb, bc, bd, be, bf, bg, bh, K, v, bi int32
	var bj, bk, bl, bm, L, o, bn, N, bo, bp, bq, br, O, p, bs, P int32
	var bt, bu, bv, bw, Q, f, bx, by, bz, R, bA, bB, bC, bD, S, d int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, T, q, bQ, bR int32
	var bS, bT, bU, bV, U, j, bW, bX, bY, bZ, b0, b1, b2, V, W, X int32
	var x, Y, y, Z, aa, w int32
	ab = m.G0
	b = ab - 112
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	r = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	A = Fn11199(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162]))) = A
	if A == 0 {
		goto a
	}
	s = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160])))
	al = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	B = Fn11199(m, b+72, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165]))) = B
	if B == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	C = Fn11199(m, b+68, b+80, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170]))) = C
	if C == 0 {
		goto a
	}
	e = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	D = Fn11199(m, b+64, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179]))) = D
	if D == 0 {
		goto a
	}
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	E = Fn11199(m, b+60, b+80, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185]))) = E
	if E == 0 {
		goto a
	}
	t = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159])))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[187])))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	F = Fn11199(m, b+56, b+80, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189]))) = F
	if F == 0 {
		goto a
	}
	u = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159])))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[191])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[192])))
	G = Fn11199(m, b+52, b+80, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[193]))) = G
	if G == 0 {
		goto a
	}
	h = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	H = Fn11199(m, b+48, b+80, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197]))) = H
	if H == 0 {
		goto a
	}
	l = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	I = Fn11199(m, b+44, b+80, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[203])))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	J = Fn11199(m, b+40, b+80, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205]))) = J
	if J == 0 {
		goto a
	}
	i = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	K = Fn11199(m, b+36, b+80, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210]))) = K
	if K == 0 {
		goto a
	}
	v = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[212])))
	L = Fn11199(m, b+32, b+80, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[213]))) = L
	if L == 0 {
		goto a
	}
	o = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	N = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	br = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	O = Fn11199(m, b+28, b+80, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217]))) = O
	if O == 0 {
		goto a
	}
	p = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	P = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[219])))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[220])))
	Q = Fn11199(m, b+24, b+80, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[221]))) = Q
	if Q == 0 {
		goto a
	}
	f = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	S = Fn11199(m, b+20, b+80, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bP
	T = Fn11199(m, b+16, b+80, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235]))) = T
	if T == 0 {
		goto a
	}
	q = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159])))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[239])))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	U = Fn11199(m, b+12, b+80, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[245])))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	V = Fn11199(m, b+8, b+80, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		w = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	x = 0
	if X == x {
		aa = x
		goto c
	}
	w = x
b:
	m.G0 = b + 112
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		w = z
		goto b
	}
	y = -1
	Z = Y + y
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		w = y
		goto b
	}
	aa = y
	goto c
}
func Fn11471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, G, aN, o, H, x, I, y, aO, aP, z, aQ, aR, aS, aT int32
	var p, aU, aV, aW, A, aX, aY, aZ, q, a0, a1, a2, J, K, a3, a4 int32
	var a5, a6, a7, r, L, N, s, O, P, Q, e, a8, a9, ba, bb, R int32
	var S, T, t, B, bc, bd, be, U, V, bf, bg, c, W, X, Y, Z int32
	var bh, C, bi, j, aa, ab, bj, bk, bl, ac, d, bm, bn, D, E, ad int32
	var ae, af, ag, ah, g, k, ai, h, aj, ak, al, am, bo, f, an, bp int32
	var bq, u, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, l int32
	var aB, F, aC, aD, aE, aF, aG, aH, i, v, aI, aJ, w, aK, aL, n int32
	var br int64
	_, _, _, _ = aT, aW, a2, a7
	aM = m.G0
	b = aM - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	G = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	br = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 124857
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, p+124398, b+16)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	Q = m.G1
	Fn11354(m, Q+89987, 512, Q+1743)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
A:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	a8 = m.G1
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+51173)
	a = m.M
b:
	aH = m.G1
	Fn11354(m, aH+89987, 513, aH+1743)
	a = m.M
	i = 0
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		n = i
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		n = i
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = i
	goto d
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J != 0 {
		goto A
	}
	K = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, K+109593, b+48)
	a = m.M
	goto a
x:
	A = 0
	aX = m.G1
	aY = Fn11437(m, l3, H, b+96, A, b+88, l2, o, aX+93776, A)
	a = m.M
	if aY < A {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 124857
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+124398, b+64)
	a = m.M
	goto a
j:
	if l2 != 1 {
		goto z
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 93776
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, z+109593, b)
	a = m.M
	goto a
y:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = 0
	aO = m.G1
	aP = Fn11437(m, l3, H, b+96, y, b+88, l2, o, aO+93776, y)
	a = m.M
	if aP < y {
		goto a
	}
	goto l
B:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	S = b + 100
	T = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[251])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[252])))
	if B != bc {
		goto E
	}
	U = 24
F:
	V = *(*int32)(unsafe.Add(a, uint32(t+U)))
	if V == 0 {
		goto m
	}
	bf = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, S, -2147483646, 0)
	a = m.M
	c = bf
G:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
H:
	Z = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[253])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[254])))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, C, bi)
	a = m.M
	if j == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	d = j
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G12
	if bm == bn {
		goto J
	}
	ah = b + 100
	g = 0
	k = d
	ai = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	h = Fn11362(m, k, ah, ai)
	a = m.M
	if g == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[255])))
	if f == 0 {
		l = h
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
L:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[256])))
	u = m.Env.PyObject_VectorcallMethod(m, bq, b+96, int32(-2147483647), f)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if u == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		i = ay
		goto k
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	i = aA
	goto k
m:
	bg = m.Env.PyObject_VectorcallDict(m, t, S, int32(-2147483646), int32(0))
	a = m.M
	c = bg
	goto G
E:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if bd&8 == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+28))
	U = be
	goto F
q:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto i
	}
	F = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		aD = F
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC
M:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	l = 0
	goto q
I:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto N
	}
	bj = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ab, bk)
	a = m.M
	if bl == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ac = Fn11357(m, C)
	a = m.M
	if ac == 0 {
		goto h
	}
	d = ac
	goto o
J:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
P:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto w
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ah = b + 96
	g = E
	k = D
	ai = 2
	goto K
}
func Fn11472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, G, aN, o, H, x, I, y, aO, aP, z, aQ, aR, aS, aT int32
	var p, aU, aV, aW, A, aX, aY, aZ, q, a0, a1, a2, J, K, a3, a4 int32
	var a5, a6, a7, r, L, N, s, O, P, Q, e, a8, a9, ba, bb, R int32
	var S, T, t, B, bc, bd, be, U, V, bf, bg, c, W, X, Y, Z int32
	var bh, C, bi, j, aa, ab, bj, bk, bl, ac, d, bm, bn, D, E, ad int32
	var ae, af, ag, ah, g, k, ai, h, aj, ak, al, am, bo, f, an, bp int32
	var bq, u, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, l int32
	var aB, F, aC, aD, aE, aF, aG, aH, i, v, aI, aJ, w, aK, aL, n int32
	var br int64
	_, _, _, _ = aT, aW, a2, a7
	aM = m.G0
	b = aM - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	G = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	br = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 124857
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, p+124398, b+16)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	Q = m.G1
	Fn11354(m, Q+89266, 525, Q+1743)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
A:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	a8 = m.G1
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+51173)
	a = m.M
b:
	aH = m.G1
	Fn11354(m, aH+89266, 526, aH+1743)
	a = m.M
	i = 0
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		n = i
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		n = i
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = i
	goto d
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J != 0 {
		goto A
	}
	K = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, K+109593, b+48)
	a = m.M
	goto a
x:
	A = 0
	aX = m.G1
	aY = Fn11437(m, l3, H, b+96, A, b+88, l2, o, aX+93776, A)
	a = m.M
	if aY < A {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 124857
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+124398, b+64)
	a = m.M
	goto a
j:
	if l2 != 1 {
		goto z
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 93776
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, z+109593, b)
	a = m.M
	goto a
y:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = 0
	aO = m.G1
	aP = Fn11437(m, l3, H, b+96, y, b+88, l2, o, aO+93776, y)
	a = m.M
	if aP < y {
		goto a
	}
	goto l
B:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	S = b + 100
	T = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[251])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[252])))
	if B != bc {
		goto E
	}
	U = 24
F:
	V = *(*int32)(unsafe.Add(a, uint32(t+U)))
	if V == 0 {
		goto m
	}
	bf = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, S, -2147483646, 0)
	a = m.M
	c = bf
G:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
H:
	Z = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[253])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[254])))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, C, bi)
	a = m.M
	if j == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	d = j
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G12
	if bm == bn {
		goto J
	}
	ah = b + 100
	g = 0
	k = d
	ai = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	h = Fn11362(m, k, ah, ai)
	a = m.M
	if g == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[260])))
	if f == 0 {
		l = h
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
L:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[256])))
	u = m.Env.PyObject_VectorcallMethod(m, bq, b+96, int32(-2147483647), f)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if u == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		i = ay
		goto k
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	i = aA
	goto k
m:
	bg = m.Env.PyObject_VectorcallDict(m, t, S, int32(-2147483646), int32(0))
	a = m.M
	c = bg
	goto G
E:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if bd&8 == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+28))
	U = be
	goto F
q:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto i
	}
	F = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		aD = F
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC
M:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	l = 0
	goto q
I:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto N
	}
	bj = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ab, bk)
	a = m.M
	if bl == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ac = Fn11357(m, C)
	a = m.M
	if ac == 0 {
		goto h
	}
	d = ac
	goto o
J:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
P:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto w
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ah = b + 96
	g = E
	k = D
	ai = 2
	goto K
}
