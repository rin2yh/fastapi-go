//go:build !arm64 && !amd64

package p105

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p104"
	"unsafe"
)

func Fn645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 90774
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24710
	a9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	ah = i + 5792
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
	bc = m.Env.PyErr_Format(m, bb, i+98279, b)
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
	Fn393(m, aZ+90755, 1304, aZ+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 90774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+98279, b+32)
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
	c = Fn404(m, l, as, at)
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
	Fn393(m, aJ+90755, t, aJ+1936)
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
	a2 = Fn529(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a1+90774, H)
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
	ah = i + 6863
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
	an = Fn415(m, N)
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
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 76850
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24710
	a9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	ah = i + 5792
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
	bc = m.Env.PyErr_Format(m, bb, i+98279, b)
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
	Fn393(m, aZ+76831, 1466, aZ+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 76850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+98279, b+32)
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
	c = Fn404(m, l, as, at)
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
	Fn393(m, aJ+76831, t, aJ+1936)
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
	a2 = Fn529(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a1+76850, H)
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
	ah = i + 6863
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
	an = Fn415(m, N)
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
func Fn658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 90416
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24710
	a9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	ah = i + 5792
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
	bc = m.Env.PyErr_Format(m, bb, i+98279, b)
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
	Fn393(m, aZ+90397, 1509, aZ+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 90416
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+98279, b+32)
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
	c = Fn404(m, l, as, at)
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
	Fn393(m, aJ+90397, t, aJ+1936)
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
	a2 = Fn529(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a1+90416, H)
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
	ah = i + 6863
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
	an = Fn415(m, N)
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
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 90477
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24710
	a9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	ah = i + 5792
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
	bc = m.Env.PyErr_Format(m, bb, i+98279, b)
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
	Fn393(m, aZ+90458, 1543, aZ+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 90477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+98279, b+32)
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
	c = Fn404(m, l, as, at)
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
	Fn393(m, aJ+90458, t, aJ+1936)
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
	a2 = Fn529(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a1+90477, H)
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
	ah = i + 6863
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
	an = Fn415(m, N)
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
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 76785
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24710
	a9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	ah = i + 5792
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
	bc = m.Env.PyErr_Format(m, bb, i+98279, b)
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
	Fn393(m, aZ+76766, 1655, aZ+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 76785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+98279, b+32)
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
	c = Fn404(m, l, as, at)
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
	Fn393(m, aJ+76766, t, aJ+1936)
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
	a2 = Fn529(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a1+76785, H)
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
	ah = i + 6863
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
	an = Fn415(m, N)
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
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, o+98279, b)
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
	Fn393(m, aY+78315, 3947, aY+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+98279, b+32)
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
	p = Fn404(m, j, as, at)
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
	a8 = Fn529(m, l3, S, b+64, J, b+96, l2, n, a7+78436, J)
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
	a3 = Fn529(m, l3, S, b+64, E, b+96, l2, n, a2+78436, E)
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
	Fn393(m, aH+78315, 3948, aH+1936)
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
	al = Fn415(m, P)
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
func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bh = Fn529(m, l3, l1+l2<<2, b+56, 0, b+52, W, J, bg+22229, X)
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
	j = Fn543(m, c, A, A)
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
	Fn393(m, a2+22210, s, a2+1936)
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
	Fn393(m, bd+22210, 4138, bd+1936)
	a = m.M
	x = I
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 22229
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 98896
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, H+98279, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 22229
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 98896
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+98279, b)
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
	av = Fn536(m, c, au)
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
	bz = Fn445(m, aI, by)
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
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 16477
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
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
	Fn393(m, aV+16429, 5078, aV+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 16477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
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
	n = 5095
a:
	aK = m.G1
	Fn393(m, aK+16429, n, aK+1936)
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
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+16477, K)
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
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+16477, H)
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
	n = 5095
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5095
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
	k = 5095
	goto c
V:
	i = d
	j = d
	k = 5096
	goto c
G:
	R = 5095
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
	n = 5096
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
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 56393
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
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
	Fn393(m, aV+56345, 5133, aV+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 56393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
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
	n = 5154
a:
	aK = m.G1
	Fn393(m, aK+56345, n, aK+1936)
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
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+56393, K)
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
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+56393, H)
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
	n = 5154
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5154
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
	k = 5154
	goto c
V:
	i = d
	j = d
	k = 5155
	goto c
G:
	R = 5154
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
	n = 5155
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
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 19467
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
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
	Fn393(m, aV+19416, 5157, aV+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 19467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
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
	n = 5204
a:
	aK = m.G1
	Fn393(m, aK+19416, n, aK+1936)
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
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+19467, K)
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
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+19467, H)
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
	n = 5204
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5204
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
	k = 5204
	goto c
V:
	i = d
	j = d
	k = 5205
	goto c
G:
	R = 5204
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
	n = 5205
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
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 16506
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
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
	Fn393(m, aV+16487, 5207, aV+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 16506
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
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
	n = 5221
a:
	aK = m.G1
	Fn393(m, aK+16487, n, aK+1936)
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
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+16506, K)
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
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+16506, H)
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
	n = 5221
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5221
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
	k = 5221
	goto c
V:
	i = d
	j = d
	k = 5222
	goto c
