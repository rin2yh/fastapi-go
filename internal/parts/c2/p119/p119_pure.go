//go:build !arm64 && !amd64

package p119

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p118"
	"unsafe"
)

func Fn394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 58284
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 125320
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, z+124861, b)
	a = m.M
a:
	aN = m.G1
	Fn249(m, aN+58277, 306, aN+3523)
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
	Fn249(m, aC+58277, q, aC+3523)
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
	bj = Fn395(m, g, as)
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
	Fn249(m, ai+58277, 309, ai+3523)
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
	g = Fn253(m, s, X, Y)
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
	a8 = Fn395(m, g, af)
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
	S = Fn269(m, F)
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
	aR = Fn346(m, l3, l1+l2<<2, b+64, b+60, l2, D, aQ+58284)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 58284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 125320
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, x+124861, b+32)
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
func Fn1728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ah = i + 6745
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
	bf = m.Env.PyErr_Format(m, be, i+124861, b)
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
	Fn1615(m, aW+72039, 266, aW+1428)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+124861, b+32)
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
	a1 = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, A, a0+72443)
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
	ah = i + 7219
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
	Fn1615(m, aE+72039, g, aE+1428)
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
func Fn1733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ah = i + 6745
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
	bf = m.Env.PyErr_Format(m, be, i+124861, b)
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
	Fn1615(m, aW+72159, 329, aW+1428)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+124861, b+32)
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
	a1 = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, A, a0+72443)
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
	ah = i + 7219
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
	Fn1615(m, aE+72159, g, aE+1428)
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
func Fn1744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 69005
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ah = i + 6745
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
	bf = m.Env.PyErr_Format(m, be, i+124861, b)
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
	Fn1615(m, aW+68822, 499, aW+1428)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 69005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+124861, b+32)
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
	a1 = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, A, a0+69005)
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
	ah = i + 7219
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
	Fn1615(m, aE+68822, g, aE+1428)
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
func Fn1751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 11456
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ah = i + 6745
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
	bf = m.Env.PyErr_Format(m, be, i+124861, b)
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
	Fn1615(m, aW+11291, 607, aW+1428)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 11456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+124861, b+32)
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
	a1 = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, A, a0+11456)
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
	ah = i + 7219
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
	Fn1615(m, aE+11291, g, aE+1428)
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
	var l, a0, b, R, S, A, B, T, C, U, D, V, a1, a2, W, a3 int32
	var X, a4, Y, E, Z, n, aa, F, a5, o, a6, a7, a8, p, ab, ac int32
	var q, ad, ae, r, af, G, H, I, ag, a9, ah, ba, ai, J, s, aj int32
	var t, u, ak, bb, bc, K, bd, h, al, f, be, am, an, ao, bf, bg int32
	var bh, v, ap, aq, w, ar, as, at, au, bi, bj, bk, av, d, bl, bm int32
	var L, N, aw, ax, ay, az, g, i, aA, aB, aC, c, aD, aE, aF, aG int32
	var O, aH, P, bn, e, aI, bo, bp, aJ, aK, aL, aM, aN, aO, aP, Q int32
	var aQ, aR, aS, aT, j, x, aU, aV, y, aW, aX, z, aY, aZ, k int32
	var bq, br int64
	_, _, _ = a8, be, bh
	l = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	R = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == l {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 13311
	be = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	am = f + 6745
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 1 {
		goto B
	}
	an = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l2 < 1 {
		goto D
	}
	ao = f + 27635
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, f+124861, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	at = m.G1
	Fn1839(m, at+13287, 66, at+4321)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		k = j
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		k = j
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = j
	goto c
a:
	aT = m.G1
	Fn1839(m, aT+13287, 84, aT+4321)
	a = m.M
	j = 0
	goto p
j:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G12
	if bl == bm {
		goto F
	}
	g = 0
	i = d
	aA = b + 84
	aB = -2147483648
G:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c = Fn1834(m, i, aA, aB)
	a = m.M
	if g == aC {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if c == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto H
	}
	aH = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	P = aH
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[19])))
	if e == 0 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
J:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[20])))
	aJ = m.Env.PyObject_VectorcallMethod(m, bp, b+80, int32(-2147483645), e)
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
	if aJ == 0 {
		goto a
	}
	j = aJ
	goto p
K:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto L
	}
	bi = m.G22
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, au, bj)
	a = m.M
	if bk == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	av = Fn1841(m, K)
	a = m.M
	if av == 0 {
		goto a
	}
	d = av
	goto j
d:
	ak = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[17])))
	K = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[18])))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bc, K, bd)
	a = m.M
	if h == 0 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		d = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
	d = h
	goto j
l:
	switch l2 + -1 {
	case 0:
		G = 0
		H = l
		goto u
	case 1:
		ae = l
		goto v
	case 2:
		goto M
	default:
		goto y
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	a1 = m.G1
	a2 = Fn1887(m, l3, l1+l2<<2, b+80, b+64, l2, A, a1+13311)
	a = m.M
	if a2 < 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W != 0 {
		E = W
		goto N
	}
	a3 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < X {
		goto O
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = X + 1
O:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	E = Y
N:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		F = Z
		goto P
	}
	n = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	F = n
P:
	if l2 != 0 {
		t = E
		u = F
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a5 != 0 {
		t = E
		u = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 13311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, o+124861, b+32)
	a = m.M
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	goto m
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto n
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto o
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	if G != 0 {
		J = G
		goto V
	}
	a9 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ah {
		goto W
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = ah + 1
W:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	J = ai
V:
	if H != 0 {
		t = J
		u = H
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = J
	u = s
	goto d
v:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	G = r
	H = ae
	goto u
M:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	ae = q
	goto v
z:
	am = f + 7219
	goto A
B:
	an = 1
	goto C
D:
	ao = f + 125320
	goto E
F:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	g = N
	i = L
	aA = b + 80
	aB = 1
	goto G
I:
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		aR = Q
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ
ac:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, as, b, d, x, y, f, z, A, at, v, w, B, C, D, au int32
	var av, g, E, F, G, H, I, J, K, L, N, O, q, P, r, aw int32
	var ax, ay, j, az, Q, aA, R, aB, aC, h, p, aD, S, aE, T, aF int32
	var aG, c, U, V, e, aH, W, aI, aJ, X, aK, aL, aM, aN, Y, Z int32
	var aa, ab, ac, ad, k, l, ae, af, s, t, ag, ah, o, ai, aj, ak int32
	var al, am, u, aO, aP, aQ, an, ao, ap, aq, ar, n int32
	var aR int64
	_, _ = ay, aQ
	i = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		n = i
		goto b
	}
	x = 1
	if x < l2 {
		goto p
	}
	y = x
q:
	f = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if f != 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		n = i
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A == 0 {
		am = i
		goto f
	}
	n = i
b:
	m.G0 = b + 80
	return n
a:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ar = m.G1
	Fn2093(m, ar+49959, 460, ar+4405)
	a = m.M
	n = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 50071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125320
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+124861, b+32)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = am
	goto b
r:
	at = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	if l2 == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
s:
	C = 1
	if l2 < C {
		goto u
	}
	D = C
v:
	au = m.G1
	av = Fn2196(m, l3, l1+l2<<2, b+64, d, b+76, D, v, au+50071, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av < 0 {
		goto w
	}
	if 0 < l2 {
		j = g
		goto d
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto x
	}
	F = l2
	G = E
y:
	if g == 0 {
		goto i
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto y
	}
	J = H
x:
	if uint32(l2+6) < 7 {
		j = g
		goto d
	}
	K = J + -1
z:
	if g == 0 {
		goto i
	}
	L = K + 8
	if L != 0 {
		K = L
		goto z
	}
	j = g
d:
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[22])))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if R == 0 {
		goto A
	}
	aB = m.T0[R].(func(*base.Module, int32, int32) int32)(m, j, Q)
	a = m.M
	h = aB
B:
	p = 0
	if h == p {
		k = p
		l = p
		goto c
	}
	aD = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[23])))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if T == 0 {
		goto C
	}
	aF = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	c = aF
D:
	if c != 0 {
		goto E
	}
	k = 0
	l = h
c:
	Fn2064(m, l)
	a = m.M
	Fn2064(m, k)
	a = m.M
	ae = m.G1
	Fn2093(m, ae+49959, 461, ae+4405)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		o = p
		goto e
	}
	s = af
	t = p
F:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		o = t
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		o = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = t
e:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = o
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = o
		goto b
	}
	am = o
	goto f
p:
	y = l2
	goto q
j:
	if l2 < 1 {
		goto G
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	j = q
	goto d
u:
	D = l2
	goto v
w:
	if g == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 50071
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, r+124861, b)
	a = m.M
	goto a
A:
	aC = m.Env.PyObject_GetAttr(m, j, Q)
	a = m.M
	h = aC
	goto B
C:
	aG = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	c = aG
	goto D
E:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		k = c
		l = 0
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	if W == 0 {
		goto I
	}
	aI = m.G1
	aJ = m.Env.Py_EnterRecursiveCall(m, aI+12782)
	a = m.M
	if aJ != 0 {
		k = c
		l = e
		goto c
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		Z = X
		goto m
	}
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK != 0 {
		k = c
		l = e
		goto c
	}
	aL = m.G1
	aM = m.G20
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+51519)
	a = m.M
	k = c
	l = e
	goto c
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
	s = j
	t = Z
	goto F
I:
	Y = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if Y == 0 {
		k = c
		l = e
		goto c
	}
	Z = Y
	goto m
}
func Fn3331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, O, aE, p, P, v, Q, w, R, x, aF, aG, y, S, z int32
	var T, q, aH, aI, aJ, A, aK, aL, U, B, C, V, aM, W, X, D int32
	var g, h, aN, aO, aP, aQ, Y, c, e, i, aR, Z, aS, aT, aU, E int32
	var aV, aW, aX, aa, ab, ac, aY, ad, aZ, r, F, a0, ae, af, a1, ag int32
	var ah, j, ai, G, H, I, a2, a3, J, aj, a4, K, a5, a6, a7, ak int32
	var al, am, a8, a9, ba, bb, bc, bd, an, be, ao, bf, bg, L, bh, bi int32
	var bj, bk, bl, ap, bm, bn, bo, bp, aq, bq, br, bs, bt, bu, bv, bw int32
	var ar, as, N, bx, by, f, at, d, au, av, aw, ax, k, s, bz, bA int32
	var bB, t, ay, az, u, aA, aB, aC, l int32
	var bC int64
	var bD, bE, n, o float64
	_, _ = aJ, bB
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	bC = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto e
	}
	if p == 0 {
		goto l
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 63445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+124861, b)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aC = m.G1
	Fn3199(m, aC+63436, 39, aC+2677)
	a = m.M
	l = 0
g:
	m.G0 = b + 80
	return l
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 63445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, s+124861, b+32)
	a = m.M
	goto e
t:
	k = g + 2
	goto d
