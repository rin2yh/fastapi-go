//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p95"
	"unsafe"
)

func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, V, ba, s, W, D, X, E, Y, F, bb, bc, G, Z, H int32
	var aa, t, bd, be, bf, I, bg, bh, ab, J, K, ac, bi, ad, ae, L int32
	var i, j, bj, bk, bl, bm, af, bn, ag, u, k, bo, ah, bp, bq, d int32
	var ai, aj, ak, al, am, br, bs, bt, bu, h, v, an, bv, ao, ap, aq int32
	var ar, as, bw, N, at, bx, by, au, bz, O, bA, o, av, aw, bB, bC int32
	var bD, ax, ay, az, c, bE, aA, bF, aB, bG, bH, l, bI, bJ, P, Q int32
	var aC, aD, aE, aF, aG, n, p, aH, f, aI, aJ, aK, aL, aM, aN, bK int32
	var bL, bM, bN, aO, w, x, aP, aQ, aR, aS, aT, R, S, e, aU, aV int32
	var aW, aX, bO, T, aY, bP, bQ, bR, U, aZ, bS, bT, g, y, a0, a1 int32
	var z, a2, a3, q, A, bU, bV, bW, B, a4, a5, C, a6, a7, a8, r int32
	var bX int64
	_, _ = bf, bW
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bX = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto m
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43220
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, t+124823, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a8 = m.G1
	Fn389(m, a8+43201, 1826, a8+2451)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 43220
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30796
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, A+124823, b+32)
	a = m.M
	goto d
E:
	q = i + 2
	goto c
F:
	q = i + 3
	goto c
g:
	bn = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[2])))
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ah == 0 {
		goto G
	}
	bp = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, k, ag)
	a = m.M
	d = bp
H:
	ai = 1828
	if d == 0 {
		e = ai
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if al == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am == 0 {
		goto o
	}
	br = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, u)
	a = m.M
	h = br
p:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto I
	}
	if 1073741823 < v {
		goto q
	}
	an = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3])))
	if h != ao {
		goto J
	}
	aq = 0
K:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if aq != 0 {
		goto L
	}
	bw = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[4])))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		g = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[4])))
	g = by
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		r = g
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		r = g
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		r = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = g
	goto f
s:
	ab = (2 - l2) & 3
	if ab == 0 {
		L = l2
		goto M
	}
	J = l2
	K = b + 56 + l2<<2
	ac = ab
N:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		q = J
		goto c
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		J = ad
		K = K + 4
		ac = ae
		goto N
	}
	L = ad
M:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = L
	j = b + 56 + L<<2
O:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if bj == 0 {
		q = i
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bk != 0 {
		goto P
	}
	q = i + 1
	goto c
B:
	I = 0
	bg = m.G1
	bh = Fn526(m, l3, W, b+64, I, b+56, l2, s, bg+43220, I)
	a = m.M
	if bh < I {
		goto d
	}
	goto s
m:
	if l2 != 2 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto g
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = 0
	bb = m.G1
	bc = Fn526(m, l3, W, b+64, F, b+56, l2, s, bb+43220, F)
	a = m.M
	if bc < F {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto n
P:
	bl = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bl == 0 {
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bm == 0 {
		goto F
	}
	af = i + 4
	if af != 2 {
		i = af
		j = j + 16
		goto O
	}
	goto g
G:
	bq = m.Env.PyObject_GetAttr(m, k, ag)
	a = m.M
	d = bq
	goto H
t:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if aV == 0 {
		goto U
	}
	bO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[5])))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		g = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[5])))
	g = bQ
	goto b
a:
	aU = m.G1
	Fn389(m, aU+43201, e, aU+2451)
	a = m.M
	g = 0
	goto b
o:
	if ak == 0 {
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if bs != 0 {
		bt = Fn536(m, d, u)
		a = m.M
		h = bt
		goto p
	}
V:
	bu = Fn537(m, d, u)
	a = m.M
	h = bu
	goto p
j:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	e = S
	goto a
W:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR <= 1073741823 {
		goto X
	}
	e = 1830
	goto a
v:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		e = x
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ == 0 {
		R = w
		S = x
		goto j
	}
	e = x
	goto a
k:
	bE = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[2])))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aB == 0 {
		goto Y
	}
	bG = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, k, aA)
	a = m.M
	l = bG
Z:
	if l == 0 {
		goto W
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = m.G43
	if bI == bJ {
		goto aa
	}
	aG = b + 68
	n = 0
	p = c
	aH = -2147483646
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	f = Fn400(m, p, aG, aH)
	a = m.M
	if n == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if f != 0 {
		goto ac
	}
	e = 1830
	goto a
ad:
	w = h
	x = 1828
	goto v
I:
	if 1073741823 < v {
		e = ai
		goto a
	}
	ay = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	az = 1828
	if ay == 0 {
		R = d
		S = az
		goto j
	}
	e = az
	goto a
J:
	ap = m.Env.PyUnicode_Contains(m, ao, h)
	a = m.M
	if ap < 0 {
		goto ad
	}
	aq = base.B2i32(ap != 1)
	goto K
L:
	au = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	O = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
	bA = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bz, O, bA)
	a = m.M
	if o == 0 {
		goto ae
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		c = o
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
	c = o
	goto k
ae:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto y
	}
	bB = m.G11
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, aw, bC)
	a = m.M
	if bD != 0 {
		goto af
	}
	e = 1830
	goto a
y:
	ax = Fn411(m, O)
	a = m.M
	if ax != 0 {
		c = ax
		goto k
	}
	e = 1830
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Y:
	bH = m.Env.PyObject_GetAttr(m, k, aA)
	a = m.M
	l = bH
	goto Z
aa:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aG = b + 64
	n = Q
	p = P
	aH = 3
	goto ab
ac:
	bK = m.G31
	if f == bK {
		goto A
	}
	bL = m.G30
	if f == bL {
		goto A
	}
	bM = m.G5
	if f != bM {
		goto ai
	}
A:
	bN = m.G31
	aV = base.B2i32(f == bN)
	goto t
ai:
	aO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aO {
		aV = aO
		goto t
	}
	w = f
	x = 1830
	goto v
X:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	aT = 1830
	if aS != 0 {
		e = aT
		goto a
	}
	R = c
	S = aT
	goto j
U:
	bR = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[8])))
	aZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aZ {
		g = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aZ + 1
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[8])))
	g = bT
	goto b
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, H, bm, I, J, ae, K, af, L, ag, N, ah, O, bn, bo int32
	var ai, bp, aj, bq, ak, q, al, br, am, bs, an, r, bt, P, bu, Q int32
	var s, ao, ap, t, aq, R, S, T, ar, U, as, bv, at, bw, au, V int32
	var bx, av, by, aw, i, bz, ax, ay, bA, bB, bC, j, k, d, az, bD int32
	var aA, bE, W, bF, l, aB, aC, bG, bH, bI, aD, e, bJ, bK, X, Y int32
	var aE, aF, aG, aH, n, h, aI, aJ, c, aK, aL, aM, aN, aO, aP, bL int32
	var o, bM, aQ, aR, Z, bN, f, aS, bO, bP, aT, aU, aV, aW, aX, aa int32
	var aY, u, v, w, aZ, ab, a0, bQ, ac, x, ad, a1, g, y, a2, a3 int32
	var z, a4, a5, A, a6, a7, B, a8, a9, ba, C, bR, bS, bT, D, bb int32
	var bc, E, bd, be, F, bf, bg, G, bh, bi, bj, p int32
	var bk, bU, bV int64
	_, _, _ = bz, bC, bT
	bl = m.G0
	b = bl - 112
	m.G0 = b
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	H = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 95081
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30796
	bz = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	ax = i + 6360
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 2 {
		goto H
	}
	ay = 4
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, i+124823, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bj = m.G1
	Fn389(m, bj+95062, 2568, bj+2451)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 95081
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30796
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, C+124823, b+32)
	a = m.M
	goto e
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
J:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aA = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[6])))
	W = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[12])))
	bF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bE, W, bF)
	a = m.M
	if l == 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		e = l
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aB + 1
	e = l
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = m.G43
	if bJ == bK {
		goto L
	}
	n = e
	h = 0
	aI = b + 68
	aJ = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn400(m, n, aI, aJ)
	a = m.M
	if h == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if c != 0 {
		goto N
	}
	v = d
	w = 2570
j:
	aZ = m.G1
	Fn389(m, aZ+95062, w, aZ+2451)
	a = m.M
	ab = v
	a0 = 0
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = ab
	x = a0
	ad = bQ
P:
	if 1073741823 < ad {
		g = x
		goto k
	}
	a1 = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1
	if a1 != 0 {
		g = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	g = x
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		p = g
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		p = g
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = g
	goto c
o:
	Q = 0
	switch l2 + -2 {
	case 0:
		R = Q
		S = Q
		goto w
	case 1:
		ap = Q
		goto x
	case 2:
		goto Q
	default:
		goto E
	}
p:
	O = 0
	bn = m.G1
	bo = Fn526(m, l3, l1+l2<<2, b+64, O, b+96, l2, I, bn+95081, O)
	a = m.M
	if bo < O {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai != 0 {
		q = ai
		goto R
	}
	bp = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aj {
		goto S
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aj + 1
S:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	q = ak
R:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		r = al
		goto T
	}
	br = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < am {
		goto U
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = am + 1
U:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	r = an
T:
	if 1 < uint32(l2) {
		j = q
		k = r
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bt == 0 {
		ba = l2
		goto t
	}
	P = l2 + 1
	if P == 2 {
		j = q
		k = r
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bu == 0 {
		ba = P
		goto t
	}
	j = q
	k = r
	goto a
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto p
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto q
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto r
D:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto s
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if R != 0 {
		V = R
		goto ab
	}
	bv = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < at {
		goto ac
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = at + 1
ac:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	V = au
ab:
	if S != 0 {
		j = V
		k = S
		goto a
	}
	bx = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < av {
		goto ad
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = av + 1
ad:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	j = V
	k = aw
	goto a
x:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	R = t
	S = ap
	goto w
Q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	ap = s
	goto x
F:
	ax = i + 7330
	goto G
H:
	ay = 2
	goto I
K:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto y
	}
	bG = m.G11
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, aC, bH)
	a = m.M
	if bI != 0 {
		goto ag
	}
	v = d
	w = 2570
	goto j
y:
	aD = Fn411(m, W)
	a = m.M
	if aD != 0 {
		e = aD
		goto u
	}
	v = d
	w = 2570
	goto j
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
L:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	n = X
	h = Y
	aI = b + 64
	aJ = 2
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	bL = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[13])))
	if c != bM {
		goto aj
	}
	if o <= 1073741823 {
		goto ak
	}
	g = c
	goto k
aj:
	if 1073741823 < o {
		Z = o
		goto al
	}
	aR = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	Z = aR
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bN = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[14])))
	if f == 0 {
		goto am
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
an:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[15])))
	aT = m.Env.PyObject_VectorcallMethod(m, bP, b+64, int32(-2147483645), f)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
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
	if aT == 0 {
		goto ao
	}
	ab = c
	a0 = aT
	goto O
ak:
	aQ = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	ac = c
	x = c
	ad = aQ
	goto P
d:
	v = c
	w = u
	goto j
am:
	aa = 2573
	if 1073741823 < Z {
		u = aa
		goto d
	}
	aY = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		u = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = aa
	goto d
ao:
	u = 2573
	goto d
}
func Fn1325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, bn, b, c, V, W, f, X, Y, bo, P, Q, Z, aa, ab, bp int32
	var bq, g, ac, ad, ae, af, ag, ah, ai, aj, ak, al, z, am, A, br int32
	var bs, bt, h, n, bu, bv, bw, an, ao, ap, B, R, bx, by, bz, aq int32
	var ar, bA, bB, i, as, at, bC, au, bD, av, bE, bF, e, aw, ax, ay int32
	var o, bG, az, S, bH, bI, aA, bJ, bK, bL, bM, aB, C, aC, aD, aE int32
	var aF, aG, aH, bN, aI, bO, aJ, bP, bQ, k, aK, bR, T, bS, s, aL int32
	var aM, bT, bU, bV, aN, j, bW, aO, bX, aP, bY, bZ, q, aQ, aR, aS int32
	var aT, aU, aV, aW, b0, b1, D, b2, b3, t, aX, aY, aZ, a0, a1, a2 int32
	var E, F, u, G, H, a3, a4, I, J, K, a5, a6, v, w, L, N int32
	var a7, a8, d, a9, U, ba, x, y, bb, bc, r, bd, be, bf, bg, bh int32
	var O, b4, b5, b6, bi, bj, bk, bl, bm, p int32
	var b7 int64
	_, _ = bt, b6
	l = 0
	bn = m.G0
	b = bn - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == l {
		p = l
		goto c
	}
	V = 1
	if V < l2 {
		goto C
	}
	W = V
D:
	f = m.Env.PyTuple_FromArray(m, l1+4, W+-1)
	a = m.M
	if f != 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		p = l
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y == 0 {
		bh = l
		goto h
	}
	p = l
c:
	m.G0 = b + 80
	return p
b:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	bm = m.G1
	Fn1222(m, bm+105912, 178, bm+2942)
	a = m.M
	p = l
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 105944
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 125401
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+124823, b+32)
	a = m.M
	goto b
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = bh
	goto c
E:
	bo = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto l
	}
	if l2 == 0 {
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = Z + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
F:
	aa = 1
	if l2 < aa {
		goto H
	}
	ab = aa
I:
	bp = m.G1
	bq = Fn1318(m, l3, l1+l2<<2, b+64, c, b+60, ab, P, bp+105944, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bq < 0 {
		goto J
	}
	if 0 < l2 {
		h = g
		goto d
	}
	ac = (1 - l2) & 7
	if ac == 0 {
		ah = l2
		goto K
	}
	ad = l2
	ae = ac
L:
	if g == 0 {
		goto k
	}
	af = ad + 1
	ag = ae + -1
	if ag != 0 {
		ad = af
		ae = ag
		goto L
	}
	ah = af
K:
	if uint32(l2+6) < 7 {
		h = g
		goto d
	}
	ai = ah + -1
M:
	if g == 0 {
		goto k
	}
	aj = ai + 8
	if aj != 0 {
		ai = aj
		goto M
	}
	h = g
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto N
	}
	bu = m.G1
	bv = m.G6
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+55529)
	a = m.M
	d = 180
a:
	a9 = m.G1
	Fn1222(m, a9+105912, d, a9+2942)
	a = m.M
	U = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ba == U {
		r = U
		goto e
	}
	x = ba
	y = U
m:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		r = y
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		r = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = y
e:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		p = r
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		p = r
		goto c
	}
	bh = r
	goto h
C:
	W = l2
	goto D
l:
	if l2 < 1 {
		goto O
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	h = z
	goto d
H:
	ab = l2
	goto I
J:
	if g == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 105944
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 125401
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+124823, b)
	a = m.M
	goto b
N:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ao = b + 68
	ap = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[18])))
	if R != bx {
		goto R
	}
	aq = 24
S:
	ar = *(*int32)(unsafe.Add(a, uint32(B+aq)))
	if ar == 0 {
		goto o
	}
	bA = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, ao, -2147483646, 0)
	a = m.M
	i = bA
T:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if i != 0 {
		goto U
	}
	d = 180
	goto a
o:
	bB = m.Env.PyObject_VectorcallDict(m, B, ao, int32(-2147483646), int32(0))
	a = m.M
	i = bB
	goto T
R:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if by&8 == 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)+28))
	aq = bz
	goto S
U:
	bC = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[19])))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if av == 0 {
		goto V
	}
	bE = m.T0[av].(func(*base.Module, int32, int32) int32)(m, i, au)
	a = m.M
	e = bE
W:
	aw = 0
	if e != 0 {
		goto X
	}
	F = aw
	u = i
	G = 180
	H = 0
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if H == 0 {
		v = F
		w = G
		goto f
	}
	I = F
	J = G
	K = H
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		v = I
		w = J
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		v = I
		w = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	v = I
	w = J
f:
	if v == 0 {
		d = w
		goto a
	}
	L = v
	N = w
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		d = N
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		d = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d = N
	goto a
V:
	bF = m.Env.PyObject_GetAttr(m, i, au)
	a = m.M
	e = bF
	goto W
X:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	o = m.Env.PyDict_Copy(m, c)
	a = m.M
	if o == 0 {
		L = e
		N = 180
		goto Z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bG)+64))
	if az == 0 {
		goto aa
	}
	S = 180
	bH = m.G1
	bI = m.Env.Py_EnterRecursiveCall(m, bH+19531)
	a = m.M
	if bI != 0 {
		E = S
		goto g
	}
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, e, f, o)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aA != 0 {
		C = aA
		goto t
	}
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ != 0 {
		E = S
		goto g
	}
	bK = m.G1
	bL = m.G12
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.Env.PyErr_SetString(m, bM, bK+56327)
	a = m.M
	E = S
g:
	F = e
	u = o
	G = E
	H = 0
	goto q
t:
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
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[20])))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto ab
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, h, aI)
	a = m.M
	k = bP
ac:
	if k != 0 {
		goto ad
	}
	d = 181
	goto a
aa:
	aB = m.Env.PyObject_Call(m, e, f, o)
	a = m.M
	if aB != 0 {
		C = aB
		goto t
	}
	E = 180
	goto g
ab:
	bQ = m.Env.PyObject_GetAttr(m, h, aI)
	a = m.M
	k = bQ
	goto ac
ad:
	aK = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[21])))
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22])))
	bS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bR, T, bS)
	a = m.M
	if s == 0 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		j = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aL + 1
	j = s
x:
	bW = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[20])))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aP == 0 {
		goto af
	}
	bY = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, j, aO)
	a = m.M
	q = bY
ag:
	if q != 0 {
		goto ah
	}
	F = aw
	u = j
	G = 181
	H = k
	goto q
y:
	I = 0
	J = 181
	K = k
	goto Y
ae:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ai
	}
	bT = m.G11
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aM, bU)
	a = m.M
	if bV == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aN = Fn1227(m, T)
	a = m.M
	if aN == 0 {
		goto y
	}
	j = aN
	goto x
