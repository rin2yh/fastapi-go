//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p101"
	"unsafe"
)

func Fn642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a0, b, V, D, E, W, F, X, G, Y, H, a1, a2, Z, a3 int32
	var aa, a4, ab, p, a5, I, a6, q, ac, J, K, ad, L, ae, a7, af int32
	var a8, ag, i, a9, ah, ai, ba, bb, bc, j, d, aj, bd, ak, be, N int32
	var bf, k, al, am, bg, bh, bi, an, e, bj, bk, O, P, ao, ap, aq int32
	var ar, l, as, h, at, c, au, av, aw, ax, ay, az, bl, n, bm, aA int32
	var aB, Q, bn, f, aC, bo, bp, aD, aE, aF, aG, aH, R, aI, r, s int32
	var t, aJ, S, aK, bq, T, u, U, aL, g, v, aM, aN, w, aO, aP int32
	var x, aQ, aR, aS, y, br, bs, bt, z, aT, aU, A, aV, aW, B, aX int32
	var aY, aZ, o int32
	var bu, bv int64
	_, _, _ = a9, bc, bt
	C = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 115330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30796
	a9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	ah = i + 6360
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto D
	}
	ai = 3
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, i+124823, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aZ = m.G1
	Fn389(m, aZ+115311, 1304, aZ+2451)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 115330
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+124823, b+32)
	a = m.M
	goto e
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
F:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, be, N, bf)
	a = m.M
	if k == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		e = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	e = k
r:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = m.G43
	if bj == bk {
		goto H
	}
	l = e
	as = b + 68
	h = 0
	at = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn400(m, l, as, at)
	a = m.M
	if h == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if c != 0 {
		goto J
	}
	s = d
	t = 1306
i:
	aJ = m.G1
	Fn389(m, aJ+115311, t, aJ+2451)
	a = m.M
	S = s
	aK = 0
K:
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	T = S
	u = aK
	U = bq
L:
	if 1073741823 < U {
		g = u
		goto j
	}
	aL = U + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aL
	if aL != 0 {
		g = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	g = u
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		o = g
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		o = g
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = g
	goto c
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto t
	case 1:
		goto M
	default:
		goto A
	}
n:
	H = 0
	a1 = m.G1
	a2 = Fn526(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a1+115330, H)
	a = m.M
	if a2 < H {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z != 0 {
		p = Z
		goto N
	}
	a3 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < aa {
		goto O
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = aa + 1
O:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	p = ab
N:
	if 1 < uint32(l2) {
		j = p
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a5 == 0 {
		aS = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		j = p
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if a6 == 0 {
		aS = I
		goto q
	}
	j = p
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		j = J
		goto a
	}
	a7 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < af {
		goto U
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = af + 1
U:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	j = ag
	goto a
M:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	J = q
	goto t
B:
	ah = i + 7330
	goto C
D:
	ai = 2
	goto E
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto u
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, am, bh)
	a = m.M
	if bi != 0 {
		goto W
	}
	s = d
	t = 1306
	goto i
u:
	an = Fn411(m, N)
	a = m.M
	if an != 0 {
		e = an
		goto r
	}
	s = d
	t = 1306
	goto i
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
H:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	l = O
	as = b + 64
	h = P
	at = 2
	goto I
J:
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
	bl = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if c != bm {
		goto Z
	}
	if n <= 1073741823 {
		goto aa
	}
	g = c
	goto j
Z:
	if 1073741823 < n {
		Q = n
		goto ab
	}
	aB = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	Q = aB
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	if f == 0 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
ad:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	aD = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), f)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if aD == 0 {
		goto ae
	}
	S = c
	aK = aD
	goto K
aa:
	aA = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	T = c
	u = c
	U = aA
	goto L
d:
	s = c
	t = r
	goto i
ac:
	R = 1310
	if 1073741823 < Q {
		r = R
		goto d
	}
	aI = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		r = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = R
	goto d
ae:
	r = 1310
	goto d
}
func Fn653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a0, b, V, D, E, W, F, X, G, Y, H, a1, a2, Z, a3 int32
	var aa, a4, ab, p, a5, I, a6, q, ac, J, K, ad, L, ae, a7, af int32
	var a8, ag, i, a9, ah, ai, ba, bb, bc, j, d, aj, bd, ak, be, N int32
	var bf, k, al, am, bg, bh, bi, an, e, bj, bk, O, P, ao, ap, aq int32
	var ar, l, as, h, at, c, au, av, aw, ax, ay, az, bl, n, bm, aA int32
	var aB, Q, bn, f, aC, bo, bp, aD, aE, aF, aG, aH, R, aI, r, s int32
	var t, aJ, S, aK, bq, T, u, U, aL, g, v, aM, aN, w, aO, aP int32
	var x, aQ, aR, aS, y, br, bs, bt, z, aT, aU, A, aV, aW, B, aX int32
	var aY, aZ, o int32
	var bu, bv int64
	_, _, _ = a9, bc, bt
	C = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 95946
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30796
	a9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	ah = i + 6360
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto D
	}
	ai = 3
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, i+124823, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aZ = m.G1
	Fn389(m, aZ+95889, 1466, aZ+2451)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 95946
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+124823, b+32)
	a = m.M
	goto e
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
F:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, be, N, bf)
	a = m.M
	if k == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		e = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	e = k
r:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = m.G43
	if bj == bk {
		goto H
	}
	l = e
	as = b + 68
	h = 0
	at = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn400(m, l, as, at)
	a = m.M
	if h == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if c != 0 {
		goto J
	}
	s = d
	t = 1468
i:
	aJ = m.G1
	Fn389(m, aJ+95889, t, aJ+2451)
	a = m.M
	S = s
	aK = 0
K:
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	T = S
	u = aK
	U = bq
L:
	if 1073741823 < U {
		g = u
		goto j
	}
	aL = U + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aL
	if aL != 0 {
		g = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	g = u
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		o = g
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		o = g
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = g
	goto c
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto t
	case 1:
		goto M
	default:
		goto A
	}
n:
	H = 0
	a1 = m.G1
	a2 = Fn526(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a1+95946, H)
	a = m.M
	if a2 < H {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z != 0 {
		p = Z
		goto N
	}
	a3 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < aa {
		goto O
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = aa + 1
O:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	p = ab
N:
	if 1 < uint32(l2) {
		j = p
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a5 == 0 {
		aS = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		j = p
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if a6 == 0 {
		aS = I
		goto q
	}
	j = p
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		j = J
		goto a
	}
	a7 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < af {
		goto U
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = af + 1
U:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	j = ag
	goto a
M:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	J = q
	goto t
B:
	ah = i + 7330
	goto C
D:
	ai = 2
	goto E
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto u
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, am, bh)
	a = m.M
	if bi != 0 {
		goto W
	}
	s = d
	t = 1468
	goto i
u:
	an = Fn411(m, N)
	a = m.M
	if an != 0 {
		e = an
		goto r
	}
	s = d
	t = 1468
	goto i
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
H:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	l = O
	as = b + 64
	h = P
	at = 2
	goto I
J:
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
	bl = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if c != bm {
		goto Z
	}
	if n <= 1073741823 {
		goto aa
	}
	g = c
	goto j
Z:
	if 1073741823 < n {
		Q = n
		goto ab
	}
	aB = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	Q = aB
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	if f == 0 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
ad:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[7])))
	aD = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), f)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if aD == 0 {
		goto ae
	}
	S = c
	aK = aD
	goto K
aa:
	aA = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	T = c
	u = c
	U = aA
	goto L
d:
	s = c
	t = r
	goto i
ac:
	R = 1471
	if 1073741823 < Q {
		r = R
		goto d
	}
	aI = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		r = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = R
	goto d
ae:
	r = 1471
	goto d
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a0, b, V, D, E, W, F, X, G, Y, H, a1, a2, Z, a3 int32
	var aa, a4, ab, p, a5, I, a6, q, ac, J, K, ad, L, ae, a7, af int32
	var a8, ag, i, a9, ah, ai, ba, bb, bc, j, d, aj, bd, ak, be, N int32
	var bf, k, al, am, bg, bh, bi, an, e, bj, bk, O, P, ao, ap, aq int32
	var ar, l, as, h, at, c, au, av, aw, ax, ay, az, bl, n, bm, aA int32
	var aB, Q, bn, f, aC, bo, bp, aD, aE, aF, aG, aH, R, aI, r, s int32
	var t, aJ, S, aK, bq, T, u, U, aL, g, v, aM, aN, w, aO, aP int32
	var x, aQ, aR, aS, y, br, bs, bt, z, aT, aU, A, aV, aW, B, aX int32
	var aY, aZ, o int32
	var bu, bv int64
	_, _, _ = a9, bc, bt
	C = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 115085
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30796
	a9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	ah = i + 6360
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto D
	}
	ai = 3
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, i+124823, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aZ = m.G1
	Fn389(m, aZ+115066, 1509, aZ+2451)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 115085
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+124823, b+32)
	a = m.M
	goto e
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
F:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, be, N, bf)
	a = m.M
	if k == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		e = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	e = k
r:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = m.G43
	if bj == bk {
		goto H
	}
	l = e
	as = b + 68
	h = 0
	at = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn400(m, l, as, at)
	a = m.M
	if h == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if c != 0 {
		goto J
	}
	s = d
	t = 1511
i:
	aJ = m.G1
	Fn389(m, aJ+115066, t, aJ+2451)
	a = m.M
	S = s
	aK = 0
K:
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	T = S
	u = aK
	U = bq
L:
	if 1073741823 < U {
		g = u
		goto j
	}
	aL = U + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aL
	if aL != 0 {
		g = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	g = u
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		o = g
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		o = g
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = g
	goto c
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto t
	case 1:
		goto M
	default:
		goto A
	}
n:
	H = 0
	a1 = m.G1
	a2 = Fn526(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a1+115085, H)
	a = m.M
	if a2 < H {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z != 0 {
		p = Z
		goto N
	}
	a3 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < aa {
		goto O
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = aa + 1
O:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	p = ab
N:
	if 1 < uint32(l2) {
		j = p
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a5 == 0 {
		aS = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		j = p
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if a6 == 0 {
		aS = I
		goto q
	}
	j = p
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		j = J
		goto a
	}
	a7 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < af {
		goto U
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = af + 1
U:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	j = ag
	goto a
M:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	J = q
	goto t
B:
	ah = i + 7330
	goto C
D:
	ai = 2
	goto E
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto u
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, am, bh)
	a = m.M
	if bi != 0 {
		goto W
	}
	s = d
	t = 1511
	goto i
u:
	an = Fn411(m, N)
	a = m.M
	if an != 0 {
		e = an
		goto r
	}
	s = d
	t = 1511
	goto i
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
H:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	l = O
	as = b + 64
	h = P
	at = 2
	goto I
J:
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
	bl = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if c != bm {
		goto Z
	}
	if n <= 1073741823 {
		goto aa
	}
	g = c
	goto j
Z:
	if 1073741823 < n {
		Q = n
		goto ab
	}
	aB = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	Q = aB
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	if f == 0 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
ad:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[8])))
	aD = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), f)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if aD == 0 {
		goto ae
	}
	S = c
	aK = aD
	goto K
aa:
	aA = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	T = c
	u = c
	U = aA
	goto L
d:
	s = c
	t = r
	goto i
ac:
	R = 1514
	if 1073741823 < Q {
		r = R
		goto d
	}
	aI = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		r = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = R
	goto d
ae:
	r = 1514
	goto d
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a0, b, V, D, E, W, F, X, G, Y, H, a1, a2, Z, a3 int32
	var aa, a4, ab, p, a5, I, a6, q, ac, J, K, ad, L, ae, a7, af int32
	var a8, ag, i, a9, ah, ai, ba, bb, bc, j, d, aj, bd, ak, be, N int32
	var bf, k, al, am, bg, bh, bi, an, e, bj, bk, O, P, ao, ap, aq int32
	var ar, l, as, h, at, c, au, av, aw, ax, ay, az, bl, n, bm, aA int32
	var aB, Q, bn, f, aC, bo, bp, aD, aE, aF, aG, aH, R, aI, r, s int32
	var t, aJ, S, aK, bq, T, u, U, aL, g, v, aM, aN, w, aO, aP int32
	var x, aQ, aR, aS, y, br, bs, bt, z, aT, aU, A, aV, aW, B, aX int32
	var aY, aZ, o int32
	var bu, bv int64
	_, _, _ = a9, bc, bt
	C = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 115146
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30796
	a9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	ah = i + 6360
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto D
	}
	ai = 3
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, i+124823, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aZ = m.G1
	Fn389(m, aZ+115127, 1543, aZ+2451)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 115146
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+124823, b+32)
	a = m.M
	goto e
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
F:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, be, N, bf)
	a = m.M
	if k == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		e = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	e = k
r:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = m.G43
	if bj == bk {
		goto H
	}
	l = e
	as = b + 68
	h = 0
	at = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn400(m, l, as, at)
	a = m.M
	if h == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if c != 0 {
		goto J
	}
	s = d
	t = 1545
i:
	aJ = m.G1
	Fn389(m, aJ+115127, t, aJ+2451)
	a = m.M
	S = s
	aK = 0
K:
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	T = S
	u = aK
	U = bq
L:
	if 1073741823 < U {
		g = u
		goto j
	}
	aL = U + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aL
	if aL != 0 {
		g = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	g = u
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		o = g
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		o = g
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = g
	goto c
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto t
	case 1:
		goto M
	default:
		goto A
	}
n:
	H = 0
	a1 = m.G1
	a2 = Fn526(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a1+115146, H)
	a = m.M
	if a2 < H {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z != 0 {
		p = Z
		goto N
	}
	a3 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < aa {
		goto O
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = aa + 1
O:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	p = ab
N:
	if 1 < uint32(l2) {
		j = p
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a5 == 0 {
		aS = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		j = p
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if a6 == 0 {
		aS = I
		goto q
	}
	j = p
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		j = J
		goto a
	}
	a7 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < af {
		goto U
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = af + 1
U:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	j = ag
	goto a
M:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	J = q
	goto t
B:
	ah = i + 7330
	goto C
D:
	ai = 2
	goto E
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto u
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, am, bh)
	a = m.M
	if bi != 0 {
		goto W
	}
	s = d
	t = 1545
	goto i
u:
	an = Fn411(m, N)
	a = m.M
	if an != 0 {
		e = an
		goto r
	}
	s = d
	t = 1545
	goto i
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
H:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	l = O
	as = b + 64
	h = P
	at = 2
	goto I
J:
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
	bl = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if c != bm {
		goto Z
	}
	if n <= 1073741823 {
		goto aa
	}
	g = c
	goto j
Z:
	if 1073741823 < n {
		Q = n
		goto ab
	}
	aB = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	Q = aB
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	if f == 0 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
ad:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[9])))
	aD = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), f)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if aD == 0 {
		goto ae
	}
	S = c
	aK = aD
	goto K
