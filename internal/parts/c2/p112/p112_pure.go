//go:build !arm64 && !amd64

package p112

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p111"
	"unsafe"
)

func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, R, bc, E, F, S, bd, be, T, bf, U, bg, V, G, bh int32
	var v, bi, bj, bk, w, W, X, H, Y, bl, Z, bm, aa, x, ab, ac int32
	var bn, I, bo, l, ad, bp, y, bq, br, bs, z, ae, af, ag, ah, ai int32
	var bt, bu, bv, J, bw, K, n, aj, bx, by, ak, bz, L, bA, o, al int32
	var am, bB, bC, bD, an, f, bE, bF, N, O, ao, ap, aq, ar, as, i int32
	var p, at, au, A, av, aw, ax, ay, az, aA, aB, bG, P, bH, q, aC int32
	var aD, bI, bJ, bK, aE, c, bL, aF, bM, aG, bN, bO, d, B, aH, bP int32
	var bQ, j, g, aI, aJ, aK, aL, bR, aM, Q, bS, aN, h, r, s, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, k, a2, a3 int32
	var a4, a5, e, a6, t, C, a7, a8, D, a9, ba, u int32
	var bT int64
	_, _ = bk, bs
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bT = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto g
	}
	if E == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 61963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 125320
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, y+124861, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	ag = m.G1
	Fn435(m, ag+61917, 353, ag+2336)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		u = t
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		u = t
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		u = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = t
	goto d
a:
	a6 = m.G1
	Fn435(m, a6+61917, e, a6+2336)
	a = m.M
	t = 0
	goto p
b:
	aB = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3])))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bG, P, bH)
	a = m.M
	if q == 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		c = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
	c = q
q:
	bL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[4])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aG == 0 {
		goto G
	}
	bN = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	d = bN
H:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto I
	}
	if 1073741823 < B {
		goto r
	}
	aH = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = m.G12
	if bP != bQ {
		goto J
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
L:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bR = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[5])))
	if aM == 0 {
		goto M
	}
	h = aM
	r = j
	s = g
	aO = b + 64
	aP = 2
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 1
O:
	aR = m.Env.PyObject_Vectorcall(m, r, aO, aP, h)
	a = m.M
	if s == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if aR == 0 {
		goto e
	}
	t = aR
	goto p
k:
	ak = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	bA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bz, L, bA)
	a = m.M
	if o == 0 {
		goto P
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		f = o
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al + 1
	f = o
v:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = m.G12
	if bE == bF {
		goto Q
	}
	as = b + 68
	i = 0
	p = f
	at = -2147483648
R:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	A = Fn445(m, p, as, at)
	a = m.M
	if i == au {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if A != 0 {
		goto S
	}
	e = 359
	goto a
x:
	if 1073741823 < K {
		goto y
	}
	aj = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bx = m.G5
	if n == bx {
		goto k
	}
	goto b
T:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto z
	}
	bt = m.G22
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ai, bu)
	a = m.M
	if bv != 0 {
		goto U
	}
	e = 358
	goto a
V:
	ah = ad + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	K = ah
	n = l
	goto x
m:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	I = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bn, I, bo)
	a = m.M
	if l == 0 {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if ad < 1073741824 {
		goto V
	}
	bp = m.G5
	if l == bp {
		goto k
	}
	goto b
n:
	if l2 != 1 {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	bl = m.G18
	Z = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Z {
		goto X
	}
	bm = m.G18
	*(*int32)(unsafe.Add(a, uint32(bm))) = Z + 1
X:
	aa = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	x = aa
	goto m
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
o:
	bd = m.G1
	be = Fn540(m, l3, l1+l2<<2, b+64, b+56, l2, E, bd+61963)
	a = m.M
	if be < 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T != 0 {
		G = T
		goto Y
	}
	bf = m.G18
	U = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < U {
		goto Z
	}
	bg = m.G18
	*(*int32)(unsafe.Add(a, uint32(bg))) = U + 1
Z:
	V = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	G = V
Y:
	if l2 != 0 {
		x = G
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bh != 0 {
		x = G
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 61963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125320
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, v+124861, b+32)
	a = m.M
	goto g
D:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	goto o
z:
	J = Fn452(m, I)
	a = m.M
	if J != 0 {
		goto ab
	}
	e = 358
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bw
	n = J
	goto x
y:
	by = m.G5
	if n != by {
		goto b
	}
	goto k
P:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto A
	}
	bB = m.G22
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, am, bC)
	a = m.M
	if bD != 0 {
		goto ac
	}
	e = 359
	goto a
A:
	an = Fn452(m, L)
	a = m.M
	if an != 0 {
		f = an
		goto v
	}
	e = 359
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
Q:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto B
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	as = b + 64
	i = O
	p = N
	at = 1
	goto R
S:
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
e:
	e = 360
	goto a
F:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto af
	}
	bI = m.G22
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, aD, bJ)
	a = m.M
	if bK == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aE = Fn452(m, P)
	a = m.M
	if aE == 0 {
		goto e
	}
	c = aE
	goto q
G:
	bO = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	d = bO
	goto H
C:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto e
f:
	a2 = 360
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		e = a2
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		e = a2
		goto a
	}
	a5 = k
	goto C
ag:
	k = d
	goto f
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		k = j
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		k = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = j
	goto f
I:
	aY = 360
	if 1073741823 < B {
		e = aY
		goto a
	}
	aZ = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ == 0 {
		a5 = c
		goto C
	}
	e = aY
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bS = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[5])))
	if aN == Q {
		goto ag
	}
	h = aN
	r = d
	s = Q
	aO = b + 68
	aP = -2147483647
	goto N
}
func Fn1103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, bc, b, S, T, h, U, E, F, V, G, W, H, X, Y, Z int32
	var bd, be, aa, ab, I, J, bf, K, L, n, o, bg, bh, bi, bj, ac int32
	var N, ad, O, ae, P, af, s, bk, bl, bm, bn, Q, c, ag, ah, ai int32
	var aj, ak, al, bo, bp, t, am, an, ao, ap, aq, bq, R, br, p, ar int32
	var as, bs, bt, bu, at, f, bv, au, bw, av, bx, by, d, aw, ax, k int32
	var ay, e, az, aA, bz, aB, bA, bB, aC, bC, bD, bE, bF, aD, aE, u int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, v, aO, aP, i, aQ, aR, w int32
	var aS, aT, g, aU, bG, j, l, aV, aW, x, aX, aY, y, aZ, a0, a1 int32
	var a2, q, z, bH, bI, bJ, A, a3, a4, B, a5, a6, C, a7, a8, a9 int32
	var ba, bb, r int32
	var bK, bL int64
	_, _ = bm, bJ
	D = 0
	bc = m.G0
	b = bc - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = 3
	if S < l2 {
		goto D
	}
	T = S
E:
	h = m.Env.PyTuple_FromArray(m, l1+12, T+-3)
	a = m.M
	if h == 0 {
		r = D
		goto b
	}
	U = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto o
	}
	if E == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
H:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
G:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
F:
	Y = 3
	if l2 < Y {
		goto L
	}
	Z = Y
M:
	bd = m.G1
	be = Fn1095(m, l3, l1+l2<<2, b+64, b+80, Z, E, bd+67626)
	a = m.M
	if be < 0 {
		goto o
	}
	if 2 < l2 {
		goto c
	}
	aa = 3
	ab = l2 & aa
	if ab == aa {
		L = l2
		goto N
	}
	I = b + 80 + l2<<2
	J = 0
O:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if bf == 0 {
		goto P
	}
	K = J + 1
	if ab^K != 3 {
		I = I + 4
		J = K
		goto O
	}
	L = l2 + K
N:
	if uint32(l2) < 3 {
		goto c
	}
	n = L
	o = b + 80 + L<<2
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if bg == 0 {
		q = n
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bh != 0 {
		goto R
	}
	q = n + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 67626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, z+124861, b+32)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bb = m.G1
	Fn996(m, bb+67592, 37, bb+4083)
	a = m.M
	r = D
b:
	m.G0 = b + 96
	return r
D:
	T = l2
	goto E
S:
	q = n + 2
	goto d
T:
	q = n + 3
	goto d
P:
	q = l2 + J
	goto d
c:
	bn = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bn == c {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ah = m.Env.PySequence_Contains(m, c, ag)
	a = m.M
	if 0 <= ah {
		goto U
	}
	g = 45
a:
	aU = m.G1
	Fn996(m, aU+67592, g, aU+4083)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = bG
	l = 0
g:
	if j == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto m
	}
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
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= a1 {
		r = l
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		r = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = l
	goto b
n:
	if l2 < 3 {
		goto V
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto c
L:
	Z = l2
	goto M
R:
	bi = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bi == 0 {
		goto S
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bj == 0 {
		goto T
	}
	ac = n + 4
	if ac != 3 {
		n = ac
		o = o + 16
		goto Q
	}
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 67626
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27635
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, s+124861, b)
	a = m.M
	goto e
f:
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9])))
	R = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10])))
	br = *(*int32)(unsafe.Add(a, uint32(R)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bq, R, br)
	a = m.M
	if p == 0 {
		goto Z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		f = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	f = p
q:
	bv = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[11])))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if av == 0 {
		goto aa
	}
	bx = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	d = bx
ab:
	if d == 0 {
		v = f
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	e = m.Env.PyNumber_Add(m, k, h)
	a = m.M
	if e == 0 {
		v = k
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bz)+64))
	if aB == 0 {
		goto ad
	}
	bA = m.G1
	bB = m.Env.Py_EnterRecursiveCall(m, bA+12782)
	a = m.M
	if bB != 0 {
		i = e
		goto h
	}
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, d, e, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aC != 0 {
		u = aC
		goto v
	}
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC != 0 {
		i = e
		goto h
	}
	bD = m.G1
	bE = m.G20
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+51519)
	a = m.M
	i = e
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	w = 48
	if i == 0 {
		g = w
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		g = w
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		g = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = w
	goto a
U:
	if ah != 1 {
		goto ae
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		j = c
		l = ai
		goto g
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	j = c
	l = ak
	goto g
ae:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if t == 0 {
		g = 47
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto f
Z:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto y
	}
	bs = m.G22
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, as, bt)
	a = m.M
	if bu != 0 {
		goto ag
	}
	g = 48
	goto a
y:
	at = Fn999(m, R)
	a = m.M
	if at != 0 {
		f = at
		goto q
	}
	g = 48
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aa:
	by = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	d = by
	goto ab
ah:
	g = 48
	goto a
t:
	i = 0
	goto h
r:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if d == 0 {
		goto ah
	}
	goto t
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		j = c
		l = aL
		goto g
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	j = c
	l = aN
	goto g
ad:
	aD = 0
	aE = m.Env.PyObject_Call(m, d, e, aD)
	a = m.M
	if aE == aD {
		i = e
		goto h
	}
	u = aE
	goto v
}
func Fn1134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bE, d, b, bF, bG, an, bH, bI, bJ, p, C, bK, bL, ao, ap, D int32
	var bM, aq, E, w, R, S, i, ar, bN, bO, q, T, as, at, au, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, av, aw, bX, r, U, V, ax, ay, az int32
	var aA, bY, k, W, j, bZ, aB, b0, X, aC, Y, aD, aE, Z, aa, aF int32
	var s, ab, aG, aH, b1, b2, b3, t, aI, aJ, aK, aL, aM, x, aN, y int32
	var z, F, aO, aP, b4, ac, aQ, b5, b6, aR, G, aS, aT, aU, aV, aW int32
	var aX, l, c, n, u, aY, b7, aZ, b8, b9, a0, a1, a2, H, a3, a4 int32
	var ca, v, a5, a6, cb, cc, cd, ce, cf, a7, ad, a8, a9, ae, af, cg int32
	var ag, ch, ba, A, ci, g, bb, bc, bd, be, cj, ck, bf, bg, ah, bh int32
	var bi, bj, I, bk, bl, bm, bn, ai, aj, cl, ak, cm, cn, co, B, cp int32
	var h, bo, bp, bq, br, cq, cr, bs, bt, al, bu, bv, bw, J, bx, by int32
	var K, L, cs, ct, cu, cv, cw, e, f, N, O, bz, bA, o, am, cx int32
	var bB, P, Q int32
	var cy, cz, bC, bD int64
	var cA, cB float64
	_ = cw
	bE = m.G0
	d = bE - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bF {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		Q = 0
	}
h:
	m.G0 = d + 16
	return Q
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1007(m, l0)
	a = m.M
	Q = P
	goto h
b:
	am = 0
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cx == am {
		P = am
		goto e
	}
	bB = m.G1
	Fn1108(m)
	a = m.M
	Fn996(m, bB+25391, o, bB+4083)
	a = m.M
	P = am
	goto e
p:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		o = N
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		o = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	o = N
	goto b
a:
	if f == 0 {
		o = e
		goto b
	}
	N = e
	O = f
	goto p
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
F:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b7
	aZ = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	a0 = m.Env.PyObject_VectorcallMethod(m, b9, d+4, int32(-2147483645), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if a0 != 0 {
		goto G
	}
	e = 224
	f = c
	goto a
r:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	l = aU
	c = aW
	n = aX
	goto c
s:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	if F == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	b4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[13])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		aR = ac
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[13])))
	aR = b6
H:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	if G == 0 {
		l = x
		c = y
		n = z
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		l = x
		c = y
		n = z
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		l = x
		c = y
		n = z
		goto c
	}
	aU = x
	aV = G
	aW = y
	aX = z
	goto r
f:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		P = aK
		goto e
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	P = aM
	goto e
u:
	aG = m.T0[ab].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aG != 0 {
		x = aF
		aN = aG
		y = s
		z = ab
		goto s
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		t = s
		goto f
	}
	b1 = m.G25
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn1018(m, aH, b2)
	a = m.M
	if b3 != 0 {
		goto I
	}
	e = 221
	f = s
	goto a
j:
	bZ = m.G14
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if W != bZ {
		goto J
	}
	if aB <= k {
		t = j
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b0+k<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if aC < 1073741824 {
		aE = aC
		Z = X
		goto v
	}
	aa = X
w:
	x = k + 1
	aN = aa
	y = j
	z = 0
	goto s
K:
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aA != 0 {
		aF = az
		s = E
		ab = aA
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = az
	W = bY
	j = E
	goto j
E:
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto L
	}
	e = 228
	f = w
	goto a
D:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto K
	}
	e = 226
	f = E
	goto a
C:
	bG = m.G5
	if l2 == bG {
		goto M
	}
	an = 219
	if l2 == 0 {
		o = an
		goto b
	}
	bH = m.G1
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+36591)
	a = m.M
	o = an
	goto b
M:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bK = m.G14
	if C == bK {
		goto N
	}
	bL = m.G13
	if C != bL {
		goto O
	}
N:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		k = ao
		W = C
		j = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	k = ao
	W = C
	j = p
	goto j
O:
	D = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if D == 0 {
		o = 221
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bM)+112))
	if aq != 0 {
		aF = -1
		s = D
		ab = aq
		goto u
	}
	N = 221
	O = D
	goto p
L:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bN = m.G26
	bO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[17])))
	if ar != bN {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if T&1 == 0 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		U = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	U = q
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		l = S
		c = w
		n = R
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ay
	if ay == 0 {
		aU = S
		aV = V
		aW = w
		aX = R
		goto r
	}
	l = S
	c = w
	n = R
	goto c
d:
	if r != 0 {
		U = r
		goto x
	}
	e = 229
	f = w
	goto a
R:
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if at != 0 {
		goto S
	}
	aw = av
T:
	bX = m.Env.PyLong_FromLong(m, aw+1)
	a = m.M
	r = bX
	goto d
P:
	bU = m.G10
	if ar != bU {
		goto U
	}
	cA = *(*float64)(unsafe.Add(a, uint32(i)+8))
	bV = m.Env.PyFloat_FromDouble(m, base.F64_add(cA, float64(1)))
	a = m.M
	r = bV
	goto d
Q:
	at = T & 2
	au = int32(uint32(T) >> 3)
	if au == 1 {
		goto R
	}
	if au != 2 {
		goto V
	}
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	bC = cy<<30 | cz
	if at != 0 {
		goto W
	}
	bD = bC
X:
	bP = m.Env.PyLong_FromLongLong(m, bD+1)
	a = m.M
	r = bP
	goto d
V:
	bQ = m.G26
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+48))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, i, q)
	a = m.M
	r = bT
	goto d
W:
	bD = 0 - bC
	goto X
U:
	bW = m.Env.PyNumber_Add(m, i, q)
	a = m.M
	r = bW
	goto d
S:
	aw = 0 - av
	goto T
v:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
	aa = Z
	goto w
J:
	if aB <= k {
		t = j
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+k<<2+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aD {
		aa = Y
		goto w
	}
	aE = aD
	Z = Y
	goto v
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	t = s
	goto f
G:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	if H == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	ca = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[16])))
	if v == a5 {
		goto Y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cb = m.G26
	if a6 != cb {
		goto Z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cc&-6 != 10 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ad = base.B2i32(cd == 1)
z:
	if ad == 0 {
		goto y
	}
Y:
	a8 = 226
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	if af == 0 {
		K = ae
		L = a8
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if cg == 0 {
		K = ae
		L = a8
		goto g
	}
	ag = 226
	ch = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = m.G5
	A = m.Env.PySlice_New(m, ch, ba, ba)
	a = m.M
	if A == 0 {
		e = ag
		f = c
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)+4))
	g = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, a9, A)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if g == 0 {
		e = ag
		f = c
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
aa:
	be = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	bf = m.Env.PyObject_VectorcallMethod(m, ck, d+4, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto l
	}
	ah = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		bi = ah
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh
ab:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if bf == 0 {
		e = ag
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = bf
	goto h
g:
	cs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	ct = m.G1
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ct+65850, d)
	a = m.M
	e = L
	f = c
	goto a
y:
	bm = 228
	bn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if aj == 0 {
		K = ai
		L = bm
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if cl == 0 {
		K = ai
		L = bm
		goto g
	}
	ak = 228
	cm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	co = m.G5
	B = m.Env.PySlice_New(m, cm, cn, co)
	a = m.M
	if B == 0 {
		e = ak
		f = c
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, bn, B)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if h == 0 {
		e = ak
		f = c
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bq + 1
ac:
	br = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	bs = m.Env.PyObject_VectorcallMethod(m, cr, d+4, int32(-2147483646), int32(0))
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto n
	}
	al = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		bv = al
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu
ad:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if bs == 0 {
		e = ak
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	Q = bs
	goto h
Z:
	ce = m.G10
	if a6 == ce {
		cB = *(*float64)(unsafe.Add(a, uint32(v)+8))
		ad = base.F64_eq(cB, float64(-1))
		goto z
	}
	cf = m.Env.PyObject_RichCompare(m, v, a5, int32(2))
	a = m.M
	a7 = Fn1097(m, cf)
	a = m.M
	if 0 <= a7 {
		ad = a7
		goto z
	}
	e = 225
	f = c
	goto a
}
func Fn1566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, i, ba, j, C, Z, D, aa, E, ab, F, ac, bb, bc, G int32
	var ad, H, I, J, ae, af, K, L, ag, bd, ah, ai, be, bf, N, aj int32
	var O, ak, bg, al, bh, bi, am, bj, k, an, l, bk, bl, P, ao, bm int32
	var bn, ap, bo, bp, bq, br, aq, bs, bt, ar, Q, as, R, bu, at, au int32
	var S, c, d, bv, bw, bx, by, av, aw, T, ax, ay, n, az, aA, U int32
	var V, aB, W, aC, bz, o, aD, aE, bA, X, aF, bB, p, bC, aG, bD int32
	var bE, e, bF, aH, bG, q, aI, aJ, r, aK, aL, aM, aN, s, aO, aP int32
	var t, aQ, aR, bH, u, aS, bI, aT, bJ, bK, f, bL, aU, aV, bM, bN int32
	var bO, g, v, bP, bQ, bR, w, aW, aX, x, aY, aZ, y, a0, a1, z int32
	var a2, a3, A, a4, a5, B, a6, a7, a8, h int32
	var Y, bS, bT, bU int64
	_, _, _ = bL, bO, bR
	a9 = m.G0
	b = a9 - 128
	m.G0 = b
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	i = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bS = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 51029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27635
	bL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aU = f + 6745
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto C
	}
	aV = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, f+124861, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	Fn1491(m, a8+50991, 478, a8+4270)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 51029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27635
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, v+124861, b+32)
	a = m.M
	goto b
