//go:build !arm64 && !amd64

package p112

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p111"
	"unsafe"
)

func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 61718
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 124857
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, y+124398, b)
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
	Fn433(m, ag+61672, 353, ag+2336)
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
	Fn433(m, a6+61672, e, a6+2336)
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
	A = Fn443(m, p, as, at)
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
	be = Fn537(m, l3, l1+l2<<2, b+64, b+56, l2, E, bd+61718)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 61718
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 124857
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, v+124398, b+32)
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
	J = Fn450(m, I)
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
	an = Fn450(m, L)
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
	aE = Fn450(m, P)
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
func Fn3612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bg, b, bh, I, J, Z, K, bi, bj, r, B, bk, bl, bm, C int32
	var aa, c, ab, s, bn, L, t, bo, ac, N, D, bp, bq, br, ad, ae int32
	var af, O, ag, bs, x, g, h, bt, ah, bu, ai, bv, bw, v, aj, bx int32
	var by, bz, ak, al, E, am, an, ao, ap, aq, ar, P, as, bA, at, bB int32
	var bC, d, y, Q, au, av, bD, aw, bE, ax, bF, bG, f, bH, ay, bI int32
	var az, bJ, bK, w, aA, aB, bL, bM, u, aC, aD, aE, aF, aG, aH, bN int32
	var aI, bO, aJ, bP, bQ, aK, aL, aM, aN, bR, aO, bS, aP, bT, bU, R int32
	var S, aQ, aR, T, aS, aT, U, aU, aV, aW, V, i, j, k, l, F int32
	var aX, aY, e, n, o, z, G, aZ, a0, H, a1, a2, a3, a4, a5, W int32
	var a6, a7, a8, a9, ba, bb, X, bc, p, q, bd, be, bf, A int32
	var bV int64
	_, _ = bm, br
	Y = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	bh = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	if l3 == Y {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 60839
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 124857
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, D+124398, b)
	a = m.M
a:
	bf = m.G1
	Fn3445(m, bf+60822, 222, bf+4445)
	a = m.M
	A = 0
c:
	m.G0 = b + 80
	return A
p:
	bt = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[8])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ai == 0 {
		goto B
	}
	bv = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	v = bv
C:
	if v != 0 {
		goto D
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	bx = m.G4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn3444(m, s, by)
	a = m.M
	if bz != 0 {
		goto E
	}
	Fn3447(m, s, g, x, h)
	a = m.M
	ak = 0
	e = ak
	n = ak
	o = aj
	z = 226
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if o == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if e == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto e
	}
	W = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		a7 = W
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6
F:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if n == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	bb = m.G1
	Fn3445(m, bb+60822, z, bb+4445)
	a = m.M
	X = 0
	bc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc == X {
		A = X
		goto c
	}
	p = bc
	q = X
b:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		A = q
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		A = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	A = q
	goto c
G:
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
H:
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
I:
	bs = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	x = t
	g = O
	h = bs
	goto p
J:
	if r == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
k:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(s)+92))
	L = bn
K:
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	if t == 0 {
		goto L
	}
	bo = m.G5
	if t != bo {
		goto G
	}
L:
	ac = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ac != 0 {
		L = ac
		goto K
	}
	N = 0
	x = N
	g = N
	h = N
	goto p
n:
	if l2 != 1 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	c = C
	goto k
o:
	K = 0
	bi = m.G1
	bj = Fn3571(m, l3, l1+l2<<2, b+56, K, b+52, l2, I, bi+60839, K)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj < K {
		goto J
	}
	if l2 != 0 {
		c = r
		goto k
	}
	if r != 0 {
		c = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 60839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 124857
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, B+124398, b+32)
	a = m.M
	goto a
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto o
B:
	bw = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	v = bw
	goto C
E:
	P = m.G1
	Fn3445(m, P+60822, 226, P+4445)
	a = m.M
	Fn3446(m, s, b+76, b+72, b+68)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if at == 0 {
		goto O
	}
	bB = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	d = bB
P:
	y = 228
	Q = 0
	if d != 0 {
		goto Q
	}
	au = 0
	i = au
	j = au
	k = Q
	l = y
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3447(m, s, g, x, h)
	a = m.M
	if F == 0 {
		e = i
		n = j
		o = k
		z = l
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		e = i
		n = j
		o = k
		z = l
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		e = i
		n = j
		o = k
		z = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = i
	n = j
	o = k
	z = l
	goto d
D:
	al = *(*int32)(unsafe.Add(a, uint32(s)+92))
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = x
	if E == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if h == 0 {
		p = c
		q = v
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		p = c
		q = v
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		p = c
		q = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = c
	q = v
	goto b
O:
	bC = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	d = bC
	goto P
Q:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
R:
	bD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[10])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ax == 0 {
		goto S
	}
	bF = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	f = bF
T:
	if f != 0 {
		goto U
	}
	i = d
	j = 0
	k = Q
	l = y
	goto f
S:
	bG = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	f = bG
	goto T
U:
	bH = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[11])))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if az == 0 {
		goto V
	}
	bJ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, f, ay)
	a = m.M
	w = bJ
W:
	if w == 0 {
		i = d
		j = f
		k = Q
		l = y
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bM, b+56, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if u == 0 {
		aW = y
		goto u
	}
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[8])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if aJ == 0 {
		goto X
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, u)
	a = m.M
	aK = bP
Y:
	aL = 0
	if aL <= aK {
		goto Z
	}
	i = 0
	j = aL
	k = u
	l = y
	goto f
V:
	bK = m.Env.PyObject_GetAttr(m, f, ay)
	a = m.M
	w = bK
	goto W
u:
	V = 0
	i = V
	j = V
	k = V
	l = aW
	goto f
X:
	bQ = m.Env.PyObject_SetAttr(m, c, aI, u)
	a = m.M
	aK = bQ
	goto Y
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	bR = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[8])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aP == 0 {
		goto aa
	}
	bT = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	R = bT
ab:
	if R != 0 {
		goto ac
	}
	aW = 229
	goto u
aa:
	bU = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	R = bU
	goto ab
ac:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	Fn3447(m, s, g, x, h)
	a = m.M
	p = c
	q = R
	goto b
}
func Fn3669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bi, b, bj, Q, R, ab, S, bk, bl, l, z, bm, bn, bo, A int32
	var ac, f, bp, ad, bq, ae, br, B, bs, bt, bu, af, ag, bv, n, ah int32
	var bw, T, bx, t, ai, aj, by, bz, bA, ak, p, al, am, an, ao, bB int32
	var C, bC, ap, bD, bE, d, aq, bF, bG, ar, as, at, D, bH, au, bI int32
	var E, U, F, G, av, c, H, u, i, o, bJ, bK, aw, bL, V, ax int32
	var W, ay, X, az, Y, aA, aB, bM, bN, bO, aC, aD, aE, aF, aG, e int32
	var aH, aI, aJ, aK, aL, bP, bQ, h, aM, aN, aO, bR, bS, bT, bU, aP int32
	var aQ, aR, aS, bV, aT, bW, aU, bX, aV, bY, bZ, b0, aW, b1, b2, g int32
	var aX, aY, b3, b4, aZ, a0, a1, Z, a2, a3, a4, a5, a6, a7, q, v int32
	var w, x, a8, a9, I, J, K, ba, bb, j, k, bc, L, N, r, O int32
	var bd, be, s, P, bf, bg, bh, y int32
	var b5 int64
	_, _ = bo, bu
	aa = 0
	bi = m.G0
	b = bi - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bj = m.G1
	b5 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	if l3 == aa {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 59262
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 124857
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, B+124398, b)
	a = m.M
b:
	bh = m.G1
	Fn3445(m, bh+59245, 511, bh+4445)
	a = m.M
	y = 0
c:
	m.G0 = b + 64
	return y
m:
	if n != 0 {
		goto G
	}
	j = 0
	k = 514
a:
	bc = m.G1
	Fn3445(m, bc+59245, k, bc+4445)
	a = m.M
	L = j
	N = 0
n:
	if L == 0 {
		s = N
		goto o
	}
	r = L
	O = N
f:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	s = O
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		y = s
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		y = s
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg != 0 {
		y = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	y = s
	goto c
H:
	bv = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	n = bv
	goto m
I:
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
g:
	bp = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[10])))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ae == 0 {
		goto H
	}
	br = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	n = br
	goto m
k:
	if l2 != 1 {
		goto F
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	f = A
	goto g
l:
	S = 0
	bk = m.G1
	bl = Fn3571(m, l3, l1+l2<<2, b+56, S, b+52, l2, Q, bk+59262, S)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bl < S {
		goto I
	}
	if l2 != 0 {
		f = l
		goto g
	}
	if l != 0 {
		f = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 59262
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 124857
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+124398, b+32)
	a = m.M
	goto b
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto l
G:
	ah = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	T = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[14])))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bw, T, bx)
	a = m.M
	if t == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		p = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
	p = t
q:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if n != p {
		goto M
	}
	bC = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[15])))
	if C == 0 {
		goto N
	}
	bD = m.T0[C].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	d = bD
O:
	if d != 0 {
		goto P
	}
	j = 0
	k = 516
	goto a
t:
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		j = J
		k = K
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		j = J
		k = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	j = J
	k = K
	goto a
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto u
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if v == 0 {
		j = w
		k = x
		goto a
	}
	I = v
	J = w
	K = x
	goto t
v:
	q = a5
	v = 0
	w = a6
	x = a7
	goto d
w:
	a5 = n
	a6 = 0
	a7 = 514
	goto v
L:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto Q
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, aj, bz)
	a = m.M
	if bA == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ak = Fn3464(m, T)
	a = m.M
	if ak == 0 {
		goto w
	}
	p = ak
	goto q
M:
	b0 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[10])))
	if C == 0 {
		goto R
	}
	b1 = m.T0[C].(func(*base.Module, int32, int32) int32)(m, f, aW)
	a = m.M
	g = b1
S:
	aX = 520
	if g != 0 {
		goto T
	}
	j = 0
	k = aX
	goto a
N:
	bE = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	d = bE
	goto O
P:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G14
	if aq == bF {
		goto U
	}
	bG = m.G13
	if aq != bG {
		goto V
	}
U:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar <= 1073741823 {
		goto W
	}
	c = d
	H = 0
	u = 0
h:
	i = 0
	o = H