aa:
	aA = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	T = c
	u = c
	U = aA
	goto L
d:
	s = c
	t = r
	goto i
ac:
	R = 1548
	if 1073741823 < Q {
		r = R
		goto d
	}
	aI = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		r = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = R
	goto d
ae:
	r = 1548
	goto d
}
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a0, b, V, D, E, W, F, X, G, Y, H, a1, a2, Z, a3 int32
	var aa, a4, ab, p, a5, I, a6, q, ac, J, K, ad, L, ae, a7, af int32
	var a8, ag, i, a9, ah, ai, ba, bb, bc, j, d, aj, bd, ak, be, N int32
	var bf, k, al, am, bg, bh, bi, an, e, bj, bk, O, P, ao, ap, aq int32
	var ar, l, as, h, at, c, au, av, aw, ax, ay, az, bl, n, bm, aA int32
	var aB, Q, bn, f, aC, bo, bp, aD, aE, aF, aG, aH, R, aI, r, s int32
	var t, aJ, S, aK, bq, T, u, U, aL, g, v, aM, aN, w, aO, aP int32
	var x, aQ, aR, aS, y, br, bs, bt, z, aT, aU, A, aV, aW, B, aX int32
	var aY, aZ, o int32
	var bu, bv int64
	_, _, _ = a9, bc, bt
	C = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 95843
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30796
	a9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	ah = i + 6360
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto D
	}
	ai = 3
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, i+124823, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aZ = m.G1
	Fn389(m, aZ+95824, 1655, aZ+2451)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 95843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+124823, b+32)
	a = m.M
	goto e
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
F:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, be, N, bf)
	a = m.M
	if k == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		e = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	e = k
r:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = m.G43
	if bj == bk {
		goto H
	}
	l = e
	as = b + 68
	h = 0
	at = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn400(m, l, as, at)
	a = m.M
	if h == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if c != 0 {
		goto J
	}
	s = d
	t = 1657
i:
	aJ = m.G1
	Fn389(m, aJ+95824, t, aJ+2451)
	a = m.M
	S = s
	aK = 0
K:
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	T = S
	u = aK
	U = bq
L:
	if 1073741823 < U {
		g = u
		goto j
	}
	aL = U + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aL
	if aL != 0 {
		g = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	g = u
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		o = g
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		o = g
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = g
	goto c
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto t
	case 1:
		goto M
	default:
		goto A
	}
n:
	H = 0
	a1 = m.G1
	a2 = Fn526(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a1+95843, H)
	a = m.M
	if a2 < H {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z != 0 {
		p = Z
		goto N
	}
	a3 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < aa {
		goto O
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = aa + 1
O:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	p = ab
N:
	if 1 < uint32(l2) {
		j = p
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a5 == 0 {
		aS = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		j = p
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if a6 == 0 {
		aS = I
		goto q
	}
	j = p
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		j = J
		goto a
	}
	a7 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < af {
		goto U
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = af + 1
U:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	j = ag
	goto a
M:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	J = q
	goto t
B:
	ah = i + 7330
	goto C
D:
	ai = 2
	goto E
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto u
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, am, bh)
	a = m.M
	if bi != 0 {
		goto W
	}
	s = d
	t = 1657
	goto i
u:
	an = Fn411(m, N)
	a = m.M
	if an != 0 {
		e = an
		goto r
	}
	s = d
	t = 1657
	goto i
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
H:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	l = O
	as = b + 64
	h = P
	at = 2
	goto I
J:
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
	bl = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if c != bm {
		goto Z
	}
	if n <= 1073741823 {
		goto aa
	}
	g = c
	goto j
Z:
	if 1073741823 < n {
		Q = n
		goto ab
	}
	aB = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	Q = aB
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	if f == 0 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
ad:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[10])))
	aD = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), f)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if aD == 0 {
		goto ae
	}
	S = c
	aK = aD
	goto K
aa:
	aA = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	T = c
	u = c
	U = aA
	goto L
d:
	s = c
	t = r
	goto i
ac:
	R = 1660
	if 1073741823 < Q {
		r = R
		goto d
	}
	aI = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		r = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = R
	goto d
ae:
	r = 1660
	goto d
}
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, z, a1, n, S, A, T, B, U, C, V, D, W, E, a2 int32
	var a3, F, X, G, Y, H, Z, I, aa, o, a4, a5, a6, J, a7, a8 int32
	var ab, ac, K, ad, L, a9, ae, af, N, d, e, ba, bb, bc, bd, ag int32
	var ah, ai, O, be, P, bf, i, aj, ak, bg, bh, bi, al, c, bj, am int32
	var bk, an, bl, bm, f, bn, bo, Q, R, ao, ap, aq, ar, j, as, g int32
	var at, p, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var h, q, aI, aJ, r, aK, aL, s, aM, aN, t, aO, aP, k, u, bp int32
	var bq, br, v, aQ, aR, w, aS, aT, x, aU, aV, y, aW, aX, aY, l int32
	var aZ, bs, bt int64
	_, _ = a6, br
	a0 = m.G0
	b = a0 - 112
	m.G0 = b
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	z = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	bs = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto n
	}
	S = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 99865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30796
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, o+124823, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	aY = m.G1
	Fn389(m, aY+99399, 3947, aY+2451)
	a = m.M
	l = 0
e:
	m.G0 = b + 112
	return l
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 99865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+124823, b+32)
	a = m.M
	goto c
B:
	k = e + 2
	goto b
C:
	k = e + 3
	goto b
f:
	ai = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	be = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	bf = *(*int32)(unsafe.Add(a, uint32(P)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, be, P, bf)
	a = m.M
	if i == 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		c = i
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	c = i
r:
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[15])))
	bk = *(*int32)(unsafe.Add(a, uint32(O)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if an == 0 {
		goto E
	}
	bl = m.T0[an].(func(*base.Module, int32, int32) int32)(m, O, am)
	a = m.M
	f = bl
F:
	if f == 0 {
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G43
	if bn == bo {
		goto H
	}
	j = c
	as = b + 68
	g = 0
	at = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	p = Fn400(m, j, as, at)
	a = m.M
	if g == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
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
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if p == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		h = aC
		goto v
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	h = aE
v:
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = h
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		l = h
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = h
	goto e
w:
	ab = 0
	ac = (ab - l2) & 3
	if ac == ab {
		N = l2
		goto J
	}
	K = b + 96 + l2<<2
	ad = ac
	L = l2
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		k = L
		goto b
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		K = K + 4
		ad = af
		L = ae
		goto K
	}
	N = ae
J:
	if uint32(l2+-1) < 3 {
		goto f
	}
	d = b + 96 + N<<2
	e = N
L:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba == 0 {
		k = e
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bb != 0 {
		goto M
	}
	k = e + 1
	goto b
y:
	J = 0
	a7 = m.G1
	a8 = Fn526(m, l3, S, b+64, J, b+96, l2, n, a7+99865, J)
	a = m.M
	if a8 < J {
		goto c
	}
	goto w
n:
	if l2 != 4 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto f
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	a2 = m.G1
	a3 = Fn526(m, l3, S, b+64, E, b+96, l2, n, a2+99865, E)
	a = m.M
	if a3 < E {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto w
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
M:
	bc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bc == 0 {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bd == 0 {
		goto C
	}
	ag = 4
	ah = e + ag
	if ah != ag {
		d = d + 16
		e = ah
		goto L
	}
	goto f
a:
	aH = m.G1
	Fn389(m, aH+99399, 3948, aH+2451)
	a = m.M
	h = 0
	goto v
D:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto V
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ak, bh)
	a = m.M
	if bi == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	al = Fn411(m, P)
	a = m.M
	if al == 0 {
		goto a
	}
	c = al
	goto r
E:
	bm = m.Env.PyObject_GetAttr(m, O, am)
	a = m.M
	f = bm
	goto F
G:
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
H:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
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
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	j = Q
	as = b + 64
	g = R
	at = 2
	goto I
}
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, be, b, S, T, c, bf, J, K, U, V, W, bg, X, bh, h int32
	var Y, Z, aa, ab, ac, ad, ae, af, y, ag, l, ah, bi, bj, bk, bl int32
	var z, bm, bn, bo, ai, aj, ak, al, am, A, j, bp, an, ao, ap, aq int32
	var ar, as, bq, B, at, au, av, u, aw, ax, d, ay, br, bs, az, aA int32
	var aB, C, bt, aC, L, e, D, g, i, bu, bv, aD, bw, N, aE, O int32
	var aF, P, aG, Q, aH, aI, bx, by, bz, aJ, aK, aL, aM, aN, k, E int32
	var aO, aP, bA, aQ, bB, aR, bC, bD, f, aS, aT, bE, bF, F, aU, R int32
	var aV, aW, aX, aY, aZ, n, o, p, a0, a1, q, r, s, a2, t, v int32
	var w, a3, a4, a5, a6, G, a7, a8, a9, ba, H, bG, bH, bI, bb, bc int32
	var bd, x int32
	var bJ int64
	_, _ = bo, bI
	I = 0
	be = m.G0
	b = be - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	S = 1
	if S < l2 {
		goto A
	}
	T = S
B:
	c = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if c == 0 {
		x = I
		goto c
	}
	bf = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto n
	}
	if l2 == 0 {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = U + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
C:
	V = 1
	if l2 < V {
		goto E
	}
	W = V
F:
	bg = m.G1
	X = 0
	bh = Fn526(m, l3, l1+l2<<2, b+56, 0, b+52, W, J, bg+26886, X)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bh < X {
		goto G
	}
	if 0 < l2 {
		l = h
		goto g
	}
	Y = (1 - l2) & 7
	if Y == 0 {
		ad = l2
		goto H
	}
	Z = l2
	aa = Y
I:
	if h == 0 {
		goto o
	}
	ab = Z + 1
	ac = aa + -1
	if ac != 0 {
		Z = ab
		aa = ac
		goto I
	}
	ad = ab
H:
	if uint32(l2+6) < 7 {
		l = h
		goto g
	}
	ae = ad + -1
J:
	if h == 0 {
		goto o
	}
	af = ae + 8
	if af != 0 {
		ae = af
		goto J
	}
	l = h
g:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
K:
	bi = m.G31
	if c == bi {
		goto p
	}
	bj = m.G30
	if c == bj {
		goto p
	}
	bk = m.G5
	if c != bk {
		goto L
	}
p:
	bl = m.G31
	am = base.B2i32(c == bl)
M:
	if am == 0 {
		d = c
		goto d
	}
	A = 0
	j = Fn540(m, c, A, A)
	a = m.M
	if j == A {
		aq = A
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bp)+84))
	if an&67108864 != 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if an&33554432 != 0 {
		goto e
	}
	d = c
d:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G20
	if ay == br {
		goto O
	}
	bs = m.G21
	if ay != bs {
		goto P
	}
O:
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		L = az
		e = d
		D = az
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
	aB = 0
	L = aB
	e = d
	D = aB
s:
	g = 0
	i = L
h:
	if D != 0 {
		goto Q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G20
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bu != bv {
		goto R
	}
	if aD <= i {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bw+i<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if aE < 1073741824 {
		P = N
		aG = aE
		goto t
	}
	Q = N
u:
	k = Q
	E = i + 1
S:
	if g == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	bA = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[17])))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aR == 0 {
		goto T
	}
	bC = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, l, aQ)
	a = m.M
	f = bC
U:
	aS = 4143
	if f != 0 {
		goto V
	}
	n = k
	o = e
	p = aS
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		q = n
		r = d
		s = p
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		q = n
		r = d
		s = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = n
	r = d
	s = p
b:
	a2 = m.G1
	Fn389(m, a2+26867, s, a2+2451)
	a = m.M
	t = q
	v = 0
	w = r
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if t == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		x = v
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		x = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = v
c:
	m.G0 = b + 64
	return x
A:
	T = l2
	goto B
a:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bd = m.G1
	Fn389(m, bd+26867, 4138, bd+2451)
	a = m.M
	x = I
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 26886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 125401
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, H+124823, b+32)
	a = m.M
	goto a
e:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq == 0 {
		goto W
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		u = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = at + 1
	u = B
y:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		d = u
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		d = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = u
	goto d
N:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
q:
	q = aq
	r = c
	s = 4140
	goto b
L:
	ak = 0
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < ak {
		aq = ak
		goto q
	}
	am = al
	goto M
G:
	if h == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 26886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 125401
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+124823, b)
	a = m.M
	goto a
n:
	if l2 < 1 {
		goto X
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	l = y
	goto g
E:
	W = l2
	goto F
W:
	au = 0
	av = Fn533(m, c, au)
	a = m.M
	if av != 0 {
		u = av
		goto y
	}
	q = au
	r = c
	s = 4141
	goto b
P:
	C = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if C == 0 {
		q = 0
		r = d
		s = 4142
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bt)+112))
	if aC != 0 {
		L = -1
		e = C
		D = aC
		goto s
	}
	n = 0
	o = C
	p = 4142
	goto j
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		t = g
		v = aL
		w = d
		goto v
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	t = g
	v = aN
	w = d
	goto v