G:
	R = 5221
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
	n = 5222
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 7036
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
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
	Fn393(m, aV+6993, 5544, aV+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 7036
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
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
	Fn393(m, aK+6993, n, aK+1936)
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
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+7036, K)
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
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+7036, H)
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
	ah = Fn415(m, P)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 52818
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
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
	Fn393(m, aV+52766, 5599, aV+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 52818
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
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
	Fn393(m, aK+52766, n, aK+1936)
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
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+52818, K)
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
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+52818, H)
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
	ah = Fn415(m, P)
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[27])))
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
func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 52752
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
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
	Fn393(m, aV+52733, 5627, aV+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 52752
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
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
	Fn393(m, aK+52733, n, aK+1936)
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
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+52752, K)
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
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+52752, H)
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
	ah = Fn415(m, P)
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[28])))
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
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 15673
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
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
	Fn393(m, aV+15617, 5635, aV+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 15673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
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
	Fn393(m, aK+15617, n, aK+1936)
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
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+15673, K)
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
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+15673, H)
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
	ah = Fn415(m, P)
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[29])))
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
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 57307
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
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
	Fn393(m, aV+57251, 5665, aV+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 57307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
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
	Fn393(m, aK+57251, n, aK+1936)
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
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+57307, K)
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
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+57307, H)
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
	ah = Fn415(m, P)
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[30])))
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
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, K, aT, r, L, z, N, A, O, aU, aV, B, P, C, Q int32
	var s, aW, aX, aY, aZ, a0, R, D, E, S, a1, T, U, F, e, f int32
	var a2, a3, a4, a5, V, a6, W, a7, g, a8, X, a9, ba, c, Y, Z int32
	var bb, G, bc, k, aa, ab, bd, be, bf, ac, d, bg, ad, bh, ae, bi int32
	var bj, h, bk, bl, H, I, af, ag, ah, ai, i, l, aj, ak, n, al int32
	var am, an, ao, ap, aq, bm, bn, t, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, o, aC, J, aD, aE, aF, aG, aH, aI, j, u, aJ, aK int32
	var v, aL, aM, p, w, bo, bp, bq, x, aN, aO, y, aP, aQ, aR, q int32
	var br int64
	_, _ = aY, bq
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	br = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 74049
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24710
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, s+98279, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aR = m.G1
	Fn941(m, aR+74029, 45, aR+825)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 74049
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, w+98279, b+32)
	a = m.M
	goto c
B:
	p = e + 2
	goto b
C:
	p = e + 3
	goto b
f:
	a6 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[33])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if X == 0 {
		goto D
	}
	a9 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = a9
E:
	if c == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
F:
	Z = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[34])))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[35])))
	bc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bb, G, bc)
	a = m.M
	if k == 0 {
		goto G
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	d = k
n:
	bg = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[36])))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ae == 0 {
		goto H
	}
	bi = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	h = bi
I:
	if h == 0 {
		o = d
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G43
	if bk == bl {
		goto J
	}
	i = 0
	l = d
	aj = b + 68
	ak = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	n = Fn966(m, l, aj, ak)
	a = m.M
	if i == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if n == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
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
	if t == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		j = az
		goto v
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	j = aB
v:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		q = j
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		q = j
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		q = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = j
	goto e
w:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	S = R
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a1 == 0 {
		p = D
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
	e = F
	f = b + 56 + F<<2
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2 == 0 {
		p = e
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a3 != 0 {
		goto O
	}
	p = e + 1
	goto b
y:
	aZ = m.G1
	a0 = Fn1073(m, l3, L, b+64, b+56, l2, r, aZ+74049)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto w
l:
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
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aU = m.G1
	aV = Fn1073(m, l3, L, b+64, b+56, l2, r, aU+74049)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a4 == 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a5 == 0 {
		goto C
	}
	V = e + 4
	if V != 2 {
		e = V
		f = f + 16
		goto N
	}
	goto f
D:
	ba = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = ba
	goto E
a:
	aI = m.G1
	Fn941(m, aI+74029, 46, aI+825)
	a = m.M
	j = 0
	goto v
o:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto k
	}
	J = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		aE = J
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD
T:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if o == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
i:
	o = 0
	goto o
G:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto U
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ab, be)
	a = m.M
	if bf == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ac = Fn948(m, G)
	a = m.M
	if ac == 0 {
		goto i
	}
	d = ac
	goto n
H:
	bj = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	h = bj
	goto I
J:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
V:
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
W:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto x
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	i = I
	l = H
	aj = b + 64
	ak = 3
	goto K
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 89570
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+98279, b)
	a = m.M
b:
	aP = m.G1
	Fn1375(m, aP+89545, 267, aP+2201)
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
	Fn1375(m, aM+89545, d, aM+2201)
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
	aT = Fn1500(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aS+89570, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 89570
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+98279, b+32)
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
	g = Fn1367(m, q, aq, ar)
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
	p = Fn1367(m, bl, b+60, -2147483647)
	a = m.M
	if p == ab {
		d = ac
		goto a
	}
	ad = 0
	Fn1408(m, p, ad, ad)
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
	aa = Fn1378(m, F)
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
func Fn1564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, N, aT, s, O, z, P, A, Q, B, aU, aV, C, R, D int32
	var S, t, aW, aX, aY, E, aZ, a0, T, F, G, U, a1, V, W, H int32
	var f, g, a2, a3, a4, a5, X, c, Y, a6, Z, a7, I, a8, i, aa int32
	var ab, a9, ba, bb, ac, e, bc, ad, bd, ae, be, bf, d, af, ag, ah int32
	var J, bg, bh, j, ai, aj, bi, bj, K, L, ak, al, am, an, h, k int32
	var ao, ap, l, aq, ar, as, at, au, av, bk, bl, aw, ax, ay, az, aA int32
	var aB, n, o, aC, aD, aE, aF, aG, aH, aI, p, u, aJ, aK, v, aL int32
	var aM, q, w, bm, bn, bo, x, aN, aO, y, aP, aQ, aR, r int32
	var bp int64
	_, _ = aY, bo
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	bp = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 83401
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+98279, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aR = m.G1
	Fn1375(m, aR+83331, 507, aR+2201)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 83401
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, w+98279, b+32)
	a = m.M
	goto b
C:
	q = f + 2
	goto a
D:
	q = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Z = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[42])))
	I = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[43])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a7, I, a8)
	a = m.M
	if i == 0 {
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		e = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	e = i
n:
	bc = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[47])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ae == 0 {
		goto G
	}
	be = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	d = be
H:
	if d == 0 {
		aB = e
		goto o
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
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
I:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), J)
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
	if j == 0 {
		n = J
		o = d
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G43
	if bi == bj {
		goto J
	}
	h = 0
	k = d
	ao = b + 68
	ap = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	l = Fn1367(m, k, ao, ap)
	a = m.M
	if h == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if l == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, bl, b+64, int32(-2147483646), int32(0))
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
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if aw != 0 {
		p = aw
		goto L
	}
f:
	aI = m.G1
	Fn1375(m, aI+83331, 508, aI+2201)
	a = m.M
	p = 0
L:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		r = p
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		r = p
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		r = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = p
	goto d