af:
	bZ = m.Env.PyObject_GetAttr(m, j, aO)
	a = m.M
	q = bZ
	goto ag
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if k != q {
		goto aj
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	D = 182
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	t = Fn1210(m, b3, b+68, -2147483647)
	a = m.M
	if t == aW {
		d = D
		goto a
	}
	aX = 0
	Fn1260(m, t, aX, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		d = D
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		d = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = D
	goto a
aj:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		x = h
		y = a0
		goto m
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	x = h
	y = a2
	goto m
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, bs, b, v, bt, bu, aa, bv, bw, bx, ab, by, N, bz, y, ac int32
	var ad, bA, bB, bC, ae, af, h, bD, ag, bE, ah, bF, bG, c, O, ai int32
	var aj, bH, ak, P, bI, al, bJ, bK, i, am, bL, an, bM, ao, bN, bO int32
	var d, ap, aq, ar, bP, as, Q, bQ, at, bR, bS, f, bT, bU, w, p int32
	var au, av, aw, ax, bV, ay, R, bW, az, aA, q, z, A, aB, aC, B int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, bX, I int32
	var aR, aS, S, aT, T, aU, aV, bY, U, g, bZ, aW, aX, b0, b1, r int32
	var b2, b3, V, W, aY, aZ, a0, a1, s, x, a2, a3, b4, b5, t, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, J, be, bf, X, Y, bg, bh int32
	var k, j, l, n, o, bi, bj, C, D, E, F, bk, bl, G, H, u int32
	var bm, bn, K, L, bo, bp, e, b6, bq, b7, br int32
	Z = 0
	bs = m.G0
	b = bs - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bt {
	case 0:
		goto B
	case 1:
		goto C
	default:
		br = Z
	}
D:
	m.G0 = b + 16
	return br
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = b7
	goto D
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto l
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b6 == 0 {
		goto c
	}
	Fn2890(m, 0)
	a = m.M
	bq = m.G1
	Fn2382(m, bq+70744, e, bq+2328)
	a = m.M
	goto c
m:
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		e = K
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		e = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	e = K
	goto a
d:
	if u == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	if H == 0 {
		e = G
		goto a
	}
	K = G
	L = H
	goto m
f:
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		G = D
		H = E
		u = F
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		G = D
		H = E
		u = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	G = D
	H = E
	u = F
	goto d
b:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		G = l
		H = n
		u = o
		goto d
	}
	C = k
	D = l
	E = n
	F = o
	goto f
E:
	k = c
	j = f
	l = 469
	n = 0
	o = d
	goto b
F:
	k = s
	j = r
	l = 470
	n = x
	o = 0
	goto b
G:
	X = 469
	Y = 0
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if bg <= 1073741823 {
		goto H
	}
	k = w
	j = f
	l = X
	n = Y
	o = d
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = S
	aT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	T = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aU {
		U = aT
		g = T
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aU + 1
	aV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	U = aV
	g = bY
I:
	bZ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[29])))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if aX == 0 {
		goto J
	}
	b0 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, U, aW)
	a = m.M
	r = b0
K:
	if r != 0 {
		goto L
	}
	K = 470
	L = g
	goto m
h:
	bD = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[26])))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ah == 0 {
		goto M
	}
	bF = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	c = bF
N:
	if c != 0 {
		goto O
	}
	O = 0
	k = O
	j = h
	l = 469
	n = O
	o = O
	goto b
C:
	if l2 != 0 {
		goto P
	}
	e = 469
	goto a
B:
	bu = m.G5
	if l2 == bu {
		goto Q
	}
	aa = 468
	if l2 == 0 {
		e = aa
		goto a
	}
	bv = m.G1
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.Env.PyErr_SetString(m, bx, bv+79133)
	a = m.M
	e = aa
	goto a
Q:
	ab = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24])))
	N = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, by, N, bz)
	a = m.M
	if y == 0 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		h = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
	h = y
	goto h
R:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto o
	}
	bA = m.G11
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ad, bB)
	a = m.M
	if bC != 0 {
		goto S
	}
	e = 469
	goto a
o:
	ae = Fn2385(m, N)
	a = m.M
	if ae != 0 {
		h = ae
		goto h
	}
	e = 469
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
P:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < af {
		S = l2
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = af + 1
	S = l2
	goto g
M:
	bG = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	c = bG
	goto N
O:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bH = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[27])))
	P = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if al == 0 {
		goto T
	}
	bJ = m.T0[al].(func(*base.Module, int32, int32) int32)(m, P, ak)
	a = m.M
	i = bJ
U:
	if i != 0 {
		goto V
	}
	am = 0
	C = c
	D = 469
	E = am
	F = am
	goto f
T:
	bK = m.Env.PyObject_GetAttr(m, P, ak)
	a = m.M
	i = bK
	goto U
V:
	bL = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[28])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ao == 0 {
		goto W
	}
	bN = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, an)
	a = m.M
	d = bN
X:
	if d != 0 {
		goto Y
	}
	ap = 0
	k = c
	j = i
	l = 469
	n = ap
	o = ap
	goto b
W:
	bO = m.Env.PyObject_GetAttr(m, i, an)
	a = m.M
	d = bO
	goto X
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bP = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[29])))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if at == 0 {
		goto Z
	}
	bR = m.T0[at].(func(*base.Module, int32, int32) int32)(m, Q, as)
	a = m.M
	f = bR
aa:
	if f != 0 {
		goto ab
	}
	C = c
	D = 469
	E = 0
	F = d
	goto f
Z:
	bS = m.Env.PyObject_GetAttr(m, Q, as)
	a = m.M
	f = bS
	goto aa
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G43
	if bT != bU {
		goto ac
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
ad:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	bV = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[30])))
	if ay == 0 {
		goto G
	}
	aA = b
	q = ay
	z = w
	A = p
	aB = 2
af:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
ag:
	B = m.Env.PyObject_Vectorcall(m, z, aA, aB, q)
	a = m.M
	if A == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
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
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	aN = 469
	if B == 0 {
		e = aN
		goto a
	}
	aO = Fn2889(m, l0, B, b+12)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if aO == 1 {
		goto ah
	}
	if aO != 0 {
		e = aN
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	S = bX
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	bW = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[30])))
	if az == R {
		goto E
	}
	aA = b + 4
	q = az
	z = c
	A = R
	aB = -2147483647
	goto af
ah:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
J:
	b1 = m.Env.PyObject_GetAttr(m, U, aW)
	a = m.M
	r = b1
	goto K
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = m.G43
	if b2 == b3 {
		goto ai
	}
	s = 0
	x = g
	a2 = b + 4
	a3 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[30])))
	if t == 0 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a4 + 1
ak:
	a5 = m.Env.PyObject_Vectorcall(m, x, a2, a3, t)
	a = m.M
	if s == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if a5 != 0 {
		goto al
	}
	e = 470
	goto a
ai:
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aY + 1
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aZ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ + 1
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	s = W
	x = V
	a2 = b
	a3 = 2
	goto aj
al:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	if J == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
H:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		k = w
		j = f
		l = X
		n = Y
		o = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = w
	j = f
	l = X
	n = Y
	o = d
	goto b
}
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, bx, b, p, by, bz, ad, bA, bB, bC, ae, bD, O, bE, s, af int32
	var ag, bF, bG, bH, ah, ai, d, aj, bI, P, bJ, t, ak, al, bK, bL int32
	var bM, am, f, bN, an, bO, ao, bP, bQ, i, ap, aq, bR, bS, Q, R int32
	var ar, as, at, au, q, j, av, aw, bT, bU, k, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, S, aH, aI, aJ, aK, bV, T, bW, u, aL, aM int32
	var bX, bY, bZ, aN, g, b0, aO, b1, aP, b2, b3, e, aQ, aR, b4, aS int32
	var U, b5, aT, b6, b7, h, b8, aU, V, b9, aV, ca, cb, l, cc, cd int32
	var W, X, aW, aX, aY, aZ, r, n, a0, a1, ce, cf, cg, o, a2, v int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, J, bd, be, bf, bg, Y int32
	var Z, aa, ab, w, bh, bi, bj, bk, bl, K, bm, bn, bo, x, y, z int32
	var A, bp, bq, B, C, D, E, F, G, br, bs, H, I, L, N, bt int32
	var bu, c, ch, bv, ci, bw int32
	ac = 0
	bx = m.G0
	b = bx - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch by {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bw = ac
	}
F:
	m.G0 = b + 32
	return bw
j:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bw = ci
	goto F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto j
a:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ch == 0 {
		goto b
	}
	Fn2890(m, 0)
	a = m.M
	bv = m.G1
	Fn2382(m, bv+85692, c, bv+2328)
	a = m.M
	goto b
c:
	aj = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	P = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[32])))
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, P, bJ)
	a = m.M
	if t == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		f = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
	f = t
k:
	bN = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[33])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if ao == 0 {
		goto H
	}
	bP = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	i = bP
I:
	if i != 0 {
		goto J
	}
	x = 0
	y = 572
	z = f
	A = d
l:
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		B = x
		C = y
		D = z
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		B = x
		C = y
		D = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = x
	C = y
	D = z
d:
	if D == 0 {
		H = B
		I = C
		goto e
	}
	E = B
	F = C
	G = D
m:
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		H = E
		I = F
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		H = E
		I = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = E
	I = F
e:
	if H == 0 {
		c = I
		goto a
	}
	L = H
	N = I
K:
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		c = N
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		c = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = N
	goto a
E:
	if l2 != 0 {
		goto L
	}
	c = 573
	goto a
D:
	bz = m.G5
	if l2 == bz {
		goto M
	}
	ad = 571
	if l2 == 0 {
		c = ad
		goto a
	}
	bA = m.G1
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	m.Env.PyErr_SetString(m, bC, bA+79133)
	a = m.M
	c = ad
	goto a
M:
	ae = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[24])))
	O = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
	bE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bD, O, bE)
	a = m.M
	if s == 0 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		d = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
	d = s
	goto c
N:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto n
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, ag, bG)
	a = m.M
	if bH != 0 {
		goto O
	}
	c = 572
	goto a
n:
	ah = Fn2385(m, O)
	a = m.M
	if ah != 0 {
		d = ah
		goto c
	}
	c = 572
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
L:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
o:
	bo = 0
	x = bo
	y = 572
	z = bo
	A = d
	goto l
G:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Q
	}
	bK = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, al, bL)
	a = m.M
	if bM == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn2385(m, P)
	a = m.M
	if am == 0 {
		goto o
	}
	f = am
	goto k
H:
	bQ = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	i = bQ
	goto I
J:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G43
	if bR == bS {
		goto R
	}
	q = d
	j = 0
	av = b + 4
	aw = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[34])))
	if k == 0 {
		aH = i
		aI = q
		aJ = j
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
U:
	ay = m.Env.PyObject_Vectorcall(m, q, av, aw, k)
	a = m.M
	if j == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if ay != 0 {
		goto V
	}
	S = 0
	aH = S
	aI = S
	aJ = S
T:
	Y = aH
	Z = 572
	aa = 0
	ab = aI
	w = aJ
W:
	if w == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if ab == 0 {
		B = Y
		C = Z
		D = aa
		goto d
	}
	x = Y
	y = Z
	z = aa
	A = ab
	goto l
R:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
X:
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
Y:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	q = Q
	j = R
	av = b
	aw = 2
	goto S
Z:
	bj = Fn2889(m, l0, v, b+28)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if bj == 1 {
		goto aa
	}
	if bj == 0 {
		goto b
	}
	c = 573
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ay
	aK = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[25])))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bV, T, bW)
	a = m.M
	if u == 0 {
		goto ab
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		g = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aL + 1
	g = u
v:
	b0 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[26])))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aP == 0 {
		goto ac
	}
	b2 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	e = b2
ad:
	if e != 0 {
		goto ae
	}
	E = 0
	F = 573
	G = g
	goto m
ab:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto w
	}
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aM, bY)
	a = m.M
	if bZ != 0 {
		goto af
	}
	c = 573
	goto a
w:
	aN = Fn2385(m, T)
	a = m.M
	if aN != 0 {
		g = aN
		goto v
	}
	c = 573
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ac:
	b3 = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	e = b3
	goto ad
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	b4 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[27])))
	U = *(*int32)(unsafe.Add(a, uint32(p)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aT == 0 {
		goto ag
	}
	b6 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, U, aS)
	a = m.M
	h = b6
ah:
	if h != 0 {
		goto ai
	}
	L = e
	N = 573
	goto K
ag:
	b7 = m.Env.PyObject_GetAttr(m, U, aS)
	a = m.M
	h = b7
	goto ah
ai:
	b8 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[29])))
	V = *(*int32)(unsafe.Add(a, uint32(p)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aV == 0 {
		goto aj
	}
	ca = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, V, aU)
	a = m.M
	l = ca
ak:
	if l != 0 {
		goto al
	}
	E = e
	F = 573
	G = h
	goto m
aj:
	cb = m.Env.PyObject_GetAttr(m, V, aU)
	a = m.M
	l = cb
	goto ak
al:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G43
	if cc == cd {
		goto am
	}
	r = e
	n = 0
	a0 = b | 4
	a1 = -2147483645
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	ce = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	cg = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[30])))
	if o == 0 {
		bd = r
		be = h
		bf = n
		bg = l
		goto ao
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
ap:
	v = m.Env.PyObject_Vectorcall(m, r, a0, a1, o)
	a = m.M
	if n == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if v != 0 {
		goto Z
	}
	J = 0
	bd = J
	be = J
	bf = J
	bg = J
ao:
	Y = bd
	Z = 573
	aa = be
	ab = bf
	w = bg
	goto W
am:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	r = W
	n = X
	a0 = b
	a1 = 4
	goto an
aa:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
}
func Fn2990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, bv, b, K, bw, bx, Y, by, bz, bA, Z, bB, L, bC, u, aa int32
	var ab, bD, bE, bF, ac, ad, g, bG, ae, bH, af, bI, bJ, c, ag, ah int32
	var ai, aj, bK, N, bL, v, ak, al, bM, bN, bO, am, d, bP, an, O int32
	var bQ, ao, bR, bS, h, P, Q, bT, ap, bU, aq, bV, bW, i, ar, as int32
	var bX, bY, R, S, at, au, av, aw, q, ax, j, ay, bZ, b0, k, az int32
	var l, aA, aB, aC, aD, aE, aF, aG, aH, T, aI, aJ, aK, b1, aL, U int32
	var b2, aM, b3, b4, n, b5, b6, V, W, aN, aO, aP, aQ, r, aR, f int32
	var aS, b7, b8, o, aT, w, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, C, a8, a9, ba, bb, D, x, E, F, bc, bd, s int32
	var be, bf, bg, bh, bi, G, H, I, t, p, J, bj, bk, bl, bm, y int32
	var z, A, B, bn, bo, bp, bq, br, bs, e, b9, bt, ca, bu int32
	X = 0
	bv = m.G0
	b = bv - 32
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bw {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bu = X
	}
H:
	m.G0 = b + 32
	return bu
l:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = ca
	goto H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto l
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b9 == 0 {
		goto b
	}
	Fn2890(m, 0)
	a = m.M
	bt = m.G1
	Fn2382(m, bt+20921, e, bt+2328)
	a = m.M
	goto b
c:
	bG = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[26])))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if af == 0 {
		goto I
	}
	bI = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	c = bI
J:
	if c != 0 {
		goto K
	}
	ag = 0
	D = ag
	x = g
	E = 583
	F = ag
m:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	s = 0
	if F == s {
		y = D
		z = s
		A = E
		B = s
		goto L
	}
	G = D
	H = s
	I = E
	t = F
	p = s
	J = s
d:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if p == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	y = G
	z = J
	A = I
	B = H
L:
	if y == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	if B == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if z == 0 {
		e = A
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		e = A
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = A
	goto a
G:
	if l2 != 0 {
		goto M
	}
	e = 583
	goto a
F:
	bx = m.G5
	if l2 == bx {
		goto N
	}
	Y = 582
	if l2 == 0 {
		e = Y
		goto a
	}
	by = m.G1
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+79133)
	a = m.M
	e = Y
	goto a
N:
	Z = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[24])))
	L = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[25])))
	bC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bB, L, bC)
	a = m.M
	if u == 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		g = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
	g = u
	goto c
O:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto p
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ab, bE)
	a = m.M
	if bF != 0 {
		goto P
	}
	e = 583
	goto a
p:
	ac = Fn2385(m, L)
	a = m.M
	if ac != 0 {
		g = ac
		goto c
	}
	e = 583
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
I:
	bJ = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	c = bJ
	goto J
q:
	bi = 0
	G = bf
	H = bi
	I = bg
	t = c
	p = bh
	J = bi
	goto d
r:
	be = 0
	bf = be
	bg = 584
	bh = be
	goto q
K:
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
	aj = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	N = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31])))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bK, N, bL)
	a = m.M
	if v == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		d = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	d = v
t:
	bP = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[27])))
	O = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if ao == 0 {
		goto S
	}
	bR = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, O, an)
	a = m.M
	h = bR
T:
	P = 584
	Q = 0
	if h == Q {
		bf = d
		bg = P
		bh = Q
		goto q
	}
	bT = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[35])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aq == 0 {
		goto U
	}
	bV = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	i = bV
V:
	if i != 0 {
		goto W
	}
	G = d
	H = h
	I = P
	t = c
	p = Q
	J = 0
	goto d
R:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto X
	}
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, al, bN)
	a = m.M
	if bO == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	am = Fn2385(m, N)
	a = m.M
	if am == 0 {
		goto r
	}
	d = am
	goto t
S:
	bS = m.Env.PyObject_GetAttr(m, O, an)
	a = m.M
	h = bS
	goto T
U:
	bW = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	i = bW
	goto V
W:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = m.G43
	if bX == bY {
		goto Y
	}
	q = d
	ax = b + 4
	j = 0
	ay = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
	if k == 0 {
		aI = q
		aJ = j
		aK = i
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ab:
	l = m.Env.PyObject_Vectorcall(m, q, ax, ay, k)
	a = m.M
	if j == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if l != 0 {
		goto ac
	}
	T = 0
	aI = T
	aJ = T
	aK = T
aa:
	G = aI
	H = 0
	I = P
	t = c
	p = aJ
	J = aK
	goto d
Y:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	q = R
	ax = b
	j = S
	ay = 2
	goto Z
ac:
	b1 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[29])))
	U = *(*int32)(unsafe.Add(a, uint32(K)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aM == 0 {
		goto af
	}
	b3 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, U, aL)
	a = m.M
	n = b3
ag:
	if n != 0 {
		goto ah
	}
	D = 0
	x = l
	E = 586
	F = c
	goto m
af:
	b4 = m.Env.PyObject_GetAttr(m, U, aL)
	a = m.M
	n = b4
	goto ag
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G43
	if b5 == b6 {
		goto ai
	}
	r = c
	aR = b | 4
	f = 0
	aS = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	b7 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	b8 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[36])))
	if o == 0 {
		goto ak
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
al:
	w = m.Env.PyObject_Vectorcall(m, r, aR, aS, o)
	a = m.M
	if f == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	a4 = 583
	if w == 0 {
		e = a4
		goto a
	}
	a5 = Fn2889(m, l0, w, b+28)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if a5 == 1 {
		goto am
	}
	if a5 != 0 {
		e = a4
		goto a
	}
	goto b
ai:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
an:
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aO + 1
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	r = V
	aR = b
	f = W
	aS = 2
	goto aj
ak:
	if f == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	D = n
	x = l
	E = 583
	F = r
	goto m
am:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
}
func Fn2997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, D, ba, E, F, P, G, Q, bb, bc, R, bd, S, be, T int32
	var o, U, bf, V, bg, W, p, bh, H, bi, I, X, J, Y, bj, Z int32
	var bk, bl, bm, aa, bn, ab, bo, q, bp, bq, br, r, s, bs, ac, bt int32
	var f, bu, ad, bv, bw, c, ae, bx, g, af, by, bz, j, ag, ah, ai int32
	var aj, ak, al, am, bA, K, bB, k, an, ao, bC, bD, bE, ap, d, bF int32
	var aq, bG, ar, bH, bI, h, bJ, bK, L, N, as, at, au, av, l, i int32
	var aw, ax, bL, ay, az, aA, aB, aC, aD, aE, aF, O, aG, aH, aI, aJ int32
	var aK, aL, aM, t, aN, aO, aP, e, u, aQ, aR, v, aS, aT, w, aU int32
	var aV, x, aW, aX, aY, y, bM, bN, bO, z, aZ, a0, A, a1, a2, B int32
	var a3, a4, C, a5, a6, a7, n int32
	var a8, bP, bQ int64
	_, _ = br, bO
	a9 = m.G0
	b = a9 - 112
	m.G0 = b
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	D = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bP = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto g
	}
	if E == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 93774
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30796
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, q+124823, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a7 = m.G1
	Fn2382(m, a7+93749, 624, a7+2328)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 93774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30796
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, y+124823, b+32)
	a = m.M
	goto g