E:
	g = c + 2
	goto a
F:
	g = c + 3
	goto a
e:
	bF = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < aH {
		goto G
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = aH + 1
G:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bH = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if u == 0 {
		h = bH
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	bI = m.G5
	if 1073741823 < aS {
		h = bI
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	bJ = m.G5
	if aT != 0 {
		h = bJ
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bK = m.G5
	h = bK
	goto d
o:
	aw = 1
	switch l2 + -2 {
	case 0:
		aA = aw
		U = 0
		goto u
	case 1:
		ay = aw
		goto v
	case 2:
		goto H
	default:
		goto z
	}
p:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&4 == 0 {
		goto I
	}
	G = l2 << 2
	ad = l1 + G
	H = b + 64 + G
	I = 0
J:
	J = I << 2
	ae = *(*int32)(unsafe.Add(a, uint32(l3+16+J)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if af == 0 {
		goto K
	}
	K = H + 4
	L = b + 96 + G
	ag = af
L:
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bd == ae {
		goto M
	}
	ah = 4
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if ai != 0 {
		K = K + ah
		L = L + ah
		ag = ai
		goto L
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	be = m.G1
	bf = Fn1538(m, ae, b+64, H, b+124, be+51029)
	a = m.M
	switch bf + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto N
	}
w:
	al = I + 1
	if al != j {
		I = al
		goto J
	}
O:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am != 0 {
		l = am
		goto P
	}
	bj = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[24])))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	l = k
P:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bk != 0 {
		goto R
	}
	bl = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[24])))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
R:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto T
	}
	bn = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ap {
		goto U
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ap + 1
U:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
T:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bq != 0 {
		goto V
	}
	br = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < aq {
		goto W
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = aq + 1
W:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
V:
	if 1 < l2 {
		e = l
		goto e
	}
	ar = (2 - l2) & 3
	if ar == 0 {
		S = l2
		goto X
	}
	Q = l2
	as = ar
	R = b + 96 + l2<<2
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if bu == 0 {
		g = Q
		goto a
	}
	at = Q + 1
	au = as + -1
	if au != 0 {
		Q = at
		as = au
		R = R + 4
		goto Y
	}
	S = at
X:
	if uint32(l2+1) < 3 {
		e = l
		goto e
	}
	c = S
	d = b + 96 + S<<2
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv == 0 {
		g = c
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bw != 0 {
		goto aa
	}
	g = c + 1
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto p
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto q
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	goto r
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto s
I:
	bh = m.G1
	bi = Fn1539(m, l3, b+64, b+96, l2, j, bh+51029, 1)
	a = m.M
	if bi < 0 {
		goto b
	}
	goto O
N:
	O = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
af:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bg<<2))) = O
	goto w
M:
	N = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto w
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if by == 0 {
		goto F
	}
	av = c + 4
	if av != 2 {
		c = av
		d = d + 16
		goto Z
	}
	e = l
	goto e
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	if U != 0 {
		aE = U
		goto aj
	}
	bz = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[24])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	aE = o
aj:
	if aA == 0 {
		goto al
	}
	bA = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[24])))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
al:
	bB = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(bB)))
	if p < 1073741824 {
		goto an
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
x:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	e = aE
	goto e
v:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aA = ay
	U = n
	goto u
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	ay = 0
	goto v
an:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	if p == 1073741823 {
		goto x
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = p + 2
	goto x
A:
	aU = f + 7219
	goto B
C:
	aV = 2
	goto D
}
func Fn2268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, f, p, q, r, s, t, I, J, K, e, L, u, v, w int32
	var k, g, x, l, h, N, O, P, n, y, z, b, o, A, B, i int32
	var Q, R, S, T, U, C, D, j, E, F, G, c int32
	H = m.G0
	d = H - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	c = f
a:
	m.G0 = d + 16
	return c
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	r = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if r == q {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto b
	}
	t = 0
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[25])))
	K = m.Env.PyDict_GetItemRef(m, s, J, d+4)
	a = m.M
	if K < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	L = m.G5
	if e != L {
		goto i
	}
h:
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w != 0 {
		g = w
		goto e
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto j
	}
	c = 0
	goto a
i:
	l = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == l {
		b = l
		goto c
	}
	N = m.G1
	O = m.Env.Py_EnterRecursiveCall(m, N+94593)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn2247(m, P, d+12)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		b = n
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	i = 0
	if b == i {
		c = i
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if R&32 != 0 {
		goto k
	}
	S = m.G1
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+12364)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	c = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = k
	g = k
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn3729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bb, b, ab, t, ac, H, ad, I, ae, J, af, K, bc, bd, L int32
	var ag, N, ah, O, ai, u, be, bf, bg, P, bh, bi, aj, ak, Q, R int32
	var bj, S, T, j, k, bk, bl, bm, bn, al, U, l, am, v, bo, bp int32
	var c, an, ao, bq, ap, br, aq, bs, bt, ar, as, at, bu, V, bv, o int32
	var au, av, bw, bx, by, aw, d, bz, ax, bA, ay, bB, bC, n, bD, bE int32
	var p, q, az, aA, W, X, aB, aC, e, h, w, x, aD, f, aE, aF int32
	var aG, aH, aI, aJ, Y, bF, aK, bG, aL, bH, bI, aM, y, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, i, aV, bJ, z, Z, aW, aX, g, A, aY, aZ int32
	var B, a0, a1, C, a2, a3, r, D, bK, bL, bM, E, a4, a5, F, a6 int32
	var a7, G, a8, a9, ba, s int32
	var bN, bO int64
	_, _ = bg, bM
	aa = 0
	bb = m.G0
	b = bb - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ab = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == aa {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto o
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+124861, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	ba = m.G1
	Fn3457(m, ba+361, 1022, ba+4472)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 374
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, D+124861, b+32)
	a = m.M
	goto c
B:
	r = k + 2
	goto b
C:
	r = k + 3
	goto b
D:
	r = l2 + R
	goto b
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = am + 1
E:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	c = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if c == 0 {
		goto F
	}
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[29])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if aq == 0 {
		goto G
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, U)
	a = m.M
	ar = bs
H:
	as = 0
	if as <= ar {
		goto I
	}
	i = 1024
a:
	aV = m.G1
	Fn3457(m, aV+361, i, aV+4472)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	z = as
	Z = bJ
J:
	if 1073741823 < Z {
		g = z
		goto g
	}
	aW = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		g = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = z
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		s = g
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		s = g
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = g
	goto e
s:
	aj = 3
	ak = l2 & aj
	if ak == aj {
		T = l2
		goto K
	}
	Q = b + 80 + l2<<2
	R = 0
L:
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bj == 0 {
		goto D
	}
	S = R + 1
	if ak^S != 3 {
		Q = Q + 4
		R = S
		goto L
	}
	T = l2 + S
K:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + T<<2
	k = T
M:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if bk == 0 {
		r = k
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bl != 0 {
		goto N
	}
	r = k + 1
	goto b
y:
	P = 0
	bh = m.G1
	bi = Fn3584(m, l3, ac, b+64, P, b+80, l2, t, bh+374, P)
	a = m.M
	if bi < P {
		goto c
	}
	goto s
o:
	if l2 != 3 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto f
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	bc = m.G1
	bd = Fn3584(m, l3, ac, b+64, K, b+80, l2, t, bc+374, K)
	a = m.M
	if bd < K {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto p
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto q
N:
	bm = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bm == 0 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bn == 0 {
		goto C
	}
	al = k + 4
	if al != 3 {
		j = j + 16
		k = al
		goto M
	}
	goto f
F:
	aX = m.G1
	Fn3457(m, aX+361, 1023, aX+4472)
	a = m.M
	g = 0
	goto g
G:
	bt = m.Env.PyObject_SetAttr(m, c, ap, U)
	a = m.M
	ar = bt
	goto H
I:
	at = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[30])))
	V = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[31])))
	bv = *(*int32)(unsafe.Add(a, uint32(V)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bu, V, bv)
	a = m.M
	if o == 0 {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = au + 1
	d = o
t:
	bz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[32])))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ay == 0 {
		goto V
	}
	bB = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, v, ax)
	a = m.M
	n = bB
W:
	if n == 0 {
		goto X
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G12
	if bD == bE {
		goto Y
	}
	e = 0
	h = d
	w = b + 68
	x = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aD = 0
	f = Fn3468(m, h, w, x, aD)
	a = m.M
	if e == aD {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	Y = 1025
	if f == 0 {
		i = Y
		goto a
	}
	bF = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[33])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if aL == 0 {
		goto Z
	}
	bH = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, f)
	a = m.M
	aM = bH
aa:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM < 0 {
		goto ab
	}
	if 1073741823 < y {
		goto w
	}
	aN = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO <= 1073741823 {
		goto ac
	}
	g = c
	goto g
n:
	i = 1025
	goto a
U:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ad
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, av, bx)
	a = m.M
	if by == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aw = Fn3476(m, V)
	a = m.M
	if aw == 0 {
		goto n
	}
	d = aw
	goto t
V:
	bC = m.Env.PyObject_GetAttr(m, v, ax)
	a = m.M
	n = bC
	goto W
x:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto n
X:
	aR = 1025
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		i = aR
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		i = aR
		goto a
	}
	aU = d
	goto x
Y:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
af:
	W = 3
	X = b + 64
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		e = q
		h = p
		w = X
		x = W
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		e = q
		h = p
		w = X
		x = W
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = q
	h = p
	w = X
	x = W
	goto l
Z:
	bI = m.Env.PyObject_SetAttr(m, c, aK, f)
	a = m.M
	aM = bI
	goto aa
ab:
	if 1073741823 < y {
		i = Y
		goto a
	}
	aQ = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ == 0 {
		aU = f
		goto x
	}
	i = Y
	goto a
ac:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	z = c
	Z = aP
	goto J
}
func Fn3766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bd, b, S, z, A, T, B, U, C, V, D, be, bf, bg, bh int32
	var W, bi, bj, bk, E, bl, F, X, Y, G, Z, H, aa, bm, ab, bn int32
	var bo, i, bp, ac, ad, bq, br, bs, bt, ae, bu, af, I, bv, ag, bw int32
	var bx, c, ah, ai, J, by, aj, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, p, ak, al, bK, bL, g, K, am, an, ao, ap, bM, L, bN int32
	var j, aq, ar, bO, bP, bQ, as, f, N, bR, bS, k, bT, bU, O, P int32
	var at, au, av, aw, l, ax, ay, bV, az, n, q, aA, aB, aC, aD, aE int32
	var aF, o, aG, aH, aI, aJ, aK, aL, aM, Q, aN, aO, aP, aQ, aR, d int32
	var e, h, r, aS, aT, aU, aV, aW, aX, aY, s, aZ, a0, t, a1, a2 int32
	var u, a3, a4, a5, v, bW, bX, bY, w, a6, a7, x, a8, a9, y, ba int32
	var bb, bc int32
	var bZ, b0 int64
	_, _, _ = bp, bs, bY
	R = 0
	bd = m.G0
	b = bd - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == R {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto f
	}
	if z == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 45932
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bp = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	ac = i + 6745
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 2 {
		goto H
	}
	ad = 3
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, i+124861, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	bc = m.G1
	Fn3457(m, bc+45919, 1416, bc+4472)
	a = m.M
d:
	m.G0 = b + 96
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 45932
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27635
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, v+124861, b+32)
	a = m.M
	goto f
b:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	bu = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[36])))
	I = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ag == ae {
		goto J
	}
	bw = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, I, af)
	a = m.M
	c = bw
K:
	ah = 1421
	ai = 0
	if c != 0 {
		goto L
	}
	d = ai
	e = 0
	h = ah
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if r == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aW = m.G1
	Fn3457(m, aW+45919, h, aW+4472)
	a = m.M
	if e == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
n:
	switch l2 + -2 {
	case 0:
		Y = 1
		goto s
	case 1:
		goto M
	default:
		goto E
	}
o:
	D = 0
	be = m.G1
	bf = Fn3584(m, l3, l1+l2<<2, b+64, D, b+80, l2, z, be+45932, D)
	a = m.M
	if bf < D {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bg != 0 {
		goto N
	}
	bh = m.G17
	W = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < W {
		goto O
	}
	bi = m.G17
	*(*int32)(unsafe.Add(a, uint32(bi))) = W + 1
O:
	bj = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
N:
	if 1 < uint32(l2) {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bk == 0 {
		a5 = l2
		goto r
	}
	E = l2 + 1
	if E == 2 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+80+E<<2)))
	if bl == 0 {
		a5 = E
		goto r
	}
	goto b
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto p
D:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if Y == 0 {
		goto b
	}
	bm = m.G17
	ab = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ab {
		goto U
	}
	bn = m.G17
	*(*int32)(unsafe.Add(a, uint32(bn))) = ab + 1
U:
	bo = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	goto b
M:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	Y = 0
	goto s
F:
	ac = i + 7219
	goto G
H:
	ad = 2
	goto I
J:
	bx = m.Env.PyObject_GetAttr(m, I, af)
	a = m.M
	c = bx
	goto K
L:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G27
	if J != by {
		goto W
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[38])))
	g = Fn3668(m, b+92, bL)
	a = m.M
	if g != 0 {
		goto Z
	}
	d = ai
	e = 0
	h = ah
	goto a
u:
	d = 0
	e = g
	h = 1422
	goto a
v:
	d = 0
	e = aQ
	h = aR
	goto a
w:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aQ = aO
	aR = aP
	goto v
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ < 1073741824 {
		goto ab
	}
	aK = m.G1
	Fn3457(m, aK+45919, 1421, aK+4472)
	a = m.M
	goto e
W:
	bz = m.G26
	if J != bz {
		goto ac
	}
	bA = m.G26
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+44))
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = bC
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p == 0 {
		goto aa
	}
	goto Y
ac:
	bD = m.G10
	if J == bD {
		bE = m.G10
		bF = *(*int32)(unsafe.Add(a, uint32(bE)+44))
		bG = m.T0[bF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = bG
		goto x
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[37])))
	bJ = m.Env.PyObject_Format(m, c, bI)
	a = m.M
	p = bJ
	goto x
Z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto y
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	if an != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[30])))
	L = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[39])))
	bN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bM, L, bN)
	a = m.M
	if j == ao {
		goto ad
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		f = j
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aq + 1
	f = j
z:
	N = 1422
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[40])))
	k = m.Env.PyUnicode_Concat(m, g, bS)
	a = m.M
	if k == 0 {
		d = f
		e = g
		h = N
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = m.G12
	if bT == bU {
		goto ae
	}
	l = f
	ax = b + 68
	ay = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	az = 0
	n = Fn3468(m, l, ax, ay, az)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if q == az {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if n == 0 {
		aQ = g
		aR = N
		goto v
	}
	o = 0
	Fn3505(m, n, o, o, o)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		d = o
		e = g
		h = N
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = 1422
	if aH == 0 {
		aN = n
		aO = g
		aP = aI
		goto w
	}
	d = o
	e = g
	h = aI
	goto a
ad:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ag
	}
	bO = m.G22
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, ar, bP)
	a = m.M
	if bQ == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	as = Fn3476(m, L)
	a = m.M
	if as == 0 {
		goto u
	}
	f = as
	goto z
ae:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
ah:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto C
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	l = P
	ax = b + 64
	ay = 2
	goto af
ab:
	aL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = 1421
	Q = 0
	if aL != 0 {
		d = Q
		e = Q
		h = aM
		goto a
	}
	aN = c
	aO = Q
	aP = aM
	goto w
}
func Fn4077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, ab, aY, x, ac, F, ad, G, ae, H, aZ, a0, I, af, J int32
	var ag, y, a1, a2, a3, K, a4, a5, ah, L, N, ai, a6, aj, ak, O int32
	var l, n, a7, a8, a9, ba, al, c, e, p, bb, am, bc, bd, be, P int32
	var an, bf, bg, ao, bh, bi, ap, bj, z, Q, aq, ar, as, at, q, bk int32
	var au, R, S, T, bl, bm, U, av, bn, V, aw, bo, bp, ax, bq, br int32
	var bs, bt, bu, bv, bw, ay, bx, by, az, bz, W, bA, bB, bC, X, bD int32
	var bE, aA, bF, bG, bH, bI, bJ, aB, bK, bL, bM, bN, bO, bP, bQ, aC int32
	var Y, bR, bS, o, aD, f, aE, Z, bT, bU, aF, d, g, j, aG, bV int32
	var aH, bW, aI, bX, bY, k, aJ, aK, aL, bZ, b0, r, aM, aa, aN, i int32
	var h, A, aO, aP, B, aQ, aR, s, C, b1, b2, b3, D, aS, aT, E int32
	var aU, aV, aW, t, u int32
	var b4 int64
	var b5, b6, v, w float64
	_, _ = a3, b3
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	b4 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto g
	}
	if x == 0 {
		goto q
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto r
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 46028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, y+124861, b)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	aW = m.G1
	Fn3936(m, aW+46000, 259, aW+2454)
	a = m.M
	t = 0
	u = b
i:
	m.G0 = u + 80
	return t
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 46028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27635
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, C+124861, b+32)
	a = m.M
	goto g
z:
	s = l + 2
	goto f
A:
	s = l + 3
	goto f
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G10
	if p != bb {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G10
	if am != bc {
		goto C
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bd = m.G18
	if base.F64_ne(b6, b5) != 0 {
		goto a
	}
	d = bd
	g = 1
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto D
	}
	if 1073741823 < j {
		goto s
	}
	aG = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bV = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[43])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aI == 0 {
		goto E
	}
	bX = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	k = bX