w:
	T = (2 - l2) & 3
	if T == 0 {
		H = l2
		goto M
	}
	F = l2
	G = b + 56 + l2<<2
	U = T
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 == 0 {
		q = F
		goto a
	}
	V = F + 1
	W = U + -1
	if W != 0 {
		F = V
		G = G + 4
		U = W
		goto N
	}
	H = V
M:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = H
	g = b + 56 + H<<2
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a2 == 0 {
		q = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a3 != 0 {
		goto P
	}
	q = f + 1
	goto a
z:
	E = 0
	aZ = m.G1
	a0 = Fn1500(m, l3, O, b+64, E, b+56, l2, s, aZ+83401, E)
	a = m.M
	if a0 < E {
		goto b
	}
	goto w
l:
	if l2 != 2 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = 0
	aU = m.G1
	aV = Fn1500(m, l3, O, b+64, B, b+56, l2, s, aU+83401, B)
	a = m.M
	if aV < B {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto w
A:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a4 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a5 == 0 {
		goto D
	}
	X = f + 4
	if X != 2 {
		f = X
		g = g + 16
		goto O
	}
	goto e
r:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if n == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
o:
	n = aB
	o = 0
	goto r
i:
	aB = 0
	goto o
F:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto U
	}
	a9 = m.G11
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ab, ba)
	a = m.M
	if bb == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ac = Fn1378(m, I)
	a = m.M
	if ac == 0 {
		goto i
	}
	e = ac
	goto n
G:
	bf = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	d = bf
	goto H
J:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto y
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	h = L
	k = K
	ao = b + 64
	ap = 3
	goto K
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
	by = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 66579
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, w+98279, b)
	a = m.M
c:
	aU = m.G1
	Fn1375(m, aU+66565, 919, aU+2201)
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
	D = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[52])))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		g = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[52])))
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
	aY = Fn1500(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aX+66579, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 66579
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+98279, b+32)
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
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[51])))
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
	G = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[53])))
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
	r = Fn1367(m, q, at, au)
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
	aF = Fn1367(m, s, aD, aE)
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
	Fn1375(m, aR+66565, c, aR+2201)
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
	Y = Fn1378(m, E)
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
	ae = Fn1378(m, F)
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
	ao = Fn1378(m, G)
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
func Fn3736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bO = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, p+98279, b)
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
	Fn3649(m, Y+80238, 50, Y+1173)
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
	Fn3649(m, aK+80238, d, aK+1173)
	a = m.M
	g = 0
	goto g
j:
	d = 51
	goto a
k:
	bd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[58])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[59])))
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
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[60])))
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
	aa = Fn3651(m, D)
	a = m.M
	if aa == 0 {
		goto j
	}
	e = aa
	goto k
l:
	S = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[56])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[57])))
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
	aT = Fn3737(m, l3, l1+l2<<2, b+64, b+80, l2, x, aS+81865)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 98896
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, j+98279, b+32)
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
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[61])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[62])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[63])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[64])))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[65])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[66])))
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
func Fn4084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bO = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 55251
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+98279, b)
	a = m.M
b:
	aU = m.G1
	Fn3792(m, aU+55055, 1182, aU+969)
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
	P = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[69])))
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
	V = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[69])))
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
	Fn3792(m, aL+55055, e, aL+969)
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
	F = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[68])))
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
	aY = Fn3958(m, l3, l1+l2<<2, b+56, b+52, l2, y, aX+55251)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 55251
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+98279, b+32)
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
	Y = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[70])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[71])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[72])))
	A = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[73])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[74])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[75])))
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
	ak = Fn3813(m, A)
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
func Fn4088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aG, b, aH, v, w, D, aI, aJ, h, n, aK, aL, aM, o, E int32
	var c, aN, F, aO, G, aP, p, aQ, aR, aS, H, I, aT, j, J, K int32
	var aU, L, aV, aW, N, aX, aY, k, x, O, P, Q, aZ, R, a0, S int32
	var a1, a2, e, T, U, V, a3, a4, i, W, y, X, Y, Z, a5, aa int32
	var a6, ab, a7, a8, ac, ad, ae, a9, af, ba, ag, bb, bc, f, bd, be int32
	var bf, bg, ah, ai, aj, ak, bh, al, bi, am, bj, bk, g, an, ao, bl int32
	var bm, bn, q, ap, z, aq, ar, as, at, au, bo, av, bp, aw, bq, br int32
	var A, r, s, ax, ay, az, aA, d, aB, B, aC, t, u, aD, aE, aF int32
	var l int32
	var bs int64
	_, _ = aM, aS
	C = 0
	aG = m.G0
	b = aG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aH = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == C {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 32110
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, p+98279, b)
	a = m.M
b:
	aF = m.G1
	Fn3792(m, aF+32061, 1230, aF+969)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
j:
	if j != 0 {
		goto q
	}
	d = 1231
a:
	aB = m.G1
	Fn3792(m, aB+32061, d, aB+969)
	a = m.M
	B = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC == B {
		l = B
		goto c
	}
	t = B
	u = aC
r:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		l = t
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = t
	goto c
s:
	aT = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	j = aT
	goto j
t:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	aN = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[76])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if G == 0 {
		goto s
	}
	aP = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	j = aP
	goto j
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto d
i:
	aI = m.G1
	aJ = Fn3958(m, l3, l1+l2<<2, b+56, b+52, l2, v, aI+32110)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aJ < 0 {
		goto t
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 32110
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+98279, b+32)
	a = m.M
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
q:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aU = m.G5
	if j == aU {
		goto w
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	N = 1232
	aX = m.G6
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	k = Fn3797(m, aY, b+60, -2147483647)
	a = m.M
	if k == L {
		d = N
		goto a
	}
	x = 0
	Fn3842(m, k, x, x, x)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		d = N
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1232
	if P != 0 {
		d = Q
		goto a
	}
	az = k
	aA = Q
x:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto a
w:
	aZ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[77])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if S == 0 {
		goto y
	}
	a1 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = a1
z:
	T = 1233
	if e == 0 {
		d = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
A:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, a4, b+56, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto e
	}
	y = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		Y = y
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto e
	}
	Y = X
B:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if i == 0 {
		d = T
		goto a
	}
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[76])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if ab == 0 {
		goto C
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, i)
	a = m.M
	ac = a7
D:
	if 0 <= ac {
		goto E
	}
	r = i
	s = 1233
F:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		d = s
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		d = s
		goto a
	}
	az = r
	aA = s
	goto x
