//go:build !arm64 && !amd64

package p116

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p115"
	"unsafe"
)

func Fn490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a1, b, X, s, Y, C, Z, D, aa, E, ab, F, a2, a3, G int32
	var ac, H, ad, I, ae, t, a4, a5, a6, J, a7, a8, af, ag, K, L int32
	var a9, N, O, g, h, ba, bb, bc, bd, ah, ai, be, bf, bg, bh, P int32
	var bi, j, aj, ak, bj, bk, bl, al, d, bm, bn, Q, R, am, an, ao int32
	var ap, k, i, aq, ar, as, c, at, au, av, aw, ax, bo, S, bp, l int32
	var ay, az, aA, bq, br, bs, T, bt, n, U, aB, aC, aD, bu, V, aE int32
	var bv, bw, f, u, aF, aG, aH, aI, aJ, o, p, aK, aL, aM, aN, e int32
	var v, aO, aP, w, aQ, aR, x, aS, aT, q, y, bx, by, bz, z, aU int32
	var aV, A, aW, aX, B, aY, aZ, a0, r int32
	var bA, bB int64
	_, _ = a6, bz
	W = 0
	a1 = m.G0
	b = a1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	if l3 == W {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto o
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 47164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29060
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+106803, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a0 = m.G1
	Fn277(m, a0+47160, 710, a0+2009)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 47164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+106803, b+32)
	a = m.M
	goto b
D:
	q = h + 2
	goto a
E:
	q = h + 3
	goto a
F:
	q = l2 + L
	goto a
e:
	ai = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, P, bi)
	a = m.M
	if j == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		d = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	d = j
r:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G32
	if bm == bn {
		goto H
	}
	k = d
	i = 0
	aq = b + 80 | 4
	ar = -2147483645
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	as = 0
	c = Fn261(m, k, aq, ar, as)
	a = m.M
	if i == as {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if c == 0 {
		goto j
	}
	ax = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4])))
	bp = *(*int32)(unsafe.Add(a, uint32(S)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bo, S, bp)
	a = m.M
	if l == 0 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if ay < 1073741824 {
		goto K
	}
	if c != l {
		goto k
	}
t:
	bu = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5])))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		f = V
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[5])))
	f = bw
u:
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		goto L
	}
	aH = f
	aI = 720
M:
	aJ = m.G1
	Fn277(m, aJ+47160, aI, aJ+2009)
	a = m.M
	o = 0
	p = aH
N:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if p == 0 {
		e = o
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		e = o
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		e = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		r = e
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		r = e
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		r = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = e
	goto d
w:
	af = 3
	ag = l2 & af
	if ag == af {
		O = l2
		goto O
	}
	K = b + 64 + l2<<2
	L = 0
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		goto F
	}
	N = L + 1
	if ag^N != 3 {
		K = K + 4
		L = N
		goto P
	}
	O = l2 + N
O:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 64 + O<<2
	h = O
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if ba == 0 {
		q = h
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bb != 0 {
		goto R
	}
	q = h + 1
	goto a
A:
	J = 0
	a7 = m.G1
	a8 = Fn411(m, l3, Y, b+80, J, b+64, l2, s, a7+47164, J)
	a = m.M
	if a8 < J {
		goto b
	}
	goto w
o:
	if l2 != 3 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = 0
	a2 = m.G1
	a3 = Fn411(m, l3, Y, b+80, F, b+64, l2, s, a2+47164, F)
	a = m.M
	if a3 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto w
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto p
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto q
R:
	bc = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bc == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bd == 0 {
		goto E
	}
	ah = h + 4
	if ah != 3 {
		g = g + 16
		h = ah
		goto Q
	}
	goto e
n:
	aH = 0
	aI = 719
	goto M
j:
	aD = m.G1
	Fn277(m, aD+47160, 718, aD+2009)
	a = m.M
	e = 0
	goto f
G:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto Y
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ak, bk)
	a = m.M
	if bl == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	al = Fn278(m, P)
	a = m.M
	if al == 0 {
		goto j
	}
	d = al
	goto r
H:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
aa:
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
	k = Q
	i = R
	aq = b + 80
	ar = 4
	goto I
k:
	aC = m.Env.PyObject_Repr(m, c)
	a = m.M
	if aC == 0 {
		goto n
	}
	f = aC
	goto u
y:
	if 1073741823 < U {
		goto z
	}
	aB = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	if c == n {
		goto t
	}
	goto k
J:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	bq = m.G20
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, aA, br)
	a = m.M
	if bs == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	T = Fn278(m, S)
	a = m.M
	if T == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	n = T
	U = bt
	goto y
K:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	n = l
	U = az
	goto y
z:
	if c == n {
		goto t
	}
	goto k
L:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = f
	o = u
	p = f
	goto N
}
func Fn492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a0, b, a1, D, E, P, F, a2, a3, j, v, a4, a5, a6, w int32
	var Q, l, R, S, T, U, V, f, a7, a8, W, X, x, a9, ba, bb int32
	var Y, Z, aa, ab, bc, bd, be, bf, G, bg, bh, bi, bj, bk, ac, ad int32
	var H, c, d, bl, bm, ae, af, ag, ah, bn, bo, bp, bq, I, g, br int32
	var bs, bt, bu, ai, aj, ak, al, bv, bw, bx, am, J, an, ao, ap, aq int32
	var by, bz, bA, bB, ar, n, as, bC, bD, bE, o, bF, K, y, at, h int32
	var au, av, aw, ax, ay, e, az, aA, bG, bH, aB, aC, aD, aE, bI, bJ int32
	var bK, bL, L, bM, bN, bO, bP, bQ, k, z, aF, aG, aH, aI, aJ, aK int32
	var A, aL, aM, aN, aO, p, q, r, aP, aQ, aR, s, B, t, aS, aT int32
	var aU, aV, i, C, aW, aX, u int32
	var bR, bS, bT, aY, aZ, N int64
	_, _, _, _ = a6, bb, bk, bQ
	O = 0
	a0 = m.G0
	b = a0 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	a1 = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	if l3 == O {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 9196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 107423
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, x+106803, b+32)
	a = m.M
a:
	ad = m.G1
	Fn277(m, ad+9192, 736, ad+2009)
	a = m.M
	u = 0
d:
	m.G0 = b + 112
	return u
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		u = i
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		u = i
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		u = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = i
	goto d
m:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if s == 0 {
		i = t
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		i = t
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		i = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto b
o:
	s = aQ
	B = aR
	t = 0
	goto m
c:
	aP = m.G1
	Fn277(m, aP+9192, r, aP+2009)
	a = m.M
	aQ = p
	aR = q
	goto o
f:
	c = H
	d = f
g:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G27
	if bl != bm {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae&1 == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		g = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
	g = d
p:
	br = m.G26
	if g == br {
		goto q
	}
	bs = m.G14
	if g == bs {
		goto q
	}
	bt = m.G5
	if g != bt {
		goto H
	}
q:
	bu = m.G26
	aj = base.B2i32(g == bu)
I:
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
	if aj == 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G27
	bx = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7])))
	if bv != bw {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&1 == 0 {
		goto K
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto L
	}
	h = c
i:
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+112))
	if av == 0 {
		goto M
	}
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aw != 0 {
		e = aw
		goto N
	}
	ax = 0
	ay = Fn493(m, ax)
	a = m.M
	if ay == ax {
		goto s
	}
	e = ay
N:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G27
	if bG != bH {
		goto O
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB&1 == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		k = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
	k = e
u:
	z = Fn494(m, h, k, 1)
	a = m.M
	if z != 0 {
		goto Q
	}
	aJ = h
	aK = e
	A = k
	aL = 742
R:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aO = m.G1
	Fn277(m, aO+9192, aL, aO+2009)
	a = m.M
	aQ = aJ
	aR = aK
	goto o
w:
	ac = m.G1
	Fn277(m, ac+9192, 737, ac+2009)
	a = m.M
	i = 0
	goto b
S:
	bg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, bh+38511, b)
	a = m.M
	goto w
x:
	if G != 0 {
		H = G
		goto f
	}
	p = 0
	q = f
	r = 738
	goto c
T:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[8])))
	bf = m.Env.PyNumber_And(m, f, be)
	a = m.M
	G = bf
	goto x
U:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W&2 == 0 {
		ab = aa
		goto V
	}
	ab = 1073741824 - aa
V:
	bc = m.Env.PyLong_FromLong(m, ab&63)
	a = m.M
	G = bc
	goto x
W:
	if j == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+112))
	if S == 0 {
		goto S
	}
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if T != 0 {
		f = T
		goto X
	}
	U = 0
	V = Fn493(m, U)
	a = m.M
	if V == U {
		goto w
	}
	f = V
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = m.G27
	if a7 != a8 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W&1 == 0 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		H = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
	H = f
	goto f
k:
	if l2 != 1 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	l = w
	goto j
l:
	F = 0
	a2 = m.G1
	a3 = Fn411(m, l3, l1+l2<<2, b+96, F, b+108, l2, D, a2+9196, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a3 < F {
		goto W
	}
	if l2 != 0 {
		l = j
		goto j
	}
	if j != 0 {
		l = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v + 9196
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v + 107423
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, v+106803, b+64)
	a = m.M
	goto a
D:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto l
aa:
	p = h
	q = d
	r = 741
	goto c
y:
	if I != 0 {
		g = I
		goto p
	}
	p = c
	q = d
	r = 739
	goto c
F:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[9])))
	bq = m.Env.PyNumber_And(m, d, bp)
	a = m.M
	I = bq
	goto y
G:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae&2 == 0 {
		ah = ag
		goto ab
	}
	ah = 1073741824 - ag
ab:
	bn = m.Env.PyLong_FromLong(m, ah&64)
	a = m.M
	I = bn
	goto y
H:
	ai = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ai {
		aj = ai
		goto I
	}
	aJ = c
	aK = d
	A = g
	aL = 739
	goto R
z:
	if 1073741823 < K {
		h = y
		goto i
	}
	at = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		h = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = y
	goto i
e:
	if o != 0 {
		goto ac
	}
	p = c
	q = d
	r = 740
	goto c
ad:
	bE = m.Env.PyLong_FromLong(m, n<<6)
	a = m.M
	o = bE
	goto e
h:
	bD = m.Env.PyNumber_InPlaceLshift(m, c, am)
	a = m.M
	o = bD
	goto e
A:
	if 288230376151711743 < uint64(N+144115188075855872) {
		goto h
	}
	bC = m.Env.PyLong_FromLongLong(m, N<<6)
	a = m.M
	o = bC
	goto e
ae:
	if uint32(n) < 33554432 {
		goto ad
	}
	N = base.I64_extend_i32_u(n)
	goto A
J:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
af:
	s = c
	B = d
	t = c
	goto m
K:
	ap = J & 2
	aq = int32(uint32(J) >> 3)
	if aq == 1 {
		goto ag
	}
	if aq != 2 {
		goto ah
	}
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aY = bS<<30 | bT
	if ap != 0 {
		goto ai
	}
	aZ = aY
aj:
	N = aZ
	goto A
L:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	K = ao
	y = c
	goto z
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap != 0 {
		goto ak
	}
	n = ar
al:
	if 0 <= n {
		goto ae
	}
	goto h
ah:
	by = m.G27
	bz = *(*int32)(unsafe.Add(a, uint32(by)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+44))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	o = bB
	goto e
ai:
	aZ = 0 - aY
	goto aj
ak:
	n = 0 - ar
	goto al
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	K = bF
	y = o
	goto z
s:
	goto aa
M:
	bM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = m.G1
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+38511, b+16)
	a = m.M
	goto s
B:
	if L != 0 {
		k = L
		goto u
	}
	p = h
	q = e
	r = 742
	goto c
O:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[8])))
	bL = m.Env.PyNumber_And(m, e, bK)
	a = m.M
	L = bL
	goto B
P:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aB&2 == 0 {
		aE = aD
		goto am
	}
	aE = 1073741824 - aD
am:
	bI = m.Env.PyLong_FromLong(m, aE&63)
	a = m.M
	L = bI
	goto B
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		c = z
		d = e
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		c = z
		d = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = z
	d = e
	goto g
}
func Fn965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a1, c, a2, I, J, V, K, a3, a4, r, B, a5, a6, a7, C int32
	var W, s, X, d, Y, D, a8, a9, ba, Z, aa, ab, bb, bc, ac, ad int32
	var E, bd, ae, af, ag, e, L, h, f, be, bf, ah, bg, N, ai, O int32
	var aj, ak, P, Q, al, am, bh, bi, bj, an, ao, bk, bl, ap, t, b int32
	var aq, ar, bm, as, bn, at, bo, bp, g, R, au, bq, w, br, bs, S int32
	var bt, bu, bv, o, bw, bx, by, bz, bA, T, av, aw, bB, x, ax, ay int32
	var bC, bD, az, aA, bE, aB, bF, aC, bG, bH, i, aD, aE, F, aF, bI int32
	var bJ, aG, aH, j, aI, G, aJ, bK, bL, aK, aL, aM, aN, aO, k, p int32
	var l, n, aP, aQ, aR, aS, u, v, aT, y, z, aU, aV, aW, aX, q int32
	var H, aY, aZ, a0, A int32
	var bM int64
	_, _ = a7, ba
	U = 0
	a1 = m.G0
	c = a1 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = U
	a2 = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bM
	if l3 == U {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 60905
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 107423
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, D+106803, c)
	a = m.M
a:
	a0 = m.G1
	Fn780(m, a0+60865, 256, a0+2244)
	a = m.M
	A = 0
f:
	m.G0 = c + 80
	return A
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if H == 0 {
		A = q
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		A = q
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		A = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	A = q
	goto f
C:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bb = m.G11
	if ab == bb {
		goto D
	}
	bc = m.G13
	if ab != bc {
		goto E
	}
D:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		ad = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	ad = 0
F:
	ag = 0
	e = s
	L = ad
G:
	h = ag
	f = 0
d:
	if L != 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = m.G11
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be != bf {
		goto I
	}
	if ah <= h {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bg+h<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if ai < 1073741824 {
		ak = ai
		P = N
		goto n
	}
	Q = N
o:
	t = h + 1
	b = Q
J:
	if f == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	bm = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[11])))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if at == 0 {
		goto K
	}
	bo = m.T0[at].(func(*base.Module, int32, int32) int32)(m, b, as)
	a = m.M
	g = bo
L:
	R = 0
	au = 260
	if g != 0 {
		goto M
	}
	k = b
	p = e
	l = au
	n = R
b:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if n == 0 {
		u = k
		v = l
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		u = k
		v = l
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		u = k
		v = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = k
	v = l
e:
	aT = m.G1
	Fn780(m, aT+60865, v, aT+2244)
	a = m.M
	y = 0
	z = u
N:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if z == 0 {
		q = y
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		q = y
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		q = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = y
	goto c
O:
	if r == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
k:
	X = 0
	d = m.Env.PyList_New(m, X)
	a = m.M
	if d != 0 {
		goto C
	}
	Y = m.G1
	Fn780(m, Y+60865, 258, Y+2244)
	a = m.M
	q = X
	goto c
l:
	if l2 != 1 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	s = C
	goto k
m:
	K = 0
	a3 = m.G1
	a4 = Fn927(m, l3, l1+l2<<2, c+64, K, c+76, l2, I, a3+60905, K)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a4 < K {
		goto O
	}
	if l2 != 0 {
		s = r
		goto k
	}
	if r != 0 {
		s = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B + 60905
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B + 107423
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, B+106803, c+32)
	a = m.M
	goto a
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = J
	goto m
E:
	E = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if E == 0 {
		u = 0
		v = 259
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	if ae != 0 {
		ag = -1
		e = E
		L = ae
		goto G
	}
	af = 0
	k = af
	p = E
	l = 259
	n = af
	goto b
R:
	k = b
	p = e
	l = au
	n = g
	goto b
g:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[12])))
	ap = m.Env.PyUnicode_Join(m, bl, d)
	a = m.M
	if ap != 0 {
		y = ap
		z = f
		goto N
	}
	u = f
	v = 264
	goto e
H:
	al = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if al != 0 {
		t = h
		b = al
		goto J
	}
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto g
	}
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = Fn804(m, am, bi)
	a = m.M
	if bj != 0 {
		goto S
	}
	k = f
	p = e
	l = 259
	n = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
	Q = P
	goto o
I:
	if ah <= h {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		Q = O
		goto o
	}
	ak = aj
	P = O
	goto n
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
K:
	bp = m.Env.PyObject_GetAttr(m, b, as)
	a = m.M
	g = bp
	goto L
M:
	bq = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[13])))
	br = m.G5
	if w != br {
		goto T
	}
	bs = m.G5
	if g != bs {
		goto h
	}
	x = 1
i:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if x == 0 {
		goto U
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G33
	if bC != bD {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		j = b
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 1
	j = b
t:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI <= G {
		goto u
	}
	if G <= aI>>1 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G + 1
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bK+G<<2))) = j
X:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		h = t
		f = b
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		h = t
		f = b
		goto d
	}
	aO = j
Y:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = t
	f = b
	goto d
v:
	goto R
Z:
	bB = m.Env.PyUnicode_Equal(m, g, w)
	a = m.M
	x = base.B2i32(bB != 0)
	goto i
h:
	o = m.Env.PyObject_RichCompare(m, g, w, int32(2))
	a = m.M
	if o == 0 {
		goto v
	}
	bw = m.G26
	if o == bw {
		goto w
	}
	bx = m.G14
	if o == bx {
		goto w
	}
	by = m.G5
	if o != by {
		goto aa
	}
w:
	bz = m.G26
	T = base.B2i32(o == bz)
ab:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if T < 0 {
		goto v
	}
	x = T
	goto i
T:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G25
	if S == bt {
		goto h
	}
	bu = m.G27
	if S != bu {
		goto ac
	}
	if g != w {
		goto h
	}
	x = 1
	goto i
ac:
	bv = m.G33
	if S != bv {
		goto h
	}
	if g != w {
		goto Z
	}
	x = 1
	goto i
aa:
	bA = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	T = bA
	goto ab
y:
	k = b
	p = e
	l = aL
	n = aK
	goto b
U:
	bE = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[14])))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aC == 0 {
		goto ad
	}
	bG = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, b, aB)
	a = m.M
	i = bG
ae:
	aD = 263
	if i != 0 {
		goto af
	}
	k = b
	p = e
	l = aD
	n = R
	goto b
V:
	aA = m.Env.PyObject_Str(m, b)
	a = m.M
	if aA != 0 {
		j = aA
		goto t
	}
	k = b
	p = e
	l = 261
	n = R
	goto b
ad:
	bH = m.Env.PyObject_GetAttr(m, b, aB)
	a = m.M
	i = bH
	goto ae
af:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE <= F {
		goto z
	}
	if F <= aE>>1 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F + 1
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bI+F<<2))) = i
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		h = t
		f = b
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		h = t
		f = b
		goto d
	}
	aO = i
	goto Y
z:
	bJ = m.Env.PyList_Append(m, d, i)
	a = m.M
	if bJ == -1 {
		aK = i
		aL = aD
		goto y
	}
	goto ah
