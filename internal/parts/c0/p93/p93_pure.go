//go:build !arm64 && !amd64

package p93

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p92"
	"unsafe"
)

func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 42353
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, t+122397, b)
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
	Fn388(m, a8+42334, 1826, a8+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 42353
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30144
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, A+122397, b+32)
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
	bh = Fn524(m, l3, W, b+64, I, b+56, l2, s, bg+42353, I)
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
	bc = Fn524(m, l3, W, b+64, F, b+56, l2, s, bb+42353, F)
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
	Fn388(m, aU+42334, e, aU+2351)
	a = m.M
	g = 0
	goto b
o:
	if ak == 0 {
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if bs != 0 {
		bt = Fn534(m, d, u)
		a = m.M
		h = bt
		goto p
	}
V:
	bu = Fn535(m, d, u)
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
	f = Fn399(m, p, aG, aH)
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
	ax = Fn410(m, O)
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
func Fn705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 93377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30144
	bz = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	ax = i + 6181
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
	bC = m.Env.PyErr_Format(m, bB, i+122397, b)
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
	Fn388(m, bj+93358, 2568, bj+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 93377
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30144
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, C+122397, b+32)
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
	c = Fn399(m, n, aI, aJ)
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
	Fn388(m, aZ+93358, w, aZ+2351)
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
	bo = Fn524(m, l3, l1+l2<<2, b+64, O, b+96, l2, I, bn+93377, O)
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
	ax = i + 7131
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
	aD = Fn410(m, W)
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
func Fn1321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn1219(m, bm+103950, 178, bm+2805)
	a = m.M
	p = l
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 103982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 122975
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+122397, b+32)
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
	bq = Fn1314(m, l3, l1+l2<<2, b+64, c, b+60, ab, P, bp+103982, 1)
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
	m.Env.PyErr_SetString(m, bw, bu+54429)
	a = m.M
	d = 180
a:
	a9 = m.G1
	Fn1219(m, a9+103950, d, a9+2805)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 103982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 122975
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+122397, b)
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
	bI = m.Env.Py_EnterRecursiveCall(m, bH+19140)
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
	m.Env.PyErr_SetString(m, bM, bK+55227)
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
	aN = Fn1224(m, T)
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
	t = Fn1207(m, b3, b+68, -2147483647)
	a = m.M
	if t == aW {
		d = D
		goto a
	}
	aX = 0
	Fn1257(m, t, aX, aX)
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
func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bZ, c, e, b0, b1, aD, b2, b3, b4, l, aE, b5, b6, b7, J, b8 int32
	var b9, aF, aG, K, ca, aH, A, L, aI, aJ, aK, cb, n, aa, h, cc int32
	var aL, cd, ab, aM, ac, aN, aO, ad, ae, aP, w, af, aQ, aR, ce, cf int32
	var cg, x, aS, aT, aU, aV, aW, aX, i, aY, aZ, N, a0, a1, a2, ch int32
	var ag, ci, B, a3, a4, cj, ck, cl, a5, g, cm, a6, cn, a7, co, cp int32
	var d, C, ah, a8, a9, cq, ba, ai, cr, bb, cs, ct, b, aj, bc, ak int32
	var cu, bd, be, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, O, cG int32
	var P, al, bf, f, bg, cH, cI, cJ, bh, bi, y, bj, bk, cK, cL, am int32
	var an, bl, bm, bn, bo, bp, o, z, bq, br, cM, p, bs, j, bt, bu int32
	var bv, bw, bx, by, bz, bA, ao, ap, aq, ar, cN, bB, cO, bC, cP, cQ int32
	var as, Q, bD, bE, R, bF, bG, bH, bI, bJ, bK, bL, at, D, E, F int32
	var G, H, I, au, av, aw, ax, ay, az, aA, S, T, U, V, W, X int32
	var Y, bM, bN, q, r, s, t, u, v, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, k, aB, cR, bY, Z, aC int32
	_ = b7
	bZ = m.G0
	c = bZ - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b0 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		aC = 0
	}
p:
	m.G0 = c + 32
	return aC
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1381(m, l0)
	a = m.M
	aC = Z
	goto p
a:
	aB = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cR == aB {
		Z = aB
		goto c
	}
	bY = m.G1
	Fn1564(m)
	a = m.M
	Fn1370(m, bY+33230, k, bY+2711)
	a = m.M
	Z = aB
	goto c
d:
	if t == 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if u == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if s == 0 {
		k = r
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		k = r
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		k = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = r
	goto a
q:
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bM {
		q = S
		r = T
		s = V
		t = W
		u = X
		v = Y
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bN
	if bN != 0 {
		q = S
		r = T
		s = V
		t = W
		u = X
		v = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	q = S
	r = T
	s = V
	t = W
	u = X
	v = Y
	goto d
r:
	if aw == 0 {
		q = au
		r = av
		s = ax
		t = ay
		u = az
		v = aA
		goto d
	}
	S = au
	T = av
	U = aw
	V = ax
	W = ay
	X = az
	Y = aA
	goto q
b:
	au = D
	av = E
	aw = F
	ax = G
	ay = 0
	az = H
	aA = I
	goto r
s:
	at = 0
	D = at
	E = bJ
	F = bK
	G = bL
	H = at
	I = at
	goto b
t:
	bJ = bH
	bK = bI
	bL = 0
	goto s
u:
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	if N == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	a2 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[24])))
	ag = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[25])))
	ci = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ag, ci)
	a = m.M
	if B == 0 {
		goto M
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		g = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a3 + 1
	g = B
v:
	cm = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[26])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a7 == 0 {
		goto N
	}
	co = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, g, a6)
	a = m.M
	d = co
O:
	C = 678
	if d != 0 {
		goto P
	}
	ah = 0
	D = g
	E = C
	F = i
	G = ah
	H = ah
	I = ah
	goto b
e:
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		Z = aU
		goto c
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	Z = aW
	goto c
x:
	aQ = m.T0[af].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aQ != 0 {
		aX = aP
		i = w
		aY = aQ
		aZ = af
		goto u
	}
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		x = w
		goto e
	}
	ce = m.G22
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = Fn1392(m, aR, cf)
	a = m.M
	if cg != 0 {
		goto Q
	}
	bH = 679
	bI = w
	goto t
k:
	cc = m.G20
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aa != cc {
		goto R
	}
	if aL <= n {
		x = h
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(cd+n<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aM < 1073741824 {
		aO = aM
		ad = ab
		goto y
	}
	ae = ab
z:
	aX = n + 1
	i = h
	aY = ae
	aZ = 0
	goto u
L:
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aI
	if l2 != 0 {
		goto S
	}
	bJ = 678
	bK = L
	bL = aI
	goto s
K:
	b1 = m.G5
	if l2 == b1 {
		goto T
	}
	aD = 678
	if l2 == 0 {
		k = aD
		goto a
	}
	b2 = m.G1
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m.Env.PyErr_SetString(m, b4, b2+34003)
	a = m.M
	k = aD
	goto a
T:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l == 0 {
		aE = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = aE + 115550
		b5 = m.G27
		b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
		b7 = m.Env.PyErr_Format(m, b6, aE+10998, c)
		a = m.M
		k = 679
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b8 = m.G20
	if J == b8 {
		goto U
	}
	b9 = m.G21
	if J != b9 {
		goto V
	}
U:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		n = aF
		aa = J
		h = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
	n = aF
	aa = J
	h = l
	goto k
V:
	K = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if K == 0 {
		k = 679
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ca)+112))
	if aH != 0 {
		aP = -1
		w = K
		af = aH
		goto x
	}
	A = 0
	S = A
	T = 679
	U = K
	V = A
	W = A
	X = A
	Y = A
	goto q
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aK != 0 {
		aP = aJ
		w = L
		af = aK
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = aJ
	aa = cb
	h = L
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
	ae = ad
	goto z
R:
	if aL <= n {
		x = h
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h+n<<2+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		ae = ac
		goto z
	}
	aO = aN
	ad = ac
	goto y
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	x = w
	goto e
A:
	bH = 678
	bI = i
	goto t
M:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto W
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, a4, ck)
	a = m.M
	if cl == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	a5 = Fn1373(m, ag)
	a = m.M
	if a5 == 0 {
		goto A
	}
	g = a5
	goto v
N:
	cp = m.Env.PyObject_GetAttr(m, g, a6)
	a = m.M
	d = cp
	goto O
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cq = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[27])))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if bb == 0 {
		goto X
	}
	cs = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, ai, ba)
	a = m.M
	b = cs
Y:
	aj = 0
	if b != 0 {
		goto Z
	}
	bc = 0
	D = bc
	E = C
	F = i
	G = bc
	H = aj
	I = d
	goto b
X:
	ct = m.Env.PyObject_GetAttr(m, ai, ba)
	a = m.M
	b = ct
	goto Y
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cu = m.G17
	if ak != cu {
		goto aa
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd <= 1073741823 {
		goto ab
	}
	f = b
l:
	bg = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = 2
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = Fn1544(m, c+20, 3, cJ+bh, bi<<25>>31+int32(uint32(bi)>>(uint(bh)%32))&7)
	a = m.M
	if y != 0 {
		goto ac
	}
	D = 0
	E = C
	F = i
	G = f
	H = aj
	I = d
	goto b
ad:
	cN = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[30])))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bC == 0 {
		goto ae
	}
	cP = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, j, bB)
	a = m.M
	as = cP