y:
	a2 = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = a2
	goto z
C:
	a8 = m.Env.PyObject_SetAttr(m, c, aa, i)
	a = m.M
	ac = a8
	goto D
E:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	a9 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[70])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ag == 0 {
		goto G
	}
	bb = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	f = bb
H:
	if f != 0 {
		goto I
	}
	d = 1234
	goto a
G:
	bc = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	f = bc
	goto H
I:
	bd = m.G31
	if f == bd {
		goto m
	}
	be = m.G30
	if f == be {
		goto m
	}
	bf = m.G5
	if f != bf {
		goto J
	}
m:
	bg = m.G31
	ai = base.B2i32(f == bg)
K:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if ai != 0 {
		goto f
	}
	bh = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[76])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if am == 0 {
		goto L
	}
	bj = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	g = bj
M:
	an = 1235
	if g == 0 {
		d = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
N:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	q = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto g
	}
	z = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		ar = z
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq
O:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if q == 0 {
		d = an
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	bo = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[76])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aw == 0 {
		goto P
	}
	bq = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	A = bq
Q:
	if A != 0 {
		t = A
		u = c
		goto r
	}
	d = 1236
	goto a
J:
	ah = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto K
	}
	r = f
	s = 1234
	goto F
L:
	bk = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	g = bk
	goto M
P:
	br = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	A = br
	goto Q
}
func Fn7359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[82])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 66250
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24710
	a8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	aa = i + 5792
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
	bb = m.Env.PyErr_Format(m, ba, i+98279, b)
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
	Fn7320(m, aY+66242, 12, aY+2004)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 66250
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, w+98279, b+32)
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
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	ae = 14
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	j = Fn7319(m, bh, b+68, -2147483647)
	a = m.M
	if j == ad {
		c = ae
		goto a
	}
	Fn7361(m, j, 0)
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
	Fn7320(m, aK+66242, c, aK+2004)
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
	a1 = Fn7360(m, l3, l1+l2<<2, b+64, b+80, l2, B, a0+66250)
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
	aa = i + 6863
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
	s = Fn7319(m, n, az, aA)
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
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[83])))
	J = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[84])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[83])))
	K = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[85])))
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
	al = Fn7326(m, J)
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
	aq = Fn7326(m, K)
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
func Fn7678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aW, b, d, Q, aX, v, R, D, S, E, T, aY, aZ, F, U int32
	var G, V, w, a0, a1, a2, a3, a4, W, H, I, X, a5, Y, Z, J int32
	var i, j, a6, a7, a8, a9, aa, ba, e, c, ab, o, bb, bc, K, L int32
	var ac, ad, ae, af, ag, p, k, ah, f, ai, aj, ak, al, am, an, l int32
	var ao, ap, aq, bd, N, be, q, ar, as, bf, bg, bh, at, au, av, aw int32
	var ax, ay, az, n, x, bi, O, aA, bj, bk, aB, aC, aD, aE, aF, aG int32
	var bl, r, s, aH, P, aI, h, g, aJ, aK, y, aL, aM, aN, aO, t int32
	var z, bm, bn, bo, A, aP, aQ, B, aR, aS, aT, aU, aV, u int32
	var bp int64
	_, _ = a2, bo
	C = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == C {
		u = C
		goto d
	}
	Q = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bp = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto m
	}
	R = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 39835
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+98279, b)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aV = m.G1
	Fn7465(m, aV+39831, 722, aV+1473)
	a = m.M
	u = C
d:
	m.G0 = b + 80
	return u
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 39835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+98279, b+32)
	a = m.M
	goto e
A:
	t = i + 2
	goto a
B:
	t = i + 3
	goto a
g:
	ba = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ba == c {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
D:
	o = m.Env.PyDict_Copy(m, d)
	a = m.M
	if o == 0 {
		goto E
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G43
	if bb == bc {
		goto F
	}
	ag = b + 60
	p = c
	k = 0
	ah = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	f = m.Env.PyObject_VectorcallDict(m, p, ag, ah, o)
	a = m.M
	if k == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if f != 0 {
		goto H
	}
	P = 731
r:
	aI = m.G1
	Fn7465(m, aI+39831, P, aI+1473)
	a = m.M
	h = 0
	g = e
b:
	if g == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aN {
		u = h
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		u = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = h
	goto d
s:
	W = (2 - l2) & 3
	if W == 0 {
		J = l2
		goto I
	}
	H = l2
	I = b + 72 + l2<<2
	X = W
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a5 == 0 {
		t = H
		goto a
	}
	Y = H + 1
	Z = X + -1
	if Z != 0 {
		H = Y
		I = I + 4
		X = Z
		goto J
	}
	J = Y
I:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = J
	j = b + 72 + J<<2
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		t = i
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto L
	}
	t = i + 1
	goto a
x:
	a3 = m.G1
	a4 = Fn7598(m, l3, R, b+56, d, b+72, l2, v, a3+39835, 1)
	a = m.M
	if a4 < 0 {
		goto e
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto g
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aY = m.G1
	aZ = Fn7598(m, l3, R, b+56, d, b+72, l2, v, aY+39835, 1)
	a = m.M
	if aZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto n
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto B
	}
	aa = i + 4
	if aa != 2 {
		i = aa
		j = j + 16
		goto K
	}
	goto g
c:
	aH = m.G1
	Fn7465(m, aH+39831, r, aH+1473)
	a = m.M
	h = 0
	g = s
	goto b
t:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = aF
	s = bl
	goto c
l:
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	bi = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[89])))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		aB = O
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[89])))
	aB = bk
R:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aB
	h = x
	g = e
	goto b
u:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		h = l
		g = e
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		h = l
		g = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = l
	g = e
	goto b
S:
	ax = m.G1
	Fn7465(m, ax+39831, 732, ax+1473)
	a = m.M
	goto u
E:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au <= 1073741823 {
		goto T
	}
	r = 731
	s = e
	goto c
C:
	aq = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[90])))
	N = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[91])))
	be = *(*int32)(unsafe.Add(a, uint32(N)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bd, N, be)
	a = m.M
	if q == 0 {
		goto U
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		n = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
	n = q
	goto l
F:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
V:
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
W:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ag = b + 56
	p = K
	k = L
	ah = 2
	goto G
H:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
X:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	goto u
U:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto w
	}
	bf = m.G11
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, as, bg)
	a = m.M
	if bh != 0 {
		goto Z
	}
	P = 734
	goto r