Q:
	aH = m.T0[D].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aH != 0 {
		k = aH
		E = i
		goto S
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto f
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn441(m, aI, by)
	a = m.M
	if bz != 0 {
		goto Z
	}
	n = g
	o = e
	p = 4142
	goto j
t:
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
	Q = P
	goto u
R:
	if aD <= i {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+16+i<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		Q = O
		goto u
	}
	P = O
	aG = aF
	goto t
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
T:
	bD = m.Env.PyObject_GetAttr(m, l, aQ)
	a = m.M
	f = bD
	goto U
V:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	F = m.Env.PyObject_VectorcallMethod(m, bF, b+56, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto m
	}
	R = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		aW = R
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV
ab:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if F == 0 {
		n = k
		o = e
		p = aS
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		g = k
		i = E
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		g = k
		i = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	g = k
	i = E
	goto h
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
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
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 7503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+124823, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn389(m, aV+7460, 5544, aV+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 7503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30796
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+124823, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[21])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5573
a:
	aK = m.G1
	Fn389(m, aK+7460, n, aK+2451)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn526(m, l3, T, b+64, K, b+56, l2, x, a3+7503, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, T, b+64, H, b+56, l2, x, aY+7503, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5573
	goto a
s:
	ah = Fn411(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5573
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5573
	goto c
V:
	i = d
	j = d
	k = 5574
	goto c
G:
	R = 5573
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[21])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[22])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5574
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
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
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 63790
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+124823, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn389(m, aV+63738, 5599, aV+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 63790
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30796
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+124823, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[21])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5624
a:
	aK = m.G1
	Fn389(m, aK+63738, n, aK+2451)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn526(m, l3, T, b+64, K, b+56, l2, x, a3+63790, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, T, b+64, H, b+56, l2, x, aY+63790, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5624
	goto a
s:
	ah = Fn411(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5624
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5624
	goto c
V:
	i = d
	j = d
	k = 5625
	goto c
G:
	R = 5624
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[21])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[23])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5625
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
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
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 63724
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+124823, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn389(m, aV+63705, 5627, aV+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 63724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30796
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+124823, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[21])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5632
a:
	aK = m.G1
	Fn389(m, aK+63705, n, aK+2451)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn526(m, l3, T, b+64, K, b+56, l2, x, a3+63724, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, T, b+64, H, b+56, l2, x, aY+63724, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5632
	goto a
s:
	ah = Fn411(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5632
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5632
	goto c
V:
	i = d
	j = d
	k = 5633
	goto c
G:
	R = 5632
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[21])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[24])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5633
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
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
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 19887
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+124823, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn389(m, aV+19831, 5635, aV+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 19887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30796
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+124823, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[21])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5662
a:
	aK = m.G1
	Fn389(m, aK+19831, n, aK+2451)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn526(m, l3, T, b+64, K, b+56, l2, x, a3+19887, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, T, b+64, H, b+56, l2, x, aY+19887, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5662
	goto a
s:
	ah = Fn411(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5662
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5662
	goto c
V:
	i = d
	j = d
	k = 5663
	goto c
G:
	R = 5662
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[21])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[25])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5663
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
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
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 70423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+124823, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn389(m, aV+70367, 5665, aV+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 70423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30796
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+124823, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[21])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5691
a:
	aK = m.G1
	Fn389(m, aK+70367, n, aK+2451)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn526(m, l3, T, b+64, K, b+56, l2, x, a3+70423, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, T, b+64, H, b+56, l2, x, aY+70423, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5691
	goto a
s:
	ah = Fn411(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5691
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5691
	goto c
V:
	i = d
	j = d
	k = 5692
	goto c
G:
	R = 5691
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[21])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[26])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5692
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn1070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, K, aY, B, C, L, D, N, aZ, a0, O, a1, P, a2, Q int32
	var E, a3, t, a4, a5, a6, u, R, S, v, T, F, G, U, a7, V int32
	var a8, W, l, c, X, f, j, a9, Y, Z, aa, ba, bb, bc, w, ab int32
	var ac, ad, bd, ae, be, af, bf, bg, ag, ah, ai, n, bh, bi, bj, bk int32
	var d, bl, bm, aj, ak, x, al, bn, H, bo, o, am, an, bp, bq, br int32
	var ao, e, bs, bt, I, J, ap, aq, ar, as, p, k, at, au, av, aw int32
	var ax, ay, az, bu, bv, bw, aA, bx, aB, by, bz, aC, aD, bA, aE, bB int32
	var bC, y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, q, aO, aP, g, h int32
	var aQ, aR, r, aS, i, z, aT, aU, A, aV, aW, s int32
	var bD int64
	_, _, _ = a6, a9, bc
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bD = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto h
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 104311
	a9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	Y = j + 6360
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto z
	}
	Z = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto B
	}
	aa = j + 30796
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, j+124823, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	ad = m.G1
	Fn938(m, ad+100824, 12, ad+789)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = i
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		s = i
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		s = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = i
	goto c
a:
	aS = m.G1
	Fn938(m, aS+100824, r, aS+789)
	a = m.M
	i = X
	goto d
D:
	bd = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[29])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if af == 0 {
		goto E
	}
	bf = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, f)
	a = m.M
	ag = bf
F:
	if 0 <= ag {
		goto G
	}
	g = f
	h = 13
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		r = h
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		r = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = h
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = 0
	f = m.Env.PySet_New(m, X)
	a = m.M
	if f != 0 {
		goto D
	}
	r = 13
	goto a
l:
	switch l2 + -1 {
	case 0:
		F = 0
		goto o
	case 1:
		goto H
	default:
		goto w
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
m:
	aZ = m.G1
	a0 = Fn1071(m, l3, l1+l2<<2, b+56, b+72, l2, B, aZ+104311)
	a = m.M
	if a0 < 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O != 0 {
		E = O
		goto I
	}
	a1 = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < P {
		goto J
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = P + 1
J:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	E = Q
I:
	if l2 != 0 {
		l = E
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 != 0 {
		l = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125401
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+124823, b+32)
	a = m.M
	goto h
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto m
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if F != 0 {
		l = F
		goto f
	}
	a7 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < V {
		goto N
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = V + 1
N:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	l = W
	goto f
H:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	F = v
	goto o
x:
	Y = j + 7330
	goto y
z:
	Z = 1
	goto A
B:
	aa = j + 125401
	goto C
E:
	bg = m.Env.PyObject_SetAttr(m, c, ae, f)
	a = m.M
	ag = bg
	goto F
G:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	n = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	d = Fn934(m, n+668088, bh, bi, bj, bk)
	a = m.M
	if d == 0 {
		r = 15
		goto a
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[34])))
	aj = 0
	ak = m.Env.PyObject_CallObject(m, bm, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ak
	x = 15
	if ak == aj {
		g = d
		h = x
		goto e
	}
	al = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[32])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[35])))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bn, H, bo)
	a = m.M
	if o == 0 {
		goto P
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		e = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	e = o
q:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = m.G43
	if bs == bt {
		goto Q
	}
	p = e
	k = 0
	at = b + 60
	au = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	av = Fn963(m, p, at, au)
	a = m.M
	if k == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if av == 0 {
		g = d
		h = x
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = av
	bv = m.G2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bv + 426
	bw = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[36])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aB == 0 {
		goto S
	}
	by = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, d)
	a = m.M
	aC = by
T:
	aD = 0
	if aD <= aC {
		goto U
	}
	aM = 20
V:
	aN = m.G1
	Fn938(m, aN+100824, aM, aN+789)
	a = m.M
	q = aD
s:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		i = q
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = q
	goto d
P:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto W
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, an, bq)
	a = m.M
	if br == 0 {
		g = d
		h = x
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ao = Fn945(m, H)
	a = m.M
	if ao == 0 {
		g = d
		h = x
		goto e
	}
	e = ao
	goto q
Q:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
Y:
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
	p = I
	k = J
	at = b + 56
	au = 2
	goto R
S:
	bz = m.Env.PyObject_SetAttr(m, c, aA, d)
	a = m.M
	aC = bz
	goto T
U:
	bA = m.G5
	if l == bA {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bC, b+56, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if y != 0 {
		goto aa
	}
	aM = 22
	goto V
g:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		q = aJ
		goto s
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	q = aL
	goto s
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto g
}
func Fn1536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aQ, b, aR, B, C, K, D, aS, aT, h, s, aU, aV, aW, t int32
	var L, c, aX, N, aY, O, aZ, u, a0, a1, a2, P, Q, a3, i, R int32
	var S, a4, a5, v, a6, T, a7, a8, E, a9, U, ba, bb, j, V, W int32
	var bc, X, bd, F, be, o, Y, Z, bf, bg, bh, aa, ab, bi, bj, ac int32
	var bk, bl, p, ad, ae, af, ag, f, bm, ah, bn, ai, bo, bp, e, w int32
	var aj, bq, ak, br, al, bs, bt, k, bu, bv, G, H, am, an, ao, ap int32
	var q, aq, l, ar, g, as, at, au, av, aw, ax, ay, bw, az, bx, aA int32
	var by, bz, aB, x, aC, bA, aD, bB, aE, bC, bD, I, aF, aG, aH, aI int32
	var aJ, aK, aL, y, z, d, aM, n, A, aN, aO, aP, r int32
	var bE int64
	_, _ = aW, a2
	J = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aR = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == J {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 114261
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125401
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+124823, b)
	a = m.M
b:
	aP = m.G1
	Fn1374(m, aP+114236, 267, aP+2848)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
i:
	if i != 0 {
		goto v
	}
	d = 269
a:
	aM = m.G1
	Fn1374(m, aM+114236, d, aM+2848)
	a = m.M
	n = 0
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		r = n
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		r = n
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		r = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = n
	goto c
w:
	a3 = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	i = a3
	goto i
x:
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
e:
	aX = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[39])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if O == 0 {
		goto w
	}
	aZ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	i = aZ
	goto i
g:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	c = t
	goto e
h:
	D = 0
	aS = m.G1
	aT = Fn1500(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aS+114261, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT < D {
		goto x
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 114261
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125401
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+124823, b+32)
	a = m.M
	goto b
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto h
v:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if i == a4 {
		goto A
	}
	a6 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[39])))
	if v == 0 {
		goto B
	}
	a7 = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	E = a7
C:
	if E != 0 {
		n = E
		goto j
	}
	d = 270
	goto a
A:
	a9 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[40])))
	if v == 0 {
		goto D
	}
	ba = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	j = ba
E:
	if j != 0 {
		goto F
	}
	d = 271
	goto a
B:
	a8 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	E = a8
	goto C
D:
	bb = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	j = bb
	goto E
F:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bc = m.G5
	if j == bc {
		goto G
	}
	X = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[42])))
	F = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[43])))
	be = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bd, F, be)
	a = m.M
	if o == 0 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		f = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + 1
	f = o
m:
	bm = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[44])))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ai == 0 {
		goto I
	}
	bo = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	e = bo
J:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto K
	}
	if 1073741823 < w {
		goto n
	}
	aj = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[40])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if al == 0 {
		goto L
	}
	bs = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	k = bs
M:
	if k == 0 {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G43
	if bu == bv {
		goto O
	}
	q = e
	aq = b + 60
	l = 0
	ar = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	g = Fn1366(m, q, aq, ar)
	a = m.M
	if l == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	ay = 272
	if g == 0 {
		d = ay
		goto a
	}
	bw = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[39])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aA == 0 {
		goto Q
	}
	by = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, g)
	a = m.M
	aB = by
R:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if aB < 0 {
		goto S
	}
	if 1073741823 < x {
		goto q
	}
	aC = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bA = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[39])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aE == 0 {
		goto T
	}
	bC = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	I = bC
U:
	if I != 0 {
		n = I
		goto j
	}
	d = 273
	goto a
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
G:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	ac = 274
	bk = m.G23
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	p = Fn1366(m, bl, b+60, -2147483647)
	a = m.M
	if p == ab {
		d = ac
		goto a
	}
	ad = 0
	Fn1407(m, p, ad, ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		d = ac
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	ag = 274
	if af == 0 {
		y = p
		z = ag
		goto d
	}
	d = ag
	goto a
H:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto r
	}
	bf = m.G11
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, Z, bg)
	a = m.M
	if bh != 0 {
		goto V
	}
	d = 272
	goto a
r:
	aa = Fn1377(m, F)
	a = m.M
	if aa != 0 {
		f = aa
		goto m
	}
	d = 272
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
I:
	bp = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	e = bp
	goto J
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ <= 1073741823 {
		goto W
	}
	d = 272
	goto a
K:
	if w <= 1073741823 {
		goto X
	}
	d = 272
	goto a
L:
	bt = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	k = bt
	goto M
O:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = am + 1
Y:
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = an + 1
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = G
	aq = b + 56
	l = H
	ar = 2
	goto P
Q:
	bz = m.Env.PyObject_SetAttr(m, c, az, g)
	a = m.M
	aB = bz
	goto R
S:
	if 1073741823 < x {
		d = ay
		goto a
	}
	aF = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	aG = 272
	if aF == 0 {
		y = g
		z = aG
		goto d
	}
	d = aG
	goto a
T:
	bD = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	I = bD
	goto U
X:
	aH = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	aI = 272
	if aH == 0 {
		y = f
		z = aI
		goto d
	}
	d = aI
	goto a
W:
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	aL = 272
	if aK != 0 {
		d = aL
		goto a
	}
	y = e
	z = aL
	goto d
}
func Fn1594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aV, b, aW, A, B, P, C, aX, aY, j, u, aZ, a0, a1, v int32
	var Q, e, a2, a3, D, R, a4, a5, w, a6, a7, a8, S, T, a9, ba int32
	var U, V, bb, E, bc, n, W, X, bd, be, bf, Y, i, Z, x, aa int32
	var ab, bg, F, bh, o, ac, ad, bi, bj, bk, ae, af, ag, ah, f, bl int32
	var ai, bm, aj, bn, bo, d, y, ak, al, bp, G, bq, p, am, an, br int32
	var bs, bt, ao, h, bu, bv, H, I, ap, aq, ar, as, q, k, at, au int32
	var r, av, aw, ax, ay, bw, bx, J, K, az, aA, aB, aC, s, l, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, L, N, c int32
	var aR, g, z, aS, aT, aU, t int32
	var by int64
	_, _ = a1, a8
	O = 0
	aV = m.G0
	b = aV - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	aW = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == O {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 81564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 125401
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, w+124823, b)
	a = m.M
c:
	aU = m.G1
	Fn1374(m, aU+81550, 919, aU+2848)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		t = g
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		t = g
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		t = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = g
	goto d
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+87)))
	if ba&16 == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	g = e
	goto b
B:
	if j == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
e:
	a2 = m.G61
	if e != a2 {
		goto z
	}
	a3 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[47])))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		g = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[47])))
	g = a5
	goto b
j:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e = v
	goto e
k:
	C = 0
	aX = m.G1
	aY = Fn1500(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aX+81564, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY < C {
		goto B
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 81564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125401
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+124823, b+32)
	a = m.M
	goto c
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto k
A:
	V = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[46])))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bb, E, bc)
	a = m.M
	if n == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		i = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
	i = n
l:
	Z = m.Env.PyObject_IsInstance(m, e, i)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z == -1 {
		goto F
	}
	if 1073741823 < x {
		goto m
	}
	aa = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if Z == 0 {
		goto G
	}
	ab = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	F = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	bh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bg, F, bh)
	a = m.M
	if o == 0 {
		goto H
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		f = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
	f = o
n:
	bl = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[44])))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aj == 0 {
		goto I
	}
	bn = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	d = bn
J:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto K
	}
	if 1073741823 < y {
		goto o
	}
	ak = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	al = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[42])))
	G = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[48])))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bp, G, bq)
	a = m.M
	if p == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		h = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	h = p
p:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = m.G43
	if bu == bv {
		goto M
	}
	q = h
	k = 0
	at = b + 60
	au = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	r = Fn1366(m, q, at, au)
	a = m.M
	if k == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if r == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G43
	if bw == bx {
		goto O
	}
	s = d
	l = 0
	aD = b + 60
	aE = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aF = Fn1366(m, s, aD, aE)
	a = m.M
	if l == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if aF != 0 {
		g = aF
		goto b
	}
	c = 926
a:
	aR = m.G1
	Fn1374(m, aR+81550, c, aR+2848)
	a = m.M
	g = 0
	goto b
E:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto t
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, X, be)
	a = m.M
	if bf != 0 {
		goto Q
	}
	c = 925
	goto a
t:
	Y = Fn1377(m, E)
	a = m.M
	if Y != 0 {
		i = Y
		goto l
	}
	c = 925
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
i:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = N
	goto a
F:
	if x <= 1073741823 {
		goto R
	}
	c = 925
	goto a
G:
	af = m.Env.PyObject_Repr(m, e)
	a = m.M
	if af != 0 {
		g = af
		goto b
	}
	c = 928
	goto a
H:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto u
	}
	bi = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ad, bj)
	a = m.M
	if bk != 0 {
		goto S
	}
	c = 926
	goto a
u:
	ae = Fn1377(m, F)
	a = m.M
	if ae != 0 {
		f = ae
		goto n
	}
	c = 926
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
R:
	ag = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 925
	if ag == 0 {
		L = i
		N = ah
		goto i
	}
	c = ah
	goto a
I:
	bo = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	d = bo
	goto J
g:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO <= 1073741823 {
		goto T
	}
	c = 926
	goto a
K:
	if y <= 1073741823 {
		goto U
	}
	c = 926
	goto a
L:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto V
	}
	br = m.G11
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, an, bs)
	a = m.M
	if bt == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ao = Fn1377(m, G)
	a = m.M
	if ao == 0 {
		goto g
	}
	h = ao
	goto p
M:
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ap + 1
W:
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aq + 1
X:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	q = H
	k = I
	at = b + 56
	au = 2
	goto N
O:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	s = J
	l = K
	aD = b + 56
	aE = 2
	goto P
U:
	aM = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = 926
	if aM == 0 {
		L = f
		N = aN
		goto i
	}
	c = aN
	goto a
T:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	aQ = 926
	if aP != 0 {
		c = aQ
		goto a
	}
	L = d
	N = aQ
	goto i
}
func Fn2279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, bb, c, d, bc, bd, H, Z, be, bf, bg, aa, bh, I, bi, s int32
	var ab, ac, bj, bk, bl, ad, k, bm, ae, af, ag, p, bn, ah, bo, ai int32
	var bp, bq, e, J, aj, br, bs, ak, al, am, w, bt, an, bu, x, y int32
	var z, K, ao, ap, L, bv, bw, aq, bx, ar, A, as, at, t, b, l int32
	var n, by, bz, au, bA, N, av, O, aw, ax, P, Q, ay, az, bB, bC int32
	var bD, aA, aB, R, aC, B, aD, aE, aF, bE, S, bF, u, aG, aH, bG int32
	var bH, bI, aI, i, bJ, bK, T, U, aJ, aK, aL, aM, v, q, aN, aO int32
	var bL, o, aP, aQ, aR, aS, V, aT, bM, aU, C, bN, aV, j, bO, bP int32
	var aW, bQ, bR, D, aX, aY, bS, aZ, a0, r, a1, a2, W, a3, a4, E int32
	var a5, a6, a7, a8, bT, F, G, f, g, h, a9, bU, ba, bV, X int32
	Y = 0
	bb = m.G0
	c = bb - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bc {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
		X = Y
	}
l:
	m.G0 = c + 16
	return X
m:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = bV
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2201(m, l0)
	a = m.M
	goto m
a:
	Fn2172(m, h)
	a = m.M
	Fn2172(m, f)
	a = m.M
	a9 = 0
	Fn2172(m, a9)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bU == a9 {
		goto c
	}
	ba = m.G1
	Fn2281(m)
	a = m.M
	Fn2190(m, ba+24628, g, ba+1291)
	a = m.M
	goto c
d:
	f = F
	g = G
	h = 0
	goto a
n:
	F = 0
	G = 86
	goto d
o:
	f = b
	g = 88
	h = 0
	goto a
e:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		goto c
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = a8 + 1
	goto c
b:
	n = t
G:
	if l != 0 {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bz = m.G20
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if by != bz {
		goto I
	}
	if au <= n {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bA+n<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if av < 1073741824 {
		ax = av
		P = N
		goto p
	}
	Q = N
q:
	R = n + 1
	aC = Q
J:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	if B == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aF = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[49])))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[50])))
	bF = *(*int32)(unsafe.Add(a, uint32(S)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bE, S, bF)
	a = m.M
	if u == 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		i = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
	i = u
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = m.G43
	if bJ == bK {
		goto L
	}
	v = i
	q = 0
	aN = -2147483647
	aO = c + 8
M:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bL
	o = Fn2193(m, v, aO, aN)
	a = m.M
	if q == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	V = 0
	aT = 88
	if o == V {
		f = b
		g = aT
		h = V
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bM)+108))
	if aU == 0 {
		goto N
	}
	C = m.T0[aU].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if C == 0 {
		goto t
	}
	bN = m.Env.PyIter_Check(m, C)
	a = m.M
	if bN != 0 {
		j = C
		goto u
	}
	Fn2280(m, C)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	r = -1
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if r == 1 {
		goto w
	}
	if r != 0 {
		f = b
		g = aT
		h = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	n = R
	goto G
F:
	if l2 != 0 {
		goto e
	}
	F = 0
	G = 90
	goto d
O:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		ar = p
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = bx
P:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	X = ar
	goto l
E:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	if l2 == L {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = bw
	b = ap
	l = bv
	goto b
D:
	bd = m.G5
	if l2 == bd {
		goto R
	}
	H = 0
	Z = 83
	if l2 == H {
		F = H
		G = Z
		goto d
	}
	be = m.G1
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+34698)
	a = m.M
	F = H
	G = Z
	goto d
R:
	aa = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49])))
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[51])))
	bi = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bh, I, bi)
	a = m.M
	if s == 0 {
		goto S
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		k = s
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
	k = s
y:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = m.Env.PyObject_IsInstance(m, bm, k)
	a = m.M
	if ae != -1 {
		goto T
	}
	f = 0
	g = 86
	h = k
	goto a
S:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto U
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ac, bk)
	a = m.M
	if bl == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ad = Fn2192(m, I)
	a = m.M
	if ad == 0 {
		goto n
	}
	k = ad
	goto y
T:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto z
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae == 0 {
		goto O
	}
	bn = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[52])))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ai == 0 {
		goto V
	}
	bp = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, p, ah)
	a = m.M
	e = bp
W:
	J = 87
	if e != 0 {
		goto X
	}
	f = 0
	g = J
	h = 0
	goto a
V:
	bq = m.Env.PyObject_GetAttr(m, p, ah)
	a = m.M
	e = bq
	goto W
X:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G20
	if aj == br {
		goto Y
	}
	bs = m.G21
	if aj != bs {
		goto Z
	}
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak <= 1073741823 {
		goto aa
	}
	t = 0
	b = e
	l = 0
	goto b
A:
	if 1073741823 < K {
		t = x
		b = y
		l = z
		goto b
	}
	ao = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		t = x
		b = y
		l = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = x
	b = y
	l = z
	goto b
Z:
	w = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if w != 0 {
		goto ab
	}
	f = 0
	g = J
	h = e
	goto a
aa:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	am = 0
	x = am
	y = e
	z = am
	K = al
	goto A
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bt)+112))
	if an == 0 {
		f = w
		g = J
		h = e
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	x = -1
	y = w
	z = an
	K = bu
	goto A
Q:
	f = ap
	g = 88
	h = L
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = R
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	if aB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto e
H:
	ay = m.T0[l].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ay != 0 {
		R = n
		aC = ay
		goto J
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto f
	}
	bB = m.G22
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = Fn2213(m, az, bC)
	a = m.M
	if bD != 0 {
		goto ac
	}
	f = b
	g = 87
	h = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
	Q = P
	goto q
I:
	if au <= n {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+16+n<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		Q = O
		goto q
	}
	ax = aw
	P = O
	goto p
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
K:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto ad
	}
	bG = m.G11
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, aH, bH)
	a = m.M
	if bI == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aI = Fn2192(m, S)
	a = m.M
	if aI == 0 {
		goto o
	}
	i = aI
	goto r
L:
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aJ + 1
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
af:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	v = T
	q = U
	aN = 2
	aO = c + 4
	goto M
u:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+112))
	aW = m.T0[bP].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	if aW != 0 {
		goto ag
	}
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bR = Fn2212(m, bQ, c+12)
	a = m.M
	if bR != 0 {
		goto ah
	}
	D = 0
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= aX {
		r = D
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		r = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = D
	goto g
N:
	aV = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aV == 0 {
		goto t
	}
	j = aV
	goto u
ag:
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+40))
	if aZ == 0 {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if a0 == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a0
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	r = 1
	goto g
ah:
	D = -1
	goto ai
	goto w
}
func Fn3003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, a4, c, n, a5, a6, O, a7, a8, a9, P, ba, B, bb, u, Q int32
	var R, bc, bd, be, S, k, bf, T, y, U, bg, V, C, bh, W, bi int32
	var bj, D, E, X, Y, Z, bk, F, bl, v, aa, ab, bm, bn, bo, ac int32
	var G, ad, h, bp, ae, bq, af, br, bs, d, ag, ah, ai, aj, bt, H int32
	var bu, w, ak, al, bv, bw, bx, am, i, by, an, bz, ao, bA, bB, e int32
	var ap, aq, bC, ar, I, bD, as, bE, bF, f, bG, bH, J, K, at, au int32
	var av, aw, j, g, ax, ay, bI, bJ, bK, o, az, x, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, L, aO, aP, aQ, aR, bL int32
	var z, aS, aT, aU, aV, p, l, q, aW, aX, s, t, aY, aZ, r, A int32
	var a0, a1, b, bM, a2, bN, a3 int32
	N = 0
	a4 = m.G0
	c = a4 - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a5 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		a3 = N
	}
C:
	m.G0 = c + 32
	return a3
l:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = bN
	goto C
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto l
a:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bM == 0 {
		goto c
	}
	Fn2890(m, 0)
	a = m.M
	a2 = m.G1
	Fn2382(m, a2+47384, b, a2+2328)
	a = m.M
	goto c
d:
	A = 660
	if r == 0 {
		b = A
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		b = A
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		b = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b = A
	goto a
e:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		r = t
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		r = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	r = t
	goto d
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if p == 0 {
		r = q
		goto d
	}
	s = p
	t = q
	goto e
D:
	if g == 0 {
		p = j
		l = f
		q = e
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		p = j
		l = f
		q = e
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		p = j
		l = f
		q = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = j
	l = f
	q = e
	goto b
E:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
f:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		goto c
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aR + 1
	goto c
i:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	T = m.Env.PyObject_IsInstance(m, bf, k)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if T == -1 {
		goto F
	}
	if 1073741823 < y {
		goto n
	}
	U = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if T == 0 {
		goto g
	}
	bg = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[60])))
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if W == 0 {
		goto G
	}
	bi = m.T0[W].(func(*base.Module, int32, int32) int32)(m, C, V)
	a = m.M
	D = bi
H:
	if D != 0 {
		goto I
	}
	b = 658
	goto a
B:
	if l2 != 0 {
		goto f
	}
	b = 660
	goto a
A:
	a6 = m.G5
	if l2 == a6 {
		goto J
	}
	O = 654
	if l2 == 0 {
		b = O
		goto a
	}
	a7 = m.G1
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+79133)
	a = m.M
	b = O
	goto a
J:
	P = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[53])))
	B = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[54])))
	bb = *(*int32)(unsafe.Add(a, uint32(B)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ba, B, bb)
	a = m.M
	if u == 0 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		k = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
	k = u
	goto i
K:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto o
	}
	bc = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, R, bd)
	a = m.M
	if be != 0 {
		goto L
	}
	b = 657
	goto a
o:
	S = Fn2385(m, B)
	a = m.M
	if S != 0 {
		k = S
		goto i
	}
	b = 657
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
j:
	bp = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[56])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if af == 0 {
		goto M
	}
	br = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	d = br
N:
	if d != 0 {
		goto O
	}
	ag = 0
	p = ag
	l = h
	q = ag
	goto b
F:
	G = 657
	if 1073741823 < y {
		b = G
		goto a
	}
	ad = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		b = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = G
	goto a
g:
	Z = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[53])))
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[55])))
	bl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bk, F, bl)
	a = m.M
	if v == 0 {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aa {
		h = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aa + 1
	h = v
	goto j
G:
	bj = m.Env.PyObject_GetAttr(m, C, V)
	a = m.M
	D = bj
	goto H
I:
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = D
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto g
P:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto p
	}
	bm = m.G11
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ab, bn)
	a = m.M
	if bo != 0 {
		goto Q
	}
	b = 660
	goto a
p:
	ac = Fn2385(m, F)
	a = m.M
	if ac != 0 {
		h = ac
		goto j
	}
	b = 660
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	bs = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	d = bs
	goto N
O:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[53])))
	H = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[57])))
	bu = *(*int32)(unsafe.Add(a, uint32(H)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bt, H, bu)
	a = m.M
	if w == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		i = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ak + 1
	i = w
r:
	by = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[58])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ao == 0 {
		goto S
	}
	bA = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, an)
	a = m.M
	e = bA
T:
	if e != 0 {
		goto U
	}
	p = d
	l = i
	q = 0
	goto b
R:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto s
	}
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, al, bw)
	a = m.M
	if bx != 0 {
		goto V
	}
	s = d
	t = 0
	goto e
s:
	am = Fn2385(m, H)
	a = m.M
	if am != 0 {
		i = am
		goto r
	}
	s = d
	t = 0
	goto e
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
S:
	bB = m.Env.PyObject_GetAttr(m, i, an)
	a = m.M
	e = bB
	goto T
U:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	bC = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[59])))
	I = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if as == 0 {
		goto W
	}
	bE = m.T0[as].(func(*base.Module, int32, int32) int32)(m, I, ar)
	a = m.M
	f = bE
