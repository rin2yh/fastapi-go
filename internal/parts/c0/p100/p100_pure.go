//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p99"
	"unsafe"
)

func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 36852
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, t+98279, b)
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
	Fn393(m, a8+36833, 1826, a8+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 36852
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24710
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, A+98279, b+32)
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
	bh = Fn529(m, l3, W, b+64, I, b+56, l2, s, bg+36852, I)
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
	bc = Fn529(m, l3, W, b+64, F, b+56, l2, s, bb+36852, F)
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
	Fn393(m, aU+36833, e, aU+1936)
	a = m.M
	g = 0
	goto b
o:
	if ak == 0 {
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if bs != 0 {
		bt = Fn539(m, d, u)
		a = m.M
		h = bt
		goto p
	}
V:
	bu = Fn540(m, d, u)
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
	f = Fn404(m, p, aG, aH)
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
	ax = Fn415(m, O)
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
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 62569
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+98279, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn393(m, a5+62462, 4268, a5+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 62569
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+98279, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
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
	if d != 0 {
		goto N
	}
	l = 4302
	n = c
a:
	aQ = m.G1
	Fn393(m, aQ+62462, l, aQ+1936)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn529(m, l3, Z, b+64, P, b+80, l2, x, bc+62569, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn529(m, l3, Z, b+64, K, b+80, l2, x, a7+62569, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4302
	n = c
	goto a
v:
	an = Fn415(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4302
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4302
	k = c
	goto c
ab:
	i = d
	j = 4303
	k = d
	goto c
K:
	W = 4302
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[14])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4303
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 47597
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+98279, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn393(m, a5+47544, 4305, a5+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 47597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+98279, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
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
	if d != 0 {
		goto N
	}
	l = 4337
	n = c
a:
	aQ = m.G1
	Fn393(m, aQ+47544, l, aQ+1936)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn529(m, l3, Z, b+64, P, b+80, l2, x, bc+47597, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn529(m, l3, Z, b+64, K, b+80, l2, x, a7+47597, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4337
	n = c
	goto a
v:
	an = Fn415(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4337
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4337
	k = c
	goto c
ab:
	i = d
	j = 4338
	k = d
	goto c
K:
	W = 4337
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[15])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4338
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 70717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+98279, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn393(m, a5+70667, 4821, a5+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 70717
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+98279, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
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
	if d != 0 {
		goto N
	}
	l = 4845
	n = c
a:
	aQ = m.G1
	Fn393(m, aQ+70667, l, aQ+1936)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn529(m, l3, Z, b+64, P, b+80, l2, x, bc+70717, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn529(m, l3, Z, b+64, K, b+80, l2, x, a7+70717, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4845
	n = c
	goto a
v:
	an = Fn415(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4845
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4845
	k = c
	goto c
ab:
	i = d
	j = 4846
	k = d
	goto c
K:
	W = 4845
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[16])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4846
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 31230
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+98279, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn393(m, a5+31181, 4867, a5+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 31230
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+98279, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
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
	if d != 0 {
		goto N
	}
	l = 4891
	n = c
a:
	aQ = m.G1
	Fn393(m, aQ+31181, l, aQ+1936)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn529(m, l3, Z, b+64, P, b+80, l2, x, bc+31230, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn529(m, l3, Z, b+64, K, b+80, l2, x, a7+31230, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4891
	n = c
	goto a
v:
	an = Fn415(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4891
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4891
	k = c
	goto c
ab:
	i = d
	j = 4892
	k = d
	goto c
K:
	W = 4891
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[17])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4892
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 29559
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+98279, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn393(m, a5+29509, 4894, a5+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 29559
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+98279, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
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
	if d != 0 {
		goto N
	}
	l = 4918
	n = c
a:
	aQ = m.G1
	Fn393(m, aQ+29509, l, aQ+1936)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn529(m, l3, Z, b+64, P, b+80, l2, x, bc+29559, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn529(m, l3, Z, b+64, K, b+80, l2, x, a7+29559, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4918
	n = c
	goto a
v:
	an = Fn415(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4918
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4918
	k = c
	goto c
ab:
	i = d
	j = 4919
	k = d
	goto c
K:
	W = 4918
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[18])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4919
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 3759
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+98279, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn393(m, a5+3717, 4921, a5+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 3759
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+98279, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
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
	if d != 0 {
		goto N
	}
	l = 4945
	n = c
a:
	aQ = m.G1
	Fn393(m, aQ+3717, l, aQ+1936)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn529(m, l3, Z, b+64, P, b+80, l2, x, bc+3759, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn529(m, l3, Z, b+64, K, b+80, l2, x, a7+3759, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4945
	n = c
	goto a
v:
	an = Fn415(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4945
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4945
	k = c
	goto c
ab:
	i = d
	j = 4946
	k = d
	goto c
K:
	W = 4945
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[19])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4946
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 54628
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+98279, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn393(m, a5+54582, 4948, a5+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 54628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+98279, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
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
	if d != 0 {
		goto N
	}
	l = 4962
	n = c
a:
	aQ = m.G1
	Fn393(m, aQ+54582, l, aQ+1936)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn529(m, l3, Z, b+64, P, b+80, l2, x, bc+54628, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn529(m, l3, Z, b+64, K, b+80, l2, x, a7+54628, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4962
	n = c
	goto a
v:
	an = Fn415(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4962
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4962
	k = c
	goto c
ab:
	i = d
	j = 4963
	k = d
	goto c
K:
	W = 4962
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[20])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4963
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 42563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+98279, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn393(m, a5+42521, 4965, a5+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 42563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+98279, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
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
	if d != 0 {
		goto N
	}
	l = 4989
	n = c
a:
	aQ = m.G1
	Fn393(m, aQ+42521, l, aQ+1936)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn529(m, l3, Z, b+64, P, b+80, l2, x, bc+42563, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn529(m, l3, Z, b+64, K, b+80, l2, x, a7+42563, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4989
	n = c
	goto a
v:
	an = Fn415(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4989
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4989
	k = c
	goto c
ab:
	i = d
	j = 4990
	k = d
	goto c
K:
	W = 4989
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[21])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4990
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn1224(m, bm+82947, 178, bm+2295)
	a = m.M
	p = l
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 82979
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 98896
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+98279, b+32)
	a = m.M
	goto b
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = bh
	goto c
E:
	bo = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[22])))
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
	bq = Fn1319(m, l3, l1+l2<<2, b+64, c, b+60, ab, P, bp+82979, 1)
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
	m.Env.PyErr_SetString(m, bw, bu+46286)
	a = m.M
	d = 180
a:
	a9 = m.G1
	Fn1224(m, a9+82947, d, a9+2295)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 82979
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 98896
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+98279, b)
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
	B = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[23])))
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[24])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[25])))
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
	bI = m.Env.Py_EnterRecursiveCall(m, bH+15237)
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
	m.Env.PyErr_SetString(m, bM, bK+46857)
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
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[26])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[27])))
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[28])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[26])))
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
	aN = Fn1229(m, T)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	D = 182
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	t = Fn1212(m, b3, b+68, -2147483647)
	a = m.M
	if t == aW {
		d = D
		goto a
	}
	aX = 0
	Fn1262(m, t, aX, aX)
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
func Fn1824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[30])))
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
	Fn1639(m, bV+24205, bR, bV+787)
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
	aw = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[30])))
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
	aB = Fn1826(m, o, B)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[30])))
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
	ak = cp + 46917
	al = 481
	am = i
	an = h
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	cI = m.G1
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, cI+63452, f)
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
	co = Fn1661(m, aW, cn)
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
	ak = cr + 46917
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
	by = ct + 46917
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
		by = cy + 62453
		bz = 489
		goto v
	}
	bo = 489
	l = Fn1827(m, bn, c, e)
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
func Fn2451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a9, b, j, N, ba, O, X, P, Y, Q, bb, bc, Z, bd, k int32
	var aa, l, ab, n, ac, o, ad, be, p, ae, q, af, bf, r, ag, s int32
	var bg, R, bh, S, bi, bj, bk, bl, t, bm, bn, bo, ah, u, bp, bq int32
	var br, v, ai, bs, bt, bu, bv, bw, w, aj, ak, x, al, am, y, an int32
	var ao, z, ap, aq, A, ar, as, B, at, au, C, av, aw, ax, ay, D int32
	var T, U, az, bx, aA, aB, d, by, bz, aC, aD, aE, aF, c, aG, aH int32
	var aI, aJ, aK, aL, aM, bA, g, bB, bC, bD, bE, bF, E, aN, aO, h int32
	var aP, aQ, aR, aS, aT, aU, e, F, aV, aW, G, aX, aY, H, aZ, a0 int32
	var I, a1, a2, J, a3, a4, K, a5, a6, L, a7, a8, i int32
	var V, bG, bH, bI, bJ, f int64
	_, _, _, _, _ = bl, bo, br, bw, by
	W = 0
	a9 = m.G0
	b = a9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	j = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	if l3 == W {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 71485
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 24710
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, t+98279, b+16)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if A == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if B == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if C == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	ax = m.G1
	Fn1958(m, ax+71451, 1520, ax+1003)
	a = m.M
	i = 0