w:
	at = Fn7466(m, N)
	a = m.M
	if at != 0 {
		n = at
		goto l
	}
	P = 734
	goto r
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
T:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	aw = 731
	if av != 0 {
		r = aw
		s = e
		goto c
	}
	aF = aw
	aG = c
	goto t
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(aC <= 1073741823) {
		r = 734
		s = e
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	aE = 734
	if aD != 0 {
		r = aE
		s = e
		goto c
	}
	aF = aE
	aG = n
	goto t
}
func Fn8234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aQ, b, R, q, S, A, T, B, U, C, V, D, aR, aS, E int32
	var W, F, X, G, Y, r, aT, aU, aV, H, aW, aX, Z, aa, I, J int32
	var aY, K, L, h, i, aZ, a0, a1, a2, ab, j, l, k, g, a3, a4 int32
	var a5, ac, ad, ae, s, N, a6, a7, a8, af, ag, a9, ba, d, ah, ai int32
	var aj, bb, bc, c, ak, O, al, am, an, bd, ao, be, ap, bf, bg, aq int32
	var ar, t, as, e, bh, at, bi, au, bj, bk, av, u, aw, ax, ay, az int32
	var n, aA, bl, P, v, aB, aC, f, aD, aE, aF, aG, aH, aI, o, w int32
	var bm, bn, bo, x, aJ, aK, y, aL, aM, z, aN, aO, aP, p int32
	var bp, bq int64
	_, _ = aV, bo
	Q = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == Q {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto m
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 76758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+98279, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aP = m.G1
	Fn7966(m, aP+76628, 911, aP+1698)
	a = m.M
	p = 0
d:
	m.G0 = b + 96
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 76758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, w+98279, b+32)
	a = m.M
	goto b
x:
	o = i + 2
	goto a
y:
	o = i + 3
	goto a
z:
	o = l2 + J
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto A
	}
	a3 = m.G1
	a4 = m.G6
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.Env.PyErr_SetString(m, a5, a3+46286)
	a = m.M
p:
	aC = m.G1
	Fn7966(m, aC+76628, 912, aC+1698)
	a = m.M
	f = 0
f:
	if k == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if j == 0 {
		p = f
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		p = f
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = f
	goto d
q:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		L = l2
		goto B
	}
	I = b + 80 + l2<<2
	J = 0
C:
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if aY == 0 {
		goto z
	}
	K = J + 1
	if aa^K != 3 {
		I = I + 4
		J = K
		goto C
	}
	L = l2 + K
B:
	if uint32(l2) < 3 {
		goto e
	}
	h = b + 80 + L<<2
	i = L
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aZ == 0 {
		o = i
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a0 != 0 {
		goto E
	}
	o = i + 1
	goto a
u:
	H = 0
	aW = m.G1
	aX = Fn8112(m, l3, S, b+64, H, b+80, l2, q, aW+76758, H)
	a = m.M
	if aX < H {
		goto b
	}
	goto q
m:
	if l2 != 3 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto e
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aR = m.G1
	aS = Fn8112(m, l3, S, b+64, D, b+80, l2, q, aR+76758, D)
	a = m.M
	if aS < D {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a1 == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a2 == 0 {
		goto y
	}
	ab = i + 4
	if ab != 3 {
		h = h + 16
		i = ab
		goto D
	}
	goto e
A:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = b + 68
	ae = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[94])))
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[95])))
	if N != a6 {
		goto M
	}
	af = 24
N:
	ag = *(*int32)(unsafe.Add(a, uint32(s+af)))
	if ag == 0 {
		goto r
	}
	a9 = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, ad, -2147483646, 0)
	a = m.M
	d = a9
O:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if d == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto l
	}
	O = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		am = O
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto l
	}
	am = al
Q:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		goto p
	}
	bd = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[97])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if ap == 0 {
		goto R
	}
	bf = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, j)
	a = m.M
	aq = bf
S:
	ar = 0
	if ar <= aq {
		goto T
	}
	n = 913
g:
	aA = m.G1
	Fn7966(m, aA+76628, n, aA+1698)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bl
	v = ar
U:
	if 1073741823 < P {
		f = v
		goto f
	}
	aB = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		f = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = v
	goto f
r:
	ba = m.Env.PyObject_VectorcallDict(m, s, ad, int32(-2147483646), int32(0))
	a = m.M
	d = ba
	goto O
M:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+85)))
	if a7&8 == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+28))
	af = a8
	goto N
R:
	bg = m.Env.PyObject_SetAttr(m, c, ao, j)
	a = m.M
	aq = bg
	goto S
T:
	t = 914
	as = 0
	e = m.Env.PyList_New(m, as)
	a = m.M
	if e == as {
		n = t
		goto g
	}
	bh = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[98])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bi)+76))
	if au == 0 {
		goto V
	}
	bj = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, c, at, e)
	a = m.M
	av = bj
W:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if av < 0 {
		goto X
	}
	if 1073741823 < u {
		goto t
	}
	aw = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax <= 1073741823 {
		goto Y
	}
	f = c
	goto f
V:
	bk = m.Env.PyObject_SetAttr(m, c, at, e)
	a = m.M
	av = bk
	goto W
X:
	if 1073741823 < u {
		n = t
		goto g
	}
	az = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		n = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = t
	goto g
Y:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	P = ay
	v = c
	goto U
}
func Fn8337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aV, b, aW, G, H, R, I, aX, aY, o, y, aZ, a0, a1, z int32
	var S, c, a2, J, T, a3, a4, e, a5, a6, a7, a8, A, a9, ba, bb int32
	var U, V, W, X, Y, Z, B, K, h, bc, bd, be, bf, aa, ab, ac int32
	var ad, r, s, ae, af, ag, bg, L, bh, w, ah, ai, bi, bj, bk, aj int32
	var p, ak, al, am, an, ao, ap, t, f, aq, ar, as, at, N, q, au int32
	var av, aw, ax, bl, bm, bn, bo, bp, bq, br, u, ay, az, aA, bs, aB int32
	var aC, aD, aE, i, bt, bu, bv, bw, aF, aG, aH, aI, aJ, bx, by, aK int32
	var bz, aL, bA, bB, bC, bD, v, aM, aN, g, aO, aP, aQ, C, D, d int32
	var j, k, l, aR, bE, O, P, E, aS, n, F, aT, aU, x int32
	var bF int64
	_, _, _ = a1, bb, bp
	Q = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	aW = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	if l3 == Q {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto b
	}
	if G == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 16566
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 98896
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, A+98279, b+16)
	a = m.M