af:
	if as != 0 {
		goto ag
	}
	Q = 0
	au = Q
	av = C
	aw = i
	ax = Q
	ay = j
	az = Q
	aA = Q
	goto r
m:
	D = ap
	E = C
	F = i
	G = 0
	H = aq
	I = ar
	goto b
C:
	if 1073741823 < al {
		f = P
		goto l
	}
	bf = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	if bf != 0 {
		f = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = P
	goto l
aa:
	cv = m.G36
	if ak != cv {
		goto ah
	}
	cw = m.G36
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+44))
	cy = m.T0[cx].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	O = cy
D:
	if O == 0 {
		ap = b
		aq = aj
		ar = d
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	P = O
	al = cG
	goto C
ab:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	P = b
	al = be
	goto C
ah:
	cz = m.G35
	if ak == cz {
		cA = m.G35
		cB = *(*int32)(unsafe.Add(a, uint32(cA)+44))
		cC = m.T0[cB].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		O = cC
		goto D
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[31])))
	cF = m.Env.PyObject_Format(m, b, cE)
	a = m.M
	O = cF
	goto D
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G43
	if cK == cL {
		goto ai
	}
	bp = c + 12
	o = 0
	z = d
	bq = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	br = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cM
	p = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[33])))
	if p == 0 {
		ap = y
		aq = o
		ar = z
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bs + 1
ak:
	j = m.Env.PyObject_Vectorcall(m, z, bp, bq, p)
	a = m.M
	if o == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if j != 0 {
		goto ad
	}
	ao = 0
	ap = ao
	aq = ao
	ar = ao
	goto m
ai:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bl {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bl + 1
al:
	bm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bm {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bm + 1
am:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bp = c + 8
	o = an
	z = am
	bq = 2
	goto aj
ae:
	cQ = m.Env.PyObject_GetAttr(m, j, bB)
	a = m.M
	as = cQ
	goto af
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aX
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aC = as
	goto p
}
func Fn2956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2386(m, l0)
	a = m.M
	goto l
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b6 == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	bq = m.G1
	Fn2373(m, bq+69454, e, bq+2228)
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
	aW = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[39])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[36])))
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
	m.Env.PyErr_SetString(m, bx, bv+77816)
	a = m.M
	e = aa
	goto a
Q:
	ab = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
	N = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[35])))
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
	ae = Fn2376(m, N)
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
	ak = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[37])))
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
	an = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[38])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[39])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[40])))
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
	aO = Fn2879(m, l0, B, b+12)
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
	az = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[40])))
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
	t = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[40])))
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
func Fn2976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2386(m, l0)
	a = m.M
	goto j
a:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ch == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	bv = m.G1
	Fn2373(m, bv+84161, c, bv+2228)
	a = m.M
	goto b
c:
	aj = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	P = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[42])))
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
	an = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[43])))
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
	m.Env.PyErr_SetString(m, bC, bA+77816)
	a = m.M
	c = ad
	goto a
M:
	ae = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	O = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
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
	ah = Fn2376(m, O)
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
	am = Fn2376(m, P)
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
	k = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[44])))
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
	bj = Fn2879(m, l0, v, b+28)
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
	bV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[34])))
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[35])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[36])))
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
	aN = Fn2376(m, T)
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
	aS = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[37])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[39])))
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
	o = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[40])))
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
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bP = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 92092
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, q+122397, b)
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
	Fn2373(m, a7+92067, 624, a7+2228)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 92092
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30144
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, y+122397, b+32)
	a = m.M
	goto g
e:
	bs = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[37])))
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
	g = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[48])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[49])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[34])))
	K = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[50])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[39])))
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
	ay = Fn2369(m, l, aw, ax)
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
	bc = Fn2868(m, l3, l1+l2<<2, b+64, b+96, l2, E, bb+92092)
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
	Fn2373(m, aP+92067, 631, aP+2228)
	a = m.M
	e = 0
	goto f
a:
	aM = m.G1
	Fn2373(m, aM+92067, 636, aM+2228)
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
	Fn2373(m, aJ+92067, 631, aJ+2228)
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
	ap = Fn2376(m, K)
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
func Fn3034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, br, b, f, bs, bt, aa, bu, bv, bw, ab, bx, O, by, y, ac int32
	var ad, bz, bA, bB, ae, af, j, bC, ag, bD, ah, bE, bF, d, z, P int32
	var ai, aj, bG, ak, Q, bH, al, bI, bJ, k, am, bK, an, bL, ao, bM int32
	var bN, e, ap, aq, ar, bO, as, R, bP, at, bQ, bR, g, bS, bT, S int32
	var T, au, av, aw, ax, l, ay, h, az, bU, bV, bW, bX, bY, bZ, s int32
	var aA, A, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var b0, J, aP, aQ, U, aR, b1, V, b2, B, aS, aT, b3, b4, b5, aU int32
	var C, aV, aW, i, b6, aX, W, b7, aY, b8, b9, t, ca, cb, X, Y int32
	var aZ, a0, a1, a2, u, x, a3, a4, cc, cd, v, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, K, bf, bg, o, n, p, q, r, bh, bi, D int32
	var E, F, G, bj, bk, H, I, w, bl, bm, L, N, bn, bo, c, ce int32
	var bp, cf, bq int32
	Z = 0
	br = m.G0
	b = br - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bs {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bq = Z
	}
F:
	m.G0 = b + 48
	return bq
m:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bq = cf
	goto F
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto m
a:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ce == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	bp = m.G1
	Fn2373(m, bp+51416, c, bp+2228)
	a = m.M
	goto c
n:
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		c = L
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bo
	if bo != 0 {
		c = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = L
	goto a
d:
	if w == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	if I == 0 {
		c = H
		goto a
	}
	L = H
	N = I
	goto n
f:
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		H = E
		I = F
		w = G
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		H = E
		I = F
		w = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	H = E
	I = F
	w = G
	goto d
b:
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if o == 0 {
		H = p
		I = q
		w = r
		goto d
	}
	D = o
	E = p
	F = q
	G = r
	goto f
g:
	b6 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[39])))
	W = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aY == 0 {
		goto G
	}
	b8 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, W, aX)
	a = m.M
	t = b8
H:
	if t != 0 {
		goto I
	}
	L = 810
	N = i
	goto n
J:
	C = 0
	if h == C {
		o = l
		n = g
		p = z
		q = C
		r = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		o = l
		n = g
		p = z
		q = C
		r = e
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		o = l
		n = g
		p = z
		q = C
		r = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = l
	n = g
	p = z
	q = C
	r = e
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	aR = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[34])))
	V = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[52])))
	b2 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b1, V, b2)
	a = m.M
	if B == 0 {
		goto K
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		i = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aS + 1
	i = B
	goto g
i:
	bC = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[36])))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ah == 0 {
		goto L
	}
	bE = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, j, ag)
	a = m.M
	d = bE
M:
	z = 801
	if d != 0 {
		goto N
	}
	P = 0
	o = P
	n = j
	p = z
	q = P
	r = P
	goto b
E:
	if l2 != 0 {
		goto O
	}
	c = 801
	goto a
D:
	bt = m.G5
	if l2 == bt {
		goto P
	}
	aa = 793
	if l2 == 0 {
		c = aa
		goto a
	}
	bu = m.G1
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+77816)
	a = m.M
	c = aa
	goto a
P:
	ab = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
	O = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[35])))
	by = *(*int32)(unsafe.Add(a, uint32(O)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bx, O, by)
	a = m.M
	if y == 0 {
		goto Q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		j = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
	j = y
	goto i
Q:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto p
	}
	bz = m.G11
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, ad, bA)
	a = m.M
	if bB != 0 {
		goto R
	}
	c = 801
	goto a
p:
	ae = Fn2376(m, O)
	a = m.M
	if ae != 0 {
		j = ae
		goto i
	}
	c = 801
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
O:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < af {
		U = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = af + 1
	U = l2
	goto h
L:
	bF = m.Env.PyObject_GetAttr(m, j, ag)
	a = m.M
	d = bF
	goto M
N:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bG = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[37])))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if al == 0 {
		goto S
	}
	bI = m.T0[al].(func(*base.Module, int32, int32) int32)(m, Q, ak)
	a = m.M
	k = bI
T:
	if k != 0 {
		goto U
	}
	am = 0
	D = d
	E = 802
	F = am
	G = am
	goto f
S:
	bJ = m.Env.PyObject_GetAttr(m, Q, ak)
	a = m.M
	k = bJ
	goto T
U:
	bK = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[51])))
	bL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ao == 0 {
		goto V
	}
	bM = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, k, an)
	a = m.M
	e = bM
W:
	if e != 0 {
		goto X
	}
	ap = 0
	o = d
	n = k
	p = 802
	q = ap
	r = ap
	goto b
V:
	bN = m.Env.PyObject_GetAttr(m, k, an)
	a = m.M
	e = bN
	goto W
X:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bO = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[39])))
	R = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if at == 0 {
		goto Y
	}
	bQ = m.T0[at].(func(*base.Module, int32, int32) int32)(m, R, as)
	a = m.M
	g = bQ
Z:
	if g != 0 {
		goto aa
	}
	D = d
	E = 808
	F = 0
	G = e
	goto f