F:
	if k == 0 {
		goto t
	}
	aJ = m.Env.PySequence_Contains(m, k, e)
	a = m.M
	if aJ < 0 {
		aa = k
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bZ = m.G17
	b0 = m.G18
	if aJ == 1 {
		goto G
	}
	r = bZ
H:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		i = r
		h = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM + 1
	i = r
	h = b
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if A == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if B == 0 {
		t = i
		u = h
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		t = i
		u = h
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		t = i
		u = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = i
	u = h
	goto i
v:
	ah = (2 - l2) & 3
	if ah == 0 {
		O = l2
		goto I
	}
	L = l2
	N = b + 72 + l2<<2
	ai = ah
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a6 == 0 {
		s = L
		goto f
	}
	aj = L + 1
	ak = ai + -1
	if ak != 0 {
		L = aj
		N = N + 4
		ai = ak
		goto J
	}
	O = aj
I:
	if uint32(l2+1) < 3 {
		goto j
	}
	l = O
	n = b + 72 + O<<2
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a7 == 0 {
		s = l
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a8 != 0 {
		goto L
	}
	s = l + 1
	goto f
w:
	K = 0
	a4 = m.G1
	a5 = Fn4020(m, l3, ac, b+56, K, b+72, l2, x, a4+46028, K)
	a = m.M
	if a5 < K {
		goto g
	}
	goto v
q:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto j
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = 0
	aZ = m.G1
	a0 = Fn4020(m, l3, ac, b+56, H, b+72, l2, x, aZ+46028, H)
	a = m.M
	if a0 < H {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto v
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto r
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a9 == 0 {
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ba == 0 {
		goto A
	}
	al = l + 4
	if al != 2 {
		l = al
		n = n + 16
		goto K
	}
	goto j
l:
	Fn3918(m, aa)
	a = m.M
	aN = m.G1
	Fn3936(m, aN+46000, 262, aN+2454)
	a = m.M
	i = 0
	h = b
	goto e
t:
	aa = 0
	goto l
d:
	aE = m.G18
	Z = base.B2i32(f == aE)
	if f == aE {
		d = f
		g = Z
		goto b
	}
	bT = m.G17
	if f == bT {
		d = f
		g = Z
		goto b
	}
	bU = m.G5
	if f == bU {
		d = f
		g = Z
		goto b
	}
	aF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aF < 0 {
		aa = f
		goto l
	}
	d = f
	g = aF
	goto b
n:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		f = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
	f = o
	goto d
o:
	bS = m.G17
	o = bS
	goto n
p:
	bR = m.G18
	if Y == 0 {
		o = bR
		goto n
	}
	goto o
c:
	aC = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if aC != 0 {
		f = aC
		goto d
	}
	goto t
a:
	bQ = m.G17
	d = bQ
	g = 0
	goto b
B:
	bh = m.G26
	if p != bh {
		goto Q
	}
	bi = m.G18
	if e != c {
		goto R
	}
	d = bi
	g = 1
	goto b
C:
	be = m.G26
	if am != be {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(P) {
		goto S
	}
	an = 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = m.G18
	if base.F64_ne(v, base.F64_convert_i32_s(bf*(an-P&3))) != 0 {
		goto a
	}
	d = bg
	g = an
	goto b
S:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto a
	}
	ao = P & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto T
	}
	if 1 < uint32(ao) {
		goto a
	}
	if base.F64_lt(v, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto a
T:
	if ao == 0 {
		goto a
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto a
U:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = bO - bP
	goto p
Q:
	bq = m.G27
	if p != bq {
		goto V
	}
	br = m.G18
	if e != c {
		goto W
	}
	d = br
	g = 1
	goto b
R:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G26
	if ap != bj {
		goto X
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != Q {
		goto Y
	}
	q = int32(uint32(z) >> 3)
Z:
	bk = m.G18
	if q == 0 {
		o = bk
		goto n
	}
	if q == 1 {
		goto U
	}
	au = q<<2 + 8
	R = e + au
	S = q
	T = c + au
aa:
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bl - bm
	if uint32(S) < 2 {
		Y = U
		goto p
	}
	av = -4
	if U == 0 {
		R = R + av
		S = S + -1
		T = T + av
		goto aa
	}
	Y = U
	goto p
X:
	bn = m.G10
	if ap != bn {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(V) {
		goto ab
	}
	aw = 1
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = m.G18
	if base.F64_ne(w, base.F64_convert_i32_s(bo*(aw-V&3))) != 0 {
		goto a
	}
	d = bp
	g = aw
	goto b
Y:
	aq = 3
	ar = z & aq
	if ar != Q&aq {
		goto o
	}
	as = 3
	at = int32(uint32(z) >> (uint(as) % 32))
	if base.B2i32(at-int32(uint32(Q)>>(uint(as)%32)) != 0)&base.B2i32(ar != 1) != 0 {
		goto o
	}
	q = at
	goto Z
ab:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(w)<<1) {
		goto a
	}
	ax = V & 3
	if base.F64_ge(w, float64(0)) == 0 {
		goto ac
	}
	if 1 < uint32(ax) {
		goto a
	}
	if base.F64_lt(w, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto c
ac:
	if ax == 0 {
		goto a
	}
	if base.F64_gt(w, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto a
V:
	bx = m.G31
	if p != bx {
		goto ad
	}
	by = m.G18
	if e != c {
		goto ae
	}
	d = by
	g = 1
	goto b
W:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G27
	if bs != bt {
		goto c
	}
	bu = m.G17
	bv = m.G18
	bw = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	if bw != 0 {
		goto af
	}
	ay = bu
ag:
	f = ay
	goto d
af:
	ay = bv
	goto ag
ad:
	bI = m.G32
	if p != bI {
		goto c
	}
	bJ = m.G18
	if e != c {
		goto ah
	}
	d = bJ
	g = 1
	goto b
ae:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = m.G31
	if az != bz {
		goto ai
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W != bA {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bB != bC {
		goto a
	}
	X = 1
	bD = m.G18
	if W == X {
		d = bD
		g = X
		goto b
	}
	bE = m.G18
	aA = 16
	bF = m.Env.Memcmp(m, e+aA, c+aA, W)
	a = m.M
	if bF != 0 {
		goto a
	}
	d = bE
	g = X
	goto b
ai:
	bG = m.G32
	if az != bG {
		goto c
	}
	bH = Fn4078(m, e, c)
	a = m.M
	f = bH
	goto d
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G32
	if aB == bK {
		bL = Fn4079(m, e, c)
		a = m.M
		f = bL
		goto d
	}
	bM = m.G31
	if aB != bM {
		goto c
	}
	bN = Fn4080(m, e, c)
	a = m.M
	f = bN
	goto d
D:
	if 1073741823 < j {
		i = d
		h = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	if j == 1073741823 {
		i = d
		h = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		i = d
		h = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = d
	h = b
	goto e
E:
	bY = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	k = bY
	goto F
G:
	r = b0
	goto H
}
func Fn4424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bB, b, bC, Y, Z, al, bD, bE, l, E, bF, bG, bH, F, am int32
	var g, an, o, bI, bJ, e, ao, ap, G, bK, bL, bM, aq, ar, bN, as int32
	var bO, at, bP, bQ, j, au, av, aw, d, H, ax, ay, bR, bS, bT, az int32
	var bU, bV, aA, I, aB, aC, aD, aE, aF, u, bW, aG, bX, aH, bY, bZ int32
	var c, aI, b0, b1, aJ, aK, aL, J, b2, aM, aN, aO, v, aP, f, aa int32
	var K, h, i, b3, b4, aQ, b5, ab, aR, ac, aS, aT, ad, ae, aU, aV int32
	var b6, b7, b8, aW, aX, p, L, aY, aZ, a0, b9, ca, w, x, a1, a2 int32
	var af, ag, a3, a4, n, k, N, O, P, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, y, z, bg, bh, bi, A, B, C, bj, bk, bl, bm int32
	var bn, bo, Q, R, S, ah, ai, aj, T, U, V, W, bp, q, r, s int32
	var t, bq, br, bs, bt, bu, bv, bw, bx, X, by, bz, bA, D int32
	var cb int64
	_, _ = bH, bM
	ak = 0
	bB = m.G0
	b = bB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	bC = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	if l3 == ak {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto a
	}
	if Y == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 19883
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 125320
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, G+124861, b)
	a = m.M
a:
	bA = m.G1
	Fn4121(m, bA+19865, 1843, bA+3506)
	a = m.M
	D = 0
b:
	m.G0 = b + 64
	return D
g:
	if e == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if t == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		D = r
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < by {
		D = r
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bz
	if bz != 0 {
		D = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	D = r
	goto b
c:
	bp = m.G1
	Fn4121(m, bp+19865, W, bp+3506)
	a = m.M
	q = T
	r = 0
	s = U
	t = V
	goto g
H:
	d = Fn4131(m, j, -1, 1)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto I
	}
	if 1073741823 < H {
		goto u
	}
	ax = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G55
	if ay == bR {
		goto J
	}
	bS = m.G55
	bT = m.Env.PyType_IsSubtype(m, ay, bS)
	a = m.M
	if bT == 0 {
		goto K
	}
J:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aA = 0
	I = m.Env.PyObject_VectorcallMethod(m, bV, b+56, int32(-2147483646), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if I != 0 {
		goto M
	}
	ah = aA
	ai = 0
	aj = 1847
w:
	T = ah
	U = ai
	V = d
	W = aj
	goto c
x:
	aw = 0
	T = o
	U = aw
	V = aw
	W = av
	goto c
N:
	bN = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[46])))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if at == 0 {
		goto O
	}
	bP = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	j = bP
P:
	au = 1845
	if j != 0 {
		goto H
	}
	av = au
	goto x
Q:
	if l == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
l:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
R:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	e = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483647), o)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto y
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if e != 0 {
		goto N
	}
	av = 1844
	goto x
s:
	if l2 != 1 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	g = F
	goto l
t:
	bD = m.G1
	bE = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, Y, bD+19883)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bE < 0 {
		goto Q
	}
	if l2 != 0 {
		g = l
		goto l
	}
	if l != 0 {
		g = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 19883
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 125320
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, E+124861, b+32)
	a = m.M
	goto a
F:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = al + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto t
O:
	bQ = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	j = bQ
	goto P
d:
	ah = Q
	ai = R
	aj = S
	goto w
z:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	Q = bm
	R = bn
	S = bo
	goto d
m:
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		Q = B
		R = c
		S = C
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		Q = B
		R = c
		S = C
		goto d
	}
	bl = A
	bm = B
	bn = c
	bo = C
	goto z
e:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh <= 1073741823 {
		goto U
	}
	q = y
	r = bg
	s = z
	t = d
	goto g
A:
	y = be
	z = bf
	goto e
B:
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	be = bc
	bf = bd
	goto A
n:
	h = 0
	i = aa
o:
	if K != 0 {
		goto V
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = m.G14
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b3 != b4 {
		goto W
	}
	if aQ <= i {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b5+i<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aR < 1073741824 {
		aT = aR
		ad = ab
		goto C
	}
	ae = ab
D:
	p = ae
	L = i + 1
X:
	if h == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G12
	if b9 == ca {
		goto Z
	}
	n = c
	k = 0
	N = -2147483647
	O = b + 60
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	P = Fn4130(m, n, O, N)
	a = m.M
	if k == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if P != 0 {
		goto aa
	}
	A = f
	B = p
	C = 1851
	goto m
I:
	aN = 0
	if 1073741823 < H {
		T = o
		U = aN
		V = aN
		W = au
		goto c
	}
	aO = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	v = 0
	aP = 1845
	if aO != 0 {
		T = v
		U = v
		V = v
		W = aP
		goto c
	}
	bl = j
	bm = v
	bn = v
	bo = aP
	goto z
K:
	bW = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[48])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aH == 0 {
		goto ab
	}
	bY = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	c = bY
ac:
	if c != 0 {
		goto ad
	}
	ah = o
	ai = 0
	aj = 1849
	goto w
M:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aE {
		y = aD
		z = aD
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aF
	u = 0
	if aF == u {
		bb = I
		bc = u
		bd = u
		goto B
	}
	y = u
	z = u
	goto e
ab:
	bZ = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	c = bZ
	goto ac
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = m.G14
	if aI == b0 {
		goto ae
	}
	b1 = m.G13
	if aI != b1 {
		goto af
	}
ae:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		f = e
		aa = aJ
		K = aJ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
	aL = 0
	f = e
	aa = aL
	K = aL
	goto n
af:
	J = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if J == 0 {
		Q = o
		R = c
		S = 1850
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b2)+112))
	if aM != 0 {
		f = J
		aa = -1
		K = aM
		goto n
	}
	A = J
	B = 0
	C = 1850
	goto m
f:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		be = h
		bf = c
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		y = h
		z = c
		goto e
	}
	bb = f
	bc = h
	bd = c
	goto B
V:
	aU = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aU != 0 {
		p = aU
		L = i
		goto X
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto f
	}
	b6 = m.G25
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = Fn4159(m, aV, b7)
	a = m.M
	if b8 != 0 {
		goto ag
	}
	A = f
	B = h
	C = 1850
	goto m
C:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aT + 1
	ae = ad
	goto D
W:
	if aQ <= i {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f+16+i<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		ae = ac
		goto D
	}
	aT = aS
	ad = ac
	goto C
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
Z:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a2 + 1
ai:
	af = 2
	ag = b + 56
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		n = w
		k = x
		N = af
		O = ag
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		n = w
		k = x
		N = af
		O = ag
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = w
	k = x
	N = af
	O = ag
	goto q
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a9 {
		h = p
		i = L
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	if ba != 0 {
		h = p
		i = L
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = p
	i = L
	goto o
U:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	q = y
	r = bi
	s = z
	t = d
	goto g
}
func Fn5172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, P, a3, s, Q, B, R, C, S, a4, a5, D, T, E, U int32
	var t, a6, a7, a8, a9, ba, V, F, G, W, bb, X, Y, H, l, n int32
	var bc, bd, be, bf, Z, bg, o, bh, c, d, bi, I, bj, bk, bl, bm int32
	var aa, i, bn, bo, bp, bq, br, J, ab, ac, ad, ae, bs, af, ag, bt int32
	var bu, bv, bw, ah, bx, ai, by, bz, u, k, bA, bB, aj, bC, v, bD int32
	var bE, bF, ak, j, al, bG, bH, bI, am, p, an, ao, w, bJ, bK, ap int32
	var aq, bL, ar, as, bM, bN, bO, bP, at, bQ, au, K, av, aw, ax, bR int32
	var ay, az, bS, bT, bU, bV, aA, bW, aB, L, aC, aD, aE, N, aF, aG int32
	var aH, bX, aI, aJ, bY, bZ, b0, b1, aK, b2, aL, g, h, aM, b3, O int32
	var aN, aO, aP, aQ, aR, aS, e, f, aT, aU, x, aV, aW, q, y, b4 int32
	var b5, b6, z, aX, aY, A, aZ, a0, a1, r int32
	var b7 int64
	var b8, b9, ca, cb float64
	_, _ = a8, b6
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	b7 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 54735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+124861, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a1 = m.G1
	Fn5020(m, a1+54704, 718, a1+1555)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 54735
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, y+124861, b+32)
	a = m.M
	goto d
E:
	q = l + 2
	goto c
F:
	q = l + 3
	goto c
g:
	bg = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[51])))
	bh = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o != bh {
		goto G
	}
	bi = m.G5
	if d != bi {
		goto h
	}
k:
	bs = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[52])))
	if c == af {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G26
	if ag != bt {
		goto I
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu&-6 != 8 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = base.B2i32(bv == 1)
q:
	if N == 0 {
		goto p
	}
H:
	aF = m.G17
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		e = aF
		f = d
		goto b
	}
	aH = m.G17
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	e = aH
	f = d
b:
	if f == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = e
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		r = e
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		r = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = e
	goto f
r:
	V = (2 - l2) & 3
	if V == 0 {
		H = l2
		goto J
	}
	F = l2
	G = b + 56 + l2<<2
	W = V
K:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if bb == 0 {
		q = F
		goto c
	}
	X = F + 1
	Y = W + -1
	if Y != 0 {
		F = X
		G = G + 4
		W = Y
		goto K
	}
	H = X
J:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = H
	n = b + 56 + H<<2
L:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc == 0 {
		q = l
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bd != 0 {
		goto M
	}
	q = l + 1
	goto c
B:
	a9 = m.G1
	ba = Fn5123(m, l3, Q, b+64, b+56, l2, s, a9+54735)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto r
n:
	if l2 != 2 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn5123(m, l3, Q, b+64, b+56, l2, s, a4+54735)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto o
M:
	be = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bf == 0 {
		goto F
	}
	Z = l + 4
	if Z != 2 {
		l = Z
		n = n + 16
		goto L
	}
	goto g
i:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		e = aQ
		f = d
		goto b
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	e = aS
	f = d
	goto b
s:
	aN = m.G18
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		e = aN
		f = d
		goto b
	}
	aP = m.G18
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	e = aP
	f = d
	goto b
m:
	if O == 0 {
		goto i
	}
	goto s
a:
	Fn4998(m, g)
	a = m.M
	aM = m.G1
	Fn5020(m, aM+54704, h, aM+1555)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = 0
	f = b3
	goto b
p:
	bX = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[53])))
	if c == aI {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G26
	if aJ != bY {
		goto R
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ&-6 != 8 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = base.B2i32(b0 == 2)
	goto m
S:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[54])))
	if bz == 0 {
		goto t
	}
	u = 0
	k = 727
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[55])))
	aj = Fn5167(m, d, bB)
	a = m.M
	if aj < u {
		g = u
		h = k
		goto a
	}
	if aj != 0 {
		goto t
	}
	bC = m.G1
	v = m.Env.PyObject_Repr(m, d)
	a = m.M
	if v == 0 {
		g = u
		h = k
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[56])))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bF = m.G27
	if bE == bF {
		j = v
		goto T
	}
	ak = Fn5162(m, v, bD)
	a = m.M
	if ak == 0 {
		g = u
		h = k
		goto a
	}
	j = ak
T:
	al = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	p = Fn5148(m, b+64, 3, bI+42, am<<25>>31+int32(uint32(am)>>2)&7)
	a = m.M
	if p != 0 {
		goto U
	}
	g = j
	h = k
	goto a
u:
	if ae == 0 {
		goto S
	}
	goto k
h:
	aa = 719
	i = m.Env.PyObject_RichCompare(m, d, o, int32(2))
	a = m.M
	if i != 0 {
		goto V
	}
	g = 0
	h = aa
	goto a
G:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G10
	if I == bj {
		goto h
	}
	bk = m.G26
	if I != bk {
		goto W
	}
	if d == o {
		goto k
	}
	goto h
W:
	bl = m.G27
	if I != bl {
		goto h
	}
	if d == o {
		goto k
	}
	bm = m.Env.PyUnicode_Equal(m, d, o)
	a = m.M
	ae = base.B2i32(bm != 0)
	goto u
V:
	bn = m.G18
	if i == bn {
		goto v
	}
	bo = m.G17
	if i == bo {
		goto v
	}
	bp = m.G5
	if i != bp {
		goto X
	}
v:
	bq = m.G18
	J = base.B2i32(i == bq)
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto w
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	ad = 0
	if J < ad {
		g = ad
		h = aa
		goto a
	}
	ae = J
	goto u
X:
	br = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	J = br
	goto Y
I:
	bw = m.G10
	if ag == bw {
		b8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		N = base.F64_eq(b8, float64(1))
		goto q
	}
	ah = 0
	bx = m.Env.PyObject_RichCompare(m, c, af, int32(2))
	a = m.M
	ai = Fn5146(m, bx)
	a = m.M
	if ah <= ai {
		N = ai
		goto q
	}
	g = ah
	h = 720
	goto a