u:
	k = g + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = m.G10
	if i != aR {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G10
	if Z != aS {
		goto w
	}
	bD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bE = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aT = m.G18
	if base.F64_eq(bE, bD) != 0 {
		goto c
	}
	d = aT
a:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		l = d
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		l = d
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		l = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = d
	goto g
o:
	U = (2 - l2) & 3
	if U == 0 {
		D = l2
		goto x
	}
	B = l2
	C = b + 72 + l2<<2
	V = U
y:
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if aM == 0 {
		k = B
		goto d
	}
	W = B + 1
	X = V + -1
	if X != 0 {
		B = W
		C = C + 4
		V = X
		goto y
	}
	D = W
x:
	if uint32(l2+1) < 3 {
		goto h
	}
	g = D
	h = b + 72 + D<<2
z:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if aN == 0 {
		k = g
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aO != 0 {
		goto A
	}
	k = g + 1
	goto d
q:
	A = 0
	aK = m.G1
	aL = Fn3314(m, l3, P, b+56, A, b+72, l2, p, aK+63445, A)
	a = m.M
	if aL < A {
		goto e
	}
	goto o
l:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aF = m.G1
	aG = Fn3314(m, l3, P, b+56, x, b+72, l2, p, aF+63445, x)
	a = m.M
	if aG < x {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto m
A:
	aP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aP == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aQ == 0 {
		goto u
	}
	Y = g + 4
	if Y != 2 {
		g = Y
		h = h + 16
		goto z
	}
	goto h
i:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
	d = f
	goto a
p:
	by = m.G17
	f = by
	goto i
k:
	bx = m.G18
	if N != 0 {
		f = bx
		goto i
	}
	goto p
b:
	ar = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if ar != 0 {
		d = ar
		goto a
	}
	as = m.G1
	Fn3199(m, as+63436, 41, as+2677)
	a = m.M
	d = 0
	goto a
c:
	bw = m.G17
	d = bw
	goto a
v:
	aY = m.G26
	if i != aY {
		goto F
	}
	if e == c {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G26
	if ad != aZ {
		goto G
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != F {
		goto H
	}
	j = int32(uint32(r) >> 3)
I:
	if j == 0 {
		goto p
	}
	if j == 1 {
		goto J
	}
	ai = j<<2 + 8
	G = j
	H = e + ai
	I = c + ai
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = a2 - a3
	if uint32(G) < 2 {
		N = J
		goto k
	}
	aj = -4
	if J == 0 {
		G = G + -1
		H = H + aj
		I = I + aj
		goto K
	}
	N = J
	goto k
w:
	aU = m.G26
	if Z != aU {
		goto b
	}
	n = *(*float64)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(E) {
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = m.G18
	if base.F64_eq(n, base.F64_convert_i32_s(aV*(1-E&3))) != 0 {
		goto c
	}
	d = aW
	goto a
L:
	aX = m.G18
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(n)<<1) {
		d = aX
		goto a
	}
	aa = E & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto M
	}
	ab = m.G18
	if 1 < uint32(aa) {
		d = ab
		goto a
	}
	if base.F64_lt(n, float64(1.073741824e+09)) == 0 {
		goto b
	}
	d = ab
	goto a
M:
	ac = m.G18
	if aa == 0 {
		d = ac
		goto a
	}
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	d = ac
	goto a
J:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = bu - bv
	goto k
F:
	a8 = m.G27
	if i != a8 {
		goto N
	}
	if e == c {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G27
	if a9 != ba {
		goto b
	}
	bb = m.G18
	bc = m.G17
	bd = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	if bd != 0 {
		goto O
	}
	an = bb
P:
	d = an
	goto a
G:
	a4 = m.G10
	if ad != a4 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(K) {
		goto Q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = m.G18
	if base.F64_eq(o, base.F64_convert_i32_s(a5*(1-K&3))) != 0 {
		goto c
	}
	d = a6
	goto a
H:
	a0 = m.G18
	ae = 3
	af = r & ae
	if af != F&ae {
		f = a0
		goto i
	}
	a1 = m.G18
	ag = 3
	ah = int32(uint32(r) >> (uint(ag) % 32))
	if base.B2i32(ah-int32(uint32(F)>>(uint(ag)%32)) != 0)&base.B2i32(af != 1) != 0 {
		f = a1
		goto i
	}
	j = ah
	goto I
Q:
	a7 = m.G18
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(o)<<1) {
		d = a7
		goto a
	}
	ak = K & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto R
	}
	al = m.G18
	if 1 < uint32(ak) {
		d = al
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		d = al
		goto a
	}
	goto b
R:
	am = m.G18
	if ak == 0 {
		d = am
		goto a
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	d = am
	goto a
N:
	be = m.G31
	if i != be {
		goto S
	}
	if e == c {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G31
	if ao != bf {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bh = m.G18
	if L != bg {
		d = bh
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bk = m.G18
	if bj != bi {
		d = bk
		goto a
	}
	if L == 1 {
		goto c
	}
	bl = m.G18
	ap = 16
	bm = m.Env.Memcmp(m, e+ap, c+ap, L)
	a = m.M
	if bm != 0 {
		d = bl
		goto a
	}
	goto c
O:
	an = bc
	goto P
S:
	bp = m.G32
	if i != bp {
		goto b
	}
	if e == c {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G32
	if aq != bq {
		goto U
	}
	br = Fn3333(m, e, c)
	a = m.M
	d = br
	goto a
T:
	bn = m.G32
	if ao != bn {
		goto b
	}
	bo = Fn3332(m, e, c)
	a = m.M
	d = bo
	goto a
U:
	bs = m.G31
	if aq != bs {
		goto b
	}
	bt = Fn3334(m, e, c)
	a = m.M
	d = bt
	goto a
}
func Fn3741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, J, aU, x, y, K, z, aV, aW, aX, aY, L, aZ, a0, a1 int32
	var o, a2, a3, a4, p, N, O, A, P, a5, Q, a6, a7, a8, R, a9 int32
	var S, B, ba, T, bb, q, bc, bd, be, r, U, V, W, bf, c, X int32
	var Y, C, bg, Z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, s int32
	var aa, ab, bs, bt, g, D, ac, ad, ae, af, bu, E, bv, i, ag, ah int32
	var bw, bx, by, ai, f, F, bz, bA, j, bB, bC, G, H, aj, ak, al int32
	var am, k, an, ao, bD, ap, l, t, aq, ar, as, at, au, av, n, aw int32
	var ax, ay, az, aA, aB, aC, I, aD, aE, aF, aG, aH, d, e, h, u int32
	var aI, aJ, aK, aL, aM, aN, aO, v, aP, aQ, w, aR, aS int32
	var bE int64
	_, _ = a4, be
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	bE = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 41942
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125320
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, q+124861, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	Fn3457(m, W+41929, 1147, W+4472)
	a = m.M
c:
	m.G0 = b + 96
	return 0
n:
	X = 1151
	Y = 0
	if c != 0 {
		goto A
	}
	d = 0
	e = Y
	h = X
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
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
	if e == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aM = m.G1
	Fn3457(m, aM+41929, h, aM+4472)
	a = m.M
	if d == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
B:
	bf = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	c = bf
	goto n
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	a9 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[28])))
	B = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if T == R {
		goto B
	}
	bb = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	c = bb
	goto n
l:
	if l2 != 1 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	a5 = m.G18
	Q = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Q {
		goto D
	}
	a6 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q + 1
D:
	a7 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	goto j
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	z = 0
	aV = m.G1
	aW = Fn3584(m, l3, l1+l2<<2, b+64, z, b+80, l2, x, aV+41942, z)
	a = m.M
	if aW < z {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aX != 0 {
		goto E
	}
	aY = m.G18
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < L {
		goto F
	}
	aZ = m.G18
	*(*int32)(unsafe.Add(a, uint32(aZ))) = L + 1
F:
	a0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
E:
	if l2 != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 41942
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, o+124861, b+32)
	a = m.M
	goto e
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto m
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G27
	if C != bg {
		goto H
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
J:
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
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[30])))
	g = Fn3668(m, b+92, bt)
	a = m.M
	if g != 0 {
		goto K
	}
	d = 0
	e = Y
	h = X
	goto a
p:
	d = g
	e = 0
	h = 1152
	goto a
q:
	d = aG
	e = 0
	h = aH
	goto a
r:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aG = aD
	aH = aF
	goto q
L:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az < 1073741824 {
		goto M
	}
	aA = m.G1
	Fn3457(m, aA+41929, 1151, aA+4472)
	a = m.M
	goto d
H:
	bh = m.G26
	if C != bh {
		goto N
	}
	bi = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = bk
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s == 0 {
		goto L
	}
	goto J
N:
	bl = m.G10
	if C == bl {
		bm = m.G10
		bn = *(*int32)(unsafe.Add(a, uint32(bm)+44))
		bo = m.T0[bn].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = bo
		goto s
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[29])))
	br = m.Env.PyObject_Format(m, c, bq)
	a = m.M
	s = br
	goto s
K:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	af = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[31])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[32])))
	bv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bu, E, bv)
	a = m.M
	if i == ae {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		f = i
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	f = i
u:
	F = 1152
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[33])))
	j = m.Env.PyUnicode_Concat(m, g, bA)
	a = m.M
	if j == 0 {
		d = g
		e = f
		h = F
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = m.G12
	if bB == bC {
		goto P
	}
	k = f
	an = b + 68
	ao = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	ap = 0
	l = Fn3468(m, k, an, ao, ap)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == ap {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if l == 0 {
		aG = g
		aH = F
		goto q
	}
	n = 0
	Fn3505(m, l, n, n, n)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		d = g
		e = n
		h = F
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	ay = 1152
	if ax == 0 {
		aD = g
		aE = l
		aF = ay
		goto r
	}
	d = g
	e = n
	h = ay
	goto a
O:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto R
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ah, bx)
	a = m.M
	if by == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ai = Fn3476(m, E)
	a = m.M
	if ai == 0 {
		goto p
	}
	f = ai
	goto u
P:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	k = H
	an = b + 64
	ao = 2
	goto Q
M:
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = 1151
	I = 0
	if aB != 0 {
		d = I
		e = I
		h = aC
		goto a
	}
	aD = I
	aE = c
	aF = aC
	goto r
}
func Fn3742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bw = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 45037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125320
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+124861, b)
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
	Fn3457(m, ak+45024, 1155, ak+4472)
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
	Fn3457(m, aO+45024, 1160, aO+4472)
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
	Fn3457(m, aL+45024, aJ, aL+4472)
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
	Fn3457(m, aI+45024, 1159, aI+4472)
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
	bh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[31])))
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[38])))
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
	j = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[34])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[35])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[36])))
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
	aY = Fn3584(m, l3, l1+l2<<2, b+56, C, b+72, l2, A, aX+45037, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 45037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125320
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+124861, b+32)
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
	ap = Fn3476(m, H)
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
	f = Fn3468(m, p, ax, ay, az)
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
	aE = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[39])))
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
func Fn3743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, J, aU, x, y, K, z, aV, aW, aX, aY, L, aZ, a0, a1 int32
	var o, a2, a3, a4, p, N, O, A, P, a5, Q, a6, a7, a8, R, a9 int32
	var S, B, ba, T, bb, q, bc, bd, be, r, U, V, W, bf, c, X int32
	var Y, C, bg, Z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, s int32
	var aa, ab, bs, bt, g, D, ac, ad, ae, af, bu, E, bv, i, ag, ah int32
	var bw, bx, by, ai, f, F, bz, bA, j, bB, bC, G, H, aj, ak, al int32
	var am, k, an, ao, bD, ap, l, t, aq, ar, as, at, au, av, n, aw int32
	var ax, ay, az, aA, aB, aC, I, aD, aE, aF, aG, aH, d, e, h, u int32
	var aI, aJ, aK, aL, aM, aN, aO, v, aP, aQ, w, aR, aS int32
	var bE int64
	_, _ = a4, be
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	bE = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 45037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125320
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, q+124861, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	Fn3457(m, W+45024, 1162, W+4472)
	a = m.M
c:
	m.G0 = b + 96
	return 0
n:
	X = 1166
	Y = 0
	if c != 0 {
		goto A
	}
	d = 0
	e = Y
	h = X
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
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
	if e == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aM = m.G1
	Fn3457(m, aM+45024, h, aM+4472)
	a = m.M
	if d == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