b:
	Y = m.G1
	Fn7966(m, Y+16539, 2836, Y+1698)
	a = m.M
	x = 0
e:
	m.G0 = b + 96
	return x
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		x = n
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		x = n
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	if aU != 0 {
		x = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = n
	goto e
j:
	if 1073741823 < O {
		n = E
		goto d
	}
	aS = O + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	if aS != 0 {
		n = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = E
	goto d
a:
	Fn7932(m, j)
	a = m.M
	Fn7932(m, k)
	a = m.M
	aR = m.G1
	Fn7966(m, aR+16539, l, aR+1698)
	a = m.M
	if d != 0 {
		goto F
	}
	n = 0
	goto d
k:
	d = e
	j = 0
	k = K
	l = B
	goto a
f:
	d = e
	j = C
	k = 0
	l = D
	goto a
l:
	if Z != 0 {
		goto G
	}
	g = e
c:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO <= 1073741823 {
		goto H
	}
	n = g
	goto d
I:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W <= X {
		Z = X
		goto l
	}
	C = W
	D = 2838
	goto f
J:
	if o == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
g:
	a2 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[100])))
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < T {
		e = J
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = T + 1
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[100])))
	e = a4
K:
	a5 = m.G31
	if c == a5 {
		goto m
	}
	a6 = m.G30
	if c == a6 {
		goto m
	}
	a7 = m.G5
	if c != a7 {
		goto I
	}
m:
	a8 = m.G31
	Z = base.B2i32(c == a8)
	goto l
h:
	if l2 != 1 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	c = z
	goto g
i:
	I = 0
	aX = m.G1
	aY = Fn8112(m, l3, l1+l2<<2, b+80, I, b+92, l2, G, aX+16566, I)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aY < I {
		goto J
	}
	if l2 != 0 {
		c = o
		goto g
	}
	if o != 0 {
		c = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 16566
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 98896
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+98279, b+48)
	a = m.M
	goto b
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	goto i
n:
	d = e
	j = aQ
	k = s
	l = B
	goto a
o:
	aQ = 0
	goto n
p:
	d = f
	j = 0
	k = q
	l = N
	goto a
G:
	B = 2838
	K = 0
	h = Fn8133(m, c, -1, 1)
	a = m.M
	if h == K {
		goto k
	}
	bc = m.G31
	if h == bc {
		goto q
	}
	bd = m.G30
	if h == bd {
		goto q
	}
	be = m.G5
	if h != be {
		goto N
	}
q:
	bf = m.G31
	ab = base.B2i32(h == bf)
O:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if ab != 0 {
		goto P
	}
	g = e
	goto c
N:
	aa = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aa < 0 {
		C = h
		D = B
		goto f
	}
	ab = aa
	goto O
P:
	r = Fn8133(m, c, -1, 1)
	a = m.M
	if r == 0 {
		goto k
	}
	s = Fn8133(m, r, -1, 1)
	a = m.M
	if s == 0 {
		d = e
		j = r
		k = K
		l = B
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	ag = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[101])))
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[102])))
	bh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bg, L, bh)
	a = m.M
	if w == 0 {
		goto Q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		p = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
	p = w
t:
	ak = m.Env.PySequence_Contains(m, p, s)
	a = m.M
	if ak < 0 {
		aQ = p
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if ak == 1 {
		goto R
	}
	g = e
	goto c
Q:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto S
	}
	bi = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ai, bj)
	a = m.M
	if bk == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	aj = Fn7969(m, L)
	a = m.M
	if aj == 0 {
		goto o
	}
	p = aj
	goto t
R:
	ap = 2839
	t = Fn8133(m, c, -1, 1)
	a = m.M
	if t == 0 {
		C = 0
		D = ap
		goto f
	}
	f = Fn8133(m, t, -1, 1)
	a = m.M
	if f == 0 {
		C = t
		D = ap
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	N = 2840
	q = Fn8133(m, c, -1, 1)
	a = m.M
	if q == 0 {
		au = 0
		d = f
		j = au
		k = au
		l = N
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+56))
	if aw == 0 {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax != 0 {
		goto U
	}
T:
	bl = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = m.G1
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, bm+67404, b)
	a = m.M
	goto p
U:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[103])))
	u = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, q, br)
	a = m.M
	if u == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aA = 0
	bs = Fn8201(m, c, -1, u, 1)
	a = m.M
	if bs < aA {
		d = f
		j = u
		k = aA
		l = N
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	aD = 2842
	aE = 0
	i = Fn8133(m, c, -1, 1)
	a = m.M
	if i == 0 {
		d = f
		j = aE
		k = 0
		l = aD
		goto a
	}
	bt = m.G31
	if i == bt {
		goto A
	}
	bu = m.G30
	if i == bu {
		goto A
	}
	bv = m.G5
	if i != bv {
		goto V
	}
A:
	bw = m.G31
	aH = base.B2i32(i == bw)
W:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if aH != 0 {
		g = f
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G20
	if bx != by {
		goto X
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aK <= bz>>1 {
		goto Y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+aL<<2)))
	v = bB
C:
	if v != 0 {
		goto Z
	}
	d = f
	j = aE
	k = 0
	l = 2843
	goto a
V:
	aF = 0
	aG = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aF <= aG {
		aH = aG
		goto W
	}
	d = f
	j = i
	k = aF
	l = aD
	goto a
X:
	bD = Fn8203(m, c)
	a = m.M
	v = bD
	goto C
Y:
	bC = Fn8202(m, c)
	a = m.M
	v = bC
	goto C
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		g = f
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		g = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = f
	goto c
H:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	O = aP
	P = g
	E = g
	goto j
F:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bE
	P = d
	E = 0
	goto j
}
func Fn9197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aP, b, aQ, u, v, C, aR, aS, i, l, aT, aU, aV, n, D int32
	var c, aW, E, aX, F, aY, o, aZ, a0, a1, G, H, a2, d, I, J int32
	var K, a3, a4, p, L, w, N, O, P, Q, R, S, a5, T, a6, U int32
	var a7, a8, e, V, W, a9, ba, j, X, x, Y, Z, aa, bb, bc, q int32
	var ab, ac, ad, ae, af, ag, bd, ah, be, ai, bf, bg, f, aj, ak, al int32
	var bh, bi, r, am, y, an, ao, ap, aq, ar, bj, as, bk, at, bl, bm int32
	var g, au, av, aw, bn, bo, s, ax, z, ay, az, aA, aB, aC, bp, aD int32
	var bq, aE, br, bs, bt, bu, aF, aG, aH, aI, A, aJ, aK, h, aL, k int32
	var aM, aN, aO, t int32
	var bv int64
	_, _ = aV, a1
	B = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	aQ = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == B {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, o+98279, b)
	a = m.M