X:
	if u != 0 {
		goto Y
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G14
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ != bK {
		goto Z
	}
	if aw <= o {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bL+o<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if ax < 1073741824 {
		X = V
		az = ax
		goto x
	}
	Y = V
y:
	e = Y
	aH = o + 1
aa:
	if i == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
ab:
	aL = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	h = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aO = 517
	if h != 0 {
		goto ac
	}
	q = c
	v = 0
	w = e
	x = aO
	goto d
A:
	if 1073741823 < U {
		c = E
		H = F
		u = G
		goto h
	}
	av = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		c = E
		H = F
		u = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = E
	H = F
	u = G
	goto h
V:
	D = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if D != 0 {
		goto ad
	}
	I = d
	J = 0
	K = 516
	goto t
W:
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	at = 0
	E = d
	U = as
	F = at
	G = at
	goto A
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bH)+112))
	if au == 0 {
		q = D
		v = d
		w = 0
		x = 516
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D
	U = bI
	F = -1
	G = au
	goto A
ae:
	bV = m.G18
	aT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aT {
		goto af
	}
	bW = m.G18
	*(*int32)(unsafe.Add(a, uint32(bW))) = aT + 1
af:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = m.G18
	if aU <= 1073741823 {
		goto ag
	}
	r = e
	O = bX
	goto f
e:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aE = m.G17
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		L = i
		N = aE
		goto n
	}
	aG = m.G17
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	L = i
	N = aG
	goto n
Y:
	aA = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aA != 0 {
		e = aA
		aH = o
		goto aa
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto e
	}
	bM = m.G25
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = Fn3483(m, aB, bN)
	a = m.M
	if bO != 0 {
		goto ah
	}
	a5 = c
	a6 = i
	a7 = 516
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
	Y = X
	goto y
Z:
	if aw <= o {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16+o<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		Y = W
		goto y
	}
	X = W
	az = ay
	goto x
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
ac:
	bR = m.G18
	if h == bR {
		goto C
	}
	bS = m.G17
	if h == bS {
		goto C
	}
	bT = m.G5
	if h != bT {
		goto ai
	}
C:
	bU = m.G18
	aQ = base.B2i32(h == bU)
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if aQ == 0 {
		i = e
		o = aH
		goto X
	}
	goto ae
ai:
	aP = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aP {
		aQ = aP
		goto aj
	}
	q = c
	v = h
	w = e
	x = aO
	goto d
ag:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	bY = m.G18
	if aV != 0 {
		r = e
		O = bY
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bZ = m.G18
	r = e
	O = bZ
	goto f
R:
	b2 = m.Env.PyObject_GetAttr(m, f, aW)
	a = m.M
	g = b2
	goto S
T:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aZ = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, b4, b+56, int32(-2147483646), aZ)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto j
	}
	Z = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		a3 = Z
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2
al:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if a0 != 0 {
		s = a0
		goto o
	}
	j = aZ
	k = aX
	goto a
}
func Fn3716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+124398, b)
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
	Fn3445(m, ba+361, 1022, ba+4445)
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27538
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, D+124398, b+32)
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[21])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[22])))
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
	Fn3445(m, aV+361, i, aV+4445)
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
	bi = Fn3571(m, l3, ac, b+64, P, b+80, l2, t, bh+374, P)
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
	bd = Fn3571(m, l3, ac, b+64, K, b+80, l2, t, bc+374, K)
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
	Fn3445(m, aX+361, 1023, aX+4445)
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
	bu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[13])))
	V = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[23])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[24])))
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
	f = Fn3456(m, h, w, x, aD)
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
	aK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[25])))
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
	aw = Fn3464(m, V)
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
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aW, b, aX, A, B, H, aY, aZ, j, r, a0, a1, a2, s, I int32
	var c, J, K, a3, a4, f, L, N, O, P, Q, a5, a6, a7, a8, a9 int32
	var t, ba, bb, bc, R, S, bd, be, d, T, U, V, W, bf, bg, o int32
	var X, C, Y, Z, aa, ab, D, bh, bi, g, ac, ad, ae, af, ag, ah int32
	var bj, bk, bl, bm, bn, bo, bp, e, ai, aj, ak, al, bq, br, am, p int32
	var an, E, ao, ap, aq, ar, as, bs, bt, at, h, au, av, bu, bv, aw int32
	var u, ax, bw, bx, by, bz, ay, v, az, aA, aB, aC, aD, aE, aF, w int32
	var x, y, aG, aH, aI, aJ, F, k, l, n, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, i, z, aU, aV, q int32
	var bA int64
	_, _, _, _ = a2, a9, bc, bn
	G = 0
	aW = m.G0
	b = aW - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	aX = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	if l3 == G {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 52212
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 124857
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+124398, b+32)
	a = m.M
a:
	aQ = m.G1
	Fn4106(m, aQ+52194, 1664, aQ+3479)
	a = m.M
	q = 0
c:
	m.G0 = b + 112
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if z == 0 {
		q = i
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		q = i
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		q = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = i
	goto c
n:
	i = 0
	goto b
o:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aT = m.G1
	Fn4106(m, aT+52194, 1665, aT+3479)
	a = m.M
	goto n
f:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if n == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if k == 0 {
		i = l
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		i = l
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		i = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = l
	goto b
r:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aJ = m.G1
	Fn4106(m, aJ+52194, 1666, aJ+3479)
	a = m.M
	F = 0
	k = F
	l = F
	n = F
	goto f
d:
	aG = m.G1
	Fn4106(m, aG+52194, y, aG+3479)
	a = m.M
	k = w
	l = 0
	n = x
	goto f
h:
	w = h
	x = p
	y = 1668
	goto d
t:
	k = h
	l = aF
	n = p
	goto f
u:
	aE = m.G1
	Fn4106(m, aE+52194, 1665, aE+3479)
	a = m.M
	goto n
D:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[28])))
	d = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, be)
	a = m.M
	if d == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto v
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
E:
	W = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	o = m.Env.PyObject_VectorcallMethod(m, bg, b+96, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto i
	}
	C = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		Z = C
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y
F:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if o == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
G:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bi, b+96, int32(-2147483647), D)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto w
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ae = 1666
	if g != 0 {
		goto H
	}
	w = 0
	x = D
	y = ae
	goto d
I:
	if j == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
J:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a4, b+96, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if f == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if P == 0 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q != 0 {
		goto D
	}
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = m.G1
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, a6+65605, b)
	a = m.M
	goto o
l:
	if l2 != 1 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	c = s
	goto j
m:
	aY = m.G1
	aZ = Fn4198(m, l3, l1+l2<<2, b+96, b+92, l2, A, aY+52212)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aZ < 0 {
		goto I
	}
	if l2 != 0 {
		c = j
		goto j
	}
	if j != 0 {
		c = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 52212
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 124857
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, r+124398, b+64)
	a = m.M
	goto a
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	goto m
H:
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if ag == 0 {
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah != 0 {
		goto O
	}
N:
	bj = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = m.G1
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, bk+65605, b+16)
	a = m.M
	goto r
O:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[28])))
	e = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, bp)
	a = m.M
	if e == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto y
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
P:
	al = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	am = 0
	p = m.Env.PyObject_VectorcallMethod(m, br, b+96, int32(-2147483646), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto k
	}
	E = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ap = E
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ar = 0
	if p == ar {
		w = ar
		x = am
		y = ae
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	at = 0
	h = m.Env.PyObject_VectorcallMethod(m, bt, b+96, int32(-2147483645), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if h == 0 {
		w = at
		x = p
		y = 1667
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G14
	if bu != bv {
		goto S
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw <= u {
		goto A
	}
	if u <= aw>>1 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bw+u<<2))) = h
e:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		aF = aB
		goto t
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	aF = aD
	goto t
S:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ay = 0
	v = m.Env.PyObject_VectorcallMethod(m, bz, b+96, int32(-2147483646), ay)
	a = m.M
	if v == ay {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
A:
	bx = m.Env.PyList_Append(m, c, h)
	a = m.M
	if 0 <= bx {
		goto e
	}
	goto h
	goto h
}
func Fn4385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aX, b, aY, H, I, R, aZ, a0, n, y, a1, a2, a3, z, S int32
	var c, a4, T, a5, U, a6, A, a7, a8, a9, V, W, ba, f, X, bb int32
	var bc, Y, bd, Z, be, bf, bg, bh, h, aa, ab, bi, ac, bj, ad, bk int32
	var bl, e, bm, bn, ae, bo, af, bp, bq, br, bs, d, B, ag, bt, bu int32
	var bv, bw, ah, bx, J, by, t, ai, aj, bz, bA, bB, ak, al, bC, bD int32
	var g, am, an, bE, bF, ao, C, ap, bG, bH, bI, bJ, D, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, i, bK, bL, K, L, aA, aB, aC, aD int32
	var s, u, aE, aF, bM, bN, v, aG, aH, aI, aJ, E, N, aK, aL, j int32
	var k, aM, O, w, F, aN, aO, aP, P, o, p, aQ, aR, q, r, aS int32
	var aT, l, G, aU, aV, aW, x int32
	var bO int64
	_, _ = a3, a9
	Q = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aY = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == Q {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 52148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 124857
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, A+124398, b)
	a = m.M
b:
	aW = m.G1
	Fn4106(m, aW+52130, 1671, aW+3479)
	a = m.M
	x = 0
c:
	m.G0 = b + 80
	return x
l:
	if f != 0 {
		goto C
	}
	X = m.G1
	Fn4106(m, X+52130, 1672, X+3479)
	a = m.M
	l = 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = l
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		x = l
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		x = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = l
	goto c
D:
	ba = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	f = ba
	goto l
E:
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
g:
	a4 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[33])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if U == 0 {
		goto D
	}
	a6 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	f = a6
	goto l
j:
	if l2 != 1 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto g
k:
	aZ = m.G1
	a0 = Fn4198(m, l3, l1+l2<<2, b+64, b+60, l2, H, aZ+52148)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a0 < 0 {
		goto E
	}
	if l2 != 0 {
		c = n
		goto g
	}
	if n != 0 {
		c = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 52148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 124857
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, y+124398, b+32)
	a = m.M
	goto b
A:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto k
C:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = m.G14
	if bb != bc {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Y <= bd>>1 {
		goto I
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be+Z<<2)))
	h = bf
m:
	if h != 0 {
		goto J
	}
	O = 1672
	w = f
	F = 0
n:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto o
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	aP = m.G1
	Fn4106(m, aP+52130, O, aP+3479)
	a = m.M
	P = 0
	if h == P {
		q = F
		r = P
		goto h
	}
	o = F
	p = P
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		q = o
		r = p
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		q = o
		r = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = o
	r = p