B:
	bf = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	c = bf
	goto n
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	a9 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[28])))
	B = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if T == R {
		goto B
	}
	bb = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	c = bb
	goto n
l:
	if l2 != 1 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	a5 = m.G18
	Q = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Q {
		goto D
	}
	a6 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q + 1
D:
	a7 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	goto j
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	z = 0
	aV = m.G1
	aW = Fn3584(m, l3, l1+l2<<2, b+64, z, b+80, l2, x, aV+45037, z)
	a = m.M
	if aW < z {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aX != 0 {
		goto E
	}
	aY = m.G18
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < L {
		goto F
	}
	aZ = m.G18
	*(*int32)(unsafe.Add(a, uint32(aZ))) = L + 1
F:
	a0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
E:
	if l2 != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 45037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, o+124861, b+32)
	a = m.M
	goto e
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto m
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G27
	if C != bg {
		goto H
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
J:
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
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[40])))
	g = Fn3668(m, b+92, bt)
	a = m.M
	if g != 0 {
		goto K
	}
	d = 0
	e = Y
	h = X
	goto a
p:
	d = g
	e = 0
	h = 1167
	goto a
q:
	d = aG
	e = 0
	h = aH
	goto a
r:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aG = aD
	aH = aF
	goto q
L:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az < 1073741824 {
		goto M
	}
	aA = m.G1
	Fn3457(m, aA+45024, 1166, aA+4472)
	a = m.M
	goto d
H:
	bh = m.G26
	if C != bh {
		goto N
	}
	bi = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = bk
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s == 0 {
		goto L
	}
	goto J
N:
	bl = m.G10
	if C == bl {
		bm = m.G10
		bn = *(*int32)(unsafe.Add(a, uint32(bm)+44))
		bo = m.T0[bn].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = bo
		goto s
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[29])))
	br = m.Env.PyObject_Format(m, c, bq)
	a = m.M
	s = br
	goto s
K:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	af = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[31])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[32])))
	bv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bu, E, bv)
	a = m.M
	if i == ae {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		f = i
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	f = i
u:
	F = 1167
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[33])))
	j = m.Env.PyUnicode_Concat(m, g, bA)
	a = m.M
	if j == 0 {
		d = g
		e = f
		h = F
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = m.G12
	if bB == bC {
		goto P
	}
	k = f
	an = b + 68
	ao = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	ap = 0
	l = Fn3468(m, k, an, ao, ap)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == ap {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if l == 0 {
		aG = g
		aH = F
		goto q
	}
	n = 0
	Fn3505(m, l, n, n, n)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		d = g
		e = n
		h = F
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	ay = 1167
	if ax == 0 {
		aD = g
		aE = l
		aF = ay
		goto r
	}
	d = g
	e = n
	h = ay
	goto a
O:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto R
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ah, bx)
	a = m.M
	if by == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ai = Fn3476(m, E)
	a = m.M
	if ai == 0 {
		goto p
	}
	f = ai
	goto u
P:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	k = H
	an = b + 64
	ao = 2
	goto Q
M:
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = 1166
	I = 0
	if aB != 0 {
		d = I
		e = I
		h = aC
		goto a
	}
	aD = I
	aE = c
	aF = aC
	goto r
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, R, aS, r, S, B, T, C, U, D, aT, aU, E, V, F int32
	var W, s, aV, aW, aX, G, aY, aZ, X, H, I, Y, a0, Z, aa, J int32
	var i, j, a1, a2, a3, a4, ab, c, ac, g, ad, a5, K, a6, n, ae int32
	var af, a7, a8, a9, ag, d, ba, ah, bb, ai, bc, bd, e, t, aj, be int32
	var bf, L, N, ak, al, am, an, k, o, ao, ap, aq, u, ar, as, at int32
	var au, av, aw, bg, bh, bi, ax, bj, bk, ay, az, aA, aB, aC, l, aD int32
	var aE, O, aF, f, aG, bl, v, P, Q, aH, h, w, aI, aJ, x, aK int32
	var aL, p, y, bm, bn, bo, z, aM, aN, A, aO, aP, aQ, q int32
	var bp int64
	_, _ = aX, bo
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto k
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 63853
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+124861, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aQ = m.G1
	Fn3457(m, aQ+63840, 1267, aQ+4472)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 63853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, y+124861, b+32)
	a = m.M
	goto c
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[31])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[43])))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, K, a6)
	a = m.M
	if n == 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		d = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
	d = n
m:
	ba = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[44])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ai == 0 {
		goto C
	}
	bc = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	e = bc
D:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto E
	}
	if 1073741823 < t {
		goto n
	}
	aj = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = m.G12
	if be == bf {
		goto F
	}
	k = 0
	o = e
	ao = b + 68
	ap = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aq = 0
	u = Fn3468(m, o, ao, ap, aq)
	a = m.M
	if k == aq {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if u != 0 {
		goto H
	}
	f = 1277
a:
	aG = m.G1
	Fn3457(m, aG+63840, f, aG+4472)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 0
	P = c
	Q = bl
I:
	if 1073741823 < Q {
		h = v
		goto i
	}
	aH = Q + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	if aH != 0 {
		h = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		q = h
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto e
p:
	X = (2 - l2) & 3
	if X == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 56 + l2<<2
	Y = X
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		p = H
		goto b
	}
	Z = H + 1
	aa = Y + -1
	if aa != 0 {
		H = Z
		I = I + 4
		Y = aa
		goto K
	}
	J = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 56 + J<<2
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		p = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto M
	}
	p = i + 1
	goto b
v:
	G = 0
	aY = m.G1
	aZ = Fn3584(m, l3, S, b+64, G, b+56, l2, r, aY+63853, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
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
	D = 0
	aT = m.G1
	aU = Fn3584(m, l3, S, b+64, D, b+56, l2, r, aT+63853, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
w:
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
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto z
	}
	ab = i + 4
	if ab != 2 {
		i = ab
		j = j + 16
		goto L
	}
	goto f
B:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	a7 = m.G22
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, af, a8)
	a = m.M
	if a9 != 0 {
		goto R
	}
	f = 1277
	goto a
q:
	ag = Fn3476(m, K)
	a = m.M
	if ag != 0 {
		d = ag
		goto m
	}
	f = 1277
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	bd = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	e = bd
	goto D
E:
	O = 1277
	if 1073741823 < t {
		f = O
		goto a
	}
	aF = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = O
	goto a
F:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
S:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
T:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	k = N
	o = L
	ao = b + 64
	ap = 3
	goto G
H:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[45])))
	bi = m.Env.PyObject_HasAttrWithError(m, c, bh)
	a = m.M
	switch bi + 1 {
	case 0:
		f = 1278
		goto a
	case 1:
		goto U
	default:
		l = c
	}
V:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if aD <= 1073741823 {
		goto W
	}
	h = l
	goto i
U:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ay = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if ay == 0 {
		f = 1279
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	l = ay
	goto V
W:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	v = l
	P = l
	Q = aE
	goto I
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, R, aS, r, S, B, T, C, U, D, aT, aU, E, V, F int32
	var W, s, aV, aW, aX, G, aY, aZ, X, H, I, Y, a0, Z, aa, J int32
	var i, j, a1, a2, a3, a4, ab, c, ac, g, ad, a5, K, a6, n, ae int32
	var af, a7, a8, a9, ag, d, ba, ah, bb, ai, bc, bd, e, t, aj, be int32
	var bf, L, N, ak, al, am, an, k, o, ao, ap, aq, u, ar, as, at int32
	var au, av, aw, bg, bh, bi, ax, bj, bk, ay, az, aA, aB, aC, l, aD int32
	var aE, O, aF, f, aG, bl, v, P, Q, aH, h, w, aI, aJ, x, aK int32
	var aL, p, y, bm, bn, bo, z, aM, aN, A, aO, aP, aQ, q int32
	var bp int64
	_, _ = aX, bo
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto k
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+124861, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aQ = m.G1
	Fn3457(m, aQ+68745, 1282, aQ+4472)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 68758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, y+124861, b+32)
	a = m.M
	goto c
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[31])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[43])))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, K, a6)
	a = m.M
	if n == 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		d = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
	d = n
m:
	ba = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[46])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ai == 0 {
		goto C
	}
	bc = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	e = bc
D:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto E
	}
	if 1073741823 < t {
		goto n
	}
	aj = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = m.G12
	if be == bf {
		goto F
	}
	k = 0
	o = e
	ao = b + 68
	ap = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aq = 0
	u = Fn3468(m, o, ao, ap, aq)
	a = m.M
	if k == aq {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if u != 0 {
		goto H
	}
	f = 1292
a:
	aG = m.G1
	Fn3457(m, aG+68745, f, aG+4472)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 0
	P = c
	Q = bl
I:
	if 1073741823 < Q {
		h = v
		goto i
	}
	aH = Q + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	if aH != 0 {
		h = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		q = h
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto e
p:
	X = (2 - l2) & 3
	if X == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 56 + l2<<2
	Y = X
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		p = H
		goto b
	}
	Z = H + 1
	aa = Y + -1
	if aa != 0 {
		H = Z
		I = I + 4
		Y = aa
		goto K
	}
	J = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 56 + J<<2
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		p = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto M
	}
	p = i + 1
	goto b
v:
	G = 0
	aY = m.G1
	aZ = Fn3584(m, l3, S, b+64, G, b+56, l2, r, aY+68758, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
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
	D = 0
	aT = m.G1
	aU = Fn3584(m, l3, S, b+64, D, b+56, l2, r, aT+68758, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
w:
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
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto z
	}
	ab = i + 4
	if ab != 2 {
		i = ab
		j = j + 16
		goto L
	}
	goto f
B:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	a7 = m.G22
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, af, a8)
	a = m.M
	if a9 != 0 {
		goto R
	}
	f = 1292
	goto a
q:
	ag = Fn3476(m, K)
	a = m.M
	if ag != 0 {
		d = ag
		goto m
	}
	f = 1292
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	bd = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	e = bd
	goto D
E:
	O = 1292
	if 1073741823 < t {
		f = O
		goto a
	}
	aF = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = O
	goto a
F:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
S:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
T:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	k = N
	o = L
	ao = b + 64
	ap = 3
	goto G
H:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[45])))
	bi = m.Env.PyObject_HasAttrWithError(m, c, bh)
	a = m.M
	switch bi + 1 {
	case 0:
		f = 1293
		goto a
	case 1:
		goto U
	default:
		l = c
	}
V:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if aD <= 1073741823 {
		goto W
	}
	h = l
	goto i
U:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ay = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if ay == 0 {
		f = 1294
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	l = ay
	goto V
W:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	v = l
	P = l
	Q = aE
	goto I
}
func Fn3884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, K, aS, q, L, z, N, A, O, aT, aU, B, P, C, Q int32
	var r, aV, aW, aX, aY, aZ, R, D, E, S, a0, T, U, F, f, g int32
	var a1, a2, a3, a4, V, W, a5, a6, a7, G, a8, k, X, Y, a9, ba int32
	var bb, Z, d, bc, aa, bd, ab, be, bf, c, ac, ad, ae, bg, H, bh int32
	var l, af, ag, bi, bj, bk, ah, e, bl, ai, bm, aj, bn, bo, h, ak int32
	var al, bp, bq, I, J, am, an, ao, ap, n, i, aq, ar, s, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, t, aD, aE, aF, aG, aH, j int32
	var u, aI, aJ, v, aK, aL, o, w, br, bs, bt, x, aM, aN, y, aO int32
	var aP, aQ, p int32
	var bu int64
	_, _ = aX, bt
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bu = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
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
	L = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 63006
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+124861, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aQ = m.G1
	Fn3790(m, aQ+62994, 43, aQ+1905)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 63006
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, w+124861, b+32)
	a = m.M
	goto c