u:
	bL = m.Env.PyList_Append(m, d, j)
	a = m.M
	if bL != -1 {
		goto X
	}
	aK = j
	aL = 261
	goto y
}
func Fn971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a9, b, ba, L, N, ac, O, bb, bc, n, y, bd, be, bf, z int32
	var ad, c, s, A, bg, bh, bi, ae, af, bj, P, ag, bk, bl, ah, bm int32
	var B, o, g, ai, bn, bo, aj, ak, al, C, bp, am, Q, d, D, j int32
	var e, bq, br, an, bs, R, ao, S, ap, T, aq, U, ar, as, bt, bu int32
	var bv, at, au, av, aw, ax, E, V, bw, W, ay, bx, by, az, bz, p int32
	var X, u, aA, aB, F, Y, bA, bB, bC, aC, aD, bD, bE, k, aE, aF int32
	var aG, aH, aI, bF, bG, G, H, aJ, aK, aL, Z, t, aM, aN, aO, bH int32
	var bI, q, aP, aQ, bJ, aa, bK, bL, aR, aS, v, w, aT, aU, f, h int32
	var i, aV, aW, aX, aY, aZ, a0, I, J, a1, a2, a3, a4, l, a5, r int32
	var K, a6, a7, a8, x int32
	var bM int64
	_, _ = bf, bi
	ab = 0
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ba = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == ab {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 89969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 107423
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+106803, b)
	a = m.M
c:
	a8 = m.G1
	Fn780(m, a8+89233, 289, a8+2244)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		x = r
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		x = r
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		x = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = r
	goto d
a:
	a5 = m.G1
	Fn780(m, a5+89233, l, a5+2244)
	a = m.M
	r = 0
	goto e
C:
	bj = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[15])))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		ah = P
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[15])))
	ah = bl
D:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ah
	B = 0
	o = 292
	g = m.Env.PyList_New(m, B)
	a = m.M
	if g != 0 {
		goto E
	}
	f = 0
	h = B
	i = o
b:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if g == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if f == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if h == 0 {
		l = i
		goto a
	}
	I = h
	J = i
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		l = J
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		l = J
		goto a
	}
	a3 = I
	a4 = J
G:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	l = a4
	goto a
H:
	if n == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
i:
	s = m.Env.PyList_New(m, int32(1))
	a = m.M
	if s != 0 {
		goto C
	}
	l = 291
	goto a
l:
	if l2 != 1 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto i
m:
	O = 0
	bb = m.G1
	bc = Fn927(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bb+89969, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc < O {
		goto H
	}
	if l2 != 0 {
		c = n
		goto i
	}
	if n != 0 {
		c = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 89969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107423
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, y+106803, b+32)
	a = m.M
	goto c
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto m
E:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G11
	if ai == bn {
		goto K
	}
	bo = m.G13
	if ai != bo {
		goto L
	}
K:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		Q = aj
		d = c
		D = aj
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	al = 0
	Q = al
	d = c
	D = al
o:
	j = Q
	e = 0
p:
	if D != 0 {
		goto M
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G11
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq != br {
		goto N
	}
	if an <= j {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(bs+j<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if ao < 1073741824 {
		T = R
		aq = ao
		goto q
	}
	U = R
r:
	Z = j + 1
	t = U
O:
	if e == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if q != 0 {
		goto Q
	}
	v = t
	w = 0
t:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		f = d
		h = w
		i = o
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		f = d
		h = w
		i = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = d
	h = w
	i = o
	goto b
L:
	C = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if C == 0 {
		f = 0
		h = B
		i = o
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	if am == 0 {
		f = C
		h = B
		i = o
		goto b
	}
	Q = -1
	d = C
	D = am
	goto o
u:
	v = t
	w = q
	goto t
R:
	bw = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[17])))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		az = W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[17])))
	az = by
S:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(bz))) = az
	p = m.Env.PyList_New(m, int32(3))
	a = m.M
	if p != 0 {
		goto T
	}
	f = E
	h = ax
	i = 290
	goto b
U:
	V = 0
	if e == V {
		f = d
		h = V
		i = o
		goto b
	}
	v = e
	w = V
	goto t
f:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = 0
	E = m.Env.PyList_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto R
	}
	f = 0
	h = ax
	i = 293
	goto b
M:
	ar = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ar != 0 {
		Z = j
		t = ar
		goto O
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto f
	}
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = Fn804(m, as, bu)
	a = m.M
	if bv == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
	U = T
	goto r
N:
	if an <= j {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+16+j<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		U = S
		goto r
	}
	T = S
	aq = ap
	goto q
T:
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(X))) = s
	u = m.Env.PyList_New(m, int32(0))
	a = m.M
	if u == 0 {
		I = p
		J = 294
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = b + 68
	aB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[18])))
	Y = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[19])))
	if Y != bA {
		goto V
	}
	aC = 24
W:
	aD = *(*int32)(unsafe.Add(a, uint32(F+aC)))
	if aD == 0 {
		goto w
	}
	bD = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, aA, -2147483646, 0)
	a = m.M
	k = bD
X:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aI = 290
	if k == 0 {
		l = aI
		goto a
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[12])))
	G = m.Env.PyUnicode_Join(m, bG, k)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == 0 {
		goto Y
	}
	if 1073741823 < H {
		r = G
		goto e
	}
	aJ = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		r = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = G
	goto e
w:
	bE = m.Env.PyObject_VectorcallDict(m, F, aA, int32(-2147483646), int32(0))
	a = m.M
	k = bE
	goto X
V:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+85)))
	if bB&8 == 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	aC = bC
	goto W
Y:
	if 1073741823 < H {
		l = aI
		goto a
	}
	aK = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	aL = 290
	if aK != 0 {
		l = aL
		goto a
	}
	a3 = k
	a4 = aL
	goto G
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(bJ <= aa) {
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa + 1
		bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(bK+aa<<2))) = q
		j = Z
		e = t
		goto p
	}
	bL = m.Env.PyList_Append(m, g, q)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if bL == 0 {
		j = Z
		e = t
		goto p
	}
	goto u
	goto u
}
func Fn2407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, a6, b, d, K, L, i, N, O, a7, E, F, P, Q, R, a8 int32
	var a9, j, S, T, U, V, W, X, Y, Z, aa, ab, u, ac, v, ba int32
	var bb, bc, g, bd, ad, be, bf, bg, w, e, bh, bi, ae, af, ag, G int32
	var x, H, ah, k, bj, ai, bk, aj, bl, bm, ak, al, am, an, bn, ao int32
	var bo, ap, bp, bq, br, bs, aq, p, bt, bu, bv, ar, as, at, y, I int32
	var bw, bx, by, au, av, bz, bA, l, aw, ax, bB, ay, bC, az, bD, bE int32
	var c, aA, aB, h, bF, aC, J, bG, bH, aD, bI, bJ, bK, bL, aE, z int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, n, q, r, aP, aQ, A int32
	var B, aR, aS, f, aT, t, C, aU, aV, aW, aX, aY, aZ, a0, D, bM int32
	var bN, bO, a1, a2, a3, a4, a5, s int32
	var bP int64
	_, _ = bc, bO
	o = 0
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == o {
		s = o
		goto c
	}
	K = 1
	if K < l2 {
		goto y
	}
	L = K
z:
	i = m.Env.PyTuple_FromArray(m, l1+4, L+-1)
	a = m.M
	if i != 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		s = o
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O == 0 {
		a0 = o
		goto h
	}
	s = o
c:
	m.G0 = b + 80
	return s
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	a5 = m.G1
	Fn2266(m, a5+11471, 363, a5+777)
	a = m.M
	s = o
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 107423
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, D+106803, b+32)
	a = m.M
	goto b
h:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = a0
	goto c
A:
	a7 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto l
	}
	if l2 == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
B:
	Q = 1
	if l2 < Q {
		goto D
	}
	R = Q
E:
	a8 = m.G1
	a9 = Fn2356(m, l3, l1+l2<<2, b+64, d, b+60, R, E, a8+11825, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 < 0 {
		goto F
	}
	if 0 < l2 {
		g = j
		goto e
	}
	S = (1 - l2) & 7
	if S == 0 {
		X = l2
		goto G
	}
	T = l2
	U = S
H:
	if j == 0 {
		goto k
	}
	V = T + 1
	W = U + -1
	if W != 0 {
		T = V
		U = W
		goto H
	}
	X = V
G:
	if uint32(l2+6) < 7 {
		g = j
		goto e
	}
	Y = X + -1
I:
	if j == 0 {
		goto k
	}
	Z = Y + 8
	if Z != 0 {
		Y = Z
		goto I
	}
	g = j
e:
	bd = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[21])))
	be = m.Env.PyDict_Pop(m, d, ad, b+64)
	a = m.M
	if be != 0 {
		goto J
	}
	bf = m.G21
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetObject(m, bg, ad)
	a = m.M
	f = 364
a:
	aT = m.G1
	Fn2266(m, aT+11471, f, aT+777)
	a = m.M
	t = 0
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		s = t
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		s = t
		goto c
	}
	a0 = t
	goto h
y:
	L = l2
	goto z
l:
	if l2 < 1 {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	g = u
	goto e
D:
	R = l2
	goto E
F:
	if j == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107423
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, v+106803, b)
	a = m.M
	goto b
J:
	w = 364
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e == 0 {
		f = w
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G13
	if bh != bi {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae <= 1073741823 {
		goto N
	}
	k = e
g:
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[22])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aj == 0 {
		goto O
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, g, ai, k)
	a = m.M
	ak = bl
P:
	al = 0
	if al <= ak {
		goto Q
	}
	n = k
	q = al
	r = 364
d:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if q == 0 {
		f = r
		goto a
	}
	A = q
	B = r
R:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		f = B
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		f = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f = B
	goto a
S:
	if 1073741823 < G {
		f = w
		goto a
	}
	aO = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		f = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = w
	goto a
p:
	if 1073741823 < H {
		k = x
		goto g
	}
	ah = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		k = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = x
	goto g
M:
	ag = m.Env.PySequence_Tuple(m, e)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		goto S
	}
	x = ag
	H = G
	goto p
N:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	x = e
	H = af
	goto p
O:
	bm = m.Env.PyObject_SetAttr(m, g, ai, k)
	a = m.M
	ak = bm
	goto P
Q:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[23])))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if ap == 0 {
		goto T
	}
	bp = m.G5
	bq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, g, ao, bp)
	a = m.M
	aq = bq
U:
	if 0 <= aq {
		goto V
	}
	f = 365
	goto a
T:
	br = m.G5
	bs = m.Env.PyObject_SetAttr(m, g, ao, br)
	a = m.M
	aq = bs
	goto U
V:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		bt = m.G1
		bu = m.G6
		bv = *(*int32)(unsafe.Add(a, uint32(bu)))
		m.Env.PyErr_SetString(m, bv, bt+53166)
		a = m.M
		f = 366
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	as = b + 68
	at = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[24])))
	I = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[25])))
	if I != bw {
		goto X
	}
	au = 24
Y:
	av = *(*int32)(unsafe.Add(a, uint32(y+au)))
	if av == 0 {
		goto r
	}
	bz = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, as, -2147483646, 0)
	a = m.M
	l = bz
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if l != 0 {
		goto aa
	}
	f = 366
	goto a
r:
	bA = m.Env.PyObject_VectorcallDict(m, y, as, int32(-2147483646), int32(0))
	a = m.M
	l = bA
	goto Z
X:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bx&8 == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)+28))
	au = by
	goto Y
aa:
	bB = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[26])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if az == 0 {
		goto ab
	}
	bD = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l, ay)
	a = m.M
	c = bD
ac:
	if c != 0 {
		goto ad
	}
	n = l
	q = 0
	r = 366
	goto d
ab:
	bE = m.Env.PyObject_GetAttr(m, l, ay)
	a = m.M
	c = bE
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	h = m.Env.PyDict_Copy(m, d)
	a = m.M
	if h == 0 {
		A = c
		B = 366
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if aC == 0 {
		goto ae
	}
	J = 366
	bG = m.G1
	bH = m.Env.Py_EnterRecursiveCall(m, bG+14034)
	a = m.M
	if bH != 0 {
		n = h
		q = c
		r = J
		goto d
	}
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, i, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		z = aD
		goto u
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		n = h
		q = c
		r = J
		goto d
	}
	bJ = m.G1
	bK = m.G24
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+53319)
	a = m.M
	n = h
	q = c
	r = J
	goto d
u:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		t = aL
		goto m
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	t = aN
	goto m
ae:
	aE = m.Env.PyObject_Call(m, c, i, h)
	a = m.M
	if aE != 0 {
		z = aE
		goto u
	}
	n = h
	q = c
	r = 366
	goto d
}
func Fn2808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, bd, b, e, S, T, o, U, V, W, be, J, K, X, Y, Z int32
	var bf, bg, aa, bh, ab, bi, ac, B, ad, L, N, ae, bj, af, ag, O int32
	var u, v, bk, bl, bm, bn, ah, P, ai, bo, aj, bp, ak, q, w, al int32
	var bq, br, am, bs, an, bt, C, bu, bv, bw, bx, h, by, ao, Q, bz int32
	var ap, bA, aq, bB, bC, x, bD, ar, as, bE, at, bF, au, bG, c, bH int32
	var av, bI, aw, bJ, bK, d, p, R, r, ax, f, ay, az, g, bL, aA int32
	var bM, bN, aB, bO, bP, bQ, bR, aC, D, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, i, j, k, l, n, aS, y, z int32
	var aT, aU, E, aV, aW, F, aX, aY, aZ, a0, a1, a2, a3, A, G, bS int32
	var bT, bU, H, a4, a5, I, a6, a7, a8, a9, ba, bb, bc, s int32
	var bV int64
	_, _ = bw, bU
	t = 0
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == t {
		s = t
		goto b
	}
	S = 1
	if S < l2 {
		goto A
	}
	T = S
B:
	o = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if o != 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		s = t
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		a3 = t
		goto l
	}
	s = t
b:
	m.G0 = b + 80
	return s
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bc = m.G1
	Fn2591(m, bc+9758, 1142, bc+2886)
	a = m.M
	s = t
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 9868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 107423
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, G+106803, b+32)
	a = m.M
	goto h
D:
	A = v + 2
	goto d
E:
	A = v + 3
	goto d
l:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = a3
	goto b
C:
	W = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bV = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto h
	}
	if J == 0 {
		goto o
	}
	if l2 == 0 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
F:
	Y = 1
	if l2 < Y {
		goto H
	}
	Z = Y
I:
	bf = m.G1
	bg = Fn2694(m, l3, l1+l2<<2, b+56, e, b+72, Z, J, bf+9868, 1)
	a = m.M
	if bg < 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa != 0 {
		B = aa
		goto J
	}
	bh = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ab {
		goto K
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ab + 1
K:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	B = ac
J:
	if 0 < l2 {
		q = B
		goto e
	}
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 72 + l2<<2
	ae = ad
M:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if bj == 0 {
		A = L
		goto d
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		L = af
		N = N + 4
		ae = ag
		goto M
	}
	O = af
L:
	if uint32(l2+2) < 3 {
		q = B
		goto e
	}
	u = b + 72 + O<<2
	v = O
N:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if bk == 0 {
		A = v
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bl != 0 {
		goto O
	}
	A = v + 1
	goto d
A:
	T = l2
	goto B
i:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		s = z
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		s = z
		goto b
	}
	a3 = z
	goto l
a:
	Fn2567(m, j)
	a = m.M
	Fn2567(m, k)
	a = m.M
	Fn2567(m, n)
	a = m.M
	aS = m.G1
	Fn2591(m, aS+9758, l, aS+2886)
	a = m.M
	y = i
	z = 0
	goto i
r:
	aR = 0
	i = aO
	j = aR
	k = aP
	l = aQ
	n = aR
	goto a
f:
	bH = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[29])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aw == 0 {
		goto P
	}
	bJ = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	d = bJ
Q:
	p = 1145
	if d != 0 {
		goto R
	}
	R = 0
	i = c
	j = R
	k = R
	l = p
	n = R
	goto a
s:
	by = m.G5
	ao = 1144
	Q = 0
	if h == Q {
		aO = by
		aP = Q
		aQ = ao
		goto r
	}
	bz = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[30])))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aq == 0 {
		goto S
	}
	bB = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	x = bB
T:
	bD = m.G5
	if x != 0 {
		goto U
	}
	i = bD
	j = h
	k = Q
	l = ao
	n = 0
	goto a
V:
	bx = m.Env.PyObject_GetAttr(m, w, am)
	a = m.M
	h = bx
	goto s
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 9868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107423
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+106803, b)
	a = m.M
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
X:
	bq = m.G5
	if q != bq {
		c = q
		goto f
	}
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[31])))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto V
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, w, am)
	a = m.M
	h = bt
	goto s
o:
	if l2 < 1 {
		goto W
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bo = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < aj {
		goto Z
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = aj + 1
Z:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	q = ak
	goto e
H:
	Z = l2
	goto I
O:
	bm = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bm == 0 {
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bn == 0 {
		goto E
	}
	ah = v + 4
	if ah != 1 {
		u = u + 16
		v = ah
		goto N
	}
	q = B
	goto e
S:
	bC = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	x = bC
	goto T
U:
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
	bE = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < at {
		c = x
		goto f
	}
	bF = m.G5
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = au
	if au != 0 {
		c = x
		goto f
	}
	bG = m.G5
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	c = x
	goto f
P:
	bK = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	d = bK
	goto Q
R:
	r = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if r == 0 {
		aO = c
		aP = d
		aQ = p
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = w
	f = m.Env.PyNumber_Add(m, r, o)
	a = m.M
	if f == 0 {
		i = c
		j = r
		k = d
		l = p
		n = 0
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	g = m.Env.PyDict_Copy(m, e)
	a = m.M
	if g == 0 {
		i = c
		j = 0
		k = d
		l = p
		n = f
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	if aA == 0 {
		goto ab
	}
	bM = m.G1
	bN = m.Env.Py_EnterRecursiveCall(m, bM+14034)
	a = m.M
	if bN != 0 {
		i = c
		j = g
		k = d
		l = p
		n = f
		goto a
	}
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		D = aB
		goto v
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO != 0 {
		i = c
		j = g
		k = d
		l = p
		n = f
		goto a
	}
	bP = m.G1
	bQ = m.G24
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+53319)
	a = m.M
	i = c
	j = g
	k = d
	l = p
	n = f
	goto a
v:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		y = c
		z = aL
		goto i
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	y = c
	z = aN
	goto i
ab:
	aC = m.Env.PyObject_Call(m, d, f, g)
	a = m.M
	if aC == 0 {
		i = c
		j = g
		k = d
		l = p
		n = f
		goto a
	}
	D = aC
	goto v
}
func Fn3383(m *base.Module) int32 {
	a := m.M
	var ag, b, B, c, p, ah, ai, aj, ak, al, C, q, am, an, ao, ap int32
	var aq, D, r, ar, as, at, au, av, E, s, aw, ax, ay, az, aA, F int32
	var t, aB, aC, aD, aE, aF, G, l, aG, aH, aI, aJ, aK, aL, H, u int32
	var aM, aN, aO, aP, aQ, I, h, aR, aS, aT, aU, aV, aW, aX, J, v int32
	var aY, aZ, a0, a1, a2, K, w, a3, a4, a5, a6, a7, L, i, a8, a9 int32
	var N, ba, bb, bc, bd, O, x, be, bf, bg, bh, bi, P, d, bj, bk int32
	var bl, bm, Q, bn, bo, bp, bq, R, j, br, bs, bt, bu, bv, bw, bx int32
	var S, k, by, bz, bA, bB, bC, bD, bE, T, e, bF, bG, bH, bI, U int32
	var bJ, bK, bL, bM, V, f, bN, bO, bP, bQ, W, bR, bS, bT, bU, X int32
	var n, bV, bW, bX, bY, bZ, b0, Y, o, b1, b2, b3, b4, b5, b6, Z int32
	var g, b7, b8, b9, ca, cb, cc, cd, ce, aa, ab, ac, z, ad, A, ae int32
	var af, y int32
	ag = m.G0
	b = ag - 112
	m.G0 = b
	B = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		y = B
		goto b
	}
	p = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	C = Fn3397(m, b+76, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37]))) = C
	if C == 0 {
		goto a
	}
	q = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	D = Fn3397(m, b+72, b+80, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[41]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	av = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	E = Fn3397(m, b+68, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
	F = Fn3397(m, b+64, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48]))) = F
	if F == 0 {
		goto a
	}
	t = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	G = Fn3397(m, b+60, b+80, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51]))) = G
	if G == 0 {
		goto a
	}
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	H = Fn3397(m, b+56, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57]))) = H
	if H == 0 {
		goto a
	}
	u = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	I = Fn3397(m, b+52, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	J = Fn3397(m, b+48, b+80, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67]))) = J
	if J == 0 {
		goto a
	}
	v = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	K = Fn3397(m, b+44, b+80, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[72]))) = K
	if K == 0 {
		goto a
	}
	w = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74])))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[75])))
	L = Fn3397(m, b+40, b+80, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76]))) = L
	if L == 0 {
		goto a
	}
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	O = Fn3397(m, b+36, b+80, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = O
	if O == 0 {
		goto a
	}
	x = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	bi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	P = Fn3397(m, b+32, b+80, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bm
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	R = Fn3397(m, b+28, b+80, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = R
	if R == 0 {
		goto a
	}
	j = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	S = Fn3397(m, b+24, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93]))) = S
	if S == 0 {
		goto a
	}
	k = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	T = Fn3397(m, b+20, b+80, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97]))) = T
	if T == 0 {
		goto a
	}
	e = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	V = Fn3397(m, b+16, b+80, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	X = Fn3397(m, b+12, b+80, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	Y = Fn3397(m, b+8, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	Z = Fn3397(m, b+4, b+80, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	aa = Fn3397(m, b, b+80, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120]))) = aa
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		y = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	z = 0
	if ac == z {
		af = z
		goto c
	}
	y = z
b:
	m.G0 = b + 112
	return y
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		y = B
		goto b
	}
	A = -1
	ae = ad + A
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		y = A
		goto b
	}
	af = A
	goto c
}
func Fn3692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a6, b, a7, H, I, X, a8, a9, j, y, ba, bb, bc, z, Y int32
	var J, Z, bd, K, be, u, aa, A, bf, bg, bh, ab, ac, ad, bi, bj int32
	var bk, ae, af, g, bl, ag, bm, ah, bn, bo, d, ai, aj, e, ak, v int32
	var al, bp, bq, br, L, bs, bt, bu, p, bv, bw, bx, am, an, q, by int32
	var bz, bA, N, O, ao, ap, aq, ar, w, as, r, at, bB, bC, au, c int32
	var av, aw, ax, ay, az, aA, P, aB, Q, bD, bE, k, aC, bF, bG, l int32
	var aD, aE, aF, aG, aH, aI, R, S, h, B, aJ, aK, bH, bI, bJ, bK int32
	var aL, aM, aN, T, U, aO, aP, aQ, aR, f, aS, aT, bL, V, C, aU int32
	var aV, aW, s, n, t, aX, aY, D, E, aZ, a0, o, F, a1, a2, a3 int32
	var i, G, a4, a5, x int32
	var bM int64
	_, _ = bc, bh
	W = 0
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	a7 = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == W {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 39184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 107423
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, A+106803, b)
	a = m.M