h:
	if q == 0 {
		l = r
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		l = r
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		l = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto d
H:
	bh = Fn4319(m, f)
	a = m.M
	h = bh
	goto m
I:
	bg = Fn4318(m, f)
	a = m.M
	h = bg
	goto m
J:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bi = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[33])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ad == 0 {
		goto K
	}
	bk = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	e = bk
L:
	if e != 0 {
		goto M
	}
	j = 1673
	k = 0
a:
	aM = m.G1
	Fn4106(m, aM+52130, j, aM+3479)
	a = m.M
	o = k
	p = 0
	goto e
K:
	bl = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	e = bl
	goto L
M:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G14
	if bm != bn {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ae <= bo>>1 {
		goto O
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+af<<2)))
	d = bq
q:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto P
	}
	if 1073741823 < B {
		goto r
	}
	ag = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bu = m.G27
	if bt != bu {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G27
	if bv == bw {
		goto R
	}
Q:
	ah = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[34])))
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[35])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bx, J, by)
	a = m.M
	if t == 0 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		i = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
	i = t
s:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = m.G12
	if bK == bL {
		goto T
	}
	s = 0
	u = i
	aE = b + 68
	aF = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	v = Fn4115(m, u, aE, aF)
	a = m.M
	if s == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	E = 1675
	if v == 0 {
		j = E
		k = d
		goto a
	}
	N = 0
	Fn4154(m, v, N, N, N)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		j = E
		k = d
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		j = E
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = E
	k = d
	goto a
N:
	bs = Fn4319(m, e)
	a = m.M
	d = bs
	goto q
O:
	br = Fn4318(m, e)
	a = m.M
	d = br
	goto q
P:
	if 1073741823 < B {
		goto u
	}
	ax = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ay = m.G1
	Fn4106(m, ay+52130, 1673, ay+3479)
	a = m.M
	az = 0
	o = az
	p = az
	goto e
R:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bD, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	if g != 0 {
		goto W
	}
	j = 1676
	k = d
	goto a
S:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto w
	}
	bz = m.G22
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aj, bA)
	a = m.M
	if bB != 0 {
		goto X
	}
	j = 1675
	k = d
	goto a
w:
	ak = Fn4119(m, J)
	a = m.M
	if ak != 0 {
		i = ak
		goto s
	}
	j = 1675
	k = d
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
W:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G14
	if bE != bF {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao <= C {
		goto x
	}
	if C <= ao>>1 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bG+C<<2))) = g
f:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto y
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		o = d
		p = au
		goto e
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	o = d
	p = aw
	goto e
Y:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, bJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	if D != 0 {
		goto aa
	}
	O = 1676
	w = g
	F = d
	goto n
x:
	bH = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= bH {
		goto f
	}
	O = 1676
	w = g
	F = d
	goto n
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto f
T:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + 1
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	s = L
	u = K
	aE = b + 64
	aF = 2
	goto U
}
func Fn5229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b1 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, p+124398, b)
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
	Fn5180(m, aU+88819, 85, aU+3137)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27538
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, s+124398, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[39])))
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
	Fn5180(m, aH+88819, d, aH+3137)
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
	a2 = Fn5221(m, l3, I, b+64, b+80, l2, o, a1+93776)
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
	aX = Fn5221(m, l3, I, b+64, b+80, l2, o, aW+93776)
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
	X = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[40])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[41])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[42])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[43])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[44])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[45])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[46])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[47])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[48])))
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
func Fn5950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, V, bc, w, W, G, X, H, Y, bd, be, I, Z, J, aa int32
	var x, bf, bg, bh, bi, bj, ab, K, L, ac, bk, ad, ae, N, q, r int32
	var bl, bm, bn, bo, af, bp, ag, bq, f, br, ah, bs, bt, c, ai, bu int32
	var O, bv, s, aj, ak, bw, bx, by, al, g, bz, am, bA, an, bB, bC int32
	var h, P, ao, ap, bD, aq, bE, ar, bF, bG, y, as, at, i, au, bH int32
	var bI, Q, d, av, aw, bJ, bK, ax, ay, az, bL, z, R, aA, o, e int32
	var aB, aC, aD, aE, bM, aF, bN, bO, S, aG, bP, bQ, bR, bS, aH, aI int32
	var A, aJ, aK, aL, aM, aN, T, U, aO, aP, aQ, aR, aS, j, k, l int32
	var n, aT, aU, aV, aW, aX, aY, aZ, a0, t, a1, p, B, a2, a3, C int32
	var a4, a5, u, D, bT, bU, bV, E, a6, a7, F, a8, a9, ba, v int32
	var bW int64
	_, _ = bh, bV
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bW = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 113629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+124398, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	ba = m.G1
	Fn5680(m, ba+113578, 493, ba+3791)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 113629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27538
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+124398, b+32)
	a = m.M
	goto c
H:
	u = q + 2
	goto a
I:
	u = q + 3
	goto a
f:
	bp = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[51])))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ah == 0 {
		goto J
	}
	bs = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bs
K:
	if c != 0 {
		goto L
	}
	t = 493
g:
	a1 = m.G1
	Fn5680(m, a1+113578, t, a1+3791)
	a = m.M
	p = 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		v = p
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		v = p
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		v = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = p
	goto e
q:
	ab = (2 - l2) & 3
	if ab == 0 {
		N = l2
		goto M
	}
	K = l2
	L = b + 72 + l2<<2
	ac = ab
N:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if bk == 0 {
		u = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		K = ad
		L = L + 4
		ac = ae
		goto N
	}
	N = ad
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = N
	r = b + 72 + N<<2
O:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if bl == 0 {
		u = q
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bm != 0 {
		goto P
	}
	u = q + 1
	goto a
E:
	bi = m.G1
	bj = Fn5882(m, l3, W, b+56, b+72, l2, w, bi+113629)
	a = m.M
	if bj < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	bd = m.G1
	be = Fn5882(m, l3, W, b+56, b+72, l2, w, bd+113629)
	a = m.M
	if be < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
P:
	bn = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bn == 0 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bo == 0 {
		goto I
	}
	af = q + 4
	if af != 2 {
		q = af
		r = r + 16
		goto O
	}
	goto f
J:
	bt = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bt
	goto K
L:
	ai = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[52])))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[53])))
	bv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, O, bv)
	a = m.M
	if s == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		g = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	g = s
r:
	bz = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[54])))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if an == 0 {
		goto V
	}
	bB = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	h = bB
W:
	P = 494
	if h == 0 {
		aO = g
		aP = P
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bD = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[55])))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ar == 0 {
		goto X
	}
	bF = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	y = bF
Y:
	if y != 0 {
		goto Z
	}
	aQ = h
	aR = 0
	aS = P
aa:
	j = aQ
	k = aR
	l = 0
	n = aS
b:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if l == 0 {
		t = n
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		t = n
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		t = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = n
	goto g
s:
	aQ = 0
	aR = aO
	aS = aP
	goto aa
v:
	aO = 0
	aP = 494
	goto s
U:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto ab
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ak, bx)
	a = m.M
	if by == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	al = Fn5683(m, O)
	a = m.M
	if al == 0 {
		goto v
	}
	g = al
	goto r
V:
	bC = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	h = bC
	goto W
X:
	bG = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	y = bG
	goto Y
Z:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		aN = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	Q = 0
	d = m.Env.PyObject_VectorcallMethod(m, bI, b+56, int32(-2147483646), Q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if d != 0 {
		goto ad
	}
	j = i
	k = 0
	l = Q
	n = P
	goto b
m:
	j = T
	k = U
	l = 0
	n = 493
	goto b
x:
	T = 0
	U = aN
	goto m
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G13
	if bJ != bK {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto af
	}
	o = d
n:
	e = m.Env.PyNumber_Add(m, i, o)
	a = m.M
	if e != 0 {
		goto ag
	}
	j = i
	k = 0
	l = o
	n = 493
	goto b
z:
	if 1073741823 < R {
		o = z
		goto n
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		o = z
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = z
	goto n
ae:
	az = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if az != 0 {
		goto ah
	}
	j = i
	k = d
	l = Q
	n = 493
	goto b
af:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	z = d
	R = ay
	goto z
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	z = az
	R = bL
	goto z
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+64))
	if aF == 0 {
		goto ai
	}
	bN = m.G1
	bO = m.Env.Py_EnterRecursiveCall(m, bN+12755)
	a = m.M
	if bO != 0 {
		aN = e
		goto x
	}
	S = 0
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, e, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		A = aG
		goto C
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP != 0 {
		T = S
		U = e
		goto m
	}
	bQ = m.G1
	bR = m.G20
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+51292)
	a = m.M
	T = S
	U = e
	goto m
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto D
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		p = A
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		p = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	goto i
ai:
	aH = 0
	aI = m.Env.PyObject_Call(m, c, e, aH)
	a = m.M
	if aI != 0 {
		A = aI
		goto C
	}
	j = 0
	k = e
	l = aH
	n = 493
	goto b
}
func Fn5951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, V, bc, w, W, G, X, H, Y, bd, be, I, Z, J, aa int32
	var x, bf, bg, bh, bi, bj, ab, K, L, ac, bk, ad, ae, N, q, r int32
	var bl, bm, bn, bo, af, bp, ag, bq, f, br, ah, bs, bt, c, ai, bu int32
	var O, bv, s, aj, ak, bw, bx, by, al, g, bz, am, bA, an, bB, bC int32
	var h, P, ao, ap, bD, aq, bE, ar, bF, bG, y, as, at, i, au, bH int32
	var bI, Q, d, av, aw, bJ, bK, ax, ay, az, bL, z, R, aA, o, e int32
	var aB, aC, aD, aE, bM, aF, bN, bO, S, aG, bP, bQ, bR, bS, aH, aI int32
	var A, aJ, aK, aL, aM, aN, T, U, aO, aP, aQ, aR, aS, j, k, l int32
	var n, aT, aU, aV, aW, aX, aY, aZ, a0, t, a1, p, B, a2, a3, C int32
	var a4, a5, u, D, bT, bU, bV, E, a6, a7, F, a8, a9, ba, v int32
	var bW int64
	_, _ = bh, bV
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bW = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 112800
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+124398, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	ba = m.G1
	Fn5680(m, ba+112749, 496, ba+3791)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 112800
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27538
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+124398, b+32)
	a = m.M
	goto c
H:
	u = q + 2
	goto a
I:
	u = q + 3
	goto a
f:
	bp = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[51])))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ah == 0 {
		goto J
	}
	bs = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bs
K:
	if c != 0 {
		goto L
	}
	t = 496