B:
	o = f + 2
	goto b
C:
	o = f + 3
	goto b
f:
	W = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[49])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[50])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a7, G, a8)
	a = m.M
	if k == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		d = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	d = k
m:
	bc = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[51])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ab == 0 {
		goto E
	}
	be = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = be
F:
	if c == 0 {
		t = d
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[49])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[50])))
	bh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bg, H, bh)
	a = m.M
	if l == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		e = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	e = l
p:
	bl = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[52])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aj == 0 {
		goto H
	}
	bn = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	h = bn
I:
	if h == 0 {
		t = e
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G12
	if bp == bq {
		goto J
	}
	n = c
	i = 0
	aq = b + 64 | 4
	ar = -2147483645
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	s = Fn3820(m, n, aq, ar)
	a = m.M
	if i == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if s == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		j = aA
		goto u
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	j = aC
u:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = j
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		p = j
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = j
	goto e
v:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	S = R
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a0 == 0 {
		o = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto M
	}
	F = T
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 56 + F<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 == 0 {
		o = f
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a2 != 0 {
		goto O
	}
	o = f + 1
	goto b
y:
	aY = m.G1
	aZ = Fn3872(m, l3, L, b+64, b+56, l2, q, aY+63006)
	a = m.M
	if aZ < 0 {
		goto c
	}
	goto v
k:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aT = m.G1
	aU = Fn3872(m, l3, L, b+64, b+56, l2, q, aT+63006)
	a = m.M
	if aU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a4 == 0 {
		goto C
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto N
	}
	goto f
a:
	aH = m.G1
	Fn3790(m, aH+62994, 49, aH+1905)
	a = m.M
	j = 0
	goto u
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto T
	}
	a9 = m.G22
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	Z = Fn3802(m, G)
	a = m.M
	if Z == 0 {
		goto a
	}
	d = Z
	goto m
E:
	bf = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = bf
	goto F
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
n:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if c == 0 {
		goto a
	}
	goto j
G:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto U
	}
	bi = m.G22
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ag, bj)
	a = m.M
	if bk == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ah = Fn3802(m, H)
	a = m.M
	if ah == 0 {
		goto j
	}
	e = ah
	goto p
H:
	bo = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	h = bo
	goto I
J:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
W:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	n = I
	i = J
	aq = b + 64
	ar = 4
	goto K
}
func Fn3885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, K, aS, q, L, z, N, A, O, aT, aU, B, P, C, Q int32
	var r, aV, aW, aX, aY, aZ, R, D, E, S, a0, T, U, F, f, g int32
	var a1, a2, a3, a4, V, W, a5, a6, a7, G, a8, k, X, Y, a9, ba int32
	var bb, Z, d, bc, aa, bd, ab, be, bf, c, ac, ad, ae, bg, H, bh int32
	var l, af, ag, bi, bj, bk, ah, e, bl, ai, bm, aj, bn, bo, h, ak int32
	var al, bp, bq, I, J, am, an, ao, ap, n, i, aq, ar, s, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, t, aD, aE, aF, aG, aH, j int32
	var u, aI, aJ, v, aK, aL, o, w, br, bs, bt, x, aM, aN, y, aO int32
	var aP, aQ, p int32
	var bu int64
	_, _ = aX, bt
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bu = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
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
	L = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 65352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+124861, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aQ = m.G1
	Fn3790(m, aQ+65340, 55, aQ+1905)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 65352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, w+124861, b+32)
	a = m.M
	goto c
B:
	o = f + 2
	goto b
C:
	o = f + 3
	goto b
f:
	W = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[49])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[53])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a7, G, a8)
	a = m.M
	if k == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		d = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	d = k
m:
	bc = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[54])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ab == 0 {
		goto E
	}
	be = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = be
F:
	if c == 0 {
		t = d
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[49])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[53])))
	bh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bg, H, bh)
	a = m.M
	if l == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		e = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	e = l
p:
	bl = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[55])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aj == 0 {
		goto H
	}
	bn = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	h = bn
I:
	if h == 0 {
		t = e
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G12
	if bp == bq {
		goto J
	}
	n = c
	i = 0
	aq = b + 64 | 4
	ar = -2147483645
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	s = Fn3820(m, n, aq, ar)
	a = m.M
	if i == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if s == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		j = aA
		goto u
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	j = aC
u:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = j
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		p = j
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = j
	goto e
v:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	S = R
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a0 == 0 {
		o = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto M
	}
	F = T
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 56 + F<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 == 0 {
		o = f
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a2 != 0 {
		goto O
	}
	o = f + 1
	goto b
y:
	aY = m.G1
	aZ = Fn3872(m, l3, L, b+64, b+56, l2, q, aY+65352)
	a = m.M
	if aZ < 0 {
		goto c
	}
	goto v
k:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aT = m.G1
	aU = Fn3872(m, l3, L, b+64, b+56, l2, q, aT+65352)
	a = m.M
	if aU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a4 == 0 {
		goto C
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto N
	}
	goto f
a:
	aH = m.G1
	Fn3790(m, aH+65340, 60, aH+1905)
	a = m.M
	j = 0
	goto u
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto T
	}
	a9 = m.G22
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	Z = Fn3802(m, G)
	a = m.M
	if Z == 0 {
		goto a
	}
	d = Z
	goto m
E:
	bf = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = bf
	goto F
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
n:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if c == 0 {
		goto a
	}
	goto j
G:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto U
	}
	bi = m.G22
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ag, bj)
	a = m.M
	if bk == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ah = Fn3802(m, H)
	a = m.M
	if ah == 0 {
		goto j
	}
	e = ah
	goto p
H:
	bo = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	h = bo
	goto I
J:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
W:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	n = I
	i = J
	aq = b + 64
	ar = 4
	goto K
}
func Fn4366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, K, aM, t, L, A, N, B, O, aN, aO, C, P, D, Q int32
	var u, aP, aQ, aR, aS, aT, R, E, F, S, aU, T, U, G, l, n int32
	var aV, aW, aX, aY, V, aZ, W, e, d, a0, X, a1, a2, c, Y, a3 int32
	var p, a4, a5, H, a6, a7, a8, a9, g, ba, bb, bc, bd, be, I, Z int32
	var aa, q, ab, ac, v, bf, ad, bg, ae, bh, bi, f, bj, af, bk, ag int32
	var bl, bm, o, bn, bo, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, h, ax, ay, az, aA, aB, J, i, j, aC, aD int32
	var k, w, aE, aF, r, x, bp, bq, br, y, aG, aH, z, aI, aJ, aK int32
	var s int32
	var bs int64
	_, _ = aR, br
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	bs = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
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
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto m
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 55205
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, u+124861, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aK = m.G1
	Fn4121(m, aK+55187, 1455, aK+3506)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 55205
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27635
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+124861, b+32)
	a = m.M
	goto c
B:
	r = l + 2
	goto b
C:
	r = l + 3
	goto b
f:
	aZ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[58])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if X == 0 {
		goto D
	}
	a1 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	c = a1
E:
	Y = 1459
	if c == 0 {
		h = Y
		goto a
	}
	a3 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[59])))
	a4 = m.G5
	if p != a4 {
		goto F
	}
	a5 = m.G5
	if c != a5 {
		goto g
	}
	q = 1
h:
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
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
		goto G
	}
	if 1073741823 < v {
		i = e
		j = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	i = e
	j = d
i:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		k = i
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		k = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		s = k
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		s = k
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		s = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	s = k
	goto e
o:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto H
	}
	E = l2
	F = b + 56 + l2<<2
	S = R
I:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if aU == 0 {
		r = E
		goto b
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto I
	}
	G = T
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = G
	n = b + 56 + G<<2
J:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if aV == 0 {
		r = l
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aW != 0 {
		goto K
	}
	r = l + 1
	goto b
y:
	aS = m.G1
	aT = Fn4214(m, l3, L, b+64, b+56, l2, t, aS+55205)
	a = m.M
	if aT < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aN = m.G1
	aO = Fn4214(m, l3, L, b+64, b+56, l2, t, aN+55205)
	a = m.M
	if aO < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
K:
	aX = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aX == 0 {
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aY == 0 {
		goto C
	}
	V = l + 4
	if V != 2 {
		l = V
		n = n + 16
		goto J
	}
	goto f
D:
	a2 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	c = a2
	goto E
p:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4121(m, aA+55187, az, aA+3506)
	a = m.M
	J = 0
	if aB == J {
		k = J
		goto k
	}
	i = J
	j = aB
	goto i
a:
	ax = m.G1
	Fn4121(m, ax+55187, h, ax+3506)
	a = m.M
	i = 0
	j = d
	goto i
q:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	at = 1462
	if f == 0 {
		h = at
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		h = at
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	aw = 1462
	if av == 0 {
		ay = f
		az = aw
		goto p
	}
	h = aw
	goto a
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		h = Y
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	aq = 1459
	if ap != 0 {
		h = aq
		goto a
	}
	ay = c
	az = aq
	goto p
g:
	g = m.Env.PyObject_RichCompare(m, c, p, int32(2))
	a = m.M
	if g == 0 {
		goto s
	}
	ba = m.G18
	if g == ba {
		goto t
	}
	bb = m.G17
	if g == bb {
		goto t
	}
	bc = m.G5
	if g != bc {
		goto P
	}
t:
	bd = m.G18
	I = base.B2i32(g == bd)
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto u
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if I < 0 {
		goto s
	}
	q = I
	goto h
F:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G10
	if H == a6 {
		goto g
	}
	a7 = m.G26
	if H != a7 {
		goto R
	}
	if c != p {
		goto g
	}
	q = 1
	goto h
R:
	a8 = m.G27
	if H != a8 {
		goto g
	}
	if c == p {
		q = 1
		goto h
	}
	a9 = m.Env.PyUnicode_Equal(m, c, p)
	a = m.M
	q = base.B2i32(a9 != 0)
	goto h
P:
	be = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	I = be
	goto Q
G:
	if 1073741823 < v {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
S:
	bf = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[58])))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ae == 0 {
		goto T
	}
	bh = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	f = bh
U:
	if f == 0 {
		goto q
	}
	bj = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[60])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ag == 0 {
		goto V
	}
	bl = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, af)
	a = m.M
	o = bl
W:
	if o == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ah = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if ah == 0 {
		goto X
	}
	i = ah
	j = d
	goto i
T:
	bi = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	f = bi
	goto U
V:
	bm = m.Env.PyObject_GetAttr(m, d, af)
	a = m.M
	o = bm
	goto W
X:
	h = 1462
	goto a
}
func Fn4982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aX, b, e, D, E, h, F, G, aY, x, y, H, I, J, aZ int32
	var a0, f, K, L, N, O, P, Q, R, S, s, T, d, U, a1, V int32
	var a2, W, a3, t, a4, a5, a6, X, Y, a7, c, Z, aa, a8, z, a9 int32
	var o, ab, ac, ba, bb, bc, ad, g, bd, be, A, B, ae, af, ag, ah int32
	var p, l, ai, aj, n, ak, al, am, an, bf, j, ao, bg, bh, u, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, q, aC, C, aD int32
	var aE, aF, aG, aH, aI, r, aJ, aK, v, aL, aM, aN, aO, aP, aQ, aR int32
	var w, bi, bj, bk, aS, aT, aU, aV, aW, k int32
	var bl int64
	_, _ = a6, bk
	i = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == i {
		k = i
		goto b
	}
	D = 1
	if D < l2 {
		goto z
	}
	E = D