t:
	bL = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[53])))
	if c == ar {
		goto Z
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G26
	if as != bM {
		goto aa
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bN&-6 != 8 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = base.B2i32(bO == 2)
y:
	if K == 0 {
		goto x
	}
Z:
	av = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		e = av
		f = d
		goto b
	}
	ax = m.G17
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	e = ax
	f = d
	goto b
U:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	w = 0
	bJ = m.G57
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Fn5055(m, bK, p, w)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		g = w
		h = k
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		g = w
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = w
	h = k
	goto a
x:
	bR = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[59])))
	if c == ay {
		goto ab
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G26
	if az != bS {
		goto ac
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bT&-6 != 8 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = base.B2i32(bU == 3)
A:
	if L == 0 {
		goto i
	}
ab:
	aC = m.G18
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		e = aC
		f = d
		goto b
	}
	aE = m.G18
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	e = aE
	f = d
	goto b
aa:
	bP = m.G10
	if as == bP {
		b9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		K = base.F64_eq(b9, float64(2))
		goto y
	}
	at = 0
	bQ = m.Env.PyObject_RichCompare(m, c, ar, int32(2))
	a = m.M
	au = Fn5146(m, bQ)
	a = m.M
	if at <= au {
		K = au
		goto y
	}
	g = at
	h = 728
	goto a
ac:
	bV = m.G10
	if az == bV {
		ca = *(*float64)(unsafe.Add(a, uint32(c)+8))
		L = base.F64_eq(ca, float64(3))
		goto A
	}
	aA = 0
	bW = m.Env.PyObject_RichCompare(m, c, ay, int32(2))
	a = m.M
	aB = Fn5146(m, bW)
	a = m.M
	if aA <= aB {
		L = aB
		goto A
	}
	g = aA
	h = 731
	goto a
R:
	b1 = m.G10
	if aJ == b1 {
		cb = *(*float64)(unsafe.Add(a, uint32(c)+8))
		O = base.F64_eq(cb, float64(2))
		goto m
	}
	aK = 0
	b2 = m.Env.PyObject_RichCompare(m, c, aI, int32(2))
	a = m.M
	aL = Fn5146(m, b2)
	a = m.M
	if aK <= aL {
		O = aL
		goto m
	}
	g = aK
	h = 723
	goto a
}
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aV, b, H, o, I, w, J, x, K, y, L, aW, aX, z, N int32
	var A, O, B, P, p, aY, aZ, a0, a1, a2, Q, R, C, D, a3, E int32
	var F, g, h, a4, a5, a6, a7, S, a8, T, i, j, c, a9, U, ba int32
	var bb, V, W, bc, X, bd, Y, be, bf, Z, bg, aa, bh, ab, bi, bj int32
	var bk, bl, ac, bm, ad, bn, ae, bo, bp, bq, br, af, bs, ag, bt, ah int32
	var bu, bv, bw, bx, ai, by, aj, bz, ak, bA, bB, bC, bD, al, bE, am int32
	var bF, an, bG, bH, bI, bJ, ao, e, bK, ap, bL, aq, bM, bN, ar, as int32
	var at, f, bO, au, bP, av, bQ, bR, aw, ax, ay, bS, az, bT, aA, bU int32
	var bV, bW, bX, aB, aC, aD, aE, q, r, aF, aG, d, aH, k, aI, aJ int32
	var aK, aL, aM, aN, l, s, bY, bZ, b0, t, aO, aP, u, aQ, aR, v int32
	var aS, aT, aU, n int32
	var b1, b2 int64
	_, _ = a0, b0
	G = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	b1 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	if l3 == G {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, p+124861, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aU = m.G1
	Fn5199(m, aU+89088, 85, aU+3164)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, s+124861, b+32)
	a = m.M
	goto c
u:
	l = h + 2
	goto b
v:
	l = h + 3
	goto b
w:
	l = l2 + D
	goto b
f:
	a8 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[62])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if U == 0 {
		goto x
	}
	ba = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, j)
	a = m.M
	V = ba
y:
	W = 0
	if W <= V {
		goto z
	}
	d = 90
a:
	aH = m.G1
	Fn5199(m, aH+89088, d, aH+3164)
	a = m.M
	k = W
m:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		n = k
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		n = k
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = k
	goto e
o:
	Q = 3
	R = l2 & Q
	if R == Q {
		F = l2
		goto A
	}
	C = b + 80 + l2<<2
	D = 0
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a3 == 0 {
		goto w
	}
	E = D + 1
	if R^E != 3 {
		C = C + 4
		D = E
		goto B
	}
	F = l2 + E
A:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 80 + F<<2
	h = F
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a4 == 0 {
		l = h
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a5 != 0 {
		goto D
	}
	l = h + 1
	goto b
r:
	a1 = m.G1
	a2 = Fn5240(m, l3, I, b+64, b+80, l2, o, a1+94045)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto o
j:
	if l2 != 3 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	aW = m.G1
	aX = Fn5240(m, l3, I, b+64, b+80, l2, o, aW+94045)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto k
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto l
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a6 == 0 {
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a7 == 0 {
		goto v
	}
	S = h + 4
	if S != 3 {
		g = g + 16
		h = S
		goto C
	}
	goto f
x:
	bb = m.Env.PyObject_SetAttr(m, c, T, j)
	a = m.M
	V = bb
	goto y
z:
	bc = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[63])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if Y == 0 {
		goto K
	}
	be = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, i)
	a = m.M
	Z = be
L:
	if 0 <= Z {
		goto M
	}
	d = 94
	goto a
K:
	bf = m.Env.PyObject_SetAttr(m, c, X, i)
	a = m.M
	Z = bf
	goto L
M:
	bg = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[64])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bh)+76))
	if ab == 0 {
		goto N
	}
	bi = m.G5
	bj = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, bi)
	a = m.M
	ac = bj
O:
	if 0 <= ac {
		goto P
	}
	d = 108
	goto a
N:
	bk = m.G5
	bl = m.Env.PyObject_SetAttr(m, c, aa, bk)
	a = m.M
	ac = bl
	goto O
P:
	bm = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[65])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if ae == 0 {
		goto Q
	}
	bo = m.G17
	bp = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, bo)
	a = m.M
	af = bp
R:
	if 0 <= af {
		goto S
	}
	d = 116
	goto a
Q:
	bq = m.G17
	br = m.Env.PyObject_SetAttr(m, c, ad, bq)
	a = m.M
	af = br
	goto R
S:
	bs = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[66])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if ah == 0 {
		goto T
	}
	bu = m.G17
	bv = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, bu)
	a = m.M
	ai = bv
U:
	if 0 <= ai {
		goto V
	}
	d = 125
	goto a
T:
	bw = m.G17
	bx = m.Env.PyObject_SetAttr(m, c, ag, bw)
	a = m.M
	ai = bx
	goto U
V:
	by = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[67])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if ak == 0 {
		goto W
	}
	bA = m.G17
	bB = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, bA)
	a = m.M
	al = bB
X:
	if 0 <= al {
		goto Y
	}
	d = 129
	goto a
W:
	bC = m.G17
	bD = m.Env.PyObject_SetAttr(m, c, aj, bC)
	a = m.M
	al = bD
	goto X
Y:
	bE = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[68])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	if an == 0 {
		goto Z
	}
	bG = m.G17
	bH = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, bG)
	a = m.M
	ao = bH
aa:
	if 0 <= ao {
		goto ab
	}
	d = 130
	goto a
Z:
	bI = m.G17
	bJ = m.Env.PyObject_SetAttr(m, c, am, bI)
	a = m.M
	ao = bJ
	goto aa
ab:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e == 0 {
		d = 135
		goto a
	}
	bK = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[69])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if aq == 0 {
		goto ac
	}
	bM = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, e)
	a = m.M
	ar = bM
ad:
	if 0 <= ar {
		goto ae
	}
	q = 135
	r = e
af:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		d = q
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = q
	goto a
ac:
	bN = m.Env.PyObject_SetAttr(m, c, ap, e)
	a = m.M
	ar = bN
	goto ad
ae:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		d = 139
		goto a
	}
	bO = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[70])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bP)+76))
	if av == 0 {
		goto ag
	}
	bQ = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, f)
	a = m.M
	aw = bQ
ah:
	if 0 <= aw {
		goto ai
	}
	q = 139
	r = f
	goto af
ag:
	bR = m.Env.PyObject_SetAttr(m, c, au, f)
	a = m.M
	aw = bR
	goto ah
ai:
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
	bS = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[71])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aA == 0 {
		goto aj
	}
	bU = m.G17
	bV = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, bU)
	a = m.M
	aB = bV
ak:
	if 0 <= aB {
		goto al
	}
	d = 142
	goto a
aj:
	bW = m.G17
	bX = m.Env.PyObject_SetAttr(m, c, az, bW)
	a = m.M
	aB = bX
	goto ak
al:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		k = aC
		goto m
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	k = aE
	goto m
}
func Fn6145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, V, aX, w, W, E, X, F, Y, aY, aZ, G, Z, H, aa int32
	var x, a0, a1, a2, a3, a4, ab, I, J, ac, a5, ad, ae, K, k, l int32
	var a6, a7, a8, a9, af, f, c, ag, ba, bb, ah, bc, bd, be, e, bf int32
	var o, bg, bh, L, bi, bj, bk, g, bl, bm, bn, bo, bp, N, ai, aj int32
	var bq, p, ak, al, am, an, br, bs, ao, bt, bu, bv, n, bw, bx, ap int32
	var aq, ar, as, at, au, by, bz, av, bA, bB, bC, d, bD, q, bE, bF int32
	var O, bG, bH, bI, aw, h, bJ, bK, bL, bM, bN, P, ax, ay, bO, r int32
	var az, aA, aB, bP, bQ, aC, bR, bS, bT, Q, aD, aE, aF, aG, aH, s int32
	var t, aI, aJ, aK, aL, i, aM, R, aN, S, y, bU, z, T, U, aO int32
	var j, A, aP, aQ, u, B, bV, bW, bX, C, aR, aS, D, aT, aU, aV int32
	var v int32
	var bY int64
	_, _ = a2, bX
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bY = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	if l3 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 81372
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, x+124861, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	aV = m.G1
	Fn5700(m, aV+81336, 2820, aV+3818)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 81372
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27635
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, B+124861, b+32)
	a = m.M
	goto c
E:
	u = k + 2
	goto b
F:
	u = k + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G16
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[74])))
	if ag == ba {
		goto G
	}
	bc = m.G35
	if ag != bc {
		goto H
	}
G:
	bd = Fn5686(m, c, ah)
	a = m.M
	e = bd
I:
	if e != 0 {
		goto J
	}
	i = 2821
a:
	aM = m.G1
	Fn5700(m, aM+81336, i, aM+3818)
	a = m.M
	R = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == R {
		j = R
		goto g
	}
	S = R
	y = aN
p:
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	z = S
	T = y
	U = bU
K:
	if 1073741823 < U {
		j = z
		goto g
	}
	aO = U + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	if aO != 0 {
		j = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = z
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = j
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		v = j
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		v = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = j
	goto e
q:
	ab = (2 - l2) & 3
	if ab == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 72 + l2<<2
	ac = ab
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a5 == 0 {
		u = I
		goto b
	}
	ad = I + 1
	ae = ac + -1
	if ae != 0 {
		I = ad
		J = J + 4
		ac = ae
		goto M
	}
	K = ad
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = K
	l = b + 72 + K<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a6 == 0 {
		u = k
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a7 != 0 {
		goto O
	}
	u = k + 1
	goto b
B:
	a3 = m.G1
	a4 = Fn5903(m, l3, W, b+56, b+72, l2, w, a3+81372)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto q
n:
	if l2 != 2 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aY = m.G1
	aZ = Fn5903(m, l3, W, b+56, b+72, l2, w, aY+81372)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto o
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a8 == 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a9 == 0 {
		goto F
	}
	af = k + 4
	if af != 2 {
		k = af
		l = l + 16
		goto N
	}
	goto f
H:
	be = m.Env.PyObject_GetItem(m, c, ah)
	a = m.M
	e = be
	goto I
J:
	bf = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[75])))
	bg = m.G5
	if o != bg {
		goto T
	}
	bh = m.G5
	if e != bh {
		goto h
	}
	p = 1
i:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if p == 0 {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G16
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[76])))
	if an == br {
		goto W
	}
	bt = m.G35
	if an != bt {
		goto X
	}
W:
	bu = Fn5686(m, c, ao)
	a = m.M
	n = bu
Y:
	if n == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ap = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if ap != 0 {
		S = ap
		y = c
		goto p
	}
	i = 2822
	goto a
u:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	i = aL
	goto a
m:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		i = t
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		i = t
		goto a
	}
	aK = s
	aL = t
	goto u
v:
	s = e
	t = 2821
	goto m
aa:
	bq = m.Env.PyUnicode_Equal(m, e, o)
	a = m.M
	p = base.B2i32(bq != 0)
	goto i
h:
	g = m.Env.PyObject_RichCompare(m, e, o, int32(2))
	a = m.M
	if g == 0 {
		goto v
	}
	bl = m.G18
	if g == bl {
		goto w
	}
	bm = m.G17
	if g == bm {
		goto w
	}
	bn = m.G5
	if g != bn {
		goto ab
	}
w:
	bo = m.G18
	N = base.B2i32(g == bo)
ac:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto x
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if N < 0 {
		goto v
	}
	p = N
	goto i
T:
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G10
	if L == bi {
		goto h
	}
	bj = m.G26
	if L != bj {
		goto ad
	}
	if e != o {
		goto h
	}
	p = 1
	goto i
ad:
	bk = m.G27
	if L != bk {
		goto h
	}
	if e != o {
		goto aa
	}
	p = 1
	goto i
ab:
	bp = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	N = bp
	goto ac
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF <= 1073741823 {
		goto ae
	}
	i = 2822
	goto a
U:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G16
	bz = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[74])))
	if au == by {
		goto af
	}
	bA = m.G35
	if au != bA {
		goto ag
	}
af:
	bB = Fn5686(m, c, av)
	a = m.M
	d = bB
ah:
	if d != 0 {
		goto ai
	}
	i = 2823
	goto a
X:
	bv = m.Env.PyObject_GetItem(m, c, ao)
	a = m.M
	n = bv
	goto Y
ag:
	bC = m.Env.PyObject_GetItem(m, c, av)
	a = m.M
	d = bC
	goto ah
ai:
	bD = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[78])))
	bE = m.G5
	if q != bE {
		goto aj
	}
	bF = m.G5
	if d != bF {
		goto j
	}
	r = 1
k:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if r == 0 {
		goto ak
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G16
	bQ = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[79])))
	if aB == bP {
		goto al
	}
	bR = m.G35
	if aB != bR {
		goto am
	}
al:
	bS = Fn5686(m, c, aC)
	a = m.M
	Q = bS
an:
	if Q != 0 {
		S = Q
		y = c
		goto p
	}
	i = 2824
	goto a
ao:
	bO = m.Env.PyUnicode_Equal(m, d, q)
	a = m.M
	r = base.B2i32(bO != 0)
	goto k
j:
	aw = 2823
	h = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	if h == 0 {
		s = d
		t = aw
		goto m
	}
	bJ = m.G18
	if h == bJ {
		goto z
	}
	bK = m.G17
	if h == bK {
		goto z
	}
	bL = m.G5
	if h != bL {
		goto ap
	}
z:
	bM = m.G18
	P = base.B2i32(h == bM)
aq:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if P < 0 {
		s = d
		t = aw
		goto m
	}
	r = P
	goto k
aj:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = m.G10
	if O == bG {
		goto j
	}
	bH = m.G26
	if O != bH {
		goto ar
	}
	if d != q {
		goto j
	}
	r = 1
	goto k
ar:
	bI = m.G27
	if O != bI {
		goto j
	}
	if d != q {
		goto ao
	}
	r = 1
	goto k
ap:
	bN = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	P = bN
	goto aq
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD <= 1073741823 {
		goto as
	}
	j = c
	goto g
am:
	bT = m.Env.PyObject_GetItem(m, c, aC)
	a = m.M
	Q = bT
	goto an
as:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	z = c
	T = c
	U = aE
	goto K
ae:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	aH = 2822
	if aG != 0 {
		i = aH
		goto a
	}
	aK = f
	aL = aH
	goto u
}
func Fn6495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a1, b, A, B, C, Q, D, R, a2, a3, S, a4, T, a5, U int32
	var E, a6, F, a7, G, a8, a9, ba, bb, k, bc, bd, be, V, l, bf int32
	var bg, bh, H, g, bi, W, X, c, bj, Y, bk, bl, Z, aa, bm, i int32
	var bn, bo, I, bp, bq, br, bs, ab, f, bt, bu, bv, bw, bx, J, ac int32
	var ad, ae, af, by, K, bz, n, ag, ah, bA, bB, bC, ai, aj, bD, L int32
	var bE, o, ak, al, N, am, bF, bG, bH, an, e, bI, ao, bJ, ap, bK int32
	var bL, aq, p, ar, bM, as, bN, at, bO, bP, au, bQ, av, bR, aw, bS int32
	var bT, ax, ay, az, aA, O, aB, d, aC, h, q, aD, aE, r, aF, aG int32
	var s, aH, aI, t, aJ, aK, u, aL, aM, aN, aO, bU, bV, bW, bX, bY int32
	var v, aP, aQ, w, aR, aS, x, aT, aU, y, aV, aW, z, aX, aY, aZ int32
	var j int32
	var a0, bZ, b0, b1 int64
	_, _, _, _ = bb, be, bh, bY
	P = 0
	a1 = m.G0
	b = a1 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	A = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	if l3 == P {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 27635
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, k+124861, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aZ = m.G1
	Fn6399(m, aZ+91768, 83, aZ+2793)
	a = m.M
	j = 0
d:
	m.G0 = b + 160
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H != 0 {
		goto E
	}
	aN = b + 96 | 8
F:
	aO = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, aO+109862, b+48)
	a = m.M
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 27635
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, l+124861, b+64)
	a = m.M
	goto b
q:
	if l2 != 2 {
		goto D
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 94045
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, G+109862, b)
	a = m.M
	goto b
r:
	a2 = m.G1
	a3 = Fn6483(m, l3, l1+l2<<2, b+96, b+128, l2, B, a2+94045)
	a = m.M
	if a3 < 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if S != 0 {
		E = S
		goto G
	}
	a4 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < T {
		goto H
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = T + 1
H:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	E = U
G:
	if 2 <= uint32(l2) {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if a6 == 0 {
		V = l2
		goto t
	}
	F = l2 + 1
	if F == 2 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+128+F<<2)))
	if a7 != 0 {
		goto k
	}
	V = F
	goto t
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	goto r
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	goto s
E:
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g == 0 {
		aN = b + 96 | 12
		goto F
	}
	bi = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[84])))
	X = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if Y == 0 {
		goto K
	}
	bk = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, W, X)
	a = m.M
	Z = bk
L:
	aa = 0
	if aa <= Z {
		goto M
	}
	d = 91
a:
	aC = m.G1
	Fn6399(m, aC+91768, d, aC+2793)
	a = m.M
	h = aa
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if r == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if t == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if u == 0 {
		j = h
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		j = h
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = h
	goto d
K:
	bl = m.Env.PyObject_SetAttr(m, c, W, X)
	a = m.M
	Z = bl
	goto L
M:
	bm = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[85])))
	bn = m.G5
	if i != bn {
		goto N
	}
	bo = m.G5
	if g != bo {
		goto e
	}
p:
	af = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[86])))
	K = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[87])))
	bz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, by, K, bz)
	a = m.M
	if n == 0 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if ag < 1073741824 {
		al = ag
		N = n
		goto v
	}
	e = n
f:
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[88])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	if ap == 0 {
		goto P
	}
	bK = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, e)
	a = m.M
	aq = bK
Q:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq < 0 {
		goto R
	}
	if 1073741823 < p {
		goto w
	}
	ar = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bM = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[89])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bN)+76))
	if at == 0 {
		goto S
	}
	bO = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, H)
	a = m.M
	au = bO