c:
	m.G0 = b + 160
	return i
A:
	ay = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[36])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	U = *(*int32)(unsafe.Add(a, uint32(b)+128))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[37])))
	if az < 1 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bx != 48 {
		goto v
	}
	aA = m.G1
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[37]))) = aB
	d = *(*int32)(unsafe.Add(a, uint32(aA+787972+aB<<2)+uint32(_consts[38])))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	by = m.Env.PyObject_Init(m, d, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aG {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aG + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aH {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aH + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aL + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
I:
	bA = m.G2
	g = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	E = Fn2282(m, bB, bA+1083, bC, c, bD, bE, bF)
	a = m.M
	if E == 0 {
		h = c
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		e = E
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO == 0 {
		aT = E
		aU = c
		goto w
	}
	e = E
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if K == 0 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if L == 0 {
		i = e
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		i = e
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = e
	goto c
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v != 0 {
		goto A
	}
	ai = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 71485
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, ai+90986, b+48)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 71485
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+98279, b+64)
	a = m.M
	goto a
s:
	if l2 != 2 {
		goto z
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 71485
	bi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, S+90986, b)
	a = m.M
	goto a
t:
	Q = 0
	bb = m.G1
	bc = Fn2256(m, l3, l1+l2<<2, b+96, Q, b+128, l2, N, bb+71485, Q)
	a = m.M
	if bc < Q {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z != 0 {
		l = Z
		goto J
	}
	bd = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[44])))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	l = k
J:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ab != 0 {
		o = ab
		goto L
	}
	n = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	o = n
L:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ad != 0 {
		q = ad
		goto N
	}
	be = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[44])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	q = p
N:
	af = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if af != 0 {
		s = af
		goto P
	}
	bf = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[44])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	s = r
P:
	if 2 <= uint32(l2) {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if bg == 0 {
		ah = l2
		goto x
	}
	R = l2 + 1
	if R == 2 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+128+R<<2)))
	if bh != 0 {
		goto r
	}
	ah = R
	goto x
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	goto t
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	goto u
w:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	e = aT
	goto d
k:
	aP = m.G1
	Fn1958(m, aP+71451, 1520, aP+1003)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		e = 0
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	aS = 0
	if aR != 0 {
		e = aS
		goto d
	}
	aT = aS
	aU = h
	goto w
v:
	bz = *(*int32)(unsafe.Add(a, uint32(D)+152))
	aC = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if aC != 0 {
		c = aC
		goto B
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		h = aD
		goto k
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	h = aF
	goto k
}
func Fn2756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	b1 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[46])))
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
	bm = Fn2696(m, l3, l1+l2<<2, b+56, 0, b+72, ad, J, bl+46637, ae)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 46637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24710
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, G+98279, b+32)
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
	Fn2586(m, bi+46547, 228, bi+1061)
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
	am = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[47])))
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
	Fn2564(m, j)
	a = m.M
	Fn2564(m, k)
	a = m.M
	Fn2564(m, l)
	a = m.M
	a4 = m.G1
	Fn2586(m, a4+46547, n, a4+1061)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 46637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24710
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, z+98279, b)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[47])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[48])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[49])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[50])))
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
	bT = m.Env.Py_EnterRecursiveCall(m, bS+15237)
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
	m.Env.PyErr_SetString(m, bX, bV+46857)
	a = m.M
	j = d
	k = S
	l = h
	n = o
	goto a
}
func Fn2762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b6 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 50737
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+98279, b)
	a = m.M
b:
	a1 = m.G1
	Fn2586(m, a1+50689, 278, a1+1061)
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
	Fn2586(m, aX+50689, d, aX+1061)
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
	W = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[53])))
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
	Fn2620(m, bo, V, V)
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[52])))
	if bb == 0 {
		goto m
	}
	bc = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[62])))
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
	a6 = Fn2696(m, l3, l1+l2<<2, b+64, F, b+60, l2, D, a5+50737, F)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 50737
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+98279, b+32)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[54])))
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
	y = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[55])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[56])))
	if af < 1 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if by != 16 {
		goto s
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[56]))) = ah
	r = *(*int32)(unsafe.Add(a, uint32(ag+794388+ah<<2)+1320))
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
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	g = Fn2748(m, bC, bB+1425, bD, j, bE, bF, bG)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = m.G25
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bK == bJ {
		goto S
	}
	at = 51657
T:
	m.Env.PyErr_SetString(m, bM, as+at)
	a = m.M
	goto l
R:
	bN = m.G5
	G = 0
	bO = Fn2606(m, g, bN, b+64, G)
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
	aD = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[62])))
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
	Fn2586(m, au+28590, z, au+1061)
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
	at = 51685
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
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[64])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[65])))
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
func Fn4060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, bi, b, Y, Z, h, aa, I, J, ab, K, ac, L, ad, ae, af int32
	var bj, bk, ag, ah, N, O, bl, P, Q, q, r, bm, bn, bo, bp, ai int32
	var R, aj, S, ak, T, al, z, bq, br, bs, bt, am, U, V, i, bu int32
	var an, bv, bw, f, bx, ao, by, ap, bz, bA, e, aq, ar, j, as, at int32
	var au, c, av, aw, d, bB, ax, bC, ay, bD, bE, n, bF, bG, bH, az int32
	var aA, bI, aB, W, bJ, bK, aC, bL, bM, bN, bO, aD, A, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, g, k, l, aR, aS, t int32
	var u, aT, aU, o, p, aV, aW, aX, aY, aZ, X, a0, v, w, a1, a2 int32
	var s, B, a3, a4, C, a5, a6, a7, a8, x, D, bP, bQ, bR, E, a9 int32
	var ba, F, bb, bc, G, bd, be, bf, bg, bh, y int32
	var bS, bT int64
	_, _ = bs, bR
	H = 0
	bi = m.G0
	b = bi - 96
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
	bS = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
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
	bj = m.G1
	bk = Fn3958(m, l3, l1+l2<<2, b+64, b+80, af, I, bj+31923)
	a = m.M
	if bk < 0 {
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
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if bl == 0 {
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
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if bm == 0 {
		x = q
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bn != 0 {
		goto Q
	}
	x = q + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 31923
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, D+98279, b+32)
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
	Fn3792(m, bh+31822, 933, bh+969)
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
	bt = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[68])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if an == 0 {
		goto T
	}
	bv = m.T0[an].(func(*base.Module, int32, int32) int32)(m, i, am)
	a = m.M
	f = bv
U:
	if f == 0 {
		goto f
	}
	bx = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[69])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ap == 0 {
		goto V
	}
	bz = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	e = bz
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
	Fn3792(m, aZ+31822, 934, aZ+969)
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
	bo = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bo == 0 {
		goto R
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bp == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 31923
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24710
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, z+98279, b)
	a = m.M
	goto e
T:
	bw = m.Env.PyObject_GetAttr(m, i, am)
	a = m.M
	f = bw
	goto U
V:
	bA = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	e = bA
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
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[70])))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ay == 0 {
		goto ae
	}
	bD = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, i, ax)
	a = m.M
	n = bD
af:
	if n != 0 {
		goto ag
	}
	g = d
	k = 0
	l = c
	goto a