e:
	bs = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[27])))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ad == 0 {
		goto B
	}
	bv = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	c = bv
C:
	if c == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bx = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[40])))
	if g == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = af + 1
G:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[41])))
	j = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483646), g)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if j == 0 {
		goto b
	}
	am = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[24])))
	K = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[42])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bA, K, bB)
	a = m.M
	if k == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		d = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
	d = k
v:
	bF = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[29])))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ar == 0 {
		goto I
	}
	bH = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	h = bH
J:
	if h == 0 {
		goto K
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G43
	if bJ == bK {
		goto L
	}
	l = d
	i = 0
	aw = b + 64 | 4
	ax = -2147483645
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	ay = Fn2378(m, l, aw, ax)
	a = m.M
	if i == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if ay == 0 {
		goto a
	}
	t = ay
N:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		e = t
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		e = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = t
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		n = e
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		n = e
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = e
	goto d
o:
	if l2 != 2 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	bj = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Z {
		goto Q
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = Z + 1
Q:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = m.G30
	aa = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < aa {
		goto R
	}
	bn = m.G30
	*(*int32)(unsafe.Add(a, uint32(bn))) = aa + 1
R:
	ab = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	bo = m.G5
	r = bo
	s = ab
	goto e
p:
	bb = m.G1
	bc = Fn2878(m, l3, l1+l2<<2, b+64, b+96, l2, E, bb+93774)
	a = m.M
	if bc < 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R != 0 {
		o = R
		goto S
	}
	bd = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < S {
		goto T
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = S + 1
T:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	o = T
S:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		p = U
		goto U
	}
	bf = m.G30
	V = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < V {
		goto V
	}
	bg = m.G30
	*(*int32)(unsafe.Add(a, uint32(bg))) = V + 1
V:
	W = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	p = W
U:
	if 1 < uint32(l2) {
		r = o
		s = p
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bh == 0 {
		aY = l2
		goto r
	}
	H = l2 + 1
	if H == 2 {
		r = o
		s = p
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b+96+H<<2)))
	if bi == 0 {
		aY = H
		goto r
	}
	r = o
	s = p
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto p
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
B:
	bw = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	c = bw
	goto C
D:
	aP = m.G1
	Fn2382(m, aP+93749, 631, aP+2328)
	a = m.M
	e = 0
	goto f
a:
	aM = m.G1
	Fn2382(m, aM+93749, 636, aM+2328)
	a = m.M
	t = 0
	goto N
K:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	aJ = m.G1
	Fn2382(m, aJ+93749, 631, aJ+2328)
	a = m.M
	e = 0
	goto f
F:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto b
	}
	O = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		aH = O
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG
Y:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
H:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto Z
	}
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, ao, bD)
	a = m.M
	if bE == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ap = Fn2385(m, K)
	a = m.M
	if ap == 0 {
		goto a
	}
	d = ap
	goto v
I:
	bI = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	h = bI
	goto J
L:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
aa:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
ab:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	l = L
	i = N
	aw = b + 64
	ax = 4
	goto M
}
func Fn2999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, bv, b, K, bw, bx, Y, by, bz, bA, Z, bB, L, bC, u, aa int32
	var ab, bD, bE, bF, ac, ad, g, bG, ae, bH, af, bI, bJ, c, ag, ah int32
	var ai, aj, bK, N, bL, v, ak, al, bM, bN, bO, am, d, bP, an, O int32
	var bQ, ao, bR, bS, h, P, Q, bT, ap, bU, aq, bV, bW, i, ar, as int32
	var bX, bY, R, S, at, au, av, aw, q, ax, j, ay, bZ, b0, k, az int32
	var l, aA, aB, aC, aD, aE, aF, aG, aH, T, aI, aJ, aK, b1, aL, U int32
	var b2, aM, b3, b4, n, b5, b6, V, W, aN, aO, aP, aQ, r, aR, f int32
	var aS, b7, b8, o, aT, w, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, C, a8, a9, ba, bb, D, x, E, F, bc, bd, s int32
	var be, bf, bg, bh, bi, G, H, I, t, p, J, bj, bk, bl, bm, y int32
	var z, A, B, bn, bo, bp, bq, br, bs, e, b9, bt, ca, bu int32
	X = 0
	bv = m.G0
	b = bv - 32
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bw {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bu = X
	}
H:
	m.G0 = b + 32
	return bu
l:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = ca
	goto H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto l
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b9 == 0 {
		goto b
	}
	Fn2890(m, 0)
	a = m.M
	bt = m.G1
	Fn2382(m, bt+42941, e, bt+2328)
	a = m.M
	goto b
c:
	bG = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[26])))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if af == 0 {
		goto I
	}
	bI = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	c = bI
J:
	if c != 0 {
		goto K
	}
	ag = 0
	D = ag
	x = g
	E = 641
	F = ag
m:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	s = 0
	if F == s {
		y = D
		z = s
		A = E
		B = s
		goto L
	}
	G = D
	H = s
	I = E
	t = F
	p = s
	J = s
d:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if p == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	y = G
	z = J
	A = I
	B = H
L:
	if y == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	if B == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if z == 0 {
		e = A
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		e = A
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = A
	goto a
G:
	if l2 != 0 {
		goto M
	}
	e = 641
	goto a
F:
	bx = m.G5
	if l2 == bx {
		goto N
	}
	Y = 640
	if l2 == 0 {
		e = Y
		goto a
	}
	by = m.G1
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+79133)
	a = m.M
	e = Y
	goto a
N:
	Z = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[24])))
	L = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[25])))
	bC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bB, L, bC)
	a = m.M
	if u == 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		g = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
	g = u
	goto c
O:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto p
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ab, bE)
	a = m.M
	if bF != 0 {
		goto P
	}
	e = 641
	goto a
p:
	ac = Fn2385(m, L)
	a = m.M
	if ac != 0 {
		g = ac
		goto c
	}
	e = 641
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
I:
	bJ = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	c = bJ
	goto J
q:
	bi = 0
	G = bf
	H = bi
	I = bg
	t = c
	p = bh
	J = bi
	goto d
r:
	be = 0
	bf = be
	bg = 642
	bh = be
	goto q
K:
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
	aj = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	N = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31])))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bK, N, bL)
	a = m.M
	if v == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		d = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	d = v
t:
	bP = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[27])))
	O = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if ao == 0 {
		goto S
	}
	bR = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, O, an)
	a = m.M
	h = bR
T:
	P = 642
	Q = 0
	if h == Q {
		bf = d
		bg = P
		bh = Q
		goto q
	}
	bT = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[43])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aq == 0 {
		goto U
	}
	bV = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	i = bV
V:
	if i != 0 {
		goto W
	}
	G = d
	H = h
	I = P
	t = c
	p = Q
	J = 0
	goto d
R:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto X
	}
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, al, bN)
	a = m.M
	if bO == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	am = Fn2385(m, N)
	a = m.M
	if am == 0 {
		goto r
	}
	d = am
	goto t
S:
	bS = m.Env.PyObject_GetAttr(m, O, an)
	a = m.M
	h = bS
	goto T
U:
	bW = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	i = bW
	goto V
W:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = m.G43
	if bX == bY {
		goto Y
	}
	q = d
	ax = b + 4
	j = 0
	ay = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
	if k == 0 {
		aI = q
		aJ = j
		aK = i
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ab:
	l = m.Env.PyObject_Vectorcall(m, q, ax, ay, k)
	a = m.M
	if j == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if l != 0 {
		goto ac
	}
	T = 0
	aI = T
	aJ = T
	aK = T
aa:
	G = aI
	H = 0
	I = P
	t = c
	p = aJ
	J = aK
	goto d
Y:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	q = R
	ax = b
	j = S
	ay = 2
	goto Z
ac:
	b1 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[29])))
	U = *(*int32)(unsafe.Add(a, uint32(K)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aM == 0 {
		goto af
	}
	b3 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, U, aL)
	a = m.M
	n = b3
ag:
	if n != 0 {
		goto ah
	}
	D = 0
	x = l
	E = 644
	F = c
	goto m
af:
	b4 = m.Env.PyObject_GetAttr(m, U, aL)
	a = m.M
	n = b4
	goto ag
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G43
	if b5 == b6 {
		goto ai
	}
	r = c
	aR = b | 4
	f = 0
	aS = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	b7 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	b8 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[36])))
	if o == 0 {
		goto ak
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
al:
	w = m.Env.PyObject_Vectorcall(m, r, aR, aS, o)
	a = m.M
	if f == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	a4 = 641
	if w == 0 {
		e = a4
		goto a
	}
	a5 = Fn2889(m, l0, w, b+28)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if a5 == 1 {
		goto am
	}
	if a5 != 0 {
		e = a4
		goto a
	}
	goto b
ai:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
an:
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aO + 1
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	r = V
	aR = b
	f = W
	aS = 2
	goto aj
ak:
	if f == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	D = n
	x = l
	E = 641
	F = r
	goto m
am:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
}
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, bv, b, K, bw, bx, Y, by, bz, bA, Z, bB, L, bC, u, aa int32
	var ab, bD, bE, bF, ac, ad, g, bG, ae, bH, af, bI, bJ, c, ag, ah int32
	var ai, aj, bK, N, bL, v, ak, al, bM, bN, bO, am, d, bP, an, O int32
	var bQ, ao, bR, bS, h, P, Q, bT, ap, bU, aq, bV, bW, i, ar, as int32
	var bX, bY, R, S, at, au, av, aw, q, ax, j, ay, bZ, b0, k, az int32
	var l, aA, aB, aC, aD, aE, aF, aG, aH, T, aI, aJ, aK, b1, aL, U int32
	var b2, aM, b3, b4, n, b5, b6, V, W, aN, aO, aP, aQ, r, aR, f int32
	var aS, b7, b8, o, aT, w, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, C, a8, a9, ba, bb, D, x, E, F, bc, bd, s int32
	var be, bf, bg, bh, bi, G, H, I, t, p, J, bj, bk, bl, bm, y int32
	var z, A, B, bn, bo, bp, bq, br, bs, e, b9, bt, ca, bu int32
	X = 0
	bv = m.G0
	b = bv - 32
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bw {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bu = X
	}
H:
	m.G0 = b + 32
	return bu
l:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = ca
	goto H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto l
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b9 == 0 {
		goto b
	}
	Fn2890(m, 0)
	a = m.M
	bt = m.G1
	Fn2382(m, bt+36167, e, bt+2328)
	a = m.M
	goto b
c:
	bG = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[26])))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if af == 0 {
		goto I
	}
	bI = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	c = bI
J:
	if c != 0 {
		goto K
	}
	ag = 0
	D = ag
	x = g
	E = 683
	F = ag
m:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	s = 0
	if F == s {
		y = D
		z = s
		A = E
		B = s
		goto L
	}
	G = D
	H = s
	I = E
	t = F
	p = s
	J = s
d:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if p == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	y = G
	z = J
	A = I
	B = H
L:
	if y == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	if B == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if z == 0 {
		e = A
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		e = A
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = A
	goto a
G:
	if l2 != 0 {
		goto M
	}
	e = 683
	goto a
F:
	bx = m.G5
	if l2 == bx {
		goto N
	}
	Y = 682
	if l2 == 0 {
		e = Y
		goto a
	}
	by = m.G1
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+79133)
	a = m.M
	e = Y
	goto a
N:
	Z = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[24])))
	L = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[25])))
	bC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bB, L, bC)
	a = m.M
	if u == 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		g = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
	g = u
	goto c
O:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto p
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ab, bE)
	a = m.M
	if bF != 0 {
		goto P
	}
	e = 683
	goto a
p:
	ac = Fn2385(m, L)
	a = m.M
	if ac != 0 {
		g = ac
		goto c
	}
	e = 683
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
I:
	bJ = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	c = bJ
	goto J
q:
	bi = 0
	G = bf
	H = bi
	I = bg
	t = c
	p = bh
	J = bi
	goto d
r:
	be = 0
	bf = be
	bg = 684
	bh = be
	goto q
K:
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
	aj = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	N = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31])))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bK, N, bL)
	a = m.M
	if v == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		d = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	d = v
t:
	bP = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[27])))
	O = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if ao == 0 {
		goto S
	}
	bR = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, O, an)
	a = m.M
	h = bR
T:
	P = 684
	Q = 0
	if h == Q {
		bf = d
		bg = P
		bh = Q
		goto q
	}
	bT = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[44])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aq == 0 {
		goto U
	}
	bV = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	i = bV
V:
	if i != 0 {
		goto W
	}
	G = d
	H = h
	I = P
	t = c
	p = Q
	J = 0
	goto d
R:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto X
	}
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, al, bN)
	a = m.M
	if bO == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	am = Fn2385(m, N)
	a = m.M
	if am == 0 {
		goto r
	}
	d = am
	goto t
S:
	bS = m.Env.PyObject_GetAttr(m, O, an)
	a = m.M
	h = bS
	goto T
U:
	bW = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	i = bW
	goto V
W:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = m.G43
	if bX == bY {
		goto Y
	}
	q = d
	ax = b + 4
	j = 0
	ay = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
	if k == 0 {
		aI = q
		aJ = j
		aK = i
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ab:
	l = m.Env.PyObject_Vectorcall(m, q, ax, ay, k)
	a = m.M
	if j == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if l != 0 {
		goto ac
	}
	T = 0
	aI = T
	aJ = T
	aK = T
aa:
	G = aI
	H = 0
	I = P
	t = c
	p = aJ
	J = aK
	goto d
Y:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	q = R
	ax = b
	j = S
	ay = 2
	goto Z
ac:
	b1 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[29])))
	U = *(*int32)(unsafe.Add(a, uint32(K)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aM == 0 {
		goto af
	}
	b3 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, U, aL)
	a = m.M
	n = b3
ag:
	if n != 0 {
		goto ah
	}
	D = 0
	x = l
	E = 686
	F = c
	goto m
af:
	b4 = m.Env.PyObject_GetAttr(m, U, aL)
	a = m.M
	n = b4
	goto ag
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G43
	if b5 == b6 {
		goto ai
	}
	r = c
	aR = b | 4
	f = 0
	aS = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	b7 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	b8 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[36])))
	if o == 0 {
		goto ak
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
al:
	w = m.Env.PyObject_Vectorcall(m, r, aR, aS, o)
	a = m.M
	if f == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	a4 = 683
	if w == 0 {
		e = a4
		goto a
	}
	a5 = Fn2889(m, l0, w, b+28)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if a5 == 1 {
		goto am
	}
	if a5 != 0 {
		e = a4
		goto a
	}
	goto b
ai:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
an:
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aO + 1
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	r = V
	aR = b
	f = W
	aS = 2
	goto aj
ak:
	if f == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	D = n
	x = l
	E = 683
	F = r
	goto m
am:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
}
func Fn3018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, bv, b, K, bw, bx, Y, by, bz, bA, Z, bB, L, bC, u, aa int32
	var ab, bD, bE, bF, ac, ad, g, bG, ae, bH, af, bI, bJ, c, ag, ah int32
	var ai, aj, bK, N, bL, v, ak, al, bM, bN, bO, am, d, bP, an, O int32
	var bQ, ao, bR, bS, h, P, Q, bT, ap, bU, aq, bV, bW, i, ar, as int32
	var bX, bY, R, S, at, au, av, aw, q, ax, j, ay, bZ, b0, k, az int32
	var l, aA, aB, aC, aD, aE, aF, aG, aH, T, aI, aJ, aK, b1, aL, U int32
	var b2, aM, b3, b4, n, b5, b6, V, W, aN, aO, aP, aQ, r, aR, f int32
	var aS, b7, b8, o, aT, w, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, C, a8, a9, ba, bb, D, x, E, F, bc, bd, s int32
	var be, bf, bg, bh, bi, G, H, I, t, p, J, bj, bk, bl, bm, y int32
	var z, A, B, bn, bo, bp, bq, br, bs, e, b9, bt, ca, bu int32
	X = 0
	bv = m.G0
	b = bv - 32
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bw {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bu = X
	}
H:
	m.G0 = b + 32
	return bu
l:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = ca
	goto H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto l
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b9 == 0 {
		goto b
	}
	Fn2890(m, 0)
	a = m.M
	bt = m.G1
	Fn2382(m, bt+81326, e, bt+2328)
	a = m.M
	goto b
c:
	bG = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[26])))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if af == 0 {
		goto I
	}
	bI = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	c = bI
J:
	if c != 0 {
		goto K
	}
	ag = 0
	D = ag
	x = g
	E = 704
	F = ag
m:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	s = 0
	if F == s {
		y = D
		z = s
		A = E
		B = s
		goto L
	}
	G = D
	H = s
	I = E
	t = F
	p = s
	J = s
d:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if p == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	y = G
	z = J
	A = I
	B = H
L:
	if y == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	if B == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if z == 0 {
		e = A
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		e = A
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = A
	goto a
G:
	if l2 != 0 {
		goto M
	}
	e = 704
	goto a
F:
	bx = m.G5
	if l2 == bx {
		goto N
	}
	Y = 703
	if l2 == 0 {
		e = Y
		goto a
	}
	by = m.G1
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+79133)
	a = m.M
	e = Y
	goto a
N:
	Z = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[24])))
	L = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[25])))
	bC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bB, L, bC)
	a = m.M
	if u == 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		g = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
	g = u
	goto c
O:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto p
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ab, bE)
	a = m.M
	if bF != 0 {
		goto P
	}
	e = 704
	goto a
p:
	ac = Fn2385(m, L)
	a = m.M
	if ac != 0 {
		g = ac
		goto c
	}
	e = 704
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
I:
	bJ = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	c = bJ
	goto J
q:
	bi = 0
	G = bf
	H = bi
	I = bg
	t = c
	p = bh
	J = bi
	goto d
r:
	be = 0
	bf = be
	bg = 705
	bh = be
	goto q
K:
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
	aj = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	N = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31])))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bK, N, bL)
	a = m.M
	if v == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		d = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	d = v
t:
	bP = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[27])))
	O = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if ao == 0 {
		goto S
	}
	bR = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, O, an)
	a = m.M
	h = bR
T:
	P = 705
	Q = 0
	if h == Q {
		bf = d
		bg = P
		bh = Q
		goto q
	}
	bT = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[45])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aq == 0 {
		goto U
	}
	bV = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	i = bV
V:
	if i != 0 {
		goto W
	}
	G = d
	H = h
	I = P
	t = c
	p = Q
	J = 0
	goto d
R:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto X
	}
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, al, bN)
	a = m.M
	if bO == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	am = Fn2385(m, N)
	a = m.M
	if am == 0 {
		goto r
	}
	d = am
	goto t
S:
	bS = m.Env.PyObject_GetAttr(m, O, an)
	a = m.M
	h = bS
	goto T
U:
	bW = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	i = bW
	goto V
W:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = m.G43
	if bX == bY {
		goto Y
	}
	q = d
	ax = b + 4
	j = 0
	ay = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
	if k == 0 {
		aI = q
		aJ = j
		aK = i
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ab:
	l = m.Env.PyObject_Vectorcall(m, q, ax, ay, k)
	a = m.M
	if j == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if l != 0 {
		goto ac
	}
	T = 0
	aI = T
	aJ = T
	aK = T
aa:
	G = aI
	H = 0
	I = P
	t = c
	p = aJ
	J = aK
	goto d
Y:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	q = R
	ax = b
	j = S
	ay = 2
	goto Z
ac:
	b1 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[29])))
	U = *(*int32)(unsafe.Add(a, uint32(K)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aM == 0 {
		goto af
	}
	b3 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, U, aL)
	a = m.M
	n = b3
ag:
	if n != 0 {
		goto ah
	}
	D = 0
	x = l
	E = 707
	F = c
	goto m
af:
	b4 = m.Env.PyObject_GetAttr(m, U, aL)
	a = m.M
	n = b4
	goto ag
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G43
	if b5 == b6 {
		goto ai
	}
	r = c
	aR = b | 4
	f = 0
	aS = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	b7 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	b8 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[36])))
	if o == 0 {
		goto ak
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
al:
	w = m.Env.PyObject_Vectorcall(m, r, aR, aS, o)
	a = m.M
	if f == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	a4 = 704
	if w == 0 {
		e = a4
		goto a
	}
	a5 = Fn2889(m, l0, w, b+28)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if a5 == 1 {
		goto am
	}
	if a5 != 0 {
		e = a4
		goto a
	}
	goto b
ai:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
an:
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aO + 1
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	r = V
	aR = b
	f = W
	aS = 2
	goto aj
ak:
	if f == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	D = n
	x = l
	E = 704
	F = r
	goto m
am:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
}
func Fn3046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, bv, b, K, bw, bx, Y, by, bz, bA, Z, bB, L, bC, u, aa int32
	var ab, bD, bE, bF, ac, ad, g, bG, ae, bH, af, bI, bJ, c, ag, ah int32
	var ai, aj, bK, N, bL, v, ak, al, bM, bN, bO, am, d, bP, an, O int32
	var bQ, ao, bR, bS, h, P, Q, bT, ap, bU, aq, bV, bW, i, ar, as int32
	var bX, bY, R, S, at, au, av, aw, q, ax, j, ay, bZ, b0, k, az int32
	var l, aA, aB, aC, aD, aE, aF, aG, aH, T, aI, aJ, aK, b1, aL, U int32
	var b2, aM, b3, b4, n, b5, b6, V, W, aN, aO, aP, aQ, r, aR, f int32
	var aS, b7, b8, o, aT, w, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, C, a8, a9, ba, bb, D, x, E, F, bc, bd, s int32
	var be, bf, bg, bh, bi, G, H, I, t, p, J, bj, bk, bl, bm, y int32
	var z, A, B, bn, bo, bp, bq, br, bs, e, b9, bt, ca, bu int32
	X = 0
	bv = m.G0
	b = bv - 32
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bw {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bu = X
	}
H:
	m.G0 = b + 32
	return bu
l:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = ca
	goto H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto l
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b9 == 0 {
		goto b
	}
	Fn2890(m, 0)
	a = m.M
	bt = m.G1
	Fn2382(m, bt+38906, e, bt+2328)
	a = m.M
	goto b
c:
	bG = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[26])))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if af == 0 {
		goto I
	}
	bI = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	c = bI
J:
	if c != 0 {
		goto K
	}
	ag = 0
	D = ag
	x = g
	E = 815
	F = ag
m:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	s = 0
	if F == s {
		y = D
		z = s
		A = E
		B = s
		goto L
	}
	G = D
	H = s
	I = E
	t = F
	p = s
	J = s
d:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if p == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	y = G
	z = J
	A = I
	B = H
L:
	if y == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	if B == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if z == 0 {
		e = A
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		e = A
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = A
	goto a
G:
	if l2 != 0 {
		goto M
	}
	e = 815
	goto a
F:
	bx = m.G5
	if l2 == bx {
		goto N
	}
	Y = 814
	if l2 == 0 {
		e = Y
		goto a
	}
	by = m.G1
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+79133)
	a = m.M
	e = Y
	goto a
N:
	Z = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[24])))
	L = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[25])))
	bC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bB, L, bC)
	a = m.M
	if u == 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		g = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
	g = u
	goto c
O:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto p
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ab, bE)
	a = m.M
	if bF != 0 {
		goto P
	}
	e = 815
	goto a
p:
	ac = Fn2385(m, L)
	a = m.M
	if ac != 0 {
		g = ac
		goto c
	}
	e = 815
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
I:
	bJ = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	c = bJ
	goto J
q:
	bi = 0
	G = bf
	H = bi
	I = bg
	t = c
	p = bh
	J = bi
	goto d
r:
	be = 0
	bf = be
	bg = 816
	bh = be
	goto q
K:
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
	aj = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	N = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31])))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bK, N, bL)
	a = m.M
	if v == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		d = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	d = v
t:
	bP = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[27])))
	O = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if ao == 0 {
		goto S
	}
	bR = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, O, an)
	a = m.M
	h = bR
T:
	P = 816
	Q = 0
	if h == Q {
		bf = d
		bg = P
		bh = Q
		goto q
	}
	bT = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[46])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aq == 0 {
		goto U
	}
	bV = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	i = bV
V:
	if i != 0 {
		goto W
	}
	G = d
	H = h
	I = P
	t = c
	p = Q
	J = 0
	goto d
R:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto X
	}
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, al, bN)
	a = m.M
	if bO == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	am = Fn2385(m, N)
	a = m.M
	if am == 0 {
		goto r
	}
	d = am
	goto t
S:
	bS = m.Env.PyObject_GetAttr(m, O, an)
	a = m.M
	h = bS
	goto T
U:
	bW = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	i = bW
	goto V
W:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = m.G43
	if bX == bY {
		goto Y
	}
	q = d
	ax = b + 4
	j = 0
	ay = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
	if k == 0 {
		aI = q
		aJ = j
		aK = i
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ab:
	l = m.Env.PyObject_Vectorcall(m, q, ax, ay, k)
	a = m.M
	if j == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if l != 0 {
		goto ac
	}
	T = 0
	aI = T
	aJ = T
	aK = T
aa:
	G = aI
	H = 0
	I = P
	t = c
	p = aJ
	J = aK
	goto d
Y:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	q = R
	ax = b
	j = S
	ay = 2
	goto Z
ac:
	b1 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[29])))
	U = *(*int32)(unsafe.Add(a, uint32(K)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aM == 0 {
		goto af
	}
	b3 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, U, aL)
	a = m.M
	n = b3
ag:
	if n != 0 {
		goto ah
	}
	D = 0
	x = l
	E = 818
	F = c
	goto m
af:
	b4 = m.Env.PyObject_GetAttr(m, U, aL)
	a = m.M
	n = b4
	goto ag
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G43
	if b5 == b6 {
		goto ai
	}
	r = c
	aR = b | 4
	f = 0
	aS = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	b7 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	b8 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[36])))
	if o == 0 {
		goto ak
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
al:
	w = m.Env.PyObject_Vectorcall(m, r, aR, aS, o)
	a = m.M
	if f == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	a4 = 815
	if w == 0 {
		e = a4
		goto a
	}
	a5 = Fn2889(m, l0, w, b+28)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if a5 == 1 {
		goto am
	}
	if a5 != 0 {
		e = a4
		goto a
	}
	goto b
ai:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
an:
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aO + 1
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	r = V
	aR = b
	f = W
	aS = 2
	goto aj
ak:
	if f == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	D = n
	x = l
	E = 815
	F = r
	goto m
am:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
}
func Fn3067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, D, ba, E, F, P, G, Q, bb, bc, R, bd, S, be, T int32
	var o, U, bf, V, bg, W, p, bh, H, bi, I, X, J, Y, bj, Z int32
	var bk, bl, bm, aa, bn, ab, bo, q, bp, bq, br, r, s, bs, ac, bt int32
	var f, bu, ad, bv, bw, c, ae, bx, g, af, by, bz, j, ag, ah, ai int32
	var aj, ak, al, am, bA, K, bB, k, an, ao, bC, bD, bE, ap, d, bF int32
	var aq, bG, ar, bH, bI, h, bJ, bK, L, N, as, at, au, av, l, i int32
	var aw, ax, bL, ay, az, aA, aB, aC, aD, aE, aF, O, aG, aH, aI, aJ int32
	var aK, aL, aM, t, aN, aO, aP, e, u, aQ, aR, v, aS, aT, w, aU int32
	var aV, x, aW, aX, aY, y, bM, bN, bO, z, aZ, a0, A, a1, a2, B int32
	var a3, a4, C, a5, a6, a7, n int32
	var a8, bP, bQ int64
	_, _ = br, bO
	a9 = m.G0
	b = a9 - 112
	m.G0 = b
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	D = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bP = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto g
	}
	if E == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 93743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30796
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, q+124823, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a7 = m.G1
	Fn2382(m, a7+93718, 918, a7+2328)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 93743
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30796
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, y+124823, b+32)
	a = m.M
	goto g
e:
	bs = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[27])))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ad == 0 {
		goto B
	}
	bv = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	c = bv
C:
	if c == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bx = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[40])))
	if g == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = af + 1
G:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[47])))
	j = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483646), g)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if j == 0 {
		goto b
	}
	am = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[24])))
	K = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[42])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bA, K, bB)
	a = m.M
	if k == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		d = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
	d = k
v:
	bF = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[29])))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ar == 0 {
		goto I
	}
	bH = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	h = bH
J:
	if h == 0 {
		goto K
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G43
	if bJ == bK {
		goto L
	}
	l = d
	i = 0
	aw = b + 64 | 4
	ax = -2147483645
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	ay = Fn2378(m, l, aw, ax)
	a = m.M
	if i == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if ay == 0 {
		goto a
	}
	t = ay
N:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		e = t
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		e = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = t
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		n = e
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		n = e
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = e
	goto d
o:
	if l2 != 2 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	bj = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Z {
		goto Q
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = Z + 1
Q:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = m.G30
	aa = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < aa {
		goto R
	}
	bn = m.G30
	*(*int32)(unsafe.Add(a, uint32(bn))) = aa + 1
R:
	ab = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	bo = m.G5
	r = bo
	s = ab
	goto e
p:
	bb = m.G1
	bc = Fn2878(m, l3, l1+l2<<2, b+64, b+96, l2, E, bb+93743)
	a = m.M
	if bc < 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R != 0 {
		o = R
		goto S
	}
	bd = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < S {
		goto T
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = S + 1
T:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	o = T
S:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		p = U
		goto U
	}
	bf = m.G30
	V = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < V {
		goto V
	}
	bg = m.G30
	*(*int32)(unsafe.Add(a, uint32(bg))) = V + 1
V:
	W = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	p = W
U:
	if 1 < uint32(l2) {
		r = o
		s = p
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bh == 0 {
		aY = l2
		goto r
	}
	H = l2 + 1
	if H == 2 {
		r = o
		s = p
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b+96+H<<2)))
	if bi == 0 {
		aY = H
		goto r
	}
	r = o
	s = p
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto p
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
B:
	bw = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	c = bw
	goto C
D:
	aP = m.G1
	Fn2382(m, aP+93718, 925, aP+2328)
	a = m.M
	e = 0
	goto f
a:
	aM = m.G1
	Fn2382(m, aM+93718, 930, aM+2328)
	a = m.M
	t = 0
	goto N
K:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	aJ = m.G1
	Fn2382(m, aJ+93718, 925, aJ+2328)
	a = m.M
	e = 0
	goto f
F:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto b
	}
	O = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		aH = O
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG
Y:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
H:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto Z
	}
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, ao, bD)
	a = m.M
	if bE == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ap = Fn2385(m, K)
	a = m.M
	if ap == 0 {
		goto a
	}
	d = ap
	goto v
I:
	bI = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	h = bI
	goto J
L:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
aa:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
ab:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	l = L
	i = N
	aw = b + 64
	ax = 4
	goto M
}
func Fn3073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, bx, b, r, by, bz, ad, bA, bB, bC, ae, bD, O, bE, s, af int32
	var ag, bF, bG, bH, ah, ai, d, aj, bI, P, bJ, t, ak, al, bK, bL int32
	var bM, am, f, bN, an, bO, ao, bP, bQ, i, ap, aq, bR, bS, Q, R int32
	var ar, as, at, au, p, j, av, aw, bT, bU, k, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, S, aH, aI, aJ, aK, bV, T, bW, u, aL, aM int32
	var bX, bY, bZ, aN, g, b0, aO, b1, aP, b2, b3, e, aQ, aR, b4, aS int32
	var U, b5, aT, b6, b7, h, b8, aU, V, b9, aV, ca, cb, l, cc, cd int32
	var W, X, aW, aX, aY, aZ, q, n, a0, a1, ce, cf, cg, o, a2, v int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, J, bd, be, bf, bg, Y int32
	var Z, aa, ab, w, bh, bi, bj, bk, bl, K, bm, bn, bo, x, y, z int32
	var A, bp, bq, B, C, D, E, F, G, br, bs, H, I, L, N, bt int32
	var bu, c, ch, bv, ci, bw int32
	ac = 0
	bx = m.G0
	b = bx - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch by {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bw = ac
	}
F:
	m.G0 = b + 32
	return bw
j:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bw = ci
	goto F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto j
a:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ch == 0 {
		goto b
	}
	Fn2890(m, 0)
	a = m.M
	bv = m.G1
	Fn2382(m, bv+20084, c, bv+2328)
	a = m.M
	goto b
c:
	aj = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	P = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[32])))
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, P, bJ)
	a = m.M
	if t == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		f = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
	f = t
k:
	bN = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[48])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if ao == 0 {
		goto H
	}
	bP = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	i = bP
I:
	if i != 0 {
		goto J
	}
	x = 0
	y = 947
	z = f
	A = d
l:
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		B = x
		C = y
		D = z
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		B = x
		C = y
		D = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = x
	C = y
	D = z
d:
	if D == 0 {
		H = B
		I = C
		goto e
	}
	E = B
	F = C
	G = D
m:
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		H = E
		I = F
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		H = E
		I = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = E
	I = F
e:
	if H == 0 {
		c = I
		goto a
	}
	L = H
	N = I
K:
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		c = N
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		c = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = N
	goto a
E:
	if l2 != 0 {
		goto L
	}
	c = 948
	goto a
D:
	bz = m.G5
	if l2 == bz {
		goto M
	}
	ad = 946
	if l2 == 0 {
		c = ad
		goto a
	}
	bA = m.G1
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	m.Env.PyErr_SetString(m, bC, bA+79133)
	a = m.M
	c = ad
	goto a
M:
	ae = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[24])))
	O = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
	bE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bD, O, bE)
	a = m.M
	if s == 0 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		d = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
	d = s
	goto c
N:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto n
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, ag, bG)
	a = m.M
	if bH != 0 {
		goto O
	}
	c = 947
	goto a
n:
	ah = Fn2385(m, O)
	a = m.M
	if ah != 0 {
		d = ah
		goto c
	}
	c = 947
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
L:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
o:
	bo = 0
	x = bo
	y = 947
	z = bo
	A = d
	goto l
G:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Q
	}
	bK = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, al, bL)
	a = m.M
	if bM == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn2385(m, P)
	a = m.M
	if am == 0 {
		goto o
	}
	f = am
	goto k
H:
	bQ = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	i = bQ
	goto I
J:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G43
	if bR == bS {
		goto R
	}
	p = d
	j = 0
	av = b + 4
	aw = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[34])))
	if k == 0 {
		aH = i
		aI = p
		aJ = j
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
U:
	ay = m.Env.PyObject_Vectorcall(m, p, av, aw, k)
	a = m.M
	if j == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if ay != 0 {
		goto V
	}
	S = 0
	aH = S
	aI = S
	aJ = S
T:
	Y = aH
	Z = 947
	aa = 0
	ab = aI
	w = aJ
W:
	if w == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if ab == 0 {
		B = Y
		C = Z
		D = aa
		goto d
	}
	x = Y
	y = Z
	z = aa
	A = ab
	goto l
R:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
X:
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
Y:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	p = Q
	j = R
	av = b
	aw = 2
	goto S
Z:
	bj = Fn2889(m, l0, v, b+28)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if bj == 1 {
		goto aa
	}
	if bj == 0 {
		goto b
	}
	c = 948
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ay
	aK = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[25])))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bV, T, bW)
	a = m.M
	if u == 0 {
		goto ab
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		g = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aL + 1
	g = u
v:
	b0 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[26])))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aP == 0 {
		goto ac
	}
	b2 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	e = b2
ad:
	if e != 0 {
		goto ae
	}
	E = 0
	F = 948
	G = g
	goto m
ab:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto w
	}
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aM, bY)
	a = m.M
	if bZ != 0 {
		goto af
	}
	c = 948
	goto a
w:
	aN = Fn2385(m, T)
	a = m.M
	if aN != 0 {
		g = aN
		goto v
	}
	c = 948
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ac:
	b3 = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	e = b3
	goto ad
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	b4 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[27])))
	U = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aT == 0 {
		goto ag
	}
	b6 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, U, aS)
	a = m.M
	h = b6
ah:
	if h != 0 {
		goto ai
	}
	L = e
	N = 949
	goto K
ag:
	b7 = m.Env.PyObject_GetAttr(m, U, aS)
	a = m.M
	h = b7
	goto ah
ai:
	b8 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[29])))
	V = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aV == 0 {
		goto aj
	}
	ca = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, V, aU)
	a = m.M
	l = ca
ak:
	if l != 0 {
		goto al
	}
	E = e
	F = 949
	G = h
	goto m
aj:
	cb = m.Env.PyObject_GetAttr(m, V, aU)
	a = m.M
	l = cb
	goto ak
al:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G43
	if cc == cd {
		goto am
	}
	q = e
	n = 0
	a0 = b | 4
	a1 = -2147483646
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	ce = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cf = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	cg = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[36])))
	if o == 0 {
		bd = q
		be = h
		bf = n
		bg = l
		goto ao
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
ap:
	v = m.Env.PyObject_Vectorcall(m, q, a0, a1, o)
	a = m.M
	if n == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if v != 0 {
		goto Z
	}
	J = 0
	bd = J
	be = J
	bf = J
	bg = J
ao:
	Y = bd
	Z = 948
	aa = be
	ab = bf
	w = bg
	goto W
am:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	q = W
	n = X
	a0 = b
	a1 = 3
	goto an
aa:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
}
func Fn5921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, e, j, z, A, B, C, k, D, l, E, F, b, n int32
	var o, G, H, d, p, i, q, r, s, t, f, g, u, v, w, h int32
	_ = B
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if e != 0 {
		goto d
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 67342
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, j+77819, c)
	a = m.M
a:
	w = m.G1
	Fn5725(m, w+115861, 166, w+1056)
	a = m.M
	h = 0
b:
	m.G0 = c + 16
	return h
d:
	C = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if l == 0 {
		goto e
	}
	E = m.T0[l].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	b = E
f:
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
g:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = m.Env.PyObject_VectorcallMethod(m, H, c+8, int32(-2147483647), o)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto c
	}
	i = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		r = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	r = q
h:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if d == 0 {
		goto a
	}
	t = 0
	f = Fn5891(m, d, 1, t)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == t {
		goto i
	}
	if 1073741823 < g {
		h = f
		goto b
	}
	u = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = f
	goto b
e:
	F = m.Env.PyObject_GetAttr(m, e, k)
	a = m.M
	b = F
	goto f
i:
	if 1073741823 < g {
		goto a
	}
	v = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn5931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, bj, b, D, bk, bl, S, bm, bn, bo, T, bp, E, bq, u, U int32
	var V, br, bs, bt, W, X, d, Y, bu, F, bv, v, Z, aa, bw, bx int32
	var by, ab, o, bz, ac, bA, ad, bB, bC, e, G, ae, af, ag, ah, bD int32
	var H, bE, w, ai, aj, bF, bG, bH, ak, p, bI, al, bJ, am, bK, bL int32
	var j, an, ao, bM, bN, I, J, ap, aq, ar, as, q, at, k, au, bO int32
	var bP, bQ, s, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var bR, K, bS, x, aI, aJ, bT, bU, bV, aK, y, B, aL, aM, r, bW int32
	var bX, L, N, aN, aO, aP, aQ, aR, z, t, aS, aT, l, aU, aV, aW int32
	var aX, O, aY, bY, bZ, b0, A, aZ, P, a0, a1, a2, a3, a4, a5, C int32
	var a6, a7, a8, Q, n, f, g, h, i, a9, ba, bb, bc, bd, be, bf int32
	var bg, c, b1, bh, b2, bi int32
	R = 0
	bj = m.G0
	b = bj - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bk {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bi = R
	}
F:
	m.G0 = b + 32
	return bi
l:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bi = b2
	goto F
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5738(m, l0)
	a = m.M
	goto l
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b1 == 0 {
		goto c
	}
	bh = m.G1
	Fn5928(m)
	a = m.M
	Fn5725(m, bh+16698, c, bh+1056)
	a = m.M
	goto c
d:
	Y = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[51])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[53])))
	bv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bu, F, bv)
	a = m.M
	if v == 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		o = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
	o = v
m:
	bz = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[54])))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ad == 0 {
		goto H
	}
	bB = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, o, ac)
	a = m.M
	e = bB
I:
	G = 217
	if e != 0 {
		goto J
	}
	ae = 0
	n = d
	f = o
	g = G
	h = ae
	i = ae
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if f == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if h == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if i == 0 {
		c = g
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		c = g
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = g
	goto a
E:
	if l2 != 0 {
		goto K
	}
	c = 219
	goto a
D:
	bl = m.G5
	if l2 == bl {
		goto L
	}
	S = 204
	if l2 == 0 {
		c = S
		goto a
	}
	bm = m.G1
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.Env.PyErr_SetString(m, bo, bm+79133)
	a = m.M
	c = S
	goto a
L:
	T = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[51])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[52])))
	bq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bp, E, bq)
	a = m.M
	if u == 0 {
		goto M
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		d = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
	d = u
	goto d
M:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto o
	}
	br = m.G11
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, V, bs)
	a = m.M
	if bt != 0 {
		goto N
	}
	c = 216
	goto a
o:
	W = Fn5728(m, E)
	a = m.M
	if W != 0 {
		d = W
		goto d
	}
	c = 216
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
K:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
p:
	Q = 0
	n = d
	f = Q
	g = 217
	h = Q
	i = Q
	goto b
G:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto P
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aa, bx)
	a = m.M
	if by == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ab = Fn5728(m, F)
	a = m.M
	if ab == 0 {
		goto p
	}
	o = ab
	goto m
H:
	bC = m.Env.PyObject_GetAttr(m, o, ac)
	a = m.M
	e = bC
	goto I
J:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	ah = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[51])))
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[53])))
	bE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bD, H, bE)
	a = m.M
	if w == 0 {
		goto Q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		p = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ai + 1
	p = w
r:
	bI = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[55])))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if am == 0 {
		goto R
	}
	bK = m.T0[am].(func(*base.Module, int32, int32) int32)(m, p, al)
	a = m.M
	j = bK
S:
	if j != 0 {
		goto T
	}
	n = d
	f = p
	g = G
	h = e
	i = 0
	goto b
s:
	a8 = 0
	n = d
	f = a8
	g = G
	h = e
	i = a8
	goto b
Q:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto U
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, aj, bG)
	a = m.M
	if bH == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ak = Fn5728(m, H)
	a = m.M
	if ak == 0 {
		goto s
	}
	p = ak
	goto r
R:
	bL = m.Env.PyObject_GetAttr(m, p, al)
	a = m.M
	j = bL
	goto S
T:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G43
	if bM == bN {
		goto V
	}
	q = d
	at = b | 4
	k = 0
	au = -2147483645
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	bO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bP = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	bQ = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[56])))
	if s == 0 {
		goto X
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = av + 1
Y:
	aw = m.Env.PyObject_Vectorcall(m, q, at, au, s)
	a = m.M
	if k == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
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
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if aw != 0 {
		goto Z
	}
	c = 216
	goto a
V:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	q = I
	at = b
	k = J
	au = 4
	goto W
h:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bX = m.G43
	if bW == bX {
		goto ac
	}
	aR = b + 4
	z = r
	t = 0
	aS = -2147483648
ad:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	l = Fn5717(m, z, aR, aS)
	a = m.M
	if t == aT {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	O = 219
	if l == 0 {
		c = O
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + 1
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	A = m.Env.PyObject_VectorcallMethod(m, b0, b, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto j
	}
	P = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		a1 = P
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0
af:
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if A == 0 {
		c = O
		goto a
	}
	a3 = Fn5927(m, l0, A, b+28)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if a3 == 1 {
		goto ag
	}
	if a3 != 0 {
		c = O
		goto a
	}
	goto c
X:
	y = 0
	B = 216
	if k == y {
		n = q
		f = y
		g = B
		h = e
		i = j
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		n = q
		f = y
		g = B
		h = e
		i = j
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		n = q
		f = y
		g = B
		h = e
		i = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = q
	f = y
	g = B
	h = e
	i = j
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aw
	aH = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[51])))
	K = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[58])))
	bS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bR, K, bS)
	a = m.M
	if x == 0 {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		r = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	r = x
	goto h
ah:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto B
	}
	bT = m.G11
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aJ, bU)
	a = m.M
	if bV != 0 {
		goto ai
	}
	c = 219
	goto a
B:
	aK = Fn5728(m, K)
	a = m.M
	if aK != 0 {
		r = aK
		goto h
	}
	c = 219
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ac:
	L = *(*int32)(unsafe.Add(a, uint32(r)+8))
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aN + 1
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aO + 1
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	aR = b
	z = L
	t = N
	aS = 1
	goto ad
ag:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
}
func Fn5953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, bj, b, D, bk, bl, S, bm, bn, bo, T, bp, E, bq, u, U int32
	var V, br, bs, bt, W, X, d, Y, bu, F, bv, v, Z, aa, bw, bx int32
	var by, ab, o, bz, ac, bA, ad, bB, bC, e, G, ae, af, ag, ah, bD int32
	var H, bE, w, ai, aj, bF, bG, bH, ak, p, bI, al, bJ, am, bK, bL int32
	var j, an, ao, bM, bN, I, J, ap, aq, ar, as, q, at, k, au, bO int32
	var bP, bQ, s, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var bR, K, bS, x, aI, aJ, bT, bU, bV, aK, y, B, aL, aM, r, bW int32
	var bX, L, N, aN, aO, aP, aQ, aR, z, t, aS, aT, l, aU, aV, aW int32
	var aX, O, aY, bY, bZ, b0, A, aZ, P, a0, a1, a2, a3, a4, a5, C int32
	var a6, a7, a8, Q, n, f, g, h, i, a9, ba, bb, bc, bd, be, bf int32
	var bg, c, b1, bh, b2, bi int32
	R = 0
	bj = m.G0
	b = bj - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bk {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bi = R
	}
F:
	m.G0 = b + 32
	return bi
l:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bi = b2
	goto F
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5738(m, l0)
	a = m.M
	goto l
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b1 == 0 {
		goto c
	}
	bh = m.G1
	Fn5928(m)
	a = m.M
	Fn5725(m, bh+16698, c, bh+1056)
	a = m.M
	goto c
d:
	Y = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[51])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[53])))
	bv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bu, F, bv)
	a = m.M
	if v == 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		o = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
	o = v
m:
	bz = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[59])))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ad == 0 {
		goto H
	}
	bB = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, o, ac)
	a = m.M
	e = bB
I:
	G = 399
	if e != 0 {
		goto J
	}
	ae = 0
	n = d
	f = o
	g = G
	h = ae
	i = ae
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if f == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if h == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if i == 0 {
		c = g
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		c = g
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = g
	goto a
E:
	if l2 != 0 {
		goto K
	}
	c = 401
	goto a
D:
	bl = m.G5
	if l2 == bl {
		goto L
	}
	S = 382
	if l2 == 0 {
		c = S
		goto a
	}
	bm = m.G1
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.Env.PyErr_SetString(m, bo, bm+79133)
	a = m.M
	c = S
	goto a
L:
	T = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[51])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[52])))
	bq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bp, E, bq)
	a = m.M
	if u == 0 {
		goto M
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		d = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
	d = u
	goto d
M:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto o
	}
	br = m.G11
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, V, bs)
	a = m.M
	if bt != 0 {
		goto N
	}
	c = 398
	goto a
o:
	W = Fn5728(m, E)
	a = m.M
	if W != 0 {
		d = W
		goto d
	}
	c = 398
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
K:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
p:
	Q = 0
	n = d
	f = Q
	g = 399
	h = Q
	i = Q
	goto b
G:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto P
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aa, bx)
	a = m.M
	if by == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ab = Fn5728(m, F)
	a = m.M
	if ab == 0 {
		goto p
	}
	o = ab
	goto m
H:
	bC = m.Env.PyObject_GetAttr(m, o, ac)
	a = m.M
	e = bC
	goto I
J:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	ah = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[51])))
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[53])))
	bE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bD, H, bE)
	a = m.M
	if w == 0 {
		goto Q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		p = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ai + 1
	p = w
r:
	bI = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[55])))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if am == 0 {
		goto R
	}
	bK = m.T0[am].(func(*base.Module, int32, int32) int32)(m, p, al)
	a = m.M
	j = bK
S:
	if j != 0 {
		goto T
	}
	n = d
	f = p
	g = G
	h = e
	i = 0
	goto b
s:
	a8 = 0
	n = d
	f = a8
	g = G
	h = e
	i = a8
	goto b
Q:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto U
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, aj, bG)
	a = m.M
	if bH == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ak = Fn5728(m, H)
	a = m.M
	if ak == 0 {
		goto s
	}
	p = ak
	goto r
R:
	bL = m.Env.PyObject_GetAttr(m, p, al)
	a = m.M
	j = bL
	goto S
T:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G43
	if bM == bN {
		goto V
	}
	q = d
	at = b | 4
	k = 0
	au = -2147483645
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	bO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bP = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	bQ = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[56])))
	if s == 0 {
		goto X
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = av + 1
Y:
	aw = m.Env.PyObject_Vectorcall(m, q, at, au, s)
	a = m.M
	if k == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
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
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if aw != 0 {
		goto Z
	}
	c = 398
	goto a
V:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	q = I
	at = b
	k = J
	au = 4
	goto W
h:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bX = m.G43
	if bW == bX {
		goto ac
	}
	aR = b + 4
	z = r
	t = 0
	aS = -2147483648
ad:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	l = Fn5717(m, z, aR, aS)
	a = m.M
	if t == aT {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	O = 401
	if l == 0 {
		c = O
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + 1
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	A = m.Env.PyObject_VectorcallMethod(m, b0, b, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto j
	}
	P = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		a1 = P
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0
af:
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if A == 0 {
		c = O
		goto a
	}
	a3 = Fn5927(m, l0, A, b+28)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if a3 == 1 {
		goto ag
	}
	if a3 != 0 {
		c = O
		goto a
	}
	goto c
X:
	y = 0
	B = 398
	if k == y {
		n = q
		f = y
		g = B
		h = e
		i = j
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		n = q
		f = y
		g = B
		h = e
		i = j
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		n = q
		f = y
		g = B
		h = e
		i = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = q
	f = y
	g = B
	h = e
	i = j
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aw
	aH = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[51])))
	K = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[58])))
	bS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bR, K, bS)
	a = m.M
	if x == 0 {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		r = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	r = x
	goto h
ah:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto B
	}
	bT = m.G11
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aJ, bU)
	a = m.M
	if bV != 0 {
		goto ai
	}
	c = 401
	goto a
B:
	aK = Fn5728(m, K)
	a = m.M
	if aK != 0 {
		r = aK
		goto h
	}
	c = 401
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ac:
	L = *(*int32)(unsafe.Add(a, uint32(r)+8))
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aN + 1
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aO + 1
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	aR = b
	z = L
	t = N
	aS = 1
	goto ad
ag:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bi, b, S, T, g, U, bj, F, G, V, W, X, bk, bl, Y int32
	var bm, Z, bn, aa, w, ab, H, I, ac, bo, ad, ae, J, l, n, bp int32
	var bq, br, bs, af, K, ag, bt, ah, bu, ai, e, bv, aj, bw, bx, by int32
	var o, ak, al, bz, L, bA, q, am, x, bB, bC, bD, an, bE, bF, bG int32
	var ao, f, bH, bI, N, O, ap, aq, ar, as, at, r, au, p, d, av int32
	var aw, ax, ay, az, aA, bJ, aB, bK, aC, bL, bM, c, aD, aE, bN, bO int32
	var aF, bP, aG, bQ, bR, P, aH, aI, aJ, h, bS, i, aK, bT, bU, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, s, t, aU, Q, aV, aW, aX, aY int32
	var aZ, j, k, a0, y, z, a1, a2, a3, a4, A, a5, a6, B, a7, a8 int32
	var a9, ba, u, C, bV, bW, bX, D, bb, bc, E, bd, be, bf, bg, bh int32
	var v int32
	var bY int64
	_, _ = bD, bX
	R = 0
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = 1
	if S < l2 {
		goto A
	}
	T = S
B:
	g = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if g == 0 {
		v = R
		goto b
	}
	U = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bY = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	if l3 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto o
	}
	if F == 0 {
		goto n
	}
	if l2 == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
C:
	W = 1
	if l2 < W {
		goto E
	}
	X = W
F:
	bk = m.G1
	bl = Fn6710(m, l3, l1+l2<<2, b+64, b+56, X, F, bk+49574)
	a = m.M
	if bl < 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y != 0 {
		w = Y
		goto G
	}
	bm = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Z {
		goto H
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = Z + 1
H:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	w = aa
G:
	if 0 < l2 {
		e = w
		goto c
	}
	ab = (1 - l2) & 3
	if ab == 0 {
		J = l2
		goto I
	}
	H = l2
	I = b + 56 + l2<<2
	ac = ab
J:
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if bo == 0 {
		u = H
		goto d
	}
	ad = H + 1
	ae = ac + -1
	if ae != 0 {
		H = ad
		I = I + 4
		ac = ae
		goto J
	}
	J = ad
I:
	if uint32(l2+2) < 3 {
		e = w
		goto c
	}
	l = J
	n = b + 56 + J<<2
K:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if bp == 0 {
		u = l
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bq != 0 {
		goto L
	}
	u = l + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 49574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 125401
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, C+124823, b+32)
	a = m.M
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bh = m.G1
	Fn6553(m, bh+49556, 68, bh+2799)
	a = m.M
	v = R
b:
	m.G0 = b + 80
	return v
A:
	T = l2
	goto B
M:
	u = l + 2
	goto d
N:
	u = l + 3
	goto d
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= a9 {
		v = z
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		v = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = z
	goto b
a:
	a0 = m.G1
	Fn6553(m, a0+49556, k, a0+2799)
	a = m.M
	y = j
	z = 0
	goto q
i:
	j = e
	k = 90
	goto a
j:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = m.G43
	if bH == bI {
		goto O
	}
	at = b + 68
	r = f
	au = -2147483647
	p = 0
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	d = Fn6546(m, r, at, au)
	a = m.M
	if p == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if d == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bJ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[63])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aC == 0 {
		goto Q
	}
	bL = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	c = bL
R:
	aD = 91
	if c == 0 {
		j = d
		k = aD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
S:
	bN = m.G5
	if e == bN {
		goto T
	}
	bO = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[64])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aG == 0 {
		goto U
	}
	bQ = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	P = bQ
V:
	if P != 0 {
		h = P
		goto l
	}
	s = 0
	t = 92
W:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto m
	}
	Q = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		aW = Q
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV
X:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if s == 0 {
		j = d
		k = t
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		j = d
		k = t
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		j = d
		k = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	k = t
	goto a
Y:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto Z
	}
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, an, bF)
	a = m.M
	if bG == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ao = Fn6556(m, L)
	a = m.M
	if ao == 0 {
		goto i
	}
	f = ao
	goto j
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 49574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125401
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+124823, b)
	a = m.M
	goto e
c:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
ab:
	bw = m.G5
	bx = m.G31
	by = m.G30
	if e == bw {
		goto ac
	}
	o = bx
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
ae:
	al = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[65])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[66])))
	bA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bz, L, bA)
	a = m.M
	if q == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		f = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	f = q
	goto j
n:
	if l2 < 1 {
		goto aa
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bt = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ah {
		goto ag
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ah + 1
ag:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	e = ai
	goto c
E:
	X = l2
	goto F
L:
	br = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if br == 0 {
		goto M
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bs == 0 {
		goto N
	}
	af = l + 4
	if af != 1 {
		l = af
		n = n + 16
		goto K
	}
	e = w
	goto c
ac:
	o = by
	goto ad
O:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	at = b + 64
	r = N
	au = 2
	p = O
	goto P
Q:
	bM = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	c = bM
	goto R
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bS = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[67])))
	if i == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + 1
ak:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[68])))
	aL = m.Env.PyObject_VectorcallMethod(m, bU, b+64, int32(-2147483645), i)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if aL == 0 {
		j = d
		k = aD
		goto a
	}
	y = d
	z = aL
	goto q
T:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		h = aH
		goto l
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	h = aJ
	goto l
U:
	bR = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	P = bR
	goto V
aj:
	s = h
	t = 91
	goto W
}
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bi, b, S, T, g, U, bj, F, G, V, W, X, bk, bl, Y int32
	var bm, Z, bn, aa, w, ab, H, I, ac, bo, ad, ae, J, l, n, bp int32
	var bq, br, bs, af, K, ag, bt, ah, bu, ai, e, bv, aj, bw, bx, by int32
	var o, ak, al, bz, L, bA, q, am, x, bB, bC, bD, an, bE, bF, bG int32
	var ao, f, bH, bI, N, O, ap, aq, ar, as, at, r, au, p, d, av int32
	var aw, ax, ay, az, aA, bJ, aB, bK, aC, bL, bM, c, aD, aE, bN, bO int32
	var aF, bP, aG, bQ, bR, P, aH, aI, aJ, h, bS, i, aK, bT, bU, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, s, t, aU, Q, aV, aW, aX, aY int32
	var aZ, j, k, a0, y, z, a1, a2, a3, a4, A, a5, a6, B, a7, a8 int32
	var a9, ba, u, C, bV, bW, bX, D, bb, bc, E, bd, be, bf, bg, bh int32
	var v int32
	var bY int64
	_, _ = bD, bX
	R = 0
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = 1
	if S < l2 {
		goto A
	}
	T = S