A:
	h = m.Env.PyTuple_FromArray(m, l1+4, E+-1)
	a = m.M
	if h != 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		k = i
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G == 0 {
		aR = i
		goto i
	}
	k = i
b:
	m.G0 = b + 80
	return k
a:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aW = m.G1
	Fn4890(m, aW+88351, 118, aW+2233)
	a = m.M
	k = i
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125320
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, w+124861, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = aR
	goto b
B:
	aY = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto m
	}
	if l2 == 0 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
C:
	I = 1
	if l2 < I {
		goto E
	}
	J = I
F:
	aZ = m.G1
	a0 = Fn4968(m, l3, l1+l2<<2, b+64, e, b+60, J, x, aZ+94045, 1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a0 < 0 {
		goto G
	}
	if 0 < l2 {
		d = f
		goto d
	}
	K = (1 - l2) & 7
	if K == 0 {
		Q = l2
		goto H
	}
	L = l2
	N = K
I:
	if f == 0 {
		goto l
	}
	O = L + 1
	P = N + -1
	if P != 0 {
		L = O
		N = P
		goto I
	}
	Q = O
H:
	if uint32(l2+6) < 7 {
		d = f
		goto d
	}
	R = Q + -1
J:
	if f == 0 {
		goto l
	}
	S = R + 8
	if S != 0 {
		R = S
		goto J
	}
	d = f
d:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
K:
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[63])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto L
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	c = a3
M:
	if c == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
N:
	aa = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[64])))
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[65])))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a8, z, a9)
	a = m.M
	if o == 0 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		g = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	g = o
n:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	be = m.G12
	if bd == be {
		goto P
	}
	p = g
	l = 0
	ai = b + 68
	aj = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	n = Fn4889(m, p, ai, aj)
	a = m.M
	if l == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bf = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[66])))
	if j == 0 {
		q = n
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
R:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[67])))
	u = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483646), j)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if u == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		r = az
		goto v
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	r = aB
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		k = r
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		k = r
		goto b
	}
	aR = r
	goto i
z:
	E = l2
	goto A
L:
	a7 = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	c = a7
	goto M
G:
	if f == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+124861, b)
	a = m.M
	goto a
m:
	if l2 < 1 {
		goto S
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	d = s
	goto d
E:
	J = l2
	goto F
c:
	aI = m.G1
	Fn4890(m, aI+88351, 121, aI+2233)
	a = m.M
	r = 0
	goto v
p:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto h
	}
	C = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		aE = C
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD
U:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if q == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
f:
	q = 0
	goto p
O:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto V
	}
	ba = m.G22
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ac, bb)
	a = m.M
	if bc == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ad = Fn4892(m, z)
	a = m.M
	if ad == 0 {
		goto f
	}
	g = ad
	goto n
P:
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
W:
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto y
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	p = A
	l = B
	ai = b + 64
	aj = 3
	goto Q
}
func Fn5174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bs = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 61253
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 125320
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, w+124861, b)
	a = m.M
b:
	T = m.G1
	Fn5020(m, T+61222, 762, T+1555)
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
	Fn5020(m, aP+61222, c, aP+1555)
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
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[71])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[70])))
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
	aV = Fn5123(m, l3, l1+l2<<2, b+64, b+60, l2, C, aU+61253)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 61253
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125320
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+124861, b+32)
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
	S = Fn5023(m, E)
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
	f = Fn5014(m, s, az, aA)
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
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[71])))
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[72])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[69])))
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[73])))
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
	ap = Fn5023(m, G)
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72])))
	aJ = Fn5014(m, br, b+68, -2147483647)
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
func Fn5368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aK, b, aL, B, C, L, aM, aN, i, r, aO, aP, aQ, s, N int32
	var D, O, aR, E, aS, l, P, t, aT, aU, aV, Q, R, S, aW, aX int32
	var aY, T, e, aZ, U, a0, V, a1, a2, d, u, W, a3, a4, n, a5 int32
	var a6, F, G, X, Y, Z, aa, k, o, ab, ac, c, ad, ae, af, ag int32
	var ah, ai, aj, ak, a7, a8, f, al, am, a9, ba, bb, bc, an, ao, ap int32
	var aq, ar, as, at, au, av, H, bd, aw, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, v, j, bp, bq, w, ax, ay, az, aA, g, aB, aC int32
	var x, y, aD, aE, p, aF, br, z, I, J, aG, h, A, aH, aI, aJ int32
	var q int32
	var bs int64
	_, _ = aQ, aV
	K = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aL = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == K {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 25048
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, t+124861, b)
	a = m.M
a:
	aJ = m.G1
	Fn5316(m, aJ+25012, 51, aJ+3034)
	a = m.M
	q = 0
e:
	m.G0 = b + 64
	return q
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		q = h
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		q = h
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = h
	goto e
l:
	if 1073741823 < I {
		h = z
		goto c
	}
	aG = I + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		h = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	h = z
	goto c
d:
	aF = m.G1
	Fn5316(m, aF+25012, p, aF+3034)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 0
	I = br
	J = c
	goto l
m:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		p = x
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		p = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = x
	goto d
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
	if at != 0 {
		goto C
	}
	g = c
f:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		h = g
		goto c
	}
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	z = g
	I = aC
	J = g
	goto l
p:
	h = 0
	goto c
D:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	as = m.G1
	Fn5316(m, as+25012, 53, as+3034)
	a = m.M
	goto p
b:
	ap = m.G1
	Fn5316(m, ap+25012, 53, ap+3034)
	a = m.M
	goto p
g:
	aZ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[77])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if V == 0 {
		goto E
	}
	a1 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	d = a1
F:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto G
	}
	if 1073741823 < u {
		goto r
	}
	W = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[78])))
	n = m.Env.PyUnicode_Join(m, a4, D)
	a = m.M
	if n == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G12
	if a5 == a6 {
		goto H
	}
	k = 0
	o = d
	ab = b + 60
	ac = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = Fn5319(m, o, ab, ac)
	a = m.M
	if k == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if c == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
J:
	ak = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a8, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if f != 0 {
		goto K
	}
	p = 54
	goto d
L:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto M
	}
	aW = m.G22
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, S, aX)
	a = m.M
	if aY == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	T = Fn5318(m, E)
	a = m.M
	if T == 0 {
		goto b
	}
	e = T
	goto g
N:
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
i:
	O = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[75])))
	E = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[76])))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aR, E, aS)
	a = m.M
	if l == 0 {
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	e = l
	goto g
j:
	if l2 != 1 {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	D = s
	goto i
k:
	aM = m.G1
	aN = Fn5357(m, l3, l1+l2<<2, b+56, b+52, l2, B, aM+25048)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto N
	}
	if l2 != 0 {
		D = i
		goto i
	}
	if i != 0 {
		D = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 25048
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125320
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, r+124861, b+32)
	a = m.M
	goto a
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
E:
	a2 = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	d = a2
	goto F
G:
	if 1073741823 < u {
		goto b
	}
	ao = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
H:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto v
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	k = G
	o = F
	ab = b + 56
	ac = 2
	goto I
K:
	a9 = m.G18
	if f == a9 {
		goto w
	}
	ba = m.G17
	if f == ba {
		goto w
	}
	bb = m.G5
	if f != bb {
		goto S
	}
w:
	bc = m.G18
	at = base.B2i32(f == bc)
	goto n
S:
	an = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= an {
		at = an
		goto n
	}
	x = 54
	y = f
	goto m
C:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G27
	if H != bd {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		j = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	j = c
x:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[81])))
	w = m.Env.PyUnicode_Concat(m, bq, j)
	a = m.M
	if w != 0 {
		goto U
	}
	x = 58
	y = j
	goto m
T:
	be = m.G26
	if H != be {
		goto V
	}
	bf = m.G26
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = bh
y:
	if v != 0 {
		j = v
		goto x
	}
	p = 58
	goto d
V:
	bi = m.G10
	if H == bi {
		bj = m.G10
		bk = *(*int32)(unsafe.Add(a, uint32(bj)+44))
		bl = m.T0[bk].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		v = bl
		goto y
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[82])))
	bo = m.Env.PyObject_Format(m, c, bn)
	a = m.M
	v = bo
	goto y
U:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		g = w
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		g = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = w
	goto f
}
func Fn6039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 61835
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+124861, b)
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
	Fn5700(m, aS+61784, 1025, aS+3818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 61835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+124861, b+32)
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
	ad = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[85])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[86])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[87])))
	bg = m.G5
	f = 1028
	g = Fn5681(m, bf)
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
	bj = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	l = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[90])))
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
	Fn5650(m, k)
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
	Fn5735(m, q, O, O, O)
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
	Fn5700(m, aI+61784, e, aI+3818)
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
	a1 = Fn5903(m, l3, S, b+64, b+56, l2, t, a0+61835)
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
	aW = Fn5903(m, l3, S, b+64, b+56, l2, t, aV+61835)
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
func Fn6086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, J, aN, q, K, z, L, A, N, aO, aP, B, O, C, P int32
	var r, aQ, aR, aS, aT, aU, Q, D, E, R, aV, S, T, F, g, h int32
	var aW, aX, aY, aZ, U, a0, c, V, a1, a2, j, W, X, Y, a3, G int32
	var a4, k, Z, aa, a5, a6, a7, ab, e, a8, ac, a9, ad, ba, bb, d int32
	var s, ae, af, bc, bd, l, ag, ah, be, bf, H, I, ai, aj, ak, al int32
	var n, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var t, aA, aB, aC, f, u, aD, aE, v, aF, aG, o, w, bg, bh, bi int32
	var x, aH, aI, y, aJ, aK, aL, p int32
	var bj int64
	_, _ = aS, bi
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bj = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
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
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 83795
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+124861, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aL = m.G1
	Fn5700(m, aL+83744, 1921, aL+3818)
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
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 83795
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+124861, b+32)
	a = m.M
	goto c
y:
	o = g + 2
	goto b
z:
	o = g + 3
	goto b
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, a2, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if j == 0 {
		goto B
	}
	Y = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[94])))
	G = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[95])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, G, a4)
	a = m.M
	if k == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		e = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	e = k
n:
	a8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[96])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ad == 0 {
		goto D
	}
	ba = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	d = ba
E:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto F
	}
	if 1073741823 < s {
		goto o
	}
	ae = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), int32(0))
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
	if l == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G12
	if be == bf {
		goto I
	}
	n = d
	am = b + 60
	i = 0
	an = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ao = Fn5687(m, n, am, an)
	a = m.M
	if i == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if ao == 0 {
		goto a
	}
	t = ao
K:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		f = t
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		f = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = f
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		p = f
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto e
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
M:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV == 0 {
		o = D
		goto b
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto M
	}
	F = S
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = F
	h = b + 72 + F<<2
N:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW == 0 {
		o = g
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aX != 0 {
		goto O
	}
	o = g + 1
	goto b
v:
	aT = m.G1
	aU = Fn5903(m, l3, K, b+56, b+72, l2, q, aT+83795)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aO = m.G1
	aP = Fn5903(m, l3, K, b+56, b+72, l2, q, aO+83795)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
O:
	aY = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aZ == 0 {
		goto z
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto N
	}
	goto f
B:
	aC = m.G1
	Fn5700(m, aC+83744, 1923, aC+3818)
	a = m.M
	f = 0
	goto i
a:
	az = m.G1
	Fn5700(m, az+83744, 1925, az+3818)
	a = m.M
	t = 0
	goto K
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto T
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, aa, a6)
	a = m.M
	if a7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ab = Fn5703(m, G)
	a = m.M
	if ab == 0 {
		goto a
	}
	e = ab
	goto n
D:
	bb = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	d = bb
	goto E
t:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto a
H:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	ay = d
	goto t
F:
	if 1073741823 < s {
		goto a
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av == 0 {
		ay = e
		goto t
	}
	goto a
I:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
V:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	n = H
	am = b + 56
	i = I
	an = 2
	goto J
}
func Fn8272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aP, b, O, q, P, y, Q, z, R, A, S, aQ, aR, B, T int32
	var C, U, D, V, r, aS, aT, aU, aV, aW, W, X, E, F, aX, G int32
	var H, h, i, aY, aZ, a0, a1, Y, a2, Z, n, j, e, a3, aa, a4 int32
	var a5, ab, ac, f, a6, a7, a8, ad, ae, af, s, I, a9, ba, bb, ag int32
	var ah, bc, bd, c, ai, aj, k, J, ak, K, al, be, g, am, bf, bg int32
	var t, an, ao, ap, aq, ar, as, at, au, av, aw, ax, L, ay, az, aA int32
	var d, aB, l, aC, aD, aE, aF, aG, aH, o, u, bh, bi, bj, v, aI int32
	var aJ, w, aK, aL, x, aM, aN, aO, p int32
	var bk, bl int64
	_, _ = aU, bj
	N = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == N {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto j
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, r+124861, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aO = m.G1
	Fn8221(m, aO+92106, 113, aO+1717)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+124861, b+32)
	a = m.M
	goto c
y:
	o = i + 2
	goto b
z:
	o = i + 3
	goto b
A:
	o = l2 + F
	goto b
f:
	a2 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[100])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if aa == 0 {
		goto B
	}
	a4 = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, e, Z, j)
	a = m.M
	ab = a4
C:
	ac = 0
	if ac <= ab {
		goto D
	}
	d = 114
a:
	aB = m.G1
	Fn8221(m, aB+92106, d, aB+1717)
	a = m.M
	l = ac
m:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if j == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if n == 0 {
		p = l
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		p = l
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		p = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = l
	goto e
o:
	W = 3
	X = l2 & W
	if X == W {
		H = l2
		goto E
	}
	E = b + 80 + l2<<2
	F = 0
F:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if aX == 0 {
		goto A
	}
	G = F + 1
	if X^G != 3 {
		E = E + 4
		F = G
		goto F
	}
	H = l2 + G
E:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + H<<2
	i = H
G:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY == 0 {
		o = i
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aZ != 0 {
		goto H
	}
	o = i + 1
	goto b
v:
	aV = m.G1
	aW = Fn8266(m, l3, P, b+64, b+80, l2, q, aV+94045)
	a = m.M
	if aW < 0 {
		goto c
	}
	goto o
j:
	if l2 != 3 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aQ = m.G1
	aR = Fn8266(m, l3, P, b+64, b+80, l2, q, aQ+94045)
	a = m.M
	if aR < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto k
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto l
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a0 == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a1 == 0 {
		goto z
	}
	Y = i + 4
	if Y != 3 {
		h = h + 16
		i = Y
		goto G
	}
	goto f
B:
	a5 = m.Env.PyObject_SetAttr(m, e, Z, j)
	a = m.M
	ab = a5
	goto C
D:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		a6 = m.G1
		a7 = m.G6
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
		m.Env.PyErr_SetString(m, a8, a6+51400)
		a = m.M
		d = 115
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ae = b + 68
	af = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[101])))
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[102])))
	if I != a9 {
		goto P
	}
	ag = 24
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(s+ag)))
	if ah == 0 {
		goto p
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, ae, -2147483646, 0)
	a = m.M
	c = bc
R:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	k = 115
	if c == 0 {
		d = k
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		K = J
		goto S
	}
	ak = J + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	K = ak
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	al = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	g = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[104])))
	if g == 0 {
		goto T
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
U:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[105])))
	t = m.Env.PyObject_VectorcallMethod(m, bg, b+64, int32(-2147483647), g)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if t == 0 {
		d = k
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		l = av
		goto m
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	l = ax
	goto m
p:
	bd = m.Env.PyObject_VectorcallDict(m, s, ae, int32(-2147483646), int32(0))
	a = m.M
	c = bd
	goto R
P:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if ba&8 == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ag = bb
	goto Q
T:
	if 1073741823 < K {
		d = k
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		az = L
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		d = k
		goto a
	}
	az = ay
V:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto a
}
func Fn8381(m *base.Module, l0 int32) {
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
	if a6 != a4+4494 {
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
func Fn8496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bP = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 12016
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 125320
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, D+124861, b)
	a = m.M
a:
	a2 = m.G1
	Fn8325(m, a2+11990, 978, a2+2515)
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
	Fn8325(m, aZ+11990, z, aZ+2515)
	a = m.M
	t = 0
	goto e
D:
	bd = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[107])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[107])))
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
	a6 = Fn8451(m, l3, l1+l2<<2, b+64, Q, b+76, l2, O, a5+12016, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 12016
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125320
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, B+124861, b+32)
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
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[108])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[108])))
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
	br = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[109])))
	R = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[110])))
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
	Fn8281(m, v)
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
	aq = Fn8328(m, R)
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
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[111])))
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
	bF = Fn8348(m, aC, bE)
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
func Fn9071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, K, aN, p, L, z, N, A, O, aO, aP, B, P, C, Q int32
	var q, aQ, aR, aS, aT, aU, R, D, E, S, aV, T, U, F, h, i int32
	var aW, aX, aY, aZ, V, W, a0, a1, G, a2, k, X, Y, a3, a4, a5 int32
	var Z, d, a6, aa, a7, ab, a8, a9, e, r, ac, ba, bb, H, I, ad int32
	var ae, af, ag, l, ah, j, ai, aj, bc, bd, f, ak, al, am, an, be int32
	var ao, bf, ap, bg, bh, c, s, aq, bi, ar, bj, as, bk, bl, at, bm int32
	var bn, bo, bp, au, av, t, aw, ax, ay, az, aA, aB, J, aC, g, u int32
	var aD, aE, v, aF, aG, n, w, bq, br, bs, x, aH, aI, y, aJ, aK int32
	var aL, o int32
	var bt int64
	_, _ = aS, bs
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	bt = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 64290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+124861, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aL = m.G1
	Fn8765(m, aL+64250, 2415, aL+3787)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 64290
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, w+124861, b+32)
	a = m.M
	goto c
y:
	n = h + 2
	goto b
z:
	n = h + 3
	goto b
f:
	W = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[114])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[115])))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a1, G, a2)
	a = m.M
	if k == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	d = k
n:
	a6 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[116])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ab == 0 {
		goto B
	}
	a8 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	e = a8
C:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto D
	}
	if 1073741823 < r {
		goto o
	}
	ac = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G12
	if ba == bb {
		goto E
	}
	l = e
	ah = b + 64 | 4
	j = 0
	ai = -2147483645
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	aj = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	f = Fn8758(m, l, ah, ai)
	a = m.M
	if j == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if f == 0 {
		goto a
	}
	be = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[119])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ap == 0 {
		goto G
	}
	bg = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	c = bg
H:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto I
	}
	if 1073741823 < s {
		goto q
	}
	aq = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	bi = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[120])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bj)+64))
	if as == 0 {
		goto J
	}
	bk = m.G1
	bl = m.Env.Py_EnterRecursiveCall(m, bk+12782)
	a = m.M
	if bl != 0 {
		goto i
	}
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at != 0 {
		t = at
		goto r
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm != 0 {
		goto i
	}
	bn = m.G1
	bo = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.Env.PyErr_SetString(m, bp, bn+51519)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto a
	}
	J = c
s:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a:
	aC = m.G1
	Fn8765(m, aC+64250, 2424, aC+3787)
	a = m.M
	g = 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = g
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		o = g
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = g
	goto e
t:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto K
	}
	D = l2
	E = b + 56 + l2<<2
	S = R
L:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV == 0 {
		n = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto L
	}
	F = T
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = F
	i = b + 56 + F<<2
M:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if aW == 0 {
		n = h
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aX != 0 {
		goto N
	}
	n = h + 1
	goto b
v:
	aT = m.G1
	aU = Fn8903(m, l3, L, b+64, b+56, l2, p, aT+64290)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aO = m.G1
	aP = Fn8903(m, l3, L, b+64, b+56, l2, p, aO+64290)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
N:
	aY = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aZ == 0 {
		goto z
	}
	V = h + 4
	if V != 2 {
		h = V
		i = i + 16
		goto M
	}
	goto f
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto S
	}
	a3 = m.G22
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, Y, a4)
	a = m.M
	if a5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	Z = Fn8768(m, G)
	a = m.M
	if Z == 0 {
		goto a
	}
	d = Z
	goto n
B:
	a9 = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	e = a9
	goto C
D:
	if 1073741823 < r {
		goto a
	}
	az = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto a
	}
	J = d
	goto s
E:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
T:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
U:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	l = H
	ah = b + 64
	j = I
	ai = 4
	goto F
G:
	bh = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	c = bh
	goto H
I:
	if 1073741823 < s {
		goto a
	}
	ay = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay == 0 {
		J = f
		goto s
	}
	goto a
r:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		g = t
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		g = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = t
	goto j
J:
	au = 0
	av = m.Env.PyObject_Call(m, c, ar, au)
	a = m.M
	if av == au {
		goto i
	}
	t = av
	goto r
}
func Fn9083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	br = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[122])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 79523
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, q+124861, b)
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
	Fn8765(m, aP+79483, 2665, aP+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 79523
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27635
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, v+124861, b+32)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114])))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[123])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[124])))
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
	Fn8765(m, aC+79483, 2666, aC+3787)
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
	aX = Fn8903(m, l3, R, b+64, b+80, l2, p, aW+79523)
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
	aS = Fn8903(m, l3, R, b+64, b+80, l2, p, aR+79523)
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
	ae = Fn8768(m, J)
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
	n = Fn8758(m, l, ar, as)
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
	Fn8800(m, n, O, O, O)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[125])))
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
func Fn9085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aP, b, R, n, S, B, T, C, U, D, V, aQ, aR, E, W int32
	var F, X, G, Y, o, aS, aT, aU, aV, aW, Z, aa, H, I, aX, J int32
	var K, i, j, aY, aZ, a0, a1, ab, a2, ac, f, d, L, a3, ad, a4 int32
	var a5, g, ae, N, af, ag, ah, ai, aj, ak, O, a6, al, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, p, am, an, c, P, bi, ao, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, q, e, ap, bu, bv, aq int32
	var bw, bx, ar, as, at, au, av, aw, r, s, t, ax, ay, az, aA, aB int32
	var h, u, aC, aD, v, aE, aF, w, aG, aH, k, x, by, bz, bA, y int32
	var aI, aJ, z, aK, aL, A, aM, aN, aO, l int32
	var bB, bC int64
	_, _ = aU, bA
	Q = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	R = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	if l3 == Q {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto m
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66792
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, o+124861, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aO = m.G1
	Fn8765(m, aO+66752, 2674, aO+3787)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 66792
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27635
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, x+124861, b+32)
	a = m.M
	goto b
z:
	k = j + 2
	goto a
A:
	k = j + 3
	goto a
B:
	k = l2 + I
	goto a
e:
	a2 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[128])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ad == 0 {
		goto C
	}
	a4 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, L, ac)
	a = m.M
	g = a4
D:
	ae = 2691
	if g != 0 {
		goto E
	}
	am = ae
	an = 0
F:
	r = 0
	s = am
	t = an
h:
	Fn8733(m, r)
	a = m.M
	Fn8733(m, t)
	a = m.M
	ax = m.G1
	Fn8765(m, ax+66752, s, ax+3787)
	a = m.M
	h = 0
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		l = h
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		l = h
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = h
	goto d
p:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		K = l2
		goto G
	}
	H = b + 64 + l2<<2
	I = 0
H:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if aX == 0 {
		goto B
	}
	J = I + 1
	if aa^J != 3 {
		H = H + 4
		I = J
		goto H
	}
	K = l2 + J
G:
	if uint32(l2) < 3 {
		goto e
	}
	i = b + 64 + K<<2
	j = K
I:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if aY == 0 {
		k = j
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aZ != 0 {
		goto J
	}
	k = j + 1
	goto a
w:
	aV = m.G1
	aW = Fn8903(m, l3, S, b+80, b+64, l2, n, aV+66792)
	a = m.M
	if aW < 0 {
		goto b
	}
	goto p
m:
	if l2 != 3 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	aQ = m.G1
	aR = Fn8903(m, l3, S, b+80, b+64, l2, n, aQ+66792)
	a = m.M
	if aR < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto n
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto o
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a0 == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a1 == 0 {
		goto A
	}
	ab = j + 4
	if ab != 3 {
		i = i + 16
		j = ab
		goto I
	}
	goto e
C:
	a5 = m.Env.PyObject_GetAttr(m, L, ac)
	a = m.M
	g = a5
	goto D
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	h = aw
	goto i
l:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G27
	if P != bi {
		goto R
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		e = d
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	e = d
s:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = 25
	at = 31
	au = 2
	av = 7
	aw = Fn8938(m, b+80, 4, bw+bx+3, ar<<(uint(as)%32)>>(uint(at)%32)+int32(uint32(ar)>>(uint(au)%32))&av|(aq<<(uint(as)%32)>>(uint(at)%32)+int32(uint32(aq)>>(uint(au)%32))&av))
	a = m.M
	if aw != 0 {
		goto Q
	}
	r = c
	s = 2693
	t = e
	goto h
E:
	N = 0
	af = m.Env.PySequence_Contains(m, g, d)
	a = m.M
	if !(N <= af) {
		r = g
		s = ae
		t = N
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if af != 1 {
		goto S
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		h = ai
		goto i
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	h = ak
	goto i
S:
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = m.G27
	if O != a6 {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		c = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	c = f
	goto l
T:
	a7 = m.G26
	if O != a7 {
		goto U
	}
	a8 = m.G26
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	p = ba
u:
	if p != 0 {
		c = p
		goto l
	}
	am = 2693
	an = 0
	goto F
U:
	bb = m.G10
	if O == bb {
		bc = m.G10
		bd = *(*int32)(unsafe.Add(a, uint32(bc)+44))
		be = m.T0[bd].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		p = be
		goto u
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[125])))
	bh = m.Env.PyObject_Format(m, f, bg)
	a = m.M
	p = bh
	goto u
R:
	bj = m.G26
	if P != bj {
		goto V
	}
	bk = m.G26
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+44))
	bm = m.T0[bl].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	q = bm
v:
	if q != 0 {
		e = q
		goto s
	}
	r = c
	s = 2693
	t = N
	goto h
V:
	bn = m.G10
	if P == bn {
		bo = m.G10
		bp = *(*int32)(unsafe.Add(a, uint32(bo)+44))
		bq = m.T0[bp].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		q = bq
		goto v
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[125])))
	bt = m.Env.PyObject_Format(m, d, bs)
	a = m.M
	q = bt
	goto v
}
func Fn10227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aS, b, z, k, R, A, S, B, T, C, U, D, V, E, W int32
	var aT, aU, F, X, G, Y, H, Z, I, aa, J, ab, l, aV, aW, aX int32
	var aY, aZ, ac, K, ad, L, a0, ae, af, N, d, e, a1, a2, a3, a4 int32
	var ag, ah, n, ai, a5, a6, a7, aj, a8, c, a9, ba, bb, bc, O, P int32
	var ak, al, am, an, ao, g, f, ap, aq, ar, as, at, au, av, h, o int32
	var aw, ax, p, ay, az, q, aA, aB, r, aC, aD, s, aE, aF, i, t int32
	var bd, be, bf, u, aG, aH, v, aI, aJ, w, aK, aL, x, aM, aN, y int32
	var aO, aP, aQ, j int32
	var aR, bg, bh, bi int64
	_, _, _ = aX, a7, bf
	Q = 0
	aS = m.G0
	b = aS - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	z = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	if l3 == Q {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto o
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 113703
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, l+124861, b+16)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn10060(m, aQ+113452, 304, aQ+1596)
	a = m.M
	j = 0
d:
	m.G0 = b + 144
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 113703
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 27635
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, t+124861, b+48)
	a = m.M
	goto b
z:
	i = e + 2
	goto a
A:
	i = e + 3
	goto a
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if n != 0 {
		goto B
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 39035
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, ai+62705, b)
	a = m.M
C:
	av = m.G1
	Fn10060(m, av+113452, 304, av+1596)
	a = m.M
	h = 0
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if q == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if r == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		j = h
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		j = h
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = h
	goto d
t:
	ac = (1 - l2) & 3
	if ac == 0 {
		N = l2
		goto E
	}
	K = b + 112 + l2<<2
	ad = ac
	L = l2
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a0 == 0 {
		i = L
		goto a
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		K = K + 4
		ad = af
		L = ae
		goto F
	}
	N = ae
E:
	if uint32(l2+-2) < 3 {
		goto e
	}
	d = b + 112 + N<<2
	e = N
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 == 0 {
		i = e
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a2 != 0 {
		goto H
	}
	i = e + 1
	goto a
w:
	aY = m.G1
	aZ = Fn10181(m, l3, R, b+80, b+112, l2, k, aY+113703)
	a = m.M
	if aZ < 0 {
		goto b
	}
	goto t
o:
	if l2 != 5 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aT = m.G1
	aU = Fn10181(m, l3, R, b+80, b+112, l2, k, aT+113703)
	a = m.M
	if aU < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto t
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	goto q
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	goto r
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	goto s
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a4 == 0 {
		goto A
	}
	ag = e + 4
	if ag != 5 {
		d = d + 16
		e = ag
		goto G
	}
	goto e
B:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		c = n
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c = a8
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G12
	if bb == bc {
		goto T
	}
	ao = b + 84
	g = c
	f = 0
	ap = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aq = Fn10059(m, g, ao, ap)
	a = m.M
	if f == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if aq != 0 {
		h = aq
		goto D
	}
	goto C
T:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ao = b + 80
	g = O
	f = P
	ap = 3
	goto U
}
func Fn11350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, O, aV, D, E, P, aW, aX, Q, aY, t, R, F, aZ, u int32
	var a0, a1, a2, v, S, T, G, U, a3, w, V, H, W, o, a4, I int32
	var a5, p, X, x, a6, a7, a8, y, Y, Z, aa, ab, a9, ba, bb, ac int32
	var g, bc, ad, bd, ae, be, bf, c, af, ag, ah, ai, J, bg, bh, d int32
	var aj, ak, al, bi, K, bj, q, am, an, bk, bl, bm, ao, e, bn, bo int32
	var L, N, ap, aq, ar, as, h, f, at, au, bp, l, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, j, i, k, aJ, aK, z int32
	var A, aL, aM, n, aN, aO, aP, r, B, aQ, aR, C, aS, aT, s int32
	var bq int64
	_, _ = a2, a8
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	bq = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 47433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125320
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, x+124861, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	aa = m.G1
	Fn11235(m, aa+47368, 67, aa+1772)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		s = r
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		s = r
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		s = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = r
	goto d
a:
	aP = m.G1
	Fn11235(m, aP+47368, 68, aP+1772)
	a = m.M
	r = 0
	goto n
h:
	bc = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[139])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ae == 0 {
		goto A
	}
	be = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	c = be
B:
	if c != 0 {
		goto C
	}
	af = 0
	j = af
	i = g
	k = af
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if k == 0 {
		n = j
		goto i
	}
	z = j
	A = k
D:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		n = z
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		n = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = z
i:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto F
	}
	a9 = m.G22
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ab, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	ac = Fn11238(m, I)
	a = m.M
	if ac == 0 {
		goto a
	}
	g = ac
	goto h
j:
	W = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[137])))
	I = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[138])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if p == 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		g = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
	g = p
	goto h
l:
	if l2 != 1 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a3 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[136])))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	H = w
	goto j
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
m:
	aW = m.G1
	aX = Fn11337(m, l3, l1+l2<<2, b+64, b+56, l2, D, aW+47433)
	a = m.M
	if aX < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q != 0 {
		F = Q
		goto I
	}
	aY = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[136])))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	F = t
I:
	if l2 != 0 {
		H = F
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ != 0 {
		H = F
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 47433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125320
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+124861, b+32)
	a = m.M
	goto e
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	goto m
A:
	bf = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	c = bf
	goto B
C:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
L:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	d = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), J)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if d == 0 {
		z = J
		A = c
		goto D
	}
	al = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[137])))
	K = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[141])))
	bj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bi, K, bj)
	a = m.M
	if q == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		e = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	e = q
r:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G12
	if bn == bo {
		goto N
	}
	h = c
	f = 0
	at = b + 64 | 4
	au = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bp = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[142])))
	if l == 0 {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
Q:
	aw = m.Env.PyObject_Vectorcall(m, h, at, au, l)
	a = m.M
	if f == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aw == 0 {
		goto a
	}
	r = aw
	goto n
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	bk = m.G22
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, an, bl)
	a = m.M
	if bm != 0 {
		goto R
	}
	j = 0
	i = d
	k = c
	goto b
w:
	ao = Fn11238(m, K)
	a = m.M
	if ao != 0 {
		e = ao
		goto r
	}
	j = 0
	i = d
	k = c
	goto b
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
N:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
S:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
T:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto x
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	h = L
	f = N
	at = b + 64
	au = 2
	goto O
P:
	if f == 0 {
		j = e
		i = d
		k = h
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		j = e
		i = d
		k = h
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		j = e
		i = d
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	i = d
	k = h
	goto b
}
func Fn11361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aQ, b, aR, I, J, O, aS, aT, j, y, aU, aV, aW, z, P int32
	var e, Q, aX, aY, R, aZ, a0, A, a1, a2, a3, S, T, a4, k, U int32
	var a5, a6, d, V, W, X, Y, a7, a8, c, Z, aa, a9, ba, bb, bc int32
	var ab, ac, ad, B, ae, bd, af, ag, n, be, bf, ah, ai, aj, ak, al int32
	var am, l, an, bg, s, bh, bi, bj, bk, bl, f, ao, ap, bm, bn, aq int32
	var bo, bp, bq, t, C, ar, as, at, u, au, br, bs, bt, av, o, aw int32
	var ax, bu, bv, p, ay, az, D, aA, aB, v, aC, aD, aE, bw, E, K int32
	var aF, aG, aH, aI, L, F, G, bx, q, r, w, aJ, g, h, aK, aL int32
	var i, H, aM, aN, aO, x int32
	var by, aP int64
	_, _, _, _ = aW, a3, be, bt
	N = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aR = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == N {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 5312
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 125320
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, A+124861, b)
	a = m.M
a:
	aO = m.G1
	Fn11235(m, aO+5285, 90, aO+1772)
	a = m.M
	x = 0
b:
	m.G0 = b + 64
	return x
m:
	if k != 0 {
		goto y
	}
	U = m.G1
	Fn11235(m, U+5285, 91, U+1772)
	a = m.M
	i = 0
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == 0 {
		x = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		x = i
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN != 0 {
		x = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = i
	goto b
z:
	a4 = m.Env.PyObject_GetItem(m, e, R)
	a = m.M
	k = a4
	goto m
A:
	if j == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G16
	aY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[144])))
	if Q == aX {
		goto B
	}
	aZ = m.G35
	if Q != aZ {
		goto z
	}