T:
	if 0 <= au {
		goto U
	}
	d = 93
	goto a
V:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto x
	}
	bF = m.G22
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, am, bG)
	a = m.M
	if bH != 0 {
		goto W
	}
	d = 92
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
	e = N
	goto f
X:
	aj = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[86])))
	L = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[90])))
	bE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bD, L, bE)
	a = m.M
	if o == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= ak {
		e = o
		goto f
	}
	al = ak
	N = o
	goto v
y:
	if ae == 0 {
		goto X
	}
	goto p
e:
	ab = 92
	f = m.Env.PyObject_RichCompare(m, g, i, int32(2))
	a = m.M
	if f == 0 {
		d = ab
		goto a
	}
	bt = m.G18
	if f == bt {
		goto z
	}
	bu = m.G17
	if f == bu {
		goto z
	}
	bv = m.G5
	if f != bv {
		goto Y
	}
z:
	bw = m.G18
	J = base.B2i32(f == bw)
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto A
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if J < 0 {
		d = ab
		goto a
	}
	ae = J
	goto y
N:
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = m.G10
	if I == bp {
		goto e
	}
	bq = m.G26
	if I != bq {
		goto aa
	}
	if g == i {
		goto p
	}
	goto e
aa:
	br = m.G27
	if I != br {
		goto e
	}
	if g == i {
		goto p
	}
	bs = m.Env.PyUnicode_Equal(m, g, i)
	a = m.M
	ae = base.B2i32(bs != 0)
	goto y
Y:
	bx = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	J = bx
	goto Z
O:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto B
	}
	bA = m.G22
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ah, bB)
	a = m.M
	if bC != 0 {
		goto ab
	}
	d = 92
	goto a
B:
	ai = Fn6402(m, K)
	a = m.M
	if ai != 0 {
		e = ai
		goto f
	}
	d = 92
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
x:
	an = Fn6402(m, L)
	a = m.M
	if an != 0 {
		e = an
		goto f
	}
	d = 92
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
P:
	bL = m.Env.PyObject_SetAttr(m, c, ao, e)
	a = m.M
	aq = bL
	goto Q
R:
	O = 92
	if 1073741823 < p {
		d = O
		goto a
	}
	aB = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		d = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = O
	goto a
S:
	bP = m.Env.PyObject_SetAttr(m, c, as, H)
	a = m.M
	au = bP
	goto T
U:
	bQ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[91])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aw == 0 {
		goto ac
	}
	bS = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, E)
	a = m.M
	ax = bS
ad:
	if 0 <= ax {
		goto ae
	}
	d = 94
	goto a
ac:
	bT = m.Env.PyObject_SetAttr(m, c, av, E)
	a = m.M
	ax = bT
	goto ad
ae:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		h = ay
		goto u
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	h = aA
	goto u
}
func Fn6656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, bk, b, c, o, I, J, af, K, ag, L, ah, N, ai, O, aj int32
	var P, ak, Q, al, bl, bm, am, bn, an, bo, ao, g, ap, bp, aq, bq int32
	var ar, h, as, br, at, bs, au, i, bt, R, bu, S, bv, T, bw, j int32
	var p, av, aw, q, ax, ay, az, r, aA, U, V, W, X, aB, Y, aC int32
	var Z, aD, aa, aE, bx, aF, by, aG, ab, bz, aH, bA, aI, ac, bB, aJ int32
	var bC, aK, k, bD, aL, aM, bE, bF, bG, d, e, f, bH, bI, bJ, bK int32
	var ad, s, aN, aO, t, aP, aQ, u, aR, aS, v, aT, aU, w, aV, aW int32
	var x, aX, aY, y, aZ, a0, a1, a2, z, A, bL, bM, bN, B, a3, a4 int32
	var C, a5, a6, D, a7, a8, E, a9, ba, F, bb, bc, G, bd, be, H int32
	var bf, bg, bh, bi, bj, l int32
	var ae, bO, bP, bQ, bR int64
	_, _, _ = bD, bG, bN
	n = 0
	bk = m.G0
	b = bk - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == n {
		l = n
		goto b
	}
	o = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	if l3 == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	bD = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto G
	}
	aL = k + 6745
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 4 {
		goto I
	}
	aM = 7
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, k+124861, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if G == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if H == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	bj = m.G1
	Fn6546(m, bj+86936, 89, bj+2985)
	a = m.M
	l = n
b:
	m.G0 = b + 128
	return l
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27635
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, A+124861, b+32)
	a = m.M
	goto e
a:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = Fn6657(m, l0, bH, bI, bJ, bK, e, d, f, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if x == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if y == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a1 {
		l = ad
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		l = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = ad
	goto b
s:
	j = 0
	switch l2 + -4 {
	case 0:
		U = j
		V = j
		W = j
		goto B
	case 1:
		ay = j
		az = j
		goto C
	case 2:
		aw = j
		goto D
	case 3:
		goto K
	default:
		goto F
	}
t:
	bl = m.G1
	bm = Fn6648(m, l3, l1+l2<<2, b+64, c, b+96, l2, I, bl+87172, 1)
	a = m.M
	if bm < 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		g = am
		goto L
	}
	bn = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < an {
		goto M
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = an + 1
M:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	g = ao
L:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ap != 0 {
		h = ap
		goto N
	}
	bp = m.G18
	aq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aq {
		goto O
	}
	bq = m.G18
	*(*int32)(unsafe.Add(a, uint32(bq))) = aq + 1
O:
	ar = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	h = ar
N:
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if as != 0 {
		i = as
		goto P
	}
	br = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < at {
		goto Q
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = at + 1
Q:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	i = au
P:
	if 3 < uint32(l2) {
		d = h
		e = g
		f = i
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bt != 0 {
		goto R
	}
	z = l2
	goto d
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto t
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto u
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto v
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto w
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto x
z:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	goto y
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	goto z
R:
	R = l2 + 1
	if R == 4 {
		d = h
		e = g
		f = i
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bu == 0 {
		z = R
		goto d
	}
	S = l2 + 2
	if S == 4 {
		d = h
		e = g
		f = i
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bv == 0 {
		z = S
		goto d
	}
	T = l2 + 3
	if T == 4 {
		d = h
		e = g
		f = i
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bw == 0 {
		z = T
		goto d
	}
	d = h
	e = g
	f = i
	goto a
B:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aB + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aE {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aE + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if V != 0 {
		ab = V
		goto ad
	}
	bx = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aF {
		goto ae
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aF + 1
ae:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	ab = aG
ad:
	if U != 0 {
		ac = U
		goto af
	}
	bz = m.G18
	aH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aH {
		goto ag
	}
	bA = m.G18
	*(*int32)(unsafe.Add(a, uint32(bA))) = aH + 1
ag:
	aI = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	ac = aI
af:
	if W != 0 {
		d = ac
		e = ab
		f = W
		goto a
	}
	bB = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aJ {
		goto ah
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aJ + 1
ah:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	d = ac
	e = ab
	f = aK
	goto a
C:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	U = az
	V = r
	W = ay
	goto B
D:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	ay = aw
	az = q
	goto C
K:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	aw = p
	goto D
G:
	aL = k + 7219
	goto H
I:
	aM = 4
	goto J
}
func Fn6699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, b, W, bd, w, X, E, Y, F, Z, G, be, bf, H, aa, I int32
	var ab, x, bg, bh, bi, J, bj, bk, ac, K, L, ad, bl, ae, af, N int32
	var j, k, bm, bn, bo, bp, ag, bq, br, y, bs, ah, ai, bt, bu, aj int32
	var bv, bw, bx, O, ak, by, P, bz, p, al, am, bA, bB, bC, an, d int32
	var bD, bE, Q, R, ao, ap, aq, ar, l, q, as, at, S, i, au, av int32
	var aw, ax, ay, bF, T, bG, r, az, aA, bH, bI, bJ, aB, e, bK, bL int32
	var U, V, aC, aD, aE, aF, aG, s, n, aH, bM, bN, aI, c, aJ, aK int32
	var aL, aM, bO, aN, bP, aO, bQ, bR, o, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, g, h, aY, aZ, a0, a1, t, a2, f, z, a3, a4, A, a5 int32
	var a6, u, B, bS, bT, bU, C, a7, a8, D, a9, ba, bb, v int32
	var bV int64
	_, _ = bi, bU
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	bV = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto n
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 10289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, x+124861, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	bb = m.G1
	Fn6546(m, bb+10250, 385, bb+2985)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 10289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27635
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, B+124861, b+32)
	a = m.M
	goto c
C:
	u = j + 2
	goto a
D:
	u = j + 3
	goto a
f:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[98])))
	ah = m.Env.PySequence_Contains(m, y, bs)
	a = m.M
	if 0 <= ah {
		goto E
	}
	t = 387
g:
	a2 = m.G1
	Fn6546(m, a2+10250, t, a2+2985)
	a = m.M
	f = 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		v = f
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		v = f
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		v = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = f
	goto e
p:
	ac = (2 - l2) & 3
	if ac == 0 {
		N = l2
		goto F
	}
	K = l2
	L = b + 56 + l2<<2
	ad = ac
G:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if bl == 0 {
		u = K
		goto a
	}
	ae = K + 1
	af = ad + -1
	if af != 0 {
		K = ae
		L = L + 4
		ad = af
		goto G
	}
	N = ae
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 56 + N<<2
H:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if bm == 0 {
		u = j
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bn != 0 {
		goto I
	}
	u = j + 1
	goto a
z:
	J = 0
	bj = m.G1
	bk = Fn6648(m, l3, X, b+64, J, b+56, l2, w, bj+10289, J)
	a = m.M
	if bk < J {
		goto c
	}
	goto p
n:
	if l2 != 2 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto f
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = 0
	be = m.G1
	bf = Fn6648(m, l3, X, b+64, G, b+56, l2, w, be+10289, G)
	a = m.M
	if bf < G {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto o
I:
	bo = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bo == 0 {
		goto C
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bp == 0 {
		goto D
	}
	ag = j + 4
	if ag != 2 {
		j = ag
		k = k + 16
		goto H
	}
	goto f
E:
	if ah != 1 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bt = m.G16
	bu = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[98])))
	if ai == bt {
		goto O
	}
	bv = m.G35
	if ai != bv {
		goto P
	}
O:
	bw = Fn6700(m, y, aj)
	a = m.M
	O = bw
Q:
	if O != 0 {
		f = O
		goto b
	}
	t = 388
	goto g
N:
	ak = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[99])))
	P = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[100])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, by, P, bz)
	a = m.M
	if p == 0 {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		d = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	d = p
q:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G12
	if bD == bE {
		goto S
	}
	l = 0
	q = d
	as = b + 68
	at = -2147483648
T:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	i = Fn6537(m, q, as, at, S)
	a = m.M
	if l == S {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if i != 0 {
		goto U
	}
	t = 390
	goto g
P:
	bx = m.Env.PyObject_GetItem(m, y, aj)
	a = m.M
	O = bx
	goto Q
R:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto s
	}
	bA = m.G22
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, am, bB)
	a = m.M
	if bC != 0 {
		goto V
	}
	t = 390
	goto g
s:
	an = Fn6549(m, P)
	a = m.M
	if an != 0 {
		d = an
		goto q
	}
	t = 390
	goto g
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
S:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
W:
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	l = R
	q = Q
	as = b + 64
	at = 1
	goto T
U:
	ay = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[99])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[101])))
	bG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, T, bG)
	a = m.M
	if r == 0 {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		e = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	e = r
u:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bL = m.G12
	if bK == bL {
		goto Z
	}
	aG = b + 68
	s = e
	n = 0
	aH = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	aI = 0
	c = Fn6537(m, s, aG, aH, aI)
	a = m.M
	if n == aI {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if c == 0 {
		goto m
	}
	bO = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[98])))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aO == 0 {
		goto ab
	}
	bQ = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, i, aN)
	a = m.M
	o = bQ
ac:
	if o != 0 {
		goto ad
	}
	aV = c
	aW = 393
ae:
	aX = m.G1
	Fn6546(m, aX+10250, aW, aX+2985)
	a = m.M
	g = aV
	h = 0
h:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if g == 0 {
		f = h
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		f = h
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		f = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = h
	goto b
m:
	aV = 0
	aW = 392
	goto ae
Y:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto af
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, aA, bI)
	a = m.M
	if bJ == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aB = Fn6549(m, T)
	a = m.M
	if aB == 0 {
		goto m
	}
	e = aB
	goto u
Z:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aG = b + 64
	s = U
	n = V
	aH = 3
	goto aa
ab:
	bR = m.Env.PyObject_GetAttr(m, i, aN)
	a = m.M
	o = bR
	goto ac
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if c == o {
		goto ai
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR <= 1073741823 {
		goto aj
	}
	g = c
	h = c
	goto h
ai:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		g = c
		h = aS
		goto h
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	g = c
	h = aU
	goto h
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	g = c
	h = c
	goto h
}
func Fn6711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bb, b, bc, O, P, X, Q, bd, be, t, D, bf, bg, bh, E int32
	var Y, q, Z, F, aa, bi, ab, ac, v, bj, G, bk, bl, bm, ad, ae int32
	var bn, af, ag, ah, ai, aj, ak, c, bo, al, bp, am, bq, br, h, n int32
	var bs, bt, bu, bv, an, ao, ap, aq, ar, as, bw, R, bx, w, at, au int32
	var by, bz, bA, av, o, bB, aw, bC, ax, bD, bE, d, ay, az, bF, aA int32
	var bG, aB, bH, bI, i, aC, S, bJ, bK, j, aD, T, aE, aF, aG, bL int32
	var bM, aH, aI, aJ, bN, U, H, aK, g, bO, aL, bP, bQ, aM, bR, bS int32
	var bT, bU, aN, aO, I, aP, aQ, aR, aS, x, V, bV, bW, bX, bY, aT int32
	var J, K, k, aU, bZ, b0, b1, aV, b2, b3, b4, y, aW, b5, b6, b7 int32
	var b8, l, z, A, aX, aY, B, L, aZ, a0, a1, r, p, a2, a3, a4 int32
	var a5, e, f, a6, s, u, a7, a8, N, a9, ba, C int32
	var b9 int64
	_, _, _ = bh, bj, bm
	W = 0
	bb = m.G0
	b = bb - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	bc = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == W {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 73334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 125320
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, G+124861, b)
	a = m.M
b:
	ak = m.G1
	Fn6546(m, ak+73295, 512, ak+2985)
	a = m.M
	C = 0
e:
	m.G0 = b + 64
	return C
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N == 0 {
		C = s
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		C = s
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		C = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	C = s
	goto e
a:
	a6 = m.G1
	Fn6546(m, a6+73295, f, a6+2985)
	a = m.M
	s = 0
	u = e
	goto c
o:
	bo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[105])))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if am == 0 {
		goto C
	}
	bq = m.T0[am].(func(*base.Module, int32, int32) int32)(m, q, al)
	a = m.M
	h = bq
D:
	n = 513
	if h == 0 {
		e = c
		f = n
		goto a
	}
	bs = m.G18
	if h == bs {
		goto p
	}
	bt = m.G17
	if h == bt {
		goto p
	}
	bu = m.G5
	if h != bu {
		goto E
	}
p:
	bv = m.G18
	ap = base.B2i32(h == bv)
F:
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
	if ap == 0 {
		goto G
	}
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[99])))
	R = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[109])))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bw, R, bx)
	a = m.M
	if w == 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		o = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	o = w
r:
	bB = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[110])))
	bC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ax == 0 {
		goto I
	}
	bD = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, o, aw)
	a = m.M
	d = bD
J:
	if d != 0 {
		goto K
	}
	B = o
	L = 0
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if L == 0 {
		e = c
		f = n
		goto a
	}
	a1 = L
L:
	r = a1
	p = 0
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if p == 0 {
		e = c
		f = n
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		e = c
		f = n
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		e = c
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = c
	f = n
	goto a
v:
	bn = *(*int32)(unsafe.Add(a, uint32(F)+152))
	af = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if af != 0 {
		c = af
		goto o
	}
	ag = 512
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		e = ah
		f = ag
		goto a
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	e = aj
	f = ag
	goto a
M:
	if t == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
g:
	Z = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[103])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[104])))
	if aa < 1 {
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bi != 12 {
		goto v
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[104]))) = ac
	v = *(*int32)(unsafe.Add(a, uint32(ab+1011108+ac<<2)+2380))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	bj = m.Env.PyObject_Init(m, v, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
	goto o
l:
	if l2 != 1 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	q = E
	goto g
m:
	Q = 0
	bd = m.G1
	be = Fn6648(m, l3, l1+l2<<2, b+56, Q, b+52, l2, O, bd+73334, Q)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if be < Q {
		goto M
	}
	if l2 != 0 {
		q = t
		goto g
	}
	if t != 0 {
		q = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 73334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 125320
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, D+124861, b+32)
	a = m.M
	goto b
A:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto m
C:
	br = m.Env.PyObject_GetAttr(m, q, al)
	a = m.M
	h = br
	goto D
E:
	an = 0
	ao = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ao < an {
		B = h
		L = an
		goto s
	}
	ap = ao
	goto F
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	K = 515
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		e = c
		f = K
		goto a
	}
	aU = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[111])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[112])))
	b1 = m.Env.PyDict_SetItem(m, k, bZ, b0)
	a = m.M
	if b1 < 0 {
		goto h
	}
	aV = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[113])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[114])))
	b4 = m.Env.PyDict_SetItem(m, k, b2, b3)
	a = m.M
	if b4 < 0 {
		goto h
	}
	y = m.G1
	aW = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	l = Fn6541(m, y+867216, aW, b5, c, b6, b7, b8)
	a = m.M
	if l == aW {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = k
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
	if z == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= A {
		s = l
		u = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
	if A == 1073741823 {
		s = l
		u = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	if A != 0 {
		s = l
		u = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = l
	u = c
	goto c
G:
	x = m.G1
	V = 0
	bV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	bX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[108])))
	aT = Fn6541(m, x+867200, V, bV, V, bW, bX, bY)
	a = m.M
	if aT == V {
		e = c
		f = n
		goto a
	}
	J = aT
	goto f
H:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto P
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		e = c
		f = n
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	av = Fn6549(m, R)
	a = m.M
	if av == 0 {
		e = c
		f = n
		goto a
	}
	o = av
	goto r
I:
	bE = m.Env.PyObject_GetAttr(m, o, aw)
	a = m.M
	d = bE
	goto J
K:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	bF = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[105])))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aB == 0 {
		goto Q
	}
	bH = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, q, aA)
	a = m.M
	i = bH
R:
	if i == 0 {
		a1 = d
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aC + 1
S:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	j = m.Env.PyObject_VectorcallMethod(m, bK, b+56, int32(-2147483647), S)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto j
	}
	T = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		aF = T
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if j == 0 {
		r = d
		p = S
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bM = m.G13
	if bL != bM {
		goto U
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH <= 1073741823 {
		goto V
	}
	g = j
k:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bO)+64))
	if aL == 0 {
		goto W
	}
	bP = m.G1
	bQ = m.Env.Py_EnterRecursiveCall(m, bP+12782)
	a = m.M
	if bQ != 0 {
		r = d
		p = g
		goto d
	}
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, d, g, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		I = aM
		goto x
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR != 0 {
		r = d
		p = g
		goto d
	}
	bS = m.G1
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.Env.PyErr_SetString(m, bU, bS+51519)
	a = m.M
	r = d
	p = g
	goto d
Q:
	bI = m.Env.PyObject_GetAttr(m, q, aA)
	a = m.M
	i = bI
	goto R