B:
	g = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if g == 0 {
		v = R
		goto b
	}
	U = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bY = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	if l3 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto o
	}
	if F == 0 {
		goto n
	}
	if l2 == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
C:
	W = 1
	if l2 < W {
		goto E
	}
	X = W
F:
	bk = m.G1
	bl = Fn6710(m, l3, l1+l2<<2, b+64, b+56, X, F, bk+93268)
	a = m.M
	if bl < 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y != 0 {
		w = Y
		goto G
	}
	bm = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Z {
		goto H
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = Z + 1
H:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	w = aa
G:
	if 0 < l2 {
		e = w
		goto c
	}
	ab = (1 - l2) & 3
	if ab == 0 {
		J = l2
		goto I
	}
	H = l2
	I = b + 56 + l2<<2
	ac = ab
J:
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if bo == 0 {
		u = H
		goto d
	}
	ad = H + 1
	ae = ac + -1
	if ae != 0 {
		H = ad
		I = I + 4
		ac = ae
		goto J
	}
	J = ad
I:
	if uint32(l2+2) < 3 {
		e = w
		goto c
	}
	l = J
	n = b + 56 + J<<2
K:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if bp == 0 {
		u = l
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bq != 0 {
		goto L
	}
	u = l + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 93268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 125401
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, C+124823, b+32)
	a = m.M
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bh = m.G1
	Fn6553(m, bh+93250, 96, bh+2799)
	a = m.M
	v = R
b:
	m.G0 = b + 80
	return v
A:
	T = l2
	goto B
M:
	u = l + 2
	goto d
N:
	u = l + 3
	goto d
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= a9 {
		v = z
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		v = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = z
	goto b
a:
	a0 = m.G1
	Fn6553(m, a0+93250, k, a0+2799)
	a = m.M
	y = j
	z = 0
	goto q
i:
	j = e
	k = 118
	goto a
j:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = m.G43
	if bH == bI {
		goto O
	}
	at = b + 68
	r = f
	au = -2147483647
	p = 0
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	d = Fn6546(m, r, at, au)
	a = m.M
	if p == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if d == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bJ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[63])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aC == 0 {
		goto Q
	}
	bL = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	c = bL
R:
	aD = 119
	if c == 0 {
		j = d
		k = aD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
S:
	bN = m.G5
	if e == bN {
		goto T
	}
	bO = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[64])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aG == 0 {
		goto U
	}
	bQ = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	P = bQ
V:
	if P != 0 {
		h = P
		goto l
	}
	s = 0
	t = 120
W:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto m
	}
	Q = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		aW = Q
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV
X:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if s == 0 {
		j = d
		k = t
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		j = d
		k = t
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		j = d
		k = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	k = t
	goto a
Y:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto Z
	}
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, an, bF)
	a = m.M
	if bG == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ao = Fn6556(m, L)
	a = m.M
	if ao == 0 {
		goto i
	}
	f = ao
	goto j
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 93268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125401
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+124823, b)
	a = m.M
	goto e
c:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
ab:
	bw = m.G5
	bx = m.G31
	by = m.G30
	if e == bw {
		goto ac
	}
	o = bx
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
ae:
	al = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[65])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[66])))
	bA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bz, L, bA)
	a = m.M
	if q == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		f = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	f = q
	goto j
n:
	if l2 < 1 {
		goto aa
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bt = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ah {
		goto ag
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ah + 1
ag:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	e = ai
	goto c
E:
	X = l2
	goto F
L:
	br = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if br == 0 {
		goto M
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bs == 0 {
		goto N
	}
	af = l + 4
	if af != 1 {
		l = af
		n = n + 16
		goto K
	}
	e = w
	goto c
ac:
	o = by
	goto ad
O:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	at = b + 64
	r = N
	au = 2
	p = O
	goto P
Q:
	bM = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	c = bM
	goto R
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bS = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[67])))
	if i == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + 1
ak:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[69])))
	aL = m.Env.PyObject_VectorcallMethod(m, bU, b+64, int32(-2147483645), i)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if aL == 0 {
		j = d
		k = aD
		goto a
	}
	y = d
	z = aL
	goto q
T:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		h = aH
		goto l
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	h = aJ
	goto l
U:
	bR = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	P = bR
	goto V
aj:
	s = h
	t = 119
	goto W
}
func Fn7582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, Q, a9, x, R, E, S, F, T, ba, bb, G, U, H, V int32
	var y, bc, bd, be, bf, bg, W, I, J, X, bh, Y, Z, K, g, h int32
	var bi, bj, bk, bl, aa, bm, ab, bn, i, bo, ac, bp, bq, c, ad, br int32
	var L, bs, p, ae, af, bt, bu, bv, ag, d, ah, ai, bw, N, bx, q int32
	var aj, ak, by, bz, bA, al, e, bB, am, bC, an, bD, bE, j, ao, ap int32
	var bF, bG, r, aq, ar, as, at, au, bH, bI, O, P, av, aw, ax, ay int32
	var az, k, s, aA, l, aB, aC, aD, aE, aF, aG, bJ, aH, aI, aJ, t int32
	var u, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, n, o, aV, aW int32
	var aX, aY, f, z, aZ, a0, A, a1, a2, v, B, bK, bL, bM, C, a3 int32
	var a4, D, a5, a6, a7, w int32
	var bN int64
	_, _ = be, bM
	a8 = m.G0
	b = a8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bN = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	if l3 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto n
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 15120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, y+124823, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	a7 = m.G1
	Fn7445(m, a7+15098, 189, a7+2426)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 15120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30796
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, B+124823, b+32)
	a = m.M
	goto b
G:
	v = g + 2
	goto a
H:
	v = g + 3
	goto a
e:
	bm = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[72])))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ac == 0 {
		goto I
	}
	bp = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, i, ab)
	a = m.M
	c = bp
J:
	if c == 0 {
		goto K
	}
	ad = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[73])))
	L = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[74])))
	bs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, br, L, bs)
	a = m.M
	if p == 0 {
		goto L
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		d = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	d = p
o:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
M:
	ai = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[73])))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[75])))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bw, N, bx)
	a = m.M
	if q == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		e = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
	e = q
p:
	bB = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[76])))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if an == 0 {
		goto O
	}
	bD = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	j = bD
P:
	if j == 0 {
		aJ = e
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483645), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if r != 0 {
		goto Q
	}
	au = 0
	t = au
	u = au
R:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if u == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	if t == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aQ = m.G1
	Fn7445(m, aQ+15098, 198, aQ+2426)
	a = m.M
	aR = 0
	n = aR
	o = aR
v:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if n == 0 {
		f = o
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		f = o
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		f = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = o
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		w = f
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		w = f
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		w = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	w = f
	goto d
x:
	W = (2 - l2) & 3
	if W == 0 {
		K = l2
		goto S
	}
	I = l2
	J = b + 56 + l2<<2
	X = W
T:
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if bh == 0 {
		v = I
		goto a
	}
	Y = I + 1
	Z = X + -1
	if Z != 0 {
		I = Y
		J = J + 4
		X = Z
		goto T
	}
	K = Y
S:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = K
	h = b + 56 + K<<2
U:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if bi == 0 {
		v = g
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bj != 0 {
		goto V
	}
	v = g + 1
	goto a
D:
	bf = m.G1
	bg = Fn7566(m, l3, R, b+64, b+56, l2, x, bf+15120)
	a = m.M
	if bg < 0 {
		goto b
	}
	goto x
m:
	if l2 != 2 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto e
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	ba = m.G1
	bb = Fn7566(m, l3, R, b+64, b+56, l2, x, ba+15120)
	a = m.M
	if bb < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto x
E:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto n
V:
	bk = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bk == 0 {
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bl == 0 {
		goto H
	}
	aa = g + 4
	if aa != 2 {
		g = aa
		h = h + 16
		goto U
	}
	goto e
I:
	bq = m.Env.PyObject_GetAttr(m, i, ab)
	a = m.M
	c = bq
	goto J
y:
	aU = m.G1
	Fn7445(m, aU+15098, aT, aU+2426)
	a = m.M
	n = aS
	o = 0
	goto v
k:
	aS = 0
	aT = 198
	goto y
q:
	t = aJ
	u = c
	goto R
z:
	aJ = 0
	goto q
K:
	aI = m.G1
	Fn7445(m, aI+15098, 197, aI+2426)
	a = m.M
	f = 0
	goto f
L:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto aa
	}
	bt = m.G11
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, af, bu)
	a = m.M
	if bv == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ag = Fn7448(m, L)
	a = m.M
	if ag == 0 {
		goto k
	}
	d = ag
	goto o
N:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto ab
	}
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ak, bz)
	a = m.M
	if bA == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	al = Fn7448(m, N)
	a = m.M
	if al == 0 {
		goto z
	}
	e = al
	goto p
O:
	bE = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	j = bE
	goto P
Q:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = m.G43
	if bH == bI {
		goto ac
	}
	az = b + 68
	k = 0
	s = d
	aA = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	l = Fn7436(m, s, az, aA)
	a = m.M
	if k == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if l == 0 {
		goto k
	}
	bJ = m.Env.PyObject_SetItem(m, c, i, bn)
	a = m.M
	if 0 <= bJ {
		goto ae
	}
	aS = l
	aT = 199
	goto y
ac:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = av + 1
af:
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aw + 1
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto C
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	az = b + 64
	k = P
	s = O
	aA = 3
	goto ad
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aH + 1
ah:
	n = l
	o = l
	goto v
}
func Fn9059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b2, f, b3, au, L, b4, av, b5, b6, o, b7, aw, b8, ax, b9, ca int32
	var B, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, cb, aJ, cc, aK int32
	var cd, ce, g, aL, cf, cg, aM, aN, aO, N, O, ch, aP, ci, ad, P int32
	var Q, R, aQ, b, S, J, ae, p, i, h, q, cj, ck, aR, cl, af int32
	var aS, ag, aT, aU, ah, ai, aV, aW, cm, cn, co, aX, aY, aZ, a0, a1 int32
	var a2, a3, d, aj, a4, a5, cp, j, a6, cq, a7, a8, c, a9, ba, bb int32
	var bc, cr, k, bd, cs, be, bf, e, bg, bh, bi, bj, ct, K, cu, bk int32
	var cv, bl, cw, bm, cx, cy, bn, bo, l, bp, cz, cA, cB, cC, bq, br int32
	var bs, bt, bu, cD, bv, cE, bw, cF, bx, cG, cH, by, bz, ak, al, am int32
	var an, cI, cJ, cK, cL, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ao int32
	var r, s, n, t, u, v, w, bK, bL, T, U, V, W, X, Y, bM int32
	var bN, C, Z, aa, ab, ac, bO, bP, bQ, ap, bR, bS, bT, bU, bV, aq int32
	var ar, as, at, x, y, z, A, bW, bX, D, E, F, G, bY, bZ, b0 int32
	var b1, H, I int32
	_ = cL
	b2 = m.G0
	f = b2 - 16
	m.G0 = f
	b3 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[78])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if av == 0 {
		goto C
	}
	b5 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l1, au)
	a = m.M
	o = b5
D:
	if o != 0 {
		goto E
	}
	bQ = 478
F:
	ap = 0
	bR = bQ
	bS = ap
	bT = ap
	bU = ap
G:
	bV = m.G1
	Fn8873(m, bV+29571, bR, bV+775)
	a = m.M
	aq = 0
	ar = bS
	as = bT
	at = bU
H:
	if ar == 0 {
		D = f
		E = aq
		F = as
		G = at
		goto e
	}
	x = aq
	y = ar
	z = as
	A = at
b:
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		D = f
		E = x
		F = z
		G = A
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		D = f
		E = x
		F = z
		G = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	D = f
	E = x
	F = z
	G = A
e:
	if F == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	if G == 0 {
		H = D
		I = E
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b0 {
		H = D
		I = E
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b1
	if b1 != 0 {
		H = D
		I = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = D
	I = E
c:
	m.G0 = H + 16
	return I
C:
	b6 = m.Env.PyObject_GetAttr(m, l1, au)
	a = m.M
	o = b6
	goto D
E:
	b7 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[78])))
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if ax == 0 {
		goto I
	}
	b9 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, l2, aw)
	a = m.M
	B = b9
J:
	ay = 478
	az = 0
	if B != 0 {
		goto K
	}
	aA = 0
	bA = o
	bB = ay
	bC = az
	bD = aA
	bE = aA
L:
	bF = 0
	r = bF
	s = bF
	n = bA
	t = bB
	u = bC
	v = bD
	w = bE
a:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if r == 0 {
		C = s
		Z = t
		aa = u
		ab = v
		ac = w
		goto g
	}
	T = r
	U = s
	V = t
	W = u
	X = v
	Y = w
M:
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		C = U
		Z = V
		aa = W
		ab = X
		ac = Y
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bN
	if bN != 0 {
		C = U
		Z = V
		aa = W
		ab = X
		ac = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	C = U
	Z = V
	aa = W
	ab = X
	ac = Y
g:
	if C == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	bR = Z
	bS = aa
	bT = ab
	bU = ac
	goto G
I:
	ca = m.Env.PyObject_GetAttr(m, l2, aw)
	a = m.M
	B = ca
	goto J
n:
	ao = 0
	r = bG
	s = ao
	n = bH
	t = bI
	u = bJ
	v = ao
	w = ao
	goto a
K:
	aB = Fn9061(m, o, B)
	a = m.M
	if aB < 0 {
		bG = B
		bH = o
		bI = ay
		bJ = az
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	if aB == 0 {
		goto N
	}
	aG = m.G30
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		H = f
		I = aG
		goto c
	}
	aI = m.G30
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	H = f
	I = aI
	goto c
N:
	cb = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[78])))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aK == 0 {
		goto O
	}
	cd = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l1, aJ)
	a = m.M
	g = cd
P:
	if g != 0 {
		goto Q
	}
	bQ = 480
	goto F
O:
	ce = m.Env.PyObject_GetAttr(m, l1, aJ)
	a = m.M
	g = ce
	goto P
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = m.G20
	if aL == cf {
		goto R
	}
	cg = m.G21
	if aL != cg {
		goto S
	}
R:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if aM <= 1073741823 {
		goto T
	}
	b = g
	S = 0
	J = 0
i:
	ae = 0
	p = ae
	i = ae
	h = ae
	q = S
q:
	if J != 0 {
		goto U
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ck = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cj != ck {
		goto V
	}
	if aR <= q {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int32)(unsafe.Add(a, uint32(cl+q<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if aS < 1073741824 {
		aU = aS
		ah = af
		goto r
	}
	ai = af
s:
	d = ai
	aj = q + 1
W:
	if p == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	cp = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if j != 0 {
		goto X
	}
	ak = cp + 56602
	al = 481
	am = i
	an = h
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	cI = m.G1
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, cI+77819, f)
	a = m.M
	bA = b
	bB = al
	bC = d
	bD = am
	bE = an
	goto L
u:
	if 1073741823 < ad {
		b = P
		S = Q
		J = R
		goto i
	}
	aQ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		b = P
		S = Q
		J = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = P
	S = Q
	J = R
	goto i
S:
	N = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if N != 0 {
		goto Y
	}
	O = 0
	T = g
	U = O
	V = 480
	W = O
	X = O
	Y = O
	goto M
T:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	aO = 0
	ad = aN
	P = g
	Q = aO
	R = aO
	goto u
Y:
	ch = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ch)+112))
	if aP == 0 {
		bG = g
		bH = N
		bI = 480
		bJ = 0
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = ci
	P = N
	Q = -1
	R = aP
	goto u
v:
	ak = by
	al = bz
	am = c
	an = e
	goto t
w:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	cH = m.G30
	x = cH
	y = d
	z = c
	A = e
	goto b
Z:
	cD = m.G30
	bv = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < bv {
		goto aa
	}
	cE = m.G30
	*(*int32)(unsafe.Add(a, uint32(cE))) = bv + 1
aa:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	cF = m.G30
	if 1073741823 < bw {
		x = cF
		y = d
		z = c
		A = e
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	cG = m.G30
	if bx != 0 {
		x = cG
		y = d
		z = c
		A = e
		goto b
	}
	goto w
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
x:
	a0 = m.G31
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		a3 = a0
		goto ab
	}
	a2 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	a3 = a2
ab:
	aq = a3
	ar = p
	as = i
	at = h
	goto H
U:
	aV = m.T0[J].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aV != 0 {
		d = aV
		aj = q
		goto W
	}
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto d
	}
	cm = m.G22
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = Fn8895(m, aW, cn)
	a = m.M
	if co != 0 {
		goto ac
	}
	aX = 0
	r = aX
	s = aX
	n = b
	t = 480
	u = p
	v = i
	w = h
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
	ai = ah
	goto s