b:
	aO = m.G1
	Fn9098(m, aO+61512, 71, aO+1671)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
k:
	I = 73
	if d == 0 {
		h = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
v:
	K = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, a4, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto e
	}
	w = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		O = w
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto e
	}
	O = N
w:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if p == 0 {
		h = I
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
x:
	a5 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[105])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if U == 0 {
		goto y
	}
	a7 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = a7
z:
	if e == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
A:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	j = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto f
	}
	x = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		Z = x
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
B:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if j == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if q != 0 {
		goto C
	}
	h = 74
a:
	aL = m.G1
	Fn9098(m, aL+61512, h, aL+1671)
	a = m.M
	k = 0
p:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		t = k
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = k
	goto d
D:
	a2 = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	d = a2
	goto k
E:
	if i == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
c:
	aW = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[105])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if F == 0 {
		goto D
	}
	aY = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	d = aY
	goto k
i:
	if l2 != 1 {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		c = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	c = n
	goto c
j:
	aR = m.G1
	aS = Fn9184(m, l3, l1+l2<<2, b+56, b+52, l2, u, aR+61545)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aS < 0 {
		goto E
	}
	if l2 != 0 {
		c = i
		goto c
	}
	if i != 0 {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, l+98279, b+32)
	a = m.M
	goto b
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
y:
	a8 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = a8
	goto z
m:
	A = 74
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		h = A
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = A
	goto a
C:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bd = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[105])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ai == 0 {
		goto G
	}
	bf = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	f = bf
H:
	aj = 75
	if f == 0 {
		h = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
I:
	al = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	r = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto g
	}
	y = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		ao = y
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto g
	}
	ao = an
J:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if r == 0 {
		h = aj
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bj = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[105])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if at == 0 {
		goto K
	}
	bl = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	g = bl
L:
	au = 76
	if g == 0 {
		h = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = av + 1
M:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	s = m.Env.PyObject_VectorcallMethod(m, bo, b+56, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto h
	}
	z = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		az = z
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto h
	}
	az = ay
N:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if s == 0 {
		h = au
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bp = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[111])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if aE == 0 {
		goto O
	}
	br = m.G31
	bs = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, br)
	a = m.M
	aF = bs
P:
	if 0 <= aF {
		goto Q
	}
	h = 77
	goto a
G:
	bg = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	f = bg
	goto H
K:
	bm = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	g = bm
	goto L
O:
	bt = m.G31
	bu = m.Env.PyObject_SetAttr(m, c, aD, bt)
	a = m.M
	aF = bu
	goto P
Q:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		k = aG
		goto p
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	k = aI
	goto p
}
func Fn9965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, K, aV, z, A, L, B, N, C, aW, aX, O, aY, P, aZ int32
	var Q, D, a0, s, a1, a2, a3, t, R, S, u, T, E, F, U, a4 int32
	var V, a5, W, g, j, a6, a7, X, k, Y, Z, a8, a9, h, aa, ab int32
	var l, ba, ac, ad, ae, bb, bc, bd, v, af, ag, ah, ai, aj, be, G int32
	var bf, o, ak, al, bg, bh, bi, am, an, c, bj, ao, bk, ap, bl, bm int32
	var e, w, aq, bn, bo, H, I, ar, as, at, au, p, n, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, bp, bq, aE, aF, J, aG, aH, aI, q int32
	var aJ, aK, aL, i, aM, aN, aO, aP, f, x, aQ, aR, y, aS, aT, r int32
	var br int64
	_, _, _ = a3, ba, bd
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	br = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto g
	}
	if z == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 612
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	ac = l + 5792
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 1 {
		goto C
	}
	ad = 2
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	if l2 < 1 {
		goto E
	}
	ae = l + 24710
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, l+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ah = m.G1
	Fn9771(m, ah+590, 866, ah+2156)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = f
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		r = f
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = f
	goto d
e:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if h == 0 {
		f = i
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		f = i
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = i
	goto a
q:
	i = 0
	goto e
G:
	if 1073741823 < w {
		goto r
	}
	aK = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aL = m.G1
	Fn9771(m, aL+590, 877, aL+2156)
	a = m.M
	goto q
b:
	aJ = m.G1
	Fn9771(m, aJ+590, q, aJ+2156)
	a = m.M
	goto q
j:
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[119])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ap == 0 {
		goto H
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	e = bl
I:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto G
	}
	if 1073741823 < w {
		goto s
	}
	aq = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G43
	if bn == bo {
		goto J
	}
	p = e
	n = 0
	av = X
	aw = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	d = Fn9763(m, p, av, aw)
	a = m.M
	if n == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	aB = 877
	if d == 0 {
		q = aB
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
L:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aE = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483647), aD)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto l
	}
	J = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		aH = J
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG
M:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if aE != 0 {
		i = aE
		goto e
	}
	q = aB
	goto b
N:
	an = m.G1
	Fn9771(m, an+590, 872, an+2156)
	a = m.M
	f = 0
	goto a