y:
	if 1073741823 < U {
		g = H
		goto k
	}
	aK = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		g = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = H
	goto k
U:
	aJ = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if aJ == 0 {
		B = j
		L = d
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	U = bN
	H = aJ
	goto y
V:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	U = aI
	H = j
	goto y
x:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		J = I
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		J = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	J = I
	goto f
W:
	aN = 0
	aO = m.Env.PyObject_Call(m, d, g, aN)
	a = m.M
	if aO == aN {
		r = d
		p = g
		goto d
	}
	I = aO
	goto x
h:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		e = c
		f = K
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		e = c
		f = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = c
	f = K
	goto a
}
func Fn8492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bj, b, Y, K, L, Z, N, bk, bl, aa, bm, ab, bn, ac, O int32
	var ad, bo, ae, bp, af, P, bq, y, br, bs, bt, z, ag, ah, Q, ai int32
	var bu, aj, bv, bw, bx, ak, by, al, bz, R, S, am, e, bA, T, bB int32
	var r, an, A, bC, bD, bE, B, ao, ap, C, aq, ar, as, at, bF, bG int32
	var bH, au, f, bI, av, bJ, aw, bK, bL, c, ax, U, ay, az, bM, aA int32
	var bN, aB, bO, bP, g, aC, bQ, aD, bR, aE, bS, bT, h, aF, bU, aG int32
	var bV, aH, bW, bX, i, bY, bZ, V, W, aI, aJ, aK, aL, p, d, aM int32
	var aN, b0, j, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, s, q, t, u, v, a4, a5, D, E, F, G, a6, a7 int32
	var k, l, n, a8, a9, ba, bb, o, bc, w, H, bd, be, I, bf, bg int32
	var J, bh, bi, x int32
	var b1, b2 int64
	_, _ = bt, bE
	X = 0
	bj = m.G0
	b = bj - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = m.G1
	b1 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	if l3 == X {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 9573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 125320
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, A+124861, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	as = m.G1
	Fn8325(m, as+9457, 901, as+2515)
	a = m.M
	x = 0
c:
	m.G0 = b + 112
	return x
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		x = w
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		x = w
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		x = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	x = w
	goto c
a:
	bc = m.G1
	Fn8325(m, bc+9457, o, bc+2515)
	a = m.M
	w = 0
	goto r
i:
	bI = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[122])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aw == 0 {
		goto D
	}
	bK = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	c = bK
E:
	ax = 915
	if c != 0 {
		goto F
	}
	U = 0
	s = U
	q = f
	t = U
	u = ax
	v = U
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if s == 0 {
		k = t
		l = u
		n = v
		goto k
	}
	D = s
	E = t
	F = u
	G = v
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		k = E
		l = F
		n = G
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		k = E
		l = F
		n = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = E
	l = F
	n = G
k:
	if k == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if n == 0 {
		o = l
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		o = l
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		o = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto a
H:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	bF = m.G22
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, at, bG)
	a = m.M
	if bH != 0 {
		goto I
	}
	o = 915
	goto a
m:
	am = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[120])))
	T = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[121])))
	bB = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bA, T, bB)
	a = m.M
	if r == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
	goto i
p:
	if l2 != 1 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bu = m.G17
	aj = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < aj {
		goto K
	}
	bv = m.G17
	*(*int32)(unsafe.Add(a, uint32(bv))) = aj + 1
K:
	bw = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	bx = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ak {
		goto L
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ak + 1
L:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	bz = m.G17
	R = bz
	S = al
	goto m
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
q:
	N = 0
	bk = m.G1
	bl = Fn8451(m, l3, l1+l2<<2, b+80, N, b+64, l2, K, bk+9573, N)
	a = m.M
	if bl < N {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa != 0 {
		O = aa
		goto M
	}
	bm = m.G17
	ab = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ab {
		goto N
	}
	bn = m.G17
	*(*int32)(unsafe.Add(a, uint32(bn))) = ab + 1
N:
	ac = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	O = ac
M:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad != 0 {
		P = ad
		goto O
	}
	bo = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ae {
		goto P
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ae + 1
P:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	P = af
O:
	if l2 != 0 {
		R = O
		S = P
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bq != 0 {
		R = O
		S = P
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 9573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125320
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+124861, b+32)
	a = m.M
	goto d
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto q
t:
	au = Fn8328(m, T)
	a = m.M
	if au != 0 {
		f = au
		goto i
	}
	o = 915
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
D:
	bL = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	c = bL
	goto E
F:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bM = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[123])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aB == 0 {
		goto R
	}
	bO = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	g = bO
S:
	if g != 0 {
		goto T
	}
	aC = 0
	D = c
	E = aC
	F = 916
	G = aC
	goto G
R:
	bP = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	g = bP
	goto S
T:
	bQ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[124])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aE == 0 {
		goto U
	}
	bS = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = bS
V:
	aF = 0
	if h != 0 {
		goto W
	}
	s = c
	q = g
	t = 0
	u = 917
	v = aF
	goto j
U:
	bT = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = bT
	goto V
W:
	bU = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[125])))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aH == 0 {
		goto X
	}
	bW = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	i = bW
Y:
	if i != 0 {
		goto Z
	}
	s = c
	q = g
	t = h
	u = 918
	v = aF
	goto j
X:
	bX = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	i = bX
	goto Y
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G12
	if bY == bZ {
		goto aa
	}
	p = c
	d = 0
	aM = b + 80 | 4
	aN = -2147483648
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	b0 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[126])))
	if j == 0 {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
ad:
	aP = m.Env.PyObject_Vectorcall(m, p, aM, aN, j)
	a = m.M
	if d == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if aP != 0 {
		w = aP
		goto r
	}
	o = 915
	goto a
aa:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
af:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	p = V
	d = W
	aM = b + 80
	aN = 1
	goto ab
ac:
	if d == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	s = p
	q = g
	t = h
	u = ax
	v = i
	goto j
}
func Fn8525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bj, b, Y, K, L, Z, N, bk, bl, aa, bm, ab, bn, ac, O int32
	var ad, bo, ae, bp, af, P, bq, y, br, bs, bt, z, ag, ah, Q, ai int32
	var bu, aj, bv, bw, bx, ak, by, al, bz, R, S, am, e, bA, T, bB int32
	var r, an, A, bC, bD, bE, B, ao, ap, C, aq, ar, as, at, bF, bG int32
	var bH, au, f, bI, av, bJ, aw, bK, bL, c, ax, U, ay, az, bM, aA int32
	var bN, aB, bO, bP, g, aC, bQ, aD, bR, aE, bS, bT, h, aF, bU, aG int32
	var bV, aH, bW, bX, i, bY, bZ, V, W, aI, aJ, aK, aL, p, d, aM int32
	var aN, b0, j, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, s, q, t, u, v, a4, a5, D, E, F, G, a6, a7 int32
	var k, l, n, a8, a9, ba, bb, o, bc, w, H, bd, be, I, bf, bg int32
	var J, bh, bi, x int32
	var b1, b2 int64
	_, _ = bt, bE
	X = 0
	bj = m.G0
	b = bj - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = m.G1
	b1 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	if l3 == X {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 9573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 125320
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, A+124861, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	as = m.G1
	Fn8325(m, as+9364, 1633, as+2515)
	a = m.M
	x = 0
c:
	m.G0 = b + 112
	return x
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		x = w
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		x = w
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		x = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	x = w
	goto c
a:
	bc = m.G1
	Fn8325(m, bc+9364, o, bc+2515)
	a = m.M
	w = 0
	goto r
i:
	bI = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[122])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aw == 0 {
		goto D
	}
	bK = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	c = bK
E:
	ax = 1647
	if c != 0 {
		goto F
	}
	U = 0
	s = U
	q = f
	t = U
	u = ax
	v = U
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if s == 0 {
		k = t
		l = u
		n = v
		goto k
	}
	D = s
	E = t
	F = u
	G = v
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		k = E
		l = F
		n = G
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		k = E
		l = F
		n = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = E
	l = F
	n = G
k:
	if k == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if n == 0 {
		o = l
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		o = l
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		o = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto a
H:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	bF = m.G22
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, at, bG)
	a = m.M
	if bH != 0 {
		goto I
	}
	o = 1647
	goto a
m:
	am = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[120])))
	T = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[121])))
	bB = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bA, T, bB)
	a = m.M
	if r == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
	goto i
p:
	if l2 != 1 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bu = m.G17
	aj = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < aj {
		goto K
	}
	bv = m.G17
	*(*int32)(unsafe.Add(a, uint32(bv))) = aj + 1
K:
	bw = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	bx = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ak {
		goto L
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ak + 1
L:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	bz = m.G17
	R = bz
	S = al
	goto m
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
q:
	N = 0
	bk = m.G1
	bl = Fn8451(m, l3, l1+l2<<2, b+80, N, b+64, l2, K, bk+9573, N)
	a = m.M
	if bl < N {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa != 0 {
		O = aa
		goto M
	}
	bm = m.G17
	ab = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ab {
		goto N
	}
	bn = m.G17
	*(*int32)(unsafe.Add(a, uint32(bn))) = ab + 1
N:
	ac = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	O = ac
M:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad != 0 {
		P = ad
		goto O
	}
	bo = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ae {
		goto P
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ae + 1
P:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	P = af
O:
	if l2 != 0 {
		R = O
		S = P
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bq != 0 {
		R = O
		S = P
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 9573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125320
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+124861, b+32)
	a = m.M
	goto d
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto q
t:
	au = Fn8328(m, T)
	a = m.M
	if au != 0 {
		f = au
		goto i
	}
	o = 1647
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
D:
	bL = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	c = bL
	goto E
F:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bM = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[123])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aB == 0 {
		goto R
	}
	bO = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	g = bO
S:
	if g != 0 {
		goto T
	}
	aC = 0
	D = c
	E = aC
	F = 1648
	G = aC
	goto G
R:
	bP = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	g = bP
	goto S
T:
	bQ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[124])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aE == 0 {
		goto U
	}
	bS = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = bS
V:
	aF = 0
	if h != 0 {
		goto W
	}
	s = c
	q = g
	t = 0
	u = 1649
	v = aF
	goto j
U:
	bT = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = bT
	goto V
W:
	bU = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[125])))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aH == 0 {
		goto X
	}
	bW = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	i = bW
Y:
	if i != 0 {
		goto Z
	}
	s = c
	q = g
	t = h
	u = 1650
	v = aF
	goto j
X:
	bX = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	i = bX
	goto Y
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G12
	if bY == bZ {
		goto aa
	}
	p = c
	d = 0
	aM = b + 80 | 4
	aN = -2147483648
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	b0 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[126])))
	if j == 0 {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
ad:
	aP = m.Env.PyObject_Vectorcall(m, p, aM, aN, j)
	a = m.M
	if d == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if aP != 0 {
		w = aP
		goto r
	}
	o = 1647
	goto a
aa:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
af:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	p = V
	d = W
	aM = b + 80
	aN = 1
	goto ab
ac:
	if d == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	s = p
	q = g
	t = h
	u = ax
	v = i
	goto j
}
func Fn9006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, J, a3, t, K, B, L, C, N, a4, a5, D, O, E, P int32
	var u, a6, a7, a8, a9, ba, Q, F, G, R, bb, S, T, H, g, h int32
	var bc, bd, be, bf, U, bg, c, V, p, bh, W, X, Y, Z, bi, bj int32
	var aa, bk, bl, bm, i, bn, bo, ab, ac, ad, ae, af, q, d, ag, ah int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, ai, bz, aj, bA, ak, bB int32
	var bC, e, bD, al, bE, am, bF, bG, j, an, ao, bH, bI, v, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, I, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, k, l, aL, aM, aN, n, o, aO, aP, aQ, aR int32
	var aS, f, w, aT, aU, x, aV, aW, r, y, bJ, bK, bL, z, aX, aY int32
	var A, aZ, a0, a1, s int32
	var bM int64
	_, _ = a8, bL
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bM = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto l
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 75919
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a1 = m.G1
	Fn8765(m, a1+75879, 1149, a1+3787)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 75919
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, y+124861, b+32)
	a = m.M
	goto d
E:
	r = g + 2
	goto b
F:
	r = g + 3
	goto b
g:
	bg = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[129])))
	W = m.Env.PySequence_Contains(m, p, bh)
	a = m.M
	if W < V {
		goto i
	}
	if W != 0 {
		goto G
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		goto i
	}
	q = X
H:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto I
	}
	aM = 1151
J:
	aN = m.G1
	Fn8765(m, aN+75879, aM, aN+3787)
	a = m.M
	n = 0
	o = d
n:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if o == 0 {
		f = n
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		f = n
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = f
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		s = f
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = f
	goto f
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 56 + l2<<2
	R = Q
L:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if bb == 0 {
		r = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto L
	}
	H = S
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	g = H
	h = b + 56 + H<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc == 0 {
		r = g
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bd != 0 {
		goto N
	}
	r = g + 1
	goto b
B:
	a9 = m.G1
	ba = Fn8903(m, l3, K, b+64, b+56, l2, t, a9+75919)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto p
l:
	if l2 != 2 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn8903(m, l3, K, b+64, b+56, l2, t, a4+75919)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto m
N:
	be = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bf == 0 {
		goto F
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto M
	}
	goto g
i:
	aS = m.G1
	Fn8765(m, aS+75879, 1150, aS+3787)
	a = m.M
	f = V
	goto c
q:
	n = d
	o = d
	goto n
a:
	aL = m.G1
	Fn8765(m, aL+75879, k, aL+3787)
	a = m.M
	n = 0
	o = l
	goto n
r:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	k = aI
	l = aK
	goto a
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF <= 1073741823 {
		goto T
	}
	k = aB
	l = d
	goto a
U:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aE = m.G1
	Fn8765(m, aE+75879, 1150, aE+3787)
	a = m.M
	f = 0
	goto c
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
V:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = m.G16
	bj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[129])))
	if Z == bi {
		goto W
	}
	bk = m.G35
	if Z != bk {
		goto X
	}
W:
	bl = Fn8924(m, p, aa)
	a = m.M
	i = bl
Y:
	if i == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if ab == 0 {
		goto i
	}
	q = ab
	goto H
X:
	bm = m.Env.PyObject_GetItem(m, p, aa)
	a = m.M
	i = bm
	goto Y
I:
	ag = 0
	ah = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[131])))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[132])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < ag {
		goto k
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[133])))
	bu = m.G18
	bv = m.Env.PyDict_SetItem(m, d, bt, bu)
	a = m.M
	if bv < 0 {
		goto k
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[134])))
	by = m.Env.PyDict_SetItem(m, d, bx, q)
	a = m.M
	if by < 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Z:
	bz = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[135])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ak == 0 {
		goto aa
	}
	bB = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bB
ab:
	if e == 0 {
		goto v
	}
	bD = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[132])))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if am == 0 {
		goto ac
	}
	bF = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	j = bF
ad:
	if j == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483644), int32(0))
	a = m.M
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
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if v != 0 {
		goto ae
	}
	aM = 1152
	goto J
v:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aB = 1152
	if e != 0 {
		goto S
	}
	k = aB
	l = d
	goto a
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		k = 1151
		l = ag
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 1151
	I = 0
	if ax == I {
		aI = ay
		aJ = d
		aK = I
		goto r
	}
	k = ay
	l = I
	goto a
aa:
	bC = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = bC
	goto ab
ac:
	bG = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	j = bG
	goto ad
ae:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto A
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto q
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 1152
	if aG != 0 {
		k = aH
		l = d
		goto a
	}
	aI = aH
	aJ = e
	aK = d
	goto r
}
func Fn9217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, br, b, bs, R, S, af, bt, bu, t, H, bv, bw, bx, I, ag int32
	var v, T, o, ah, by, U, bz, B, ai, J, bA, bB, bC, aj, ak, al int32
	var bD, bE, bF, am, p, bG, bH, V, W, an, ao, ap, aq, ar, w, C int32
	var as, h, at, au, av, aw, X, ax, bI, bJ, ay, az, aA, K, aB, bK int32
	var aC, bL, Y, L, N, O, aD, P, d, D, aE, c, f, i, bM, bN int32
	var aF, bO, Z, aG, aa, aH, ab, aI, ac, aJ, aK, bP, bQ, bR, aL, aM int32
	var aN, aO, ad, g, E, aP, aQ, bS, aR, bT, aS, bU, bV, q, aT, bW int32
	var bX, bY, aU, bZ, b0, e, aV, aW, aX, aY, aZ, a0, a1, b1, b2, a2 int32
	var b3, a3, b4, b5, u, b6, a4, a5, a6, x, y, z, A, a7, a8, a9 int32
	var ba, bb, bc, j, k, l, n, bd, be, bf, bg, bh, bi, bj, bk, F int32
	var bl, r, s, bm, bn, Q, bo, bp, bq, G int32
	var b7 int64
	_, _ = bx, bC
	ae = 0
	br = m.G0
	b = br - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	bs = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	if l3 == ae {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 14683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 125320
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, J+124861, b)
	a = m.M
b:
	bq = m.G1
	Fn9155(m, bq+14650, 137, bq+2093)
	a = m.M
	G = 0
e:
	m.G0 = b + 64
	return G
c:
	if r == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		G = s
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		G = s
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		G = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = s
	goto e
d:
	bl = m.G1
	Fn9155(m, bl+14650, 140, bl+2093)
	a = m.M
	r = F
	s = T
	goto c
a:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if j == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		F = k
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		F = k
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		F = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	F = k
	goto d
u:
	bc = 0
	j = bc
	k = bc
	l = ba
	n = bb
	goto a
v:
	a9 = 0
	ba = a9
	bb = a9
	goto u
k:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = m.G12
	if bG == bH {
		goto H
	}
	ar = b + 60
	w = 0
	C = p
	as = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	h = Fn9148(m, C, ar, as)
	a = m.M
	if w == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	X = 0
	if h != 0 {
		goto J
	}
	ba = X
	bb = 0
	goto u
K:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto L
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, al, bE)
	a = m.M
	if bF == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	am = Fn9158(m, U)
	a = m.M
	if am == 0 {
		goto v
	}
	p = am
	goto k
M:
	if t == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
m:
	T = 0
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == T {
		F = T
		goto d
	}
	ah = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[138])))
	U = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[139])))
	bz = *(*int32)(unsafe.Add(a, uint32(U)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, by, U, bz)
	a = m.M
	if B == 0 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		p = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
	p = B
	goto k
r:
	if l2 != 1 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	v = I
	goto m
s:
	bt = m.G1
	bu = Fn9212(m, l3, l1+l2<<2, b+56, b+52, l2, R, bt+14683)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bu < 0 {
		goto M
	}
	if l2 != 0 {
		v = t
		goto m
	}
	if t != 0 {
		v = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 14683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 125320
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, H+124861, b+32)
	a = m.M
	goto b
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto s
H:
	V = *(*int32)(unsafe.Add(a, uint32(p)+8))
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	ar = b + 56
	w = W
	C = V
	as = 2
	goto I
J:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = m.G14
	if ax == bI {
		goto R
	}
	bJ = m.G13
	if ax != bJ {
		goto S
	}
R:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay <= 1073741823 {
		goto T
	}
	P = 0
	d = h
	D = 0
n:
	aE = 0
	c = aE
	f = aE
	i = P
f:
	if D != 0 {
		goto U
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G14
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bM != bN {
		goto V
	}
	if aF <= i {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bO+i<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aG < 1073741824 {
		ab = Z
		aI = aG
		goto y
	}
	ac = Z
z:
	g = ac
	E = i + 1
W:
	if f == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bS = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[140])))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aS == 0 {
		goto X
	}
	bU = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g, aR)
	a = m.M
	q = bU