b:
	af = m.G1
	Fn3552(m, af+39165, 409, af+3459)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = i
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		x = i
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		x = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = i
	goto e
f:
	if o == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	a3 = m.G1
	Fn3552(m, a3+39165, F, a3+3459)
	a = m.M
	i = 0
	goto c
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		o = D
		F = E
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		o = D
		F = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = D
	F = E
	goto f
d:
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if d == 0 {
		o = s
		F = t
		goto f
	}
	D = s
	E = t
	goto m
o:
	s = 0
	n = aV
	t = aW
	goto d
p:
	if 1073741823 < V {
		i = C
		goto c
	}
	aU = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		i = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = C
	goto c
D:
	aT = m.G1
	Fn3552(m, aT+39165, 413, aT+3459)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	V = bL
	C = aK
	goto p
a:
	aS = m.G1
	Fn3552(m, aS+39165, f, aS+3459)
	a = m.M
	i = 0
	goto c
h:
	bl = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[124])))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ah == 0 {
		goto E
	}
	bn = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	d = bn
F:
	if d != 0 {
		goto G
	}
	aV = g
	aW = 410
	goto o
H:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto q
	}
	bi = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ad, bj)
	a = m.M
	if bk != 0 {
		goto I
	}
	f = 410
	goto a
J:
	if j == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	Z = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[122])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[123])))
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bd, K, be)
	a = m.M
	if u == 0 {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		g = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
	g = u
	goto h
k:
	if l2 != 1 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	J = z
	goto i
l:
	a8 = m.G1
	a9 = Fn3650(m, l3, l1+l2<<2, b+64, b+60, l2, H, a8+39184)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 < 0 {
		goto J
	}
	if l2 != 0 {
		J = j
		goto i
	}
	if j != 0 {
		J = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 39184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107423
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+106803, b+32)
	a = m.M
	goto b
B:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto l
q:
	ae = Fn3555(m, K)
	a = m.M
	if ae != 0 {
		g = ae
		goto h
	}
	f = 410
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
E:
	bo = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	d = bo
	goto F
G:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		D = 0
		E = 411
		goto m
	}
	ak = 0
	v = 411
	al = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[125])))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[126])))
	br = m.Env.PyDict_SetItem(m, e, bp, bq)
	a = m.M
	if br < ak {
		s = ak
		n = e
		t = v
		goto d
	}
	L = 0
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[127])))
	bu = m.Env.PyDict_SetItem(m, e, bt, J)
	a = m.M
	if bu < L {
		s = L
		n = e
		t = v
		goto d
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		s = L
		n = e
		t = v
		goto d
	}
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[128])))
	bx = m.Env.PyDict_SetItem(m, e, bw, p)
	a = m.M
	if !(0 <= bx) {
		s = p
		n = e
		t = v
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q == 0 {
		aV = e
		aW = v
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(by))) = e
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G32
	if bz == bA {
		goto M
	}
	w = d
	as = b + 68
	r = 0
	at = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	au = 0
	c = Fn3548(m, w, as, at, au)
	a = m.M
	if r == au {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if c != 0 {
		goto O
	}
	f = 410
	goto a
M:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
P:
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	w = N
	as = b + 64
	r = O
	at = 3
	goto N
O:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		Q = P
		goto R
	}
	aB = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	Q = aB
R:
	bD = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bE = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[130])))
	if k == 0 {
		goto S
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
T:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[131])))
	l = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), k)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	R = 412
	if l == 0 {
		f = R
		goto a
	}
	S = 0
	h = Fn3651(m, l, S, S)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == S {
		goto U
	}
	if 1073741823 < B {
		goto z
	}
	aJ = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aK = 0
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[128])))
	bJ = m.G5
	bK = m.Env.PyObject_SetItem(m, h, bI, bJ)
	a = m.M
	if bK < aK {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if aL <= 1073741823 {
		goto V
	}
	i = h
	goto c
A:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	f = 412
	goto a
S:
	T = 412
	if 1073741823 < Q {
		f = T
		goto a
	}
	U = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		aP = U
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		f = T
		goto a
	}
	aP = aO
W:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		f = T
		goto a
	}
	aR = c
	goto A
U:
	if 1073741823 < B {
		f = R
		goto a
	}
	aN = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN == 0 {
		aR = l
		goto A
	}
	f = R
	goto a
V:
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	V = aM
	C = h
	goto p
}
func Fn4009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, a4, b, d, V, W, f, X, Y, Z, a5, K, L, aa, N, ab int32
	var ac, ad, a6, a7, ae, a8, w, af, x, ag, O, P, ah, a9, ai, aj int32
	var Q, o, p, ba, bb, bc, bd, ak, y, al, R, S, am, be, z, an int32
	var i, ao, T, bf, bg, q, ap, A, bh, bi, bj, aq, bk, bl, c, s int32
	var ar, as, g, at, au, av, e, aw, ax, h, bm, ay, bn, bo, az, bp int32
	var bq, br, bs, aA, B, aB, aC, aD, aE, r, t, u, aF, aG, C, D int32
	var aH, aI, E, aJ, U, j, aK, aL, k, F, aM, aN, G, aO, aP, aQ int32
	var aR, aS, aT, aU, v, H, bt, bu, bv, I, aV, aW, J, aX, aY, aZ int32
	var a0, a1, a2, a3, l int32
	var bw int64
	_, _ = bj, bv
	n = 0
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == n {
		l = n
		goto a
	}
	V = 2
	if V < l2 {
		goto y
	}
	W = V
z:
	f = m.Env.PyTuple_FromArray(m, l1+8, W+-2)
	a = m.M
	if f != 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		l = n
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y == 0 {
		aU = n
		goto n
	}
	l = n
a:
	m.G0 = b + 80
	return l
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a3 = m.G1
	Fn3811(m, a3+46598, 1326, a3+1634)
	a = m.M
	l = n
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 46627
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 107423
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, H+106803, b+32)
	a = m.M
	goto h
B:
	v = o + 2
	goto c
C:
	v = o + 3
	goto c
n:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = aU
	goto a
A:
	Z = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bw = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto h
	}
	if K == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
D:
	ac = 2
	if l2 < ac {
		goto H
	}
	ad = ac
I:
	a6 = m.G1
	a7 = Fn3972(m, l3, l1+l2<<2, b+56, d, b+72, ad, K, a6+46627, 1)
	a = m.M
	if a7 < 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae != 0 {
		x = ae
		goto J
	}
	a8 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[134])))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	x = w
J:
	if 0 < l2 {
		i = x
		goto d
	}
	ag = (1 - l2) & 3
	if ag == 0 {
		Q = l2
		goto L
	}
	O = l2
	P = b + 72 + l2<<2
	ah = ag
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a9 == 0 {
		v = O
		goto c
	}
	ai = O + 1
	aj = ah + -1
	if aj != 0 {
		O = ai
		P = P + 4
		ah = aj
		goto M
	}
	Q = ai
L:
	if uint32(l2+2) < 3 {
		i = x
		goto d
	}
	o = Q
	p = b + 72 + Q<<2
N:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if ba == 0 {
		v = o
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bb != 0 {
		goto O
	}
	v = o + 1
	goto c
y:
	W = l2
	goto z
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		l = k
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		l = k
		goto a
	}
	aU = k
	goto n
P:
	aq = 0
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[135])))
	c = Fn3790(m, q, bl)
	a = m.M
	if c != 0 {
		goto Q
	}
	r = q
	t = aq
	u = 1344
k:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if t == 0 {
		E = u
		goto l
	}
	C = t
	D = u
R:
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		E = D
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	if aI != 0 {
		E = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	E = D
l:
	aJ = m.G1
	Fn3811(m, aJ+46598, E, aJ+1634)
	a = m.M
	U = 0
	if c == U {
		k = U
		goto e
	}
	j = U
f:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		k = j
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		k = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 46627
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 107423
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+106803, b)
	a = m.M
	goto b
d:
	ao = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[136])))
	q = Fn3789(m, bg, b+56, 1)
	a = m.M
	if q != 0 {
		goto P
	}
	ap = m.G1
	Fn3811(m, ap+46598, 1344, ap+1634)
	a = m.M
	k = 0
	goto e
q:
	switch l2 {
	case 0:
		goto S
	case 1:
		R = 0
		goto T
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	R = y
T:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	if R != 0 {
		i = R
		goto d
	}
	be = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[134])))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	i = z
	goto d
H:
	ad = l2
	goto I
O:
	bc = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bc == 0 {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bd == 0 {
		goto C
	}
	ak = o + 4
	if ak != 1 {
		o = ak
		p = p + 16
		goto N
	}
	i = x
	goto d
Q:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	if s == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		at = m.G1
		Fn3811(m, at+46598, 1346, at+1634)
		a = m.M
		j = 0
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = T
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	e = m.Env.PyNumber_Add(m, g, f)
	a = m.M
	if e == 0 {
		r = g
		t = aq
		u = 1346
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	h = m.Env.PyDict_Copy(m, d)
	a = m.M
	if h == 0 {
		C = e
		D = 1346
		goto R
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+64))
	if ay == 0 {
		goto Z
	}
	bn = m.G1
	bo = m.Env.Py_EnterRecursiveCall(m, bn+14034)
	a = m.M
	if bo != 0 {
		goto v
	}
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, e, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if az != 0 {
		B = az
		goto w
	}
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp != 0 {
		goto v
	}
	bq = m.G1
	br = m.G24
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	m.Env.PyErr_SetString(m, bs, bq+53319)
	a = m.M
v:
	r = h
	t = e
	u = 1346
	goto k
w:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		j = B
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		j = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = B
	goto f
Z:
	aA = m.Env.PyObject_Call(m, c, e, h)
	a = m.M
	if aA != 0 {
		B = aA
		goto w
	}
	r = h
	t = e
	u = 1346
	goto k
}
func Fn4962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, V, a9, v, W, E, X, F, Y, ba, bb, G, Z, H, aa int32
	var w, bc, bd, be, bf, bg, ab, I, J, ac, bh, ad, ae, K, g, h int32
	var bi, bj, bk, bl, af, c, L, ag, ah, bm, bn, ai, aj, bo, N, bp int32
	var n, ak, al, bq, br, bs, am, d, bt, bu, O, P, an, ao, ap, aq int32
	var o, ar, i, as, at, j, au, av, aw, ax, ay, az, aA, bv, Q, bw int32
	var p, aB, aC, bx, by, bz, aD, e, bA, bB, R, S, aE, aF, aG, aH int32
	var q, aI, k, aJ, aK, l, aL, aM, aN, aO, aP, aQ, bC, bD, bE, T int32
	var r, aR, aS, aT, aU, bF, aV, U, aW, aX, bG, s, x, y, aY, f int32
	var z, aZ, a0, A, a1, a2, t, B, bH, bI, bJ, C, a3, a4, D, a5 int32
	var a6, a7, u int32
	var bK int64
	_, _ = be, bJ
	a8 = m.G0
	b = a8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bK = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto n
	}
	W = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 49267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29060
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+106803, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	a7 = m.G1
	Fn4659(m, a7+49240, 298, a7+1823)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 49267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29060
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, B+106803, b+32)
	a = m.M
	goto b
C:
	t = g + 2
	goto a
D:
	t = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		ah = L
		goto E
	}
	ag = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = ag
E:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+87)))
	if bn&16 == 0 {
		T = ah
		r = c
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[139])))
	N = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[140])))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bo, N, bp)
	a = m.M
	if n == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		d = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	d = n
p:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G32
	if bt == bu {
		goto H
	}
	o = d
	ar = b + 68
	i = 0
	as = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	at = 0
	j = Fn4655(m, o, ar, as, at)
	a = m.M
	if i == at {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if j == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aA = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[139])))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[141])))
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bv, Q, bw)
	a = m.M
	if p == 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		e = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
	e = p
s:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bB = m.G32
	if bA == bB {
		goto K
	}
	q = e
	aI = b + 64 | 4
	k = 0
	aJ = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aK = 0
	l = Fn4655(m, q, aI, aJ, aK)
	a = m.M
	if k == aK {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if l == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if l == bD {
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	T = bE
	r = l
F:
	if T <= 1073741823 {
		goto N
	}
	f = r
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		u = f
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		u = f
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		u = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = f
	goto d
v:
	ab = (2 - l2) & 3
	if ab == 0 {
		K = l2
		goto O
	}
	I = l2
	J = b + 56 + l2<<2
	ac = ab
P:
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if bh == 0 {
		t = I
		goto a
	}
	ad = I + 1
	ae = ac + -1
	if ae != 0 {
		I = ad
		J = J + 4
		ac = ae
		goto P
	}
	K = ad
O:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = K
	h = b + 56 + K<<2
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if bi == 0 {
		t = g
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bj != 0 {
		goto R
	}
	t = g + 1
	goto a
z:
	bf = m.G1
	bg = Fn4926(m, l3, W, b+64, b+56, l2, v, bf+49267)
	a = m.M
	if bg < 0 {
		goto b
	}
	goto v
n:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	ba = m.G1
	bb = Fn4926(m, l3, W, b+64, b+56, l2, v, ba+49267)
	a = m.M
	if bb < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto o
R:
	bk = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bk == 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bl == 0 {
		goto D
	}
	af = g + 4
	if af != 2 {
		g = af
		h = h + 16
		goto Q
	}
	goto e
m:
	if 1073741823 < y {
		f = s
		goto k
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		f = s
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = s
	goto k
w:
	aX = m.G1
	Fn4659(m, aX+49240, aW, aX+1823)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	s = 0
	x = U
	y = bG
	goto m
h:
	U = c
	aW = 300
	goto w
j:
	U = j
	aW = 301
	goto w
N:
	aV = T + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	s = r
	x = r
	y = aV
	goto m
M:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		aU = aR
		goto W
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	aU = aT
W:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	s = aU
	x = l
	y = bF
	goto m
G:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto X
	}
	bq = m.G20
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, al, br)
	a = m.M
	if bs == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	am = Fn4666(m, N)
	a = m.M
	if am == 0 {
		goto h
	}
	d = am
	goto p
H:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	o = O
	ar = b + 64
	i = P
	as = 2
	goto I
J:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto aa
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aC, by)
	a = m.M
	if bz == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aD = Fn4666(m, Q)
	a = m.M
	if aD == 0 {
		goto j
	}
	e = aD
	goto s
K:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF + 1
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	q = R
	aI = b + 64
	k = S
	aJ = 4
	goto L
}
func Fn5057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, j, ai, k, l, c, x, aj, ak, al, y, z, am, an, A, B int32
	var q, n, C, ao, D, r, b, o, d, ap, aq, E, ar, s, F, t int32
	var G, H, u, v, I, J, as, at, au, K, L, N, O, P, Q, R int32
	var p, S, T, U, av, w, aw, i, V, W, ax, ay, az, X, e, aA int32
	var Y, Z, aa, aB, ab, aC, ac, aD, ad, aE, aF, g, h, aG, ae, af int32
	var f, ag int32
	_ = al
	ah = m.G0
	j = ah - 16
	m.G0 = j
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ai != 0 {
		ag = 0
		goto m
	}
	k = 0
	if l2 == k {
		g = k
		h = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if c != 0 {
		goto n
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 98613
	aj = m.G43
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, x+10539, j)
	a = m.M
	y = 0
	g = y
	h = y
b:
	Fn4616(m, h)
	a = m.M
	Fn4616(m, g)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aG == 0 {
		f = k
		goto a
	}
	ae = 0
	Fn4949(m, ae)
	a = m.M
	af = m.G1
	Fn4659(m, af+37159, 1592, af+1823)
	a = m.M
	f = ae
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	ag = f
m:
	m.G0 = j + 16
	return ag
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = m.G11
	if z == am {
		goto o
	}
	an = m.G13
	if z != an {
		goto p
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A <= 1073741823 {
		goto q
	}
	r = 0
	b = c
	o = 0
f:
	d = r
r:
	if o != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = m.G11
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap != aq {
		goto t
	}
	if E <= d {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(ar+d<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if F < 1073741824 {
		H = F
		u = s
		goto g
	}
	v = s
h:
	Q = d + 1
	R = v
u:
	p = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	if p == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	U = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[139])))
	w = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[142])))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, av, w, aw)
	a = m.M
	if i == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		e = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	e = i
i:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Y = m.Env.PyObject_IsInstance(m, aA, e)
	a = m.M
	if Y != -1 {
		goto w
	}
	g = e
	h = b
	goto b
p:
	q = 0
	n = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if n == q {
		g = q
		h = q
		goto b
	}
	C = 0
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	if D == C {
		g = C
		h = n
		goto b
	}
	r = -1
	b = n
	o = D
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	B = 0
	r = B
	b = c
	o = B
	goto f