ae:
	bE = m.Env.PyObject_GetAttr(m, i, ax)
	a = m.M
	n = bE
	goto af
ag:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[71])))
	bH = m.Env.PyDict_SetItem(m, d, bG, n)
	a = m.M
	if bH < 0 {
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
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+64))
	if aB == 0 {
		goto ah
	}
	W = 0
	bJ = m.G1
	bK = m.Env.Py_EnterRecursiveCall(m, bJ+15237)
	a = m.M
	if bK != 0 {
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
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL != 0 {
		g = d
		k = W
		l = c
		goto a
	}
	bM = m.G1
	bN = m.G12
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+46857)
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
func Fn4309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bX = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 53950
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 98896
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+98279, c)
	a = m.M
c:
	aY = m.G1
	Fn4117(m, aY+53921, 889, aY+1880)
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
	Fn4117(m, aT+53921, h, aT+1880)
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
	Fn4117(m, aS+53921, B, aS+1880)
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
	am = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[75])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[76])))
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
	Fn4117(m, U+53921, 890, U+1880)
	a = m.M
	l = 0
	goto e
t:
	if j == 0 {
		goto m
	}
	O = Fn4195(m, n, j)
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
	R = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[76])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[73])))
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
	J = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[74])))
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
	a2 = Fn4188(m, l3, l1+l2<<2, c+56, c+52, l2, x, a1+53950)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r + 53950
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r + 98896
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, r+98279, c+32)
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
	ab = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[77])))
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
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[78])))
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
	ao = Fn4297(m, n, k)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[76])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[76])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[77])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[79])))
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
func Fn5635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 44904
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24710
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, s+98279, b)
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
	Fn5456(m, bc+44861, 378, bc+939)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 44904
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, u+98279, b+32)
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
	t = Fn5636(m, f, g, h, i, j, k, l, n, o)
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
	bk = Fn5575(m, l3, ae, b+64, Z, b+112, l2, r, bj+44904, Z)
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
	bf = Fn5575(m, l3, ae, b+64, P, b+112, l2, r, be+44904, P)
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
func Fn5809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, be, b, V, G, H, W, I, X, bf, bg, Y, bh, Z, bi, aa int32
	var J, ab, bj, t, ac, K, bk, u, bl, bm, bn, v, ad, ae, w, af int32
	var L, N, ag, bo, ah, bp, ai, aj, bq, x, ak, O, P, al, br, bs int32
	var Q, bt, p, am, o, bu, an, ao, ap, bv, bw, bx, y, aq, ar, z int32
	var as, at, au, av, by, bz, bA, aw, f, bB, ax, bC, ay, bD, bE, c int32
	var az, aA, aB, bF, R, bG, q, aC, aD, bH, bI, bJ, aE, g, bK, aF int32
	var bL, aG, bM, bN, d, aH, aI, bO, bP, S, T, aJ, aK, aL, aM, h int32
	var e, aN, aO, bQ, n, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, A int32
	var aZ, a0, B, U, a1, a2, i, k, j, a3, a4, a5, a6, l, a7, r int32
	var C, a8, a9, D, ba, bb, E, bc, bd, s int32
	var bR, bS int64
	_, _, _ = bn, bu, bx
	F = 0
	be = m.G0
	b = be - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	V = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	if l3 == F {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68524
	bu = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	an = o + 5792
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 1 {
		goto G
	}
	ao = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	if l2 < 1 {
		goto I
	}
	ap = o + 24710
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, o+98279, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	au = m.G1
	Fn5725(m, au+68517, 384, au+2436)
	a = m.M
	s = 0
d:
	m.G0 = b + 112
	return s
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		s = r
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		s = r
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		s = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = r
	goto d
a:
	a7 = m.G1
	Fn5725(m, a7+68517, l, a7+2436)
	a = m.M
	r = 0
	goto p
j:
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[90])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ay == 0 {
		goto K
	}
	bD = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	c = bD
L:
	if c != 0 {
		goto M
	}
	B = f
	U = 395
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	if c == 0 {
		l = U
		goto a
	}
	i = 0
	k = c
	j = U
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if i == 0 {
		l = j
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		l = j
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		l = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	goto a
O:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto s
	}
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, av, bz)
	a = m.M
	if bA != 0 {
		goto P
	}
	l = 395
	goto a
k:
	al = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[88])))
	Q = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[89])))
	bt = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bs, Q, bt)
	a = m.M
	if p == 0 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		f = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	f = p
	goto j
m:
	switch l2 + -1 {
	case 0:
		L = F
		goto t
	case 1:
		goto Q
	default:
		goto D
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
n:
	bf = m.G1
	bg = Fn5771(m, l3, l1+l2<<2, b+80, b+64, l2, G, bf+68524)
	a = m.M
	if bg < 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y != 0 {
		J = Y
		goto R
	}
	bh = m.G30
	Z = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Z {
		goto S
	}
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(bi))) = Z + 1
S:
	aa = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	J = aa
R:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		K = ab
		goto T
	}
	bj = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[87])))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	K = t
T:
	if l2 != 0 {
		O = J
		P = K
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk != 0 {
		O = J
		P = K
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 68524
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, u+98279, b+32)
	a = m.M
	goto e
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto n
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto o
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	if L != 0 {
		aj = L
		goto Y
	}
	bo = m.G30
	ah = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ah {
		goto Z
	}
	bp = m.G30
	*(*int32)(unsafe.Add(a, uint32(bp))) = ah + 1
Z:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aj = ai
Y:
	bq = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[87])))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	O = aj
	P = x
	goto k
Q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	L = w
	goto t
E:
	an = o + 6863
	goto F
G:
	ao = 1
	goto H
I:
	ap = o + 98896
	goto J
s:
	aw = Fn5731(m, Q)
	a = m.M
	if aw != 0 {
		f = aw
		goto j
	}
	l = 395
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
K:
	bE = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	c = bE
	goto L
M:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aB = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[88])))
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[89])))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bF, R, bG)
	a = m.M
	if q == 0 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		g = q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
	g = q
v:
	bK = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[91])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aG == 0 {
		goto ad
	}
	bM = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, g, aF)
	a = m.M
	d = bM
ae:
	if d != 0 {
		goto af
	}
	B = g
	U = 396
	goto N
w:
	i = 0
	k = c
	j = 396
	goto b
ac:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ag
	}
	bH = m.G11
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, aD, bI)
	a = m.M
	if bJ == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aE = Fn5731(m, R)
	a = m.M
	if aE == 0 {
		goto w
	}
	g = aE
	goto v
ad:
	bN = m.Env.PyObject_GetAttr(m, g, aF)
	a = m.M
	d = bN
	goto ae
af:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G43
	if bO == bP {
		goto ah
	}
	h = c
	e = 0
	aN = b + 80 | 4
	aO = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bQ = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[92])))
	if n == 0 {
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
ak:
	aQ = m.Env.PyObject_Vectorcall(m, h, aN, aO, n)
	a = m.M
	if e == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if aQ != 0 {
		r = aQ
		goto p
	}
	l = 395
	goto a
ah:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ + 1
al:
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aK + 1
am:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	h = S
	e = T
	aN = b + 80
	aO = 2
	goto ai
aj:
	A = 395
	if e == 0 {
		i = d
		k = h
		j = A
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		i = d
		k = h
		j = A
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		i = d
		k = h
		j = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
	k = h
	j = A
	goto b
}
func Fn7428(m *base.Module) int32 {
	a := m.M
	var az, b, j, aA, aB, aC, B, C, aD, D, f, aE, aF, aG, aH, E int32
	var k, aI, aJ, aK, aL, F, G, aM, H, s, aN, aO, I, l, aP, aQ int32
	var aR, aS, J, n, aT, aU, aV, aW, K, g, aX, aY, aZ, a0, a1, L int32
	var N, a2, O, e, a3, a4, a5, a6, a7, a8, P, h, a9, ba, bb, bc int32
	var bd, Q, R, be, S, T, bf, U, o, bg, bh, bi, V, d, bj, bk int32
	var bl, bm, bn, bo, bp, W, c, bq, br, bs, bt, bu, bv, bw, bx, X int32
	var t, by, Y, u, bz, bA, Z, v, bB, bC, aa, w, bD, bE, ab, x int32
	var bF, bG, ac, y, bH, bI, ad, ae, bJ, af, p, bK, bL, ag, i, bM int32
	var bN, bO, bP, bQ, ah, bR, bS, ai, aj, bT, ak, z, bU, bV, al, bW int32
	var bX, am, q, an, bY, bZ, ao, A, ap, r, aq, b0, ar, as, b1, at int32
	var au, b2, av, b3, aw, b4, ax, ay int32
	var b5, b6, b7, b8, b9, ca int64
	az = m.G0
	b = az - 32
	m.G0 = b
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	b5 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = b5
	B = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[98]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	b6 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	E = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	F = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[105]))) = H
	if H == 0 {
		goto a
	}
	s = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	J = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113]))) = J
	if J == 0 {
		goto a
	}
	n = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	K = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117]))) = K
	if K == 0 {
		goto a
	}
	g = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	L = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[124]))) = O
	if O == 0 {
		goto a
	}
	e = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	P = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = P
	if P == 0 {
		goto a
	}
	h = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	Q = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[130]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[132]))) = U
	if U == 0 {
		goto a
	}
	o = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	V = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134]))) = V
	if V == 0 {
		goto a
	}
	d = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	W = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135]))) = W
	if W == 0 {
		goto a
	}
	c = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bx
	X = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	b7 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	Y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139]))) = Y
	if Y == 0 {
		goto a
	}
	u = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145]))) = aa
	if aa == 0 {
		goto a
	}
	w = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[148]))) = ab
	if ab == 0 {
		goto a
	}
	x = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[151]))) = ac
	if ac == 0 {
		goto a
	}
	y = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[153]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[155]))) = af
	if af == 0 {
		goto a
	}
	p = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	b8 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	ag = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156]))) = ag
	if ag == 0 {
		goto a
	}
	i = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ
	ah = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))) = ah
	if ah == 0 {
		goto a
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	bS = m.G1
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[163]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[164]))) = ak
	if ak == 0 {
		goto a
	}
	z = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	al = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[167]))) = al
	if al == 0 {
		goto a
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bW
	bX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bX
	am = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	an = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[169]))) = an
	if an == 0 {
		goto a
	}
	bY = m.G30
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	bZ = m.G1
	ao = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[170]))) = ao
	if ao == 0 {
		goto a
	}
	A = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	ap = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	aq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	ar = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[174]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[176]))) = at
	if at == 0 {
		goto a
	}
	au = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	av = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[178]))) = av
	if av == 0 {
		goto a
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	aw = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	ax = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[179]))) = ax
	if ax != 0 {
		ay = 0
		goto b
	}
a:
	ay = -1
b:
	m.G0 = b + 32
	return ay
}
func Fn7597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, af, be, u, ag, J, ah, K, ai, L, bf, bg, N, aj, O int32
	var ak, v, bh, bi, bj, P, bk, bl, al, Q, R, am, bm, an, ao, S int32
	var k, l, bn, bo, bp, bq, ap, aq, ar, f, br, T, i, bs, as, U int32
	var at, V, au, bt, w, c, d, W, bu, av, x, X, bv, bw, bx, aw int32
	var ax, by, bz, g, bA, ay, y, az, aA, aB, aC, aD, aE, n, bB, j int32
	var h, bC, aF, bD, bE, bF, bG, bH, Y, aG, Z, aH, bI, aI, aa, aJ int32
	var bJ, bK, ab, bL, z, aK, A, aL, aM, aN, B, aO, aP, aQ, aR, aS int32
	var aT, ac, bM, aU, C, ad, bN, aV, D, aW, aX, aY, aZ, o, p, a0 int32
	var a1, bO, bP, a2, a3, bQ, bR, ae, bS, q, r, bT, e, E, a4, a5 int32
	var F, a6, a7, s, G, bU, bV, bW, H, a8, a9, I, ba, bb, bc, t int32
	var bX int64
	_, _ = bj, bW
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bX = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	if l3 == 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto t
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto u
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 66261
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+98279, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bc = m.G1
	Fn7465(m, bc+66257, 73, bc+1473)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 66261
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24710
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, G+98279, b+32)
	a = m.M
	goto c
D:
	s = k + 2
	goto a
E:
	s = k + 3
	goto a
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)+92))
	T = br
F:
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	if i == 0 {
		goto G
	}
	bs = m.G5
	if i != bs {
		goto H
	}
G:
	as = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if as != 0 {
		T = as
		goto F
	}
	U = 0
	w = U
	c = U
	d = U
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	av = b + 64 | 4
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[183])))
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[184])))
	if X != bv {
		goto J
	}
	aw = 24
K:
	ax = *(*int32)(unsafe.Add(a, uint32(x+aw)))
	if ax == 0 {
		goto v
	}
	by = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, av, -2147483645, 0)
	a = m.M
	g = by
L:
	bA = m.G1
	if g == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = w
	if y == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d == 0 {
		e = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		e = g
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		e = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = g
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		t = e
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		t = e
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		t = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = e
	goto e
w:
	al = (2 - l2) & 3
	if al == 0 {
		S = l2
		goto N
	}
	Q = l2
	R = b + 56 + l2<<2
	am = al
O:
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if bm == 0 {
		s = Q
		goto a
	}
	an = Q + 1
	ao = am + -1
	if ao != 0 {
		Q = an
		R = R + 4
		am = ao
		goto O
	}
	S = an
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = S
	l = b + 56 + S<<2
P:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if bn == 0 {
		s = k
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bo != 0 {
		goto Q
	}
	s = k + 1
	goto a
A:
	P = 0
	bk = m.G1
	bl = Fn7598(m, l3, ag, b+64, P, b+56, l2, u, bk+66261, P)
	a = m.M
	if bl < P {
		goto c
	}
	goto w
t:
	if l2 != 2 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto f
u:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = 0
	bf = m.G1
	bg = Fn7598(m, l3, ag, b+64, L, b+56, l2, u, bf+66261, L)
	a = m.M
	if bg < L {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
B:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto u
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bp == 0 {
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bq == 0 {
		goto E
	}
	ap = k + 4
	if ap != 2 {
		k = ap
		l = l + 16
		goto P
	}
	goto f
H:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
V:
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
W:
	bt = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	w = i
	c = V
	d = bt
	goto I
v:
	bz = m.Env.PyObject_VectorcallDict(m, x, av, int32(-2147483645), int32(0))
	a = m.M
	g = bz
	goto L
J:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if bw&8 == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(X)+28))
	aw = bx
	goto K
M:
	n = *(*int32)(unsafe.Add(a, uint32(f)+88))
	bB = m.G58
	if n == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bB)))
	if j != h {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	A = n
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+92))
	B = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = w
	if B == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	aU = b + 64 | 4
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[183])))
	ad = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[184])))
	if ad != bN {
		goto Z
	}
	a2 = 24
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(C+a2)))
	if a3 == 0 {
		goto x
	}
	bQ = m.T0[a3].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, aU, -2147483645, 0)
	a = m.M
	ae = bQ
ab:
	bS = m.G1
	if ae != 0 {
		e = ae
		goto b
	}
	q = bS + 1473
	r = 84
h:
	bT = m.G1
	Fn7465(m, bT+66257, r, q)
	a = m.M
	e = 0
	goto b
x:
	bR = m.Env.PyObject_VectorcallDict(m, C, aU, int32(-2147483645), int32(0))
	a = m.M
	ae = bR
	goto ab
Z:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if bO&8 == 0 {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	a2 = bP
	goto aa
g:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+92))
	D = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = w
	if D == 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto s
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if g != 0 {
		goto ac
	}
	o = 81
ad:
	if g != 0 {
		goto ae
	}
	p = bA + 1473
af:
	if d == 0 {
		q = p
		r = o
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		q = p
		r = o
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		q = p
		r = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = p
	r = o
	goto h
X:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bC)+84))
	if aF&67108864 == 0 {
		goto ag
	}
	bD = Fn7599(m, j, h)
	a = m.M
	ab = bD
y:
	if ab == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+88))
	z = bL
z:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = aK
	if z == aK {
		goto n
	}
	A = z
	goto Y
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if -1 < bF {
		goto i
	}
	if -1 < aF {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bG&1073741824 == 0 {
		goto i
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if bH&64 == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Y == 0 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aG < 1 {
		goto g
	}
	Z = Y + 16
	aH = aG
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bI == h {
		z = n
		goto z
	}
	aI = aH + -1
	if aI == 0 {
		goto g
	}
	Z = Z + 4
	aH = aI
	goto ai
i:
	bK = m.Env.PyErr_GivenExceptionMatches(m, j, h)
	a = m.M
	ab = bK
	goto y
ah:
	aa = j
aj:
	if aa == 0 {
		goto ak
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aJ != h {
		aa = aJ
		goto aj
	}
	z = n
	goto z
ak:
	bJ = m.G14
	ab = base.B2i32(h == bJ)
	goto y
ac:
	o = 0
	goto ad
ae:
	p = 0
	goto af
}
func Fn7690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aW, b, aX, C, D, N, E, aY, aZ, g, u, a0, a1, a2, v int32
	var O, d, a3, a4, F, P, a5, a6, w, a7, a8, a9, Q, R, S, T int32
	var ba, bb, q, U, V, bc, W, X, x, G, bd, be, bf, Y, Z, bg int32
	var bh, e, aa, ab, ac, ad, bi, h, ae, bj, bk, c, af, ag, ah, ai int32
	var bl, aj, ak, bm, bn, bo, bp, bq, al, am, an, ao, ap, H, br, I int32
	var aq, bs, bt, bu, bv, ar, as, i, J, at, au, av, bw, K, bx, r int32
	var aw, ax, by, bz, bA, ay, j, az, aA, y, aB, aC, aD, aE, bB, bC int32
	var l, aF, aG, bD, aH, aI, aJ, bE, bF, n, z, aK, aL, s, aM, k int32
	var aN, o, A, aO, aP, aQ, p, aR, aS, f, B, aT, aU, aV, t int32
	var bG int64
	var bH float64
	_, _ = a2, a9
	L = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aX = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == L {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 50532
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+98279, b)
	a = m.M
b:
	aV = m.G1
	Fn7465(m, aV+50528, 879, aV+1473)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		t = f
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		t = f
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		t = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = f
	goto e
F:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
G:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	q = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[188])))
	G = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[184])))
	if G != bd {
		goto H
	}
	Y = 24
I:
	Z = *(*int32)(unsafe.Add(a, uint32(x+Y)))
	if Z == 0 {
		goto o
	}
	bg = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, W, -2147483646, 0)
	a = m.M
	e = bg
J:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if e == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	h = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[130])))
	if h == ac {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
L:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[189])))
	c = m.Env.PyObject_Vectorcall(m, bk, b+68, int32(-2147483647), h)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if c == 0 {
		goto f
	}
	bl = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[175])))
	if c == aj {
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G36
	if ak != bm {
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn&-6 != 10 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = base.B2i32(bo == 1)
t:
	if H == 0 {
		goto O
	}
M:
	br = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[168])))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		p = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[168])))
	p = bt
h:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		f = p
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		f = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = p
	goto c
P:
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
i:
	a3 = m.G5
	if d != a3 {
		goto F
	}
	a4 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[168])))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		f = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[168])))
	f = a6
	goto c
k:
	if l2 != 1 {
		goto E
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	d = v
	goto i
l:
	E = 0
	aY = m.G1
	aZ = Fn7598(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, aY+50532, E)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ < E {
		goto P
	}
	if l2 != 0 {
		d = g
		goto i
	}
	if g != 0 {
		d = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 50532
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+98279, b+32)
	a = m.M
	goto b
D:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto l
u:
	p = 0
	goto h
g:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aQ = m.G1
	Fn7465(m, aQ+50528, A, aQ+1473)
	a = m.M
	goto u
a:
	aN = m.G1
	Fn7465(m, aN+50528, k, aN+1473)
	a = m.M
	goto u
j:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J != -1 {
		goto S
	}
	o = i
	A = 886
	goto g
s:
	as = m.Env.PyObject_Str(m, c)
	a = m.M
	if as != 0 {
		i = as
		goto j
	}
	k = 886
	goto a
O:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G17
	if bu != bv {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		i = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
	i = c
	goto j
w:
	f = 0
	goto c
n:
	ap = m.G1
	Fn7465(m, ap+50528, 882, ap+1473)
	a = m.M
	goto w
o:
	bh = m.Env.PyObject_VectorcallDict(m, x, W, int32(-2147483646), int32(0))
	a = m.M
	e = bh
	goto J
H:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(G)+85)))
	if be&8 == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)+28))
	Y = bf
	goto I
f:
	ao = m.G1
	Fn7465(m, ao+50528, 882, ao+1473)
	a = m.M
	goto w
K:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
N:
	bp = m.G35
	if ak == bp {
		bH = *(*float64)(unsafe.Add(a, uint32(c)+8))
		H = base.F64_eq(bH, float64(-1))
		goto t
	}
	bq = m.Env.PyObject_RichCompare(m, c, aj, int32(2))
	a = m.M
	al = Fn7472(m, bq)
	a = m.M
	if 0 <= al {
		H = al
		goto t
	}
	k = 883
	goto a
S:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	av = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[190])))
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[191])))
	bx = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bw, K, bx)
	a = m.M
	if r == 0 {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		j = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	j = r
y:
	az = m.Env.PyObject_Size(m, j)
	a = m.M
	if az != -1 {
		goto U
	}
	o = j
	A = 887
	goto g
T:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto z
	}
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ax, bz)
	a = m.M
	if bA != 0 {
		goto V
	}
	k = 887
	goto a
z:
	ay = Fn7466(m, K)
	a = m.M
	if ay != 0 {
		j = ay
		goto y
	}
	k = 887
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
U:
	aA = 3
	if aA < J {
		goto W
	}
	y = aA
X:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if az <= y {
		s = y
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
Y:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, bC, b+64, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if l != 0 {
		goto Z
	}
	k = 887
	goto a
W:
	y = J
	goto X
d:
	aM = m.Env.PyLong_FromSsize_t(m, s)
	a = m.M
	if aM != 0 {
		p = aM
		goto h
	}
	k = 889
	goto a
Z:
	bD = m.G5
	aH = m.Env.PySequence_Contains(m, l, bD)
	a = m.M
	if !(0 <= aH) {
		o = l
		A = 887
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if aH != 1 {
		s = y
		goto d
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[191])))
	n = Fn7447(m, bF)
	a = m.M
	if n == 0 {
		k = 888
		goto a
	}
	z = m.Env.PyObject_Size(m, n)
	a = m.M
	if z == -1 {
		o = n
		A = 888
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		s = z
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		s = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = z
	goto d
}
func Fn8465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, q, r, z, ag, ah, f, k, ai, aj, ak, l, A int32
	var s, B, al, t, am, h, C, n, an, ao, ap, D, E, F, aq, ar int32
	var as, G, d, at, au, u, v, H, I, J, K, g, i, L, N, c int32
	var O, P, Q, R, w, av, S, T, aw, ax, ay, az, aA, U, V, W int32
	var aB, aC, X, Y, Z, aD, x, o, aa, e, p, ab, ac, ad, j int32
	var aE int64
	_, _, _ = ak, ap, aA
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	af = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	if l3 == y {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 59731
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+98279, b+16)
	a = m.M
a:
	ad = m.G1
	Fn8378(m, ad+59714, 183, ad+1789)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		j = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		j = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = e
	goto c
j:
	if 1073741823 < x {
		e = o
		goto b
	}
	aa = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = o
	goto b
k:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aD
	o = Z
	goto j
l:
	Y = m.G1
	Fn8378(m, Y+59714, 187, Y+1789)
	a = m.M
	Z = 0
	goto k
q:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[195])))
	X = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	if X != 0 {
		Z = X
		goto k
	}
	goto l
d:
	W = m.G1
	Fn8378(m, W+59714, 185, W+1789)
	a = m.M
	e = 0
	goto b
e:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = m.G43
	if at == au {
		goto r
	}
	g = 0
	i = d
	L = b + 76
	N = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	c = Fn8385(m, i, L, N)
	a = m.M
	if g == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if c == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if av&4 == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(w)+56))
	if S == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T != 0 {
		goto q
	}
u:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = m.G1
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, ax+67404, b)
	a = m.M
	goto l
v:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto w
	}
	aq = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, F, ar)
	a = m.M
	if as == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	G = Fn8384(m, t)
	a = m.M
	if G == 0 {
		goto d
	}
	d = G
	goto e
x:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	B = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[193])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[194])))
	am = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, al, t, am)
	a = m.M
	if h == 0 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	d = h
	goto e
h:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	s = l
	goto g
i:
	ag = m.G1
	ah = Fn8419(m, l3, l1+l2<<2, b+72, b+68, l2, q, ag+59731)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah < 0 {
		goto x
	}
	if l2 != 0 {
		s = f
		goto g
	}
	if f != 0 {
		s = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 59731
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 98896
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, k+98279, b+48)
	a = m.M
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	goto i
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
A:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto n
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	g = v
	i = u
	L = b + 72
	N = 2
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(U <= 1073741823) {
		e = c
		goto b
	}
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	x = V
	o = c
	goto j
}
func Fn8771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, G, bm, H, I, aa, J, ab, K, ac, L, ad, bn, bo, ae int32
	var bp, af, bq, ag, N, ah, br, ai, bs, aj, O, ak, bt, al, bu, am int32
	var P, bv, t, bw, bx, by, u, an, ao, j, v, ap, aq, w, ar, as int32
	var at, x, au, Q, R, S, T, av, bz, aw, bA, ax, U, bB, ay, bC int32
	var az, V, bD, aA, bE, aB, k, d, l, aC, bF, bG, W, bH, p, aD int32
	var n, bI, aE, aF, aG, bJ, bK, bL, y, aH, aI, z, aJ, aK, A, aL int32
	var aM, aN, aO, bM, bN, bO, aP, e, aQ, aR, aS, aT, X, bP, bQ, bR int32
	var bS, q, aU, aV, B, Y, c, aW, aX, aY, aZ, bT, Z, bU, r, a0 int32
	var a1, bV, bW, bX, a2, f, bY, a3, a4, a5, a6, a7, a8, a9, ba, g int32
	var h, i, bb, o, C, bc, bd, D, be, bf, E, bg, bh, F, bi, bj int32
	var s int32
	var bk, bZ, b0 int64
	_, _, _ = by, bI, bL
	bl = m.G0
	b = bl - 112
	m.G0 = b
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	G = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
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
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 13886
	bI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	aE = n + 5792
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if l2 < 1 {
		goto F
	}
	aF = 4
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	if l2 < 1 {
		goto H
	}
	aG = n + 24710
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+98279, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aN = m.G1
	Fn8725(m, aN+13872, 139, aN+801)
	a = m.M
	s = 0
c:
	m.G0 = b + 112
	return s
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		s = o
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		s = o
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		s = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = o
	goto c
a:
	Fn8710(m, g)
	a = m.M
	Fn8710(m, h)
	a = m.M
	bb = m.G1
	Fn8725(m, bb+13872, i, bb+801)
	a = m.M
	o = 0
	goto i
t:
	ba = 0
	g = ba
	h = ba
	i = 162
	goto a
m:
	aQ = 0
	aR = Fn8773(m, d, e)
	a = m.M
	if aQ <= aR {
		goto J
	}
	g = e
	h = aQ
	i = 162
	goto a
K:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto L
	}
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, aO, bN)
	a = m.M
	if bO == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aP = Fn8727(m, W)
	a = m.M
	if aP == 0 {
		goto t
	}
	e = aP
	goto m
d:
	aC = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[199])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[200])))
	bH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bG, W, bH)
	a = m.M
	if p == 0 {
		goto K
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		e = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aD + 1
	e = p
	goto m
o:
	j = 0
	switch l2 + -1 {
	case 0:
		Q = j
		R = j
		S = j
		goto u
	case 1:
		as = j
		at = j
		goto v
	case 2:
		aq = j
		goto w
	case 3:
		goto M
	default:
		goto C
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
p:
	bn = m.G1
	bo = Fn8772(m, l3, l1+l2<<2, b+64, b+96, l2, H, bn+13886)
	a = m.M
	if bo < 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae != 0 {
		N = ae
		goto N
	}
	bp = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < af {
		goto O
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	N = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah != 0 {
		O = ah
		goto P
	}
	br = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ai {
		goto Q
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	O = aj
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak != 0 {
		P = ak
		goto R
	}
	bt = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < al {
		goto S
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = al + 1
S:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	P = am
R:
	if l2 != 0 {
		k = N
		d = O
		l = P
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bv != 0 {
		k = N
		d = O
		l = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 13886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, t+98279, b+32)
	a = m.M
	goto e
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	goto p
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto r
B:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto s
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	if Q != 0 {
		U = Q
		goto Y
	}
	bz = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aw {
		goto Z
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aw + 1
Z:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	U = ax
Y:
	if R != 0 {
		V = R
		goto aa
	}
	bB = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ay {
		goto ab
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ay + 1
ab:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	V = az
aa:
	if S != 0 {
		k = U
		d = V
		l = S
		goto d
	}
	bD = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aA {
		goto ac
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aA + 1
ac:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	k = U
	d = V
	l = aB
	goto d
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	Q = x
	R = at
	S = as
	goto u
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	as = aq
	at = w
	goto v
M:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aq = v
	goto w
D:
	aE = n + 6863
	goto E
F:
	aF = 1
	goto G
H:
	aG = n + 98896
	goto I
J:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if aR == 0 {
		goto ag
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	bR = m.G25
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	q = Fn8752(m, bS, b+68, -2147483647)
	a = m.M
	if q == X {
		goto n
	}
	Fn8774(m, q)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	g = X
	h = 0
	i = 163
	goto a
ag:
	B = 164
	Y = 0
	c = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if c == 0 {
		g = 0
		h = Y
		i = B
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aX + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	aZ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[199])))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[201])))
	bU = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bT, Z, bU)
	a = m.M
	if r == 0 {
		goto ak
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		f = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
	f = r
y:
	bY = m.Env.PyObject_SetItem(m, f, bF, c)
	a = m.M
	if 0 <= bY {
		goto al
	}
	g = c
	h = f
	i = B
	goto a
ak:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto am
	}
	bV = m.G11
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, a1, bW)
	a = m.M
	if bX == 0 {
		g = c
		h = Y
		i = B
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	a2 = Fn8727(m, Z)
	a = m.M
	if a2 == 0 {
		g = c
		h = Y
		i = B
		goto a
	}
	f = a2
	goto y
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		o = a7
		goto i
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	o = a9
	goto i
}
func Fn9607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, b, U, r, V, C, W, D, X, E, Y, F, a4, a5, G int32
	var Z, H, aa, I, ab, s, a6, a7, a8, J, a9, ba, ac, ad, K, L int32
	var bb, N, O, g, h, bc, bd, be, bf, ae, bg, i, af, n, bh, bi int32
	var c, ag, ah, ai, bj, bk, bl, o, bm, bn, aj, ak, f, bo, bp, bq int32
	var al, am, an, br, bs, ao, bt, bu, bv, d, ap, aq, bw, ar, bx, as int32
	var by, bz, j, bA, bB, t, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, P, aF, aG, aH, aI, Q, aJ, R, aK, u, aL, aM, aN, S int32
	var k, l, aO, aP, e, v, aQ, aR, w, aS, aT, x, aU, aV, p, y int32
	var bC, bD, bE, z, aW, aX, A, aY, aZ, B, a0, a1, a2, q int32
	var bF, bG int64
	_, _ = a8, bE
	T = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == T {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24710
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+98279, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a2 = m.G1
	Fn9448(m, a2+60296, 508, a2+741)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+98279, b+32)
	a = m.M
	goto b
E:
	p = h + 2
	goto a
F:
	p = h + 3
	goto a
G:
	p = l2 + L
	goto a
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
H:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto I
	}
	ai = m.G1
	Fn9448(m, ai+60296, 510, ai+741)
	a = m.M
	e = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		q = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = e
	goto d
s:
	ac = 3
	ad = l2 & ac
	if ad == ac {
		O = l2
		goto J
	}
	K = b + 80 + l2<<2
	L = 0
K:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		goto G
	}
	N = L + 1
	if ad^N != 3 {
		K = K + 4
		L = N
		goto K
	}
	O = l2 + N
J:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
L:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		p = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto M
	}
	p = h + 1
	goto a