Y:
	bR = m.Env.PyObject_GetAttr(m, R, as)
	a = m.M
	g = bR
	goto Z
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = m.G43
	if bS == bT {
		goto ab
	}
	l = d
	ay = b | 4
	h = 0
	az = -2147483642
ac:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	bX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[40])))
	if s == 0 {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aA + 1
ad:
	A = m.Env.PyObject_Vectorcall(m, l, ay, az, s)
	a = m.M
	if h == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aL = 801
	if A == 0 {
		c = aL
		goto a
	}
	aM = Fn2879(m, l0, A, b+44)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	if aM == 1 {
		goto ae
	}
	if aM != 0 {
		c = aL
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	U = b0
	goto h
ab:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
af:
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = av + 1
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	l = S
	ay = b
	h = T
	az = 7
	goto ac
ae:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
K:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto y
	}
	b3 = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aT, b4)
	a = m.M
	if b5 != 0 {
		goto ah
	}
	c = 810
	goto a
y:
	aU = Fn2376(m, V)
	a = m.M
	if aU != 0 {
		i = aU
		goto g
	}
	c = 810
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
G:
	b9 = m.Env.PyObject_GetAttr(m, W, aX)
	a = m.M
	t = b9
	goto H
I:
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = m.G43
	if ca == cb {
		goto ai
	}
	u = 0
	x = i
	a3 = b + 4
	a4 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	cc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	cd = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[40])))
	if v == 0 {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a5 + 1
al:
	a6 = m.Env.PyObject_Vectorcall(m, x, a3, a4, v)
	a = m.M
	if u == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if a6 != 0 {
		goto am
	}
	c = 810
	goto a
ai:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aZ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aZ + 1
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
ao:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	u = Y
	x = X
	a3 = b
	a4 = 2
	goto aj
ak:
	o = u
	n = t
	p = 810
	q = x
	r = 0
	goto b
am:
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	if K == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
}
func Fn3057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bP = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 92061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, q+122397, b)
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
	Fn2373(m, a7+92036, 918, a7+2228)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 92061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30144
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, y+122397, b+32)
	a = m.M
	goto g
e:
	bs = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[37])))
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
	g = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[48])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[53])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[34])))
	K = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[50])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[39])))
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
	ay = Fn2369(m, l, aw, ax)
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
	bc = Fn2868(m, l3, l1+l2<<2, b+64, b+96, l2, E, bb+92061)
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
	Fn2373(m, aP+92036, 925, aP+2228)
	a = m.M
	e = 0
	goto f
a:
	aM = m.G1
	Fn2373(m, aM+92036, 930, aM+2228)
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
	Fn2373(m, aJ+92036, 925, aJ+2228)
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
	ap = Fn2376(m, K)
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
func Fn3063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2386(m, l0)
	a = m.M
	goto j
a:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ch == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	bv = m.G1
	Fn2373(m, bv+19693, c, bv+2228)
	a = m.M
	goto b
c:
	aj = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	P = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[42])))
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
	an = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[54])))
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
	m.Env.PyErr_SetString(m, bC, bA+77816)
	a = m.M
	c = ad
	goto a
M:
	ae = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	O = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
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
	ah = Fn2376(m, O)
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
	am = Fn2376(m, P)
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
	k = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[44])))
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
	bj = Fn2879(m, l0, v, b+28)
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
	bV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[34])))
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[35])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[36])))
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
	aN = Fn2376(m, T)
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
	aS = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[37])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[39])))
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
	o = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[55])))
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
func Fn3526(m *base.Module, l0 int32) {
	a := m.M
	var bj, bk, bl, bm, bn, bo, bp, b, R, S, c, T, U, d, V, W int32
	var e, X, Y, f, Z, aa, g, ab, ac, h, ad, ae, i, af, ag, j int32
	var ah, ai, k, aj, ak, l, al, am, n, an, ao, o, ap, aq, p, ar int32
	var as, q, at, au, r, av, aw, s, ax, ay, t, az, aA, u, aB, aC int32
	var v, aD, aE, w, aF, aG, x, aH, aI, y, aJ, aK, z, aL, aM, A int32
	var aN, aO, B, aP, aQ, C, aR, aS, D, aT, aU, E, aV, aW, F, aX int32
	var aY, G, aZ, a0, H, a1, a2, I, a3, a4, J, a5, a6, K, a7, a8 int32
	var L, a9, ba, N, bb, bc, O, bd, be, P, bf, bg, bq, bh, Q, br int32
	var bi, bs int32
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+196))
	if bk == 0 {
		goto a
	}
	bl = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bl != 0 {
		goto a
	}
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	if bo != bm+2066 {
		goto a
	}
	bp = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bp != 0 {
		goto O
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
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
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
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
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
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
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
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
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto I
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if P == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	bq = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[56])))
	if 7 < Q {
		goto P
	}
	br = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if br != 176 {
		goto P
	}
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[56]))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(bi+914116+Q<<2+2060))) = l0
	return
O:
	return
P:
	bs = *(*int32)(unsafe.Add(a, uint32(bh)+160))
	m.T0[bs].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto O
}
func Fn5254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, a3, e, P, a4, a5, Q, a6, a7, a8, p, R, S, a9, ba, c int32
	var T, U, r, V, bb, D, bc, s, W, X, bd, be, bf, Y, g, bg int32
	var Z, bh, aa, bi, bj, o, ab, ac, b, ad, ae, t, bk, af, bl, bm int32
	var E, ag, bn, ah, h, bo, bp, bq, br, bs, y, ai, aj, bt, ak, bu int32
	var z, F, al, am, an, ao, ap, u, aq, G, H, I, bv, bw, ar, as int32
	var bx, J, at, by, au, i, bz, bA, bB, bC, bD, A, av, aw, bE, bF int32
	var bG, bH, bI, ax, bJ, bK, bL, bM, bN, ay, bO, bP, bQ, bR, j, bS int32
	var bT, bU, bV, bW, B, az, aA, K, L, n, aB, bX, bY, d, aC, aD int32
	var aE, aF, q, aG, aH, bZ, b0, v, aI, aJ, aK, aL, aM, aN, N, aO int32
	var aP, aQ, aR, b1, C, aS, aT, aU, k, l, aV, aW, aX, aY, aZ, a0 int32
	var f, b2, a1, b3, a2 int32
	var b4, b5, w, x float64
	O = 0
	a3 = m.G0
	e = a3 - 16
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		a2 = O
	}
C:
	m.G0 = e + 16
	return a2
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = b3
	goto C
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5037(m, l0)
	a = m.M
	goto l
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b2 == 0 {
		goto h
	}
	a1 = m.G1
	Fn5251(m)
	a = m.M
	Fn5024(m, a1+88918, f, a1+2153)
	a = m.M
	goto h
e:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		f = r
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		f = r
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		f = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = r
	goto c
n:
	k = 0
	l = aU
	goto e
o:
	aU = 0
	goto n
D:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
g:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		goto h
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = aR + 1
	goto h
a:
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
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	if d == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 1
E:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aH
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	v = m.Env.PyObject_VectorcallMethod(m, b0, e+4, int32(-2147483647), aH)
	a = m.M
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
	aK = 127
	if v == 0 {
		f = aK
		goto c
	}
	aL = Fn5259(m, l0, v, e+12)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if aL == 1 {
		goto D
	}
	if aL != 0 {
		f = aK
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto g
b:
	d = 0
	goto a
F:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = base.B2i32(bX-bY == 0)
	goto a
B:
	if l2 != 0 {
		goto g
	}
	f = 127
	goto c
A:
	a5 = m.G5
	if l2 == a5 {
		goto G
	}
	Q = 117
	if l2 == 0 {
		f = Q
		goto c
	}
	a6 = m.G1
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+77816)
	a = m.M
	f = Q
	goto c
G:
	p = *(*int32)(unsafe.Add(a, uint32(P)+8))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
H:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	c = m.Env.PyObject_VectorcallMethod(m, ba, e+4, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto t
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	r = 126
	if c == 0 {
		f = r
		goto c
	}
	V = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[59])))
	D = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[60])))
	bc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bb, D, bc)
	a = m.M
	if s == 0 {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		g = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
	g = s
u:
	bg = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[61])))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if aa == 0 {
		goto J
	}
	bi = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, g, Z)
	a = m.M
	o = bi
K:
	if o != 0 {
		goto L
	}
	k = g
	l = 0
	goto e
I:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto M
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, X, be)
	a = m.M
	if bf == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	Y = Fn5027(m, D)
	a = m.M
	if Y == 0 {
		goto o
	}
	g = Y
	goto u
J:
	bj = m.Env.PyObject_GetAttr(m, g, Z)
	a = m.M
	o = bj
	goto K
L:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto v
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	b = m.Env.PyNumber_Negative(m, o)
	a = m.M
	if b == 0 {
		aU = o
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto w
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G35
	if t != bk {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = m.G35
	if af != bl {
		goto O
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ne(b4, b5) != 0 {
		goto b
	}
	d = 1
	goto a
d:
	aB = 0
	if n < aB {
		k = b
		l = aB
		goto e
	}
	d = n
	goto a
k:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	n = L
	goto d
f:
	j = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if j != 0 {
		goto P
	}
	k = b
	l = 0
	goto e
N:
	bt = m.G36
	if t != bt {
		goto Q
	}
	if c == b {
		d = 1
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = m.G36
	if ak != bu {
		goto R
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != F {
		goto S
	}
	u = int32(uint32(z) >> 3)
T:
	if u == 0 {
		d = 1
		goto a
	}
	if u == 1 {
		goto F
	}
	aq = u<<2 + 8
	G = c + aq
	H = u
	I = b + aq
U:
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	ar = bv - bw
	if uint32(H) < 2 {
		goto V
	}
	as = -4
	if ar == 0 {
		G = G + as
		H = H + -1
		I = I + as
		goto U
	}
V:
	d = base.B2i32(ar == 0)
	goto a
O:
	bm = m.G36
	if af != bm {
		goto f
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(E) {
		goto W
	}
	ag = 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ne(w, base.F64_convert_i32_s(bn*(ag-E&3))) != 0 {
		goto b
	}
	d = ag
	goto a
W:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(w)<<1) {
		goto b
	}
	ah = E & 3
	if base.F64_ge(w, float64(0)) == 0 {
		goto X
	}
	if 1 < uint32(ah) {
		goto b
	}
	if base.F64_lt(w, float64(1.073741824e+09)) != 0 {
		goto b
	}
Y:
	h = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if h != 0 {
		goto Z
	}
	k = b
	l = 0
	goto e
X:
	if ah == 0 {
		goto b
	}
	if base.F64_gt(w, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto Y
Z:
	bo = m.G31
	if h == bo {
		goto x
	}
	bp = m.G30
	if h == bp {
		goto x
	}
	bq = m.G5
	if h != bq {
		goto aa
	}
x:
	br = m.G31
	y = base.B2i32(h == br)
ab:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		n = y
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj == 0 {
		K = h
		L = y
		goto k
	}
	n = y
	goto d
aa:
	bs = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	y = bs
	goto ab
Q:
	bE = m.G17
	if t != bE {
		goto ac
	}
	if c != b {
		goto ad
	}
	d = 1
	goto a
R:
	bx = m.G35
	if ak != bx {
		goto f
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(J) {
		goto ae
	}
	at = 1
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(x, base.F64_convert_i32_s(by*(at-J&3))) != 0 {
		d = at
		goto a
	}
	goto b
S:
	al = 3
	am = z & al
	if am != F&al {
		d = 0
		goto a
	}
	an = 0
	ao = 3
	ap = int32(uint32(z) >> (uint(ao) % 32))
	if base.B2i32(ap-int32(uint32(F)>>(uint(ao)%32)) != an)&base.B2i32(am != 1) != 0 {
		d = an
		goto a
	}
	u = ap
	goto T
ae:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(x)<<1) {
		goto b
	}
	au = J & 3
	if base.F64_ge(x, float64(0)) == 0 {
		goto af
	}
	if 1 < uint32(au) {
		goto b
	}
	if base.F64_lt(x, float64(1.073741824e+09)) != 0 {
		goto b
	}
ag:
	i = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if i != 0 {
		goto ah
	}
	k = b
	l = 0
	goto e
af:
	if au == 0 {
		goto b
	}
	if base.F64_gt(x, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto ag
ah:
	bz = m.G31
	if i == bz {
		goto y
	}
	bA = m.G30
	if i == bA {
		goto y
	}
	bB = m.G5
	if i != bB {
		goto ai
	}
y:
	bC = m.G31
	A = base.B2i32(i == bC)
aj:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		n = A
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw == 0 {
		K = i
		L = A
		goto k
	}
	n = A
	goto d
ai:
	bD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	A = bD
	goto aj
ac:
	bI = m.G37
	if t != bI {
		goto ak
	}
	if c != b {
		goto al
	}
	d = 1
	goto a
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = m.G17
	if bF != bG {
		goto f
	}
	bH = m.Env.PyUnicode_Equal(m, c, b)
	a = m.M
	d = base.B2i32(bH != 0)
	goto a
ak:
	bN = m.G38
	if t != bN {
		goto f
	}
	if c != b {
		goto am
	}
	d = 1
	goto a
al:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = m.G37
	if ax == bJ {
		bK = Fn5255(m, c, b)
		a = m.M
		d = bK
		goto a
	}
	bL = m.G38
	if ax != bL {
		goto f
	}
	bM = Fn5256(m, c, b)
	a = m.M
	d = bM
	goto a
am:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = m.G38
	if ay == bO {
		bP = Fn5257(m, c, b)
		a = m.M
		d = bP
		goto a
	}
	bQ = m.G37
	if ay != bQ {
		goto f
	}
	bR = Fn5258(m, c, b)
	a = m.M
	d = bR
	goto a
P:
	bS = m.G31
	if j == bS {
		goto z
	}
	bT = m.G30
	if j == bT {
		goto z
	}
	bU = m.G5
	if j != bU {
		goto an
	}
z:
	bV = m.G31
	B = base.B2i32(j == bV)
ao:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		n = B
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		n = B
		goto d
	}
	K = j
	L = B
	goto k
an:
	bW = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	B = bW
	goto ao
}
func Fn5465(m *base.Module) int32 {
	a := m.M
	var am, b, D, c, E, v, an, ao, ap, aq, F, G, w, ar, as, at int32
	var au, H, I, x, av, aw, ax, ay, J, K, y, az, aA, aB, aC, L int32
	var N, z, aD, aE, aF, aG, O, P, A, aH, aI, aJ, aK, Q, k, aL int32
	var aM, aN, aO, aP, R, l, aQ, aR, aS, aT, aU, S, h, aV, aW, aX int32
	var aY, aZ, a0, a1, T, i, a2, a3, a4, a5, a6, a7, a8, U, n, a9 int32
	var ba, bb, bc, bd, V, s, be, bf, bg, bh, bi, W, e, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, X, o, bt, bu, bv, bw, bx, Y, g int32
	var by, bz, bA, bB, bC, bD, bE, bF, Z, p, bG, bH, bI, bJ, bK, aa int32
	var q, bL, bM, bN, bO, bP, ab, j, bQ, bR, bS, bT, bU, bV, bW, ac int32
	var r, bX, bY, bZ, b0, b1, ad, d, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, ae, f, cc, cd, ce, cf, cg, ch, ci, cj, ck, af, t, cl int32
	var cm, cn, co, cp, ag, ah, ai, B, aj, C, ak, al, u int32
	var cq, cr, cs, ct, cu, cv, cw, cx int64
	am = m.G0
	b = am - 128
	m.G0 = b
	D = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		u = D
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	v = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63])))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64])))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65])))
	F = Fn5496(m, b+92, b+96, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66]))) = F
	if F == E {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	w = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	at = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	au = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68])))
	H = Fn5496(m, b+88, b+96, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[69]))) = H
	if H == G {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	x = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
	ax = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	J = Fn5496(m, b+84, b+96, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72]))) = J
	if J == I {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	y = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	L = Fn5496(m, b+80, b+96, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75]))) = L
	if L == K {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	z = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	aF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[77])))
	O = Fn5496(m, b+76, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[78]))) = O
	if O == N {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	A = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	Q = Fn5496(m, b+72, b+96, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[81]))) = Q
	if Q == P {
		goto a
	}
	k = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	cq = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(cq, int64(32))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	R = Fn5496(m, b+68, b+96, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))) = R
	if R == 0 {
		goto a
	}
	l = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	cr = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(cr, int64(32))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	S = Fn5496(m, b+64, b+96, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89]))) = S
	if S == 0 {
		goto a
	}
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	T = Fn5496(m, b+60, b+96, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96]))) = T
	if T == 0 {
		goto a
	}
	i = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	U = Fn5496(m, b+56, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	cs = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(cs, int64(32))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	V = Fn5496(m, b+52, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105]))) = V
	if V == 0 {
		goto a
	}
	s = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[107])))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	W = Fn5496(m, b+48, b+96, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109]))) = W
	if W == 0 {
		goto a
	}
	e = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	X = Fn5496(m, b+44, b+96, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118]))) = X
	if X == 0 {
		goto a
	}
	o = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bu
	ct = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(ct, int64(32))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	Y = Fn5496(m, b+40, b+96, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120]))) = Y
	if Y == 0 {
		goto a
	}
	g = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	Z = Fn5496(m, b+36, b+96, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127]))) = Z
	if Z == 0 {
		goto a
	}
	p = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH
	cu = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(cu, int64(32))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	aa = Fn5496(m, b+32, b+96, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129]))) = aa
	if aa == 0 {
		goto a
	}
	q = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bM
	cv = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(cv, int64(32))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	bP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	ab = Fn5496(m, b+28, b+96, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131]))) = ab
	if ab == 0 {
		goto a
	}
	j = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	ac = Fn5496(m, b+24, b+96, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135]))) = ac
	if ac == 0 {
		goto a
	}
	r = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bY
	cw = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(cw, int64(32))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	ad = Fn5496(m, b+20, b+96, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137]))) = ad
	if ad == 0 {
		goto a
	}
	d = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cx
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cb
	ae = Fn5496(m, b+16, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	af = Fn5496(m, b+12, b+96, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155]))) = af
	if af == 0 {
		goto a
	}
	t = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[63])))
	co = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[157])))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	ag = Fn5496(m, b+8, b+96, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159]))) = ag
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		u = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	B = 0
	if ai == B {
		al = B
		goto c
	}
	u = B