e:
	g = 0
	h = b
	goto b
j:
	aB = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ab {
		goto x
	}
	aC = m.G26
	*(*int32)(unsafe.Add(a, uint32(aC))) = ab + 1
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = m.G26
	if 1073741823 < ac {
		f = aD
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	aE = m.G26
	if ad != 0 {
		f = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aF = m.G26
	f = aF
	goto a
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	N = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		f = N
		goto a
	}
	P = m.G14
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	f = P
	goto a
s:
	I = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if I != 0 {
		Q = d
		R = I
		goto u
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto c
	}
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = Fn4694(m, J, at)
	a = m.M
	if au == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
	v = u
	goto h
t:
	if E <= d {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		v = t
		goto h
	}
	H = G
	u = t
	goto g
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto y
	}
	ax = m.G20
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, W, ay)
	a = m.M
	if az == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	X = Fn4666(m, w)
	a = m.M
	if X == 0 {
		goto e
	}
	e = X
	goto i
w:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if Y == 0 {
		d = Q
		goto r
	}
	goto j
	goto j
}
func Fn5128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aF, c, aG, D, E, R, aH, aI, i, v, aJ, aK, aL, w, S int32
	var b, T, U, aM, aN, f, V, W, X, x, aO, aP, aQ, Y, Z, aR int32
	var aa, aS, ab, aT, aU, d, y, ac, F, aV, aW, g, aX, aY, G, aZ int32
	var ad, h, a0, a1, a2, a3, a4, z, ae, af, a5, o, H, ag, I, ah int32
	var ai, aj, ak, p, al, J, K, L, a6, a7, N, am, a8, a9, q, an int32
	var ao, ap, ba, bb, r, aq, A, ar, bc, bd, as, at, s, be, au, bf int32
	var av, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, t, bt int32
	var bu, bv, u, aw, ax, ay, O, az, e, aA, aB, j, k, aC, aD, aE int32
	var B, C int32
	var bw int64
	var l, bx, by, bz, bA, bB, n, P float64
	_, _ = aL, aQ
	Q = 0
	aF = m.G0
	c = aF - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Q
	aG = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bw
	if l3 == Q {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 43650
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 107423
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, x+106803, c)
	a = m.M
c:
	aE = m.G1
	Fn5071(m, aE+43633, 59, aE+1482)
	a = m.M
	B = 0
	C = c
j:
	m.G0 = C + 80
	return B
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		B = j
		C = k
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		B = j
		C = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	B = j
	C = k
	goto j
A:
	aR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[144])))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ab == 0 {
		goto B
	}
	aT = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, f, aa)
	a = m.M
	d = aT
C:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto D
	}
	if 1073741823 < y {
		goto q
	}
	ac = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if aV&1 == 0 {
		goto e
	}
	aW = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[145])))
	aX = m.G5
	if g == aX {
		goto r
	}
	if d == g {
		goto a
	}
	aY = m.G25
	if F != aY {
		goto E
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(G) {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_ge(l, base.F64_convert_i32_s(aZ*(1-G&3))) != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = m.G25
	if s != be {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
	e = b
b:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		j = e
		k = c
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		j = e
		k = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = e
	k = c
	goto d
H:
	if i == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 1
I:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	f = m.Env.PyObject_VectorcallMethod(m, aN, c+64, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	if f != 0 {
		goto A
	}
	X = m.G1
	Fn5071(m, X+43633, 77, X+1482)
	a = m.M
	j = 0
	k = c
	goto d
o:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		b = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
	b = w
	goto g
p:
	aH = m.G1
	aI = Fn5123(m, l3, l1+l2<<2, c+64, c+60, l2, D, aH+43650)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aI < 0 {
		goto H
	}
	if l2 != 0 {
		b = i
		goto g
	}
	if i != 0 {
		b = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v + 43650
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v + 107423
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, v+106803, c+32)
	a = m.M
	goto c
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	goto p
B:
	aU = m.Env.PyObject_GetAttr(m, f, aa)
	a = m.M
	d = aU
	goto C
k:
	e = 0
	goto b
l:
	az = m.G1
	Fn5071(m, az+43633, O, az+1482)
	a = m.M
	goto k
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = m.G27
	if bc != bd {
		goto K
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
	e = b
	goto b
t:
	if ar == 0 {
		goto e
	}
	goto a
h:
	ar = int32(uint32(A^-1) >> 31)
	goto t
m:
	if r == 0 {
		goto a
	}
	if o&2 != 0 {
		goto L
	}
	aq = r
M:
	A = aq
	goto h
N:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = ba - bb
	goto m
u:
	ap = m.G1
	Fn5071(m, ap+43633, 78, ap+1482)
	a = m.M
	goto k
D:
	if 1073741823 < y {
		goto v
	}
	an = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ao = m.G1
	Fn5071(m, ao+43633, 77, ao+1482)
	a = m.M
	j = 0
	k = c
	goto d
i:
	if q < 0 {
		goto u
	}
	ar = q
	goto t
r:
	a8 = m.Env.PyObject_RichCompare(m, d, g, int32(5))
	a = m.M
	a9 = Fn5129(m, a8)
	a = m.M
	q = a9
	goto i
E:
	a5 = m.G27
	if F != a5 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o != H {
		goto O
	}
	p = int32(uint32(o) >> 3)
P:
	if p == 0 {
		goto a
	}
	if p == 1 {
		goto N
	}
	al = p<<2 + 8
	J = p
	K = d + al
	L = g + al
Q:
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	N = a6 - a7
	if uint32(J) < 2 {
		r = N
		goto m
	}
	am = -4
	if N == 0 {
		J = J + -1
		K = K + am
		L = L + am
		goto Q
	}
	r = N
	goto m
F:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto R
	}
	if base.F64_ge(l, float64(0)) == 0 {
		goto e
	}
	goto a
R:
	ad = G & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto S
	}
	if 1 < uint32(ad) {
		goto a
	}
	if base.F64_lt(l, float64(1.073741824e+09)) != 0 {
		goto e
	}
T:
	h = m.Env.PyObject_RichCompare(m, d, g, int32(5))
	a = m.M
	if h == 0 {
		goto u
	}
	a0 = m.G26
	if h == a0 {
		goto w
	}
	a1 = m.G14
	if h == a1 {
		goto w
	}
	a2 = m.G5
	if h != a2 {
		goto U
	}
w:
	a3 = m.G26
	z = base.B2i32(h == a3)
V:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		q = z
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		q = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = z
	goto i
S:
	if ad == 0 {
		goto e
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto T
U:
	a4 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	z = a4
	goto V
O:
	ag = 3
	I = o & ag
	ah = H & ag
	if !(uint32(I) <= uint32(ah)) {
		A = -1
		goto h
	}
	if !(uint32(ah) <= uint32(I)) {
		A = 1
		goto h
	}
	ai = 3
	aj = int32(uint32(o) >> (uint(ai) % 32))
	ak = (aj - int32(uint32(H)>>(uint(ai)%32))) * (1 - I)
	if ak != 0 {
		A = ak
		goto h
	}
	p = aj
	goto P
L:
	aq = 0 - r
	goto M
K:
	at = m.Env.PyNumber_Long(m, b)
	a = m.M
	if at != 0 {
		e = at
		goto b
	}
	O = 79
	goto l
G:
	bf = m.G27
	if s != bf {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(av) {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = base.F64_convert_i32_s(bg * (1 - av&3))
x:
	bs = m.Env.PyFloat_FromDouble(m, P)
	a = m.M
	t = bs
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = t
	if t != 0 {
		goto Z
	}
	O = 81
	goto l
f:
	if base.F64_ne(n, float64(-1)) != 0 {
		P = n
		goto x
	}
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		P = float64(-1)
		goto x
	}
	O = 81
	goto l
X:
	bB = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	n = bB
	goto f
W:
	bh = m.G33
	if s != bh {
		goto aa
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bi&64 == 0 {
		goto ab
	}
	bj = m.Env.PyUnicode_AsUTF8AndSize(m, b, c+64)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bx = Fn5130(m, b, bj, bk)
	a = m.M
	n = bx
	goto f
aa:
	bl = m.G42
	if s != bl {
		goto ac
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = Fn5130(m, b, b+16, bm)
	a = m.M
	n = bz
	goto f
ab:
	by = Fn5131(m, b)
	a = m.M
	n = by
	goto f
ac:
	bn = m.G38
	if s == bn {
		bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
		bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bA = Fn5130(m, b, bo, bp)
		a = m.M
		n = bA
		goto f
	}
	bq = m.Env.PyNumber_Float(m, b)
	a = m.M
	t = bq
	goto Y
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bu = m.G25
	if bt == bu {
		e = t
		goto b
	}
	bv = Fn5132(m, c+76)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 <= bv {
		e = u
		goto b
	}
	if u == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	ay = m.G1
	Fn5071(m, ay+43633, 81, ay+1482)
	a = m.M
	goto k
}
func Fn5346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, z, a4, A, B, R, C, S, D, T, E, U, a5, a6, V int32
	var a7, W, a8, X, n, Y, a9, Z, ba, aa, o, bb, F, bc, G, p int32
	var ab, ac, q, ad, H, I, J, ae, K, af, bd, ag, be, ah, L, bf int32
	var ai, bg, aj, h, bh, ak, al, bi, bj, bk, d, i, j, k, e, bl int32
	var bm, bn, am, an, ao, r, N, bo, bp, bq, ap, aq, br, bs, c, ar int32
	var as, O, at, P, bt, f, au, bu, bv, s, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, Q, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO int32
	var aP, t, aQ, aR, aS, u, bw, bx, by, v, aT, aU, w, aV, aW, x int32
	var aX, aY, y, aZ, a0, a1, l int32
	var a2, bz, bA int64
	_, _, _ = bh, bk, by
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	z = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bz = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29060
	bh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ak = h + 7696
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto E
	}
	al = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, h+106803, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	a1 = m.G1
	Fn5307(m, a1+85465, 45, a1+1509)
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
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, u+106803, b+32)
	a = m.M
	goto e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto G
	}
	bl = m.G1
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+53166)
	a = m.M
a:
	aJ = m.G1
	Fn5307(m, aJ+85465, 83, aJ+1509)
	a = m.M
	g = 0
q:
	if k == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		l = g
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = g
	goto d
k:
	G = 0
	switch l2 + -2 {
	case 0:
		H = G
		I = G
		goto s
	case 1:
		ac = G
		goto t
	case 2:
		goto H
	default:
		goto B
	}
l:
	a5 = m.G1
	a6 = Fn5347(m, l3, l1+l2<<2, b+64, b+96, l2, A, a5+87280)
	a = m.M
	if a6 < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V != 0 {
		n = V
		goto I
	}
	a7 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < W {
		goto J
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = W + 1
J:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	n = X
I:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y != 0 {
		o = Y
		goto K
	}
	a9 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Z {
		goto L
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z + 1
L:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	o = aa
K:
	if 1 < uint32(l2) {
		d = n
		i = o
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bb == 0 {
		aS = l2
		goto p
	}
	F = l2 + 1
	if F == 2 {
		d = n
		i = o
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if bc == 0 {
		aS = F
		goto p
	}
	d = n
	i = o
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto m
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto n
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto o
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		L = H
		goto S
	}
	bd = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ag {
		goto T
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ag + 1
T:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	L = ah
S:
	if I != 0 {
		d = L
		i = I
		goto b
	}
	bf = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ai {
		goto U
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ai + 1
U:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	d = L
	i = aj
	goto b
t:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	H = q
	I = ac
	goto s
H:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	ac = p
	goto t
C:
	ak = h + 8377
	goto D
E:
	al = 2
	goto F
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	an = b + 68
	ao = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[150])))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[151])))
	if N != bo {
		goto Y
	}
	ap = 24
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(r+ap)))
	if aq == 0 {
		goto u
	}
	br = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, an, -2147483646, 0)
	a = m.M
	c = br
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto ab
	}
	at = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	P = at
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bt = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[152])))
	if f == 0 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[153])))
	s = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483647), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if s == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		g = aD
		goto q
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	g = aF
	goto q
u:
	bs = m.Env.PyObject_VectorcallDict(m, r, an, int32(-2147483646), int32(0))
	a = m.M
	c = bs
	goto aa
Y:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N)+85)))
	if bp&8 == 0 {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)+28))
	ap = bq
	goto Z
ac:
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		aH = Q
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ae:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn5484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, F, a5, o, W, G, X, H, Y, I, Z, J, aa, a6, a7 int32
	var K, ab, L, ac, N, ad, O, ae, p, a8, a9, ba, bb, bc, af, ag int32
	var P, ah, Q, bd, ai, aj, R, h, i, be, bf, bg, bh, ak, al, am int32
	var q, S, T, U, V, an, bi, ao, ap, e, bj, bk, aq, ar, as, at int32
	var d, au, av, aw, ax, j, r, s, t, u, bl, c, bm, ay, v, az int32
	var aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, f, w, aL, aM int32
	var x, aN, aO, y, aP, aQ, z, aR, aS, l, A, bn, bo, bp, B, aT int32
	var aU, C, aV, aW, D, aX, aY, E, aZ, a0, a1, n int32
	var a2, bq, br, g, a3 int64
	_, _, _ = ba, bj, bp
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	F = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	bq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29060
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, p+106803, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a1 = m.G1
	Fn5391(m, a1+94686, 15, a1+2585)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29060
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+106803, b+32)
	a = m.M
	goto b
B:
	l = i + 2
	goto a
C:
	l = i + 3
	goto a
e:
	am = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[157])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[158])))
	if an < 1 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bi != 60 {
		goto r
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[158]))) = ap
	e = *(*int32)(unsafe.Add(a, uint32(ao+953716+ap<<2)+352))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	bj = m.Env.PyObject_Init(m, e, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	d = e
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
H:
	j = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
	c = m.Env.X_PyObject_GC_New(m, bl)
	a = m.M
	if c == 0 {
		k = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	bm = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm + 2959
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
I:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(v)
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if s == v {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	if t == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	if r == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if u == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		f = c
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE == 0 {
		aJ = d
		aK = c
		goto w
	}
	f = c
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		n = f
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		n = f
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = f
	goto d
x:
	af = 0
	ag = (af - l2) & 3
	if ag == af {
		R = l2
		goto J
	}
	P = b + 96 + l2<<2
	ah = ag
	Q = l2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		l = Q
		goto a
	}
	ai = Q + 1
	aj = ah + -1
	if aj != 0 {
		P = P + 4
		ah = aj
		Q = ai
		goto K
	}
	R = ai
J:
	if uint32(l2+-1) < 3 {
		goto e
	}
	h = b + 96 + R<<2
	i = R
L:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be == 0 {
		l = i
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bf != 0 {
		goto M
	}
	l = i + 1
	goto a
y:
	bb = m.G1
	bc = Fn5479(m, l3, W, b+64, b+96, l2, o, bb+94911)
	a = m.M
	if bc < 0 {
		goto b
	}
	goto x
n:
	if l2 != 4 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	a6 = m.G1
	a7 = Fn5479(m, l3, W, b+64, b+96, l2, o, a6+94911)
	a = m.M
	if a7 < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto x
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto p
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto q
M:
	bg = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bh == 0 {
		goto C
	}
	ak = 4
	al = i + ak
	if al != ak {
		h = h + 16
		i = al
		goto L
	}
	goto e
w:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	f = aK
	goto f
j:
	aF = m.G1
	Fn5391(m, aF+94686, 15, aF+2585)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		f = 0
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	aI = 0
	if aH != 0 {
		f = aI
		goto f
	}
	aJ = k
	aK = aI
	goto w
r:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+152))
	aq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if aq != 0 {
		d = aq
		goto D
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		k = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	k = at
	goto j
}
func Fn5563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a0, b, a1, C, D, O, a2, a3, o, w, a4, a5, a6, x, P int32
	var E, Q, a7, F, a8, r, R, y, a9, ba, bb, S, T, U, bc, bd int32
	var be, V, W, h, bf, X, bg, Y, bh, bi, j, z, Z, bj, bk, G int32
	var H, aa, ab, ac, ad, s, q, ae, af, k, ag, ah, ai, aj, bl, ak int32
	var bm, al, bn, bo, c, am, an, bp, ao, bq, ap, br, bs, aq, ar, bt int32
	var as, l, at, au, bu, av, bv, aw, bw, bx, d, ax, ay, by, az, bz int32
	var aA, bA, bB, aB, aC, bC, aD, n, aE, aF, bD, aG, bE, aH, bF, bG int32
	var e, aI, aJ, bH, aK, bI, aL, bJ, bK, aM, aN, bL, aO, A, aP, aQ int32
	var aR, aS, I, J, bM, bN, bO, f, g, aT, aU, t, u, aV, aW, K int32
	var L, i, aX, p, B, aY, aZ, v int32
	var bP int64
	_, _ = a6, bb
	N = 0
	a0 = m.G0
	b = a0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	a1 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == N {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 47745
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107423
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+106803, b)
	a = m.M
c:
	W = m.G1
	Fn5524(m, W+47724, 9, W+2186)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = p
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		v = p
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		v = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = p
	goto d
a:
	aX = m.G1
	Fn5524(m, aX+47724, i, aX+2186)
	a = m.M
	p = 0
	goto e
f:
	bf = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[167])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if Y == 0 {
		goto B
	}
	bh = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, h, X)
	a = m.M
	j = bh
C:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto D
	}
	if 1073741823 < z {
		goto n
	}
	Z = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bk = m.G32
	if bj == bk {
		goto E
	}
	s = j
	q = 0
	ae = b + 60
	af = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	k = Fn5544(m, s, ae, af)
	a = m.M
	if q == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if k != 0 {
		goto G
	}
	i = 15
	goto a
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto p
	}
	bc = m.G20
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, U, bd)
	a = m.M
	if be != 0 {
		goto I
	}
	i = 15
	goto a
J:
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
h:
	Q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[165])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[166])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if r == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		h = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	h = r
	goto f
l:
	if l2 != 1 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	E = x
	goto h
m:
	a2 = m.G1
	a3 = Fn5564(m, l3, l1+l2<<2, b+56, b+52, l2, C, a2+47745)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < 0 {
		goto J
	}
	if l2 != 0 {
		E = o
		goto h
	}
	if o != 0 {
		E = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 47745
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107423
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, w+106803, b+32)
	a = m.M
	goto c
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto m
p:
	V = Fn5565(m, F)
	a = m.M
	if V != 0 {
		h = V
		goto f
	}
	i = 15
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
B:
	bi = m.Env.PyObject_GetAttr(m, h, X)
	a = m.M
	j = bi
	goto C
i:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	i = L
	goto a
j:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		i = u
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		i = u
		goto a
	}
	K = t
	L = u
	goto i
b:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		i = g
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU == 0 {
		K = f
		L = g
		goto i
	}
	i = g
	goto a
k:
	bM = m.G1
	bN = m.G24
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+53319)
	a = m.M
	f = I
	g = J
	goto b
D:
	if z <= 1073741823 {
		goto M
	}
	i = 15
	goto a
E:
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	s = G
	q = H
	ae = b + 56
	af = 2
	goto F
G:
	bl = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[168])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if al == 0 {
		goto P
	}
	bn = m.T0[al].(func(*base.Module, int32, int32) int32)(m, k, ak)
	a = m.M
	c = bn
Q:
	if c != 0 {
		goto R
	}
	t = k
	u = 16
	goto j
P:
	bo = m.Env.PyObject_GetAttr(m, k, ak)
	a = m.M
	c = bo
	goto Q
R:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[169])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+64))
	if ap == 0 {
		goto S
	}
	br = m.G1
	bs = m.Env.Py_EnterRecursiveCall(m, br+14034)
	a = m.M
	if bs == 0 {
		goto T
	}
	f = c
	g = 16
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bu = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[168])))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aw == 0 {
		goto U
	}
	bw = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l, av)
	a = m.M
	d = bw
V:
	if d != 0 {
		goto W
	}
	t = l
	u = 17
	goto j
S:
	as = m.Env.PyObject_Call(m, c, ao, int32(0))
	a = m.M
	if as != 0 {
		l = as
		goto s
	}
	f = c
	g = 16
	goto b
T:
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		l = aq
		goto s
	}
	ar = 16
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		f = c
		g = ar
		goto b
	}
	I = c
	J = ar
	goto k
U:
	bx = m.Env.PyObject_GetAttr(m, l, av)
	a = m.M
	d = bx
	goto V
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	by = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[170])))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bz)+64))
	if aA == 0 {
		goto X
	}
	bA = m.G1
	bB = m.Env.Py_EnterRecursiveCall(m, bA+14034)
	a = m.M
	if bB == 0 {
		goto Y
	}
	f = d
	g = 17
	goto b
v:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bD = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[168])))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aH == 0 {
		goto Z
	}
	bF = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, n, aG)
	a = m.M
	e = bF
aa:
	if e != 0 {
		goto ab
	}
	t = n
	u = 18
	goto j
X:
	aD = m.Env.PyObject_Call(m, d, az, int32(0))
	a = m.M
	if aD != 0 {
		n = aD
		goto v
	}
	f = d
	g = 17
	goto b
Y:
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, d, az, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		n = aB
		goto v
	}
	aC = 17
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		I = d
		J = aC
		goto k
	}
	f = d
	g = aC
	goto b
Z:
	bG = m.Env.PyObject_GetAttr(m, n, aG)
	a = m.M
	e = bG
	goto aa
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bH = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[171])))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bI)+64))
	if aL == 0 {
		goto ac
	}
	bJ = m.G1
	bK = m.Env.Py_EnterRecursiveCall(m, bJ+14034)
	a = m.M
	if bK == 0 {
		goto ad
	}
	f = e
	g = 18
	goto b
y:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		p = A
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		p = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	goto e
ac:
	aO = m.Env.PyObject_Call(m, e, aK, int32(0))
	a = m.M
	if aO != 0 {
		A = aO
		goto y
	}
	f = e
	g = 18
	goto b
ad:
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, e, aK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		A = aM
		goto y
	}
	aN = 18
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		I = e
		J = aN
		goto k
	}
	f = e
	g = aN
	goto b
M:
	aR = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	aS = 15
	if aR != 0 {
		i = aS
		goto a
	}
	K = h
	L = aS
	goto i
}
func Fn6155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, P, aY, s, Q, C, R, D, S, aZ, a0, E, T, F, U int32
	var t, a1, a2, a3, a4, a5, V, G, H, W, a6, X, Y, I, i, j int32
	var a7, a8, a9, ba, Z, bb, aa, bc, ab, bd, be, k, ac, ad, bf, bg int32
	var bh, bi, bj, ae, bk, J, bl, l, af, ag, bm, bn, bo, ah, d, bp int32
	var ai, bq, aj, br, bs, e, u, ak, bt, bu, v, g, al, am, an, ao int32
	var bv, bw, ap, bx, K, by, aq, h, n, ar, o, as, at, f, au, av int32
	var aw, ax, ay, az, aA, aB, aC, bz, bA, aD, aE, L, aF, aG, aH, aI int32
	var aJ, w, N, aK, aL, O, aM, c, aN, p, x, aO, aP, y, aQ, aR int32
	var q, z, bB, bC, bD, A, aS, aT, B, aU, aV, aW, r int32
	var bE int64
	_, _ = a3, bD
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto k
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43790
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29060
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+106803, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aW = m.G1
	Fn6104(m, aW+43718, 64, aW+2023)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 43790
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29060
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+106803, b+32)
	a = m.M
	goto c
A:
	q = i + 2
	goto b
B:
	q = i + 3
	goto b
f:
	bb = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[174])))
	if bc == 0 {
		goto m
	}
	ab = 65
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[175])))
	k = Fn6095(m, be)
	a = m.M
	if k == 0 {
		c = ab
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bf = m.G5
	if k != bf {
		goto m
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[176])))
	bi = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	Fn6156(m, bj, bh)
	a = m.M
	c = ab
a:
	aN = m.G1
	Fn6104(m, aN+43718, c, aN+2023)
	a = m.M
	p = 0
C:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		r = p
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
o:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto D
	}
	G = l2
	H = b + 56 + l2<<2
	W = V
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a6 == 0 {
		q = G
		goto b
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto E
	}
	I = X
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a7 == 0 {
		q = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a8 != 0 {
		goto G
	}
	q = i + 1
	goto b
x:
	a4 = m.G1
	a5 = Fn6148(m, l3, Q, b+64, b+56, l2, s, a4+43790)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aZ = m.G1
	a0 = Fn6148(m, l3, Q, b+64, b+56, l2, s, aZ+43790)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto l
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a9 == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ba == 0 {
		goto B
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto F
	}
	goto f
m:
	ae = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[177])))
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[175])))
	bl = *(*int32)(unsafe.Add(a, uint32(J)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bk, J, bl)
	a = m.M
	if l == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		d = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	d = l
p:
	bp = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[178])))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if aj == 0 {
		goto M
	}
	br = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	e = br
N:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto O
	}
	if 1073741823 < u {
		goto q
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = m.G32
	if bt != bu {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
Q:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am + 1
R:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bv = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[179])))
	if ap == 0 {
		goto S
	}
	h = ap
	n = v
	ar = b + 64
	o = g
	as = 2
T:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
U:
	f = m.Env.PyObject_Vectorcall(m, n, ar, as, h)
	a = m.M
	if o == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aA = 66
	if f == 0 {
		c = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
V:
	aC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aD = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto j
	}
	L = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		aG = L
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if aD == 0 {
		c = aA
		goto a
	}
	p = aD
	goto C
L:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto u
	}
	bm = m.G20
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ag, bn)
	a = m.M
	if bo != 0 {
		goto X
	}
	c = 66
	goto a
u:
	ah = Fn6108(m, J)
	a = m.M
	if ah != 0 {
		d = ah
		goto p
	}
	c = 66
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
M:
	bs = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	e = bs
	goto N
O:
	O = 66
	if 1073741823 < u {
		c = O
		goto a
	}
	aM = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		c = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = O
	goto a
v:
	N = 66
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		c = N
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		c = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = N
	goto a
S:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	w = v
	goto v
P:
	bx = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	by = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[179])))
	if aq == K {
		w = e
		goto v
	}
	h = aq
	n = e
	ar = b + 68
	o = K
	as = -2147483647
	goto T
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, V, a2, x, W, G, X, H, Y, I, a3, a4, J, Z, K int32
	var aa, y, a5, a6, a7, L, a8, a9, ab, N, O, ac, ba, ad, ae, P int32
	var k, l, bb, bc, bd, be, af, ag, z, Q, R, ah, bf, ai, aj, p int32
	var bg, bh, ak, al, am, an, ao, c, ap, aq, ar, bi, S, bj, q, as int32
	var at, bk, bl, bm, au, d, e, av, bn, bo, bp, aw, bq, br, bs, r int32
	var bt, bu, bv, bw, n, s, bx, by, T, U, ax, ay, az, aA, aB, t int32
	var o, aC, aD, f, aE, aF, aG, aH, aI, aJ, u, aK, aL, A, aM, aN int32
	var g, h, aO, i, j, aP, aQ, B, aR, aS, C, aT, aU, v, D, bz int32
	var bA, bB, E, aV, aW, F, aX, aY, aZ, w int32
	var bC, a0 int64
	_, _, _ = a7, bg, bB
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bC = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	if l3 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto m
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 6267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29060
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, y+106803, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aZ = m.G1
	Fn6255(m, aZ+6251, 276, aZ+2714)
	a = m.M
	w = 0
e:
	m.G0 = b + 80
	return w
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 6267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29060
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+106803, b+32)
	a = m.M
	goto c
A:
	v = k + 2
	goto b
B:
	v = k + 3
	goto b
f:
	ag = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[184])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[185])))
	if ah < 1 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bf != 16 {
		goto o
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[185]))) = aj
	p = *(*int32)(unsafe.Add(a, uint32(ai+961620+aj<<2)+uint32(_consts[186])))
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(p))) = a0
	bg = m.Env.PyObject_Init(m, p, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
E:
	ar = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[187])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[188])))
	bj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bi, S, bj)
	a = m.M
	if q == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		d = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	d = q
p:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto g
	}
	av = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[189])))
	bo = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[190])))
	bp = m.Env.PyDict_SetItem(m, e, bn, bo)
	a = m.M
	if bp < 0 {
		goto g
	}
	aw = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[191])))
	br = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[192])))
	bs = m.Env.PyDict_SetItem(m, e, bq, br)
	a = m.M
	if bs < 0 {
		goto g
	}
	r = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193])))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194])))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	bw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[195])))
	n = Fn6233(m, r+818076, 8, bt, c, bu, bv, bw)
	a = m.M
	if n == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = e
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	if s == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = m.G32
	if bx == by {
		goto G
	}
	aB = b + 60
	t = d
	o = 0
	aC = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	aD = 0
	f = Fn6235(m, t, aB, aC, aD)
	a = m.M
	if o == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if f != 0 {
		goto I
	}
	g = c
	h = 282
a:
	aO = m.G1
	Fn6255(m, aO+6251, h, aO+2714)
	a = m.M
	i = 0
	j = g
h:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		w = i
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		w = i
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		w = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = i
	goto e
t:
	ab = (2 - l2) & 3
	if ab == 0 {
		P = l2
		goto J
	}
	N = l2
	O = b + 72 + l2<<2
	ac = ab
K:
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if ba == 0 {
		v = N
		goto b
	}
	ad = N + 1
	ae = ac + -1
	if ae != 0 {
		N = ad
		O = O + 4
		ac = ae
		goto K
	}
	P = ad
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = P
	l = b + 72 + P<<2
L:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if bb == 0 {
		v = k
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bc != 0 {
		goto M
	}
	v = k + 1
	goto b
x:
	L = 0
	a8 = m.G1
	a9 = Fn6687(m, l3, W, b+56, L, b+72, l2, x, a8+6267, L)
	a = m.M
	if a9 < L {
		goto c
	}
	goto t
m:
	if l2 != 2 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	a3 = m.G1
	a4 = Fn6687(m, l3, W, b+56, I, b+72, l2, x, a3+6267, I)
	a = m.M
	if a4 < I {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto n
M:
	bd = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bd == 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if be == 0 {
		goto B
	}
	af = k + 4
	if af != 2 {
		k = af
		l = l + 16
		goto L
	}
	goto f
o:
	bh = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ak = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto C
	}
	al = 276
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		g = am
		h = al
		goto a
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	g = ao
	h = al
	goto a
F:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto u
	}
	bk = m.G20
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, at, bl)
	a = m.M
	if bm != 0 {
		goto R
	}
	g = c
	h = 282
	goto a
u:
	au = Fn6258(m, S)
	a = m.M
	if au != 0 {
		d = au
		goto p
	}
	g = c
	h = 282
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
g:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	A = 282
	if e == 0 {
		g = c
		h = A
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		g = c
		h = A
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		g = c
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	h = A
	goto a
G:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
S:
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
T:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aB = b + 56
	t = T
	o = U
	aC = 2
	goto H
I:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= u {
		i = f
		j = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	if u == 1073741823 {
		i = f
		j = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		i = f
		j = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = f
	j = c
	goto h
}
func Fn6762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, ba, b, g, bb, bc, W, bd, be, bf, bg, n, X, bh, bi, bj int32
	var bk, J, bl, Y, Z, aa, bm, bn, bo, bp, bq, ab, h, p, u, ac int32
	var v, br, ad, bs, bt, bu, bv, bw, ae, l, C, af, bx, K, by, w int32
	var ag, ah, bz, bA, bB, ai, i, bC, aj, bD, ak, bE, bF, j, L, al int32
	var am, bG, bH, N, O, an, ao, ap, aq, q, x, ar, as, bI, bJ, at int32
	var y, au, av, aw, ax, P, ay, az, aA, Q, aB, aC, D, aD, aE, aF int32
	var aG, R, S, f, o, r, z, aH, aI, aJ, bK, E, aK, aL, T, F int32
	var G, aM, aN, bL, aO, aP, bM, bN, bO, aQ, A, bP, aR, bQ, bR, bS int32
	var bT, bU, bV, B, H, aS, aT, bW, aU, aV, aW, aX, bX, bY, aY, U int32
	var aZ, a0, c, d, e, a1, a2, a3, a4, k, bZ, a5, I, s, a6, a7 int32
	var a8, a9, b0, b1, t int32
	_, _, _ = bj, bq, bO
	V = 0
	ba = m.G0
	b = ba - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bb {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		t = V
	}
c:
	m.G0 = b + 48
	return t
g:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = b1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto g
f:
	m.Env.PyErr_Clear(m)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		goto e
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = a9 + 1
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = B
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	t = I
	goto c
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bZ == 0 {
		goto e
	}
	Fn6696(m, 1)
	a = m.M
	a5 = m.G1
	Fn6255(m, a5+52673, k, a5+2714)
	a = m.M
	goto e
a:
	if c == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if e == 0 {
		k = d
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		k = d
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = d
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bW = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[197])))
	if aU == 0 {
		goto E
	}
	aV = m.G1
	aW = aU + -1
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[197]))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(aV+961620+aW<<2)+uint32(_consts[198])))
	m.Env.X_Py_NewReference(m, aX)
	a = m.M
	I = aX
	goto q
r:
	c = F
	d = 741
	e = 0
	goto a
F:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = Fn6779(m, aO, bV)
	a = m.M
	if B != 0 {
		goto D
	}
	goto r
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aQ == 0 {
		c = f
		d = r
		e = o
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if A == 0 {
		c = f
		d = r
		e = o
		goto a
	}
	bP = m.G63
	aR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if A == aR {
		s = f
		goto f
	}
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.G35
	if A == bR {
		c = f
		d = r
		e = o
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if A == bT {
		c = f
		d = r
		e = o
		goto a
	}
	bU = Fn6292(m, A, aR)
	a = m.M
	if bU != 0 {
		s = f
		goto f
	}
	c = f
	d = r
	e = o
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	if G == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(bL)+24))
	if aO != 0 {
		goto F
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 51819
	bM = m.G17
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, aP+67870, b+16)
	a = m.M
	goto r
d:
	o = 0
	r = 740
	z = Fn6774(m, f)
	a = m.M
	if z == o {
		c = f
		d = r
		e = o
		goto a
	}
	aH = Fn6701(m, l0, z, b+44)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if aH == 1 {
		goto H
	}
	if aH != 0 {
		goto G
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	T = bK
	F = f
	goto j
l:
	c = R
	d = 744
	e = S
	goto a
C:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aG
	if l2 != 0 {
		f = aF
		goto d
	}
	R = aF
	S = aG
	goto l
B:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	if l2 != 0 {
		goto I
	}
	c = l
	d = 741
	e = C
	goto a
A:
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	if l2 != 0 {
		goto J
	}
	u = 740
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ac == 0 {
		c = h
		d = u
		e = p
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if v == 0 {
		c = h
		d = u
		e = p
		goto a
	}
	br = m.G63
	ad = *(*int32)(unsafe.Add(a, uint32(br)))
	if v == ad {
		s = h
		goto f
	}
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.G35
	if v == bt {
		c = h
		d = u
		e = p
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if v == bv {
		c = h
		d = u
		e = p
		goto a
	}
	bw = Fn6292(m, v, ad)
	a = m.M
	if bw == 0 {
		c = h
		d = u
		e = p
		goto a
	}
	s = h
	goto f
z:
	bc = m.G5
	if l2 == bc {
		goto K
	}
	W = 739
	if l2 == 0 {
		k = W
		goto b
	}
	bd = m.G1
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+38893)
	a = m.M
	k = W
	goto b
K:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	if n == 0 {
		X = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = X + 51055
		bh = m.G17
		bi = *(*int32)(unsafe.Add(a, uint32(bh)))
		bj = m.Env.PyErr_Format(m, bi, X+67870, b)
		a = m.M
		k = 740
		goto b
	}
	bk = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[196])))
	if J != bl {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		f = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	f = n
	goto d
L:
	Z = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if Z == 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa != 0 {
		goto N
	}
M:
	bm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = m.G1
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, bn+28917, b+32)
	a = m.M
	k = 740
	goto b
N:
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ab != 0 {
		f = ab
		goto d
	}
	k = 740
	goto b
J:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ae {
		T = l2
		F = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae + 1
	T = l2
	F = h
	goto j
I:
	af = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[187])))
	K = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[199])))
	by = *(*int32)(unsafe.Add(a, uint32(K)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bx, K, by)
	a = m.M
	if w == 0 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ag {
		i = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ag + 1
	i = w
t:
	bC = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[200])))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ak == 0 {
		goto P
	}
	bE = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, i, aj)
	a = m.M
	j = bE
Q:
	L = 744
	if j != 0 {
		goto R
	}
	c = l
	d = L
	e = i
	goto a
O:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto S
	}
	bz = m.G20
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, ah, bA)
	a = m.M
	if bB == 0 {
		R = l
		S = C
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ai = Fn6258(m, K)
	a = m.M
	if ai == 0 {
		R = l
		S = C
		goto l
	}
	i = ai
	goto t
P:
	bF = m.Env.PyObject_GetAttr(m, i, aj)
	a = m.M
	j = bF
	goto Q
R:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bH = m.G32
	if bG == bH {
		goto T
	}
	q = 0
	x = j
	ar = b + 40
	as = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bJ
	at = 0
	y = Fn6235(m, x, ar, as, at)
	a = m.M
	if q == at {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	P = 0
	if y == P {
		c = l
		d = L
		e = P
		goto a
	}
	ay = Fn6701(m, l0, y, b+44)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if ay == 1 {
		goto V
	}
	if ay != 0 {
		c = l
		d = L
		e = P
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	f = l
	goto d
T:
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
W:
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto y
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	q = O
	x = N
	ar = b + 36
	as = 2
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
E:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[202])))
	aY = m.Env.X_PyObject_GC_New(m, bY)
	a = m.M
	if aY != 0 {
		I = aY
		goto q
	}
	U = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		t = U
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		t = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = U
	goto c
}
func Fn6805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aV, b, R, r, S, y, T, z, U, A, V, B, aW, aX, C int32
	var W, D, X, E, Y, s, aY, aZ, a0, F, a1, a2, Z, aa, G, H int32
	var a3, I, J, h, i, a4, a5, a6, a7, ab, c, ac, e, j, ad, a8 int32
	var K, a9, l, ae, af, ba, bb, bc, ag, k, bd, be, d, ah, ai, aj int32
	var ak, bf, bg, al, am, an, ao, bh, L, bi, n, ap, aq, ar, bj, bk int32
	var bl, N, bm, o, O, as, at, bn, bo, bp, t, au, av, aw, ax, ay int32
	var az, aA, aB, bq, P, aC, aD, aE, aF, f, aG, aH, g, aI, aJ, aK int32
	var aL, aM, aN, p, u, br, bs, bt, v, aO, aP, w, aQ, aR, x, aS int32
	var aT, aU, q int32
	var bu, bv int64
	_, _ = a0, bt
	Q = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == Q {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto n
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 3857
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29060
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+106803, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aU = m.G1
	Fn6255(m, aU+3841, 1028, aU+2714)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 3857
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, u+106803, b+32)
	a = m.M
	goto b
G:
	p = i + 2
	goto a