O:
	if h != k {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		i = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	i = g
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[114])))
	X = b + 68
	k = Fn9763(m, a7, X, -2147483648)
	a = m.M
	if k == 0 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	h = m.Env.PyObject_VectorcallMethod(m, a9, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto u
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if h != 0 {
		goto O
	}
	q = 873
	goto b
m:
	switch l2 + -1 {
	case 0:
		E = 0
		goto v
	case 1:
		goto R
	default:
		goto z
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
n:
	C = 0
	aW = m.G1
	aX = Fn9873(m, l3, l1+l2<<2, b+64, C, b+56, l2, z, aW+612, C)
	a = m.M
	if aX < C {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O != 0 {
		D = O
		goto S
	}
	aY = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < P {
		goto T
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = P + 1
T:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	D = Q
S:
	if l2 != 0 {
		g = D
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0 != 0 {
		g = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+98279, b+32)
	a = m.M
	goto g
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	goto n
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto o
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	if E != 0 {
		g = E
		goto f
	}
	a4 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < V {
		goto X
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = V + 1
X:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	g = W
	goto f
R:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = T + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto v
A:
	ac = l + 6863
	goto B
C:
	ad = 1
	goto D
E:
	ae = l + 98896
	goto F
P:
	aj = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[117])))
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[118])))
	bf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, be, G, bf)
	a = m.M
	if o == 0 {
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	c = o
	goto j
Z:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto w
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, al, bh)
	a = m.M
	if bi != 0 {
		goto aa
	}
	q = 877
	goto b
w:
	am = Fn9774(m, G)
	a = m.M
	if am != 0 {
		c = am
		goto j
	}
	q = 877
	goto b
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
H:
	bm = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	e = bm
	goto I
J:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	p = H
	n = I
	av = b + 64
	aw = 2
	goto K
}
func Fn9968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, X, a3, F, G, Y, H, Z, I, a4, a5, aa, a6, ab, a7 int32
	var ac, J, a8, t, a9, ba, bb, u, ad, ae, v, af, K, L, ag, bc int32
	var ah, bd, ai, w, n, N, d, aj, O, be, bf, e, ak, al, o, bg int32
	var am, an, ao, bh, bi, bj, x, ap, aq, ar, as, bk, bl, at, au, av int32
	var y, bm, aw, bn, z, P, A, B, ax, C, c, p, j, f, bo, bp int32
	var ay, bq, Q, az, R, aA, S, aB, T, aC, aD, br, bs, bt, aE, aF int32
	var aG, aH, U, V, g, aI, aJ, aK, bu, bv, l, aL, aM, bw, W, bx int32
	var by, aN, aO, q, r, aP, aQ, h, i, aR, aS, aT, aU, aV, aW, aX int32
	var k, D, aY, aZ, E, a0, a1, s int32
	var bz int64
	_, _, _ = bb, bg, bj
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bz = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	if l3 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto h
	}
	if F == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 18998
	bg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	am = o + 5792
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 1 {
		goto G
	}
	an = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l2 < 1 {
		goto I
	}
	ao = o + 24710
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, o+98279, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	ar = m.G1
	Fn9771(m, ar+18976, 955, ar+2156)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		s = k
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		s = k
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		s = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = k
	goto e
c:
	aX = m.G1
	Fn9771(m, aX+18976, 971, aX+2156)
	a = m.M
	k = N
	goto b
a:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if i == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
K:
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = m.G20
	if as == bk {
		goto L
	}
	bl = m.G21
	if as != bl {
		goto M
	}
L:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at <= 1073741823 {
		goto N
	}
	C = 0
	c = e
	p = 0
l:
	j = C
	f = 0
r:
	if p != 0 {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G20
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo != bp {
		goto P
	}
	if ay <= j {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bq+j<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if az < 1073741824 {
		S = Q
		aB = az
		goto s
	}
	T = Q
t:
	V = j + 1
	g = T
Q:
	if f == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	l = m.Env.PyObject_VectorcallMethod(m, bv, b+56, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l != 0 {
		goto S
	}
	q = g
	r = 0
v:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		h = c
		i = r
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		h = c
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = c
	i = r
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = 0
	d = m.Env.PyList_New(m, N)
	a = m.M
	if d == N {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
T:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	e = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483647), O)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if e != 0 {
		goto K
	}
	h = 0
	i = O
	goto a
n:
	switch l2 + -1 {
	case 0:
		K = 0
		goto x
	case 1:
		goto U
	default:
		goto D
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
o:
	I = 0
	a4 = m.G1
	a5 = Fn9873(m, l3, l1+l2<<2, b+56, I, b+72, l2, F, a4+18998, I)
	a = m.M
	if a5 < I {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa != 0 {
		J = aa
		goto V
	}
	a6 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ab {
		goto W
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = ab + 1
W:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	J = ac
V:
	if l2 != 0 {
		w = J
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 != 0 {
		w = J
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 18998
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+98279, b+32)
	a = m.M
	goto h
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto o
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if K != 0 {
		w = K
		goto g
	}
	bc = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ah {
		goto aa
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ah + 1
aa:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	w = ai
	goto g
U:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	K = v
	goto x
E:
	am = o + 6863
	goto F
G:
	an = 1
	goto H
I:
	ao = o + 98896
	goto J
y:
	if 1073741823 < P {
		C = z
		c = A
		p = B
		goto l
	}
	ax = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		C = z
		c = A
		p = B
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = z
	c = A
	p = B
	goto l
M:
	y = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if y != 0 {
		goto ac
	}
	h = 0
	i = e
	goto a
N:
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	av = 0
	z = av
	P = au
	A = e
	B = av
	goto y
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+112))
	if aw == 0 {
		h = y
		i = e
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	z = -1
	P = bn
	A = y
	B = aw
	goto y
z:
	q = g
	r = l
	goto v
ad:
	U = 0
	if f == U {
		h = c
		i = U
		goto a
	}
	q = f
	r = U
	goto v
f:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if f != 0 {
		goto ae
	}
	k = d
	goto b
O:
	aC = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aC != 0 {
		V = j
		g = aC
		goto Q
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto f
	}
	br = m.G22
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = Fn9795(m, aD, bs)
	a = m.M
	if bt == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(S))) = aB + 1
	T = S
	goto t
P:
	if ay <= j {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aA {
		T = R
		goto t
	}
	S = R
	aB = aA
	goto s
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(aG <= 1073741823) {
		k = d
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = d
	goto b
S:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(bw <= W) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = W + 1
		bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(bx+W<<2))) = l
		j = V
		f = g
		goto r
	}
	by = m.Env.PyList_Append(m, d, l)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if by == 0 {
		j = V
		f = g
		goto r
	}
	goto z
	goto z
}