b:
	m.G0 = b + 128
	return u
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = al
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		u = D
		goto b
	}
	C = -1
	ak = aj + C
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		u = C
		goto b
	}
	al = C
	goto c
}
func Fn6485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bY = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[161])))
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
	bl = Fn6475(m, l3, l1+l2<<2, b+64, b+56, X, F, bk+48582)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 48582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 122975
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, C+122397, b+32)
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
	Fn6319(m, bh+48564, 68, bh+2662)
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
	Fn6319(m, a0+48564, k, a0+2662)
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
	d = Fn6312(m, r, at, au)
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
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[162])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[163])))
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
	ao = Fn6322(m, L)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 48582
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122975
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+122397, b)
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
	bz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[164])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[165])))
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
	i = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[166])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[167])))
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
func Fn6486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bY = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[161])))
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
	bl = Fn6475(m, l3, l1+l2<<2, b+64, b+56, X, F, bk+91586)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 91586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 122975
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, C+122397, b+32)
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
	Fn6319(m, bh+91568, 96, bh+2662)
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
	Fn6319(m, a0+91568, k, a0+2662)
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
	d = Fn6312(m, r, at, au)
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
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[162])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[163])))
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
	ao = Fn6322(m, L)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 91586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122975
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+122397, b)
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
	bz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[164])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[165])))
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
	i = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[166])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[168])))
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
func Fn7344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bN = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[170])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 14793
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, y+122397, b)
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
	Fn7208(m, a7+14771, 189, a7+2326)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 14793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30144
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, B+122397, b+32)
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
	ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[171])))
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
	br = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[172])))
	L = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[173])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[172])))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[174])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[175])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[176])))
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
	Fn7208(m, aQ+14771, 198, aQ+2326)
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
	bg = Fn7328(m, l3, R, b+64, b+56, l2, x, bf+14793)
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
	bb = Fn7328(m, l3, R, b+64, b+56, l2, x, ba+14793)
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
	Fn7208(m, aU+14771, aT, aU+2326)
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
	Fn7208(m, aI+14771, 197, aI+2326)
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
	ag = Fn7211(m, L)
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
	al = Fn7211(m, N)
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
	l = Fn7199(m, s, az, aA)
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
func Fn9745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	b1 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[178])))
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
	bm = Fn9685(m, l3, l1+l2<<2, b+56, 0, b+72, ad, J, bl+54915, ae)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 54915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30144
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, G+122397, b+32)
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
	Fn9575(m, bi+54825, 228, bi+1036)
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
	am = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[179])))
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
	Fn9553(m, j)
	a = m.M
	Fn9553(m, k)
	a = m.M
	Fn9553(m, l)
	a = m.M
	a4 = m.G1
	Fn9575(m, a4+54825, n, a4+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 54915
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30144
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, z+122397, b)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[179])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[180])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[181])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[182])))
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
	bT = m.Env.Py_EnterRecursiveCall(m, bS+19140)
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
	m.Env.PyErr_SetString(m, bX, bV+55227)
	a = m.M
	j = d
	k = S
	l = h
	n = o
	goto a
}
func Fn10279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, br, d, E, bs, bt, X, bu, bv, bw, bx, Y, F, by, Z, bz int32
	var bA, c, z, aa, p, ab, bB, bC, bD, bE, q, bF, bG, r, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, G, al, am, A, an, ao, ap, H, bH int32
	var aq, I, bI, ar, bJ, bK, e, as, bL, J, bM, s, at, au, bN, bO int32
	var bP, av, f, bQ, aw, bR, ax, bS, bT, j, ay, az, K, aA, aB, aC int32
	var aD, bU, L, bV, t, aE, aF, bW, bX, bY, aG, g, bZ, aH, b0, aI int32
	var b1, b2, k, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, b3, aT, aU int32
	var aV, b4, N, b5, u, aW, aX, b6, b7, b8, aY, h, b9, aZ, ca, a0 int32
	var cb, cc, i, a1, a2, cd, ce, O, P, a3, a4, a5, a6, a7, l, v int32
	var a8, cf, cg, w, a9, ba, bb, bc, B, bd, be, bf, bg, n, o, bh int32
	var bi, bj, Q, R, S, bk, bl, T, U, V, bm, x, y, C, D, bn int32
	var bo, b, ch, bp, ci, bq int32
	W = 0
	br = m.G0
	d = br - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bs {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bq = W
	}
H:
	m.G0 = d + 16
	return bq
i:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = ci
	goto H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10033(m, l0)
	a = m.M
	goto i
a:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ch == 0 {
		goto b
	}
	bp = m.G1
	Fn10202(m)
	a = m.M
	Fn10022(m, bp+13872, b, bp+1667)
	a = m.M
	goto b
j:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		b = D
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		b = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	b = D
	goto a
c:
	if x == 0 {
		b = y
		goto a
	}
	C = x
	D = y
	goto j
k:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bm
	if bm != 0 {
		x = T
		y = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	x = T
	y = V
	goto c
l:
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		x = Q
		y = S
		goto c
	}
	bl = bk
	T = Q
	U = R
	V = S
	goto k
m:
	bH = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[188])))
	I = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ar == 0 {
		goto I
	}
	bJ = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, I, aq)
	a = m.M
	e = bJ
J:
	if e != 0 {
		goto K
	}
	b = 566
	goto a
L:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		b = z
		goto a
	}
	H = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H == 0 {
		goto M
	}
	bl = H
	T = 0
	U = c
	V = 564
	goto k
G:
	if l2 != 0 {
		goto m
	}
	b = 564
	goto a
F:
	bt = m.G5
	if l2 == bt {
		goto N
	}
	X = 558
	if l2 == 0 {
		b = X
		goto a
	}
	bu = m.G1
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+77816)
	a = m.M
	b = X
	goto a
N:
	bx = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[183])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if Z == 0 {
		goto O
	}
	bz = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, F, Y)
	a = m.M
	c = bz
P:
	z = 564
	if c == 0 {
		b = z
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
Q:
	p = m.G1
	ab = 0
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	q = Fn10015(m, p+821584, ab, bB, E, bC, bD, bE)
	a = m.M
	if q == ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	r = m.Env.PyObject_VectorcallMethod(m, bG, d+4, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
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
	if r == 0 {
		b = z
		goto a
	}
	ai = Fn10201(m, l0, r, d+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if ai == 1 {
		goto R
	}
	if ai != 0 {
		b = z
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto m
O:
	bA = m.Env.PyObject_GetAttr(m, F, Y)
	a = m.M
	c = bA
	goto P
R:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
M:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = 0
	R = c
	S = 564
	goto l
I:
	bK = m.Env.PyObject_GetAttr(m, I, aq)
	a = m.M
	e = bK
	goto J
K:
	as = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[186])))
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[190])))
	bM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bL, J, bM)
	a = m.M
	if s == 0 {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		f = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
	f = s
s:
	bQ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[191])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ax == 0 {
		goto T
	}
	bS = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, aw)
	a = m.M
	j = bS
U:
	if j != 0 {
		goto V
	}
	n = 0
	o = f
d:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bj = 566
	if o == 0 {
		x = n
		y = bj
		goto c
	}
	Q = n
	R = o
	S = bj
	goto l
e:
	bg = 0
	n = bg
	o = bg
	goto d
S:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto W
	}
	bN = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, au, bO)
	a = m.M
	if bP == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	av = Fn10029(m, J)
	a = m.M
	if av == 0 {
		goto e
	}
	f = av
	goto s
T:
	bT = m.Env.PyObject_GetAttr(m, f, aw)
	a = m.M
	j = bT
	goto U
V:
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
	K = 0
	aA = Fn10263(m, e, j)
	a = m.M
	if aA < K {
		n = j
		o = K
		goto d
	}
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
	if aA != 0 {
		goto X
	}
	aD = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[186])))
	L = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[190])))
	bV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bU, L, bV)
	a = m.M
	if t == 0 {
		goto Y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		g = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
	g = t
w:
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[192])))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto Z
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, g, aH)
	a = m.M
	k = b1
aa:
	if k == 0 {
		n = g
		o = K
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aL = 0
	aM = Fn10263(m, e, k)
	a = m.M
	if aL <= aM {
		goto ab
	}
	n = aL
	o = k
	goto d
f:
	aV = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[186])))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[193])))
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b4, N, b5)
	a = m.M
	if u == 0 {
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		h = u
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aW + 1
	h = u
y:
	b9 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[194])))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if a0 == 0 {
		goto ad
	}
	cb = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, h, aZ)
	a = m.M
	i = cb
ae:
	if i != 0 {
		goto af
	}
	C = h
	D = 567
	goto j
X:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
Y:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ag
	}
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aF, bX)
	a = m.M
	if bY == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aG = Fn10029(m, L)
	a = m.M
	if aG == 0 {
		goto e
	}
	g = aG
	goto w
Z:
	b2 = m.Env.PyObject_GetAttr(m, g, aH)
	a = m.M
	k = b2
	goto aa
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if aM != 0 {
		goto f
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		goto b
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aS + 1
	goto b
ac:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto B
	}
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aX, b7)
	a = m.M
	if b8 != 0 {
		goto ah
	}
	b = 567
	goto a
B:
	aY = Fn10029(m, N)
	a = m.M
	if aY != 0 {
		h = aY
		goto y
	}
	b = 567
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ad:
	cc = m.Env.PyObject_GetAttr(m, h, aZ)
	a = m.M
	i = cc
	goto ae
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ce = m.G43
	if cd == ce {
		goto ai
	}
	a7 = d + 8
	l = 0
	v = i
	a8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cg
	w = Fn10021(m, v, a7, a8)
	a = m.M
	if l == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto D
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	B = 567
	if w == 0 {
		b = B
		goto a
	}
	bd = 0
	Fn10055(m, w, bd, bd)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		b = B
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		b = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	b = B
	goto a