B:
	J = 0
	a9 = m.G1
	ba = Fn9537(m, l3, V, b+64, J, b+80, l2, r, a9+60525, J)
	a = m.M
	if ba < J {
		goto b
	}
	goto s
o:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = 0
	a4 = m.G1
	a5 = Fn9537(m, l3, V, b+64, F, b+80, l2, r, a4+60525, F)
	a = m.M
	if a5 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto p
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto q
M:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto F
	}
	ae = h + 4
	if ae != 3 {
		g = g + 16
		h = ae
		goto L
	}
	goto e
I:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[206])))
	bl = m.Env.PyObject_SetItem(m, n, bk, c)
	a = m.M
	if 0 <= bl {
		goto T
	}
	R = 0
	aK = 510
	u = c
U:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	aN = m.G1
	Fn9448(m, aN+60296, aK, aN+741)
	a = m.M
	S = 0
	if R == S {
		e = S
		goto f
	}
	k = R
	l = S
k:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		e = l
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		e = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto f
T:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G17
	if bm != bn {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		f = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	f = c
u:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[207])))
	bq = m.Env.PyObject_SetItem(m, n, bp, f)
	a = m.M
	if 0 <= bq {
		goto W
	}
	R = c
	aK = 511
	u = f
	goto U
v:
	k = c
	l = 0
	goto k
m:
	aJ = m.G1
	Fn9448(m, aJ+60296, Q, aJ+741)
	a = m.M
	goto v
V:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak == 0 {
		Q = 511
		goto m
	}
	f = ak
	goto u
W:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = m.G9
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[208])))
	if an == br {
		goto X
	}
	bt = m.G28
	if an != bt {
		goto Y
	}
X:
	bu = Fn9573(m, n, ao)
	a = m.M
	d = bu
Z:
	ap = 512
	if d == 0 {
		Q = ap
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
aa:
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[209])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if as == 0 {
		goto ab
	}
	by = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = by
ac:
	if j == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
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
	if t == 0 {
		Q = ap
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		k = c
		l = aB
		goto k
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	k = c
	l = aD
	goto k
Y:
	bv = m.Env.PyObject_GetItem(m, n, ao)
	a = m.M
	d = bv
	goto Z
ab:
	bz = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = bz
	goto ac
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto n
	}
	P = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		aG = P
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF
ae:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aI = m.G1
	Fn9448(m, aI+60296, 512, aI+741)
	a = m.M
	goto v
}
func Fn9610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, b, U, r, V, C, W, D, X, E, Y, F, a4, a5, G int32
	var Z, H, aa, I, ab, s, a6, a7, a8, J, a9, ba, ac, ad, K, L int32
	var bb, N, O, g, h, bc, bd, be, bf, ae, bg, i, af, n, bh, bi int32
	var c, ag, ah, ai, bj, bk, bl, o, bm, bn, aj, ak, f, bo, bp, bq int32
	var al, am, an, br, bs, ao, bt, bu, bv, d, ap, aq, bw, ar, bx, as int32
	var by, bz, j, bA, bB, t, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, P, aF, aG, aH, aI, Q, aJ, R, aK, u, aL, aM, aN, S int32
	var k, l, aO, aP, e, v, aQ, aR, w, aS, aT, x, aU, aV, p, y int32
	var bC, bD, bE, z, aW, aX, A, aY, aZ, B, a0, a1, a2, q int32
	var bF, bG int64
	_, _ = a8, bE
	T = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == T {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24710
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+98279, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a2 = m.G1
	Fn9448(m, a2+60488, 528, a2+741)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+98279, b+32)
	a = m.M
	goto b
E:
	p = h + 2
	goto a
F:
	p = h + 3
	goto a
G:
	p = l2 + L
	goto a
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
H:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto I
	}
	ai = m.G1
	Fn9448(m, ai+60488, 530, ai+741)
	a = m.M
	e = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		q = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = e
	goto d
s:
	ac = 3
	ad = l2 & ac
	if ad == ac {
		O = l2
		goto J
	}
	K = b + 80 + l2<<2
	L = 0
K:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		goto G
	}
	N = L + 1
	if ad^N != 3 {
		K = K + 4
		L = N
		goto K
	}
	O = l2 + N
J:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
L:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		p = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto M
	}
	p = h + 1
	goto a
B:
	J = 0
	a9 = m.G1
	ba = Fn9537(m, l3, V, b+64, J, b+80, l2, r, a9+60525, J)
	a = m.M
	if ba < J {
		goto b
	}
	goto s
o:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = 0
	a4 = m.G1
	a5 = Fn9537(m, l3, V, b+64, F, b+80, l2, r, a4+60525, F)
	a = m.M
	if a5 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto p
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto q
M:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto F
	}
	ae = h + 4
	if ae != 3 {
		g = g + 16
		h = ae
		goto L
	}
	goto e
I:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[206])))
	bl = m.Env.PyObject_SetItem(m, n, bk, c)
	a = m.M
	if 0 <= bl {
		goto T
	}
	R = 0
	aK = 530
	u = c
U:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	aN = m.G1
	Fn9448(m, aN+60488, aK, aN+741)
	a = m.M
	S = 0
	if R == S {
		e = S
		goto f
	}
	k = R
	l = S
k:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		e = l
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		e = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto f
T:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G17
	if bm != bn {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		f = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	f = c
u:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[207])))
	bq = m.Env.PyObject_SetItem(m, n, bp, f)
	a = m.M
	if 0 <= bq {
		goto W
	}
	R = c
	aK = 531
	u = f
	goto U
v:
	k = c
	l = 0
	goto k
m:
	aJ = m.G1
	Fn9448(m, aJ+60488, Q, aJ+741)
	a = m.M
	goto v
V:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak == 0 {
		Q = 531
		goto m
	}
	f = ak
	goto u
W:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = m.G9
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[208])))
	if an == br {
		goto X
	}
	bt = m.G28
	if an != bt {
		goto Y
	}
X:
	bu = Fn9573(m, n, ao)
	a = m.M
	d = bu
Z:
	ap = 532
	if d == 0 {
		Q = ap
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
aa:
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[209])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if as == 0 {
		goto ab
	}
	by = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = by
ac:
	if j == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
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
	if t == 0 {
		Q = ap
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		k = c
		l = aB
		goto k
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	k = c
	l = aD
	goto k
Y:
	bv = m.Env.PyObject_GetItem(m, n, ao)
	a = m.M
	d = bv
	goto Z
ab:
	bz = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = bz
	goto ac
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto n
	}
	P = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		aG = P
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF
ae:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aI = m.G1
	Fn9448(m, aI+60488, 532, aI+741)
	a = m.M
	goto v
}
func Fn9611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, b, U, r, V, C, W, D, X, E, Y, F, a4, a5, G int32
	var Z, H, aa, I, ab, s, a6, a7, a8, J, a9, ba, ac, ad, K, L int32
	var bb, N, O, g, h, bc, bd, be, bf, ae, bg, i, af, n, bh, bi int32
	var c, ag, ah, ai, bj, bk, bl, o, bm, bn, aj, ak, f, bo, bp, bq int32
	var al, am, an, br, bs, ao, bt, bu, bv, d, ap, aq, bw, ar, bx, as int32
	var by, bz, j, bA, bB, t, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, P, aF, aG, aH, aI, Q, aJ, R, aK, u, aL, aM, aN, S int32
	var k, l, aO, aP, e, v, aQ, aR, w, aS, aT, x, aU, aV, p, y int32
	var bC, bD, bE, z, aW, aX, A, aY, aZ, B, a0, a1, a2, q int32
	var bF, bG int64
	_, _ = a8, bE
	T = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == T {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24710
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+98279, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a2 = m.G1
	Fn9448(m, a2+60207, 540, a2+741)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+98279, b+32)
	a = m.M
	goto b