H:
	p = i + 3
	goto a
I:
	p = l2 + H
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
J:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[187])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[205])))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a8, K, a9)
	a = m.M
	if l == 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		k = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	k = l
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if d == 0 {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+87)))
	if bg&32 != 0 {
		goto M
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		f = al
		goto f
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	f = an
f:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		g = f
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		g = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = f
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if j == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if e == 0 {
		q = g
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		q = g
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		q = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = g
	goto d
u:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		J = l2
		goto N
	}
	G = b + 80 + l2<<2
	H = 0
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a3 == 0 {
		goto I
	}
	I = H + 1
	if aa^I != 3 {
		G = G + 4
		H = I
		goto O
	}
	J = l2 + I
N:
	if uint32(l2) < 3 {
		goto e
	}
	h = b + 80 + J<<2
	i = J
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a4 == 0 {
		p = i
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a5 != 0 {
		goto Q
	}
	p = i + 1
	goto a
D:
	F = 0
	a1 = m.G1
	a2 = Fn6687(m, l3, S, b+64, F, b+80, l2, r, a1+3857, F)
	a = m.M
	if a2 < F {
		goto b
	}
	goto u
n:
	if l2 != 3 {
		goto F
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aW = m.G1
	aX = Fn6687(m, l3, S, b+64, B, b+80, l2, r, aW+3857, B)
	a = m.M
	if aX < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto u
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto o
E:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto p
Q:
	a6 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a6 == 0 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a7 == 0 {
		goto H
	}
	ab = i + 4
	if ab != 3 {
		h = h + 16
		i = ab
		goto P
	}
	goto e
g:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		f = aD
		goto f
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	f = aF
	goto f
l:
	aC = m.G1
	Fn6255(m, aC+3841, P, aC+2714)
	a = m.M
	f = 0
	goto f
m:
	bq = m.Env.PyObject_SetItem(m, d, j, e)
	a = m.M
	if 0 <= bq {
		goto g
	}
	P = 1035
	goto l
v:
	P = 1032
	goto l
w:
	g = 0
	goto j
L:
	aB = m.G1
	Fn6255(m, aB+3841, 1029, aB+2714)
	a = m.M
	goto w
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aA = m.G1
	Fn6255(m, aA+3841, 1029, aA+2714)
	a = m.M
	goto w
K:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto X
	}
	ba = m.G20
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, af, bb)
	a = m.M
	if bc == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	ag = Fn6258(m, K)
	a = m.M
	if ag == 0 {
		goto x
	}
	k = ag
	goto q
M:
	ao = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[187])))
	L = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[207])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bh, L, bi)
	a = m.M
	if n == 0 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if ap < 1073741824 {
		goto Z
	}
	if e != n {
		goto m
	}
z:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
aa:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483645), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if t != 0 {
		goto ab
	}
	P = 1033
	goto l
B:
	if 1073741823 < O {
		goto C
	}
	as = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	if e != o {
		goto m
	}
	goto z
Y:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ac
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ar, bk)
	a = m.M
	if bl == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	N = Fn6258(m, L)
	a = m.M
	if N == 0 {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	o = N
	O = bm
	goto B
Z:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	o = n
	O = aq
	goto B
C:
	if e != o {
		goto m
	}
	goto z
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto g
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, aa, a5, t, ab, G, ac, H, ad, a6, a7, I, ae, J, af int32
	var u, a8, a9, ba, bb, bc, ag, K, L, ah, bd, ai, aj, N, j, k int32
	var be, bf, bg, bh, ak, bi, g, h, al, am, bj, bk, an, bl, bm, ao int32
	var ap, aq, O, bn, ar, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var v, c, as, P, l, n, bz, at, au, av, Q, bA, d, i, aw, ax int32
	var bB, w, x, R, e, S, ay, bC, az, aA, T, bD, o, U, aB, bE int32
	var aC, aD, bF, aE, y, z, V, aF, bG, aG, aH, bH, aI, bI, bJ, bK int32
	var aJ, aK, aL, aM, aN, aO, aP, bL, bM, p, aQ, aR, W, aS, aT, aU int32
	var f, aV, X, bN, A, Y, Z, aW, B, q, C, aX, aY, r, D, bO int32
	var bP, bQ, E, aZ, a0, F, a1, a2, a3, s int32
	var bR int64
	_, _ = ba, bQ
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bR = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto o
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto p
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 68863
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29060
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+106803, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	a3 = m.G1
	Fn7625(m, a3+68851, 36, a3+2777)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 68863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29060
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, D+106803, b+32)
	a = m.M
	goto c
A:
	r = j + 2
	goto b
B:
	r = j + 3
	goto b
f:
	bi = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi == g {
		goto C
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	al = 0
	am = 37
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[211])))
	an = m.Env.PySequence_Contains(m, g, bk)
	a = m.M
	if an < al {
		f = am
		goto a
	}
	if an == 1 {
		goto q
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[212])))
	ao = m.Env.PySequence_Contains(m, g, bm)
	a = m.M
	if ao < 0 {
		f = am
		goto a
	}
	if ao == 1 {
		goto q
	}
C:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		B = g
		goto j
	}
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	A = g
	Y = g
	Z = aq
D:
	if 1073741823 < Z {
		B = A
		goto j
	}
	aW = Z + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW
	if aW != 0 {
		B = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	B = A
j:
	q = B
E:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = q
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		s = q
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		s = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = q
	goto e
r:
	ag = (2 - l2) & 3
	if ag == 0 {
		N = l2
		goto F
	}
	K = l2
	L = b + 72 + l2<<2
	ah = ag
G:
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if bd == 0 {
		r = K
		goto b
	}
	ai = K + 1
	aj = ah + -1
	if aj != 0 {
		K = ai
		L = L + 4
		ah = aj
		goto G
	}
	N = ai
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 72 + N<<2
H:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		r = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto I
	}
	r = j + 1
	goto b
x:
	bb = m.G1
	bc = Fn7665(m, l3, ab, b+56, b+72, l2, t, bb+68863)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	a6 = m.G1
	a7 = Fn7665(m, l3, ab, b+56, b+72, l2, t, a6+68863)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
I:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto B
	}
	ak = j + 4
	if ak != 2 {
		j = ak
		k = k + 16
		goto H
	}
	goto f
a:
	aV = m.G1
	Fn7625(m, aV+68851, f, aV+2777)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		q = al
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	A = 0
	Y = X
	Z = bN
	goto D
q:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = m.G33
	if O != bn {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		c = h
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	c = h
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[213])))
	n = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[214])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = bz + 28
	au = as<<25>>31 + int32(uint32(as)>>2)&7
	av = 4
	if au < av {
		goto O
	}
	Q = av
P:
	bA = *(*int32)(unsafe.Add(a, uint32(P+436944+Q<<2)))
	d = m.Env.PyUnicode_New(m, at, bA)
	a = m.M
	if d == 0 {
		goto k
	}
	i = Q >> 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aw&32 == 0 {
		goto Q
	}
	if aw&64 != 0 {
		goto R
	}
	ax = 28
S:
	w = d + ax
T:
	x = int32(base.Ui32(int32(2147483647)) >> (uint(i) % 32))
	if x < at {
		goto g
	}
	R = int32(1) << (uint(i) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e == 0 {
		goto l
	}
	if x < e {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if S&32 == 0 {
		goto U
	}
	if S&64 != 0 {
		goto V
	}
	ay = 28
W:
	az = n + ay
X:
	if int32(uint32(S)>>2)&7 != R {
		goto Y
	}
	aA = e << (uint(i) % 32)
	if aA == 0 {
		goto l
	}
	base.MemoryCopy(m, w, az, aA)
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		y = e
		goto t
	}
	if x-o < e {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U&32 == 0 {
		goto Z
	}
	if U&64 != 0 {
		goto aa
	}
	aB = 28
ab:
	aC = c + aB
ac:
	if int32(uint32(U)>>2)&7 == R {
		goto ad
	}
	aD = 0
	bF = m.Env.PyUnicode_CopyCharacters(m, d, e, c, aD, o)
	a = m.M
	if aD <= bF {
		goto m
	}
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aL = 38
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		f = aL
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		f = aL
		goto a
	}
	aU = c
ae:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	f = 38
	goto a
N:
	bo = m.G27
	if O != bo {
		goto af
	}
	bp = m.G27
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+44))
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	v = br
u:
	if v == 0 {
		f = 38
		goto a
	}
	c = v
	goto s
af:
	bs = m.G25
	if O == bs {
		bt = m.G25
		bu = *(*int32)(unsafe.Add(a, uint32(bt)+44))
		bv = m.T0[bu].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		v = bv
		goto u
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[215])))
	by = m.Env.PyObject_Format(m, h, bx)
	a = m.M
	v = by
	goto u
h:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bL = m.G34
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	p = Fn7624(m, bM, b+60, -2147483647)
	a = m.M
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
	W = 38
	if p == 0 {
		f = W
		goto a
	}
	Fn7666(m, p)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		f = W
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		f = W
		goto a
	}
	aU = p
	goto ae
O:
	Q = au
	goto P
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	w = bB
	goto T
R:
	ax = 20
	goto S
g:
	bI = m.G1
	bJ = m.G40
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+59046)
	a = m.M
	goto n
U:
	bC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	az = bC
	goto X
V:
	ay = 20
	goto W
Y:
	T = 0
	bD = m.Env.PyUnicode_CopyCharacters(m, d, T, n, T, e)
	a = m.M
	if bD < T {
		goto n
	}
	goto l
t:
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if z == 0 {
		goto h
	}
	if x-z < y {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if V&32 == 0 {
		goto ag
	}
	if V&64 != 0 {
		goto ah
	}
	aF = 28
ai:
	aG = l + aF
aj:
	if int32(uint32(V)>>2)&7 == R {
		goto ak
	}
	aH = 0
	bH = m.Env.PyUnicode_CopyCharacters(m, d, y, l, aH, z)
	a = m.M
	if bH < aH {
		goto n
	}
	goto h
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = bE
	goto ac
aa:
	aB = 20
	goto ab
m:
	y = o + e
	goto t
ad:
	aE = o << (uint(i) % 32)
	if aE == 0 {
		goto m
	}
	base.MemoryCopy(m, int32(int64(w)+int64(e<<(uint(i)%32))), aC, aE)
	goto m
ag:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aG = bG
	goto aj
ah:
	aF = 20
	goto ai
ak:
	aI = z << (uint(i) % 32)
	if aI == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(int64(w)+int64(y<<(uint(i)%32))), aG, aI)
	goto h
}
func Fn7961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aO, b, S, s, T, B, U, C, V, D, W, aP, aQ, E, X int32
	var F, Y, G, Z, t, aR, aS, aT, aU, aV, aa, ab, H, I, aW, J int32
	var K, i, j, aX, aY, aZ, a0, ac, e, f, ad, a1, a2, c, ae, af int32
	var a3, a4, a5, a6, ag, ah, ai, aj, ak, al, am, an, a7, a8, d, ao int32
	var ap, a9, l, ba, bb, L, bc, bd, be, aq, g, bf, bg, bh, bi, bj int32
	var N, ar, as, bk, n, at, au, bl, bm, O, P, o, p, av, aw, k int32
	var ax, ay, az, bn, u, bo, v, Q, aA, h, w, aB, aC, aD, aE, aF int32
	var aG, q, x, bp, bq, br, y, aH, aI, z, aJ, aK, A, aL, aM, aN int32
	var r int32
	var bs, bt int64
	_, _ = aT, br
	R = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == R {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto o
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 13387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29060
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+106803, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	aN = m.G1
	Fn7830(m, aN+13244, 69, aN+2662)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 13387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29060
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+106803, b+32)
	a = m.M
	goto c
C:
	q = j + 2
	goto b
D:
	q = j + 3
	goto b
E:
	q = l2 + I
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if c == 0 {
		goto G
	}
	a3 = m.G26
	if c == a3 {
		goto s
	}
	a4 = m.G14
	if c == a4 {
		goto s
	}
	a5 = m.G5
	if c != a5 {
		goto H
	}
s:
	a6 = m.G26
	ai = base.B2i32(c == a6)
I:
	if ai != 0 {
		goto J
	}
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		u = aj
		goto l
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	u = al
l:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u
	Q = bo
K:
	if 1073741823 < Q {
		h = v
		goto g
	}
	aA = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = v
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if e == 0 {
		r = h
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		r = h
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = h
	goto e
u:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		K = l2
		goto L
	}
	H = b + 80 + l2<<2
	I = 0
M:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto E
	}
	J = I + 1
	if ab^J != 3 {
		H = H + 4
		I = J
		goto M
	}
	K = l2 + J
L:
	if uint32(l2) < 3 {
		goto f
	}
	i = b + 80 + K<<2
	j = K
N:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		q = j
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto O
	}
	q = j + 1
	goto b
z:
	aU = m.G1
	aV = Fn7962(m, l3, T, b+64, b+80, l2, s, aU+13387)
	a = m.M
	if aV < 0 {
		goto c
	}
	goto u
o:
	if l2 != 3 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto f
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aP = m.G1
	aQ = Fn7962(m, l3, T, b+64, b+80, l2, s, aP+13387)
	a = m.M
	if aQ < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto p
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto q
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto D
	}
	ac = j + 4
	if ac != 3 {
		i = i + 16
		j = ac
		goto N
	}
	goto f
V:
	bn = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(bn))) = O
	u = P
	goto l
W:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto X
	}
	h = c
	goto g
a:
	ax = m.G1
	Fn7830(m, ax+13244, k, ax+2662)
	a = m.M
	u = 0
	goto l
G:
	ah = m.G1
	Fn7830(m, ah+13244, 70, ah+2662)
	a = m.M
	h = 0
	goto g
H:
	ag = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ag {
		ai = ag
		goto I
	}
	k = 71
	goto a
J:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
Y:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if d == 0 {
		k = 73
		goto a
	}
	a9 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[220])))
	ba = m.G5
	if l != ba {
		goto Z
	}
	bb = m.G5
	if d != bb {
		goto h
	}
	n = 1
i:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if n == 0 {
		goto W
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[221])))
	O = m.Env.PyUnicode_Join(m, bm, c)
	a = m.M
	if O != 0 {
		goto aa
	}
	k = 75
	goto a
n:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		k = p
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		k = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = p
	goto a
ab:
	bk = m.Env.PyUnicode_Equal(m, d, l)
	a = m.M
	n = base.B2i32(bk != 0)
	goto i
h:
	aq = 73
	g = m.Env.PyObject_RichCompare(m, d, l, int32(2))
	a = m.M
	if g == 0 {
		o = d
		p = aq
		goto n
	}
	bf = m.G26
	if g == bf {
		goto x
	}
	bg = m.G14
	if g == bg {
		goto x
	}
	bh = m.G5
	if g != bh {
		goto ac
	}
x:
	bi = m.G26
	N = base.B2i32(g == bi)
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if 0 <= N {
		n = N
		goto i
	}
	o = d
	p = aq
	goto n
Z:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G25
	if L == bc {
		goto h
	}
	bd = m.G27
	if L != bd {
		goto ae
	}
	if d != l {
		goto h
	}
	n = 1
	goto i
ae:
	be = m.G33
	if L != be {
		goto h
	}
	if d != l {
		goto ab
	}
	n = 1
	goto i
ac:
	bj = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	N = bj
	goto ad
aa:
	P = m.Env.PyList_New(m, int32(1))
	a = m.M
	if P != 0 {
		goto V
	}
	o = O
	p = 75
	goto n
X:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	v = c
	Q = az
	goto K
}
func Fn8374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, bb, c, B, bc, bd, O, be, bf, bg, P, bh, C, bi, r, Q int32
	var R, bj, bk, bl, S, g, bm, T, bn, U, bo, bp, h, V, W, bq int32
	var br, D, E, X, Y, Z, aa, s, p, ab, ac, bs, bt, ad, t, ae int32
	var af, ag, ah, ai, aj, ak, al, F, am, an, ao, bu, G, bv, u, ap int32
	var x, aq, ar, as, bw, bx, by, at, e, bz, au, bA, av, bB, bC, i int32
	var y, aw, bD, bE, H, I, ax, ay, az, aA, aB, q, aC, v, J, l int32
	var aD, aE, aF, aG, bF, aH, bG, aI, bH, bI, d, aJ, aK, w, o, K int32
	var aL, bJ, aM, bK, f, aN, aO, bL, aP, bM, bN, aQ, bO, bP, bQ, bR int32
	var aR, aS, aT, aU, aV, aW, aX, z, aY, aZ, A, a0, a1, a2, a3, L int32
	var a4, n, j, k, a5, a6, a7, a8, b, bS, a9, bT, ba int32
	N = 0
	bb = m.G0
	c = bb - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bc {
	case 0:
		goto D
	case 1:
		goto E
	default:
		ba = N
	}
F:
	m.G0 = c + 16
	return ba
i:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = bT
	goto F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8174(m, l0)
	a = m.M
	goto i
a:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bS == 0 {
		goto b
	}
	a9 = m.G1
	Fn8377(m)
	a = m.M
	Fn8163(m, a9+79831, b, a9+1010)
	a = m.M
	goto b
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if k == 0 {
		b = j
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		b = j
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = j
	goto a
d:
	bz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[226])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if av == 0 {
		goto G
	}
	bB = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	i = bB
H:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto I
	}
	if 1073741823 < y {
		goto k
	}
	aw = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bE = m.G32
	if bD == bE {
		goto J
	}
	aB = c + 8
	q = 0
	aC = -2147483648
	v = i
K:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	l = Fn8156(m, v, aB, aC, J)
	a = m.M
	if q == J {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if l != 0 {
		goto L
	}
	b = 100
	goto a
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto m
	}
	bw = m.G20
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, as, bx)
	a = m.M
	if by != 0 {
		goto N
	}
	b = 100
	goto a
O:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
n:
	ao = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[222])))
	G = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[227])))
	bv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bu, G, bv)
	a = m.M
	if u == 0 {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
	e = u
	goto d
g:
	bm = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[224])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if U == 0 {
		goto P
	}
	bo = m.T0[U].(func(*base.Module, int32, int32) int32)(m, g, T)
	a = m.M
	h = bo
Q:
	if h != 0 {
		goto R
	}
	n = g
	j = 99
	k = 0
	goto c
E:
	if l2 != 0 {
		goto n
	}
	b = 99
	goto a
D:
	bd = m.G5
	if l2 == bd {
		goto S
	}
	O = 98
	if l2 == 0 {
		b = O
		goto a
	}
	be = m.G1
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+68460)
	a = m.M
	b = O
	goto a
S:
	P = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[222])))
	C = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[223])))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bh, C, bi)
	a = m.M
	if r == 0 {
		goto T
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		g = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
	g = r
	goto g
T:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto o
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, R, bk)
	a = m.M
	if bl != 0 {
		goto U
	}
	b = 99
	goto a
o:
	S = Fn8166(m, C)
	a = m.M
	if S != 0 {
		g = S
		goto g
	}
	b = 99
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
P:
	bp = m.Env.PyObject_GetAttr(m, g, T)
	a = m.M
	h = bp
	goto Q
R:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G32
	if bq == br {
		goto V
	}
	s = h
	p = 0
	ab = -2147483647
	ac = c + 8
W:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt
	ad = 0
	t = Fn8156(m, s, ac, ab, ad)
	a = m.M
	if p == ad {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	ai = 99
	if t == 0 {
		b = ai
		goto a
	}
	aj = Fn8376(m, l0, t, c+12)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if aj == 1 {
		goto O
	}
	if aj != 0 {
		b = ai
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto n
V:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
X:
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	s = D
	p = E
	ab = 2
	ac = c + 4
	goto W
m:
	at = Fn8166(m, G)
	a = m.M
	if at != 0 {
		e = at
		goto d
	}
	b = 100
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
G:
	bC = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	i = bC
	goto H
I:
	L = 100
	if 1073741823 < y {
		b = L
		goto a
	}
	a4 = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		b = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = L
	goto a
J:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
aa:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aB = c + 4
	q = I
	aC = 1
	v = H
	goto K
L:
	bF = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[228])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aI == 0 {
		goto ab
	}
	bH = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l, aH)
	a = m.M
	d = bH
ac:
	if d == 0 {
		A = l
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	w = 100
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o == 0 {
		a3 = w
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aL {
		aM = K
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aL + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aM = bJ
ad:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aM
	bK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f = m.Env.PyNumber_Add(m, o, bK)
	a = m.M
	if f == 0 {
		A = o
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	if aP == 0 {
		goto ae
	}
	bM = m.G1
	bN = m.Env.Py_EnterRecursiveCall(m, bM+14034)
	a = m.M
	if bN != 0 {
		n = d
		j = w
		k = f
		goto c
	}
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, d, f, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aQ != 0 {
		aT = aQ
		goto z
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO != 0 {
		n = d
		j = w
		k = f
		goto c
	}
	bP = m.G1
	bQ = m.G24
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+53319)
	a = m.M
	n = d
	j = w
	k = f
	goto c
ab:
	bI = m.Env.PyObject_GetAttr(m, l, aH)
	a = m.M
	d = bI
	goto ac
x:
	n = d
	j = a3
	k = 0
	goto c
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	a2 = 100
	if d == 0 {
		b = a2
		goto a
	}
	a3 = a2
	goto x
z:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	if z == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
ae:
	aR = 0
	aS = m.Env.PyObject_Call(m, d, f, aR)
	a = m.M
	if aS == aR {
		n = d
		j = w
		k = f
		goto c
	}
	aT = aS
	goto z
}
func Fn9176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, T, a3, t, U, D, V, E, W, F, a4, a5, G, X, H int32
	var Y, u, a6, a7, a8, I, a9, ba, Z, J, K, aa, bb, ab, ac, L int32
	var f, g, bc, bd, be, bf, ad, h, i, bg, bh, bi, bj, bk, bl, v int32
	var bm, bn, bo, ae, af, bp, N, bq, n, ag, ah, br, bs, bt, ai, d int32
	var bu, bv, O, P, aj, ak, al, am, j, o, an, ao, e, ap, aq, ar int32
	var as, at, bw, au, bx, av, by, bz, aw, w, ax, bA, ay, bB, az, bC int32
	var bD, aA, aB, aC, aD, aE, aF, Q, bE, bF, p, R, aG, aH, aI, bG int32
	var bH, q, aJ, aK, S, aL, aM, aN, aO, aP, c, x, aQ, aR, k, aS int32
	var l, y, aT, aU, z, aV, aW, r, A, bI, bJ, bK, B, aX, aY, C int32
	var aZ, a0, a1, s int32
	var bL int64
	_, _ = a8, bK
	a2 = m.G0
	b = a2 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bL = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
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
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29060
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+106803, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a1 = m.G1
	Fn8882(m, a1+86966, 1023, a1+1770)
	a = m.M
	s = 0
f:
	m.G0 = b + 96
	return s
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29060
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+106803, b+32)
	a = m.M
	goto d
A:
	r = f + 2
	goto b
B:
	r = f + 3
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	if bh != 0 {
		goto C
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[231])))
	bk = m.Env.PyObject_HasAttrWithError(m, i, bj)
	a = m.M
	switch bk + 1 {
	case 0:
		c = 1024
		goto a
	case 1:
		goto D
	default:
	}
C:
	af = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[232])))
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[233])))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bp, N, bq)
	a = m.M
	if n == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		d = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	d = n
m:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G32
	if bu == bv {
		goto F
	}
	j = 0
	o = d
	an = b + 68
	ao = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	e = Fn8870(m, o, an, ao)
	a = m.M
	if j == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	at = 1027
	if e == 0 {
		c = at
		goto a
	}
	bw = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[234])))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if av == 0 {
		goto H
	}
	by = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, h, au, e)
	a = m.M
	aw = by
I:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw < 0 {
		goto J
	}
	if 1073741823 < w {
		goto o
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bA = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[235])))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if az == 0 {
		goto K
	}
	bC = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, h, ay, i)
	a = m.M
	aA = bC
L:
	if 0 <= aA {
		goto M
	}
	c = 1028
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		k = c
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		k = c
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = c
c:
	aS = m.G1
	Fn8882(m, aS+86966, k, aS+1770)
	a = m.M
	l = 0
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		s = l
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		s = l
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		s = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto f
q:
	Z = (2 - l2) & 3
	if Z == 0 {
		L = l2
		goto N
	}
	J = l2
	K = b + 80 + l2<<2
	aa = Z
O:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		r = J
		goto b
	}
	ab = J + 1
	ac = aa + -1
	if ac != 0 {
		J = ab
		K = K + 4
		aa = ac
		goto O
	}
	L = ab
N:
	if uint32(l2+1) < 3 {
		goto g
	}
	f = L
	g = b + 80 + L<<2
P:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		r = f
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto Q
	}
	r = f + 1
	goto b
x:
	I = 0
	a9 = m.G1
	ba = Fn9043(m, l3, U, b+64, I, b+80, l2, t, a9+87280, I)
	a = m.M
	if ba < I {
		goto d
	}
	goto q
k:
	if l2 != 2 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto g
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = 0
	a4 = m.G1
	a5 = Fn9043(m, l3, U, b+64, F, b+80, l2, t, a4+87280, F)
	a = m.M
	if a5 < F {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto l
Q:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto B
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto P
	}
	goto g
r:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	c = aO
	goto a
s:
	Q = 1025
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[236])))
	p = Fn9175(m, b+92, bF)
	a = m.M
	if p == 0 {
		c = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	q = Fn8870(m, bH, b+68, -2147483647)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if q == 0 {
		c = Q
		goto a
	}
	S = 0
	Fn8915(m, q, S, S, S)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		c = Q
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	aN = 1025
	if aM != 0 {
		c = aN
		goto a
	}
	aO = aN
	aP = q
	goto r
D:
	bl = m.G1
	v = m.Env.PyObject_Repr(m, i)
	a = m.M
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
		k = 1025
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[237])))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bo = m.G33
	if bn == bo {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
		goto s
	}
	ae = Fn9105(m, v, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	if ae != 0 {
		goto s
	}
	k = 1025
	goto c
E:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto v
	}
	br = m.G20
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ah, bs)
	a = m.M
	if bt != 0 {
		goto V
	}
	c = 1027
	goto a
v:
	ai = Fn8880(m, N)
	a = m.M
	if ai != 0 {
		d = ai
		goto m
	}
	c = 1027
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
W:
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
X:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	j = P
	o = O
	an = b + 64
	ao = 2
	goto G
H:
	bz = m.Env.PyObject_SetAttr(m, h, au, e)
	a = m.M
	aw = bz
	goto I
J:
	if 1073741823 < w {
		c = at
		goto a
	}
	aE = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	aF = 1027
	if aE != 0 {
		c = aF
		goto a
	}
	aO = aF
	aP = e
	goto r
K:
	bD = m.Env.PyObject_SetAttr(m, h, ay, i)
	a = m.M
	aA = bD
	goto L
M:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		l = aB
		goto p
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	l = aD
	goto p
}
func Fn9405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, a6, b, C, D, E, X, F, Y, G, Z, H, aa, I, ab, a7 int32
	var a8, ac, a9, ad, ba, ae, g, bb, J, bc, K, bd, L, be, k, af int32
	var N, O, ag, P, ah, Q, ai, R, aj, bf, ak, bg, al, h, bh, am int32
	var an, bi, bj, bk, d, ao, l, S, T, U, V, ap, bl, aq, ar, f int32
	var bm, bn, as, at, au, av, c, aw, ax, ay, az, aA, bo, n, bp, bq int32
	var aB, br, o, aC, aD, i, aE, aF, aG, aH, aI, aJ, e, p, aK, aL int32
	var q, aM, aN, r, aO, aP, s, aQ, aR, t, aS, aT, u, v, bs, bt int32
	var bu, w, aU, aV, x, aW, aX, y, aY, aZ, z, a0, a1, A, a2, a3 int32
	var a4, j int32
	var a5, bv, bw, bx, W int64
	_, _, _, _ = bh, bk, bm, bu
	B = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	C = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == B {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97901
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29060
	bh = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto A
	}
	am = h + 7696
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 4 {
		goto C
	}
	an = 5
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, h+106803, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a4 = m.G1
	Fn9226(m, a4+97896, 155, a4+3054)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 97901
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29060
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+106803, b+32)
	a = m.M
	goto f
a:
	ao = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[241])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[242])))
	if ap < 1 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bl != 28 {
		goto v
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[242]))) = ar
	f = *(*int32)(unsafe.Add(a, uint32(aq+989044+ar<<2)+1592))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(f))) = W
	bm = m.Env.PyObject_Init(m, f, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
J:
	bo = m.G2
	n = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[243])))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[245])))
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	o = Fn9389(m, bp, bo+5293, bq, c, aB, aB, br)
	a = m.M
	if o == 0 {
		i = c
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		e = o
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = c
		aJ = o
		goto w
	}
	e = o
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		j = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		j = e
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = e
	goto c
p:
	switch l2 + -4 {
	case 0:
		N = B
		goto x
	case 1:
		goto K
	default:
		goto z
	}
q:
	a7 = m.G1
	a8 = Fn9377(m, l3, l1+l2<<2, b+64, b+96, l2, D, a7+97901)
	a = m.M
	if a8 < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac != 0 {
		g = ac
		goto L
	}
	a9 = m.G14
	ad = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ad {
		goto M
	}
	ba = m.G14
	*(*int32)(unsafe.Add(a, uint32(ba))) = ad + 1
M:
	ae = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	g = ae
L:
	if 3 < uint32(l2) {
		d = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bb != 0 {
		goto N
	}
	u = l2
	goto d
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto q
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto r
t:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto s
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto t
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	goto u
N:
	J = l2 + 1
	if J == 4 {
		d = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if bc == 0 {
		u = J
		goto d
	}
	K = l2 + 2
	if K == 4 {
		d = g
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bd == 0 {
		u = K
		goto d
	}
	L = l2 + 3
	if L == 4 {
		d = g
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if be == 0 {
		u = L
		goto d
	}
	d = g
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if N != 0 {
		d = N
		goto a
	}
	bf = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto X
	}
	bg = m.G14
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak + 1
X:
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	d = al
	goto a
K:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	N = k
	goto x
A:
	am = h + 8377
	goto B
C:
	an = 4
	goto D
w:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	e = aJ
	goto e
k:
	aE = m.G1
	Fn9226(m, aE+97896, 155, aE+3054)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		e = 0
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = 0
	if aG != 0 {
		e = aH
		goto e
	}
	aI = i
	aJ = aH
	goto w
v:
	bn = *(*int32)(unsafe.Add(a, uint32(l)+152))
	as = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if as != 0 {
		c = as
		goto E
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		goto k
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
	goto k
}
func Fn9443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, aX, b, W, t, X, F, Y, G, Z, H, aa, aY, aZ, I, ab int32
	var J, ac, K, ad, u, a0, a1, a2, a3, a4, ae, af, L, N, a5, O int32
	var P, j, k, a6, a7, a8, a9, ag, ah, v, l, Q, R, ai, ba, aj int32
	var ak, n, bb, bc, al, am, an, ao, ap, c, aq, ar, bd, be, bf, bg int32
	var as, at, bh, au, S, bi, av, bj, bk, g, w, bl, aw, x, ax, T int32
	var ay, az, o, aA, bm, bn, aB, aC, aD, p, bo, bp, bq, br, d, bs int32
	var U, aE, q, aF, e, f, aG, i, h, aH, aI, y, aJ, aK, z, aL int32
	var aM, A, aN, aO, r, B, bt, bu, bv, C, aP, aQ, D, aR, aS, E int32
	var aT, aU, aV, s int32
	var bw, bx, aW int64
	_, _, _ = a2, bb, bv
	V = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == V {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 37624
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29060
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+106803, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	aV = m.G1
	Fn9226(m, aV+37606, 402, aV+3054)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 37624
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29060
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, B+106803, b+32)
	a = m.M
	goto c
y:
	r = k + 2
	goto b
z:
	r = k + 3
	goto b
A:
	r = l2 + N
	goto b
f:
	ah = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[249])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[250])))
	if ai < 1 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ba != 20 {
		goto p
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[250]))) = ak
	n = *(*int32)(unsafe.Add(a, uint32(aj+989044+ak<<2)+1700))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(n))) = aW
	bb = m.Env.PyObject_Init(m, n, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
D:
	bd = m.G26
	if l == bd {
		goto q
	}
	be = m.G14
	if l == be {
		goto q
	}
	bf = m.G5
	if l != bf {
		goto E
	}
q:
	bg = m.G26
	at = base.B2i32(l == bg)
F:
	if at == 0 {
		goto j
	}
	bh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[251])))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(S)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if av == 0 {
		goto G
	}
	bj = m.T0[av].(func(*base.Module, int32, int32) int32)(m, S, au)
	a = m.M
	g = bj
H:
	w = 406
	if g == 0 {
		e = c
		f = w
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = Fn9423(m, bl, g, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw == 0 {
		goto I
	}
	if 1073741823 < x {
		goto r
	}
	ax = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aB = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if aB != 0 {
		goto K
	}
	e = c
	f = 407
a:
	aG = m.G1
	Fn9226(m, aG+37606, f, aG+3054)
	a = m.M
	i = e
	h = 0
g:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		s = h
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		s = h
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = h
	goto e
u:
	ae = 3
	af = l2 & ae
	if af == ae {
		P = l2
		goto L
	}
	L = b + 80 + l2<<2
	N = 0
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a5 == 0 {
		goto A
	}
	O = N + 1
	if af^O != 3 {
		L = L + 4
		N = O
		goto M
	}
	P = l2 + O
L:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + P<<2
	k = P
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		r = k
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto O
	}
	r = k + 1
	goto b
v:
	a3 = m.G1
	a4 = Fn9377(m, l3, X, b+64, b+80, l2, t, a3+37624)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto u
m:
	if l2 != 3 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aY = m.G1
	aZ = Fn9377(m, l3, X, b+64, b+80, l2, t, aY+37624)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto n
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto o
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto z
	}
	ag = k + 4
	if ag != 3 {
		j = j + 16
		k = ag
		goto N
	}
	goto f
p:
	bc = *(*int32)(unsafe.Add(a, uint32(v)+152))
	al = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if al != 0 {
		c = al
		goto B
	}
	am = 402
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		e = an
		f = am
		goto a
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	e = ap
	f = am
	goto a
E:
	as = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= as {
		at = as
		goto F
	}
	e = c
	f = 405
	goto a
I:
	if 1073741823 < x {
		e = c
		f = w
		goto a
	}
	aF = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		e = c
		f = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = c
	f = w
	goto a
G:
	bk = m.Env.PyObject_GetAttr(m, S, au)
	a = m.M
	g = bk
	goto H
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	p = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[253])))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[246])))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[254])))
	br = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[255])))
	d = Fn9217(m, p+861516, 0, bo, c, bp, bq, br)
	a = m.M
	if d == 0 {
		e = c
		f = 409
		goto a
	}
	bs = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = U
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aE + 1
V:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= q {
		i = c
		h = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		i = c
		h = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		i = c
		h = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	h = d
	goto g
}
func Fn10243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, O, aT, B, C, P, D, Q, E, aU, aV, R, aW, u, S int32
	var F, aX, v, aY, aZ, a0, w, T, U, x, V, G, H, W, a1, y int32
	var X, o, a2, Y, c, a3, Z, a4, l, a5, aa, ab, ac, a6, a7, a8 int32
	var z, ad, ae, af, a9, n, ag, ah, ai, ba, bb, aj, bc, ak, bd, be int32
	var d, bf, p, bg, bh, I, bi, bj, bk, al, g, bl, bm, bn, bo, bp int32
	var J, am, an, bq, q, ao, ap, br, K, aq, bs, bt, bu, ar, bv, as int32
	var bw, bx, e, by, bz, bA, bB, at, r, s, au, av, aw, ax, ay, az int32
	var bC, bD, aA, aB, aC, bE, aD, bF, aE, bG, bH, f, aF, aG, bI, bJ int32
	var aH, aI, L, aJ, aK, aL, h, aM, N, aN, i, j, aO, aP, k, A int32
	var aQ, aR, t int32
	var bK int64
	_, _, _ = a0, a5, a8
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bK = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto h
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 55528
	a5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	aa = l + 7696
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if l2 < 1 {
		goto D
	}
	ab = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	if l2 < 1 {
		goto F
	}
	ac = l + 29060
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, l+106803, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	af = m.G1
	Fn10050(m, af+55503, 724, af+1036)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
p:
	ag = 727
	if n == 0 {
		h = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ba = m.G5
	if n == ba {
		goto H
	}
	bb = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[262])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ak == 0 {
		goto I
	}
	bd = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	d = bd
J:
	if d == 0 {
		h = ag
		goto a
	}
	bf = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[263])))
	bg = m.G5
	if p != bg {
		goto K
	}
	bh = m.G5
	if d != bh {
		goto d
	}
	q = 1
e:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if q == 0 {
		goto L
	}
H:
	br = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[261])))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		i = c
		j = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[261])))
	i = c
	j = bt
f:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		k = j
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		k = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = k
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = k
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		t = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = k
	goto c
M:
	a9 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	n = a9
	goto p
g:
	a2 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[260])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if Z == 0 {
		goto M
	}
	a4 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	n = a4
	goto p
m:
	switch l2 + -1 {
	case 0:
		G = 0
		goto s
	case 1:
		goto N
	default:
		goto A
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
n:
	E = 0
	aU = m.G1
	aV = Fn10151(m, l3, l1+l2<<2, b+56, E, b+72, l2, B, aU+55528, E)
	a = m.M
	if aV < E {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		F = R
		goto O
	}
	aW = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[259])))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	F = u
O:
	if l2 != 0 {
		o = F
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX != 0 {
		o = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 55528
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 107423
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+106803, b+32)
	a = m.M
	goto h
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto n
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto o
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	if G != 0 {
		o = G
		goto g
	}
	a1 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[259])))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	o = y
	goto g
N:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	G = x
	goto s
B:
	aa = l + 8377
	goto C
D:
	ab = 1
	goto E
F:
	ac = l + 107423
	goto G
a:
	aM = m.G1
	Fn10050(m, aM+55503, h, aM+1036)
	a = m.M
	N = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == N {
		k = N
		goto j
	}
	i = aN
	j = N
	goto f
t:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aw == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, bD, b+56, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if aA != 0 {
		i = c
		j = aA
		goto f
	}
	h = 730
	goto a
k:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		h = s
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
	goto a
L:
	bu = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[265])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if as == 0 {
		goto X
	}
	bw = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	e = bw
Y:
	if e != 0 {
		goto Z
	}
	h = 729
	goto a
I:
	be = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	d = be
	goto J
aa:
	bq = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(bq != 0)
	goto e
d:
	al = 727
	g = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if g == 0 {
		r = d
		s = al
		goto k
	}
	bl = m.G26
	if g == bl {
		goto w
	}
	bm = m.G14
	if g == bm {
		goto w
	}
	bn = m.G5
	if g != bn {
		goto ab
	}
w:
	bo = m.G26
	J = base.B2i32(g == bo)
ac:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if 0 <= J {
		q = J
		goto e
	}
	r = d
	s = al
	goto k
K:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G25
	if I == bi {
		goto d
	}
	bj = m.G27
	if I != bj {
		goto ad
	}
	if d != p {
		goto d
	}
	q = 1
	goto e
ad:
	bk = m.G33
	if I != bk {
		goto d
	}
	if d != p {
		goto aa
	}
	q = 1
	goto e
ab:
	bp = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	J = bp
	goto ac
X:
	bx = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	e = bx
	goto Y
Z:
	by = m.G26
	if e == by {
		goto y
	}
	bz = m.G14
	if e == bz {
		goto y
	}
	bA = m.G5
	if e != bA {
		goto ae
	}
y:
	bB = m.G26
	aw = base.B2i32(e == bB)
	goto t
ae:
	at = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= at {
		aw = at
		goto t
	}
	r = e
	s = 729
	goto k
V:
	bE = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[260])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aE == 0 {
		goto af
	}
	bG = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	f = bG
ag:
	aF = 731
	if f == 0 {
		h = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aH = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	L = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		aK = L
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ
ai:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if aH != 0 {
		i = c
		j = aH
		goto f
	}
	h = aF
	goto a
af:
	bH = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	f = bH
	goto ag
}
func Fn10481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, af, bo, u, ag, N, ah, O, ai, bp, bq, P, aj, Q, ak int32
	var v, br, bs, bt, bu, bv, al, R, S, am, bw, an, ao, T, i, j int32
	var bx, by, bz, bA, ap, f, c, U, V, bB, aq, bC, bD, ar, w, as int32
	var at, au, av, aw, o, bE, ax, bF, bG, bH, ay, bI, bJ, az, bK, aA int32
	var aB, aC, aD, h, aE, aF, bL, bM, W, X, aG, aH, bN, x, y, p int32
	var Y, Z, g, aI, aJ, aa, d, e, bO, ab, aK, aL, aM, ac, aN, aO int32
	var aP, bP, z, A, B, aQ, aR, C, D, E, F, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, q, r, a1, a2, a3, ad, ae, a4, a5, a6, G, a7 int32
	var a8, a9, k, l, n, ba, bb, bc, bd, H, be, bf, I, bg, bh, s int32
	var J, bQ, bR, bS, K, bi, bj, L, bk, bl, bm, t int32
	var bT int64
	_, _, _ = bt, bH, bS
	bn = m.G0
	b = bn - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	bT = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	if l3 == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto q
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto r
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 79232
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 29060
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+106803, b+16)
	a = m.M
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bm = m.G1
	Fn10331(m, bm+79208, 565, bm+2132)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 79232
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 29060
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+106803, b+48)
	a = m.M
	goto b
E:
	s = i + 2
	goto a
F:
	s = i + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if bB&16 == U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ar = 0
	w = m.Env.PyObject_VectorcallMethod(m, bD, b+72, int32(-2147483646), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if w != 0 {
		goto I
	}
	ad = ar
	ae = 572
t:
	a4 = ad
	a5 = 0
	a6 = ae
J:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a9 = m.G1
	Fn10331(m, a9+79208, a6, a9+2132)
	a = m.M
	k = a4
	l = 0
	n = a5
u:
	if n == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if k == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		t = l
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		t = l
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		t = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	t = l
	goto d
v:
	al = (2 - l2) & 3
	if al == 0 {
		T = l2
		goto K
	}
	R = l2
	S = b + 88 + l2<<2
	am = al
L:
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if bw == 0 {
		s = R
		goto a
	}
	an = R + 1
	ao = am + -1
	if ao != 0 {
		R = an
		S = S + 4
		am = ao
		goto L
	}
	T = an
K:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = T
	j = b + 88 + T<<2
M:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx == 0 {
		s = i
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if by != 0 {
		goto N
	}
	s = i + 1
	goto a
B:
	bu = m.G1
	bv = Fn10423(m, l3, ag, b+72, b+88, l2, u, bu+79232)
	a = m.M
	if bv < 0 {
		goto b
	}
	goto v
q:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	goto e
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	bp = m.G1
	bq = Fn10423(m, l3, ag, b+72, b+88, l2, u, bp+79232)
	a = m.M
	if bq < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	goto r
N:
	bz = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bz == 0 {
		goto E
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bA == 0 {
		goto F
	}
	ap = i + 4
	if ap != 2 {
		i = ap
		j = j + 16
		goto M
	}
	goto e
f:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		k = q
		l = a1
		n = r
		goto u
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	k = q
	l = a3
	n = r
	goto u
w:
	q = aZ
	r = a0
	goto f
x:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aZ = aW
	a0 = aX
	goto w
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bE = m.G5
	if c != bE {
		goto S
	}
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 21168
	bF = m.G4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, ax+107063, b)
	a = m.M
	ay = 0
	C = ay
	D = ay
	E = 575
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	a4 = C
	a5 = D
	a6 = E
	goto J
I:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		q = au
		r = au
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	o = 0
	if aw == o {
		aW = o
		aX = o
		aY = w
		goto x
	}
	q = o
	r = o
	goto f
T:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		aZ = d
		a0 = e
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		q = d
		r = e
		goto f
	}
	aW = d
	aX = e
	aY = g
	goto x
S:
	bI = m.G9
	bJ = m.G1
	if V == bI {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[270])))
	bK = m.G10
	if V != bK {
		goto V
	}
U:
	aA = m.Env.PyDict_Size(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		p = c
		Y = aA
		Z = 1
		goto y
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + aC
	p = c
	Y = aA
	Z = aC
y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		g = p
		aI = Y
		aJ = Z
		goto z
	}
	ad = 0
	ae = 575
	goto t
z:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	d = aa
	e = aa
W:
	bO = Fn10459(m, g, aI, b+104, b+108, b+100, aJ)
	a = m.M
	switch bO + 1 {
	case 0:
		z = d
		A = e
		B = 575
		goto X
	case 1:
		goto T
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d == aM {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	bP = m.Env.PyObject_SetItem(m, f, ab, ac)
	a = m.M
	if aP <= bP {
		d = ac
		e = ab
		goto W
	}
	z = ac
	A = ab
	B = 576
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		C = z
		D = A
		E = B
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		C = z
		D = A
		E = B
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	C = z
	D = A
	E = B
	goto m
A:
	g = h
	aI = 0
	aJ = aD
	goto z
V:
	if az == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aD = 0
	h = m.Env.PyObject_VectorcallMethod(m, az, b+72, int32(-2147483647), aD)
	a = m.M
	if h != 0 {
		goto Z
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	ad = aE
	ae = 575
	goto t
g:
	p = x
	Y = y
	Z = 0
	goto y
Y:
	bN = m.Env.PyObject_GetIter(m, c)
	a = m.M
	x = bN
	y = 0
	goto g
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = m.G13
	if aF == bL {
		goto A
	}
	bM = m.G11
	if aF == bM {
		goto A
	}
	W = m.Env.PyObject_GetIter(m, h)
	a = m.M
	X = 0
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		x = W
		y = X
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		x = W
		y = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = W
	y = X
	goto g
}
func Fn12023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bt, u, b, bu, bv, aj, K, bw, bx, by, t, bz, v, ak, al, e int32
	var am, an, ao, ap, k, aq, bA, bB, ar, as, at, w, L, bC, au, N int32
	var O, P, av, aw, bD, bE, Q, ax, bF, ay, R, az, aA, aB, aC, aD int32
	var bG, bH, bI, bJ, bK, aE, c, x, aF, S, g, bL, bM, aG, bN, T int32
	var aH, U, aI, V, aJ, W, aK, aL, X, y, aM, aN, bO, aO, Y, bP int32
	var aP, bQ, aQ, bR, bS, bT, bU, f, z, A, bV, aR, Z, bW, aS, bX int32
	var bY, d, aT, bZ, b0, l, aa, aU, aV, aW, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, ab, aX, b9, aY, ac, aZ, a0, a1, a2, B, ad, a3, ca, a4 int32
	var ae, a5, cb, a6, C, a7, a8, a9, ba, cc, n, h, bb, bc, bd, be int32
	var bf, bg, bh, bi, D, af, bj, cd, bk, ag, bl, ce, bm, E, bn, bo int32
	var F, G, H, bp, i, j, ah, o, p, q, r, s, ai, cf, bq, I int32
	var J int32
	var cg, ch, br, bs int64
	var ci float64
	_ = bK
	bt = m.G0
	u = bt - 16
	m.G0 = u
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bu {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		J = 0
	}
g:
	m.G0 = u + 16
	return J
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11830(m, l0)
	a = m.M
	J = I
	goto g
b:
	Fn11778(m, s)
	a = m.M
	Fn11778(m, r)
	a = m.M
	Fn11778(m, o)
	a = m.M
	Fn11778(m, q)
	a = m.M
	ai = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cf == ai {
		I = ai
		goto d
	}
	bq = m.G1
	Fn12027(m)
	a = m.M
	Fn11819(m, bq+72553, p, bq+1278)
	a = m.M
	I = ai
	goto d
a:
	ah = 0
	o = ah
	p = i
	q = j
	r = ah
	s = ah
	goto b
e:
	bp = 0
	o = bp
	p = F
	q = G
	r = bp
	s = H
	goto b
l:
	i = 178
	j = 0
	goto a
m:
	S = aE
	g = aF
n:
	switch S {
	case 0:
		goto B
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aX {
		aY = ab
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = b9
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	S = 0
	goto n
D:
	bG = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	bH = m.G1
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+38511, u)
	a = m.M
	i = 172
	j = t
	goto a
A:
	if l2 == 0 {
		goto l
	}
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		I = aB
		goto d
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	I = aD
	goto d
z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	if l2 != 0 {
		goto E
	}
	F = 175
	G = aw
	H = av
	goto e
y:
	bv = m.G5
	if l2 == bv {
		goto F
	}
	aj = 161
	K = 0
	if l2 == K {
		i = aj
		j = K
		goto a
	}
	bw = m.G1
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.Env.PyErr_SetString(m, by, bw+38801)
	a = m.M
	i = aj
	j = K
	goto a
F:
	t = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = m.Env.PyObject_GetIter(m, bz)
	a = m.M
	if v == 0 {
		i = 171
		j = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	ak = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	if al == 0 {
		goto D
	}
	e = m.T0[al].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if e == 0 {
		Fn12025(m)
		a = m.M
		i = 172
		j = t
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = m.G11
	if aq == bA {
		goto I
	}
	bB = m.G13
	if aq != bB {
		goto J
	}
I:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if ar <= 1073741823 {
		goto K
	}
	N = k
	O = 0
	P = 0
q:
	aE = 0
	c = N
	x = O
	aF = P
	goto m
J:
	at = 173
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w == 0 {
		i = at
		j = t
		goto a
	}
	L = 0
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	if au == L {
		o = L
		p = at
		q = t
		r = L
		s = w
		goto b
	}
	N = w
	O = au
	P = -1
	goto q
K:
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
	as = 0
	N = k
	O = as
	P = as
	goto q
E:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		ay = Q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = bF
L:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	aE = 1
	c = av
	x = bE
	aF = bD
	goto m
M:
	S = 1
	g = X
	goto n
h:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bd = 0
	be = Fn12026(m, f, h)
	a = m.M
	if bd <= be {
		goto N
	}
	o = bd
	p = z
	q = h
	r = f
	s = c
	goto b
c:
	if n == 0 {
		o = d
		p = z
		q = A
		r = f
		s = c
		goto b
	}
	h = n
	goto h
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV != 0 {
		goto P
	}
	ba = a9
Q:
	cc = m.Env.PyLong_FromLong(m, ba+1)
	a = m.M
	n = cc
	goto c
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a3 {
		a4 = ad
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = ca
R:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = a4
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a5 {
		a6 = ae
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a5 + 1
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = cb
S:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = a6
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	J = B
	goto g
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	if x != 0 {
		goto U
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bL != bM {
		goto V
	}
	if aG <= g {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bN+g<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	if aH < 1073741824 {
		V = T
		aJ = aH
		goto u
	}
	W = T
v:
	aL = W
	X = g + 1
W:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	if y == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	bO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[271])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aP == 0 {
		goto X
	}
	bQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, Y, aO)
	a = m.M
	f = bQ
Y:
	z = 174
	A = 0
	if f == A {
		F = z
		G = A
		H = c
		goto e
	}
	bV = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[271])))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aS == 0 {
		goto Z
	}
	bX = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, Z, aR)
	a = m.M
	d = bX
aa:
	if d != 0 {
		goto ab
	}
	o = 0
	p = z
	q = A
	r = f
	s = c
	goto b
X:
	bU = m.Env.PyObject_GetAttr(m, Y, aO)
	a = m.M
	f = bU
	goto Y
ac:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto f
	}
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn11842(m, aQ, bS)
	a = m.M
	if bT != 0 {
		goto T
	}
	F = 173
	G = 0
	H = c
	goto e
U:
	aK = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aK == 0 {
		goto ac
	}
	aL = aK
	X = g
	goto W
u:
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
	W = V
	goto v
V:
	if aG <= g {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+g<<2+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		W = U
		goto v
	}
	V = U
	aJ = aI
	goto u
Z:
	bY = m.Env.PyObject_GetAttr(m, Z, aR)
	a = m.M
	d = bY
	goto aa
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = m.G27
	b0 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[272])))
	if aT != bZ {
		goto ad
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa&1 == 0 {
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		h = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aU + 1
	h = l
	goto h
ad:
	b6 = m.G25
	if aT != b6 {
		goto af
	}
	ci = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b7 = m.Env.PyFloat_FromDouble(m, base.F64_add(ci, float64(1)))
	a = m.M
	n = b7
	goto c
ae:
	aV = aa & 2
	aW = int32(uint32(aa) >> 3)
	if aW == 1 {
		goto O
	}
	if aW != 2 {
		goto ag
	}
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	br = cg<<30 | ch
	if aV != 0 {
		goto ah
	}
	bs = br
ai:
	b1 = m.Env.PyLong_FromLongLong(m, bs+1)
	a = m.M
	n = b1
	goto c
ag:
	b2 = m.G27
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	n = b5
	goto c
ah:
	bs = 0 - br
	goto ai
af:
	b8 = m.Env.PyNumber_Add(m, d, l)
	a = m.M
	n = b8
	goto c
P:
	ba = 0 - a9
	goto Q
N:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if be == 0 {
		goto M
	}
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		F = 175
		G = 0
		H = c
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bj {
		bk = af
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bj + 1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bk = cd
aj:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bk
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bl {
		bm = ag
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl + 1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = ce
ak:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = D
	goto g
}
func Fn12035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, L, aV, s, N, A, O, B, P, aW, aX, C, Q, D, R int32
	var t, aY, aZ, a0, a1, a2, S, E, F, T, a3, U, V, G, n, o int32
	var a4, a5, a6, a7, W, a8, c, d, X, Y, a9, ba, bb, bc, Z, H int32
	var aa, k, l, ab, bd, be, ac, I, bf, ad, ae, bg, bh, bi, bj, bk int32
	var bl, bm, bn, af, ag, bo, e, h, ah, ai, aj, ak, al, am, bp, bq int32
	var f, an, J, ao, ap, aq, ar, as, at, br, au, av, u, K, aw, g int32
	var ax, ay, p, az, aA, aB, aC, aD, aE, aF, aG, aH, j, aI, i, v int32
	var aJ, aK, w, aL, aM, q, x, bs, bt, bu, y, aN, aO, z, aP, aQ int32
	var aR, r int32
	var bv, bw, bx, aS, aT int64
	var by, bz float64
	_, _ = a0, bu
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bv = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto m
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 17782
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29060
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+106803, b)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aR = m.G1
	Fn11819(m, aR+17772, 181, aR+1278)
	a = m.M
	r = 0
g:
	m.G0 = b + 80
	return r
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 17782
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29060
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+106803, b+32)
	a = m.M
	goto e
A:
	q = n + 2
	goto c
B:
	q = n + 3
	goto c
h:
	a8 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[275])))
	if d == X {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G27
	if Y != a9 {
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = ba & 1
o:
	if H == 0 {
		goto E
	}
C:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		i = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
	i = c
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		r = i
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		r = i
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		r = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = i
	goto g
p:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto F
	}
	E = l2
	F = b + 72 + l2<<2
	T = S
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a3 == 0 {
		q = E
		goto c
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto G
	}
	G = U
F:
	if uint32(l2+1) < 3 {
		goto h
	}
	n = G
	o = b + 72 + G<<2
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a4 == 0 {
		q = n
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if a5 != 0 {
		goto I
	}
	q = n + 1
	goto c
x:
	a1 = m.G1
	a2 = Fn12005(m, l3, N, b+56, b+72, l2, s, a1+17782)
	a = m.M
	if a2 < 0 {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aW = m.G1
	aX = Fn12005(m, l3, N, b+56, b+72, l2, s, aW+17782)
	a = m.M
	if aX < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto n
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a6 == 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if a7 == 0 {
		goto B
	}
	W = n + 4
	if W != 2 {
		n = W
		o = o + 16
		goto H
	}
	goto h
a:
	aI = m.G1
	Fn11819(m, aI+17772, j, aI+1278)
	a = m.M
	i = 0
	goto b
E:
	k = 194
	l = m.Env.PyNumber_Invert(m, d)
	a = m.M
	if l == 0 {
		j = k
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G27
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[272])))
	if ab != bd {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I&1 == 0 {
		goto O
	}
	bf = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = bf
d:
	if e == 0 {
		goto q
	}
	h = Fn12036(m, l, e)
	a = m.M
	if h == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	f = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto k
	}
	J = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		ap = J
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if f == 0 {
		j = k
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
R:
	as = Fn12037(m, f, c)
	a = m.M
	if as < 0 {
		goto S
	}
	if as == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
U:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	u = f
	K = br
V:
	if 1073741823 < K {
		g = u
		goto l
	}
	aw = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		g = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
l:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p <= 1073741823 {
		goto W
	}
	i = g
	goto b
D:
	bb = m.G25
	if Y == bb {
		by = *(*float64)(unsafe.Add(a, uint32(d)+8))
		H = base.F64_eq(by, float64(0))
		goto o
	}
	bc = m.Env.PyObject_RichCompare(m, d, X, int32(2))
	a = m.M
	Z = Fn12034(m, bc)
	a = m.M
	if Z < 0 {
		j = 192
		goto a
	}
	H = Z
	goto o
X:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad != 0 {
		goto Y
	}
	ag = af
Z:
	bo = m.Env.PyLong_FromLong(m, ag+-1)
	a = m.M
	e = bo
	goto d
N:
	bl = m.G25
	if ab != bl {
		goto aa
	}
	bz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bm = m.Env.PyFloat_FromDouble(m, base.F64_add(bz, float64(-1)))
	a = m.M
	e = bm
	goto d
O:
	ad = I & 2
	ae = int32(uint32(I) >> 3)
	if ae == 1 {
		goto X
	}
	if ae != 2 {
		goto ab
	}
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aS = bw<<30 | bx
	if ad != 0 {
		goto ac
	}
	aT = aS
ad:
	bg = m.Env.PyLong_FromLongLong(m, aT+-1)
	a = m.M
	e = bg
	goto d
ab:
	bh = m.G27
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	e = bk
	goto d
ac:
	aT = 0 - aS
	goto ad
aa:
	bn = m.Env.PyNumber_Subtract(m, d, ac)
	a = m.M
	e = bn
	goto d
Y:
	ag = 0 - af
	goto Z
u:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	j = k
	goto a
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if e == 0 {
		j = k
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		j = k
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		j = k
		goto a
	}
	aH = e
	goto u
S:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		j = k
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aH = c
		goto u
	}
	j = k
	goto a
T:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(au <= 1073741823) {
		g = c
		goto l
	}
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	u = c
	K = av
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	if p == 1073741823 {
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = g
	goto b
}