g:
	a1 = m.G1
	Fn5680(m, a1+112749, t, a1+3791)
	a = m.M
	p = 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		v = p
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		v = p
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		v = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = p
	goto e
q:
	ab = (2 - l2) & 3
	if ab == 0 {
		N = l2
		goto M
	}
	K = l2
	L = b + 72 + l2<<2
	ac = ab
N:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if bk == 0 {
		u = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		K = ad
		L = L + 4
		ac = ae
		goto N
	}
	N = ad
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = N
	r = b + 72 + N<<2
O:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if bl == 0 {
		u = q
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bm != 0 {
		goto P
	}
	u = q + 1
	goto a
E:
	bi = m.G1
	bj = Fn5882(m, l3, W, b+56, b+72, l2, w, bi+112800)
	a = m.M
	if bj < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	bd = m.G1
	be = Fn5882(m, l3, W, b+56, b+72, l2, w, bd+112800)
	a = m.M
	if be < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
P:
	bn = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bn == 0 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bo == 0 {
		goto I
	}
	af = q + 4
	if af != 2 {
		q = af
		r = r + 16
		goto O
	}
	goto f
J:
	bt = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bt
	goto K
L:
	ai = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[52])))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[53])))
	bv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, O, bv)
	a = m.M
	if s == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		g = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	g = s
r:
	bz = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[54])))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if an == 0 {
		goto V
	}
	bB = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	h = bB
W:
	P = 497
	if h == 0 {
		aO = g
		aP = P
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bD = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[57])))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ar == 0 {
		goto X
	}
	bF = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	y = bF
Y:
	if y != 0 {
		goto Z
	}
	aQ = h
	aR = 0
	aS = P
aa:
	j = aQ
	k = aR
	l = 0
	n = aS
b:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if l == 0 {
		t = n
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		t = n
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		t = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = n
	goto g
s:
	aQ = 0
	aR = aO
	aS = aP
	goto aa
v:
	aO = 0
	aP = 497
	goto s
U:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto ab
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ak, bx)
	a = m.M
	if by == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	al = Fn5683(m, O)
	a = m.M
	if al == 0 {
		goto v
	}
	g = al
	goto r
V:
	bC = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	h = bC
	goto W
X:
	bG = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	y = bG
	goto Y
Z:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		aN = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	Q = 0
	d = m.Env.PyObject_VectorcallMethod(m, bI, b+56, int32(-2147483646), Q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if d != 0 {
		goto ad
	}
	j = i
	k = 0
	l = Q
	n = P
	goto b
m:
	j = T
	k = U
	l = 0
	n = 496
	goto b
x:
	T = 0
	U = aN
	goto m
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G13
	if bJ != bK {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto af
	}
	o = d
n:
	e = m.Env.PyNumber_Add(m, i, o)
	a = m.M
	if e != 0 {
		goto ag
	}
	j = i
	k = 0
	l = o
	n = 496
	goto b
z:
	if 1073741823 < R {
		o = z
		goto n
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		o = z
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = z
	goto n
ae:
	az = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if az != 0 {
		goto ah
	}
	j = i
	k = d
	l = Q
	n = 496
	goto b
af:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	z = d
	R = ay
	goto z
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	z = az
	R = bL
	goto z
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+64))
	if aF == 0 {
		goto ai
	}
	bN = m.G1
	bO = m.Env.Py_EnterRecursiveCall(m, bN+12755)
	a = m.M
	if bO != 0 {
		aN = e
		goto x
	}
	S = 0
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, e, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		A = aG
		goto C
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP != 0 {
		T = S
		U = e
		goto m
	}
	bQ = m.G1
	bR = m.G20
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+51292)
	a = m.M
	T = S
	U = e
	goto m
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto D
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		p = A
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		p = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	goto i
ai:
	aH = 0
	aI = m.Env.PyObject_Call(m, c, e, aH)
	a = m.M
	if aI != 0 {
		A = aI
		goto C
	}
	j = 0
	k = e
	l = aH
	n = 496
	goto b
}
func Fn6124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bY = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 81127
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, x+124398, b)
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
	Fn5680(m, aV+81091, 2820, aV+3791)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 81127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27538
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, B+124398, b+32)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[60])))
	if ag == ba {
		goto G
	}
	bc = m.G35
	if ag != bc {
		goto H
	}
G:
	bd = Fn5666(m, c, ah)
	a = m.M
	e = bd
I:
	if e != 0 {
		goto J
	}
	i = 2821
a:
	aM = m.G1
	Fn5680(m, aM+81091, i, aM+3791)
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
	a4 = Fn5882(m, l3, W, b+56, b+72, l2, w, a3+81127)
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
	aZ = Fn5882(m, l3, W, b+56, b+72, l2, w, aY+81127)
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
	o = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[61])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[62])))
	if an == br {
		goto W
	}
	bt = m.G35
	if an != bt {
		goto X
	}
W:
	bu = Fn5666(m, c, ao)
	a = m.M
	n = bu
Y:
	if n == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[63])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[60])))
	if au == by {
		goto af
	}
	bA = m.G35
	if au != bA {
		goto ag
	}
af:
	bB = Fn5666(m, c, av)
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
	q = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[64])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[65])))
	if aB == bP {
		goto al
	}
	bR = m.G35
	if aB != bR {
		goto am
	}
al:
	bS = Fn5666(m, c, aC)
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
func Fn6473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bZ = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 27538
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, k+124398, b+16)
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
	Fn6377(m, aZ+91499, 83, aZ+2793)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, aO+109593, b+48)
	a = m.M
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 27538
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, l+124398, b+64)
	a = m.M
	goto b
q:
	if l2 != 2 {
		goto D
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 93776
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, G+109593, b)
	a = m.M
	goto b
r:
	a2 = m.G1
	a3 = Fn6461(m, l3, l1+l2<<2, b+96, b+128, l2, B, a2+93776)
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
	W = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[70])))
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
	Fn6377(m, aC+91499, d, aC+2793)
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
	i = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[71])))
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
	by = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[72])))
	K = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[73])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[74])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[75])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[72])))
	L = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[76])))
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
	ai = Fn6380(m, K)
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
	an = Fn6380(m, L)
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
	av = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[77])))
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
func Fn6633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	bD = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto G
	}
	aL = k + 6718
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
	bG = m.Env.PyErr_Format(m, bF, k+124398, b)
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
	Fn6524(m, bj+86667, 89, bj+2958)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27538
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, A+124398, b+32)
	a = m.M
	goto e
a:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = Fn6634(m, l0, bH, bI, bJ, bK, e, d, f, c)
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
	bm = Fn6625(m, l3, l1+l2<<2, b+64, c, b+96, l2, I, bl+86903, 1)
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
	aL = k + 7192
	goto H
I:
	aM = 4
	goto J
}
func Fn6688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b9 = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[82])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 73089
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 124857
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, G+124398, b)
	a = m.M
b:
	ak = m.G1
	Fn6524(m, ak+73050, 512, ak+2958)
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
	Fn6524(m, a6+73050, f, a6+2958)
	a = m.M
	s = 0
	u = e
	goto c
o:
	bo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[85])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[88])))
	R = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[90])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[91])))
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
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[83])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[84])))
	if aa < 1 {
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bi != 12 {
		goto v
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[84]))) = ac
	v = *(*int32)(unsafe.Add(a, uint32(ab+1006468+ac<<2)+2380))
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
	be = Fn6625(m, l3, l1+l2<<2, b+56, Q, b+52, l2, O, bd+73089, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 73089
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 124857
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, D+124398, b+32)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[92])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[93])))
	b1 = m.Env.PyDict_SetItem(m, k, bZ, b0)
	a = m.M
	if b1 < 0 {
		goto h
	}
	aV = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[94])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[95])))
	b4 = m.Env.PyDict_SetItem(m, k, b2, b3)
	a = m.M
	if b4 < 0 {
		goto h
	}
	y = m.G1
	aW = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96])))
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[87])))
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[88])))
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
	l = Fn6519(m, y+863856, aW, b5, c, b6, b7, b8)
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
	bV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	bX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	aT = Fn6519(m, x+863840, V, bV, V, bW, bX, bY)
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
	av = Fn6527(m, R)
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
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[85])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[98])))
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
	bQ = m.Env.Py_EnterRecursiveCall(m, bP+12755)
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
	m.Env.PyErr_SetString(m, bU, bS+51292)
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
func Fn7783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, D, E, e, F, aB, u, v, G, w, H, I, J, aC int32
	var aD, K, x, y, L, aE, N, O, z, i, j, aF, aG, aH, aI, P int32
	var A, Q, B, R, p, aJ, aK, aL, g, h, c, S, aM, d, f, T int32
	var U, V, W, aN, X, aO, Y, aP, aQ, Z, q, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, k, an, ao, l, ap, aq, ar, as int32
	var n, r, aR, aS, aT, s, at, au, t, av, aw, ax, ay, az, o int32
	var aU int64
	_, _ = aL, aT
	C = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = 2
	if D < l2 {
		goto t
	}
	E = D
u:
	e = m.Env.PyTuple_FromArray(m, l1+8, E+-2)
	a = m.M
	if e == 0 {
		o = C
		goto b
	}
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aU = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto k
	}
	if u == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
v:
	I = 2
	if l2 < I {
		goto z
	}
	J = I
A:
	aC = m.G1
	aD = Fn7764(m, l3, l1+l2<<2, b+56, b+72, J, u, aC+93776)
	a = m.M
	if aD < 0 {
		goto k
	}
	if 1 < l2 {
		goto c
	}
	K = (2 - l2) & 3
	if K == 0 {
		z = l2
		goto B
	}
	x = b + 72 + l2<<2
	y = l2
	L = K
C:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if aE == 0 {
		n = y
		goto d
	}
	N = y + 1
	O = L + -1
	if O != 0 {
		x = x + 4
		y = N
		L = O
		goto C
	}
	z = N
B:
	if uint32(l2+1) < 3 {
		goto c
	}
	i = b + 72 + z<<2
	j = z
D:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		n = j
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto E
	}
	n = j + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27538
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+124398, b+32)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	az = m.G1
	Fn7724(m, az+88456, 69, az+2309)
	a = m.M
	o = C
b:
	m.G0 = b + 80
	return o
t:
	E = l2
	goto u
F:
	n = j + 2
	goto d