Y:
	aT = 0
	if q != 0 {
		goto Z
	}
	a6 = c
aa:
	x = 0
	y = a6
	z = g
	A = aT
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		j = x
		k = y
		l = A
		n = d
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		j = x
		k = y
		l = A
		n = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = x
	k = y
	l = A
	n = d
	goto a
A:
	if 1073741823 < Y {
		P = L
		d = N
		D = O
		goto n
	}
	aD = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		P = L
		d = N
		D = O
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	P = L
	d = N
	D = O
	goto n
S:
	K = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if K != 0 {
		goto ab
	}
	aB = 0
	j = h
	k = aB
	l = X
	n = aB
	goto a
T:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	aA = 0
	Y = az
	L = aA
	N = h
	O = aA
	goto A
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+112))
	if aC == 0 {
		j = h
		k = 0
		l = X
		n = K
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = bL
	L = -1
	N = K
	O = aC
	goto A
ac:
	ad = 0
	if f != 0 {
		x = ad
		y = c
		z = f
		A = ad
		goto p
	}
	j = ad
	k = c
	l = 0
	n = d
	goto a
g:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if f != 0 {
		goto ad
	}
	r = c
	s = o
	goto c
U:
	aJ = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aJ != 0 {
		g = aJ
		E = i
		goto W
	}
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto g
	}
	bP = m.G25
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn9218(m, aK, bQ)
	a = m.M
	if bR == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
	ac = ab
	goto z
V:
	if aF <= i {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		ac = aa
		goto z
	}
	ab = aa
	aI = aH
	goto y
ad:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(aN <= 1073741823) {
		r = c
		s = o
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		r = c
		s = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = c
	s = o
	goto c
X:
	bV = m.Env.PyObject_GetAttr(m, g, aR)
	a = m.M
	q = bV
	goto Y
Z:
	bW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+87)))
	if bX&16 == 0 {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aU == 0 {
		goto C
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, v, q)
	a = m.M
	e = bZ
ae:
	if e != 0 {
		goto af
	}
	x = q
	y = c
	z = g
	A = aT
	goto p
C:
	b0 = m.Env.PyObject_GetAttr(m, v, q)
	a = m.M
	e = b0
	goto ae
af:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aX + 1
ag:
	if c == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	b1 = m.G5
	if e == b1 {
		c = e
		f = g
		i = E
		goto f
	}
	b2 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[140])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if a3 == 0 {
		goto ah
	}
	b4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, g, a2)
	a = m.M
	u = b4
ai:
	if u != 0 {
		goto aj
	}
	a6 = e
	goto aa
ah:
	b5 = m.Env.PyObject_GetAttr(m, g, a2)
	a = m.M
	u = b5
	goto ai
aj:
	b6 = m.Env.PyDict_SetItem(m, o, u, e)
	a = m.M
	if b6 != 0 {
		x = 0
		y = e
		z = g
		A = u
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		c = e
		f = g
		i = E
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		c = e
		f = g
		i = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = e
	f = g
	i = E
	goto f
}
func Fn9400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, a3, b, i, j, W, B, X, C, Y, D, Z, E, aa, F, ab int32
	var G, ac, H, ad, a4, a5, I, ae, J, af, K, ag, L, ah, N, ai int32
	var O, aj, P, ak, k, a6, a7, a8, a9, ba, al, am, Q, R, bb, S int32
	var T, d, e, bc, bd, be, bf, an, ao, bg, bh, bi, bj, c, ap, aq int32
	var bk, ar, g, f, as, at, au, bl, bm, bn, bo, bp, bq, br, bs, av int32
	var aw, ax, ay, az, l, aA, aB, n, aC, aD, o, aE, aF, p, aG, aH int32
	var q, aI, aJ, r, aK, aL, s, aM, aN, h, t, bt, bu, bv, u, aO int32
	var aP, v, aQ, aR, w, aS, aT, x, aU, aV, y, aW, aX, z, aY, aZ int32
	var A, a0, a1, a2 int32
	var U, bw, bx, by, bz int64
	_, _, _ = a8, bp, bv
	V = 0
	a3 = m.G0
	b = a3 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	i = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	if l3 == V {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto t
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 38829
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, k+124861, b+16)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	a2 = m.G1
	Fn9355(m, a2+38790, 40, a2+4187)
	a = m.M
e:
	m.G0 = b + 144
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 38829
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 27635
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, t+124861, b+48)
	a = m.M
	goto c
G:
	h = e + 2
	goto b
H:
	h = e + 3
	goto b
I:
	h = l2 + R
	goto b
f:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	bi = m.G44
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	c = Fn9358(m, bj, b+84, -2147483647)
	a = m.M
	if c == ao {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if aq&1073741824 == 0 {
		goto J
	}
	m.Env.PyErr_SetObject(m, ap, c)
	a = m.M
a:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	az = m.G1
	Fn9355(m, az+38790, 69, az+4187)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if n == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o == 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if p == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if r == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
A:
	al = 3
	am = l2 & al
	if am == al {
		T = l2
		goto K
	}
	Q = b + 112 + l2<<2
	R = 0
L:
	bb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bb == 0 {
		goto I
	}
	S = R + 1
	if am^S != 3 {
		Q = Q + 4
		R = S
		goto L
	}
	T = l2 + S
K:
	if uint32(l2+-4) < 3 {
		goto f
	}
	d = b + 112 + T<<2
	e = T
M:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc == 0 {
		h = e
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bd != 0 {
		goto N
	}
	h = e + 1
	goto b
D:
	a9 = m.G1
	ba = Fn9401(m, l3, W, b+80, b+112, l2, j, a9+38829)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto A
t:
	if l2 != 7 {
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	goto f
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	a4 = m.G1
	a5 = Fn9401(m, l3, W, b+80, b+112, l2, j, a4+38829)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 6 < uint32(l2) {
		goto f
	}
	goto A
v:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	goto u
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	goto v
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	goto w
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	goto x
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	goto y
E:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	goto z
N:
	be = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if be == 0 {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bf == 0 {
		goto H
	}
	an = e + 4
	if an != 7 {
		d = d + 16
		e = an
		goto M
	}
	goto f
J:
	if -1 < aq {
		goto B
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bk&64 == 0 {
		goto B
	}
	ar = 0
	g = m.Env.PyTuple_New(m, ar)
	a = m.M
	if g == ar {
		goto a
	}
	f = m.Env.PyObject_Call(m, c, g, int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if f == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if bl&64 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	bm = m.G1
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, bm+109930, b)
	a = m.M
ad:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
ac:
	m.Env.PyErr_SetObject(m, c, f)
	a = m.M
	goto ad
B:
	bq = m.G1
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	m.Env.PyErr_SetString(m, bs, bq+47778)
	a = m.M
	goto a
}
func Fn9409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aW, b, e, C, D, O, E, P, aX, aY, Q, aZ, R, a0, S int32
	var g, a1, a2, T, a3, a4, a5, a6, U, a7, a8, a9, ba, V, bb, bc int32
	var bd, be, W, bf, bg, bh, bi, X, bj, bk, bl, bm, Y, bn, bo, bp int32
	var F, bq, G, Z, H, aa, br, c, bs, ab, ac, bt, ad, bu, bv, ae int32
	var I, bw, bx, af, h, by, bz, bA, bB, bC, J, bD, bE, ag, bF, bG int32
	var K, bH, bI, ah, bJ, bK, L, bL, bM, ai, d, bN, aj, bO, i, ak int32
	var al, j, am, an, ao, ap, k, aq, ar, l, as, at, n, au, av, o int32
	var aw, ax, p, ay, az, bP, q, aA, bQ, aB, bR, bS, aC, r, bT, bU int32
	var bV, s, aD, aE, t, aF, aG, u, aH, aI, v, aJ, aK, w, aL, aM int32
	var x, aN, aO, y, aP, aQ, z, aR, aS, A, aT, aU, aV, f int32
	var B, bW, bX, bY, bZ, b0 int64
	_, _ = bA, bV
	N = 0
	aW = m.G0
	b = aW - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	e = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == N {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 40922
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, h+124861, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if A == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aV = m.G1
	Fn9355(m, aV+40876, 110, aV+4187)
	a = m.M
	f = 0
b:
	m.G0 = b + 160
	return f
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 40922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, r+124861, b+32)
	a = m.M
	goto d
c:
	bN = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aj {
		goto C
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aj + 1
C:
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j == 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if k == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if l == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if n == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o == 0 {
		goto r
	}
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if p == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bP = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if q == 0 {
		f = bP
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = m.G5
	if 1073741823 < aA {
		f = bQ
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	bR = m.G5
	if aB != 0 {
		f = bR
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bS = m.G5
	f = bS
	goto b
y:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	if 1073741823 < J {
		goto D
	}
	bE = m.G5
	ag = J + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ag
	K = ag
E:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
	if 1073741823 < K {
		goto F
	}
	bI = m.G5
	ah = K + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ah
	L = ah
G:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	if 1073741823 < L {
		goto H
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = L + 1
H:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai
	d = ai
	goto c
z:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	J = bC
	goto y
t:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	br = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(br)))
	if c < 1073741824 {
		goto K
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	bt = *(*int32)(unsafe.Add(a, uint32(ac)))
	I = bt
M:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	if 1073741823 < I {
		goto z
	}
	bx = m.G5
	af = I + 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = af
	J = af
	goto y
u:
	aX = m.G1
	aY = Fn9401(m, l3, l1+l2<<2, b+64, b+112, l2, C, aX+40922)
	a = m.M
	if aY < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q != 0 {
		g = Q
		goto N
	}
	aZ = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < R {
		goto O
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = R + 1
O:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	g = S
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a1 != 0 {
		goto P
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto Q
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
Q:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a5 != 0 {
		goto R
	}
	a6 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < U {
		goto S
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = U + 1
S:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a9 != 0 {
		goto T
	}
	ba = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < V {
		goto U
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = V + 1
U:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
T:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bd != 0 {
		goto V
	}
	be = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < W {
		goto W
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = W + 1
W:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
V:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bh != 0 {
		goto X
	}
	bi = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < X {
		goto Y
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = X + 1
Y:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
X:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bl != 0 {
		goto Z
	}
	bm = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Y {
		goto aa
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = Y + 1
aa:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
Z:
	if 1 < uint32(l2) {
		d = g
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bp == 0 {
		aC = l2
		goto w
	}
	F = l2 + 1
	if F == 2 {
		d = g
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+112+F<<2)))
	if bq == 0 {
		aC = F
		goto w
	}
	d = g
	goto c
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	goto u
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	goto v
ad:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	if c < 1073741822 {
		goto ae
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	goto z
K:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	if c != 1073741823 {
		goto ad
	}
	goto L
ae:
	bv = m.G5
	ae = c + 3
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae
	I = ae
	goto M
D:
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	K = bG
	goto E
F:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	L = bK
	goto G
}
func Fn9821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, T, ba, t, U, E, V, F, W, bb, bc, G, X, H, Y int32
	var u, bd, be, bf, bg, bh, Z, I, J, aa, bi, ab, ac, K, g, h int32
	var bj, bk, bl, bm, ad, ae, c, af, d, ag, bn, L, bo, l, ah, ai int32
	var bp, bq, br, aj, e, ak, v, al, am, an, bs, bt, w, ao, ap, aq int32
	var ar, i, as, bu, bv, N, O, at, au, av, aw, ax, ay, j, n, o int32
	var az, aA, aB, aC, x, aD, bw, bx, by, aE, bz, f, bA, bB, P, Q int32
	var aF, aG, aH, aI, aJ, p, k, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, R, S, aW, aX, q, y, aY, aZ, z, a0, a1, A, a2 int32
	var a3, r, B, bC, bD, bE, C, a4, a5, D, a6, a7, a8, s int32
	var bF int64
	_, _, _ = bf, by, bE
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	T = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bF = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto k
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto l
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 58829
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 27635
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+124861, b+16)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if D == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	a8 = m.G1
	Fn9657(m, a8+58778, 1719, a8+2429)
	a = m.M
	s = 0
d:
	m.G0 = b + 96
	return s
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 58829
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 27635
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, B+124861, b+48)
	a = m.M
	goto b
C:
	r = g + 2
	goto a
D:
	r = g + 3
	goto a
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
E:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ag = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[153])))
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[154])))
	bo = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bn, L, bo)
	a = m.M
	if l == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		e = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
	e = l
m:
	ak = m.Env.PyObject_IsInstance(m, c, e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak == -1 {
		goto G
	}
	if 1073741823 < v {
		goto n
	}
	al = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if ak != 0 {
		goto H
	}
	i = c
g:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
I:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G12
	if bu == bv {
		goto J
	}
	ax = -2147483647
	ay = b + 76
	j = 0
	n = d
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	o = Fn9643(m, n, ay, ax)
	a = m.M
	if j == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if o != 0 {
		goto L
	}
	R = i
	S = 1722
p:
	aW = m.G1
	Fn9657(m, aW+58778, S, aW+2429)
	a = m.M
	aX = R
M:
	q = 0
	y = aX
N:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		s = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		s = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		s = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = q
	goto d
r:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto O
	}
	I = l2
	J = b + 88 + l2<<2
	aa = Z
P:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if bi == 0 {
		r = I
		goto a
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto P
	}
	K = ab
O:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = K
	h = b + 88 + K<<2
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if bj == 0 {
		r = g
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bk != 0 {
		goto R
	}
	r = g + 1
	goto a
z:
	bg = m.G1
	bh = Fn9762(m, l3, U, b+72, b+88, l2, t, bg+58829)
	a = m.M
	if bh < 0 {
		goto b
	}
	goto r
k:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	goto e
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	bb = m.G1
	bc = Fn9762(m, l3, U, b+72, b+88, l2, t, bb+58829)
	a = m.M
	if bc < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto r
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	goto l
R:
	bl = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bl == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bm == 0 {
		goto D
	}
	ad = g + 4
	if ad != 2 {
		g = ad
		h = h + 16
		goto Q
	}
	goto e
s:
	R = c
	S = 1720
	goto p
F:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto W
	}
	bp = m.G22
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ai, bq)
	a = m.M
	if br == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aj = Fn9660(m, L)
	a = m.M
	if aj == 0 {
		goto s
	}
	e = aj
	goto m
G:
	if 1073741823 < v {
		goto t
	}
	aU = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aV = m.G1
	Fn9657(m, aV+58778, 1720, aV+2429)
	a = m.M
	aX = c
	goto M
H:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
X:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bt, b+72, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if w == 0 {
		R = c
		S = 1721
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		i = w
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		i = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = w
	goto g
J:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
Y:
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
Z:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ax = 2
	ay = b + 72
	j = O
	n = N
	goto K
L:
	x = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if x != 0 {
		goto aa
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 20971
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, aD+62705, b)
	a = m.M
ab:
	aQ = m.G1
	Fn9657(m, aQ+58778, 1723, aQ+2429)
	a = m.M
	aR = 0
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	q = aR
	y = i
	goto N
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		f = x
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aE + 1
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	f = bz
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = m.G12
	if bA == bB {
		goto ae
	}
	aJ = b + 76
	p = f
	k = 0
	aK = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aL = Fn9643(m, p, aJ, aK)
	a = m.M
	if k == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if aL != 0 {
		aR = aL
		goto ac
	}
	goto ab
ae:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aJ = b + 72
	p = P
	k = Q
	aK = 2
	goto af
}
func Fn9907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, R, aS, t, S, D, T, E, U, aT, aU, F, V, G, W int32
	var u, aV, aW, aX, aY, aZ, X, H, I, Y, a0, Z, aa, J, l, n int32
	var a1, a2, a3, a4, ab, a5, p, a6, g, c, ac, K, a7, a8, a9, ba int32
	var ad, h, bb, bc, bd, be, bf, L, ae, af, ag, v, bg, ah, bh, ai int32
	var bi, bj, e, bk, bl, bm, bn, aj, ak, al, am, bo, an, bp, ao, bq int32
	var br, N, j, bs, q, bt, bu, O, bv, bw, bx, by, ap, i, bz, bA int32
	var bB, bC, bD, P, aq, ar, as, bE, at, bF, au, bG, bH, f, bI, bJ int32
	var bK, bL, av, aw, ax, ay, bM, o, az, bN, bO, aA, aB, aC, bP, aD int32
	var bQ, aE, bR, bS, Q, w, x, aF, aG, d, aH, k, y, aI, aJ, z int32
	var aK, aL, r, A, bT, bU, bV, B, aM, aN, C, aO, aP, aQ, s int32
	var bW int64
	_, _ = aX, bV
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bW = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto n
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto o
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 97431
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124861, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aQ = m.G1
	Fn9657(m, aQ+97398, 2929, aQ+2429)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 97431
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27635
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+124861, b+32)
	a = m.M
	goto c
G:
	r = l + 2
	goto b
H:
	r = l + 3
	goto b
f:
	a5 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[158])))
	a6 = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p != a6 {
		goto I
	}
	ac = m.G5
	if g == ac {
		v = ac
		goto i
	}
j:
	ad = 2931
	h = m.Env.PyObject_RichCompare(m, g, p, int32(2))
	a = m.M
	if h == 0 {
		d = ad
		goto a
	}
	bb = m.G18
	if h == bb {
		goto p
	}
	bc = m.G17
	if h == bc {
		goto p
	}
	bd = m.G5
	if h != bd {
		goto J
	}
p:
	be = m.G18
	L = base.B2i32(h == be)
K:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if L < 0 {
		d = ad
		goto a
	}
	ag = L
L:
	if ag == 0 {
		j = g
		goto r
	}
	v = g
i:
	bg = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[159])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ai == 0 {
		goto M
	}
	bi = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	e = bi
N:
	if e != 0 {
		goto O
	}
	d = 2931
a:
	aH = m.G1
	Fn9657(m, aH+97398, d, aH+2429)
	a = m.M
	k = 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		s = k
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		s = k
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		s = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = k
	goto e
s:
	X = (2 - l2) & 3
	if X == 0 {
		J = l2
		goto P
	}
	H = l2
	I = b + 56 + l2<<2
	Y = X
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		r = H
		goto b
	}
	Z = H + 1
	aa = Y + -1
	if aa != 0 {
		H = Z
		I = I + 4
		Y = aa
		goto Q
	}
	J = Z
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = J
	n = b + 56 + J<<2
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a1 == 0 {
		r = l
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a2 != 0 {
		goto S
	}
	r = l + 1
	goto b
D:
	aY = m.G1
	aZ = Fn9762(m, l3, S, b+64, b+56, l2, t, aY+97431)
	a = m.M
	if aZ < 0 {
		goto c
	}
	goto s
n:
	if l2 != 2 {
		goto F
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	aT = m.G1
	aU = Fn9762(m, l3, S, b+64, b+56, l2, t, aT+97431)
	a = m.M
	if aU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
E:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto o
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a3 == 0 {
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a4 == 0 {
		goto H
	}
	ab = l + 4
	if ab != 2 {
		l = ab
		n = n + 16
		goto R
	}
	goto f
t:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		d = x
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = x
	goto a
r:
	bs = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[160])))
	bt = m.G5
	if q != bt {
		goto X
	}
	bu = m.G5
	if j != bu {
		goto g
	}