V:
	if aR <= q {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aT {
		ai = ag
		goto s
	}
	aU = aT
	ah = ag
	goto r
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a6 + 1
ad:
	cq = m.Env.PyObject_GetOptionalAttr(m, l1, d, f+8)
	a = m.M
	if cq != 0 {
		goto ae
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a7 + 1
af:
	c = j
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if i == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	cr = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if k != 0 {
		goto ah
	}
	ak = cr + 56602
	al = 482
	am = c
	an = h
	goto t
ae:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a8 != 0 {
		c = a8
		goto ag
	}
	r = j
	s = 0
	n = b
	t = 481
	u = d
	v = i
	w = h
	goto a
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bd + 1
ai:
	cs = m.Env.PyObject_GetOptionalAttr(m, l2, d, f+12)
	a = m.M
	if cs != 0 {
		goto aj
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = be + 1
ak:
	e = k
al:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto z
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if h == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ct = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if K != 0 {
		goto am
	}
	by = ct + 56602
	bz = 483
	goto v
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bf != 0 {
		e = bf
		goto al
	}
	r = 0
	s = k
	n = b
	t = 482
	u = d
	v = c
	w = h
	goto a
am:
	if c != K {
		goto an
	}
	if e == K {
		p = d
		i = c
		h = e
		q = aj
		goto q
	}
an:
	if c == K {
		goto ao
	}
	if e != K {
		goto ap
	}
ao:
	cu = m.G30
	bk = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < bk {
		goto aq
	}
	cv = m.G30
	*(*int32)(unsafe.Add(a, uint32(cv))) = bk + 1
aq:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	cw = m.G30
	if 1073741823 < bl {
		x = cw
		y = d
		z = c
		A = e
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	cx = m.G30
	if bm != 0 {
		x = cx
		y = d
		z = c
		A = e
		goto b
	}
	goto w
ap:
	cy = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bn == 0 {
		by = cy + 77307
		bz = 489
		goto v
	}
	bo = 489
	l = Fn9062(m, bn, c, e)
	a = m.M
	if l == 0 {
		bp = 0
		r = bp
		s = bp
		n = b
		t = bo
		u = d
		v = c
		w = e
		goto a
	}
	cz = m.G31
	if l == cz {
		goto A
	}
	cA = m.G30
	if l == cA {
		goto A
	}
	cB = m.G5
	if l != cB {
		goto ar
	}
A:
	cC = m.G31
	bs = base.B2i32(l == cC)
as:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto B
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if bs != 0 {
		p = d
		i = c
		h = e
		q = aj
		goto q
	}
	goto Z
ar:
	bq = 0
	br = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bq <= br {
		bs = br
		goto as
	}
	r = l
	s = bq
	n = b
	t = bo
	u = d
	v = c
	w = e
	goto a
}
func Fn9993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bj, b, X, Y, f, Z, bk, J, K, aa, L, ab, ac, ad, bl int32
	var ae, bm, af, N, O, ag, bn, ah, ai, P, q, r, bo, bp, bq, br int32
	var aj, Q, ak, R, al, z, bs, bt, bu, bv, am, s, g, bw, an, bx int32
	var by, t, ao, ap, aq, bz, bA, A, bB, ar, bC, bD, c, B, e, as int32
	var at, bE, bF, au, C, av, bG, aw, bH, bI, bJ, ax, D, ay, az, aA int32
	var aB, aC, aD, bK, aE, bL, bM, i, o, bN, aF, bO, aG, bP, bQ, d int32
	var aH, aI, p, aJ, h, aK, aL, bR, aM, bS, bT, S, aN, bU, bV, bW int32
	var bX, T, aO, E, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, U, V, a3, j, k, l, n, a4, a5, v, w, a6, a7, u int32
	var F, a8, a9, ba, bb, x, G, bY, bZ, b0, H, bc, bd, I, be, bf int32
	var bg, bh, bi, y int32
	var b1 int64
	_, _ = bu, b0
	W = 0
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = 2
	if X < l2 {
		goto A
	}
	Y = X
B:
	f = m.Env.PyTuple_FromArray(m, l1+8, Y+-2)
	a = m.M
	if f == 0 {
		y = W
		goto b
	}
	Z = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	b1 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	if l3 == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto l
	}
	if J == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
C:
	ac = 2
	if l2 < ac {
		goto G
	}
	ad = ac
H:
	bl = m.G1
	ae = 0
	bm = Fn9933(m, l3, l1+l2<<2, b+56, 0, b+72, ad, J, bl+56015, ae)
	a = m.M
	if bm < ae {
		goto l
	}
	if 1 < l2 {
		goto c
	}
	af = (2 - l2) & 3
	if af == 0 {
		P = l2
		goto I
	}
	N = b + 72 + l2<<2
	O = l2
	ag = af
J:
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if bn == 0 {
		x = O
		goto d
	}
	ah = O + 1
	ai = ag + -1
	if ai != 0 {
		N = N + 4
		O = ah
		ag = ai
		goto J
	}
	P = ah
I:
	if uint32(l2+1) < 3 {
		goto c
	}
	q = b + 72 + P<<2
	r = P
K:
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if bo == 0 {
		x = r
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bp != 0 {
		goto L
	}
	x = r + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 56015
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30796
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, G+124823, b+32)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	bi = m.G1
	Fn9822(m, bi+55925, 228, bi+1085)
	a = m.M
	y = W
b:
	m.G0 = b + 80
	return y
A:
	Y = l2
	goto B
M:
	x = r + 2
	goto d
N:
	x = r + 3
	goto d
c:
	bv = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[81])))
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if an == 0 {
		goto O
	}
	bx = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	t = bx
P:
	ao = 0
	if t != 0 {
		goto Q
	}
	U = 0
	V = 229
n:
	a3 = 0
	j = a3
	k = U
	l = a3
	n = V
a:
	Fn9800(m, j)
	a = m.M
	Fn9800(m, k)
	a = m.M
	Fn9800(m, l)
	a = m.M
	a4 = m.G1
	Fn9822(m, a4+55925, n, a4+1085)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5 == 0 {
		u = ao
		goto i
	}
	v = a5
	w = ao
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		u = w
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		u = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	u = w
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= ba {
		y = u
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		y = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	y = u
	goto b
k:
	if l2 < 2 {
		goto R
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto c
G:
	ad = l2
	goto H
L:
	bq = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bq == 0 {
		goto M
	}
	br = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if br == 0 {
		goto N
	}
	aj = r + 4
	if aj != 2 {
		q = q + 16
		r = aj
		goto K
	}
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 56015
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30796
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, z+124823, b)
	a = m.M
	goto e
O:
	by = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	t = by
	goto P
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if t == bz {
		goto U
	}
	bB = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[81])))
	if A == 0 {
		goto V
	}
	bC = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, ar)
	a = m.M
	c = bC
W:
	B = 230
	if c == 0 {
		a2 = B
		goto q
	}
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		aZ = c
		a0 = B
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
X:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G20
	if bE != bF {
		goto Z
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au <= C {
		goto s
	}
	if C <= au>>1 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bG+C<<2))) = e
f:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD == 0 {
		aV = e
		goto u
	}
g:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		v = g
		w = aW
		goto o
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	v = g
	w = aY
	goto o
q:
	U = 0
	V = a2
	goto n
r:
	a1 = 0
	j = aZ
	k = a1
	l = a1
	n = a0
	goto a
u:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto g
U:
	bK = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[82])))
	if A == 0 {
		goto ab
	}
	bL = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, aE)
	a = m.M
	i = bL
ac:
	o = 232
	if i == 0 {
		a2 = o
		goto q
	}
	bN = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[83])))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aG == 0 {
		goto ad
	}
	bP = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, i, aF)
	a = m.M
	d = bP
ae:
	if d == 0 {
		U = i
		V = o
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	p = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if p == 0 {
		aZ = d
		a0 = o
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = s
	h = m.Env.PyNumber_Add(m, p, f)
	a = m.M
	if h != 0 {
		goto ag
	}
	j = d
	k = p
	l = 0
	n = o
	goto a
V:
	bD = m.Env.PyObject_GetAttr(m, g, ar)
	a = m.M
	c = bD
	goto W
Z:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ax = 0
	D = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483646), ax)
	a = m.M
	if D != 0 {
		goto ah
	}
	j = c
	k = e
	l = ax
	n = B
	goto a
s:
	aw = 0
	bH = m.Env.PyList_Append(m, c, e)
	a = m.M
	if aw <= bH {
		goto f
	}
	j = c
	k = e
	l = aw
	n = B
	goto a
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto f
ab:
	bM = m.Env.PyObject_GetAttr(m, g, aE)
	a = m.M
	i = bM
	goto ac
ad:
	bQ = m.Env.PyObject_GetAttr(m, i, aF)
	a = m.M
	d = bQ
	goto ae
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	if aM == 0 {
		goto ai
	}
	bS = m.G1
	bT = m.Env.Py_EnterRecursiveCall(m, bS+19531)
	a = m.M
	if bT == 0 {
		goto aj
	}
	j = d
	k = 0
	l = h
	n = o
	goto a
x:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto g
	}
	aV = E
	goto u
ai:
	T = 0
	aO = m.Env.PyObject_Call(m, d, h, T)
	a = m.M
	if aO == T {
		j = d
		k = T
		l = h
		n = o
		goto a
	}
	E = aO
	goto x
aj:
	S = 0
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, d, h, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aN != 0 {
		E = aN
		goto x
	}
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU != 0 {
		j = d
		k = S
		l = h
		n = o
		goto a
	}
	bV = m.G1
	bW = m.G12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+56327)
	a = m.M
	j = d
	k = S
	l = h
	n = o
	goto a
}
func Fn9999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, a3, b, a4, D, E, J, F, a5, a6, i, v, a7, a8, a9, w int32
	var K, c, ba, bb, bc, L, bd, N, be, x, bf, bg, bh, O, P, bi int32
	var e, Q, bj, bk, bl, bm, R, S, T, U, bn, bo, V, bp, W, bq int32
	var X, br, bs, n, Y, Z, bt, aa, ab, bu, ac, bv, ad, bw, bx, f int32
	var ae, y, af, by, ag, ah, r, bz, bA, ai, aj, ak, al, j, am, bB int32
	var s, bC, bD, bE, bF, bG, g, an, ao, ap, aq, bH, bI, ar, as, bJ int32
	var bK, bL, bM, at, t, z, au, av, aw, bN, G, bO, h, ax, ay, bP int32
	var bQ, bR, bS, az, aA, aB, aC, bT, aD, bU, aE, bV, bW, bX, bY, aF int32
	var aG, bZ, aH, b0, aI, b1, b2, o, b3, b4, b5, A, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, k, l, aT, aU, B, C, aV, aW, d, aX int32
	var H, aY, p, q, aZ, a0, a1, u int32
	var b6, a2 int64
	_, _, _, _ = a9, bh, bz, bO
	I = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	a4 = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	if l3 == I {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 61656
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125401
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+124823, b)
	a = m.M
b:
	a1 = m.G1
	Fn9822(m, a1+61608, 278, a1+1085)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		u = p
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		u = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	u = p
	goto d
a:
	aX = m.G1
	Fn9822(m, aX+61608, d, aX+1085)
	a = m.M
	H = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aY == H {
		u = H
		goto d
	}
	p = H
	q = aY
	goto e
k:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		d = C
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		d = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = C
	goto a
l:
	B = g
	C = 283
	goto k
c:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		d = l
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		d = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = l
	goto a
m:
	bp = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[87])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if X == 0 {
		goto C
	}
	br = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	n = br
D:
	if n != 0 {
		goto E
	}
	d = 280
	goto a
n:
	Q = 279
	if e == 0 {
		d = Q
		goto a
	}
	bj = m.G31
	if e == bj {
		goto o
	}
	bk = m.G30
	if e == bk {
		goto o
	}
	bl = m.G5
	if e != bl {
		goto F
	}
o:
	bm = m.G31
	S = base.B2i32(e == bm)
G:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto p
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if S == 0 {
		goto m
	}
	bn = m.G23
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	V = 0
	Fn9856(m, bo, V, V)
	a = m.M
	d = Q
	goto a
H:
	bi = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	e = bi
	goto n
I:
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[86])))
	if bb == 0 {
		goto m
	}
	bc = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[96])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if N == 0 {
		goto H
	}
	be = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	e = be
	goto n
i:
	if l2 != 1 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	c = w
	goto g
j:
	F = 0
	a5 = m.G1
	a6 = Fn9933(m, l3, l1+l2<<2, b+64, F, b+60, l2, D, a5+61656, F)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 < F {
		goto I
	}
	if l2 != 0 {
		c = i
		goto g
	}
	if i != 0 {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 61656
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125401
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+124823, b+32)
	a = m.M
	goto b
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto j
F:
	R = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= R {
		S = R
		goto G
	}
	k = e
	l = 279
	goto c
C:
	bs = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	n = bs
	goto D
E:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bt = m.G5
	if n != bt {
		goto L
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab < 1073741824 {
		aR = ab
		goto r
	}
	p = aa
	q = c
	goto e
r:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	p = aS
	q = c
	goto e
L:
	bu = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[88])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ad == 0 {
		goto M
	}
	bw = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	f = bw
N:
	if f != 0 {
		goto O
	}
	d = 284
	goto a
M:
	bx = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	f = bx
	goto N
O:
	ae = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[89])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[90])))
	if af < 1 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if by != 16 {
		goto s
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[90]))) = ah
	r = *(*int32)(unsafe.Add(a, uint32(ag+987844+ah<<2)+1320))
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(r))) = a2
	bz = m.Env.PyObject_Init(m, r, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	j = r
P:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
Q:
	bB = m.G2
	s = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94])))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95])))
	g = Fn9985(m, bC, bB+6135, bD, j, bE, bF, bG)
	a = m.M
	if g == 0 {
		t = j
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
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
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+60)))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(bI)
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	if bH == ar {
		goto R
	}
	as = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[97])))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = m.G25
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bK == bJ {
		goto S
	}
	at = 62585
T:
	m.Env.PyErr_SetString(m, bM, as+at)
	a = m.M
	goto l
R:
	bN = m.G5
	G = 0
	bO = Fn9842(m, g, bN, b+64, G)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(G)
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h == G {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bP = m.G31
	if h == bP {
		goto w
	}
	bQ = m.G30
	if h == bQ {
		goto w
	}
	bR = m.G5
	if h != bR {
		goto U
	}
w:
	bS = m.G31
	aA = base.B2i32(h == bS)
V:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if aA == 0 {
		goto f
	}
	bT = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[96])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if aE == 0 {
		goto W
	}
	bV = m.G31
	bW = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, bV)
	a = m.M
	aF = bW
X:
	if 0 <= aF {
		goto Y
	}
	d = 285
	goto a
h:
	z = 283
	au = m.G1
	Fn9822(m, au+33450, z, au+1085)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		k = f
		l = z
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		k = f
		l = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = f
	l = z
	goto c
s:
	bA = *(*int32)(unsafe.Add(a, uint32(y)+152))
	ai = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if ai != 0 {
		j = ai
		goto P
	}
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		t = aj
		goto h
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	t = al
	goto h
S:
	at = 62613
	goto T
U:
	az = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= az {
		aA = az
		goto V
	}
	k = h
	l = 283
	goto c
f:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741824 <= aQ {
		p = aP
		q = c
		goto e
	}
	aR = aQ
	goto r
W:
	bX = m.G31
	bY = m.Env.PyObject_SetAttr(m, c, aD, bX)
	a = m.M
	aF = bY
	goto X
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
Z:
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[98])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto aa
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	o = b1
ab:
	if o != 0 {
		goto ac
	}
	B = c
	C = 286
	goto k
aa:
	b2 = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	o = b2
	goto ab
ac:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, b5, b+64, int32(-2147483645), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if A == 0 {
		d = 286
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto f
}
func Fn11301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, bj, b, Y, Z, h, aa, I, J, ab, K, ac, L, ad, ae, af int32
	var bk, bl, ag, ah, N, O, bm, P, Q, q, r, bn, bo, bp, bq, ai int32
	var R, aj, S, ak, T, al, z, br, bs, bt, bu, am, U, V, i, bv int32
	var an, bw, bx, f, by, ao, bz, ap, bA, bB, e, aq, ar, j, as, at int32
	var au, c, av, aw, d, bC, ax, bD, ay, bE, bF, n, bG, bH, bI, az int32
	var aA, bJ, aB, W, bK, bL, aC, bM, bN, bO, bP, aD, A, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, g, k, l, aR, aS, t int32
	var u, aT, aU, o, p, aV, aW, aX, aY, aZ, X, a0, v, w, a1, a2 int32
	var s, B, a3, a4, C, a5, a6, a7, a8, x, D, bQ, bR, bS, E, a9 int32
	var ba, F, bb, bc, G, bd, be, bf, bg, bh, bi, y int32
	var bT, bU int64
	_, _ = bt, bS
	H = 0
	bj = m.G0
	b = bj - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = 3
	if Y < l2 {
		goto C
	}
	Z = Y
D:
	h = m.Env.PyTuple_FromArray(m, l1+12, Z+-3)
	a = m.M
	if h == 0 {
		y = H
		goto b
	}
	aa = m.G1
	bT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto o
	}
	if I == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
G:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
E:
	ae = 3
	if l2 < ae {
		goto K
	}
	af = ae
L:
	bk = m.G1
	bl = Fn11199(m, l3, l1+l2<<2, b+64, b+80, af, I, bk+37152)
	a = m.M
	if bl < 0 {
		goto o
	}
	if 2 < l2 {
		goto c
	}
	ag = 3
	ah = l2 & ag
	if ah == ag {
		Q = l2
		goto M
	}
	N = b + 80 + l2<<2
	O = 0
N:
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	if bm == 0 {
		goto O
	}
	P = O + 1
	if ah^P != 3 {
		N = N + 4
		O = P
		goto N
	}
	Q = l2 + P
M:
	if uint32(l2) < 3 {
		goto c
	}
	q = Q
	r = b + 80 + Q<<2
P:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if bn == 0 {
		x = q
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bo != 0 {
		goto Q
	}
	x = q + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 37152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, D+124823, b+32)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bh = m.G1
	bi = 933
	Fn11032(m, bh+37051, bi, bh+bi)
	a = m.M
	y = H
b:
	m.G0 = b + 96
	return y
C:
	Z = l2
	goto D
R:
	x = q + 2
	goto d
S:
	x = q + 3
	goto d
O:
	x = l2 + O
	goto d
c:
	bu = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[102])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if an == 0 {
		goto T
	}
	bw = m.T0[an].(func(*base.Module, int32, int32) int32)(m, i, am)
	a = m.M
	f = bw
U:
	if f == 0 {
		goto f
	}
	by = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[103])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ap == 0 {
		goto V
	}
	bA = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	e = bA
W:
	if e == 0 {
		aP = f
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j != 0 {
		goto X
	}
	as = 0
	t = as
	u = as
s:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		o = t
		p = u
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		o = t
		p = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = t
	p = u
i:
	if p == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aZ = m.G1
	Fn11032(m, aZ+37051, 934, aZ+933)
	a = m.M
	X = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a0 == X {
		s = X
		goto k
	}
	v = a0
	w = X
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		s = w
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		s = w
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	s = w
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= a7 {
		y = s
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		y = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = s
	goto b
n:
	if l2 < 3 {
		goto Y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	goto c
K:
	af = l2
	goto L
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bp == 0 {
		goto R
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bq == 0 {
		goto S
	}
	ai = q + 4
	if ai != 3 {
		q = ai
		r = r + 16
		goto P
	}
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 37152
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, z+124823, b)
	a = m.M
	goto e
T:
	bx = m.Env.PyObject_GetAttr(m, i, am)
	a = m.M
	f = bx
	goto U
V:
	bB = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	e = bB
	goto W
a:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if e == 0 {
		o = k
		p = l
		goto i
	}
	t = k
	u = l
	goto s
q:
	aQ = 0
	g = aP
	k = aQ
	l = aQ
	goto a
X:
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = U
	c = m.Env.PyNumber_Add(m, j, h)
	a = m.M
	if c == 0 {
		aP = j
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		t = 0
		u = c
		goto s
	}
	bC = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[104])))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ay == 0 {
		goto ae
	}
	bE = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, i, ax)
	a = m.M
	n = bE
af:
	if n != 0 {
		goto ag
	}
	g = d
	k = 0
	l = c
	goto a
ae:
	bF = m.Env.PyObject_GetAttr(m, i, ax)
	a = m.M
	n = bF
	goto af
ag:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[105])))
	bI = m.Env.PyDict_SetItem(m, d, bH, n)
	a = m.M
	if bI < 0 {
		g = d
		k = n
		l = c
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+64))
	if aB == 0 {
		goto ah
	}
	W = 0
	bK = m.G1
	bL = m.Env.Py_EnterRecursiveCall(m, bK+19531)
	a = m.M
	if bL != 0 {
		g = d
		k = W
		l = c
		goto a
	}
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, e, c, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aC != 0 {
		A = aC
		goto x
	}
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM != 0 {
		g = d
		k = W
		l = c
		goto a
	}
	bN = m.G1
	bO = m.G12
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.Env.PyErr_SetString(m, bP, bN+56327)
	a = m.M
	g = d
	k = W
	l = c
	goto a
x:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		v = i
		w = aM
		goto t
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	v = i
	w = aO
	goto t