G:
	n = j + 3
	goto d
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
H:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aM))) = g
	d = m.Env.PySequence_List(m, e)
	a = m.M
	if d == 0 {
		goto m
	}
	f = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	if f == 0 {
		goto m
	}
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
	aN = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[101])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if Y == 0 {
		goto I
	}
	aP = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, h, X, f)
	a = m.M
	Z = aP
J:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z < 0 {
		goto K
	}
	if 1073741823 < q {
		goto p
	}
	aa = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		k = ab
		goto g
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	k = ad
g:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		l = k
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		l = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = k
h:
	if g == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= ar {
		o = l
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		o = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = l
	goto b
j:
	if l2 < 2 {
		goto L
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto c
z:
	J = l2
	goto A
E:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto G
	}
	P = j + 4
	if P != 2 {
		i = i + 16
		j = P
		goto D
	}
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+124398, b)
	a = m.M
	goto e
q:
	am = m.G1
	Fn7724(m, am+88456, 70, am+2309)
	a = m.M
	k = 0
	goto g
a:
	ak = m.G1
	Fn7724(m, ak+88456, 70, ak+2309)
	a = m.M
	al = 0
	if h != 0 {
		k = al
		goto g
	}
	l = al
	goto h
r:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto a
K:
	if 1073741823 < q {
		goto q
	}
	ai = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto q
	}
	aj = f
	goto r
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if d == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah == 0 {
		aj = d
		goto r
	}
	goto a
I:
	aQ = m.Env.PyObject_SetAttr(m, h, X, f)
	a = m.M
	Z = aQ
	goto J
}
func Fn8464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b1 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[103])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 9546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 124857
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, A+124398, b)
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
	Fn8298(m, as+9430, 901, as+2515)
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
	Fn8298(m, bc+9430, o, bc+2515)
	a = m.M
	w = 0
	goto r
i:
	bI = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[106])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104])))
	T = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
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
	bl = Fn8423(m, l3, l1+l2<<2, b+80, N, b+64, l2, K, bk+9546, N)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 9546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 124857
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+124398, b+32)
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
	au = Fn8301(m, T)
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
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[107])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[108])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[109])))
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
	j = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[110])))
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
func Fn8497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b1 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[103])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 9546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 124857
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, A+124398, b)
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
	Fn8298(m, as+9337, 1633, as+2515)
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
	Fn8298(m, bc+9337, o, bc+2515)
	a = m.M
	w = 0
	goto r
i:
	bI = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[106])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104])))
	T = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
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
	bl = Fn8423(m, l3, l1+l2<<2, b+80, N, b+64, l2, K, bk+9546, N)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 9546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 124857
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+124398, b+32)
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
	au = Fn8301(m, T)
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
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[107])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[108])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[109])))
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
	j = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[110])))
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
func Fn8966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, J, a3, t, K, B, L, C, N, a4, a5, D, O, E, P int32
	var u, a6, a7, a8, a9, ba, Q, F, G, R, bb, S, T, H, g, h int32
	var bc, bd, be, bf, U, bg, c, V, p, bh, W, X, Y, Z, bi, bj int32
	var aa, bk, bl, bm, i, bn, bo, ab, ac, ad, ae, af, q, d, ag, ah int32
	var bp, bq, br, bs, bt, bu, ai, bv, aj, bw, ak, bx, by, e, bz, al int32
	var bA, am, bB, bC, j, an, ao, bD, bE, v, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, I, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, k, l, aL, aM, aN, n, o, aO, aP, aQ, aR, aS, f, w, aT int32
	var aU, x, aV, aW, r, y, bF, bG, bH, z, aX, aY, A, aZ, a0, a1 int32
	var s int32
	var bI int64
	_, _ = a8, bH
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bI = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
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
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto l
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 75293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b)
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
	Fn8736(m, a1+75253, 1042, a1+3760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 75293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+124398, b+32)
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
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[113])))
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
	aM = 1052
J:
	aN = m.G1
	Fn8736(m, aN+75253, aM, aN+3760)
	a = m.M
	n = 0
	o = d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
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
o:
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
	ba = Fn8873(m, l3, K, b+64, b+56, l2, t, a9+75293)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto o
k:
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
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn8873(m, l3, K, b+64, b+56, l2, t, a4+75293)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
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
	Fn8736(m, aS+75253, 1051, aS+3760)
	a = m.M
	f = V
	goto c
p:
	n = d
	o = d
	goto m
a:
	aL = m.G1
	Fn8736(m, aL+75253, k, aL+3760)
	a = m.M
	n = 0
	o = l
	goto m
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	k = aJ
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
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aE = m.G1
	Fn8736(m, aE+75253, 1051, aE+3760)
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
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[113])))
	if Z == bi {
		goto W
	}
	bk = m.G35
	if Z != bk {
		goto X
	}
W:
	bl = Fn8894(m, p, aa)
	a = m.M
	i = bl
Y:
	if i == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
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
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[115])))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[116])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < ag {
		goto u
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[117])))
	bu = m.Env.PyDict_SetItem(m, d, bt, q)
	a = m.M
	if bu < 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Z:
	bv = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[118])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ak == 0 {
		goto aa
	}
	bx = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bx
ab:
	if e == 0 {
		goto v
	}
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[116])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if am == 0 {
		goto ac
	}
	bB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	j = bB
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
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483644), int32(0))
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
	aM = 1053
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
	aB = 1053
	if e != 0 {
		goto S
	}
	k = aB
	l = d
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		k = 1052
		l = ag
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 1052
	I = 0
	if ax == I {
		aI = d
		aJ = ay
		aK = I
		goto q
	}
	k = ay
	l = I
	goto a
aa:
	by = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = by
	goto ab
ac:
	bC = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	j = bC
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
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto p
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 1053
	if aG != 0 {
		k = aH
		l = d
		goto a
	}
	aI = e
	aJ = aH
	aK = d
	goto q
}
func Fn8967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, J, a3, t, K, B, L, C, N, a4, a5, D, O, E, P int32
	var u, a6, a7, a8, a9, ba, Q, F, G, R, bb, S, T, H, g, h int32
	var bc, bd, be, bf, U, bg, c, V, p, bh, W, X, Y, Z, bi, bj int32
	var aa, bk, bl, bm, i, bn, bo, ab, ac, ad, ae, af, q, d, ag, ah int32
	var bp, bq, br, bs, bt, bu, ai, bv, aj, bw, ak, bx, by, e, bz, al int32
	var bA, am, bB, bC, j, an, ao, bD, bE, v, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, I, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, k, l, aL, aM, aN, n, o, aO, aP, aQ, aR, aS, f, w, aT int32
	var aU, x, aV, aW, r, y, bF, bG, bH, z, aX, aY, A, aZ, a0, a1 int32
	var s int32
	var bI int64
	_, _ = a8, bH
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bI = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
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
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto l
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 82242
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b)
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
	Fn8736(m, a1+82202, 1056, a1+3760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 82242
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+124398, b+32)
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
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[113])))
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
	aM = 1066
J:
	aN = m.G1
	Fn8736(m, aN+82202, aM, aN+3760)
	a = m.M
	n = 0
	o = d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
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
o:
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
	ba = Fn8873(m, l3, K, b+64, b+56, l2, t, a9+82242)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto o
k:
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
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn8873(m, l3, K, b+64, b+56, l2, t, a4+82242)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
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
	Fn8736(m, aS+82202, 1065, aS+3760)
	a = m.M
	f = V
	goto c
p:
	n = d
	o = d
	goto m
a:
	aL = m.G1
	Fn8736(m, aL+82202, k, aL+3760)
	a = m.M
	n = 0
	o = l
	goto m
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	k = aJ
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
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aE = m.G1
	Fn8736(m, aE+82202, 1065, aE+3760)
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
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[113])))
	if Z == bi {
		goto W
	}
	bk = m.G35
	if Z != bk {
		goto X
	}
W:
	bl = Fn8894(m, p, aa)
	a = m.M
	i = bl
Y:
	if i == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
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
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[115])))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[116])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < ag {
		goto u
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[117])))
	bu = m.Env.PyDict_SetItem(m, d, bt, q)
	a = m.M
	if bu < 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Z:
	bv = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[118])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ak == 0 {
		goto aa
	}
	bx = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bx
ab:
	if e == 0 {
		goto v
	}
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[116])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if am == 0 {
		goto ac
	}
	bB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	j = bB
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
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483644), int32(0))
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
	aM = 1067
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
	aB = 1067
	if e != 0 {
		goto S
	}
	k = aB
	l = d
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		k = 1066
		l = ag
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 1066
	I = 0
	if ax == I {
		aI = d
		aJ = ay
		aK = I
		goto q
	}
	k = ay
	l = I
	goto a
aa:
	by = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = by
	goto ab
ac:
	bC = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	j = bC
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
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto p
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 1067
	if aG != 0 {
		k = aH
		l = d
		goto a
	}
	aI = e
	aJ = aH
	aK = d
	goto q
}
func Fn8976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bM = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 75674
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b)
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
	Fn8736(m, a1+75634, 1149, a1+3760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 75674
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, y+124398, b+32)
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
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[113])))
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
	Fn8736(m, aN+75634, aM, aN+3760)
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
	ba = Fn8873(m, l3, K, b+64, b+56, l2, t, a9+75674)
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
	a5 = Fn8873(m, l3, K, b+64, b+56, l2, t, a4+75674)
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
	Fn8736(m, aS+75634, 1150, aS+3760)
	a = m.M
	f = V
	goto c
q:
	n = d
	o = d
	goto n
a:
	aL = m.G1
	Fn8736(m, aL+75634, k, aL+3760)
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
	Fn8736(m, aE+75634, 1150, aE+3760)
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
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[113])))
	if Z == bi {
		goto W
	}
	bk = m.G35
	if Z != bk {
		goto X
	}
W:
	bl = Fn8894(m, p, aa)
	a = m.M
	i = bl
Y:
	if i == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[114])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[115])))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[116])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < ag {
		goto k
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[120])))
	bu = m.G18
	bv = m.Env.PyDict_SetItem(m, d, bt, bu)
	a = m.M
	if bv < 0 {
		goto k
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[117])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[118])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[116])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[119])))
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
func Fn8977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, J, a3, t, K, B, L, C, N, a4, a5, D, O, E, P int32
	var u, a6, a7, a8, a9, ba, Q, F, G, R, bb, S, T, H, g, h int32
	var bc, bd, be, bf, U, bg, c, V, p, bh, W, X, Y, Z, bi, bj int32
	var aa, bk, bl, bm, i, bn, bo, ab, ac, ad, ae, af, q, d, ag, ah int32
	var bp, bq, br, bs, bt, bu, ai, bv, aj, bw, ak, bx, by, e, bz, al int32
	var bA, am, bB, bC, j, an, ao, bD, bE, v, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, I, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, k, l, aL, aM, aN, n, o, aO, aP, aQ, aR, aS, f, w, aT int32
	var aU, x, aV, aW, r, y, bF, bG, bH, z, aX, aY, A, aZ, a0, a1 int32
	var s int32
	var bI int64
	_, _ = a8, bH
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bI = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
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
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto l
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 77828
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b)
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
	Fn8736(m, a1+77788, 1155, a1+3760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 77828
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+124398, b+32)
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
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[113])))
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
	aM = 1165