E:
	p = h + 2
	goto a
F:
	p = h + 3
	goto a
G:
	p = l2 + L
	goto a
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
H:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto I
	}
	ai = m.G1
	Fn9448(m, ai+60207, 542, ai+741)
	a = m.M
	e = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		q = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = e
	goto d
s:
	ac = 3
	ad = l2 & ac
	if ad == ac {
		O = l2
		goto J
	}
	K = b + 80 + l2<<2
	L = 0
K:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		goto G
	}
	N = L + 1
	if ad^N != 3 {
		K = K + 4
		L = N
		goto K
	}
	O = l2 + N
J:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
L:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		p = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto M
	}
	p = h + 1
	goto a
B:
	J = 0
	a9 = m.G1
	ba = Fn9537(m, l3, V, b+64, J, b+80, l2, r, a9+60525, J)
	a = m.M
	if ba < J {
		goto b
	}
	goto s
o:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = 0
	a4 = m.G1
	a5 = Fn9537(m, l3, V, b+64, F, b+80, l2, r, a4+60525, F)
	a = m.M
	if a5 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto p
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto q
M:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto F
	}
	ae = h + 4
	if ae != 3 {
		g = g + 16
		h = ae
		goto L
	}
	goto e
I:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[206])))
	bl = m.Env.PyObject_SetItem(m, n, bk, c)
	a = m.M
	if 0 <= bl {
		goto T
	}
	R = 0
	aK = 542
	u = c
U:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	aN = m.G1
	Fn9448(m, aN+60207, aK, aN+741)
	a = m.M
	S = 0
	if R == S {
		e = S
		goto f
	}
	k = R
	l = S
k:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		e = l
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		e = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto f
T:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G17
	if bm != bn {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		f = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	f = c
u:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[207])))
	bq = m.Env.PyObject_SetItem(m, n, bp, f)
	a = m.M
	if 0 <= bq {
		goto W
	}
	R = c
	aK = 543
	u = f
	goto U
v:
	k = c
	l = 0
	goto k
m:
	aJ = m.G1
	Fn9448(m, aJ+60207, Q, aJ+741)
	a = m.M
	goto v
V:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak == 0 {
		Q = 543
		goto m
	}
	f = ak
	goto u
W:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = m.G9
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[208])))
	if an == br {
		goto X
	}
	bt = m.G28
	if an != bt {
		goto Y
	}
X:
	bu = Fn9573(m, n, ao)
	a = m.M
	d = bu
Z:
	ap = 544
	if d == 0 {
		Q = ap
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
aa:
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[209])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if as == 0 {
		goto ab
	}
	by = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = by
ac:
	if j == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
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
	if t == 0 {
		Q = ap
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		k = c
		l = aB
		goto k
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	k = c
	l = aD
	goto k
Y:
	bv = m.Env.PyObject_GetItem(m, n, ao)
	a = m.M
	d = bv
	goto Z
ab:
	bz = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = bz
	goto ac
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto n
	}
	P = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		aG = P
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF
ae:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aI = m.G1
	Fn9448(m, aI+60207, 544, aI+741)
	a = m.M
	goto v
}
func Fn9964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, R, a7, D, E, S, F, T, G, a8, a9, U, ba, V, bb int32
	var W, H, bc, v, bd, be, bf, w, X, Y, x, Z, I, J, aa, bg int32
	var ab, bh, ac, j, d, bi, bj, ad, h, ae, K, bk, bl, bm, af, k int32
	var ag, ah, o, bn, ai, aj, ak, bo, bp, bq, y, al, am, an, ao, L int32
	var br, bs, bt, z, ap, aq, ar, as, c, at, au, bu, N, bv, s, av int32
	var aw, bw, bx, by, ax, ay, e, bz, az, bA, aA, bB, bC, g, A, aB int32
	var bD, bE, O, P, aC, aD, aE, aF, t, p, aG, aH, f, aI, aJ, aK int32
	var aL, aM, aN, aO, bF, bG, aP, aQ, Q, aR, aS, aT, q, r, aU, aV int32
	var aW, aX, l, n, aY, aZ, a0, a1, i, B, a2, a3, C, a4, a5, u int32
	var bH int64
	_, _, _ = bf, bn, bq
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	bH = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65357
	bn = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	ai = o + 5792
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 1 {
		goto E
	}
	aj = 2
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	if l2 < 1 {
		goto G
	}
	ak = o + 24710
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, o+98279, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	an = m.G1
	Fn9771(m, an+65335, 850, an+2156)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		u = i
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		u = i
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		u = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = i
	goto d
e:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if n == 0 {
		i = l
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		i = l
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		i = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = l
	goto b
r:
	l = 0
	n = aX
	goto e
I:
	if 1073741823 < A {
		goto s
	}
	aV = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aW = m.G1
	Fn9771(m, aW+65335, 864, aW+2156)
	a = m.M
	aX = c
	goto r
a:
	aU = m.G1
	Fn9771(m, aU+65335, q, aU+2156)
	a = m.M
	aX = r
	goto r
j:
	bz = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[221])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aA == 0 {
		goto J
	}
	bB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, e, az)
	a = m.M
	g = bB
K:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto I
	}
	if 1073741823 < A {
		goto t
	}
	aB = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = m.G43
	if bD == bE {
		goto L
	}
	t = g
	p = 0
	aG = -2147483647
	aH = ad
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	f = Fn9763(m, t, aH, aG)
	a = m.M
	if p == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aM = 864
	if f == 0 {
		q = aM
		r = c
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
N:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aP = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), aO)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto l
	}
	Q = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		aS = Q
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR
O:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if aP != 0 {
		l = aP
		n = c
		goto e
	}
	q = aM
	r = c
	goto a
P:
	ay = m.G1
	Fn9771(m, ay+65335, 858, ay+2156)
	a = m.M
	i = 0
	goto b
Q:
	if k == h {
		goto R
	}
	c = k
m:
	if c != h {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		l = j
		n = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = at + 1
	l = j
	n = c
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[213])))
	ad = b + 68
	h = Fn9763(m, bj, ad, -2147483648)
	a = m.M
	if h == 0 {
		goto P
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	K = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	af = 0
	k = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483644), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto v
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if k != 0 {
		goto Q
	}
	q = 859
	r = af
	goto a
n:
	switch l2 + -1 {
	case 0:
		I = 0
		goto w
	case 1:
		goto U
	default:
		goto B
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
o:
	G = 0
	a8 = m.G1
	a9 = Fn9873(m, l3, l1+l2<<2, b+64, G, b+56, l2, D, a8+65357, G)
	a = m.M
	if a9 < G {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U != 0 {
		H = U
		goto V
	}
	ba = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < V {
		goto W
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = V + 1
W:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	H = W
V:
	if l2 != 0 {
		j = H
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc != 0 {
		j = H
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 65357
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+98279, b+32)
	a = m.M
	goto g
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	goto o
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto p
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	if I != 0 {
		j = I
		goto f
	}
	bg = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ab {
		goto aa
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ab + 1
aa:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	j = ac
	goto f
U:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	I = x
	goto w
C:
	ai = o + 6863
	goto D
E:
	aj = 1
	goto F
G:
	ak = o + 98896
	goto H
R:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	L = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	z = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483644), int32(0))
	a = m.M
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
	if z == 0 {
		q = 861
		r = k
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		c = z
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		c = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = z
	goto m
S:
	au = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[219])))
	N = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[220])))
	bv = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, N, bv)
	a = m.M
	if s == 0 {
		goto ad
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		e = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = av + 1
	e = s
	goto j
ad:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto y
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aw, bx)
	a = m.M
	if by != 0 {
		goto ae
	}
	q = 864
	r = c
	goto a
y:
	ax = Fn9774(m, N)
	a = m.M
	if ax != 0 {
		e = ax
		goto j
	}
	q = 864
	r = c
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	bC = m.Env.PyObject_GetAttr(m, e, az)
	a = m.M
	g = bC
	goto K
L:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
af:
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	t = O
	p = P
	aG = 2
	aH = b + 64
	goto M
}