X:
	if f == 0 {
		s = d
		t = e
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = m.G43
	if bG == bH {
		goto Y
	}
	j = d
	g = 0
	ax = c | 4
	ay = -2147483645
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bK = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[61])))
	if o == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = az + 1
aa:
	x = m.Env.PyObject_Vectorcall(m, j, ax, ay, o)
	a = m.M
	if g == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aK = 660
	if x == 0 {
		b = aK
		goto a
	}
	aL = Fn2889(m, l0, x, c+28)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if aL == 1 {
		goto E
	}
	if aL != 0 {
		b = aK
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto f
W:
	bF = m.Env.PyObject_GetAttr(m, I, ar)
	a = m.M
	f = bF
	goto X
Y:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
ab:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au + 1
ac:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	j = J
	g = K
	ax = c
	ay = 4
	goto Z
}
func Fn3037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, E, ba, F, G, W, H, X, I, Y, J, Z, bb, bc, aa int32
	var bd, o, ab, K, ac, be, ad, bf, ae, L, af, bg, ag, bh, ah, N int32
	var bi, p, bj, bk, bl, q, ai, aj, e, r, ak, al, s, am, an, ao int32
	var t, ap, O, P, Q, R, aq, bm, u, ar, S, bn, as, bo, at, T int32
	var bp, au, bq, av, f, g, h, aw, v, U, ax, br, ay, az, i, bs int32
	var j, bt, aA, aB, aC, bu, bv, bw, w, aD, aE, x, aF, aG, y, aH int32
	var aI, aJ, bx, aK, aL, aM, aN, c, aO, aP, aQ, aR, by, k, bz, bA int32
	var bB, bC, bD, z, aS, aT, l, aU, aV, aW, aX, aY, aZ, d, A, a0 int32
	var a1, B, a2, a3, C, a4, a5, D, a6, a7, n int32
	var a8, bE, bF, V int64
	_, _, _, _ = bl, bs, bt, bw
	a9 = m.G0
	b = a9 - 112
	m.G0 = b
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	E = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bE = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 36038
	bt = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aA = j + 6360
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 1 {
		goto B
	}
	aB = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	if l2 < 1 {
		goto D
	}
	aC = j + 30796
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, j+124823, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aJ = m.G1
	Fn2382(m, aJ+36013, 766, aJ+2328)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		n = d
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		n = d
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		n = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = d
	goto c
r:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aZ
	goto a
l:
	aU = m.G1
	Fn2382(m, aU+36013, 766, aU+2328)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		d = 0
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	aX = 0
	if aW != 0 {
		d = aX
		goto a
	}
	aY = l
	aZ = aX
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aO {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aO + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aP + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
I:
	by = m.G2
	k = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	z = Fn2895(m, bz, by+1426, bA, c, bB, bC, bD)
	a = m.M
	if z == 0 {
		l = c
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		d = z
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT == 0 {
		aY = c
		aZ = z
		goto r
	}
	d = z
	goto a
t:
	bx = *(*int32)(unsafe.Add(a, uint32(v)+152))
	aK = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if aK != 0 {
		c = aK
		goto s
	}
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		l = aL
		goto l
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	l = aN
	goto l
d:
	aw = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[66])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[67])))
	if ax < 1 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if br != 24 {
		goto t
	}
	ay = m.G1
	az = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[67]))) = az
	i = *(*int32)(unsafe.Add(a, uint32(ay+933860+az<<2)+uint32(_consts[73])))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(i))) = V
	bs = m.Env.PyObject_Init(m, i, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
	goto s
m:
	e = 0
	switch l2 + -1 {
	case 0:
		O = e
		P = e
		Q = e
		goto u
	case 1:
		an = e
		ao = e
		goto v
	case 2:
		al = e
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
	bb = m.G1
	bc = Fn2878(m, l3, l1+l2<<2, b+64, b+96, l2, F, bb+36038)
	a = m.M
	if bc < 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa != 0 {
		K = aa
		goto K
	}
	bd = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[65])))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	K = o
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		L = ac
		goto M
	}
	be = m.G30
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ad {
		goto N
	}
	bf = m.G30
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad + 1
N:
	ae = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		N = af
		goto O
	}
	bg = m.G30
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ag {
		goto P
	}
	bh = m.G30
	*(*int32)(unsafe.Add(a, uint32(bh))) = ag + 1
P:
	ah = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	N = ah
O:
	if l2 != 0 {
		f = L
		g = K
		h = N
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bi != 0 {
		f = L
		g = K
		h = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 36038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125401
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, p+124823, b+32)
	a = m.M
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto p
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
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
	bm = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[65])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	S = u
V:
	if O != 0 {
		T = O
		goto X
	}
	bn = m.G30
	as = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < as {
		goto Y
	}
	bo = m.G30
	*(*int32)(unsafe.Add(a, uint32(bo))) = as + 1
Y:
	at = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	T = at
X:
	if Q != 0 {
		f = T
		g = S
		h = Q
		goto d
	}
	bp = m.G30
	au = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < au {
		goto Z
	}
	bq = m.G30
	*(*int32)(unsafe.Add(a, uint32(bq))) = au + 1
Z:
	av = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	f = T
	g = S
	h = av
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
	aA = j + 7330
	goto A
B:
	aB = 1
	goto C
D:
	aC = j + 125401
	goto E
}
func Fn3051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, C, ba, D, E, U, F, V, G, W, H, X, bb, bc, Y int32
	var bd, Z, be, aa, I, ab, bf, ac, bg, ad, J, ae, bh, af, bi, ag int32
	var K, bj, o, bk, bl, bm, p, ah, ai, e, q, aj, ak, r, al, am int32
	var an, s, ao, L, N, O, P, ap, bn, aq, bo, ar, Q, bp, as, bq int32
	var at, R, br, au, bs, av, f, g, h, aw, t, S, ax, bt, ay, az int32
	var i, bu, j, bv, aA, aB, aC, bw, bx, by, u, aD, aE, v, aF, aG int32
	var w, aH, aI, aJ, bz, aK, aL, aM, aN, c, aO, aP, aQ, aR, bA, k int32
	var bB, bC, bD, bE, bF, x, aS, aT, l, aU, aV, aW, aX, aY, aZ, d int32
	var y, a0, a1, z, a2, a3, A, a4, a5, B, a6, a7, n int32
	var a8, bG, bH, T int64
	_, _, _, _ = bm, bu, bv, by
	a9 = m.G0
	b = a9 - 112
	m.G0 = b
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	C = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bG = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 5699
	bv = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aA = j + 6360
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 1 {
		goto B
	}
	aB = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	if l2 < 1 {
		goto D
	}
	aC = j + 30796
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, j+124823, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aJ = m.G1
	Fn2382(m, aJ+5674, 833, aJ+2328)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		n = d
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		n = d
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		n = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	n = d
	goto c
r:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aZ
	goto a
l:
	aU = m.G1
	Fn2382(m, aU+5674, 833, aU+2328)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		d = 0
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	aX = 0
	if aW != 0 {
		d = aX
		goto a
	}
	aY = l
	aZ = aX
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aO {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aO + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aP + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
I:
	bA = m.G2
	k = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	x = Fn2895(m, bB, bA+1433, bC, c, bD, bE, bF)
	a = m.M
	if x == 0 {
		l = c
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		d = x
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT == 0 {
		aY = c
		aZ = x
		goto r
	}
	d = x
	goto a
t:
	bz = *(*int32)(unsafe.Add(a, uint32(t)+152))
	aK = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if aK != 0 {
		c = aK
		goto s
	}
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		l = aL
		goto l
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	l = aN
	goto l
d:
	aw = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[77])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78])))
	if ax < 1 {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bt != 24 {
		goto t
	}
	ay = m.G1
	az = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[78]))) = az
	i = *(*int32)(unsafe.Add(a, uint32(ay+933860+az<<2)+uint32(_consts[82])))
	T = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(i))) = T
	bu = m.Env.PyObject_Init(m, i, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
	goto s
m:
	e = 0
	switch l2 + -1 {
	case 0:
		L = e
		N = e
		O = e
		goto u
	case 1:
		am = e
		an = e
		goto v
	case 2:
		ak = e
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
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	bb = m.G1
	bc = Fn2878(m, l3, l1+l2<<2, b+64, b+96, l2, D, bb+5699)
	a = m.M
	if bc < 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y != 0 {
		I = Y
		goto K
	}
	bd = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Z {
		goto L
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = Z + 1
L:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	I = aa
K:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab != 0 {
		J = ab
		goto M
	}
	bf = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ac {
		goto N
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ac + 1
N:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	J = ad
M:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae != 0 {
		K = ae
		goto O
	}
	bh = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < af {
		goto P
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = af + 1
P:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	K = ag
O:
	if l2 != 0 {
		f = J
		g = I
		h = K
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bj != 0 {
		f = J
		g = I
		h = K
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 5699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125401
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, o+124823, b+32)
	a = m.M
	goto e
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	goto n
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto o
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto p
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto q
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if N != 0 {
		Q = N
		goto V
	}
	bn = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < aq {
		goto W
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = aq + 1
W:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	Q = ar
V:
	if L != 0 {
		R = L
		goto X
	}
	bp = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < as {
		goto Y
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = as + 1
Y:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	R = at
X:
	if O != 0 {
		f = R
		g = Q
		h = O
		goto d
	}
	br = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < au {
		goto Z
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = au + 1
Z:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	f = R
	g = Q
	h = av
	goto d
v:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	L = an
	N = s
	O = am
	goto u
w:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	am = ak
	an = r
	goto v
J:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	ak = q
	goto w
z:
	aA = j + 7330
	goto A
B:
	aB = 1
	goto C
D:
	aC = j + 125401
	goto E
}
func Fn3080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, D, ba, E, F, U, G, V, H, W, I, X, bb, bc, Y int32
	var bd, Z, be, aa, J, ab, bf, ac, bg, ad, K, ae, bh, af, bi, ag int32
	var L, bj, o, bk, bl, bm, p, ah, ai, f, q, aj, ak, r, al, am int32
	var an, s, ao, N, O, P, Q, ap, bn, aq, bo, ar, R, bp, as, bq int32
	var at, S, br, au, bs, av, g, h, i, aw, t, T, ax, bt, ay, az int32
	var d, bu, j, bv, aA, aB, aC, bw, bx, by, u, aD, aE, v, aF, aG int32
	var w, aH, aI, aJ, bz, aK, aL, aM, aN, c, aO, aP, aQ, aR, bA, x int32
	var bB, bC, bD, bE, y, aS, aT, l, aU, aV, aW, aX, aY, aZ, e, z int32
	var a0, a1, A, a2, a3, B, a4, a5, C, a6, a7, n int32
	var a8, bF, bG, k int64
	_, _, _, _ = bm, bu, bv, by
	a9 = m.G0
	b = a9 - 112
	m.G0 = b
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	D = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bF = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 59397
	bv = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aA = j + 6360
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 1 {
		goto B
	}
	aB = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	if l2 < 1 {
		goto D
	}
	aC = j + 30796
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, j+124823, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aJ = m.G1
	Fn2382(m, aJ+59372, 978, aJ+2328)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		n = e
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		n = e
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = e
	goto c
r:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	e = aZ
	goto a
l:
	aU = m.G1
	Fn2382(m, aU+59372, 978, aU+2328)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		e = 0
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	aX = 0
	if aW != 0 {
		e = aX
		goto a
	}
	aY = l
	aZ = aX
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T
	aO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aO {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aO + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aR + 1
I:
	bA = m.G2
	x = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
	y = Fn2888(m, bA+1445, bB, c, bC, bD, bE)
	a = m.M
	if y == 0 {
		l = c
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		e = y
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT == 0 {
		aY = c
		aZ = y
		goto r
	}
	e = y
	goto a
t:
	bz = *(*int32)(unsafe.Add(a, uint32(t)+152))
	aK = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if aK != 0 {
		c = aK
		goto s
	}
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		l = aL
		goto l
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	l = aN
	goto l
d:
	aw = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[86])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[87])))
	if ax < 1 {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bt != 48 {
		goto t
	}
	ay = m.G1
	az = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[87]))) = az
	d = *(*int32)(unsafe.Add(a, uint32(ay+933860+az<<2)+uint32(_consts[91])))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	bu = m.Env.PyObject_Init(m, d, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto s
m:
	f = 0
	switch l2 + -1 {
	case 0:
		N = f
		O = f
		P = f
		goto u
	case 1:
		am = f
		an = f
		goto v
	case 2:
		ak = f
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
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	bb = m.G1
	bc = Fn2878(m, l3, l1+l2<<2, b+64, b+96, l2, E, bb+59397)
	a = m.M
	if bc < 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y != 0 {
		J = Y
		goto K
	}
	bd = m.G31
	Z = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Z {
		goto L
	}
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(be))) = Z + 1
L:
	aa = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	J = aa
K:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab != 0 {
		K = ab
		goto M
	}
	bf = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ac {
		goto N
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ac + 1
N:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	K = ad
M:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae != 0 {
		L = ae
		goto O
	}
	bh = m.G30
	af = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < af {
		goto P
	}
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(bi))) = af + 1
P:
	ag = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	L = ag
O:
	if l2 != 0 {
		g = K
		h = J
		i = L
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bj != 0 {
		g = K
		h = J
		i = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 59397
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125401
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, o+124823, b+32)
	a = m.M
	goto e
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto n
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto p
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto q
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	if O != 0 {
		R = O
		goto V
	}
	bn = m.G31
	aq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < aq {
		goto W
	}
	bo = m.G31
	*(*int32)(unsafe.Add(a, uint32(bo))) = aq + 1
W:
	ar = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	R = ar
V:
	if N != 0 {
		S = N
		goto X
	}
	bp = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < as {
		goto Y
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = as + 1
Y:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	S = at
X:
	if P != 0 {
		g = S
		h = R
		i = P
		goto d
	}
	br = m.G30
	au = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < au {
		goto Z
	}
	bs = m.G30
	*(*int32)(unsafe.Add(a, uint32(bs))) = au + 1
Z:
	av = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	g = S
	h = R
	i = av
	goto d
v:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	N = an
	O = s
	P = am
	goto u
w:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	am = ak
	an = r
	goto v
J:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	ak = q
	goto w
z:
	aA = j + 7330
	goto A
B:
	aB = 1
	goto C
D:
	aC = j + 125401
	goto E
}
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, N, aW, u, O, C, P, D, Q, aX, aY, E, R, F, S int32
	var v, aZ, a0, a1, a2, a3, T, G, H, U, a4, V, W, I, l, n int32
	var a5, a6, a7, a8, X, g, J, Y, a9, c, ba, bb, Z, aa, bc, bd int32
	var d, ab, be, bf, e, ac, K, ad, ae, af, bg, ag, bh, ah, bi, bj int32
	var f, bk, bl, w, h, ai, aj, ak, al, bm, am, L, bn, an, i, p int32
	var q, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, o, j, k, aF, aG, aH, aI, aJ, aK, aL, r, x, aM, aN int32
	var y, aO, aP, s, z, bo, bp, bq, A, aQ, aR, B, aS, aT, aU, t int32
	var br int64
	_, _ = a1, bq
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto m
	}
	O = l1 + l2<<2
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 80310
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30796
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, v+124823, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aU = m.G1
	Fn2382(m, aU+80285, 999, aU+2328)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 80310
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, z+124823, b+32)
	a = m.M
	goto b
A:
	s = l + 2
	goto a
B:
	s = l + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		c = J
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = a9
C:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bb = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[60])))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aa == 0 {
		goto D
	}
	bc = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, g, Z)
	a = m.M
	d = bc