B:
	a0 = Fn11357(m, e, R)
	a = m.M
	k = a0
	goto m
k:
	if l2 != 1 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	e = z
	goto f
l:
	aS = m.G1
	aT = Fn11337(m, l3, l1+l2<<2, b+56, b+52, l2, I, aS+5312)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT < 0 {
		goto A
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 5312
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125320
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, y+124861, b+32)
	a = m.M
	goto a
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto l
y:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[145])))
	d = m.Env.PyNumber_Add(m, a6, k)
	a = m.M
	if d != 0 {
		goto E
	}
	E = k
	K = 0
	aF = 91
F:
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	aI = m.G1
	Fn11235(m, aI+5285, aF, aI+1772)
	a = m.M
	L = 0
	if d == L {
		g = L
		h = K
		goto d
	}
	F = L
	G = K
g:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	q = F
	r = G
	w = bx
h:
	if 1073741823 < w {
		g = q
		h = r
		goto d
	}
	aJ = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		g = q
		h = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = q
	h = r
d:
	if h == 0 {
		i = g
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		i = g
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	goto c
E:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
G:
	Y = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a8, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if c != 0 {
		goto H
	}
	u = 92
e:
	au = m.G1
	Fn11235(m, au+5285, u, au+1772)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	r = c
	w = br
	goto h
i:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aE = m.G1
	Fn11235(m, aE+5285, 94, aE+1772)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	r = c
	w = bw
	goto h
I:
	bs = m.G5
	bt = Fn11254(m, f, bs, b+56)
	a = m.M
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(av)
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == av {
		v = f
		goto i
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
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[148])))
	p = m.Env.PyUnicode_Join(m, bv, o)
	a = m.M
	if p != 0 {
		goto J
	}
	E = o
	K = c
	aF = 94
	goto F
H:
	a9 = m.G18
	if c == a9 {
		goto s
	}
	ba = m.G17
	if c == ba {
		goto s
	}
	bb = m.G5
	if c != bb {
		goto K
	}
s:
	bc = m.G18
	ac = base.B2i32(c == bc)
L:
	if ac == 0 {
		goto M
	}
	ad = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[149])))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[150])))
	if ae < 1 {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bd != 20 {
		goto t
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[150]))) = ag
	n = *(*int32)(unsafe.Add(a, uint32(af+1060628+ag<<2)+1036))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(n))) = aP
	be = m.Env.PyObject_Init(m, n, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	l = n
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
O:
	bg = m.G2
	s = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154])))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	f = Fn11356(m, bh, bg+6174, bi, l, bj, bk, bl)
	a = m.M
	if f == 0 {
		t = l
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(bn)
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	if bm == aq {
		goto I
	}
	bo = m.G1
	bp = m.G9
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.Env.PyErr_SetString(m, bq, bo+54900)
	a = m.M
	v = f
	goto i
K:
	ab = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto L
	}
	u = 93
	goto e
j:
	C = 94
	ar = m.G1
	Fn11235(m, ar+32658, C, ar+1772)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		u = C
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		u = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = C
	goto e
M:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al <= 1073741823 {
		goto P
	}
	g = d
	h = c
	goto d
t:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+152))
	ah = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if ah != 0 {
		l = ah
		goto N
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		t = ai
		goto j
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	t = ak
	goto j
P:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	q = d
	r = c
	w = am
	goto h
J:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	D = m.Env.PyNumber_Add(m, d, p)
	a = m.M
	if D == 0 {
		v = p
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		F = D
		G = c
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		F = D
		G = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	F = D
	G = c
	goto g
}
func Fn11830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aM, c, aN, F, G, T, aO, aP, l, w, aQ, aR, aS, x, U int32
	var b, V, W, aT, aU, g, X, Y, Z, aV, aa, aW, ab, aX, y, aY int32
	var aZ, a0, ac, ad, a1, d, z, ae, a2, h, a3, A, af, a4, H, ag int32
	var a5, ah, ai, i, a6, a7, a8, a9, ba, B, aj, ak, bb, q, I, al int32
	var J, am, an, ao, ap, r, aq, K, L, N, bc, bd, O, ar, be, bf int32
	var s, as, at, bg, bh, t, au, C, e, av, aw, n, bi, ax, ay, bj int32
	var az, bk, aA, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var u, by, bz, bA, P, aB, D, E, aC, aD, aE, aF, f, aG, Q, aH int32
	var aI, j, k, aJ, aK, aL, v int32
	var bB int64
	var o, bC, bD, bE, bF, bG, p, R float64
	_, _ = aS, a0
	S = 0
	aM = m.G0
	c = aM - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	aN = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bB
	if l3 == S {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 43607
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 125320
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, y+124861, c)
	a = m.M
d:
	aL = m.G1
	Fn11784(m, aL+43590, 23, aL+2958)
	a = m.M
	v = 0
f:
	m.G0 = c + 80
	return v
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		v = j
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		v = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = j
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 1
	j = b
	k = b
	goto c
a:
	aG = m.G1
	Fn11784(m, aG+43590, f, aG+2958)
	a = m.M
	Q = 0
	aH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aH == Q {
		v = Q
		goto f
	}
	j = Q
	k = aH
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto A
	}
	if 1073741823 < z {
		goto p
	}
	ae = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	a2 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[157])))
	a3 = m.G5
	if h == a3 {
		goto q
	}
	A = 1
	if d == h {
		e = A
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G10
	if af != a4 {
		goto B
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(H) {
		goto C
	}
	ag = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_ge(o, base.F64_convert_i32_s(a5*(ag-H&3))) != 0 {
		e = ag
		goto b
	}
i:
	e = 0
b:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto D
	}
	bi = m.G26
	if n != bi {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= ax {
		j = b
		k = b
		goto c
	}
	aI = ax
	goto n
F:
	a1 = m.Env.PyObject_GetAttr(m, g, aa)
	a = m.M
	d = a1
	goto o
G:
	if l == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 1
H:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = W
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	g = m.Env.PyObject_VectorcallMethod(m, aU, c+64, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto s
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	Z = 38
	if g == 0 {
		f = Z
		goto a
	}
	aV = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[159])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ab == 0 {
		goto F
	}
	aX = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, g, aa)
	a = m.M
	d = aX
	goto o
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	b = x
	goto j
m:
	aO = m.G1
	aP = Fn11825(m, l3, l1+l2<<2, c+64, c+60, l2, F, aO+43607)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aP < 0 {
		goto G
	}
	if l2 != 0 {
		b = l
		goto j
	}
	if l != 0 {
		b = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 43607
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w + 125320
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+124861, c+32)
	a = m.M
	goto d
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	goto m
t:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	f = aF
	goto a
u:
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		f = E
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aD
	if aD != 0 {
		f = E
		goto a
	}
	aE = D
	aF = E
	goto t
v:
	D = d
	E = 38
	goto u
g:
	e = int32(uint32(C^-1) >> 31)
	goto b
k:
	if t != 0 {
		goto K
	}
	e = 1
	goto b
L:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	t = bg - bh
	goto k
A:
	if 1073741823 < z {
		f = Z
		goto a
	}
	as = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	at = 38
	if as != 0 {
		f = at
		goto a
	}
	aE = g
	aF = at
	goto t
h:
	if s < 0 {
		goto v
	}
	e = s
	goto b
q:
	be = m.Env.PyObject_RichCompare(m, d, h, int32(5))
	a = m.M
	bf = Fn11831(m, be)
	a = m.M
	s = bf
	goto h
B:
	bb = m.G26
	if af != bb {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if q != I {
		goto M
	}
	r = int32(uint32(q) >> 3)
N:
	if r == 0 {
		e = A
		goto b
	}
	if r == 1 {
		goto L
	}
	aq = r<<2 + 8
	K = r
	L = d + aq
	N = h + aq
O:
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bc - bd
	if uint32(K) < 2 {
		t = O
		goto k
	}
	ar = -4
	if O == 0 {
		K = K + -1
		L = L + ar
		N = N + ar
		goto O
	}
	t = O
	goto k
C:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto P
	}
	if base.F64_ge(o, float64(0)) == 0 {
		goto i
	}
	e = A
	goto b
P:
	ah = H & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto Q
	}
	ai = 1
	if uint32(ai) < uint32(ah) {
		e = ai
		goto b
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto i
	}
R:
	i = m.Env.PyObject_RichCompare(m, d, h, int32(5))
	a = m.M
	if i == 0 {
		goto v
	}
	a6 = m.G18
	if i == a6 {
		goto w
	}
	a7 = m.G17
	if i == a7 {
		goto w
	}
	a8 = m.G5
	if i != a8 {
		goto S
	}
w:
	a9 = m.G18
	B = base.B2i32(i == a9)
T:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		s = B
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		s = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = B
	goto h
Q:
	if ah == 0 {
		goto i
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) != 0 {
		e = A
		goto b
	}
	goto R
S:
	ba = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	B = ba
	goto T
M:
	al = 3
	J = q & al
	am = I & al
	if !(uint32(J) <= uint32(am)) {
		C = -1
		goto g
	}
	if !(uint32(am) <= uint32(J)) {
		C = 1
		goto g
	}
	an = 3
	ao = int32(uint32(q) >> (uint(an) % 32))
	ap = (ao - int32(uint32(I)>>(uint(an)%32))) * (1 - J)
	if ap != 0 {
		C = ap
		goto g
	}
	r = ao
	goto N
K:
	if q&2 != 0 {
		goto U
	}
	au = t
V:
	C = au
	goto g
U:
	au = 0 - t
	goto V
D:
	bj = m.G10
	if n != bj {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az < 1073741824 {
		aI = az
		goto n
	}
	j = b
	k = b
	goto c
E:
	ay = m.Env.PyNumber_Long(m, b)
	a = m.M
	if ay != 0 {
		j = ay
		k = b
		goto c
	}
	f = 39
	goto a
W:
	bk = m.G26
	if n != bk {
		goto X
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(aA) {
		goto Y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = base.F64_convert_i32_s(bl * (1 - aA&3))
x:
	bx = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	u = bx
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	if u != 0 {
		goto aa
	}
	f = 41
	goto a
e:
	if base.F64_ne(p, float64(-1)) != 0 {
		R = p
		goto x
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		R = float64(-1)
		goto x
	}
	f = 41
	goto a
Y:
	bG = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	p = bG
	goto e
X:
	bm = m.G27
	if n != bm {
		goto ab
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bn&64 == 0 {
		goto ac
	}
	bo = m.Env.PyUnicode_AsUTF8AndSize(m, b, c+64)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bC = Fn11832(m, b, bo, bp)
	a = m.M
	p = bC
	goto e
ab:
	bq = m.G31
	if n != bq {
		goto ad
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = Fn11832(m, b, b+16, br)
	a = m.M
	p = bE
	goto e
ac:
	bD = Fn11833(m, b)
	a = m.M
	p = bD
	goto e
ad:
	bs = m.G32
	if n == bs {
		bt = *(*int32)(unsafe.Add(a, uint32(b)+20))
		bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bF = Fn11832(m, b, bt, bu)
		a = m.M
		p = bF
		goto e
	}
	bv = m.Env.PyNumber_Float(m, b)
	a = m.M
	u = bv
	goto Z
aa:
	by = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bz = m.G10
	if by == bz {
		j = u
		k = b
		goto c
	}
	bA = Fn11834(m, c+76)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 <= bA {
		j = P
		k = b
		goto c
	}
	aB = 41
	if P == 0 {
		f = aB
		goto a
	}
	D = P
	E = aB
	goto u
}