J:
	aN = m.G1
	Fn8736(m, aN+77788, aM, aN+3760)
	a = m.M
	n = 0
	o = d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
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
o:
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
	ba = Fn8873(m, l3, K, b+64, b+56, l2, t, a9+77828)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto o
k:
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
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn8873(m, l3, K, b+64, b+56, l2, t, a4+77828)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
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
	Fn8736(m, aS+77788, 1164, aS+3760)
	a = m.M
	f = V
	goto c
p:
	n = d
	o = d
	goto m
a:
	aL = m.G1
	Fn8736(m, aL+77788, k, aL+3760)
	a = m.M
	n = 0
	o = l
	goto m
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	k = aJ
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
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aE = m.G1
	Fn8736(m, aE+77788, 1164, aE+3760)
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
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[113])))
	if Z == bi {
		goto W
	}
	bk = m.G35
	if Z != bk {
		goto X
	}
W:
	bl = Fn8894(m, p, aa)
	a = m.M
	i = bl
Y:
	if i == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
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
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[115])))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[116])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < ag {
		goto u
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[117])))
	bu = m.Env.PyDict_SetItem(m, d, bt, q)
	a = m.M
	if bu < 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Z:
	bv = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[118])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ak == 0 {
		goto aa
	}
	bx = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bx
ab:
	if e == 0 {
		goto v
	}
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[116])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if am == 0 {
		goto ac
	}
	bB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	j = bB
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
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483644), int32(0))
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
	aM = 1166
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
	aB = 1166
	if e != 0 {
		goto S
	}
	k = aB
	l = d
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		k = 1165
		l = ag
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 1165
	I = 0
	if ax == I {
		aI = d
		aJ = ay
		aK = I
		goto q
	}
	k = ay
	l = I
	goto a
aa:
	by = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = by
	goto ab
ac:
	bC = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	j = bC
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
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto p
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 1166
	if aG != 0 {
		k = aH
		l = d
		goto a
	}
	aI = e
	aJ = aH
	aK = d
	goto q
}
func Fn8983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, T, a3, t, U, E, V, F, W, a4, a5, G, X, H, Y int32
	var u, a6, a7, a8, a9, ba, Z, I, J, aa, bb, ab, ac, K, k, l int32
	var bc, bd, be, bf, ad, bg, ae, f, c, bh, af, bi, bj, e, L, bk int32
	var p, bl, bm, N, bn, bo, bp, g, bq, br, bs, bt, bu, O, ag, ah int32
	var ai, bv, q, aj, ak, al, am, bw, bx, d, an, ao, P, ap, aq, by int32
	var bz, bA, bB, ar, bC, Q, as, at, au, bD, bE, av, aw, ax, n, ay int32
	var az, bF, bG, aA, bH, bI, bJ, o, bK, bL, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, v, w, aK, aL, aM, aN, aO, aP, h, i, aQ, R, S int32
	var x, y, aR, aS, j, z, aT, aU, A, aV, aW, r, B, bM, bN, bO int32
	var C, aX, aY, D, aZ, a0, a1, s int32
	var bP int64
	_, _ = a8, bO
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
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
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 82610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a1 = m.G1
	Fn8736(m, a1+82570, 1259, a1+3760)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 82610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27538
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+124398, b+32)
	a = m.M
	goto c
D:
	r = k + 2
	goto b
E:
	r = k + 3
	goto b
f:
	bg = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[121])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if af == 0 {
		goto F
	}
	bi = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = bi
G:
	L = 1268
	if e != 0 {
		goto H
	}
	h = 0
	i = L
a:
	aQ = m.G1
	Fn8736(m, aQ+82570, i, aQ+3760)
	a = m.M
	R = h
	S = 0
I:
	if R == 0 {
		j = S
		goto j
	}
	x = R
	y = S
J:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		j = y
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		j = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = y
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = j
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		s = j
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		s = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = j
	goto e
n:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto K
	}
	I = l2
	J = b + 72 + l2<<2
	aa = Z
L:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		r = I
		goto b
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto L
	}
	K = ab
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = K
	l = b + 72 + K<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if bc == 0 {
		r = k
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bd != 0 {
		goto N
	}
	r = k + 1
	goto b
A:
	a9 = m.G1
	ba = Fn8873(m, l3, U, b+56, b+72, l2, t, a9+82610)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a4 = m.G1
	a5 = Fn8873(m, l3, U, b+56, b+72, l2, t, a4+82610)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto m
N:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if be == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bf == 0 {
		goto E
	}
	ad = k + 4
	if ad != 2 {
		k = ad
		l = l + 16
		goto M
	}
	goto f
F:
	bj = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	e = bj
	goto G
H:
	bk = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[122])))
	bl = m.G5
	if p != bl {
		goto S
	}
	bm = m.G5
	if e != bm {
		goto g
	}
	q = 1
h:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if q != 0 {
		goto T
	}
	n = 0
U:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
V:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = m.G16
	bG = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[123])))
	if az == bF {
		goto W
	}
	bH = m.G35
	if az != bH {
		goto X
	}
W:
	bI = Fn8894(m, f, aA)
	a = m.M
	o = bI
Y:
	if o == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if aB == 0 {
		goto aa
	}
	R = n
	S = aB
	goto I
r:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = aN
	i = aP
	goto a
s:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		h = v
		i = L
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	aM = 1268
	if aL != 0 {
		h = v
		i = aM
		goto a
	}
	aN = v
	aO = w
	aP = aM
	goto r
t:
	v = aJ
	w = e
	goto s
ab:
	bv = m.Env.PyUnicode_Equal(m, e, p)
	a = m.M
	q = base.B2i32(bv != 0)
	goto h
g:
	g = m.Env.PyObject_RichCompare(m, e, p, int32(2))
	a = m.M
	if g != 0 {
		goto ac
	}
	aJ = 0
	goto t
S:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G10
	if N == bn {
		goto g
	}
	bo = m.G26
	if N != bo {
		goto ad
	}
	if e != p {
		goto g
	}
	q = 1
	goto h
ad:
	bp = m.G27
	if N != bp {
		goto g
	}
	if e != p {
		goto ab
	}
	q = 1
	goto h
ac:
	bq = m.G18
	if g == bq {
		goto u
	}
	br = m.G17
	if g == br {
		goto u
	}
	bs = m.G5
	if g != bs {
		goto ae
	}
u:
	bt = m.G18
	O = base.B2i32(g == bt)
af:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto v
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ai = 0
	if O < ai {
		aJ = ai
		goto t
	}
	q = O
	goto h
ae:
	bu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	O = bu
	goto af
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
ag:
	am = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if d == 0 {
		h = 0
		i = L
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		aq = P
		goto ah
	}
	ap = P + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
ah:
	by = m.G18
	if d == by {
		goto x
	}
	bz = m.G17
	if d == bz {
		goto x
	}
	bA = m.G5
	if d != bA {
		goto ai
	}
x:
	bB = m.G18
	Q = aq
	as = base.B2i32(d != bB)
aj:
	if 1073741823 < Q {
		goto y
	}
	at = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if as != 0 {
		n = d
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	av = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if av == 0 {
		goto al
	}
	x = d
	y = av
	goto J
ai:
	ar = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if !(0 <= ar) {
		v = d
		w = d
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = bC
	as = base.B2i32(ar == 0)
	goto aj
al:
	h = d
	i = 1269
	goto a
X:
	bJ = m.Env.PyObject_GetItem(m, f, aA)
	a = m.M
	o = bJ
	goto Y
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG <= 1073741823 {
		goto am
	}
	h = n
	i = 1271
	goto a
aa:
	h = n
	i = 1271
	goto a
am:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	aI = 1271
	if aH != 0 {
		h = n
		i = aI
		goto a
	}
	aN = n
	aO = c
	aP = aI
	goto r
}
func Fn8986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, T, a3, t, U, E, V, F, W, a4, a5, G, X, H, Y int32
	var u, a6, a7, a8, a9, ba, Z, I, J, aa, bb, ab, ac, K, k, l int32
	var bc, bd, be, bf, ad, bg, ae, f, c, bh, af, bi, bj, e, L, bk int32
	var p, bl, bm, N, bn, bo, bp, g, bq, br, bs, bt, bu, O, ag, ah int32
	var ai, bv, q, aj, ak, al, am, bw, bx, d, an, ao, P, ap, aq, by int32
	var bz, bA, bB, ar, bC, Q, as, at, au, bD, bE, av, aw, ax, n, ay int32
	var az, bF, bG, aA, bH, bI, bJ, o, bK, bL, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, v, w, aK, aL, aM, aN, aO, aP, h, i, aQ, R, S int32
	var x, y, aR, aS, j, z, aT, aU, A, aV, aW, r, B, bM, bN, bO int32
	var C, aX, aY, D, aZ, a0, a1, s int32
	var bP int64
	_, _ = a8, bO
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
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
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 78889
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a1 = m.G1
	Fn8736(m, a1+78849, 1300, a1+3760)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 78889
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27538
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+124398, b+32)
	a = m.M
	goto c
D:
	r = k + 2
	goto b
E:
	r = k + 3
	goto b
f:
	bg = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[121])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if af == 0 {
		goto F
	}
	bi = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = bi
G:
	L = 1309
	if e != 0 {
		goto H
	}
	h = 0
	i = L
a:
	aQ = m.G1
	Fn8736(m, aQ+78849, i, aQ+3760)
	a = m.M
	R = h
	S = 0
I:
	if R == 0 {
		j = S
		goto j
	}
	x = R
	y = S
J:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		j = y
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		j = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = y
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = j
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		s = j
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		s = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = j
	goto e
n:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto K
	}
	I = l2
	J = b + 72 + l2<<2
	aa = Z
L:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		r = I
		goto b
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto L
	}
	K = ab
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = K
	l = b + 72 + K<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if bc == 0 {
		r = k
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bd != 0 {
		goto N
	}
	r = k + 1
	goto b
A:
	a9 = m.G1
	ba = Fn8873(m, l3, U, b+56, b+72, l2, t, a9+78889)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a4 = m.G1
	a5 = Fn8873(m, l3, U, b+56, b+72, l2, t, a4+78889)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto m
N:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if be == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bf == 0 {
		goto E
	}
	ad = k + 4
	if ad != 2 {
		k = ad
		l = l + 16
		goto M
	}
	goto f
F:
	bj = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	e = bj
	goto G
H:
	bk = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[122])))
	bl = m.G5
	if p != bl {
		goto S
	}
	bm = m.G5
	if e != bm {
		goto g
	}
	q = 1
h:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if q != 0 {
		goto T
	}
	n = 0
U:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
V:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = m.G16
	bG = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[123])))
	if az == bF {
		goto W
	}
	bH = m.G35
	if az != bH {
		goto X
	}
W:
	bI = Fn8894(m, f, aA)
	a = m.M
	o = bI
Y:
	if o == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if aB == 0 {
		goto aa
	}
	R = n
	S = aB
	goto I
r:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = aN
	i = aP
	goto a
s:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		h = v
		i = L
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	aM = 1309
	if aL != 0 {
		h = v
		i = aM
		goto a
	}
	aN = v
	aO = w
	aP = aM
	goto r
t:
	v = aJ
	w = e
	goto s
ab:
	bv = m.Env.PyUnicode_Equal(m, e, p)
	a = m.M
	q = base.B2i32(bv != 0)
	goto h
g:
	g = m.Env.PyObject_RichCompare(m, e, p, int32(2))
	a = m.M
	if g != 0 {
		goto ac
	}
	aJ = 0
	goto t
S:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G10
	if N == bn {
		goto g
	}
	bo = m.G26
	if N != bo {
		goto ad
	}
	if e != p {
		goto g
	}
	q = 1
	goto h
ad:
	bp = m.G27
	if N != bp {
		goto g
	}
	if e != p {
		goto ab
	}
	q = 1
	goto h
ac:
	bq = m.G18
	if g == bq {
		goto u
	}
	br = m.G17
	if g == br {
		goto u
	}
	bs = m.G5
	if g != bs {
		goto ae
	}
u:
	bt = m.G18
	O = base.B2i32(g == bt)
af:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto v
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ai = 0
	if O < ai {
		aJ = ai
		goto t
	}
	q = O
	goto h
ae:
	bu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	O = bu
	goto af
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
ag:
	am = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if d == 0 {
		h = 0
		i = L
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		aq = P
		goto ah
	}
	ap = P + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
ah:
	by = m.G18
	if d == by {
		goto x
	}
	bz = m.G17
	if d == bz {
		goto x
	}
	bA = m.G5
	if d != bA {
		goto ai
	}
x:
	bB = m.G18
	Q = aq
	as = base.B2i32(d != bB)
aj:
	if 1073741823 < Q {
		goto y
	}
	at = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if as != 0 {
		n = d
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	av = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if av == 0 {
		goto al
	}
	x = d
	y = av
	goto J
ai:
	ar = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if !(0 <= ar) {
		v = d
		w = d
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = bC
	as = base.B2i32(ar == 0)
	goto aj
al:
	h = d
	i = 1310
	goto a
X:
	bJ = m.Env.PyObject_GetItem(m, f, aA)
	a = m.M
	o = bJ
	goto Y
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG <= 1073741823 {
		goto am
	}
	h = n
	i = 1312
	goto a
aa:
	h = n
	i = 1312
	goto a
am:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	aI = 1312
	if aH != 0 {
		h = n
		i = aI
		goto a
	}
	aN = n
	aO = c
	aP = aI
	goto r
}
func Fn9789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bF = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[127])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 58602
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 27538
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+124398, b+16)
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
	Fn9626(m, a8+58551, 1719, a8+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 58602
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 27538
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, B+124398, b+48)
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
	bn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[128])))
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[129])))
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
	o = Fn9612(m, n, ay, ax)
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
	Fn9626(m, aW+58551, S, aW+2429)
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
	bh = Fn9730(m, l3, U, b+72, b+88, l2, t, bg+58602)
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
	bc = Fn9730(m, l3, U, b+72, b+88, l2, t, bb+58602)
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
	aj = Fn9629(m, L)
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
	Fn9626(m, aV+58551, 1720, aV+2429)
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
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[130])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 20880
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, aD+62460, b)
	a = m.M
ab:
	aQ = m.G1
	Fn9626(m, aQ+58551, 1723, aQ+2429)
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
	aL = Fn9612(m, p, aJ, aK)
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
func Fn9805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, I, aV, t, J, B, K, C, L, aW, aX, D, N, E, O int32
	var u, aY, aZ, a0, a1, a2, P, F, G, Q, a3, R, S, H, k, l int32
	var a4, a5, a6, a7, T, c, e, U, V, a8, a9, v, W, X, Y, Z int32
	var aa, ba, bb, d, ab, ac, ad, ae, af, ag, ah, bc, bd, be, bf, bg int32
	var bh, bi, h, bj, ai, bk, aj, bl, bm, ak, al, am, an, ao, ap, bn int32
	var bo, bp, bq, br, bs, bt, i, bu, aq, bv, ar, bw, bx, as, at, au int32
	var av, by, bz, j, aw, ax, bA, ay, bB, az, bC, bD, aA, aB, aC, aD int32
	var aE, aF, o, p, aG, aH, f, g, aI, q, n, aJ, aK, w, aL, aM int32
	var x, aN, aO, r, y, bE, bF, bG, z, aP, aQ, A, aR, aS, aT, s int32
	var bH int64
	_, _, _, _ = a0, bg, br, bG
	aU = m.G0
	b = aU - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	I = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	bH = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto i
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto j
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+124398, b+32)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aT = m.G1
	Fn9626(m, aT+91457, 1974, aT+2429)
	a = m.M
	s = 0
e:
	m.G0 = b + 112
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y + 27538
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, y+124398, b+64)
	a = m.M
	goto c
z:
	r = k + 2
	goto b
A:
	r = k + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
B:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	v = m.Env.PyObject_VectorcallMethod(m, a9, b+88, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if v != 0 {
		goto D
	}
	f = e
	g = 1975
a:
	aI = m.G1
	Fn9626(m, aI+91457, g, aI+2429)
	a = m.M
	q = f
	n = 0
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		s = n
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		s = n
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		s = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = n
	goto e
n:
	P = (2 - l2) & 3
	if P == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 104 + l2<<2
	Q = P
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a3 == 0 {
		r = F
		goto b
	}
	R = F + 1
	S = Q + -1
	if S != 0 {
		F = R
		G = G + 4
		Q = S
		goto F
	}
	H = R
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = H
	l = b + 104 + H<<2
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		r = k
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto H
	}
	r = k + 1
	goto b
w:
	a1 = m.G1
	a2 = Fn9730(m, l3, J, b+88, b+104, l2, t, a1+93776)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto f
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	aW = m.G1
	aX = Fn9730(m, l3, J, b+88, b+104, l2, t, aW+93776)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto j
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto A
	}
	T = k + 4
	if T != 2 {
		k = T
		l = l + 16
		goto G
	}
	goto f
D:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bb, b+88, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		f = e
		g = 1977
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if ag == 0 {
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah != 0 {
		goto O
	}
N:
	bc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = m.G1
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, bd+65605, b)
	a = m.M
	f = d
	g = 1979
	goto a
O:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[135])))
	h = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, d, bi)
	a = m.M
	if h == 0 {
		f = d
		g = 1979
		goto a
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[136])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aj == 0 {
		goto P
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, h)
	a = m.M
	ak = bl
Q:
	if 0 <= ak {
		goto R
	}
	o = 1979
	p = h
r:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		f = d
		g = o
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		f = d
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = d
	g = o
	goto a
P:
	bm = m.Env.PyObject_SetAttr(m, c, ai, h)
	a = m.M
	ak = bm
	goto Q
R:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	if ao == 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap != 0 {
		goto T
	}
S:
	bn = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = m.G1
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, bo+65605, b+16)
	a = m.M
U:
	f = d
	g = 1980
	goto a
T:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[137])))
	i = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	if i == 0 {
		goto U
	}
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[138])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if ar == 0 {
		goto V
	}
	bw = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, i)
	a = m.M
	as = bw
W:
	if 0 <= as {
		goto X
	}
	o = 1980
	p = i
	goto r
V:
	bx = m.Env.PyObject_SetAttr(m, c, aq, i)
	a = m.M
	as = bx
	goto W
X:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bz, b+88, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if j == 0 {
		f = d
		g = 1981
		goto a
	}
	bA = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[140])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if az == 0 {
		goto Z
	}
	bC = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, j)
	a = m.M
	aA = bC
aa:
	if 0 <= aA {
		goto ab
	}
	o = 1981
	p = j
	goto r
Z:
	bD = m.Env.PyObject_SetAttr(m, c, ay, j)
	a = m.M
	aA = bD
	goto aa
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		q = d
		n = aD
		goto l
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	q = d
	n = aF
	goto l
}
func Fn10708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, T, bc, v, U, C, V, D, W, E, bd, be, F, X, G int32
	var Y, w, bf, bg, bh, H, bi, bj, Z, I, J, aa, bk, ab, ac, K int32
	var f, g, bl, bm, bn, bo, ad, ae, bp, L, bq, N, br, n, af, ag int32
	var bs, bt, bu, ah, c, ai, bv, O, bw, o, aj, ak, bx, by, bz, al int32
	var e, bA, am, bB, an, bC, bD, d, ao, ap, bE, aq, bF, ar, bG, bH int32
	var h, bI, bJ, P, Q, as, at, au, av, p, i, aw, ax, ay, q, az int32
	var aA, aB, aC, aD, aE, aF, bK, bL, R, S, aG, aH, aI, aJ, j, aK int32
	var aL, r, aM, aN, aO, aP, aQ, aR, aS, aT, aU, k, l, aV, aW, aX int32
	var aY, aZ, a0, a1, s, x, a2, a3, y, a4, a5, t, z, bM, bN, bO int32
	var A, a6, a7, B, a8, a9, ba, u int32
	var bP int64
	_, _ = bh, bO
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	T = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto l
	}
	U = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 86201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27538
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+124398, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	ba = m.G1
	Fn10566(m, ba+85971, 274, ba+2275)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 86201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, z+124398, b+32)
	a = m.M
	goto c
E:
	t = f + 2
	goto b
F:
	t = f + 3
	goto b