ai:
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a3 + 1
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a4 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a4 + 1
al:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	a7 = d + 4
	l = P
	v = O
	a8 = 2
	goto aj
}
func Fn11052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bT = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[197])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 53167
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30144
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+122397, b)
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
	Fn10781(m, a3+52790, 966, a3+884)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 53167
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30144
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, B+122397, b+32)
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
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[198])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[199])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[200])))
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
	Fn10781(m, aU+52790, c, aU+884)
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
	bc = Fn10947(m, l3, R, b+64, b+56, l2, t, bb+53167)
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
	a7 = Fn10947(m, l3, R, b+64, b+56, l2, t, a6+53167)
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
	af = Fn10802(m, L)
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
	am = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[201])))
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
	m.Env.PyErr_SetString(m, bI, bG+54429)
	a = m.M
	c = 972
	goto a
t:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto c
Q:
	bz = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[202])))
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
	an = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[203])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[203])))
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
	x = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[204])))
	N = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[205])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[206])))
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
func Fn11222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, K, aY, u, L, B, N, C, O, aZ, a0, D, P, E, Q int32
	var v, a1, a2, a3, a4, a5, R, F, G, S, a6, T, U, H, k, l int32
	var a7, a8, a9, ba, V, bb, W, e, c, bc, X, bd, be, Y, I, bf int32
	var bg, bh, Z, bi, J, bj, n, aa, ab, bk, bl, bm, ac, f, bn, ad int32
	var bo, ae, bp, bq, i, w, af, ag, ah, ai, br, aj, bs, ak, bt, bu int32
	var g, bv, al, bw, am, bx, by, an, ao, ap, bz, aq, bA, ar, bB, bC int32
	var h, bD, as, bE, at, bF, bG, au, av, aw, bH, ax, bI, ay, bJ, bK int32
	var bL, bM, az, bN, aA, bO, aB, bP, bQ, bR, bS, aC, aD, aE, aF, aG int32
	var aH, o, p, aI, aJ, aK, aL, d, aM, aN, q, r, aO, aP, j, x int32
	var aQ, aR, s, y, bT, bU, bV, z, aS, aT, A, aU, aV, aW, t int32
	var bW int64
	_, _ = a3, bV
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bW = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto i
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto j
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 53537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30144
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+122397, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aW = m.G1
	Fn11106(m, aW+53508, 353, aW+2201)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 53537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30144
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, y+122397, b+32)
	a = m.M
	goto c
y:
	s = k + 2
	goto b
z:
	s = k + 3
	goto b
f:
	bb = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[209])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if X == 0 {
		goto A
	}
	bd = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, e)
	a = m.M
	Y = bd
B:
	I = 0
	if I <= Y {
		goto C
	}
	d = 354
a:
	aM = m.G1
	Fn11106(m, aM+53508, d, aM+2201)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == 0 {
		j = I
		goto h
	}
	q = aN
	r = I
k:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		j = r
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		j = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = r
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		t = j
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		t = j
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		t = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = j
	goto e
l:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto D
	}
	F = l2
	G = b + 72 + l2<<2
	S = R
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a6 == 0 {
		s = F
		goto b
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto E
	}
	H = T
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = H
	l = b + 72 + H<<2
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a7 == 0 {
		s = k
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a8 != 0 {
		goto G
	}
	s = k + 1
	goto b
v:
	a4 = m.G1
	a5 = Fn11177(m, l3, L, b+56, b+72, l2, u, a4+53537)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aZ = m.G1
	a0 = Fn11177(m, l3, L, b+56, b+72, l2, u, aZ+53537)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto j
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a9 == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ba == 0 {
		goto z
	}
	V = k + 4
	if V != 2 {
		k = V
		l = l + 16
		goto F
	}
	goto f
A:
	be = m.Env.PyObject_SetAttr(m, c, W, e)
	a = m.M
	Y = be
	goto B
C:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[210])))
	bh = m.Env.PyObject_HasAttrWithError(m, e, bg)
	a = m.M
	switch bh + 1 {
	case 0:
		d = 356
		goto a
	case 1:
		goto m
	default:
	}
	Z = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[211])))
	J = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[212])))
	bj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bi, J, bj)
	a = m.M
	if n == 0 {
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		f = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	f = n
n:
	bn = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[213])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ae == 0 {
		goto M
	}
	bp = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	i = bp
N:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto O
	}
	if 1073741823 < w {
		goto o
	}
	af = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ag = m.Env.PyObject_IsInstance(m, e, i)
	a = m.M
	if ag != -1 {
		goto P
	}
	o = i
	p = 357
p:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		d = p
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		d = p
		goto a
	}
	aK = o
	aL = p
Q:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	d = aL
	goto a
O:
	if w <= 1073741823 {
		goto R
	}
	d = 357
	goto a
q:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		q = c
		r = aD
		goto k
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	q = c
	r = aF
	goto k
m:
	bN = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[214])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if aB == 0 {
		goto S
	}
	bP = m.G30
	bQ = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, bP)
	a = m.M
	aC = bQ
T:
	if 0 <= aC {
		goto q
	}
	d = 362
	goto a
L:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ab, bl)
	a = m.M
	if bm != 0 {
		goto U
	}
	d = 357
	goto a
r:
	ac = Fn11122(m, J)
	a = m.M
	if ac != 0 {
		f = ac
		goto n
	}
	d = 357
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
M:
	bq = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	i = bq
	goto N
P:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if ag == 0 {
		goto m
	}
	br = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[210])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ak == 0 {
		goto V
	}
	bt = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	g = bt
W:
	if g != 0 {
		goto X
	}
	d = 358
	goto a
V:
	bu = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	g = bu
	goto W
X:
	bv = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[215])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if am == 0 {
		goto Y
	}
	bx = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, g)
	a = m.M
	an = bx
Z:
	if 0 <= an {
		goto aa
	}
	o = g
	p = 358
	goto p
Y:
	by = m.Env.PyObject_SetAttr(m, c, al, g)
	a = m.M
	an = by
	goto Z
aa:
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
	bz = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[216])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ar == 0 {
		goto ab
	}
	bB = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bB
ac:
	if h != 0 {
		goto ad
	}
	d = 359
	goto a
ab:
	bC = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bC
	goto ac
ad:
	bD = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[217])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bE)+76))
	if at == 0 {
		goto ae
	}
	bF = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, h)
	a = m.M
	au = bF
af:
	if 0 <= au {
		goto ag
	}
	o = h
	p = 359
	goto p
ae:
	bG = m.Env.PyObject_SetAttr(m, c, as, h)
	a = m.M
	au = bG
	goto af
ag:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bH = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[214])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bI)+76))
	if ay == 0 {
		goto ah
	}
	bJ = m.G31
	bK = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, bJ)
	a = m.M
	az = bK
ai:
	if 0 <= az {
		goto q
	}
	d = 360
	goto a
ah:
	bL = m.G31
	bM = m.Env.PyObject_SetAttr(m, c, ax, bL)
	a = m.M
	az = bM
	goto ai
S:
	bR = m.G30
	bS = m.Env.PyObject_SetAttr(m, c, aA, bR)
	a = m.M
	aC = bS
	goto T
R:
	aG = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	aH = 357
	if aG != 0 {
		d = aH
		goto a
	}
	aK = f
	aL = aH
	goto Q
}
func Fn11298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aZ, c, a0, x, y, D, a1, a2, i, r, a3, a4, a5, s, E int32
	var b, F, G, a6, a7, n, H, I, a8, J, a9, K, ba, t, bb, bc int32
	var bd, L, N, be, j, O, P, Q, bf, R, bg, S, bh, bi, d, bj int32
	var bk, bl, bm, T, U, V, W, X, bn, Y, bo, Z, bp, bq, br, bs int32
	var aa, bt, ab, bu, ac, bv, bw, e, ad, ae, af, bx, by, u, ag, z int32
	var ah, ai, aj, ak, al, bz, am, bA, an, bB, bC, k, ao, ap, aq, bD int32
	var ar, bE, as, bF, bG, f, bH, bI, bJ, bK, at, au, av, aw, bL, ax int32
	var bM, ay, bN, bO, bP, bQ, az, bR, aA, bS, aB, bT, bU, g, aC, aD int32
	var aE, bV, bW, v, aF, A, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var p, B, aQ, aR, aS, h, aT, o, aU, aV, l, w, aW, aX, aY, q int32
	var bX int64
	_, _ = a5, bd
	C = 0
	aZ = m.G0
	c = aZ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = C
	a0 = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bX
	if l3 == C {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 63696
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 122975
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+122397, c)
	a = m.M
c:
	aY = m.G1
	Fn11106(m, aY+63667, 889, aY+2201)
	a = m.M
	q = 0
d:
	m.G0 = c + 64
	return q