E:
	if d == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto h
	}
	K = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		ae = K
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad
G:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if e == 0 {
		goto o
	}
	bg = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[59])))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ah == 0 {
		goto H
	}
	bi = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	f = bi
I:
	if f != 0 {
		goto J
	}
	o = c
	j = 0
	k = e
i:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if k == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	aL = m.G1
	Fn2382(m, aL+80285, 1000, aL+2328)
	a = m.M
	r = 0
K:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = r
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		t = r
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		t = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = r
	goto d
q:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto L
	}
	G = l2
	H = b + 56 + l2<<2
	U = T
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == 0 {
		s = G
		goto a
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto M
	}
	I = V
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	l = I
	n = b + 56 + I<<2
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a5 == 0 {
		s = l
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a6 != 0 {
		goto O
	}
	s = l + 1
	goto a
x:
	a2 = m.G1
	a3 = Fn2878(m, l3, O, b+64, b+56, l2, u, a2+80310)
	a = m.M
	if a3 < 0 {
		goto b
	}
	goto q
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aX = m.G1
	aY = Fn2878(m, l3, O, b+64, b+56, l2, u, aX+80310)
	a = m.M
	if aY < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a7 == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a8 == 0 {
		goto B
	}
	X = l + 4
	if X != 2 {
		l = X
		n = n + 16
		goto N
	}
	goto e
D:
	bd = m.Env.PyObject_GetAttr(m, g, Z)
	a = m.M
	d = bd
	goto E
o:
	aE = 0
	o = c
	j = aE
	k = aE
	goto i
H:
	bj = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	f = bj
	goto I
J:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G43
	if bk != bl {
		goto T
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
V:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bm = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[61])))
	if am == 0 {
		goto W
	}
	i = am
	p = w
	q = h
	ao = b + 64
	ap = 2
X:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 1
Y:
	ar = m.Env.PyObject_Vectorcall(m, p, ao, ap, i)
	a = m.M
	if q == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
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
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if ar == 0 {
		goto f
	}
	r = ar
	goto K
W:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	o = w
	j = f
	k = e
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	bn = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[61])))
	if an == L {
		o = c
		j = f
		k = e
		goto i
	}
	i = an
	p = c
	q = L
	ao = b + 68
	ap = -2147483647
	goto X
}
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, N, aW, u, O, C, P, D, Q, aX, aY, E, R, F, S int32
	var v, aZ, a0, a1, a2, a3, T, G, H, U, a4, V, W, I, l, n int32
	var a5, a6, a7, a8, X, g, J, Y, a9, c, ba, bb, Z, aa, bc, bd int32
	var d, ab, be, bf, e, ac, K, ad, ae, af, bg, ag, bh, ah, bi, bj int32
	var f, bk, bl, w, h, ai, aj, ak, al, bm, am, L, bn, an, i, p int32
	var q, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, o, j, k, aF, aG, aH, aI, aJ, aK, aL, r, x, aM, aN int32
	var y, aO, aP, s, z, bo, bp, bq, A, aQ, aR, B, aS, aT, aU, t int32
	var br int64
	_, _ = a1, bq
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto m
	}
	O = l1 + l2<<2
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 53182
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30796
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, v+124823, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aU = m.G1
	Fn2382(m, aU+53157, 1016, aU+2328)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 53182
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, z+124823, b+32)
	a = m.M
	goto b
A:
	s = l + 2
	goto a
B:
	s = l + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		c = J
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = a9
C:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bb = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[60])))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aa == 0 {
		goto D
	}
	bc = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, g, Z)
	a = m.M
	d = bc
E:
	if d == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto h
	}
	K = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		ae = K
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad
G:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if e == 0 {
		goto o
	}
	bg = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[59])))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ah == 0 {
		goto H
	}
	bi = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	f = bi
I:
	if f != 0 {
		goto J
	}
	o = c
	j = 0
	k = e
i:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if k == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	aL = m.G1
	Fn2382(m, aL+53157, 1017, aL+2328)
	a = m.M
	r = 0
K:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = r
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		t = r
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		t = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = r
	goto d
q:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto L
	}
	G = l2
	H = b + 56 + l2<<2
	U = T
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == 0 {
		s = G
		goto a
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto M
	}
	I = V
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	l = I
	n = b + 56 + I<<2
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a5 == 0 {
		s = l
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a6 != 0 {
		goto O
	}
	s = l + 1
	goto a
x:
	a2 = m.G1
	a3 = Fn2878(m, l3, O, b+64, b+56, l2, u, a2+53182)
	a = m.M
	if a3 < 0 {
		goto b
	}
	goto q
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aX = m.G1
	aY = Fn2878(m, l3, O, b+64, b+56, l2, u, aX+53182)
	a = m.M
	if aY < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a7 == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a8 == 0 {
		goto B
	}
	X = l + 4
	if X != 2 {
		l = X
		n = n + 16
		goto N
	}
	goto e
D:
	bd = m.Env.PyObject_GetAttr(m, g, Z)
	a = m.M
	d = bd
	goto E
o:
	aE = 0
	o = c
	j = aE
	k = aE
	goto i
H:
	bj = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	f = bj
	goto I
J:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G43
	if bk != bl {
		goto T
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
V:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bm = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[61])))
	if am == 0 {
		goto W
	}
	i = am
	p = w
	q = h
	ao = b + 64
	ap = 2
X:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 1
Y:
	ar = m.Env.PyObject_Vectorcall(m, p, ao, ap, i)
	a = m.M
	if q == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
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
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if ar == 0 {
		goto f
	}
	r = ar
	goto K
W:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	o = w
	j = f
	k = e
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	bn = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[61])))
	if an == L {
		o = c
		j = f
		k = e
		goto i
	}
	i = an
	p = c
	q = L
	ao = b + 68
	ap = -2147483647
	goto X
}
func Fn3090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, N, aW, u, O, C, P, D, Q, aX, aY, E, R, F, S int32
	var v, aZ, a0, a1, a2, a3, T, G, H, U, a4, V, W, I, l, n int32
	var a5, a6, a7, a8, X, g, J, Y, a9, c, ba, bb, Z, aa, bc, bd int32
	var d, ab, be, bf, e, ac, K, ad, ae, af, bg, ag, bh, ah, bi, bj int32
	var f, bk, bl, w, h, ai, aj, ak, al, bm, am, L, bn, an, i, p int32
	var q, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, o, j, k, aF, aG, aH, aI, aJ, aK, aL, r, x, aM, aN int32
	var y, aO, aP, s, z, bo, bp, bq, A, aQ, aR, B, aS, aT, aU, t int32
	var br int64
	_, _ = a1, bq
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto m
	}
	O = l1 + l2<<2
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 4457
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30796
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, v+124823, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aU = m.G1
	Fn2382(m, aU+4432, 1019, aU+2328)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 4457
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, z+124823, b+32)
	a = m.M
	goto b
A:
	s = l + 2
	goto a
B:
	s = l + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		c = J
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = a9
C:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bb = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[60])))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aa == 0 {
		goto D
	}
	bc = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, g, Z)
	a = m.M
	d = bc
E:
	if d == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto h
	}
	K = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		ae = K
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad
G:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if e == 0 {
		goto o
	}
	bg = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[59])))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ah == 0 {
		goto H
	}
	bi = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	f = bi
I:
	if f != 0 {
		goto J
	}
	o = c
	j = 0
	k = e
i:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if k == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	aL = m.G1
	Fn2382(m, aL+4432, 1020, aL+2328)
	a = m.M
	r = 0
K:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = r
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		t = r
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		t = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = r
	goto d
q:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto L
	}
	G = l2
	H = b + 56 + l2<<2
	U = T
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == 0 {
		s = G
		goto a
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto M
	}
	I = V
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	l = I
	n = b + 56 + I<<2
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a5 == 0 {
		s = l
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a6 != 0 {
		goto O
	}
	s = l + 1
	goto a
x:
	a2 = m.G1
	a3 = Fn2878(m, l3, O, b+64, b+56, l2, u, a2+4457)
	a = m.M
	if a3 < 0 {
		goto b
	}
	goto q
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aX = m.G1
	aY = Fn2878(m, l3, O, b+64, b+56, l2, u, aX+4457)
	a = m.M
	if aY < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a7 == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a8 == 0 {
		goto B
	}
	X = l + 4
	if X != 2 {
		l = X
		n = n + 16
		goto N
	}
	goto e
D:
	bd = m.Env.PyObject_GetAttr(m, g, Z)
	a = m.M
	d = bd
	goto E
o:
	aE = 0
	o = c
	j = aE
	k = aE
	goto i
H:
	bj = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	f = bj
	goto I
J:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G43
	if bk != bl {
		goto T
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
V:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bm = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[61])))
	if am == 0 {
		goto W
	}
	i = am
	p = w
	q = h
	ao = b + 64
	ap = 2
X:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 1
Y:
	ar = m.Env.PyObject_Vectorcall(m, p, ao, ap, i)
	a = m.M
	if q == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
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
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if ar == 0 {
		goto f
	}
	r = ar
	goto K
W:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	o = w
	j = f
	k = e
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	bn = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[61])))
	if an == L {
		o = c
		j = f
		k = e
		goto i
	}
	i = an
	p = c
	q = L
	ao = b + 68
	ap = -2147483647
	goto X
}
func Fn3954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aK, b, f, aL, aM, H, aN, aO, aP, I, aQ, A, aR, r, J int32
	var K, aS, aT, aU, L, i, s, N, t, aV, O, aW, aX, aY, aZ, a0 int32
	var P, h, a1, a2, B, C, Q, R, S, T, u, U, n, V, D, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, a3, a4, a5, a6, a7, af, ag, c int32
	var ah, E, ai, aj, ak, a8, a9, ba, bb, bc, o, v, al, am, an, bd int32
	var x, ao, ap, be, p, aq, bf, bg, bh, y, ar, as, at, w, bi, au int32
	var bj, bk, bl, bm, bn, av, aw, k, l, q, ax, ay, z, az, aA, bo int32
	var bp, j, bq, F, aB, br, bs, bt, bu, bv, bw, bx, by, bz, aC, aD int32
	var aE, aF, bA, d, e, aG, aH, g, bB, aI, bC, aJ int32
	_, _, _ = a7, bc, bt
	G = 0
	aK = m.G0
	b = aK - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aJ = G
	}
v:
	m.G0 = b + 48
	return aJ
i:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aJ = bC
	goto v
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3834(m, l0)
	a = m.M
	goto i
a:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bB == 0 {
		goto d
	}
	aI = m.G1
	Fn3951(m)
	a = m.M
	Fn3821(m, aI+53682, g, aI+1858)
	a = m.M
	goto d
b:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		g = d
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = d
	goto a
e:
	m.Env.PyErr_Clear(m)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
w:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[101])))
	j = m.Env.PyObject_VectorcallMethod(m, bp, b+36, int32(-2147483647), aA)
	a = m.M
	Fn3802(m, z)
	a = m.M
	if j != 0 {
		goto x
	}
	g = 80
	goto a
c:
	if l == 0 {
		g = k
		goto a
	}
	d = k
	e = l
	goto b
k:
	ah = l2
	E = ag
l:
	switch E {
	case 0:
		goto y
	default:
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	Fn3802(m, be)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
z:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	y = m.Env.PyObject_VectorcallMethod(m, bh, b+36, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if y != 0 {
		goto A
	}
	k = 78
	l = c
	goto c
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = m.G43
	if a1 == a2 {
		goto B
	}
	u = h
	U = b + 40
	n = 0
	V = -2147483648
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	W = Fn3851(m, u, U, V, D)
	a = m.M
	if n == D {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if W != 0 {
		goto D
	}
	g = 76
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	if l2 != 0 {
		goto E
	}
	s = 77
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if N == 0 {
		k = s
		l = i
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if t == 0 {
		k = s
		l = i
		goto c
	}
	aV = m.G63
	O = *(*int32)(unsafe.Add(a, uint32(aV)))
	if t == O {
		q = i
		goto e
	}
	aW = m.G22
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.G29
	if t == aX {
		k = s
		l = i
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if t == aZ {
		k = s
		l = i
		goto c
	}
	a0 = Fn3858(m, t, O)
	a = m.M
	if a0 == 0 {
		k = s
		l = i
		goto c
	}
	q = i
	goto e
t:
	aM = m.G5
	if l2 == aM {
		goto F
	}
	H = 75
	if l2 == 0 {
		g = H
		goto a
	}
	aN = m.G1
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+79133)
	a = m.M
	g = H
	goto a
F:
	I = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[103])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[104])))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, A, aR)
	a = m.M
	if r == 0 {
		goto G
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		h = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	h = r
	goto f
G:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto o
	}
	aS = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, K, aT)
	a = m.M
	if aU != 0 {
		goto H
	}
	g = 76
	goto a
o:
	L = Fn3824(m, A)
	a = m.M
	if L != 0 {
		h = L
		goto f
	}
	g = 76
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
E:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P + 1
I:
	ag = 1
	c = i
	goto k
B:
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
K:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	u = B
	U = b + 36
	n = C
	V = 1
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if ad == 0 {
		goto L
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae != 0 {
		goto M
	}
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = m.G1
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, a4+30653, b)
	a = m.M
	g = 77
	goto a
M:
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	if af == 0 {
		g = 77
		goto a
	}
	ag = 0
	c = af
	goto k
N:
	ah = bd
	E = 1
	goto l
A:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	E = 0
	goto l
O:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if at == 0 {
		d = o
		e = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if w == 0 {
		d = o
		e = c
		goto b
	}
	bi = m.G63
	au = *(*int32)(unsafe.Add(a, uint32(bi)))
	if w == au {
		q = c
		goto e
	}
	bj = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.G29
	if w == bk {
		d = o
		e = c
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if w == bm {
		d = o
		e = c
		goto b
	}
	bn = Fn3858(m, w, au)
	a = m.M
	if bn != 0 {
		q = c
		goto e
	}
	d = o
	e = c
	goto b
y:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	if aj == 0 {
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if ak != 0 {
		goto Q
	}
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = m.G1
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, a9+30588, b+16)
	a = m.M
	d = 77
	e = c
	goto b
Q:
	o = 77
	v = m.T0[ak].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if v == 0 {
		d = o
		e = c
		goto b
	}
	al = Fn3948(m, l0, v, b+44)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if al == 1 {
		goto R
	}
	if al != 0 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto N
R:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
x:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(bq)+80))
	if F == 0 {
		aB = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 21179
		br = m.G15
		bs = *(*int32)(unsafe.Add(a, uint32(br)))
		bt = m.Env.PyErr_Format(m, bs, aB+77819, b+32)
		a = m.M
		d = 80
		e = j
		goto b
	}
	bu = m.G5
	if F == bu {
		bv = m.G1
		bw = m.G10
		bx = *(*int32)(unsafe.Add(a, uint32(bw)))
		m.Env.PyErr_SetString(m, bx, bv+82006)
		a = m.M
		d = 80
		e = j
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bz = m.Env.PyObject_SetItem(m, F, by, j)
	a = m.M
	if !(0 <= bz) {
		d = 80
		e = j
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		goto d
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aF + 1
	goto d
}
func Fn6441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a5, b, R, S, d, D, a6, E, F, T, G, U, V, W, a7 int32
	var X, a8, Y, a9, Z, ba, aa, p, ab, bb, ac, bc, ad, q, ae, H int32
	var I, af, bd, ag, ah, J, g, h, be, bf, bg, bh, ai, K, aj, L int32
	var ak, bi, al, bj, bk, bl, am, bm, an, bn, i, j, ao, r, N, O int32
	var ap, bo, aq, ar, e, bp, s, bq, br, bs, bt, as, at, au, av, c int32
	var aw, ax, ay, az, aA, bu, k, bv, bw, bx, by, bz, t, aB, aC, l int32
	var aD, aE, aF, aG, aH, aI, f, u, aJ, aK, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, aR, aS, n, y, bA, bB, bC, z, aT, aU, A, aV, aW int32
	var B, aX, aY, C, aZ, a0, a1, a2, a3, o int32
	var a4, bD, bE, P int64
	_, _, _ = bp, bs, bC
	Q = 0
	a5 = m.G0
	b = a5 - 112
	m.G0 = b
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	R = 2
	if R < l2 {
		goto t
	}
	S = R
u:
	d = m.Env.PyTuple_FromArray(m, l1+8, S+-2)
	a = m.M
	if d == 0 {
		o = Q
		goto b
	}
	D = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	bD = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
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
		goto v
	case 1:
		goto w
	default:
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
v:
	V = 2
	if l2 < V {
		goto z
	}
	W = V
A:
	a7 = m.G1
	X = 0
	a8 = Fn6420(m, l3, l1+l2<<2, b+64, 0, b+96, W, E, a7+9655, X)
	a = m.M
	if a8 < X {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y != 0 {
		p = Y
		goto B
	}
	a9 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Z {
		goto C
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z + 1
C:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	p = aa
B:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab != 0 {
		q = ab
		goto D
	}
	bb = m.G61
	ac = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ac {
		goto E
	}
	bc = m.G61
	*(*int32)(unsafe.Add(a, uint32(bc))) = ac + 1
E:
	ad = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	q = ad
D:
	if 1 < l2 {
		i = p
		j = q
		goto c
	}
	ae = (2 - l2) & 3
	if ae == 0 {
		J = l2
		goto F
	}
	H = b + 96 + l2<<2
	I = l2
	af = ae
G:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd == 0 {
		n = I
		goto d
	}
	ag = I + 1
	ah = af + -1
	if ah != 0 {
		H = H + 4
		I = ag
		af = ah
		goto G
	}
	J = ag
F:
	if uint32(l2+1) < 3 {
		i = p
		j = q
		goto c
	}
	g = b + 96 + J<<2
	h = J
H:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be == 0 {
		n = h
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bf != 0 {
		goto I
	}
	n = h + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 9655
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30796
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, y+124823, b+32)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a1 {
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
	Fn6307(m, a3+9628, 160, a3+1716)
	a = m.M
	o = Q
b:
	m.G0 = b + 112
	return o
t:
	S = l2
	goto u
J:
	n = h + 2
	goto d
K:
	n = h + 3
	goto d
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aR {
		o = f
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		o = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = f
	goto b
q:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	f = aI
	goto a
m:
	aD = m.G1
	Fn6307(m, aD+9628, 160, aD+1716)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		f = 0
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	aG = 0
	if aF != 0 {
		f = aG
		goto a
	}
	aH = l
	aI = aG
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aw + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = az + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
P:
	bu = m.G2
	k = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	t = Fn6443(m, bv, bu+3980, bw, c, bx, by, bz)
	a = m.M
	if t == 0 {
		l = c
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		f = t
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aH = c
		aI = t
		goto q
	}
	f = t
	goto a
s:
	bt = *(*int32)(unsafe.Add(a, uint32(r)+152))
	as = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if as != 0 {
		c = as
		goto r
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		l = at
		goto m
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	l = av
	goto m
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 9655
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30796
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, s+124823, b)
	a = m.M
	goto e
c:
	ao = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[113])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[114])))
	if ap < 1 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bo != 28 {
		goto s
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[114]))) = ar
	e = *(*int32)(unsafe.Add(a, uint32(aq+961236+ar<<2)+812))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(e))) = P
	bp = m.Env.PyObject_Init(m, e, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto r
n:
	if l2 < 2 {
		goto Q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	bi = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < al {
		goto T
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = al + 1
T:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = m.G61
	am = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < am {
		goto U
	}
	bm = m.G61
	*(*int32)(unsafe.Add(a, uint32(bm))) = am + 1
U:
	an = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	bn = m.G5
	i = bn
	j = an
	goto c
z:
	W = l2
	goto A
I:
	bg = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bg == 0 {
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bh == 0 {
		goto K
	}
	ai = h + 4
	if ai != 2 {
		g = g + 16
		h = ai
		goto H
	}
	i = p
	j = q
	goto c
}
func Fn6448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a5, b, R, S, d, D, a6, E, F, T, G, U, V, W, a7 int32
	var X, a8, Y, a9, Z, ba, aa, p, ab, bb, ac, bc, ad, q, ae, H int32
	var I, af, bd, ag, ah, J, g, h, be, bf, bg, bh, ai, K, aj, L int32
	var ak, bi, al, bj, bk, bl, am, bm, an, bn, i, j, ao, r, N, O int32
	var ap, bo, aq, ar, e, bp, s, bq, br, bs, bt, as, at, au, av, c int32
	var aw, ax, ay, az, aA, bu, k, bv, bw, bx, by, bz, t, aB, aC, l int32
	var aD, aE, aF, aG, aH, aI, f, u, aJ, aK, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, aR, aS, n, y, bA, bB, bC, z, aT, aU, A, aV, aW int32
	var B, aX, aY, C, aZ, a0, a1, a2, a3, o int32
	var a4, bD, bE, P int64
	_, _, _ = bp, bs, bC
	Q = 0
	a5 = m.G0
	b = a5 - 112
	m.G0 = b
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	R = 2
	if R < l2 {
		goto t
	}
	S = R
u:
	d = m.Env.PyTuple_FromArray(m, l1+8, S+-2)
	a = m.M
	if d == 0 {
		o = Q
		goto b
	}
	D = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	bD = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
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
		goto v
	case 1:
		goto w
	default:
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
v:
	V = 2
	if l2 < V {
		goto z
	}
	W = V
A:
	a7 = m.G1
	X = 0
	a8 = Fn6420(m, l3, l1+l2<<2, b+64, 0, b+96, W, E, a7+9655, X)
	a = m.M
	if a8 < X {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y != 0 {
		p = Y
		goto B
	}
	a9 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Z {
		goto C
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z + 1
C:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	p = aa
B:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab != 0 {
		q = ab
		goto D
	}
	bb = m.G30
	ac = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ac {
		goto E
	}
	bc = m.G30
	*(*int32)(unsafe.Add(a, uint32(bc))) = ac + 1
E:
	ad = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	q = ad
D:
	if 1 < l2 {
		i = p
		j = q
		goto c
	}
	ae = (2 - l2) & 3
	if ae == 0 {
		J = l2
		goto F
	}
	H = b + 96 + l2<<2
	I = l2
	af = ae
G:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd == 0 {
		n = I
		goto d
	}
	ag = I + 1
	ah = af + -1
	if ah != 0 {
		H = H + 4
		I = ag
		af = ah
		goto G
	}
	J = ag
F:
	if uint32(l2+1) < 3 {
		i = p
		j = q
		goto c
	}
	g = b + 96 + J<<2
	h = J
H:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be == 0 {
		n = h
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bf != 0 {
		goto I
	}
	n = h + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 9655
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30796
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, y+124823, b+32)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a1 {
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
	Fn6307(m, a3+9628, 178, a3+1716)
	a = m.M
	o = Q
b:
	m.G0 = b + 112
	return o
t:
	S = l2
	goto u
J:
	n = h + 2
	goto d
K:
	n = h + 3
	goto d
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aR {
		o = f
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		o = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = f
	goto b
q:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	f = aI
	goto a
m:
	aD = m.G1
	Fn6307(m, aD+9628, 178, aD+1716)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		f = 0
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	aG = 0
	if aF != 0 {
		f = aG
		goto a
	}
	aH = l
	aI = aG
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aw + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = az + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
P:
	bu = m.G2
	k = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	t = Fn6443(m, bv, bu+3982, bw, c, bx, by, bz)
	a = m.M
	if t == 0 {
		l = c
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		f = t
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aH = c
		aI = t
		goto q
	}
	f = t
	goto a
s:
	bt = *(*int32)(unsafe.Add(a, uint32(r)+152))
	as = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if as != 0 {
		c = as
		goto r
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		l = at
		goto m
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	l = av
	goto m
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 9655
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30796
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, s+124823, b)
	a = m.M
	goto e
c:
	ao = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[116])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[117])))
	if ap < 1 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bo != 28 {
		goto s
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[117]))) = ar
	e = *(*int32)(unsafe.Add(a, uint32(aq+961236+ar<<2)+884))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(e))) = P
	bp = m.Env.PyObject_Init(m, e, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto r
n:
	if l2 < 2 {
		goto Q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	bi = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < al {
		goto T
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = al + 1
T:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < am {
		goto U
	}
	bm = m.G30
	*(*int32)(unsafe.Add(a, uint32(bm))) = am + 1
U:
	an = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	bn = m.G5
	i = bn
	j = an
	goto c
z:
	W = l2
	goto A
I:
	bg = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bg == 0 {
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bh == 0 {
		goto K
	}
	ai = h + 4
	if ai != 2 {
		g = g + 16
		h = ai
		goto H
	}
	i = p
	j = q
	goto c
}
func Fn8650(m *base.Module, l0 int32) {
	a := m.M
	var a1, a2, a3, a4, a5, a6, a7, b, K, L, c, N, O, d, P, Q int32
	var e, R, S, f, T, U, g, V, W, h, X, Y, i, Z, aa, j int32
	var ab, ac, k, ad, ae, l, af, ag, n, ah, ai, o, aj, ak, p, al int32
	var am, q, an, ao, r, ap, aq, s, ar, as, t, at, au, u, av, aw int32
	var v, ax, ay, w, az, aA, x, aB, aC, y, aD, aE, z, aF, aG, A int32
	var aH, aI, B, aJ, aK, C, aL, aM, D, aN, aO, E, aP, aQ, F, aR int32
	var aS, G, aT, aU, H, aV, aW, I, aX, aY, a8, aZ, J, a9, a0, ba int32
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
	if a6 != a4+5384 {
		goto a
	}
	a7 = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if a7 != 0 {
		goto I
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
	G = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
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
	H = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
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
	I = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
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
	a8 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[118])))
	if 7 < J {
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if a9 != 144 {
		goto J
	}
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[118]))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(a0+977188+J<<2+952))) = l0
	return
I:
	return
J:
	ba = *(*int32)(unsafe.Add(a, uint32(aZ)+160))
	m.T0[ba].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto I
}
func Fn10976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aR, b, F, x, y, G, aS, aT, H, aU, I, aV, J, z, K int32
	var aW, L, aX, N, A, aY, j, aZ, a0, a1, k, O, P, B, Q, a2 int32
	var l, a3, R, a4, C, n, o, S, c, a5, D, a6, h, T, p, a7 int32
	var a8, a9, q, U, V, r, W, X, Y, Z, ba, bb, bc, aa, e, bd int32
	var ab, be, ac, bf, bg, f, s, ad, bh, ae, bi, af, bj, bk, ag, t int32
	var ah, bl, ai, bm, aj, bn, bo, ak, bp, al, bq, am, br, bs, an, bt int32
	var ao, bu, ap, bv, bw, bx, by, aq, bz, ar, bA, as, bB, bC, bD, bE int32
	var at, au, av, aw, bF, ax, bG, bH, ay, bI, az, bJ, aA, bK, bL, bM int32
	var bN, aB, aC, aD, aE, aF, aG, aH, aI, aJ, d, aK, g, u, aL, aM int32
	var v, aN, aO, w, aP, aQ, i int32
	var bO, bP int64
	_, _ = a1, a9
	E = 0
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == E {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, p+124823, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	Y = m.G1
	Fn10888(m, Y+101998, 50, Y+1175)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		i = g
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		i = g
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = g
	goto c
a:
	aK = m.G1
	Fn10888(m, aK+101998, d, aK+1175)
	a = m.M
	g = 0
	goto g
j:
	d = 51
	goto a
k:
	bd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[123])))
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ac == 0 {
		goto u
	}
	bf = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, ab)
	a = m.M
	f = bf
v:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto w
	}
	if 1073741823 < s {
		goto o
	}
	ad = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bh = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[124])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bi)+76))
	if af == 0 {
		goto x
	}
	bj = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, f)
	a = m.M
	ag = bj
y:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag < 0 {
		goto z
	}
	if 1073741823 < t {
		goto p
	}
	ah = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bl = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[125])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if aj == 0 {
		goto A
	}
	bn = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, o)
	a = m.M
	ak = bn
B:
	if 0 <= ak {
		goto C
	}
	d = 52
	goto a
D:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto E
	}
	ba = m.G11
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, Z, bb)
	a = m.M
	if bc == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	aa = Fn10890(m, D)
	a = m.M
	if aa == 0 {
		goto j
	}
	e = aa
	goto k
l:
	S = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[121])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[122])))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, a5, D, a6)
	a = m.M
	if h == 0 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		e = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
	e = h
	goto k
m:
	if l2 != 1 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	a2 = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(a2)))
	if l < 1073741824 {
		goto G
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
q:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	n = C
	o = C
	goto l
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
n:
	aS = m.G1
	aT = Fn10977(m, l3, l1+l2<<2, b+64, b+80, l2, x, aS+104311)
	a = m.M
	if aT < 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H != 0 {
		z = H
		goto H
	}
	aU = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < I {
		goto I
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = I + 1
I:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	z = J
H:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K != 0 {
		A = K
		goto J
	}
	aW = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < L {
		goto K
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = L + 1
K:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	A = N
J:
	if l2 != 0 {
		n = A
		o = z
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aY != 0 {
		n = A
		o = z
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, j+124823, b+32)
	a = m.M
	goto d
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto n
G:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	if l == 1073741823 {
		goto q
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = l + 2
	goto q
u:
	bg = m.Env.PyObject_GetAttr(m, e, ab)
	a = m.M
	f = bg
	goto v
r:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto j
z:
	aH = 51
	if 1073741823 < t {
		d = aH
		goto a
	}
	aI = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		d = aH
		goto a
	}
	aJ = f
	goto r
w:
	aF = 51
	if 1073741823 < s {
		d = aF
		goto a
	}
	aG = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG == 0 {
		aJ = e
		goto r
	}
	d = aF
	goto a
x:
	bk = m.Env.PyObject_SetAttr(m, c, ae, f)
	a = m.M
	ag = bk
	goto y
A:
	bo = m.Env.PyObject_SetAttr(m, c, ai, o)
	a = m.M
	ak = bo
	goto B
C:
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[126])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if am == 0 {
		goto M
	}
	br = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, n)
	a = m.M
	an = br
N:
	if 0 <= an {
		goto O
	}
	d = 53
	goto a
M:
	bs = m.Env.PyObject_SetAttr(m, c, al, n)
	a = m.M
	an = bs
	goto N
O:
	bt = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[127])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if ap == 0 {
		goto P
	}
	bv = m.G5
	bw = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, bv)
	a = m.M
	aq = bw
Q:
	if 0 <= aq {
		goto R
	}
	d = 54
	goto a
P:
	bx = m.G5
	by = m.Env.PyObject_SetAttr(m, c, ao, bx)
	a = m.M
	aq = by
	goto Q
R:
	bz = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[128])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bA)+76))
	if as == 0 {
		goto S
	}
	bB = m.G5
	bC = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, bB)
	a = m.M
	at = bC
T:
	if 0 <= at {
		goto U
	}
	d = 55
	goto a
S:
	bD = m.G5
	bE = m.Env.PyObject_SetAttr(m, c, ar, bD)
	a = m.M
	at = bE
	goto T
U:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[130])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	if ax == 0 {
		goto V
	}
	bG = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, av)
	a = m.M
	ay = bG
W:
	if 0 <= ay {
		goto X
	}
	d = 56
	goto a
V:
	bH = m.Env.PyObject_SetAttr(m, c, aw, av)
	a = m.M
	ay = bH
	goto W
X:
	bI = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[131])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	if aA == 0 {
		goto Y
	}
	bK = m.G30
	bL = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, bK)
	a = m.M
	aB = bL
Z:
	if 0 <= aB {
		goto aa
	}
	d = 57
	goto a
Y:
	bM = m.G30
	bN = m.Env.PyObject_SetAttr(m, c, az, bM)
	a = m.M
	aB = bN
	goto Z
aa:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		g = aC
		goto g
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	g = aE
	goto g
}
func Fn11325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aV, b, aW, y, z, D, aX, aY, j, r, aZ, a0, a1, s, E int32
	var c, a2, F, a3, G, a4, t, a5, a6, a7, H, I, a8, f, J, a9 int32
	var ba, bb, bc, K, L, N, O, bd, P, be, Q, bf, bg, g, bh, bi int32
	var bj, bk, R, S, T, U, bl, V, bm, W, bn, bo, bp, bq, X, br int32
	var Y, bs, Z, bt, bu, h, bv, bw, bx, by, aa, ab, ac, ad, bz, ae int32
	var bA, af, bB, bC, d, u, ag, ah, bD, A, bE, o, ai, aj, bF, bG int32
	var bH, ak, i, bI, al, bJ, am, bK, bL, k, an, ao, bM, bN, v, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, p, az, B, aA, aB, aC, aD int32
	var aE, aF, aG, w, x, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ int32
	var aR, l, n, aS, aT, aU, q int32
	var bO int64
	_, _ = a1, a7
	C = 0
	aV = m.G0
	b = aV - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aW = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	if l3 == C {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 66172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125401
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+124823, b)
	a = m.M
b:
	aU = m.G1
	Fn11032(m, aU+65976, 1182, aU+933)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
j:
	J = 1183
	if f == 0 {
		e = J
		goto a
	}
	a9 = m.G31
	if f == a9 {
		goto k
	}
	ba = m.G30
	if f == ba {
		goto k
	}
	bb = m.G5
	if f != bb {
		goto E
	}
k:
	bc = m.G31
	L = base.B2i32(f == bc)
F:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if L != 0 {
		goto m
	}
	bd = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[134])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if Q == 0 {
		goto G
	}
	bf = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	g = bf
H:
	if g == 0 {
		e = J
		goto a
	}
	bh = m.G31
	if g == bh {
		goto n
	}
	bi = m.G30
	if g == bi {
		goto n
	}
	bj = m.G5
	if g != bj {
		goto I
	}
n:
	bk = m.G31
	S = base.B2i32(g == bk)
J:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if S != 0 {
		goto m
	}
	bl = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[134])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if W == 0 {
		goto K
	}
	bn = m.G31
	bo = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, bn)
	a = m.M
	X = bo
L:
	if 0 <= X {
		goto M
	}
	e = 1185
a:
	aL = m.G1
	Fn11032(m, aL+65976, e, aL+933)
	a = m.M
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN != 0 {
		l = aN
		n = aM
		goto d
	}
	q = aM
	goto c
N:
	a8 = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	f = a8
	goto j
O:
	if j == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
e:
	a2 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[133])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if G == 0 {
		goto N
	}
	a4 = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	f = a4
	goto j
h:
	if l2 != 1 {
		goto D
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto e
i:
	aX = m.G1
	aY = Fn11199(m, l3, l1+l2<<2, b+56, b+52, l2, y, aX+66172)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY < 0 {
		goto O
	}
	if l2 != 0 {
		c = j
		goto e
	}
	if j != 0 {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 66172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125401
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+124823, b+32)
	a = m.M
	goto b
C:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < D {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = D + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto i
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		q = n
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		q = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = n
	goto c
p:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	l = c
	n = aR
	goto d
m:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741824 <= aP {
		l = c
		n = aO
		goto d
	}
	aQ = aP
	goto p
q:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	e = aK
	goto a
r:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		e = x
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		e = x
		goto a
	}
	aJ = w
	aK = x
	goto q
s:
	w = aG
	x = 1183
	goto r
E:
	K = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if K < 0 {
		aG = f
		goto s
	}
	L = K
	goto F
G:
	bg = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	g = bg
	goto H
I:
	R = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if R < 0 {
		aG = g
		goto s
	}
	S = R
	goto J
K:
	bp = m.G31
	bq = m.Env.PyObject_SetAttr(m, c, V, bp)
	a = m.M
	X = bq
	goto L
M:
	br = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[135])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if Z == 0 {
		goto R
	}
	bt = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	h = bt
S:
	if h != 0 {
		goto T
	}
	e = 1186
	goto a
R:
	bu = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	h = bu
	goto S
T:
	bv = m.G31
	if h == bv {
		goto t
	}
	bw = m.G30
	if h == bw {
		goto t
	}
	bx = m.G5
	if h != bx {
		goto U
	}
t:
	by = m.G31
	ab = base.B2i32(h == by)
V:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if ab != 0 {
		goto f
	}
	bz = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[136])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if af == 0 {
		goto W
	}
	bB = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = bB
X:
	u = 1187
	if d == 0 {
		e = u
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
Y:
	ah = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[137])))
	A = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[138])))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bD, A, bE)
	a = m.M
	if o == 0 {
		goto Z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		i = o
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
	i = o
v:
	bI = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[139])))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if am == 0 {
		goto aa
	}
	bK = m.T0[am].(func(*base.Module, int32, int32) int32)(m, i, al)
	a = m.M
	k = bK
ab:
	if k == 0 {
		p = i
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto x
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	v = m.Env.PyObject_VectorcallMethod(m, bN, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto y
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto z
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto A
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if v == 0 {
		e = u
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741824 <= ay {
		l = c
		n = ax
		goto d
	}
	aQ = ay
	goto p
U:
	aa = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aa {
		ab = aa
		goto V
	}
	w = h
	x = 1186
	goto r
w:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto g
	}
	B = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		aB = B
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA
ac:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if p == 0 {
		e = u
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		e = u
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	aF = 1187
	if aE == 0 {
		aJ = p
		aK = aF
		goto q
	}
	e = aF
	goto a
B:
	p = 0
	goto w
W:
	bC = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = bC
	goto X
Z:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto ad
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, aj, bG)
	a = m.M
	if bH == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	ak = Fn11053(m, A)
	a = m.M
	if ak == 0 {
		goto B
	}
	i = ak
	goto v
aa:
	bL = m.Env.PyObject_GetAttr(m, i, al)
	a = m.M
	k = bL
	goto ab
}
func Fn14608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aZ, b, O, B, C, P, D, Q, E, R, a0, a1, S, a2, T int32
	var a3, U, p, a4, F, a5, q, V, G, H, W, I, X, a6, Y, a7 int32
	var Z, i, a8, aa, ab, a9, ba, bb, f, ac, bc, bd, ad, be, bf, ae int32
	var bg, bh, j, af, ag, ah, bi, ai, bj, J, bk, k, aj, ak, bl, bm int32
	var bn, al, e, bo, r, am, bp, an, bq, K, br, l, ao, ap, bs, bt int32
	var bu, aq, ar, as, at, au, d, bv, bw, L, N, av, aw, ax, ay, g int32
	var n, az, aA, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, c, aK, h int32
	var t, aL, aM, u, aN, aO, v, aP, aQ, aR, w, bx, by, bz, x, aS int32
	var aT, y, aU, aV, z, aW, aX, aY, o int32
	var bA, bB int64
	_, _, _ = a8, bb, bz
	A = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == A {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 80698
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30796
	a8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	aa = i + 6360
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if l2 < 2 {
		goto E
	}
	ab = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, i+124823, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aY = m.G1
	Fn14569(m, aY+80690, 12, aY+2579)
	a = m.M
	o = 0
d:
	m.G0 = b + 96
	return o
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 80698
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, w+124823, b+32)
	a = m.M
	goto f
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+64))
	if bd != 0 {
		goto G
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	ae = 14
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	j = Fn14568(m, bh, b+68, -2147483647)
	a = m.M
	if j == ad {
		c = ae
		goto a
	}
	Fn14610(m, j, 0)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		c = ae
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	ah = 14
	if ag == 0 {
		at = j
		au = ah
		goto r
	}
	c = ah
a:
	aK = m.G1
	Fn14569(m, aK+80690, c, aK+2579)
	a = m.M
	h = 0
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		o = h
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		o = h
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = h
	goto d
m:
	switch l2 + -2 {
	case 0:
		G = A
		goto t
	case 1:
		goto H
	default:
		goto B
	}
n:
	a0 = m.G1
	a1 = Fn14609(m, l3, l1+l2<<2, b+64, b+80, l2, B, a0+80698)
	a = m.M
	if a1 < 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		p = S
		goto I
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto J
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
J:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	p = U
I:
	if 1 < uint32(l2) {
		f = p
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a4 == 0 {
		aR = l2
		goto q
	}
	F = l2 + 1
	if F == 2 {
		f = p
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+80+F<<2)))
	if a5 == 0 {
		aR = F
		goto q
	}
	f = p
	goto b
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto n
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto o
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto p
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if G != 0 {
		f = G
		goto b
	}
	a6 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Y {
		goto P
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = Y + 1
P:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	f = Z
	goto b
H:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	G = q
	goto t
C:
	aa = i + 7330
	goto D
E:
	ab = 2
	goto F
e:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		h = aH
		goto s
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	h = aJ
	goto s
k:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G43
	if bv == bw {
		goto R
	}
	g = 0
	n = d
	az = b + 68
	aA = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	s = Fn14568(m, n, az, aA)
	a = m.M
	if g == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if s != 0 {
		goto T
	}
	c = 20
	goto a
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	c = au
	goto a
G:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[143])))
	J = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[144])))
	bk = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bj, J, bk)
	a = m.M
	if k == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		e = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	e = k
v:
	bo = m.Env.PyObject_SetItem(m, e, bi, ac)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo < 0 {
		goto V
	}
	if 1073741823 < r {
		goto w
	}
	am = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bp = m.G5
	if f == bp {
		goto e
	}
	an = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[143])))
	K = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[145])))
	br = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bq, K, br)
	a = m.M
	if l == 0 {
		goto W
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		d = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	d = l
	goto k
U:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto x
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, ak, bm)
	a = m.M
	if bn != 0 {
		goto X
	}
	c = 15
	goto a
x:
	al = Fn14575(m, J)
	a = m.M
	if al != 0 {
		e = al
		goto v
	}
	c = 15
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
V:
	if r <= 1073741823 {
		goto Y
	}
	c = 15
	goto a
W:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto y
	}
	bs = m.G11
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ap, bt)
	a = m.M
	if bu != 0 {
		goto Z
	}
	c = 20
	goto a
y:
	aq = Fn14575(m, K)
	a = m.M
	if aq != 0 {
		d = aq
		goto k
	}
	c = 20
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Y:
	ar = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = 15
	if ar != 0 {
		c = as
		goto a
	}
	at = e
	au = as
	goto r
R:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	g = N
	n = L
	az = b + 64
	aA = 2
	goto S
T:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
}