m:
	bE = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[161])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if au == 0 {
		goto Y
	}
	bG = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	f = bG
Z:
	if f != 0 {
		goto aa
	}
	d = 2933
	goto a
I:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = m.G10
	if K == a7 {
		goto j
	}
	a8 = m.G26
	if K != a8 {
		goto ab
	}
	if g != p {
		goto j
	}
	v = g
	goto i
ab:
	a9 = m.G27
	if K != a9 {
		goto j
	}
	if g == p {
		v = g
		goto i
	}
	ba = m.Env.PyUnicode_Equal(m, g, p)
	a = m.M
	ag = base.B2i32(ba != 0)
	goto L
J:
	bf = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	L = bf
	goto K
M:
	bj = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	e = bj
	goto N
O:
	bk = m.G18
	if e == bk {
		goto u
	}
	bl = m.G17
	if e == bl {
		goto u
	}
	bm = m.G5
	if e != bm {
		goto ac
	}
u:
	bn = m.G18
	ak = base.B2i32(e == bn)
ad:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ak == 0 {
		j = v
		goto r
	}
	bo = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[159])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ao == 0 {
		goto ae
	}
	bq = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	N = bq
af:
	if N != 0 {
		k = N
		goto k
	}
	d = 2932
	goto a
ac:
	aj = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aj {
		ak = aj
		goto ad
	}
	w = e
	x = 2931
	goto t
ae:
	br = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	N = br
	goto af
ag:
	bP = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[161])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aE == 0 {
		goto ah
	}
	bR = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	Q = bR
ai:
	if Q != 0 {
		k = Q
		goto k
	}
	d = 2934
	goto a
w:
	bM = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[162])))
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = az + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aA = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483645), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if aA != 0 {
		k = aA
		goto k
	}
	d = 2936
	goto a
y:
	if as == 0 {
		goto w
	}
	goto m
g:
	ap = 2933
	i = m.Env.PyObject_RichCompare(m, j, q, int32(2))
	a = m.M
	if i == 0 {
		d = ap
		goto a
	}
	bz = m.G18
	if i == bz {
		goto z
	}
	bA = m.G17
	if i == bA {
		goto z
	}
	bB = m.G5
	if i != bB {
		goto ak
	}
z:
	bC = m.G18
	P = base.B2i32(i == bC)
al:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto A
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if P < 0 {
		d = ap
		goto a
	}
	as = P
	goto y
X:
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = m.G10
	if O == bv {
		goto g
	}
	bw = m.G26
	if O != bw {
		goto am
	}
	if j == q {
		goto m
	}
	goto g
am:
	bx = m.G27
	if O != bx {
		goto g
	}
	if j == q {
		goto m
	}
	by = m.Env.PyUnicode_Equal(m, j, q)
	a = m.M
	as = base.B2i32(by != 0)
	goto y
ak:
	bD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	P = bD
	goto al
Y:
	bH = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	f = bH
	goto Z
aa:
	bI = m.G18
	if f == bI {
		goto B
	}
	bJ = m.G17
	if f == bJ {
		goto B
	}
	bK = m.G5
	if f != bK {
		goto an
	}
B:
	bL = m.G18
	aw = base.B2i32(f == bL)
ao:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto C
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if aw != 0 {
		goto ag
	}
	goto w
an:
	av = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= av {
		aw = av
		goto ao
	}
	w = f
	x = 2933
	goto t
ah:
	bS = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	Q = bS
	goto ai
}
func Fn9916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, ba, b, V, u, W, E, X, F, Y, G, Z, bb, bc, H, aa int32
	var I, ab, J, ac, v, bd, be, bf, bg, bh, ad, ae, K, L, bi, N int32
	var O, k, l, bj, bk, bl, bm, af, ag, e, bn, bo, P, bp, p, ah int32
	var ai, bq, br, bs, aj, f, bt, ak, bu, al, bv, bw, c, am, an, ao int32
	var bx, by, Q, R, ap, aq, ar, as, at, q, n, au, g, av, aw, ax int32
	var ay, bz, bA, S, T, az, aA, aB, aC, h, aD, d, aE, aF, bB, i int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, j, o, aS, aT int32
	var w, aU, aV, aW, r, x, aX, aY, y, aZ, a0, z, a1, a2, s, A int32
	var bC, bD, bE, B, a3, a4, C, a5, a6, D, a7, a8, a9, t int32
	var bF, bG int64
	_, _ = bf, bE
	U = 0
	ba = m.G0
	b = ba - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == U {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27635
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+124861, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a9 = m.G1
	Fn9657(m, a9+107703, 3308, a9+2429)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27635
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, A+124861, b+32)
	a = m.M
	goto c
D:
	s = l + 2
	goto b
E:
	s = l + 3
	goto b
F:
	s = l2 + L
	goto b
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[153])))
	P = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[166])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if p == 0 {
		goto G
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		f = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
	f = p
q:
	bt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[167])))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if al == 0 {
		goto H
	}
	bv = m.T0[al].(func(*base.Module, int32, int32) int32)(m, f, ak)
	a = m.M
	c = bv
I:
	if c != 0 {
		goto J
	}
	j = f
	o = 0
g:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto r
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if o == 0 {
		goto a
	}
	w = o
K:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a:
	aW = m.G1
	Fn9657(m, aW+107703, 3313, aW+2429)
	a = m.M
	r = 0
L:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		t = r
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		t = r
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = r
	goto e
s:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		O = l2
		goto M
	}
	K = b + 80 + l2<<2
	L = 0
N:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		goto F
	}
	N = L + 1
	if ae^N != 3 {
		K = K + 4
		L = N
		goto N
	}
	O = l2 + N
M:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + O<<2
	l = O
O:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if bj == 0 {
		s = l
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bk != 0 {
		goto P
	}
	s = l + 1
	goto b
A:
	bg = m.G1
	bh = Fn9762(m, l3, W, b+64, b+80, l2, u, bg+109833)
	a = m.M
	if bh < 0 {
		goto c
	}
	goto s
n:
	if l2 != 3 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	bb = m.G1
	bc = Fn9762(m, l3, W, b+64, b+80, l2, u, bb+109833)
	a = m.M
	if bc < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
P:
	bl = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bm == 0 {
		goto E
	}
	af = l + 4
	if af != 3 {
		k = k + 16
		l = af
		goto O
	}
	goto f
G:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto W
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ai, br)
	a = m.M
	if bs == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aj = Fn9660(m, P)
	a = m.M
	if aj == 0 {
		goto a
	}
	f = aj
	goto q
H:
	bw = m.Env.PyObject_GetAttr(m, f, ak)
	a = m.M
	c = bw
	goto I
J:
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
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
X:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G12
	if bx == by {
		goto Y
	}
	at = b + 68
	q = e
	n = 0
	au = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	g = Fn9643(m, q, at, au)
	a = m.M
	if n == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if g == 0 {
		w = c
		goto K
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G12
	if bz == bA {
		goto aa
	}
	h = c
	aD = b + 68
	d = 0
	aE = -2147483648
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aF = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	i = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[169])))
	if i == 0 {
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
ad:
	aH = m.Env.PyObject_Vectorcall(m, h, aD, aE, i)
	a = m.M
	if d == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if aH == 0 {
		goto a
	}
	r = aH
	goto L
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
af:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	at = b + 64
	q = Q
	n = R
	au = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	h = S
	aD = b + 64
	d = T
	aE = 1
	goto ab
ac:
	if d == 0 {
		j = g
		o = h
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		j = g
		o = h
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		j = g
		o = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = g
	o = h
	goto g
}
func Fn11021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, V, bb, t, W, F, X, G, Y, H, bc, bd, I, Z, J int32
	var aa, u, be, bf, bg, K, bh, bi, ab, L, N, ac, bj, ad, ae, O int32
	var k, l, bk, bl, bm, bn, af, bo, P, ag, ah, ai, bp, aj, ak, Q int32
	var al, am, R, an, ao, ap, aq, bq, i, ar, br, as, bs, n, at, au int32
	var bt, bu, bv, bw, bx, av, aw, v, S, by, bz, bA, ax, ay, bB, bC int32
	var j, az, aA, w, bD, bE, g, x, aB, bF, bG, bH, e, aC, bI, bJ int32
	var bK, f, aD, T, bL, bM, bN, bO, bP, aE, aF, aG, aH, aI, aJ, o int32
	var y, aK, aL, aM, aN, bQ, bR, p, aO, aP, z, aQ, aR, aS, aT, U int32
	var aU, aV, d, c, aW, aX, aY, q, aZ, a0, h, A, a1, a2, B, a3 int32
	var a4, r, C, bS, bT, bU, D, a5, a6, E, a7, a8, a9, s int32
	var bV int64
	_, _, _, _ = bg, bs, bx, bU
	ba = m.G0
	b = ba - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bV = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	W = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 4843
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 27635
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+124861, b+16)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	a9 = m.G1
	Fn10905(m, a9+4771, 243, a9+2645)
	a = m.M
	s = 0
f:
	m.G0 = b + 128
	return s
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 4843
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 27635
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, C+124861, b+48)
	a = m.M
	goto d
y:
	r = k + 2
	goto c
z:
	r = k + 3
	goto c
g:
	bo = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bo != P {
		goto A
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		h = ag
		goto b
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	h = ai
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		s = h
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		s = h
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		s = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = h
	goto f
m:
	ab = (2 - l2) & 3
	if ab == 0 {
		O = l2
		goto B
	}
	L = l2
	N = b + 80 + l2<<2
	ac = ab
C:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if bj == 0 {
		r = L
		goto c
	}
	ad = L + 1
	ae = ac + -1
	if ae != 0 {
		L = ad
		N = N + 4
		ac = ae
		goto C
	}
	O = ad
B:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = O
	l = b + 80 + O<<2
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk == 0 {
		r = k
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bl != 0 {
		goto E
	}
	r = k + 1
	goto c
v:
	K = 0
	bh = m.G1
	bi = Fn10971(m, l3, W, b+96, K, b+80, l2, t, bh+4843, K)
	a = m.M
	if bi < K {
		goto d
	}
	goto m
k:
	if l2 != 2 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	bc = m.G1
	bd = Fn10971(m, l3, W, b+96, H, b+80, l2, t, bc+4843, H)
	a = m.M
	if bd < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto l
E:
	bm = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bm == 0 {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bn == 0 {
		goto z
	}
	af = k + 4
	if af != 2 {
		k = af
		l = l + 16
		goto D
	}
	goto g
A:
	bp = m.Env.PyObject_Size(m, P)
	a = m.M
	switch bp + 1 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
	am = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[172])))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		i = R
		goto n
	}
	ao = an
	ap = am + 1058712
	aq = R
L:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ao + 1
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	i = bq
n:
	ar = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[173])))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[174])))
	bs = m.Env.PyObject_GetOptionalAttr(m, br, as, b+96)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n != 0 {
		goto M
	}
	at = 0
	au = 249
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		d = au
		c = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	bu = m.G1
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, bu+71504, b)
	a = m.M
	d = au
	c = at
a:
	aW = m.G1
	Fn10905(m, aW+4771, d, aW+2645)
	a = m.M
	if i == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	q = 0
	if c == q {
		h = q
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		h = q
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		h = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = q
	goto b
K:
	ak = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[175])))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= al {
		i = Q
		goto n
	}
	ao = al
	ap = ak + 1058012
	aq = Q
	goto L
J:
	aj = m.G1
	Fn10905(m, aj+4771, 248, aj+2645)
	a = m.M
	h = 0
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	av = b + 100
	aw = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[176])))
	S = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[177])))
	if S != by {
		goto N
	}
	ax = 24
O:
	ay = *(*int32)(unsafe.Add(a, uint32(v+ax)))
	if ay == 0 {
		goto o
	}
	bB = m.T0[ay].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, av, -2147483646, 0)
	a = m.M
	j = bB
P:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	w = 249
	if j != 0 {
		goto Q
	}
	d = w
	c = 0
	goto a
o:
	bC = m.Env.PyObject_VectorcallDict(m, v, av, int32(-2147483646), int32(0))
	a = m.M
	j = bC
	goto P
N:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if bz&8 == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S)+28))
	ax = bA
	goto O
Q:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[178])))
	g = m.Env.PyUnicode_Join(m, bE, j)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 0 {
		goto R
	}
	if 1073741823 < x {
		goto q
	}
	aB = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bF = m.G5
	if i != bF {
		e = i
		goto S
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[179])))
	e = bH
S:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
T:
	bI = m.G5
	if g != bI {
		f = g
		goto U
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[179])))
	f = bK
U:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
V:
	T = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	bM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = 25
	aG = 31
	aH = 2
	aI = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = Fn10985(m, b+96, 6, bO+bP<<1+53, aE<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aE)>>(uint(aH)%32))&aI|(aJ<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aJ)>>(uint(aH)%32))&aI))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto W
	}
	if 1073741823 < y {
		goto r
	}
	aK = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	p = Fn10902(m, bR, b+92, -2147483647, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	z = 250
	if p == 0 {
		d = z
		c = g
		goto a
	}
	Fn10986(m, p, 0)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		d = z
		c = g
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		d = z
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = z
	c = g
	goto a
W:
	if 1073741823 < y {
		goto u
	}
	aT = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	U = 250
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		d = U
		c = g
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		d = U
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = U
	c = g
	goto a
R:
	if !(x <= 1073741823) {
		d = w
		c = 0
		goto a
	}
	aS = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		d = w
		c = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = w
	c = 0
	goto a
}
func Fn11022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, U, bb, t, V, F, W, G, X, H, bc, bd, I, Y, J int32
	var Z, u, be, bf, bg, K, bh, bi, aa, L, N, ab, bj, ac, ad, O int32
	var k, l, bk, bl, bm, bn, ae, bo, P, af, ag, ah, bp, ai, aj, Q int32
	var ak, al, R, am, an, ao, ap, bq, i, aq, br, ar, bs, n, as, at int32
	var bt, bu, bv, bw, bx, au, av, v, S, by, bz, bA, aw, ax, bB, bC int32
	var j, ay, az, w, bD, bE, g, x, aA, bF, bG, bH, f, aB, bI, bJ int32
	var bK, e, aC, aD, bL, bM, aE, bN, bO, aF, aG, aH, aI, aJ, o, y int32
	var aK, aL, aM, aN, bP, bQ, p, aO, aP, z, aQ, aR, aS, aT, T, aU int32
	var aV, c, d, aW, aX, aY, q, aZ, a0, h, A, a1, a2, B, a3, a4 int32
	var r, C, bR, bS, bT, D, a5, a6, E, a7, a8, a9, s int32
	var bU int64
	_, _, _, _ = bg, bs, bx, bT
	ba = m.G0
	b = ba - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bU = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	V = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 21789
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 27635
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+124861, b+16)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	a9 = m.G1
	Fn10905(m, a9+21717, 252, a9+2645)
	a = m.M
	s = 0
f:
	m.G0 = b + 112
	return s
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 21789
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 27635
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, C+124861, b+48)
	a = m.M
	goto d
y:
	r = k + 2
	goto c
z:
	r = k + 3
	goto c
g:
	bo = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bo != P {
		goto A
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		h = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	h = ah
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		s = h
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		s = h
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		s = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = h
	goto f
m:
	aa = (2 - l2) & 3
	if aa == 0 {
		O = l2
		goto B
	}
	L = l2
	N = b + 80 + l2<<2
	ab = aa
C:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if bj == 0 {
		r = L
		goto c
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		L = ac
		N = N + 4
		ab = ad
		goto C
	}
	O = ac
B:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = O
	l = b + 80 + O<<2
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk == 0 {
		r = k
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bl != 0 {
		goto E
	}
	r = k + 1
	goto c
v:
	K = 0
	bh = m.G1
	bi = Fn10971(m, l3, V, b+96, K, b+80, l2, t, bh+21789, K)
	a = m.M
	if bi < K {
		goto d
	}
	goto m
k:
	if l2 != 2 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	bc = m.G1
	bd = Fn10971(m, l3, V, b+96, H, b+80, l2, t, bc+21789, H)
	a = m.M
	if bd < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto l
E:
	bm = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bm == 0 {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bn == 0 {
		goto z
	}
	ae = k + 4
	if ae != 2 {
		k = ae
		l = l + 16
		goto D
	}
	goto g
A:
	bp = m.Env.PyObject_Size(m, P)
	a = m.M
	switch bp + 1 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
	al = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[172])))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		i = R
		goto n
	}
	an = am
	ao = al + 1058712
	ap = R
L:
	*(*int32)(unsafe.Add(a, uint32(ap))) = an + 1
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	i = bq
n:
	aq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[173])))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[174])))
	bs = m.Env.PyObject_GetOptionalAttr(m, br, ar, b+96)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n != 0 {
		goto M
	}
	as = 0
	at = 258
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		c = as
		d = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	bu = m.G1
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, bu+71504, b)
	a = m.M
	c = as
	d = at
a:
	aW = m.G1
	Fn10905(m, aW+21717, d, aW+2645)
	a = m.M
	if i == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	q = 0
	if c == q {
		h = q
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		h = q
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		h = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = q
	goto b
K:
	aj = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[175])))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= ak {
		i = Q
		goto n
	}
	an = ak
	ao = aj + 1058012
	ap = Q
	goto L
J:
	ai = m.G1
	Fn10905(m, ai+21717, 257, ai+2645)
	a = m.M
	h = 0
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	au = b + 100
	av = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[176])))
	S = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[177])))
	if S != by {
		goto N
	}
	aw = 24
O:
	ax = *(*int32)(unsafe.Add(a, uint32(v+aw)))
	if ax == 0 {
		goto o
	}
	bB = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, au, -2147483646, 0)
	a = m.M
	j = bB
P:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	w = 258
	if j != 0 {
		goto Q
	}
	c = 0
	d = w
	goto a
o:
	bC = m.Env.PyObject_VectorcallDict(m, v, au, int32(-2147483646), int32(0))
	a = m.M
	j = bC
	goto P
N:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if bz&8 == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S)+28))
	aw = bA
	goto O
Q:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[178])))
	g = m.Env.PyUnicode_Join(m, bE, j)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 0 {
		goto R
	}
	if 1073741823 < x {
		goto q
	}
	aA = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bF = m.G5
	if i != bF {
		f = i
		goto S
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[179])))
	f = bH
S:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
T:
	bI = m.G5
	if g != bI {
		e = g
		goto U
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[179])))
	e = bK
U:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
V:
	aD = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = 25
	aH = 31
	aI = 2
	aJ = 7
	o = Fn10985(m, b+96, 4, bN+bO+30, aF<<(uint(aG)%32)>>(uint(aH)%32)+int32(uint32(aF)>>(uint(aI)%32))&aJ|(aE<<(uint(aG)%32)>>(uint(aH)%32)+int32(uint32(aE)>>(uint(aI)%32))&aJ))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto W
	}
	if 1073741823 < y {
		goto r
	}
	aK = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	p = Fn10902(m, bQ, b+92, -2147483647, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	z = 259
	if p == 0 {
		c = g
		d = z
		goto a
	}
	Fn10986(m, p, 0)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		c = g
		d = z
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		c = g
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = g
	d = z
	goto a
W:
	if 1073741823 < y {
		goto u
	}
	aT = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	T = 259
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		c = g
		d = T
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		c = g
		d = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = g
	d = T
	goto a
R:
	if !(x <= 1073741823) {
		c = 0
		d = w
		goto a
	}
	aS = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		c = 0
		d = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = 0
	d = w
	goto a
}