e:
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if w == 0 {
		q = l
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		q = l
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		q = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = l
	goto d
f:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		l = o
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		l = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	l = o
	goto e
a:
	aT = m.G1
	Fn11106(m, aT+63667, h, aT+2201)
	a = m.M
	o = 0
	goto f
m:
	h = 891
	goto a
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	aS = m.G1
	Fn11106(m, aS+63667, B, aS+2201)
	a = m.M
	o = 0
	goto f
o:
	p = aP
	B = 891
	goto g
b:
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		o = aM
		goto f
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	o = aO
	goto f
p:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto b
q:
	bz = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[221])))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if an == 0 {
		goto C
	}
	bB = m.T0[an].(func(*base.Module, int32, int32) int32)(m, b, am)
	a = m.M
	k = bB
D:
	if k != 0 {
		goto E
	}
	h = 894
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto s
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if V != 0 {
		goto q
	}
	bn = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[222])))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if Z == 0 {
		goto F
	}
	bp = m.G31
	bq = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, b, Y, bp)
	a = m.M
	aa = bq
G:
	if 0 <= aa {
		goto H
	}
	h = 892
	goto a
I:
	U = m.G1
	Fn11106(m, U+63667, 890, U+2201)
	a = m.M
	l = 0
	goto e
t:
	if j == 0 {
		goto m
	}
	O = Fn11184(m, n, j)
	a = m.M
	if O < 0 {
		aP = j
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto u
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if O == 0 {
		goto q
	}
	bf = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[222])))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if S == 0 {
		goto J
	}
	bh = m.T0[S].(func(*base.Module, int32, int32) int32)(m, b, R)
	a = m.M
	d = bh
K:
	if d == 0 {
		goto m
	}
	bj = m.G31
	if d == bj {
		goto v
	}
	bk = m.G30
	if d == bk {
		goto v
	}
	bl = m.G5
	if d != bl {
		goto L
	}
v:
	bm = m.G31
	V = base.B2i32(d == bm)
	goto r
M:
	be = m.Env.PyObject_GetAttr(m, b, J)
	a = m.M
	j = be
	goto t
N:
	if i == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
O:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	n = m.Env.PyObject_VectorcallMethod(m, a7, c+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto w
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
w:
	if n == 0 {
		goto I
	}
	a8 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[220])))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if K == 0 {
		goto M
	}
	ba = m.T0[K].(func(*base.Module, int32, int32) int32)(m, b, J)
	a = m.M
	j = ba
	goto t
k:
	if l2 != 1 {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s
	b = s
	goto h
l:
	a1 = m.G1
	a2 = Fn11177(m, l3, l1+l2<<2, c+56, c+52, l2, x, a1+63696)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if a2 < 0 {
		goto N
	}
	if l2 != 0 {
		b = i
		goto h
	}
	if i != 0 {
		b = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r + 63696
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r + 122975
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, r+122397, c+32)
	a = m.M
	goto c
A:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < D {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = D + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	goto l
J:
	bi = m.Env.PyObject_GetAttr(m, b, R)
	a = m.M
	d = bi
	goto K
L:
	T = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if T < 0 {
		aP = d
		goto o
	}
	V = T
	goto r
F:
	br = m.G31
	bs = m.Env.PyObject_SetAttr(m, b, Y, br)
	a = m.M
	aa = bs
	goto G
H:
	bt = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[223])))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ac == 0 {
		goto R
	}
	bv = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, b, ab)
	a = m.M
	e = bv
S:
	ad = 893
	if e == 0 {
		h = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
T:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = af
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	u = m.Env.PyObject_VectorcallMethod(m, by, c+56, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto i
	}
	z = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		ai = z
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah
U:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if u == 0 {
		h = ad
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al == 0 {
		aL = u
		goto p
	}
	goto b
R:
	bw = m.Env.PyObject_GetAttr(m, b, ab)
	a = m.M
	e = bw
	goto S
C:
	bC = m.Env.PyObject_GetAttr(m, b, am)
	a = m.M
	k = bC
	goto D
E:
	ao = Fn11286(m, n, k)
	a = m.M
	if !(0 <= ao) {
		p = k
		B = 894
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if ao == 0 {
		goto b
	}
	bD = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[222])))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if as == 0 {
		goto V
	}
	bF = m.T0[as].(func(*base.Module, int32, int32) int32)(m, b, ar)
	a = m.M
	f = bF
W:
	if f != 0 {
		goto X
	}
	h = 894
	goto a
V:
	bG = m.Env.PyObject_GetAttr(m, b, ar)
	a = m.M
	f = bG
	goto W
X:
	bH = m.G31
	if f == bH {
		goto y
	}
	bI = m.G30
	if f == bI {
		goto y
	}
	bJ = m.G5
	if f != bJ {
		goto Y
	}
y:
	bK = m.G31
	au = base.B2i32(f == bK)
Z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if au == 0 {
		goto b
	}
	bL = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[222])))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if ay == 0 {
		goto aa
	}
	bN = m.G30
	bO = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, b, ax, bN)
	a = m.M
	az = bO
ab:
	if 0 <= az {
		goto ac
	}
	h = 895
	goto a
Y:
	at = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= at {
		au = at
		goto Z
	}
	p = f
	B = 894
	goto g
aa:
	bP = m.G30
	bQ = m.Env.PyObject_SetAttr(m, b, ax, bP)
	a = m.M
	az = bQ
	goto ab
ac:
	bR = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[223])))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aB == 0 {
		goto ad
	}
	bT = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, b, aA)
	a = m.M
	g = bT
ae:
	aC = 896
	if g == 0 {
		h = aC
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD + 1
af:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aE
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	v = m.Env.PyObject_VectorcallMethod(m, bW, c+56, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto j
	}
	A = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		aH = A
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG
ag:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if v == 0 {
		h = aC
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto b
	}
	aL = v
	goto p
ad:
	bU = m.Env.PyObject_GetAttr(m, b, aA)
	a = m.M
	g = bU
	goto ae
}
func Fn12624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 52763
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30144
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, s+122397, b)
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
	Fn12445(m, bc+52720, 378, bc+854)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 52763
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, u+122397, b+32)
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
	t = Fn12625(m, f, g, h, i, j, k, l, n, o)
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
	bk = Fn12564(m, l3, ae, b+64, Z, b+112, l2, r, bj+52763, Z)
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
	bf = Fn12564(m, l3, ae, b+64, P, b+112, l2, r, be+52763, P)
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
func Fn12661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bQ = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[231])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 3911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122975
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, t+122397, b)
	a = m.M
b:
	a4 = m.G1
	Fn12445(m, a4+3812, 709, a4+854)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[233])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[234])))
	G = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[235])))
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
	ai = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[236])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	ar = 0
	v = Fn12434(m, o, ap, aq, ar)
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
	Fn12445(m, a1+3812, d, a1+854)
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
	P = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[232])))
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
	a8 = Fn12564(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, a7+3911, E)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 3911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122975
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, r+122397, b+32)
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
	p = Fn12434(m, bL, b+68, -2147483648, aG)
	a = m.M
	if p == aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[238])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[239])))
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
	ah = Fn12448(m, G)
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
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[238])))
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
func Fn12671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a7, b, a8, z, A, O, B, a9, ba, j, u, bb, bc, bd, v int32
	var P, c, be, Q, bf, R, bg, w, bh, bi, bj, S, T, bk, g, bl int32
	var bm, bn, bo, U, V, W, X, Y, Z, bp, bq, br, aa, bs, ab, bt int32
	var bu, h, ac, bv, bw, bx, by, ad, ae, af, ag, bz, bA, C, bB, ah int32
	var bC, ai, bD, bE, bF, bG, aj, bH, ak, bI, al, bJ, bK, i, bL, bM int32
	var bN, bO, am, an, ao, ap, bP, aq, bQ, ar, bR, bS, e, D, as, bT int32
	var at, bU, au, bV, bW, k, bX, bY, x, av, aw, ax, ay, az, aA, aB int32
	var aC, bZ, aD, b0, aE, b1, b2, f, aF, b3, aG, b4, aH, b5, b6, l int32
	var b7, b8, b9, y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, E int32
	var F, G, H, aT, aU, I, J, K, aV, n, o, aW, aX, r, s, aY int32
	var aZ, d, a0, L, a1, a2, a3, p, q, a4, a5, a6, t int32
	var ca int64
	_, _ = bd, bj
	N = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	a8 = m.G1
	ca = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == N {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 64984
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122975
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, w+122397, b)
	a = m.M
b:
	a6 = m.G1
	Fn12445(m, a6+64940, 784, a6+854)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
k:
	if g != 0 {
		goto D
	}
	d = 785
a:
	a0 = m.G1
	Fn12445(m, a0+64940, d, a0+854)
	a = m.M
	L = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a1 == L {
		t = L
		goto c
	}
	p = a1
	q = L
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		t = q
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		t = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	t = q
	goto c
E:
	bk = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	g = bk
	goto k
F:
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
	be = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[240])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if R == 0 {
		goto E
	}
	bg = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	g = bg
	goto k
i:
	if l2 != 1 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	c = v
	goto f
j:
	B = 0
	a9 = m.G1
	ba = Fn12564(m, l3, l1+l2<<2, b+64, B, b+60, l2, z, a9+64984, B)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ba < B {
		goto F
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 64984
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122975
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, u+122397, b+32)
	a = m.M
	goto b
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto j
l:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	p = c
	q = a3
	goto e
D:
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
		goto I
	}
m:
	bo = m.G31
	V = base.B2i32(g == bo)
J:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if V == 0 {
		goto K
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= Z {
		p = c
		q = Y
		goto e
	}
	a2 = Z
	goto l
g:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		d = r
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = r
	goto a
I:
	U = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= U {
		V = U
		goto J
	}
	r = 785
	s = g
	goto g
K:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[241])))
	if bq == 0 {
		goto L
	}
	br = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[242])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ab == 0 {
		goto M
	}
	bt = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	h = bt
N:
	ac = 787
	if h == 0 {
		d = ac
		goto a
	}
	bv = m.G31
	if h == bv {
		goto o
	}
	bw = m.G30
	if h == bw {
		goto o
	}
	bx = m.G5
	if h != bx {
		goto O
	}
o:
	by = m.G31
	ae = base.B2i32(h == by)
P:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if ae == 0 {
		bz = m.G23
		bA = *(*int32)(unsafe.Add(a, uint32(bz)))
		C = 0
		Fn12435(m, bA, C, C, C)
		a = m.M
		d = ac
		goto a
	}
L:
	bB = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[240])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if ai == 0 {
		goto Q
	}
	bD = m.G31
	bE = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, bD)
	a = m.M
	aj = bE
R:
	if 0 <= aj {
		goto S
	}
	d = 788
	goto a
M:
	bu = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	h = bu
	goto N
O:
	ad = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto P
	}
	r = 787
	s = h
	goto g
Q:
	bF = m.G31
	bG = m.Env.PyObject_SetAttr(m, c, ah, bF)
	a = m.M
	aj = bG
	goto R
S:
	bH = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[239])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if al == 0 {
		goto T
	}
	bJ = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	i = bJ
U:
	if i != 0 {
		goto V
	}
	d = 789
	goto a
T:
	bK = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	i = bK
	goto U
V:
	bL = m.G31
	if i == bL {
		goto q
	}
	bM = m.G30
	if i == bM {
		goto q
	}
	bN = m.G5
	if i != bN {
		goto W
	}
q:
	bO = m.G31
	an = base.B2i32(i == bO)
X:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if an != 0 {
		goto d
	}
	bP = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[232])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if ar == 0 {
		goto Y
	}
	bR = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	e = bR
Z:
	D = 790
	if e == 0 {
		d = D
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
aa:
	bT = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[243])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if au == 0 {
		goto ab
	}
	bV = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	k = bV
ac:
	if k == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	x = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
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
	if x == 0 {
		d = D
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	bZ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[232])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aE == 0 {
		goto ae
	}
	b1 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	f = b1
af:
	if f != 0 {
		goto ag
	}
	d = 791
	goto a
W:
	am = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= am {
		an = am
		goto X
	}
	r = 789
	s = i
	goto g
h:
	if o == 0 {
		d = n
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		d = n
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = n
	goto a
w:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aV
	if aV != 0 {
		n = I
		o = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	n = I
	o = K
	goto h
x:
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		n = F
		o = H
		goto h
	}
	aU = aT
	I = F
	J = G
	K = H
	goto w
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		d = D
		goto a
	}
	E = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E == 0 {
		goto ah
	}
	aU = E
	I = 790
	J = e
	K = 0
	goto w
d:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR < 1073741824 {
		a2 = aR
		goto l
	}
	p = c
	q = aQ
	goto e
Y:
	bS = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	e = bS
	goto Z
ab:
	bW = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	k = bW
	goto ac
ae:
	b2 = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	f = b2
	goto af
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
ai:
	b3 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[245])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aH == 0 {
		goto aj
	}
	b5 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	l = b5
ak:
	if l != 0 {
		goto al
	}
	F = 791
	G = f
	H = f
	goto x
aj:
	b6 = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	l = b6
	goto ak
al:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	y = m.Env.PyObject_VectorcallMethod(m, b9, b+64, int32(-2147483645), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if y == 0 {
		d = 791
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
ah:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = 790
	G = e
	H = 0
	goto x
}
func Fn12802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	bN = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[248])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 82573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30144
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, z+122397, b)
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
	Fn12714(m, bb+82566, 424, bb+2921)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 82573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30144
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, E+122397, b+32)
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[249])))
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
	Fn12714(m, aY+82566, g, aY+2921)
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
	bk = Fn12760(m, l3, V, b+56, b+72, l2, y, bj+82573)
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
	bf = Fn12760(m, l3, V, b+56, b+72, l2, y, be+82573)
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
	bx = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[250])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[251])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[252])))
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
	q = Fn12713(m, v, aI, aH)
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
	au = Fn12720(m, R)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[253])))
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
func Fn13418(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn13416(m, l0)
	return a
}
func Fn13543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bl, b, d, R, S, g, T, U, V, K, L, W, N, X, Y int32
	var bm, bn, bo, bp, w, Z, x, aa, y, z, ab, bq, O, br, r, ac int32
	var A, bs, bt, bu, B, ad, ae, C, af, ag, ah, ai, bv, bw, bx, aj int32
	var i, by, ak, bz, al, bA, bB, e, am, an, ao, bC, ap, bD, aq, bE int32
	var bF, h, f, ar, as, at, bG, bH, D, k, au, av, aw, ax, bI, ay int32
	var P, bJ, az, aA, l, s, t, aB, aC, c, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, bK, bL, E, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, p, u, v, aY, aZ, F, G, a0, a1, n, a2, a3, a4, a5 int32
	var a6, bM, Q, H, a7, j, I, a8, a9, J, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, o int32
	_ = bu
	q = 0
	bl = m.G0
	b = bl - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == q {
		o = q
		goto a
	}
	R = 2
	if R < l2 {
		goto D
	}
	S = R
E:
	g = m.Env.PyTuple_FromArray(m, l1+8, S+-2)
	a = m.M
	if g != 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		o = q
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U == 0 {
		bg = q
		goto l
	}
	o = q
a:
	m.G0 = b + 48
	return o
d:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bk = m.G1
	Fn13446(m, bk+90364, 246, bk+2762)
	a = m.M
	o = 0
	goto a
G:
	bh = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
l:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = bg
	goto a
F:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	if l3 == V {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K <= -1 {
		goto b
	}
	if K == 0 {
		goto n
	}
	if uint32(l2) < 2 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	Y = 0
	bm = m.G1
	bn = Fn13492(m, l3, l1+l2<<2, b+36, d, b+24, Y, K, bm+90400, 1)
	a = m.M
	if bn < Y {
		goto J
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = bo
	z = bp
K:
	ab = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[254])))
	O = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[255])))
	br = *(*int32)(unsafe.Add(a, uint32(O)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, O, br)
	a = m.M
	if r == 0 {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		i = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	i = r
p:
	by = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[256])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if al == 0 {
		goto M
	}
	bA = m.T0[al].(func(*base.Module, int32, int32) int32)(m, i, ak)
	a = m.M
	e = bA
N:
	if e != 0 {
		goto O
	}
	am = 0
	p = i
	u = am
	v = am
e:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if v == 0 {
		n = u
		goto f
	}
	F = u
	G = v
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		n = F
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		n = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = F
f:
	if n == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	a4 = m.G1
	Fn13446(m, a4+90364, 251, a4+2762)
	a = m.M
	j = 0
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		o = j
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		o = j
		goto a
	}
	bg = j
	goto l
D:
	S = l2
	goto E
s:
	if 1073741823 < Q {
		j = H
		goto c
	}
	a7 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		j = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = H
	goto c
Q:
	a6 = m.G1
	Fn13446(m, a6+90364, 252, a6+2762)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = bM
	H = 0
	goto s
t:
	a5 = m.G1
	Fn13446(m, a5+90364, 251, a5+2762)
	a = m.M
	j = 0
	goto c
L:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto R
	}
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, ai, bw)
	a = m.M
	if bx == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	aj = Fn13448(m, O)
	a = m.M
	if aj == 0 {
		goto t
	}
	i = aj
	goto p
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah < 1073741824 {
		goto G
	}
	goto d
J:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 90400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30144
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, A+122397, b)
	a = m.M
	goto b
n:
	if l2 < 2 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	y = x
	z = w
	goto K
M:
	bB = m.Env.PyObject_GetAttr(m, i, ak)
	a = m.M
	e = bB
	goto N
O:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bC = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[257])))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aq == 0 {
		goto U
	}
	bE = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, z, ap)
	a = m.M
	h = bE
V:
	if h != 0 {
		goto W
	}
	F = 0
	G = e
	goto P
U:
	bF = m.Env.PyObject_GetAttr(m, z, ap)
	a = m.M
	h = bF
	goto V
W:
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f == 0 {
		p = h
		u = 0
		v = e
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
X:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G43
	if bG != bH {
		goto aa
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
ab:
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	bI = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[258])))
	if ay == 0 {
		goto ad
	}
	aA = b + 36
	l = ay
	s = D
	t = k
	aB = 1
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
af:
	c = m.Env.PyObject_Vectorcall(m, s, aA, aB, l)
	a = m.M
	if t == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if c != 0 {
		goto ag
	}
	aN = m.G1
	Fn13446(m, aN+90364, 251, aN+2762)
	a = m.M
	j = 0
	goto c
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	p = h
	u = f
	v = D
	goto e
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	bJ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[258])))
	if az == P {
		p = h
		u = f
		v = e
		goto e
	}
	aA = b + 40
	l = az
	s = e
	t = P
	aB = -2147483648
	goto ae
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
ah:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	E = m.Env.PyObject_VectorcallMethod(m, bL, b+36, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if E == 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aU <= 1073741823) {
		j = c
		goto c
	}
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	Q = aV
	H = c
	goto s
}