ah:
	aD = m.Env.PyObject_Call(m, e, c, d)
	a = m.M
	if aD != 0 {
		A = aD
		goto x
	}
	g = d
	k = 0
	l = c
	goto a
}
func Fn11304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, Q, a5, t, R, E, S, F, T, a6, a7, G, U, H, V int32
	var u, a8, a9, ba, bb, bc, W, I, J, X, bd, Y, Z, K, k, l int32
	var be, bf, bg, bh, aa, ab, ac, d, bi, L, bj, o, ad, ae, bk, bl int32
	var bm, af, f, bn, ag, bo, ah, bp, bq, i, v, ai, aj, ak, al, br int32
	var w, bs, am, bt, bu, g, bv, an, bw, ao, bx, by, ap, aq, ar, bz int32
	var as, bA, bB, h, bC, at, bD, au, bE, bF, av, aw, ax, ay, j, bG int32
	var bH, bI, az, aA, aB, x, N, bJ, bK, bL, aC, aD, bM, bN, e, aE int32
	var aF, aG, aH, bO, bP, y, aI, O, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var P, aR, p, q, aS, aT, c, aU, n, z, aV, aW, A, aX, aY, r int32
	var B, bQ, bR, bS, C, aZ, a0, D, a1, a2, a3, s int32
	var bT int64
	_, _ = ba, bS
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bT = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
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
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 54267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30796
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+124823, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	a3 = m.G1
	Fn11032(m, a3+53890, 966, a3+933)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 54267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30796
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, B+124823, b+32)
	a = m.M
	goto d
A:
	r = k + 2
	goto b
B:
	r = k + 3
	goto b
g:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[108])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[109])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bi, L, bj)
	a = m.M
	if o == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		f = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	f = o
m:
	bn = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[110])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ah == 0 {
		goto D
	}
	bp = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	i = bp
E:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto F
	}
	if 1073741823 < v {
		goto n
	}
	ai = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aj = m.Env.PyObject_IsInstance(m, ac, i)
	a = m.M
	if aj != -1 {
		goto G
	}
	p = i
	q = 967
o:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		c = q
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = q
a:
	aU = m.G1
	Fn11032(m, aU+53890, c, aU+933)
	a = m.M
	n = 0
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = n
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		s = n
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		s = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = n
	goto f
q:
	W = (2 - l2) & 3
	if W == 0 {
		K = l2
		goto H
	}
	I = l2
	J = b + 56 + l2<<2
	X = W
I:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if bd == 0 {
		r = I
		goto b
	}
	Y = I + 1
	Z = X + -1
	if Z != 0 {
		I = Y
		J = J + 4
		X = Z
		goto I
	}
	K = Y
H:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = K
	l = b + 56 + K<<2
J:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if be == 0 {
		r = k
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bf != 0 {
		goto K
	}
	r = k + 1
	goto b
x:
	bb = m.G1
	bc = Fn11199(m, l3, R, b+64, b+56, l2, t, bb+54267)
	a = m.M
	if bc < 0 {
		goto d
	}
	goto q
k:
	if l2 != 2 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto g
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a6 = m.G1
	a7 = Fn11199(m, l3, R, b+64, b+56, l2, t, a6+54267)
	a = m.M
	if a7 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto l
K:
	bg = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bh == 0 {
		goto B
	}
	aa = k + 4
	if aa != 2 {
		k = aa
		l = l + 16
		goto J
	}
	goto g
C:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto r
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ae, bl)
	a = m.M
	if bm != 0 {
		goto P
	}
	c = 967
	goto a
r:
	af = Fn11053(m, L)
	a = m.M
	if af != 0 {
		f = af
		goto m
	}
	c = 967
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
D:
	bq = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	i = bq
	goto E
F:
	P = 967
	if 1073741823 < v {
		c = P
		goto a
	}
	aR = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = P
	goto a
G:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aj == 0 {
		goto Q
	}
	bs = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[111])))
	if w == 0 {
		goto R
	}
	bt = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, am)
	a = m.M
	g = bt
S:
	if g != 0 {
		goto T
	}
	c = 968
	goto a
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto U
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+55529)
	a = m.M
	c = 972
	goto a
t:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto c
Q:
	bz = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[112])))
	if w == 0 {
		goto V
	}
	bA = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	h = bA
W:
	if h != 0 {
		goto X
	}
	c = 970
	goto a
R:
	bu = m.Env.PyObject_GetAttr(m, d, am)
	a = m.M
	g = bu
	goto S
T:
	bv = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[113])))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if ao == 0 {
		goto Y
	}
	bx = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, d, an, g)
	a = m.M
	ap = bx
Z:
	if 0 <= ap {
		goto aa
	}
	p = g
	q = 968
	goto o
Y:
	by = m.Env.PyObject_SetAttr(m, d, an, g)
	a = m.M
	ap = by
	goto Z
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar == 0 {
		ay = g
		goto t
	}
	goto c
V:
	bB = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	h = bB
	goto W
X:
	bC = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[113])))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	if au == 0 {
		goto ab
	}
	bE = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, d, at, h)
	a = m.M
	av = bE
ac:
	if 0 <= av {
		goto ad
	}
	p = h
	q = 970
	goto o
ab:
	bF = m.Env.PyObject_SetAttr(m, d, at, h)
	a = m.M
	av = bF
	goto ac
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto c
	}
	ay = h
	goto t
U:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = az + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = b + 68
	aB = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[114])))
	N = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[115])))
	if N != bJ {
		goto af
	}
	aC = 24
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(x+aC)))
	if aD == 0 {
		goto u
	}
	bM = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, aA, -2147483646, 0)
	a = m.M
	e = bM
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aG = 972
	if e == 0 {
		c = aG
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	y = m.Env.PyObject_VectorcallMethod(m, bP, b+64, int32(-2147483646), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto j
	}
	O = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		aK = O
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ
aj:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if y == 0 {
		c = aG
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		n = aO
		goto p
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	n = aQ
	goto p
u:
	bN = m.Env.PyObject_VectorcallDict(m, x, aA, int32(-2147483646), int32(0))
	a = m.M
	e = bN
	goto ah
af:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(N)+85)))
	if bK&8 == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(N)+28))
	aC = bL
	goto ag
}
func Fn12882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bd, b, e, r, ae, F, af, G, ag, H, ah, I, ai, J, aj int32
	var K, ak, L, al, N, am, O, an, P, be, bf, Q, ao, R, ap, S int32
	var aq, T, ar, U, as, V, at, W, au, X, av, Y, aw, s, bg, bh int32
	var bi, Z, bj, bk, ax, aa, ay, ab, bl, az, aA, ac, c, d, bm, bn int32
	var bo, bp, aB, f, g, h, i, j, k, l, n, o, t, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, p int32
	var u, bq, br, bs, v, aU, aV, w, aW, aX, x, aY, aZ, y, a0, a1 int32
	var z, a2, a3, A, a4, a5, B, a6, a7, C, a8, a9, D, ba, bb, bc int32
	var q int32
	var E, bt, bu, bv, bw, bx int64
	_, _ = bi, bs
	ad = 0
	bd = m.G0
	b = bd - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	e = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == ad {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto v
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 53863
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, s+124823, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+132))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+136))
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if D == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	bc = m.G1
	Fn12702(m, bc+53820, 378, bc+903)
	a = m.M
	q = 0
e:
	m.G0 = b + 160
	return q
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 53863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, u+124823, b+32)
	a = m.M
	goto c
I:
	p = d + 2
	goto a
J:
	p = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	i = *(*int32)(unsafe.Add(a, uint32(b)+124))
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = Fn12883(m, f, g, h, i, j, k, l, n, o)
	a = m.M
	if f == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if k == 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if o == 0 {
		q = t
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		q = t
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		q = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = t
	goto e
E:
	ax = (1 - l2) & 3
	if ax == 0 {
		ac = l2
		goto K
	}
	aa = b + 112 + l2<<2
	ay = ax
	ab = l2
L:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bl == 0 {
		p = ab
		goto a
	}
	az = ab + 1
	aA = ay + -1
	if aA != 0 {
		aa = aa + 4
		ay = aA
		ab = az
		goto L
	}
	ac = az
K:
	if uint32(l2+-6) < 3 {
		goto b
	}
	c = b + 112 + ac<<2
	d = ac
M:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm == 0 {
		p = d
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bn != 0 {
		goto N
	}
	p = d + 1
	goto a
F:
	Z = 0
	bj = m.G1
	bk = Fn12822(m, l3, ae, b+64, Z, b+112, l2, r, bj+53863, Z)
	a = m.M
	if bk < Z {
		goto c
	}
	goto E
v:
	if l2 != 9 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	goto b
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	P = 0
	be = m.G1
	bf = Fn12822(m, l3, ae, b+64, P, b+112, l2, r, be+53863, P)
	a = m.M
	if bf < P {
		goto c
	}
	if 8 < uint32(l2) {
		goto b
	}
	goto E
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	goto w
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	goto x
z:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	goto y
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	goto z
B:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	goto A
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	goto B
D:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	goto C
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	goto D
N:
	bo = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bo == 0 {
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bp == 0 {
		goto J
	}
	aB = d + 4
	if aB != 9 {
		c = c + 16
		d = aB
		goto M
	}
	goto b
	goto b
}
func Fn12919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, a5, b, a6, C, D, N, E, a7, a8, j, r, a9, ba, bb, s int32
	var O, c, bc, P, bd, Q, be, t, bf, bg, bh, R, S, bi, e, T int32
	var U, V, bj, bk, g, W, F, X, Y, Z, bl, bm, bn, bo, aa, ab int32
	var ac, ad, ae, bp, G, bq, n, af, ag, br, bs, bt, ah, h, bu, ai int32
	var bv, aj, bw, bx, i, u, ak, by, bz, H, I, al, am, an, ao, o int32
	var k, ap, aq, bA, bB, ar, v, as, at, au, av, aw, ax, bC, ay, bD int32
	var az, bE, bF, f, bG, bH, bI, bJ, aA, aB, aC, aD, aE, aF, w, bK int32
	var bL, aG, p, bM, bN, x, aH, aI, aJ, aK, aL, aM, aN, bO, bP, y int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, z, A, aZ, a0, J int32
	var K, d, a1, l, B, a2, a3, a4, q int32
	var bQ int64
	_, _ = bb, bh
	L = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	a6 = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == L {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 4048
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125401
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, t+124823, b)
	a = m.M
b:
	a4 = m.G1
	Fn12702(m, a4+3949, 709, a4+903)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
l:
	T = 711
	if e == 0 {
		d = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
E:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto f
	}
	F = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		Y = F
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto f
	}
	Y = X
F:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if g == 0 {
		d = T
		goto a
	}
	bl = m.G31
	if g == bl {
		goto m
	}
	bm = m.G30
	if g == bm {
		goto m
	}
	bn = m.G5
	if g != bn {
		goto G
	}
m:
	bo = m.G31
	ab = base.B2i32(g == bo)
H:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ab == 0 {
		goto e
	}
	ae = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[125])))
	G = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[126])))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bp, G, bq)
	a = m.M
	if n == 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		h = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	h = n
o:
	bu = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[127])))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aj == 0 {
		goto J
	}
	bw = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, h, ai)
	a = m.M
	i = bw
K:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto L
	}
	if 1073741823 < u {
		goto p
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	by = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bz = m.G43
	if by == bz {
		goto M
	}
	o = i
	k = 0
	ap = b + 68
	aq = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	ar = 0
	v = Fn12691(m, o, ap, aq, ar)
	a = m.M
	if k == ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if v != 0 {
		goto O
	}
	d = 712
a:
	a1 = m.G1
	Fn12702(m, a1+3949, d, a1+903)
	a = m.M
	l = 0
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		q = l
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		q = l
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		q = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	q = l
	goto d
P:
	bi = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	e = bi
	goto l
Q:
	if j == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	bc = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[123])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if Q == 0 {
		goto P
	}
	be = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	e = be
	goto l
j:
	if l2 != 1 {
		goto D
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	c = s
	goto h
k:
	E = 0
	a7 = m.G1
	a8 = Fn12822(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, a7+4048, E)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a8 < E {
		goto Q
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 4048
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125401
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, r+124823, b+32)
	a = m.M
	goto b
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto k
i:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = K
	goto a
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		d = A
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		d = A
		goto a
	}
	J = z
	K = A
	goto i
G:
	aa = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aa {
		ab = aa
		goto H
	}
	z = g
	A = 711
	goto s
t:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD == 0 {
		goto T
	}
	if 1073741823 < w {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
U:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bK = m.G84
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aG = 0
	p = Fn12691(m, bL, b+68, -2147483648, aG)
	a = m.M
	if p == aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if x != 0 {
		goto W
	}
	d = 714
	goto a
L:
	if u <= 1073741823 {
		goto X
	}
	d = 712
	goto a
e:
	bC = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[130])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if az == 0 {
		goto Y
	}
	bE = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	f = bE
Z:
	if f != 0 {
		goto aa
	}
	d = 713
	goto a
I:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto x
	}
	br = m.G11
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ag, bs)
	a = m.M
	if bt != 0 {
		goto ab
	}
	d = 712
	goto a
x:
	ah = Fn12705(m, G)
	a = m.M
	if ah != 0 {
		h = ah
		goto o
	}
	d = 712
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
J:
	bx = m.Env.PyObject_GetAttr(m, h, ai)
	a = m.M
	i = bx
	goto K
M:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = al + 1
ac:
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = am + 1
ad:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	o = H
	k = I
	ap = b + 64
	aq = 3
	goto N
O:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
Y:
	bF = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	f = bF
	goto Z
aa:
	bG = m.G31
	if f == bG {
		goto z
	}
	bH = m.G30
	if f == bH {
		goto z
	}
	bI = m.G5
	if f != bI {
		goto ae
	}
z:
	bJ = m.G31
	aD = base.B2i32(f == bJ)
	goto t
ae:
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aA {
		aD = aA
		goto t
	}
	z = f
	A = 713
	goto s
X:
	aB = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	aC = 712
	if aB == 0 {
		J = h
		K = aC
		goto i
	}
	d = aC
	goto a
V:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW <= 1073741823 {
		goto af
	}
	d = 714
	goto a
c:
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		l = aT
		goto r
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	l = aV
	goto r
A:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto c
T:
	if 1073741823 < w {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
ag:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bP, b+64, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if y != 0 {
		goto ah
	}
	d = 716
	goto a
W:
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM == 0 {
		aS = x
		goto A
	}
	goto c
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto c
	}
	aS = y
	goto A
af:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	aY = 714
	if aX != 0 {
		d = aY
		goto a
	}
	J = c
	K = aY
	goto i
}
func Fn13060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, b, U, bd, y, V, H, W, I, X, be, bf, J, Y, K, Z int32
	var z, bg, bh, bi, bj, bk, aa, L, N, ab, bl, ac, ad, O, k, l int32
	var bm, bn, bo, bp, ae, n, o, af, j, d, ag, ah, bq, br, c, ai int32
	var aj, ak, al, am, an, bs, bt, bu, bv, bw, ao, P, Q, ap, aq, ar int32
	var bx, R, by, u, as, at, bz, bA, bB, au, av, aw, ax, ay, az, e int32
	var bC, aA, bD, aB, bE, bF, i, A, aC, bG, bH, S, T, aD, aE, aF int32
	var aG, aH, v, p, aI, q, aJ, aK, aL, aM, aN, aO, aP, bI, bJ, B int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, f, g, h, aY, r, s, t, aZ int32
	var a0, a1, a2, C, a3, a4, D, a5, a6, w, E, bK, bL, bM, F, a7 int32
	var a8, G, a9, ba, bb, x int32
	var bN int64
	_, _ = bi, bM
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	bN = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto p
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 84091
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, z+124823, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	bb = m.G1
	Fn12972(m, bb+84084, 424, bb+3058)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 84091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30796
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, E+124823, b+32)
	a = m.M
	goto c
F:
	w = k + 2
	goto b
G:
	w = k + 3
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af = 0
	j = af
	d = af
h:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
H:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	c = m.Env.PyObject_VectorcallMethod(m, br, b+56, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	ak = 426
	if c != 0 {
		goto I
	}
	f = j
	g = ak
	h = d
a:
	aY = m.G1
	Fn12972(m, aY+84084, g, aY+3058)
	a = m.M
	r = 0
	s = f
	t = h
r:
	if t == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		x = r
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		x = r
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		x = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	x = r
	goto e
s:
	aa = (2 - l2) & 3
	if aa == 0 {
		O = l2
		goto J
	}
	L = l2
	N = b + 72 + l2<<2
	ab = aa
K:
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if bl == 0 {
		w = L
		goto b
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		L = ac
		N = N + 4
		ab = ad
		goto K
	}
	O = ac
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = O
	l = b + 72 + O<<2
L:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if bm == 0 {
		w = k
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bn != 0 {
		goto M
	}
	w = k + 1
	goto b
C:
	bj = m.G1
	bk = Fn13018(m, l3, V, b+56, b+72, l2, y, bj+84091)
	a = m.M
	if bk < 0 {
		goto c
	}
	goto s
o:
	if l2 != 2 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto f
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	be = m.G1
	bf = Fn13018(m, l3, V, b+56, b+72, l2, y, be+84091)
	a = m.M
	if bf < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto p
M:
	bo = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bo == 0 {
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bp == 0 {
		goto G
	}
	ae = k + 4
	if ae != 2 {
		k = ae
		l = l + 16
		goto L
	}
	goto f
t:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	f = c
	g = aX
	h = d
	goto a
R:
	if A <= 1073741823 {
		goto S
	}
	f = c
	g = 427
	h = d
	goto a
I:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
T:
	if j == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bs = m.G31
	if c == bs {
		goto u
	}
	bt = m.G30
	if c == bt {
		goto u
	}
	bu = m.G5
	if c != bu {
		goto U
	}
u:
	bv = m.G31
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = bw
	ap = base.B2i32(c == bv)
V:
	if 1073741823 < Q {
		goto v
	}
	aq = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if ap == 0 {
		goto W
	}
	ar = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[134])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[135])))
	by = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bx, R, by)
	a = m.M
	if u == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		e = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
	e = u
w:
	bC = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[136])))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aB == 0 {
		goto Y
	}
	bE = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	i = bE
Z:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto R
	}
	if 1073741823 < A {
		goto x
	}
	aC = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bH = m.G43
	if bG == bH {
		goto aa
	}
	aH = -2147483647
	v = i
	p = 0
	aI = b + 60
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	q = Fn12971(m, v, aI, aH)
	a = m.M
	if p == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if q != 0 {
		goto ac
	}
	f = c
	g = 427
	h = d
	goto a
ad:
	if 1073741823 < P {
		f = c
		g = ak
		h = d
		goto a
	}
	ay = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	az = 426
	if ay == 0 {
		aW = c
		aX = az
		goto t
	}
	f = c
	g = az
	h = d
	goto a
U:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao < 0 {
		goto ad
	}
	Q = P
	ap = ao
	goto V
W:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		r = av
		s = c
		t = d
		goto r
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	r = ax
	s = c
	t = d
	goto r
X:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto z
	}
	bz = m.G11
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, at, bA)
	a = m.M
	if bB != 0 {
		goto ae
	}
	f = c
	g = 427
	h = d
	goto a
z:
	au = Fn12978(m, R)
	a = m.M
	if au != 0 {
		e = au
		goto w
	}
	f = c
	g = 427
	h = d
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Y:
	bF = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	i = bF
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aD + 1
af:
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aH = 2
	v = S
	p = T
	aI = b + 56
	goto ab
ac:
	if d == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	B = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if B == 0 {
		f = c
		g = 428
		h = q
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		j = c
		d = q
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		j = c
		d = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = c
	d = q
	goto h
S:
	aU = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	aV = 427
	if aU != 0 {
		f = c
		g = aV
		h = d
		goto a
	}
	aW = e
	aX = aV
	goto t
}