f:
	ae = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[143])))
	N = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[144])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if n == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	c = n
n:
	ai = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[143])))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[145])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if o == 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		e = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
	e = o
o:
	bA = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[146])))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if an == 0 {
		goto I
	}
	bC = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	d = bC
J:
	if d == 0 {
		aU = e
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bE = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[147])))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ar == 0 {
		goto K
	}
	bG = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, L, aq)
	a = m.M
	h = bG
L:
	if h != 0 {
		goto M
	}
	k = d
	l = 0
r:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if l == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if k == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a:
	a1 = m.G1
	Fn10566(m, a1+85971, 275, a1+2275)
	a = m.M
	s = 0
N:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		u = s
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		u = s
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		u = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = s
	goto e
t:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto O
	}
	I = l2
	J = b + 56 + l2<<2
	aa = Z
P:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if bk == 0 {
		t = I
		goto b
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
		goto f
	}
	f = K
	g = b + 56 + K<<2
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if bl == 0 {
		t = f
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bm != 0 {
		goto R
	}
	t = f + 1
	goto b
B:
	H = 0
	bi = m.G1
	bj = Fn10684(m, l3, U, b+64, H, b+56, l2, v, bi+86201, H)
	a = m.M
	if bj < H {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	bd = m.G1
	be = Fn10684(m, l3, U, b+64, E, b+56, l2, v, bd+86201, E)
	a = m.M
	if be < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
R:
	bn = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bn == 0 {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bo == 0 {
		goto F
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto Q
	}
	goto f
G:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto W
	}
	bs = m.G22
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ag, bt)
	a = m.M
	if bu == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ah = Fn10572(m, N)
	a = m.M
	if ah == 0 {
		goto a
	}
	c = ah
	goto n
p:
	k = 0
	l = aU
	goto r
u:
	aU = 0
	goto p
H:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto X
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ak, by)
	a = m.M
	if bz == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	al = Fn10572(m, O)
	a = m.M
	if al == 0 {
		goto u
	}
	e = al
	goto o
I:
	bD = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	d = bD
	goto J
K:
	bH = m.Env.PyObject_GetAttr(m, L, aq)
	a = m.M
	h = bH
	goto L
M:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G12
	if bI == bJ {
		goto Y
	}
	p = d
	i = 0
	aw = b + 68
	ax = -2147483646
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ay = 0
	q = Fn10563(m, p, aw, ax, ay)
	a = m.M
	if i == ay {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if q != 0 {
		goto aa
	}
	aF = 0
	k = aF
	l = aF
	goto r
Y:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
ab:
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	p = P
	i = Q
	aw = b + 64
	ax = 3
	goto Z
aa:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G12
	if bK == bL {
		goto ad
	}
	j = 0
	aK = -2147483647
	aL = b + 68
	r = c
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aM = 0
	aN = Fn10563(m, r, aL, aK, aM)
	a = m.M
	if j == aM {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if aN != 0 {
		s = aN
		goto N
	}
	goto a
ad:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aG + 1
af:
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aH + 1
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	j = S
	aK = 2
	aL = b + 64
	r = R
	goto ae
}
func Fn10734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a7, b, a8, H, I, P, J, a9, ba, l, z, bb, bc, bd, A int32
	var Q, j, R, be, K, bf, r, S, B, bg, bh, bi, T, U, V, bj int32
	var bk, bl, W, X, h, bm, Y, bn, Z, bo, bp, i, aa, ab, ac, bq int32
	var br, L, N, ad, ae, af, ag, s, p, ah, ai, aj, c, ak, al, am int32
	var an, bs, bt, bu, bv, ao, ap, n, aq, bw, bx, by, ar, as, at, bz int32
	var au, bA, av, bB, bC, o, e, aw, ax, ay, az, k, bD, bE, bF, aA int32
	var aB, q, aC, aD, t, aE, aF, bG, bH, g, aG, aH, aI, aJ, aK, aL int32
	var aM, bI, bJ, aN, bK, bL, bM, bN, C, D, aO, aP, u, E, aQ, aR int32
	var aS, aT, aU, aV, v, F, w, x, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var f, a4, d, G, a5, a6, y int32
	var bO int64
	_, _, _ = bd, bi, bN
	O = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	a8 = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	if l3 == O {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 16215
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 124857
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, B+124398, b+16)
	a = m.M
c:
	X = m.G1
	Fn10566(m, X+16191, 468, X+2275)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		y = d
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		y = d
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		y = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	y = d
	goto d
a:
	a4 = m.G1
	Fn10566(m, a4+16191, f, a4+2275)
	a = m.M
	d = 0
	goto b
e:
	bm = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[150])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if Z == 0 {
		goto F
	}
	bo = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, h, Y)
	a = m.M
	i = bo
G:
	if i != 0 {
		goto H
	}
	aa = 0
	v = aa
	F = h
	w = aa
	x = 491
I:
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if v == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	if w == 0 {
		f = x
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		f = x
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		f = x
		goto a
	}
	a2 = w
	a3 = x
J:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	f = a3
	goto a
K:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto l
	}
	bj = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, V, bk)
	a = m.M
	if bl != 0 {
		goto L
	}
	f = 491
	goto a
M:
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
g:
	R = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[143])))
	K = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[149])))
	bf = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, be, K, bf)
	a = m.M
	if r == 0 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		h = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
	h = r
	goto e
i:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	j = A
	goto g
j:
	J = 0
	a9 = m.G1
	ba = Fn10684(m, l3, l1+l2<<2, b+72, J, b+68, l2, H, a9+16215, J)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ba < J {
		goto M
	}
	if l2 != 0 {
		j = l
		goto g
	}
	if l != 0 {
		j = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 16215
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 124857
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, z+124398, b+48)
	a = m.M
	goto c
D:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto j
l:
	W = Fn10572(m, K)
	a = m.M
	if W != 0 {
		h = W
		goto e
	}
	f = 491
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
F:
	bp = m.Env.PyObject_GetAttr(m, h, Y)
	a = m.M
	i = bp
	goto G
H:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	br = m.G12
	if bq == br {
		goto P
	}
	s = i
	p = 0
	ah = b + 76
	ai = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	aj = 0
	c = Fn10563(m, s, ah, ai, aj)
	a = m.M
	if p == aj {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if c != 0 {
		goto R
	}
	f = 491
	goto a
P:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	s = L
	p = N
	ah = b + 72
	ai = 2
	goto Q
R:
	bs = m.G18
	if c == bs {
		goto p
	}
	bt = m.G17
	if c == bt {
		goto p
	}
	bu = m.G5
	if c != bu {
		goto U
	}
p:
	bv = m.G18
	ap = base.B2i32(c == bv)
V:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap == 0 {
		goto W
	}
	if 1073741823 < n {
		goto q
	}
	aq = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[151])))
	by = m.Env.PyObject_HasAttrWithError(m, j, bx)
	a = m.M
	switch by + 1 {
	case 0:
		f = 492
		goto a
	case 1:
		goto X
	default:
	}
	ar = m.G17
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		d = ar
		goto b
	}
	at = m.G17
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	d = at
	goto b
r:
	v = e
	F = e
	w = aU
	x = aV
	goto I
s:
	aU = 0
	aV = aT
	goto r
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	aS = 493
	if e == 0 {
		f = aS
		goto a
	}
	aT = aS
	goto s
v:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	if u == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		d = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = g
	goto b
w:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		f = D
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP == 0 {
		a2 = C
		a3 = D
		goto J
	}
	f = D
	goto a
U:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto V
	}
	C = c
	D = 491
	goto w
X:
	bz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[152])))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if av == 0 {
		goto Y
	}
	bB = m.T0[av].(func(*base.Module, int32, int32) int32)(m, j, au)
	a = m.M
	o = bB
Z:
	if o != 0 {
		goto aa
	}
	f = 493
	goto a
W:
	if 1073741823 < n {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto b
Y:
	bC = m.Env.PyObject_GetAttr(m, j, au)
	a = m.M
	o = bC
	goto Z
aa:
	e = m.Env.PySet_New(m, o)
	a = m.M
	if e == 0 {
		E = o
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
ab:
	az = 493
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		aT = az
		goto s
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[153])))
	bF = m.Env.PyObject_GetOptionalAttr(m, j, bE, b+72)
	a = m.M
	if bF != 0 {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
ad:
	q = k
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	t = m.Env.PySet_New(m, q)
	a = m.M
	if t == 0 {
		aU = q
		aV = az
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bH, b+72, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if g != 0 {
		goto af
	}
	f = 493
	goto a
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		E = k
		goto t
	}
	q = aB
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bI = m.G47
	if aM == bI {
		goto v
	}
	bJ = m.G5
	if g == bJ {
		goto v
	}
	aN = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 51152
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, aN+27439, b)
	a = m.M
	C = g
	D = 493
	goto w
}
func Fn10986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bU = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 21698
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 27538
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+124398, b+16)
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
	Fn10869(m, a9+21626, 252, a9+2645)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 21698
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 27538
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, C+124398, b+48)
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
	bi = Fn10935(m, l3, V, b+96, K, b+80, l2, t, bh+21698, K)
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
	bd = Fn10935(m, l3, V, b+96, H, b+80, l2, t, bc+21698, H)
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
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[157])))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		i = R
		goto n
	}
	an = am
	ao = al + 1054072
	ap = R
L:
	*(*int32)(unsafe.Add(a, uint32(ap))) = an + 1
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	i = bq
n:
	aq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[158])))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[159])))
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
	bx = m.Env.PyErr_Format(m, bw, bu+71259, b)
	a = m.M
	c = as
	d = at
a:
	aW = m.G1
	Fn10869(m, aW+21626, d, aW+2645)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[160])))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= ak {
		i = Q
		goto n
	}
	an = ak
	ao = aj + 1053372
	ap = Q
	goto L
J:
	ai = m.G1
	Fn10869(m, ai+21626, 257, ai+2645)
	a = m.M
	h = 0
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	au = b + 100
	av = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[161])))
	S = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[162])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[163])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[164])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[164])))
	e = bK
U:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
V:
	aD = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[166])))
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
	o = Fn10949(m, b+96, 4, bN+bO+30, aF<<(uint(aG)%32)>>(uint(aH)%32)+int32(uint32(aF)>>(uint(aI)%32))&aJ|(aE<<(uint(aG)%32)>>(uint(aH)%32)+int32(uint32(aE)>>(uint(aI)%32))&aJ))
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
	p = Fn10866(m, bQ, b+92, -2147483647, aN)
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
	Fn10950(m, p, 0)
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
