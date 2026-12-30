//go:build !arm64 && !amd64

package p94

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p93"
	"unsafe"
)

func Fn549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bk, b, bl, G, H, S, I, bm, bn, j, y, bo, bp, bq, z int32
	var T, c, A, U, br, J, bs, r, V, B, bt, bu, bv, W, X, Y int32
	var bw, bx, by, Z, aa, k, ab, ac, ad, ae, bz, K, bA, s, af, ag int32
	var bB, bC, bD, ah, l, ai, aj, ak, al, bE, L, bF, t, am, an, bG int32
	var bH, bI, ao, n, ap, aq, ar, as, at, o, au, av, aw, ax, ay, az int32
	var aA, N, aB, aC, aD, bJ, bK, h, aE, aF, aG, aH, aI, aJ, bL, bM int32
	var C, aK, aL, aM, aN, f, aO, bN, O, bO, u, aP, aQ, bP, bQ, bR int32
	var aR, g, bS, aS, bT, aT, bU, bV, i, D, aU, bW, bX, P, Q, aV int32
	var aW, aX, aY, v, p, aZ, a0, E, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, d, e, bf, q, w, bg, bh, F, bi, bj int32
	var x int32
	var bY int64
	_, _ = bq, bv
	R = 0
	bk = m.G0
	b = bk - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	bl = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	if l3 == R {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto b
	}
	if G == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 5047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 123923
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, B+123345, b)
	a = m.M
b:
	aa = m.G1
	Fn388(m, aa+5036, 372, aa+2422)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
f:
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		x = q
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		x = q
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		x = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = q
	goto d
a:
	bf = m.G1
	Fn388(m, bf+5036, d, bf+2422)
	a = m.M
	q = 0
	w = e
	goto f
n:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	d = bc
	e = be
	goto a
o:
	aO = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	bO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bN, O, bO)
	a = m.M
	if u == 0 {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		g = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
	g = u
p:
	bS = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[4])))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aT == 0 {
		goto N
	}
	bU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, g, aS)
	a = m.M
	i = bU
O:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto P
	}
	if 1073741823 < D {
		goto q
	}
	aU = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bX = m.G43
	if bW == bX {
		goto Q
	}
	v = i
	p = 0
	aZ = b + 60
	a0 = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	E = Fn399(m, v, aZ, a0)
	a = m.M
	if p == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if E != 0 {
		goto S
	}
	d = 377
	e = f
	goto a
h:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bK, b+56, int32(-2147483647), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h != 0 {
		goto T
	}
	d = 375
	e = c
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	goto h
u:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB
	goto t
v:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto h
	}
	N = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		aC = N
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto u
e:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aw = 374
	if o == 0 {
		d = aw
		e = c
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		d = aw
		e = c
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	az = 374
	if ay == 0 {
		bc = az
		bd = o
		be = c
		goto n
	}
	d = az
	e = c
	goto a
c:
	o = 0
	goto e
i:
	ab = Fn392(m, c, k)
	a = m.M
	if ab < 0 {
		o = k
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto x
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if ab != 0 {
		goto v
	}
	ae = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	K = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[6])))
	bA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bz, K, bA)
	a = m.M
	if s == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		l = s
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
	l = s
y:
	ai = Fn392(m, c, l)
	a = m.M
	if ai < 0 {
		o = l
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto z
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if ai != 0 {
		goto v
	}
	al = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[1])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bE, L, bF)
	a = m.M
	if t == 0 {
		goto V
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		n = t
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = am + 1
	n = t
A:
	ap = Fn392(m, c, n)
	a = m.M
	if ap < 0 {
		o = n
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto B
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if ap != 0 {
		goto u
	}
	f = c
	goto o
W:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto X
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, Y, bx)
	a = m.M
	if by == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	Z = Fn410(m, J)
	a = m.M
	if Z != 0 {
		k = Z
		goto i
	}
	goto c
Y:
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	if A == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 2
D:
	U = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	J = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	bs = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, br, J, bs)
	a = m.M
	if r == 0 {
		goto W
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		k = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
	k = r
	goto i
k:
	if l2 != 1 {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	c = z
	goto j
l:
	I = 0
	bm = m.G1
	bn = Fn524(m, l3, l1+l2<<2, b+56, I, b+52, l2, G, bm+5047, I)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn < I {
		goto Y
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 5047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 123923
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, y+123345, b+32)
	a = m.M
	goto b
K:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	goto l
U:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto ab
	}
	bB = m.G11
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ag, bC)
	a = m.M
	if bD == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ah = Fn410(m, K)
	a = m.M
	if ah == 0 {
		goto c
	}
	l = ah
	goto y
V:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto ac
	}
	bG = m.G11
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, an, bH)
	a = m.M
	if bI == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ao = Fn410(m, L)
	a = m.M
	if ao == 0 {
		goto c
	}
	n = ao
	goto A
T:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto E
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
ad:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	C = m.Env.PyObject_VectorcallMethod(m, bM, b+56, int32(-2147483647), aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto F
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if C == 0 {
		d = 376
		e = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto G
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	f = h
	goto o
M:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto H
	}
	bP = m.G11
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aQ, bQ)
	a = m.M
	if bR != 0 {
		goto ae
	}
	d = 377
	e = f
	goto a
H:
	aR = Fn410(m, O)
	a = m.M
	if aR != 0 {
		g = aR
		goto p
	}
	d = 377
	e = f
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
N:
	bV = m.Env.PyObject_GetAttr(m, g, aS)
	a = m.M
	i = bV
	goto O
P:
	if D <= 1073741823 {
		goto af
	}
	d = 377
	e = f
	goto a
Q:
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV + 1
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	v = P
	p = Q
	aZ = b + 56
	a0 = 2
	goto R
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		q = a7
		w = f
		goto f
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	q = a9
	w = f
	goto f
af:
	ba = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	bb = 377
	if ba != 0 {
		d = bb
		e = f
		goto a
	}
	bc = bb
	bd = g
	be = f
	goto n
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 93966
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30434
	bz = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	ax = i + 6331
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
	bC = m.Env.PyErr_Format(m, bB, i+123345, b)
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
	Fn388(m, bj+93947, 2568, bj+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 93966
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, C+123345, b+32)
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
	bE = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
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
	Fn388(m, aZ+93947, w, aZ+2422)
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
	bo = Fn524(m, l3, l1+l2<<2, b+64, O, b+96, l2, I, bn+93966, O)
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
	ax = i + 7301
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
func Fn1117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, X, bj, w, Y, N, Z, O, aa, bk, bl, P, ab, Q, ac int32
	var x, bm, bn, bo, bp, bq, ad, R, S, ae, br, af, ag, T, k, l int32
	var bs, bt, bu, bv, ah, ai, y, z, A, aj, bw, ak, al, o, bx, by int32
	var am, an, ao, ap, aq, c, ar, bz, i, bA, B, bB, C, bC, bD, e int32
	var as, at, au, bE, bF, D, av, U, aw, ax, ay, az, aA, bG, bH, d int32
	var aB, aC, aD, E, aE, bI, aF, aG, j, bJ, bK, aH, aI, aJ, aK, h int32
	var aL, aM, bL, p, bM, bN, bO, bP, bQ, q, aN, aO, bR, bS, F, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, r, s, aY, aZ, a0, a1, V, a2 int32
	var a3, a4, f, g, a5, W, a6, bT, n, t, a7, a8, G, a9, ba, H int32
	var bb, bc, u, I, bU, bV, bW, J, bd, be, K, bf, bg, bh, v int32
	var bX, L int64
	_, _, _, _ = bo, bx, bJ, bW
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bX = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto l
	}
	Y = l1 + l2<<2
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 106700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 30434
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, x+123345, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bh = m.G1
	Fn936(m, bh+106680, 130, bh+789)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 106700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 30434
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, I+123345, b+32)
	a = m.M
	goto c
B:
	u = k + 2
	goto b
C:
	u = k + 3
	goto b
f:
	ai = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[18])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[19])))
	if aj < 1 {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bw != 12 {
		goto n
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[19]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+907492+al<<2)+1252))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	bx = m.Env.PyObject_Init(m, o, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		i = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar + 1
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = bz
E:
	bA = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[20])))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if i != z {
		goto F
	}
	if C == 0 {
		goto G
	}
	bC = m.T0[C].(func(*base.Module, int32, int32) int32)(m, i, B)
	a = m.M
	e = bC
H:
	as = 132
	if e == 0 {
		f = c
		g = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
I:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	D = m.Env.PyObject_VectorcallMethod(m, bF, b+56, int32(-2147483647), au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto i
	}
	U = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		ax = U
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw
J:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if D == 0 {
		f = c
		g = as
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA == 0 {
		aX = D
		goto o
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a6 {
		n = W
		t = c
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a6 + 1
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = bT
	t = c
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		v = n
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		v = n
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		v = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	v = n
	goto e
r:
	ad = (2 - l2) & 3
	if ad == 0 {
		T = l2
		goto K
	}
	R = l2
	S = b + 72 + l2<<2
	ae = ad
L:
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if br == 0 {
		u = R
		goto b
	}
	af = R + 1
	ag = ae + -1
	if ag != 0 {
		R = af
		S = S + 4
		ae = ag
		goto L
	}
	T = af
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = T
	l = b + 72 + T<<2
M:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if bs == 0 {
		u = k
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bt != 0 {
		goto N
	}
	u = k + 1
	goto b
y:
	bp = m.G1
	bq = Fn1068(m, l3, Y, b+56, b+72, l2, w, bp+106700)
	a = m.M
	if bq < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto f
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	bk = m.G1
	bl = Fn1068(m, l3, Y, b+56, b+72, l2, w, bk+106700)
	a = m.M
	if bl < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto m
N:
	bu = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bu == 0 {
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bv == 0 {
		goto C
	}
	ah = k + 4
	if ah != 2 {
		k = ah
		l = l + 16
		goto M
	}
	goto f
a:
	a5 = m.G1
	Fn936(m, a5+106680, g, a5+789)
	a = m.M
	n = 0
	t = f
	goto p
n:
	by = *(*int32)(unsafe.Add(a, uint32(y)+152))
	am = m.T0[by].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if am != 0 {
		c = am
		goto D
	}
	an = 130
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		f = ao
		g = an
		goto a
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	f = aq
	g = an
	goto a
k:
	s = 134
	aY = m.G1
	Fn936(m, aY+33363, s, aY+789)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		f = c
		g = s
		goto a
	}
	V = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		a3 = V
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		f = c
		g = s
		goto a
	}
	a3 = a2
S:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		f = c
		g = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = s
	goto a
o:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto g
F:
	if C == 0 {
		goto T
	}
	bG = m.T0[C].(func(*base.Module, int32, int32) int32)(m, i, B)
	a = m.M
	d = bG
U:
	aB = 134
	if d == 0 {
		f = c
		g = aB
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
V:
	aD = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[22])))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[23])))
	if aE < 1 {
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bI != 32 {
		goto t
	}
	aF = m.G1
	aG = aE + -1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[23]))) = aG
	j = *(*int32)(unsafe.Add(a, uint32(aF+907492+aG<<2)+1288))
	L = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(j))) = L
	bJ = m.Env.PyObject_Init(m, j, E)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	h = j
W:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
X:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aM + 1
Y:
	bL = m.G2
	p = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	q = Fn1077(m, bM, bL+431, bN, h, bO, bP, bQ)
	a = m.M
	if q == 0 {
		r = h
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	F = m.Env.PyObject_VectorcallMethod(m, bS, b+56, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if F == 0 {
		f = c
		g = aB
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto g
	}
	aX = F
	goto o
G:
	bD = m.Env.PyObject_GetAttr(m, i, B)
	a = m.M
	e = bD
	goto H
T:
	bH = m.Env.PyObject_GetAttr(m, i, B)
	a = m.M
	d = bH
	goto U
t:
	bK = *(*int32)(unsafe.Add(a, uint32(E)+152))
	aH = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	if aH != 0 {
		h = aH
		goto W
	}
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		r = aI
		goto k
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	r = aK
	goto k
}
func Fn1188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, ab, a5, v, ac, H, ad, I, ae, a6, a7, J, af, K, ag int32
	var w, a8, a9, ba, bb, bc, ah, L, N, ai, bd, aj, ak, O, k, l int32
	var be, bf, bg, bh, al, am, x, f, bi, P, bj, o, an, ao, bk, bl int32
	var bm, ap, h, aq, ar, as, bn, y, at, bo, au, bp, av, bq, br, d int32
	var Q, R, bs, aw, bt, ax, bu, bv, c, p, bw, ay, bx, by, bz, S int32
	var bA, bB, az, bC, bD, aA, bE, z, T, aB, aC, aD, aE, q, bF, aF int32
	var U, V, W, bG, bH, X, aG, bI, Y, bJ, bK, aH, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, aI, bT, bU, aJ, bV, bW, bX, bY, bZ, b0, aK, b1 int32
	var b2, b3, b4, b5, b6, aL, Z, b7, b8, n, aM, e, aN, aO, aP, aQ int32
	var aR, aS, A, B, C, aT, aa, aU, i, j, aV, aW, g, D, aX, aY int32
	var r, E, b9, ca, cb, F, aZ, a0, G, a1, a2, a3, s int32
	var cc int64
	var cd, ce, t, u float64
	_, _ = ba, cb
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	cc = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	if l3 == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto p
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto q
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 110951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30434
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+123345, b)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	a3 = m.G1
	Fn1139(m, a3+110928, 33, a3+2368)
	a = m.M
	s = 0
g:
	m.G0 = b + 80
	return s
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 110951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30434
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, E+123345, b+32)
	a = m.M
	goto e
A:
	r = k + 2
	goto d
B:
	r = k + 3
	goto d
h:
	am = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32])))
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[33])))
	bj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bi, P, bj)
	a = m.M
	if o == 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		h = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	h = o
r:
	aq = m.Env.PyObject_IsInstance(m, x, h)
	a = m.M
	if aq != -1 {
		goto D
	}
	A = h
	B = 0
	C = 34
l:
	Fn1130(m, A)
	a = m.M
	Fn1130(m, B)
	a = m.M
	aT = m.G1
	Fn1139(m, aT+110928, C, aT+2368)
	a = m.M
	aa = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aU == aa {
		g = aa
		goto i
	}
	i = aU
	j = aa
j:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		g = j
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		g = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = j
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		s = g
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		s = g
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		s = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = g
	goto g
s:
	ah = (2 - l2) & 3
	if ah == 0 {
		O = l2
		goto E
	}
	L = l2
	N = b + 72 + l2<<2
	ai = ah
F:
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if bd == 0 {
		r = L
		goto d
	}
	aj = L + 1
	ak = ai + -1
	if ak != 0 {
		L = aj
		N = N + 4
		ai = ak
		goto F
	}
	O = aj
E:
	if uint32(l2+1) < 3 {
		goto h
	}
	k = O
	l = b + 72 + O<<2
G:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if be == 0 {
		r = k
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bf != 0 {
		goto H
	}
	r = k + 1
	goto d
x:
	bb = m.G1
	bc = Fn1181(m, l3, ac, b+56, b+72, l2, v, bb+110951)
	a = m.M
	if bc < 0 {
		goto e
	}
	goto s
p:
	if l2 != 2 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto h
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	a6 = m.G1
	a7 = Fn1181(m, l3, ac, b+56, b+72, l2, v, a6+110951)
	a = m.M
	if a7 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto q
H:
	bg = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bh == 0 {
		goto B
	}
	al = k + 4
	if al != 2 {
		k = al
		l = l + 16
		goto G
	}
	goto h
t:
	A = 0
	B = aR
	C = aS
	goto l
u:
	aR = 0
	aS = 34
	goto t
C:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto M
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ao, bl)
	a = m.M
	if bm == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ap = Fn1147(m, P)
	a = m.M
	if ap == 0 {
		goto u
	}
	h = ap
	goto r
D:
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
	if aq != 0 {
		goto N
	}
	bn = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[34])))
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
O:
	if f != 0 {
		i = f
		j = y
		goto j
	}
	g = y
	goto i
N:
	bo = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[35])))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if av == 0 {
		goto P
	}
	bq = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	d = bq
Q:
	Q = 0
	R = 36
	if d == Q {
		aR = Q
		aS = R
		goto t
	}
	bs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[35])))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ax == 0 {
		goto R
	}
	bu = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, x, aw)
	a = m.M
	c = bu
S:
	if c == 0 {
		A = d
		B = Q
		C = R
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G35
	if p != bw {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G35
	if ay != bx {
		goto U
	}
	cd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ce = *(*float64)(unsafe.Add(a, uint32(d)+8))
	by = m.G31
	if base.F64_ne(ce, cd) != 0 {
		goto b
	}
	e = by
a:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		i = f
		j = e
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		i = f
		j = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = f
	j = e
	goto j
P:
	br = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	d = br
	goto Q
R:
	bv = m.Env.PyObject_GetAttr(m, x, aw)
	a = m.M
	c = bv
	goto S
m:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aM + 1
	e = n
	goto a
n:
	b8 = m.G30
	n = b8
	goto m
o:
	b7 = m.G31
	if Z == 0 {
		n = b7
		goto m
	}
	goto n
c:
	aL = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aL != 0 {
		e = aL
		goto a
	}
	A = d
	B = c
	C = R
	goto l
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = b5 - b6
	goto o
W:
	bM = m.G17
	if p != bM {
		goto X
	}
	bN = m.G31
	if d == c {
		e = bN
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G17
	if bO != bP {
		goto c
	}
	bQ = m.G30
	bR = m.G31
	bS = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bS != 0 {
		goto Y
	}
	aI = bQ
Z:
	e = aI
	goto a
b:
	bL = m.G30
	e = bL
	goto a
T:
	bC = m.G36
	if p != bC {
		goto W
	}
	bD = m.G31
	if d == c {
		e = bD
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G36
	if aA != bE {
		goto aa
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != T {
		goto ab
	}
	q = int32(uint32(z) >> 3)
ac:
	bF = m.G31
	if q == 0 {
		n = bF
		goto m
	}
	if q == 1 {
		goto V
	}
	aF = q<<2 + 8
	U = d + aF
	V = q
	W = c + aF
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bG - bH
	if uint32(V) < 2 {
		Z = X
		goto o
	}
	aG = -4
	if X == 0 {
		U = U + aG
		V = V + -1
		W = W + aG
		goto ad
	}
	Z = X
	goto o
U:
	bz = m.G36
	if ay != bz {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ae
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = m.G31
	if base.F64_ne(t, base.F64_convert_i32_s(bA*(1-S&3))) != 0 {
		goto b
	}
	e = bB
	goto a
ae:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(t)<<1) {
		goto b
	}
	az = S & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto af
	}
	if 1 < uint32(az) {
		goto b
	}
	if base.F64_lt(t, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
af:
	if az == 0 {
		goto b
	}
	if base.F64_gt(t, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bI = m.G35
	if aA != bI {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Y) {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = m.G31
	if base.F64_ne(u, base.F64_convert_i32_s(bJ*(1-Y&3))) != 0 {
		goto b
	}
	e = bK
	goto a
ab:
	aB = 3
	aC = z & aB
	if aC != T&aB {
		goto n
	}
	aD = 3
	aE = int32(uint32(z) >> (uint(aD) % 32))
	if base.B2i32(aE-int32(uint32(T)>>(uint(aD)%32)) != 0)&base.B2i32(aC != 1) != 0 {
		goto n
	}
	q = aE
	goto ac
ag:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(u)<<1) {
		goto b
	}
	aH = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aH) {
		goto b
	}
	if base.F64_lt(u, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ah:
	if aH == 0 {
		goto b
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
X:
	bT = m.G37
	if p != bT {
		goto ai
	}
	bU = m.G31
	if d == c {
		e = bU
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = m.G37
	if aJ != bV {
		goto aj
	}
	bW = Fn1189(m, d, c)
	a = m.M
	e = bW
	goto a
Y:
	aI = bR
	goto Z
ai:
	bZ = m.G38
	if p != bZ {
		goto c
	}
	b0 = m.G31
	if d == c {
		e = b0
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G38
	if aK != b1 {
		goto ak
	}
	b2 = Fn1191(m, d, c)
	a = m.M
	e = b2
	goto a
aj:
	bX = m.G38
	if aJ != bX {
		goto c
	}
	bY = Fn1190(m, d, c)
	a = m.M
	e = bY
	goto a
ak:
	b3 = m.G37
	if aK != b3 {
		goto c
	}
	b4 = Fn1192(m, d, c)
	a = m.M
	e = b4
	goto a
}
func Fn1328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bp, f, y, bq, br, ac, bs, bt, bu, bv, ad, G, bw, ae, bx, by int32
	var c, z, bz, h, bA, H, af, bB, I, ag, bC, ah, ai, bD, q, J int32
	var aj, K, ak, al, am, an, r, ao, L, N, O, bE, bF, P, ap, bG int32
	var bH, bI, bJ, s, aq, A, i, bK, bL, bM, bN, bO, B, ar, as, t int32
	var at, au, g, av, aw, ax, bP, Q, bQ, u, ay, az, bR, bS, bT, aA int32
	var bU, aB, R, bV, aC, bW, bX, j, aD, aE, bY, aF, bZ, S, b0, v int32
	var aG, aH, b1, b2, b3, aI, aJ, aK, aL, d, b4, aM, T, b5, aN, b6 int32
	var b7, k, b8, b9, U, V, aO, aP, aQ, aR, w, aS, l, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, C, a1, a2, W, a3, a4, e, ca, a5, X, cb int32
	var a6, cc, cd, n, ce, cf, Y, Z, a7, a8, a9, ba, x, bb, o, bc int32
	var bd, be, bf, bg, bh, bi, bj, D, bk, bl, aa, bm, bn, b, ab, cg int32
	var bo, E, F int32
	var p float64
	bp = m.G0
	f = bp - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bq {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
		F = 0
	}
g:
	m.G0 = f + 16
	return F
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1236(m, l0)
	a = m.M
	F = E
	goto g
a:
	ab = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == ab {
		E = ab
		goto c
	}
	bo = m.G1
	Fn1326(m)
	a = m.M
	Fn1219(m, bo+110470, b, bo+2913)
	a = m.M
	E = ab
	goto c
h:
	ca = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[36])))
	X = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if a6 == 0 {
		goto H
	}
	cc = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, X, a5)
	a = m.M
	n = cc
I:
	if n == 0 {
		goto J
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cf = m.G43
	if ce == cf {
		goto K
	}
	x = e
	bb = f + 12
	o = 0
	bc = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	bd = Fn1207(m, x, bb, bc)
	a = m.M
	if o == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto o
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	if bd != 0 {
		goto M
	}
	b = 261
	goto a
j:
	b4 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[37])))
	T = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aN == 0 {
		goto N
	}
	b6 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, T, aM)
	a = m.M
	k = b6
O:
	if k == 0 {
		goto P
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = m.G43
	if b8 == b9 {
		goto Q
	}
	w = d
	aS = f + 12
	l = 0
	aT = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	aU = Fn1207(m, w, aS, aT)
	a = m.M
	if l == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if aU != 0 {
		goto S
	}
	b = 263
	goto a
s:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		E = aJ
		goto c
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	E = aL
	goto c
t:
	bU = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[37])))
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aC == 0 {
		goto T
	}
	bW = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, R, aB)
	a = m.M
	j = bW
U:
	if j != 0 {
		goto V
	}
	b = 262
	goto a
b:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if g == 0 {
		goto t
	}
	ax = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[38])))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bP, Q, bQ)
	a = m.M
	if u == 0 {
		goto W
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		e = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ay + 1
	e = u
	goto h
d:
	g = 0
	goto b
v:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		b = z
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		b = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = z
	goto a
e:
	if 0 <= t {
		g = t
		goto b
	}
	goto v
w:
	i = m.Env.PyObject_RichCompare(m, c, h, int32(4))
	a = m.M
	if i == 0 {
		goto v
	}
	bK = m.G31
	if i == bK {
		goto x
	}
	bL = m.G30
	if i == bL {
		goto x
	}
	bM = m.G5
	if i != bM {
		goto X
	}
x:
	bN = m.G31
	B = base.B2i32(i == bN)
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		t = B
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		t = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = B
	goto e
f:
	g = base.B2i32(0 < A)
	goto b
l:
	if s == 0 {
		g = H
		goto b
	}
	if q&2 != 0 {
		goto Z
	}
	aq = s
aa:
	A = aq
	goto f
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = bI - bJ
	goto l
G:
	if l2 != 0 {
		goto s
	}
	b = 263
	goto a
F:
	if l2 != 0 {
		goto t
	}
	b = 261
	goto a
E:
	br = m.G5
	if l2 == br {
		goto ac
	}
	ac = 258
	if l2 == 0 {
		b = ac
		goto a
	}
	bs = m.G1
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.Env.PyErr_SetString(m, bu, bs+34336)
	a = m.M
	b = ac
	goto a
ac:
	bv = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[36])))
	G = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ae == 0 {
		goto ad
	}
	bx = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, G, ad)
	a = m.M
	c = bx
ae:
	z = 260
	if c == 0 {
		b = z
		goto a
	}
	bz = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[40])))
	bA = m.G5
	if h == bA {
		goto y
	}
	H = 0
	if c == h {
		g = H
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G35
	if af != bB {
		goto af
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(I) {
		goto ag
	}
	ag = 1
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_gt(p, base.F64_convert_i32_s(bC*(ag-I&3))) != 0 {
		g = ag
		goto b
	}
	goto d
ad:
	by = m.Env.PyObject_GetAttr(m, G, ad)
	a = m.M
	c = by
	goto ae
y:
	bG = m.Env.PyObject_RichCompare(m, c, h, int32(4))
	a = m.M
	bH = Fn1329(m, bG)
	a = m.M
	t = bH
	goto e
af:
	bD = m.G36
	if af != bD {
		goto y
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if q != J {
		goto ah
	}
	r = int32(uint32(q) >> 3)
ai:
	if r == 0 {
		g = H
		goto b
	}
	if r == 1 {
		goto ab
	}
	ao = r<<2 + 8
	L = c + ao
	N = r
	O = h + ao
aj:
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bE - bF
	if uint32(N) < 2 {
		s = P
		goto l
	}
	ap = -4
	if P == 0 {
		L = L + ap
		N = N + -1
		O = O + ap
		goto aj
	}
	s = P
	goto l
ag:
	if uint64(base.I64_reinterpret_f64(p)<<1) < 18437736874454810624 {
		goto ak
	}
	if base.F64_gt(p, float64(0)) == 0 {
		goto d
	}
	g = 1
	goto b
ak:
	ah = I & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto al
	}
	ai = 1
	if uint32(ai) < uint32(ah) {
		g = ai
		goto b
	}
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto w
al:
	if ah == 0 {
		goto d
	}
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto w
	}
	g = 1
	goto b
ah:
	aj = 3
	K = q & aj
	ak = J & aj
	if !(uint32(K) <= uint32(ak)) {
		A = -1
		goto f
	}
	if !(uint32(ak) <= uint32(K)) {
		A = 1
		goto f
	}
	al = 3
	am = int32(uint32(q) >> (uint(al) % 32))
	an = (am - int32(uint32(J)>>(uint(al)%32))) * (1 - K)
	if an != 0 {
		A = an
		goto f
	}
	r = am
	goto ai
Z:
	aq = 0 - s
	goto aa
X:
	bO = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	B = bO
	goto Y
W:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto z
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, az, bS)
	a = m.M
	if bT != 0 {
		goto am
	}
	b = 261
	goto a
z:
	aA = Fn1224(m, Q)
	a = m.M
	if aA != 0 {
		e = aA
		goto h
	}
	b = 261
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
T:
	bX = m.Env.PyObject_GetAttr(m, R, aB)
	a = m.M
	j = bX
	goto U
V:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bY = m.G5
	if j == bY {
		goto s
	}
	aF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[38])))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[41])))
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, S, b0)
	a = m.M
	if v == 0 {
		goto an
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		d = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aG + 1
	d = v
	goto j
an:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto B
	}
	b1 = m.G11
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aH, b2)
	a = m.M
	if b3 != 0 {
		goto ao
	}
	b = 263
	goto a
B:
	aI = Fn1224(m, S)
	a = m.M
	if aI != 0 {
		d = aI
		goto j
	}
	b = 263
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
N:
	b7 = m.Env.PyObject_GetAttr(m, T, aM)
	a = m.M
	k = b7
	goto O
P:
	W = 263
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		b = W
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		b = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = W
	goto a
Q:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aO + 1
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aP + 1
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	w = U
	aS = f + 8
	l = V
	aT = 2
	goto R
S:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	F = aU
	goto g
H:
	cd = m.Env.PyObject_GetAttr(m, X, a5)
	a = m.M
	n = cd
	goto I
J:
	aa = 261
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		b = aa
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		b = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = aa
	goto a
K:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a7 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a7 + 1
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
as:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	x = Y
	bb = f + 8
	o = Z
	bc = 2
	goto L
M:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	F = bd
	goto g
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
	Fn1370(m, bY+33520, k, bY+2819)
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
	ch = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[42])))
	ag = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[43])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[44])))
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
	m.Env.PyErr_SetString(m, b4, b2+34336)
	a = m.M
	k = aD
	goto a
T:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l == 0 {
		aE = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = aE + 116176
		b5 = m.G27
		b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
		b7 = m.Env.PyErr_Format(m, b6, aE+11168, c)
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
	ba = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[45])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[47])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[48])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[49])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cM
	p = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[51])))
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
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, ag, bl, v, ah, K, ai, L, aj, N, bm, bn, O, ak, P int32
	var al, w, bo, bp, bq, Q, br, bs, am, R, S, an, bt, ao, ap, T int32
	var l, n, bu, bv, bw, bx, aq, by, U, x, bz, bA, bB, bC, V, bD int32
	var ar, o, bE, bF, bG, y, bH, W, as, at, bI, X, bJ, p, au, av int32
	var bK, bL, bM, aw, g, bN, bO, Y, Z, ax, ay, az, aA, h, f, aB int32
	var aC, bP, q, aD, c, aE, aF, aa, aG, aH, aI, aJ, bQ, bR, bS, z int32
	var bT, bU, bV, aK, ab, bW, bX, r, ac, aL, aM, aN, bY, bZ, s, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, e int32
	var d, A, a4, a5, a6, ad, a7, B, C, b0, D, ae, E, af, a8, j int32
	var k, a9, ba, i, F, bb, bc, G, bd, be, t, H, b1, b2, b3, I int32
	var bf, bg, J, bh, bi, bj, u int32
	var b4 int64
	_, _ = bq, b3
	bk = m.G0
	b = bk - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ag = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	b4 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto o
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 71068
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30434
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, w+123345, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bj = m.G1
	Fn1370(m, bj+71054, 1171, bj+2819)
	a = m.M
	u = 0
e:
	m.G0 = b + 96
	return u
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 71068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, H+123345, b+32)
	a = m.M
	goto c
E:
	t = l + 2
	goto b
F:
	t = l + 3
	goto b
f:
	by = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[54])))
	bB = m.Env.PyObject_GetOptionalAttr(m, U, bA, b+64)
	a = m.M
	if bB != 0 {
		goto G
	}
	bC = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < V {
		y = V
		goto q
	}
	bD = m.G5
	ar = V + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ar
	y = ar
q:
	bH = m.G5
	if 1073741823 < y {
		i = bH
		goto g
	}
	W = m.G5
	as = y + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = as
	D = W
	ae = as
	E = 0
	af = W
H:
	if 1073741823 < ae {
		j = D
		k = E
		goto j
	}
	a8 = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = a8
	if a8 != 0 {
		j = D
		k = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	j = D
	k = E
j:
	if k == 0 {
		i = j
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		i = j
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		i = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = j
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		u = i
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		u = i
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		u = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	u = i
	goto e
r:
	am = (2 - l2) & 3
	if am == 0 {
		T = l2
		goto I
	}
	R = l2
	S = b + 56 + l2<<2
	an = am
J:
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if bt == 0 {
		t = R
		goto b
	}
	ao = R + 1
	ap = an + -1
	if ap != 0 {
		R = ao
		S = S + 4
		an = ap
		goto J
	}
	T = ao
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = T
	n = b + 56 + T<<2
K:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if bu == 0 {
		t = l
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bv != 0 {
		goto L
	}
	t = l + 1
	goto b
B:
	Q = 0
	br = m.G1
	bs = Fn1495(m, l3, ah, b+64, Q, b+56, l2, v, br+71068, Q)
	a = m.M
	if bs < Q {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto f
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = 0
	bm = m.G1
	bn = Fn1495(m, l3, ah, b+64, N, b+56, l2, v, bm+71068, N)
	a = m.M
	if bn < N {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
C:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto p
L:
	bw = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bw == 0 {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bx == 0 {
		goto F
	}
	aq = l + 4
	if aq != 2 {
		l = aq
		n = n + 16
		goto K
	}
	goto f
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	D = B
	ae = b0
	E = C
	af = o
	goto H
s:
	a7 = m.G1
	Fn1370(m, a7+71054, 1180, a7+2819)
	a = m.M
	B = 0
	C = c
	goto h
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	a6 = m.G1
	Fn1370(m, a6+71054, e, a6+2819)
	a = m.M
	ad = 0
	if o == ad {
		j = ad
		k = d
		goto j
	}
	B = ad
	C = d
	goto h
Q:
	at = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[42])))
	X = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[55])))
	bJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bI, X, bJ)
	a = m.M
	if p == 0 {
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		g = p
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
	g = p
t:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bO = m.G43
	if bN == bO {
		goto S
	}
	h = g
	f = 0
	aB = b + 64 | 4
	aC = -2147483646
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bP = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if q == 0 {
		goto U
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
V:
	c = m.Env.PyObject_Vectorcall(m, h, aB, aC, q)
	a = m.M
	if f == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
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
	if c != 0 {
		goto W
	}
	e = 1178
	d = 0
	goto a
G:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o == 0 {
		e = 1176
		d = x
		goto a
	}
	bE = m.G5
	if o != bE {
		goto Q
	}
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	y = bG
	goto q
R:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto w
	}
	bK = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, av, bL)
	a = m.M
	if bM != 0 {
		goto X
	}
	e = 1178
	d = x
	goto a
w:
	aw = Fn1373(m, X)
	a = m.M
	if aw != 0 {
		g = aw
		goto t
	}
	e = 1178
	d = x
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
Z:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	h = Y
	f = Z
	aB = b + 64
	aC = 3
	goto T
y:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	e = a2
	d = a3
	goto a
U:
	if f == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if aX <= 1073741823 {
		goto aa
	}
	e = 1178
	d = 0
	goto a
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+87)))
	if bR&32 != 0 {
		goto ab
	}
	bS = m.G1
	z = m.Env.PyObject_Repr(m, U)
	a = m.M
	if z != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto s
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU <= 1073741823 {
		goto ad
	}
	B = c
	C = c
	goto h
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[49])))
	bU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bV = m.G17
	if bU != bV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
af:
	ab = 1180
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[57])))
	r = Fn1598(m, b+92, bX)
	a = m.M
	if r == 0 {
		e = ab
		d = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bY = m.G25
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	s = Fn1362(m, bZ, b+68, -2147483647)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	if s == 0 {
		e = ab
		d = c
		goto a
	}
	aQ = 0
	Fn1403(m, s, aQ, aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		e = ab
		d = c
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	aT = 1180
	if aS == 0 {
		a1 = s
		a2 = aT
		a3 = c
		goto y
	}
	e = aT
	d = c
	goto a
ae:
	aK = Fn1496(m, z, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	if aK == 0 {
		goto s
	}
	goto af
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
	B = c
	C = c
	goto h
aa:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	aZ = 0
	a0 = 1178
	if aY != 0 {
		e = a0
		d = aZ
		goto a
	}
	a1 = h
	a2 = a0
	a3 = aZ
	goto y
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
	ba = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bP = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 92659
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, q+123345, b)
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
	Fn2373(m, a7+92634, 624, a7+2299)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 92659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30434
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, y+123345, b+32)
	a = m.M
	goto g
e:
	bs = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[61])))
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
	g = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[62])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[63])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[64])))
	K = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[65])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[66])))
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
	bc = Fn2868(m, l3, l1+l2<<2, b+64, b+96, l2, E, bb+92659)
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
	Fn2373(m, aP+92634, 631, aP+2299)
	a = m.M
	e = 0
	goto f
a:
	aM = m.G1
	Fn2373(m, aM+92634, 636, aM+2299)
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
	Fn2373(m, aJ+92634, 631, aJ+2299)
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
	Fn2373(m, bp+51838, c, bp+2299)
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
	aX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[66])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[64])))
	V = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[71])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[68])))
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
	m.Env.PyErr_SetString(m, bw, bu+78268)
	a = m.M
	c = aa
	goto a
P:
	ab = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[64])))
	O = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[67])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[61])))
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
	an = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[69])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[66])))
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
	s = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[70])))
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
	v = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[70])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bP = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 92628
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, q+123345, b)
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
	Fn2373(m, a7+92603, 918, a7+2299)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 92628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30434
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, y+123345, b+32)
	a = m.M
	goto g
e:
	bs = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[61])))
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
	g = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[62])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[72])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[64])))
	K = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[65])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[66])))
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
	bc = Fn2868(m, l3, l1+l2<<2, b+64, b+96, l2, E, bb+92628)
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
	Fn2373(m, aP+92603, 925, aP+2299)
	a = m.M
	e = 0
	goto f
a:
	aM = m.G1
	Fn2373(m, aM+92603, 930, aM+2299)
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
	Fn2373(m, aJ+92603, 925, aJ+2299)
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
	Q = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[73])))
	if 7 < Q {
		goto P
	}
	br = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if br != 176 {
		goto P
	}
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[73]))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(bi+926020+Q<<2+2060))) = l0
	return
O:
	return
P:
	bs = *(*int32)(unsafe.Add(a, uint32(bh)+160))
	m.T0[bs].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto O
}
func Fn3631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bi, b, bj, N, O, ab, bk, bl, j, z, bm, bn, bo, A, ac int32
	var f, ad, s, bp, P, k, bq, ae, Q, B, br, bs, bt, af, ag, ah int32
	var R, ai, bu, C, c, d, aj, ak, bv, bw, l, al, am, bx, an, D int32
	var ao, ap, aq, ar, as, at, t, by, au, bz, E, F, n, i, bA, av int32
	var bB, bC, bD, bE, bF, S, bG, aw, T, ax, bH, ay, U, az, bI, bJ int32
	var V, W, w, bK, e, aA, bL, bM, o, aB, bN, bO, x, aC, aD, aE int32
	var aF, aG, bP, p, u, h, v, aH, G, aI, aJ, aK, aL, aM, aN, H int32
	var aO, aP, I, aQ, aR, J, aS, aT, aU, aV, bQ, aW, X, aX, aY, Y int32
	var aZ, a0, Z, a1, a2, a3, K, a4, a5, a6, a7, a8, a9, ba, q, r int32
	var bb, bc, bd, be, g, L, bf, bg, bh, y int32
	var bR int64
	_, _ = bo, bt
	aa = 0
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bj = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == aa {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 68014
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 123923
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+123345, b)
	a = m.M
a:
	bh = m.G1
	Fn3437(m, bh+67993, 62, bh+1025)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
G:
	ak = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	l = m.Env.PyObject_VectorcallMethod(m, bw, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	bx = m.G1
	if l == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)+92))
	D = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = C
	if D == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	if c == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		g = l
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		g = l
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at == 0 {
		bd = l
		be = d
		goto x
	}
	g = l
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == 0 {
		y = g
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		y = g
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		y = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = g
	goto e
I:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
J:
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
K:
	bu = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	C = k
	c = R
	d = bu
	goto v
L:
	if j == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(s)+92))
	P = bp
M:
	k = *(*int32)(unsafe.Add(a, uint32(P)))
	if k == 0 {
		goto N
	}
	bq = m.G5
	if k != bq {
		goto I
	}
N:
	ae = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ae != 0 {
		P = ae
		goto M
	}
	Q = 0
	C = Q
	c = Q
	d = Q
	goto v
t:
	if l2 != 1 {
		goto F
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	f = A
	goto j
u:
	bk = m.G1
	bl = Fn3632(m, l3, l1+l2<<2, b+56, b+52, l2, N, bk+68014)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bl < 0 {
		goto L
	}
	if l2 != 0 {
		f = j
		goto j
	}
	if j != 0 {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 68014
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 123923
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+123345, b+32)
	a = m.M
	goto a
E:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto u
x:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	g = bd
	goto b
H:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	by = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bz = m.G69
	if au != 0 {
		goto Q
	}
	p = 0
	u = 64
	h = t
	v = by + 1025
c:
	aH = *(*int32)(unsafe.Add(a, uint32(s)+92))
	G = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = C
	if G == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if h == 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bQ = m.G1
	Fn3437(m, bQ+67993, u, v)
	a = m.M
	aW = 0
	if p != 0 {
		q = aW
		r = p
		goto d
	}
	g = aW
	goto b
d:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		g = q
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	if bc != 0 {
		g = q
		goto b
	}
	bd = q
	be = r
	goto x
R:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	K = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = C
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	if K == a4 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if d == 0 {
		q = x
		r = e
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		q = x
		r = e
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		q = x
		r = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = x
	r = e
	goto d
Q:
	if l != 0 {
		goto S
	}
	E = 64
T:
	if l != 0 {
		goto U
	}
	F = bx + 1025
V:
	n = *(*int32)(unsafe.Add(a, uint32(au)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	if n == i {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bA)+84))
	if av&67108864 == 0 {
		goto W
	}
	bB = Fn3633(m, n, i)
	a = m.M
	V = bB
B:
	if V != 0 {
		goto f
	}
	p = 0
	u = E
	h = t
	v = F
	goto c
S:
	E = 0
	goto T
U:
	F = 0
	goto V
f:
	W = m.G1
	Fn3437(m, W+67993, E, F)
	a = m.M
	Fn3634(m, s, b+76, b+72, b+68)
	a = m.M
	w = 0
	bK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[77])))
	e = Fn3420(m, bK, w, w, w, w)
	a = m.M
	if e != 0 {
		goto X
	}
	p = 0
	u = 66
	h = w
	v = W + 1025
	goto c
W:
	bC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+84))
	if -1 < bD {
		goto g
	}
	if -1 < av {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if bE&1073741824 == 0 {
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bF&64 == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if S == 0 {
		goto Y
	}
	bG = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if 1 <= aw {
		goto Z
	}
	p = 0
	u = 64
	h = t
	v = bG + 1025
	goto c
g:
	bJ = m.Env.PyErr_GivenExceptionMatches(m, n, i)
	a = m.M
	V = bJ
	goto B
Y:
	U = n
aa:
	if U == 0 {
		goto ab
	}
	az = *(*int32)(unsafe.Add(a, uint32(U)+128))
	if az == i {
		goto f
	}
	U = az
	goto aa
Z:
	T = S + 16
	ax = aw
ac:
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if bH == i {
		goto f
	}
	ay = ax + -1
	if ay != 0 {
		T = T + 4
		ax = ay
		goto ac
	}
	p = 0
	u = E
	h = t
	v = F
	goto c
ab:
	bI = m.G14
	V = base.B2i32(i == bI)
	goto B
X:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
ad:
	bL = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	bM = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[78])))
	if o == 0 {
		aG = e
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
af:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[76])))
	x = m.Env.PyObject_VectorcallMethod(m, bO, b+56, int32(-2147483646), o)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto D
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if x != 0 {
		goto R
	}
	aG = 0
ae:
	bP = m.G1
	p = e
	u = 68
	h = aG
	v = bP + 1025
	goto c
}
func Fn4870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, ac, a5, v, ad, J, ae, K, af, a6, a7, L, ag, N, ah int32
	var w, a8, a9, ba, bb, bc, ai, O, P, aj, bd, ak, al, Q, i, j int32
	var be, bf, bg, bh, am, an, x, f, bi, R, bj, o, ao, ap, bk, bl int32
	var bm, aq, g, ar, as, at, bn, au, bo, av, bp, bq, d, S, T, br int32
	var aw, bs, ax, bt, bu, c, p, bv, ay, bw, bx, by, U, bz, bA, az int32
	var bB, bC, aA, bD, y, V, aB, aC, aD, aE, q, bE, aF, W, X, Y int32
	var bF, bG, Z, aG, bH, aa, bI, bJ, aH, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, aI, bS, bT, aJ, bU, bV, bW, bX, bY, bZ, aK, b0, b1, b2, b3 int32
	var b4, z, aL, b5, b6, aM, ab, b7, b8, k, aN, e, aO, aP, aQ, aR int32
	var aS, aT, A, B, C, aU, b9, D, E, l, n, aV, aW, h, F, aX int32
	var aY, r, G, ca, cb, cc, H, aZ, a0, I, a1, a2, a3, s int32
	var cd int64
	var ce, cf, t, u float64
	_, _ = ba, cc
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	cd = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	if l3 == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto p
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 110951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30434
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+123345, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	a3 = m.G1
	Fn4778(m, a3+110801, 36, a3+2490)
	a = m.M
	s = 0
g:
	m.G0 = b + 80
	return s
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 110951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30434
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, G+123345, b+32)
	a = m.M
	goto e
B:
	r = i + 2
	goto d
C:
	r = i + 3
	goto d
h:
	an = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[81])))
	R = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[82])))
	bj = *(*int32)(unsafe.Add(a, uint32(R)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bi, R, bj)
	a = m.M
	if o == 0 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		g = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
	g = o
r:
	ar = m.Env.PyObject_IsInstance(m, x, g)
	a = m.M
	if ar != -1 {
		goto E
	}
	A = g
	B = 0
	C = 37
j:
	Fn4765(m, A)
	a = m.M
	Fn4765(m, B)
	a = m.M
	aU = m.G1
	Fn4778(m, aU+110801, C, aU+2490)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = b9
	E = 0
s:
	if D == 0 {
		h = E
		goto k
	}
	l = D
	n = E
l:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		h = n
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		h = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		s = h
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		s = h
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		s = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = h
	goto g
t:
	ai = (2 - l2) & 3
	if ai == 0 {
		Q = l2
		goto F
	}
	O = l2
	P = b + 72 + l2<<2
	aj = ai
G:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		r = O
		goto d
	}
	ak = O + 1
	al = aj + -1
	if al != 0 {
		O = ak
		P = P + 4
		aj = al
		goto G
	}
	Q = ak
F:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = Q
	j = b + 72 + Q<<2
H:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if be == 0 {
		r = i
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bf != 0 {
		goto I
	}
	r = i + 1
	goto d
y:
	bb = m.G1
	bc = Fn4864(m, l3, ad, b+56, b+72, l2, v, bb+110951)
	a = m.M
	if bc < 0 {
		goto e
	}
	goto t
p:
	if l2 != 2 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto h
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	a6 = m.G1
	a7 = Fn4864(m, l3, ad, b+56, b+72, l2, v, a6+110951)
	a = m.M
	if a7 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto q
I:
	bg = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bh == 0 {
		goto C
	}
	am = i + 4
	if am != 2 {
		i = am
		j = j + 16
		goto H
	}
	goto h
u:
	A = 0
	B = aS
	C = aT
	goto j
v:
	aS = 0
	aT = 37
	goto u
D:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto N
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ap, bl)
	a = m.M
	if bm == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aq = Fn4818(m, R)
	a = m.M
	if aq == 0 {
		goto v
	}
	g = aq
	goto r
E:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if ar == 0 {
		goto O
	}
	bn = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[83])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if av == 0 {
		goto P
	}
	bp = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	d = bp
Q:
	S = 0
	T = 38
	if d == S {
		aS = S
		aT = T
		goto u
	}
	br = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[83])))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ax == 0 {
		goto R
	}
	bt = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, x, aw)
	a = m.M
	c = bt
S:
	if c == 0 {
		A = d
		B = S
		C = T
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G35
	if p != bv {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G35
	if ay != bw {
		goto U
	}
	ce = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cf = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bx = m.G31
	if base.F64_ne(cf, ce) != 0 {
		goto b
	}
	e = bx
a:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		l = f
		n = e
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		l = f
		n = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	n = e
	goto l
m:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aN + 1
	e = k
	goto a
n:
	b8 = m.G30
	k = b8
	goto m
o:
	b7 = m.G31
	if ab == 0 {
		k = b7
		goto m
	}
	goto n
c:
	aM = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aM != 0 {
		e = aM
		goto a
	}
	A = d
	B = c
	C = T
	goto j
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = b5 - b6
	goto o
O:
	b4 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[84])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		D = f
		E = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aL + 1
	D = f
	E = z
	goto s
P:
	bq = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	d = bq
	goto Q
R:
	bu = m.Env.PyObject_GetAttr(m, x, aw)
	a = m.M
	c = bu
	goto S
W:
	bL = m.G17
	if p != bL {
		goto X
	}
	bM = m.G31
	if d == c {
		e = bM
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = m.G17
	if bN != bO {
		goto c
	}
	bP = m.G30
	bQ = m.G31
	bR = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bR != 0 {
		goto Y
	}
	aI = bP
Z:
	e = aI
	goto a
b:
	bK = m.G30
	e = bK
	goto a
T:
	bB = m.G36
	if p != bB {
		goto W
	}
	bC = m.G31
	if d == c {
		e = bC
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G36
	if aA != bD {
		goto aa
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != V {
		goto ab
	}
	q = int32(uint32(y) >> 3)
ac:
	bE = m.G31
	if q == 0 {
		k = bE
		goto m
	}
	if q == 1 {
		goto V
	}
	aF = q<<2 + 8
	W = d + aF
	X = q
	Y = c + aF
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	bG = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bF - bG
	if uint32(X) < 2 {
		ab = Z
		goto o
	}
	aG = -4
	if Z == 0 {
		W = W + aG
		X = X + -1
		Y = Y + aG
		goto ad
	}
	ab = Z
	goto o
U:
	by = m.G36
	if ay != by {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(U) {
		goto ae
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = m.G31
	if base.F64_ne(t, base.F64_convert_i32_s(bz*(1-U&3))) != 0 {
		goto b
	}
	e = bA
	goto a
ae:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(t)<<1) {
		goto b
	}
	az = U & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto af
	}
	if 1 < uint32(az) {
		goto b
	}
	if base.F64_lt(t, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
af:
	if az == 0 {
		goto b
	}
	if base.F64_gt(t, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bH = m.G35
	if aA != bH {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aa) {
		goto ag
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bJ = m.G31
	if base.F64_ne(u, base.F64_convert_i32_s(bI*(1-aa&3))) != 0 {
		goto b
	}
	e = bJ
	goto a
ab:
	aB = 3
	aC = y & aB
	if aC != V&aB {
		goto n
	}
	aD = 3
	aE = int32(uint32(y) >> (uint(aD) % 32))
	if base.B2i32(aE-int32(uint32(V)>>(uint(aD)%32)) != 0)&base.B2i32(aC != 1) != 0 {
		goto n
	}
	q = aE
	goto ac
ag:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(u)<<1) {
		goto b
	}
	aH = aa & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aH) {
		goto b
	}
	if base.F64_lt(u, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ah:
	if aH == 0 {
		goto b
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
X:
	bS = m.G37
	if p != bS {
		goto ai
	}
	bT = m.G31
	if d == c {
		e = bT
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G37
	if aJ != bU {
		goto aj
	}
	bV = Fn4871(m, d, c)
	a = m.M
	e = bV
	goto a
Y:
	aI = bQ
	goto Z
ai:
	bY = m.G38
	if p != bY {
		goto c
	}
	bZ = m.G31
	if d == c {
		e = bZ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = m.G38
	if aK != b0 {
		goto ak
	}
	b1 = Fn4873(m, d, c)
	a = m.M
	e = b1
	goto a
aj:
	bW = m.G38
	if aJ != bW {
		goto c
	}
	bX = Fn4872(m, d, c)
	a = m.M
	e = bX
	goto a
ak:
	b2 = m.G37
	if aK != b2 {
		goto c
	}
	b3 = Fn4874(m, d, c)
	a = m.M
	e = b3
	goto a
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
	Fn5024(m, a1+89485, f, a1+2224)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[85])))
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
	m.Env.PyErr_SetString(m, a8, a6+78268)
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
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[86])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[87])))
	D = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[88])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[89])))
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
	an = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
	F = Fn5496(m, b+92, b+96, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94]))) = F
	if F == E {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	w = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[91])))
	at = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	au = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	H = Fn5496(m, b+88, b+96, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97]))) = H
	if H == G {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	x = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	ax = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[92])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	J = Fn5496(m, b+84, b+96, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100]))) = J
	if J == I {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	y = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[91])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[102])))
	L = Fn5496(m, b+80, b+96, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[103]))) = L
	if L == K {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	z = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[91])))
	aF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	O = Fn5496(m, b+76, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106]))) = O
	if O == N {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	A = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[91])))
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[92])))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	Q = Fn5496(m, b+72, b+96, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[109]))) = Q
	if Q == P {
		goto a
	}
	k = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	cq = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(cq, int64(32))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	R = Fn5496(m, b+68, b+96, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115]))) = R
	if R == 0 {
		goto a
	}
	l = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	cr = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(cr, int64(32))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	S = Fn5496(m, b+64, b+96, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117]))) = S
	if S == 0 {
		goto a
	}
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	T = Fn5496(m, b+60, b+96, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124]))) = T
	if T == 0 {
		goto a
	}
	i = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	U = Fn5496(m, b+56, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	cs = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(cs, int64(32))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	V = Fn5496(m, b+52, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133]))) = V
	if V == 0 {
		goto a
	}
	s = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135])))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	W = Fn5496(m, b+48, b+96, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137]))) = W
	if W == 0 {
		goto a
	}
	e = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	X = Fn5496(m, b+44, b+96, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))) = X
	if X == 0 {
		goto a
	}
	o = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bu
	ct = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(ct, int64(32))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	Y = Fn5496(m, b+40, b+96, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))) = Y
	if Y == 0 {
		goto a
	}
	g = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	Z = Fn5496(m, b+36, b+96, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155]))) = Z
	if Z == 0 {
		goto a
	}
	p = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH
	cu = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(cu, int64(32))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	aa = Fn5496(m, b+32, b+96, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157]))) = aa
	if aa == 0 {
		goto a
	}
	q = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bM
	cv = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(cv, int64(32))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[91])))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[113])))
	bP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132])))
	ab = Fn5496(m, b+28, b+96, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159]))) = ab
	if ab == 0 {
		goto a
	}
	j = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	ac = Fn5496(m, b+24, b+96, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163]))) = ac
	if ac == 0 {
		goto a
	}
	r = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bY
	cw = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(cw, int64(32))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113])))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	ad = Fn5496(m, b+20, b+96, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165]))) = ad
	if ad == 0 {
		goto a
	}
	d = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cx
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cb
	ae = Fn5496(m, b+16, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	af = Fn5496(m, b+12, b+96, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183]))) = af
	if af == 0 {
		goto a
	}
	t = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91])))
	co = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[185])))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[186])))
	ag = Fn5496(m, b+8, b+96, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[187]))) = ag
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
	bj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bY = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[189])))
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
	bl = Fn6475(m, l3, l1+l2<<2, b+64, b+56, X, F, bk+48936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 48936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 123923
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, C+123345, b+32)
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
	Fn6319(m, bh+48918, 68, bh+2770)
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
	Fn6319(m, a0+48918, k, a0+2770)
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
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[190])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[191])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 48936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 123923
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+123345, b)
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
	bz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[192])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[193])))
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
	i = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[194])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[195])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bY = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[189])))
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
	bl = Fn6475(m, l3, l1+l2<<2, b+64, b+56, X, F, bk+92153)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 92153
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 123923
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, C+123345, b+32)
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
	Fn6319(m, bh+92135, 96, bh+2770)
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
	Fn6319(m, a0+92135, k, a0+2770)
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
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[190])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[191])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 92153
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 123923
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+123345, b)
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
	bz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[192])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[193])))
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
	i = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[194])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[196])))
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
func Fn8138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, bm, b, c, bn, bo, Y, bp, bq, br, bs, Z, G, bt, aa, bu int32
	var bv, h, bw, ab, bx, ac, by, bz, f, ad, ae, af, bA, bB, bC, bD int32
	var ag, ah, ai, aj, ak, bE, al, H, bF, am, bG, bH, e, an, ao, ap int32
	var bI, bJ, I, aq, J, ar, as, at, au, bK, K, k, bL, av, L, aw int32
	var N, ax, bM, p, q, r, bN, ay, O, bO, az, bP, bQ, g, aA, bR int32
	var bS, bT, s, aB, P, aC, aD, aE, aF, aG, aH, aI, Q, aJ, aK, y int32
	var aL, aM, aN, aO, aP, l, z, n, A, aQ, bU, B, o, j, bV, aR int32
	var bW, bX, bY, bZ, b0, R, aS, S, aT, b1, aU, T, aV, b2, b3, U int32
	var V, aW, W, b4, aX, b5, b6, b7, b8, aY, b9, ca, cb, cc, X, i int32
	var aZ, C, a0, a1, a2, a3, a4, a5, d, D, a6, a7, u, E, a8, a9 int32
	var F, ba, bb, cd, bc, v, w, x, bd, be, bf, bg, bh, bi, bj, bk int32
	var ce, cf, bl int32
	t = 0
	bm = m.G0
	b = bm - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bn {
	case 0:
		goto z
	case 1:
		goto A
	default:
		bl = t
	}
B:
	m.G0 = b + 32
	return bl
r:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bl = cf
	goto B
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	goto r
b:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		goto e
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = bk + 1
	goto e
s:
	if v == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	if w == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	if x == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cd == 0 {
		goto e
	}
	bc = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, bc+47292, u, bc+1478)
	a = m.M
	goto e
a:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D == 0 {
		u = d
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		u = d
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		u = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = d
	goto c
f:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bU = m.G70
	B = 187
	if aQ == A {
		i = B
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if o == j {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if aR&67108864 == 0 {
		goto C
	}
	bW = Fn8139(m, o, j)
	a = m.M
	U = bW
t:
	if U == 0 {
		i = B
		goto d
	}
l:
	V = m.G1
	Fn7957(m, V+47264, 187, V+1478)
	a = m.M
	Fn8136(m, l1, b+20, b+24, b+16)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[197])))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aX == 0 {
		goto D
	}
	b5 = m.G31
	b6 = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, W, aW, b5)
	a = m.M
	aY = b6
E:
	if 0 <= aY {
		goto F
	}
	i = 192
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = z
	if C == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if n == 0 {
		d = i
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		d = i
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = i
	goto a
A:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 != 0 {
		v = aO
		w = aN
		x = aP
		goto s
	}
	l = aO
	z = aN
	n = aP
	goto f
z:
	bo = m.G5
	if l2 == bo {
		goto G
	}
	Y = 183
	if l2 == 0 {
		d = Y
		goto a
	}
	bp = m.G1
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+78268)
	a = m.M
	d = Y
	goto a
G:
	bs = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[198])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aa == 0 {
		goto H
	}
	bu = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, G, Z)
	a = m.M
	h = bu
I:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		goto J
	}
	u = 184
	goto c
H:
	bv = m.Env.PyObject_GetAttr(m, G, Z)
	a = m.M
	h = bv
	goto I
J:
	bw = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[199])))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ac == 0 {
		goto K
	}
	by = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, h, ab)
	a = m.M
	f = by
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	ad = 184
	if f == 0 {
		d = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bA = m.G31
	if f == bA {
		goto v
	}
	bB = m.G30
	if f == bB {
		goto v
	}
	bC = m.G5
	if f != bC {
		goto M
	}
v:
	bD = m.G31
	ah = base.B2i32(f == bD)
N:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto w
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	if ah == ak {
		goto b
	}
	bE = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[198])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if am == 0 {
		goto O
	}
	bG = m.T0[am].(func(*base.Module, int32, int32) int32)(m, H, al)
	a = m.M
	e = bG
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	an = 185
	if e == 0 {
		d = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
Q:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	I = m.Env.PyObject_VectorcallMethod(m, bJ, b+8, int32(-2147483647), ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq < 1073741824 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
o:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	if I == au {
		d = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	K = bK
S:
	k = *(*int32)(unsafe.Add(a, uint32(K)))
	if k == 0 {
		goto T
	}
	bL = m.G5
	if k != bL {
		goto U
	}
T:
	av = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if av != 0 {
		K = av
		goto S
	}
	L = 0
	p = L
	q = L
	r = L
V:
	bN = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[201])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if az == 0 {
		goto W
	}
	bP = m.T0[az].(func(*base.Module, int32, int32) int32)(m, O, ay)
	a = m.M
	g = bP
X:
	if g == 0 {
		l = p
		z = q
		n = r
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA + 1
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	s = m.Env.PyObject_VectorcallMethod(m, bT, b+8, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if aB < 1073741824 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
p:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	if s == aF {
		l = p
		z = q
		n = r
		goto f
	}
	aG = Fn8133(m, l0, s, b+28)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if aG == 1 {
		goto aa
	}
	if aG != 0 {
		l = p
		z = q
		n = r
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	v = p
	w = q
	x = r
	goto s
K:
	bz = m.Env.PyObject_GetAttr(m, h, ab)
	a = m.M
	f = bz
	goto L
M:
	ag = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ag < 0 {
		d = ad
		goto a
	}
	ah = ag
	goto N
O:
	bH = m.Env.PyObject_GetAttr(m, H, al)
	a = m.M
	e = bH
	goto P
R:
	J = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	as = J
ac:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto o
ab:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto o
	}
	as = ar
	goto ac
U:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aw + 1
ad:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
ae:
	bM = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	p = N
	q = k
	r = bM
	goto V
W:
	bQ = m.Env.PyObject_GetAttr(m, O, ay)
	a = m.M
	g = bQ
	goto X
Z:
	P = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aD = P
ag:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto p
af:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC
	goto ag
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto r
C:
	bX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if -1 < bY {
		goto g
	}
	if -1 < aR {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if bZ&1073741824 == 0 {
		goto g
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if b0&64 == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if R == 0 {
		goto ah
	}
	aS = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aS < 1 {
		i = B
		goto d
	}
	S = R + 16
	aT = aS
ai:
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if b1 == j {
		goto l
	}
	aU = aT + -1
	if aU == 0 {
		i = B
		goto d
	}
	S = S + 4
	aT = aU
	goto ai
g:
	b3 = m.Env.PyErr_GivenExceptionMatches(m, o, j)
	a = m.M
	U = b3
	goto t
ah:
	T = o
aj:
	if T == 0 {
		goto ak
	}
	aV = *(*int32)(unsafe.Add(a, uint32(T)+128))
	if aV != j {
		T = aV
		goto aj
	}
	goto l
ak:
	b2 = m.G14
	U = base.B2i32(j == b2)
	goto t
D:
	b7 = m.G31
	b8 = m.Env.PyObject_SetAttr(m, W, aW, b7)
	a = m.M
	aY = b8
	goto E
F:
	b9 = m.Env.PyThreadState_Get(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn7987(m, b9, ca, cb, cc)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	i = 193
	goto d
}
func Fn8758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bm, b, bn, I, J, U, K, bo, bp, k, C, bq, br, bs, D int32
	var V, c, W, bt, bu, bv, X, bw, L, bx, t, Y, E, by, bz, bA int32
	var Z, aa, ab, bB, bC, bD, ac, bE, N, bF, u, ad, ae, bG, bH, bI int32
	var af, l, ag, ah, ai, bJ, aj, bK, ak, bL, bM, v, al, am, an, f int32
	var ao, ap, bN, bO, aq, o, ar, as, at, bP, bQ, O, P, au, av, aw int32
	var ax, p, ay, g, az, aA, bR, n, aB, h, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, bS, aL, bT, aM, bU, bV, w, F, aN, aO, aP, aQ, j int32
	var aR, bW, Q, bX, x, aS, aT, bY, bZ, b0, aU, i, b1, b2, R, S int32
	var aV, aW, aX, aY, q, aZ, y, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, r, z, s, bb, bc, bd, be, bf, bg, d, e, bh, A, G int32
	var bi, bj, H, bk, bl, B int32
	var b3 int64
	_, _ = bs, bA
	T = 0
	bm = m.G0
	b = bm - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	bn = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == T {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 56290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 123923
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, E+123345, b)
	a = m.M
b:
	an = m.G1
	Fn8628(m, an+56286, 51, an+775)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
n:
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		B = A
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		B = A
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		B = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	B = A
	goto d
a:
	bh = m.G1
	Fn8628(m, bh+56286, e, bh+775)
	a = m.M
	A = 0
	G = d
	goto n
e:
	d = j
	e = 64
	goto a
p:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	d = c
	e = bg
	goto a
f:
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if r == 0 {
		d = c
		e = s
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		d = c
		e = s
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		d = c
		e = s
		goto a
	}
	bf = r
	bg = s
	goto p
H:
	if g == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	r = o
	z = p
	s = at
	goto f
I:
	if 1073741823 < F {
		d = c
		e = aK
		goto a
	}
	a7 = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	a8 = 61
	if a7 == 0 {
		bf = h
		bg = a8
		goto p
	}
	d = c
	e = a8
	goto a
c:
	aR = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[204])))
	Q = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[207])))
	bX = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bW, Q, bX)
	a = m.M
	if x == 0 {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		i = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	i = x
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b2 = m.G43
	if b1 == b2 {
		goto K
	}
	q = 0
	aZ = b + 68
	y = i
	a0 = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	a1 = 0
	a2 = Fn8626(m, y, aZ, a0, a1)
	a = m.M
	if q == a1 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if a2 == 0 {
		goto e
	}
	A = a2
	G = j
	goto n
t:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = aQ
	goto c
i:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
M:
	ap = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aq = 0
	o = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	at = 61
	if o == 0 {
		r = aq
		z = f
		s = at
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = m.G43
	if bP == bQ {
		goto N
	}
	p = f
	ay = b + 68
	g = 0
	az = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aA = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	n = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[211])))
	if n == 0 {
		goto H
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
P:
	h = m.Env.PyObject_Vectorcall(m, p, ay, az, n)
	a = m.M
	if g == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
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
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aK = 61
	if h == 0 {
		d = c
		e = aK
		goto a
	}
	bS = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[206])))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aM == 0 {
		goto Q
	}
	bU = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, h, aL)
	a = m.M
	w = bU
R:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if w == 0 {
		goto I
	}
	if 1073741823 < F {
		goto y
	}
	aN = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		j = w
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		j = w
		goto c
	}
	aQ = w
	goto t
S:
	bE = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[205])))
	bF = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, X, N, bF)
	a = m.M
	if u == 0 {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		l = u
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
	l = u
z:
	ag = m.Env.PyObject_IsInstance(m, c, l)
	a = m.M
	if ag != -1 {
		goto U
	}
	r = 0
	z = l
	s = 62
	goto f
V:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto A
	}
	bB = m.G11
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ab, bC)
	a = m.M
	if bD != 0 {
		goto W
	}
	d = c
	e = 61
	goto a
X:
	if k == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+87)))
	bv = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[204])))
	if bu&16 == 0 {
		goto S
	}
	bw = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[212])))
	bx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, X, L, bx)
	a = m.M
	if t == 0 {
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		f = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Y + 1
	f = t
	goto i
l:
	if l2 != 1 {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto k
m:
	K = 0
	bo = m.G1
	bp = Fn8746(m, l3, l1+l2<<2, b+64, K, b+60, l2, I, bo+56290, K)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bp < K {
		goto X
	}
	if l2 != 0 {
		c = k
		goto k
	}
	if k != 0 {
		c = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 56290
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 123923
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+123345, b+32)
	a = m.M
	goto b
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto m
A:
	ac = Fn8635(m, L)
	a = m.M
	if ac != 0 {
		f = ac
		goto i
	}
	d = c
	e = 61
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
T:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto B
	}
	bG = m.G11
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, ae, bH)
	a = m.M
	if bI != 0 {
		goto ab
	}
	d = c
	e = 62
	goto a
B:
	af = Fn8635(m, N)
	a = m.M
	if af != 0 {
		l = af
		goto z
	}
	d = c
	e = 62
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
U:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto C
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if ag == 0 {
		j = c
		goto c
	}
	bJ = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[206])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ak == 0 {
		goto ac
	}
	bL = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	v = bL
ad:
	if v != 0 {
		goto ae
	}
	d = c
	e = 63
	goto a
ac:
	bM = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	v = bM
	goto ad
ae:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		j = v
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		j = v
		goto c
	}
	aQ = v
	goto t
N:
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
af:
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto D
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	p = O
	ay = b + 64
	g = P
	az = 2
	goto O
Q:
	bV = m.Env.PyObject_GetAttr(m, h, aL)
	a = m.M
	w = bV
	goto R
J:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ah
	}
	bY = m.G11
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aT, bZ)
	a = m.M
	if b0 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aU = Fn8635(m, Q)
	a = m.M
	if aU == 0 {
		goto e
	}
	i = aU
	goto r
K:
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + 1
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	q = S
	aZ = b + 64
	y = R
	a0 = 2
	goto L
}
func Fn10255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, S, bh, t, T, D, U, E, V, bi, bj, F, W, G, X int32
	var u, bk, bl, bm, bn, bo, Y, H, I, Z, bp, aa, ab, J, i, j int32
	var bq, br, bs, bt, ac, bu, d, ad, K, bv, ae, af, bw, bx, ag, by int32
	var bz, n, ah, ai, aj, ak, al, bA, L, bB, o, am, an, bC, bD, bE int32
	var ao, e, bF, bG, N, O, ap, aq, ar, as, at, p, k, au, av, h int32
	var aw, ax, ay, az, bH, aA, bI, aB, bJ, bK, aC, aD, aE, bL, aF, bM int32
	var aG, bN, bO, aH, aI, bP, P, bQ, q, aJ, aK, bR, bS, bT, aL, f int32
	var bU, aM, bV, aN, bW, bX, g, aO, aP, bY, aQ, bZ, aR, b0, b1, aS int32
	var v, aT, aU, aV, aW, b2, aX, b3, b4, aY, aZ, a0, a1, a2, a3, w int32
	var x, a4, a5, Q, R, c, a6, l, y, a7, a8, z, a9, ba, r, A int32
	var b5, b6, b7, B, bb, bc, C, bd, be, bf, s int32
	var b8 int64
	_, _ = bm, b7
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	b8 = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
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
	T = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30434
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, u+123345, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	bf = m.G1
	Fn10022(m, bf+100906, 485, bf+1738)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30434
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, A+123345, b+32)
	a = m.M
	goto c
A:
	r = i + 2
	goto b
B:
	r = i + 3
	goto b
f:
	bu = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[215])))
	ae = Fn10241(m, K, bv)
	a = m.M
	if ad <= ae {
		goto C
	}
	c = 487
a:
	a6 = m.G1
	Fn10022(m, a6+100906, c, a6+1738)
	a = m.M
	l = ad
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		s = l
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		s = l
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		s = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto e
n:
	Y = (2 - l2) & 3
	if Y == 0 {
		J = l2
		goto D
	}
	H = l2
	I = b + 72 + l2<<2
	Z = Y
E:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if bp == 0 {
		r = H
		goto b
	}
	aa = H + 1
	ab = Z + -1
	if ab != 0 {
		H = aa
		I = I + 4
		Z = ab
		goto E
	}
	J = aa
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 72 + J<<2
F:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq == 0 {
		r = i
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if br != 0 {
		goto G
	}
	r = i + 1
	goto b
x:
	bn = m.G1
	bo = Fn10194(m, l3, T, b+56, b+72, l2, t, bn+103078)
	a = m.M
	if bo < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto f
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bi = m.G1
	bj = Fn10194(m, l3, T, b+56, b+72, l2, t, bi+103078)
	a = m.M
	if bj < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto l
G:
	bs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bs == 0 {
		goto A
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bt == 0 {
		goto B
	}
	ac = i + 4
	if ac != 2 {
		i = ac
		j = j + 16
		goto F
	}
	goto f
C:
	if ae == 0 {
		goto L
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	ag = 488
	by = m.G25
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	n = Fn10021(m, bz, b+60, -2147483647)
	a = m.M
	if n == af {
		c = ag
		goto a
	}
	ah = 0
	Fn10055(m, n, ah, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		c = ag
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	ak = 488
	if aj == 0 {
		Q = n
		R = ak
		goto i
	}
	c = ak
	goto a
i:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = R
	goto a
L:
	al = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[217])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[218])))
	bB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bA, L, bB)
	a = m.M
	if o == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		e = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	e = o
o:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G43
	if bF == bG {
		goto N
	}
	at = b + 60
	p = e
	k = 0
	au = -2147483648
O:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	h = Fn10021(m, p, at, au)
	a = m.M
	if k == av {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if h != 0 {
		goto P
	}
	c = 490
	goto a
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto q
	}
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, an, bD)
	a = m.M
	if bE != 0 {
		goto Q
	}
	c = 490
	goto a
q:
	ao = Fn10029(m, L)
	a = m.M
	if ao != 0 {
		e = ao
		goto o
	}
	c = 490
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
N:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
R:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
S:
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
	at = b + 56
	p = N
	k = O
	au = 1
	goto O
P:
	bH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[219])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+76))
	if aB == 0 {
		goto T
	}
	bJ = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, d, aA, h)
	a = m.M
	aC = bJ
U:
	if 0 <= aC {
		goto V
	}
	w = h
	x = 490
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		c = x
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		c = x
		goto a
	}
	Q = w
	R = x
	goto i
T:
	bK = m.Env.PyObject_SetAttr(m, d, aA, h)
	a = m.M
	aC = bK
	goto U
V:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[220])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if aG == 0 {
		goto X
	}
	bN = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, d, aF, K)
	a = m.M
	aH = bN
Y:
	if 0 <= aH {
		goto Z
	}
	c = 492
	goto a
X:
	bO = m.Env.PyObject_SetAttr(m, d, aF, K)
	a = m.M
	aH = bO
	goto Y
Z:
	aI = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[217])))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[221])))
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bP, P, bQ)
	a = m.M
	if q == 0 {
		goto aa
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		f = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ + 1
	f = q
t:
	bU = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[222])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aN == 0 {
		goto ab
	}
	bW = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, f, aM)
	a = m.M
	g = bW
ac:
	if g != 0 {
		goto ad
	}
	w = f
	x = 493
	goto W
aa:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto u
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aK, bS)
	a = m.M
	if bT != 0 {
		goto ae
	}
	c = 493
	goto a
u:
	aL = Fn10029(m, P)
	a = m.M
	if aL != 0 {
		f = aL
		goto t
	}
	c = 493
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
ab:
	bX = m.Env.PyObject_GetAttr(m, f, aM)
	a = m.M
	g = bX
	goto ac
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bY = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[223])))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if aR == 0 {
		goto af
	}
	b0 = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, d, aQ, g)
	a = m.M
	aS = b0
ag:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if aS < 0 {
		goto ah
	}
	if 1073741823 < v {
		goto w
	}
	aT = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[224])))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[225])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aX == 0 {
		goto ai
	}
	b3 = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, d, aW, aV)
	a = m.M
	aY = b3
aj:
	if 0 <= aY {
		goto ak
	}
	c = 494
	goto a
af:
	b1 = m.Env.PyObject_SetAttr(m, d, aQ, g)
	a = m.M
	aS = b1
	goto ag
ah:
	if v <= 1073741823 {
		goto al
	}
	c = 493
	goto a
ai:
	b4 = m.Env.PyObject_SetAttr(m, d, aW, aV)
	a = m.M
	aY = b4
	goto aj
ak:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		l = aZ
		goto m
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	l = a1
	goto m
al:
	a2 = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	a3 = 493
	if a2 != 0 {
		c = a3
		goto a
	}
	Q = g
	R = a3
	goto i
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
	Fn10022(m, bp+14042, b, bp+1738)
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
	aq = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[223])))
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
	m.Env.PyErr_SetString(m, bw, bu+78268)
	a = m.M
	b = X
	goto a
N:
	bx = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[219])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[227])))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228])))
	q = Fn10015(m, p+830912, ab, bB, E, bC, bD, bE)
	a = m.M
	if q == ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[229])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[217])))
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[221])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[230])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[217])))
	L = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[221])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[231])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[217])))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[232])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[233])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[234])))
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
	ca = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[235])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 65419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 123923
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, w+123345, b)
	a = m.M
b:
	a6 = m.G1
	Fn12445(m, a6+65375, 784, a6+903)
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
	Fn12445(m, a0+65375, d, a0+903)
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
	Q = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[236])))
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
	ba = Fn12564(m, l3, l1+l2<<2, b+64, B, b+60, l2, z, a9+65419, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 65419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 123923
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, u+123345, b+32)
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[237])))
	if bq == 0 {
		goto L
	}
	br = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[240])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[236])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[238])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[239])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[241])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[242])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[239])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[243])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[244])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	bN = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[246])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 83105
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30434
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, z+123345, b)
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
	Fn12714(m, bb+83098, 424, bb+3029)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 83105
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30434
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, E+123345, b+32)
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[247])))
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
	Fn12714(m, aY+83098, g, aY+3029)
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
	bk = Fn12760(m, l3, V, b+56, b+72, l2, y, bj+83105)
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
	bf = Fn12760(m, l3, V, b+56, b+72, l2, y, be+83105)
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
	bx = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[248])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[249])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[250])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[251])))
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
func Fn13420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, aa, b, u, o, p, v, q, w, ab, x, ac, y, ad, z, ae int32
	var A, r, af, ag, B, ah, ai, aj, f, ak, al, am, g, C, D, h int32
	var E, s, t, F, an, G, ao, H, I, ap, J, aq, ar, d, as, K int32
	var at, i, L, N, O, P, au, j, Q, av, R, aw, ax, c, ay, S int32
	var T, U, az, aA, aB, k, V, W, l, X, Y, Z, e int32
	var aC, aD int64
	_, _, _ = am, ay, aB
	n = 0
	aa = m.G0
	b = aa - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	u = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == n {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 48730
	ay = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	S = c + 6331
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto q
	}
	T = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto s
	}
	U = c + 30434
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, c+123345, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	Z = m.G1
	Fn13203(m, Z+48666, 680, Z+2568)
	a = m.M
	e = 0
b:
	m.G0 = b + 96
	return e
f:
	as = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < K {
		goto u
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = K + 1
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	au = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		e = au
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	av = m.G5
	if 1073741823 < Q {
		e = av
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	aw = m.G5
	if R != 0 {
		e = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ax = m.G5
	e = ax
	goto b
h:
	switch l2 + -1 {
	case 0:
		s = n
		goto l
	case 1:
		goto v
	default:
		goto n
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	ab = m.G1
	x = 0
	ac = Fn13324(m, l3, l1+l2<<2, b+64, b+80, l2, o, ab+48730, x)
	a = m.M
	if ac < x {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y != 0 {
		r = y
		goto w
	}
	ad = m.G31
	z = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < z {
		goto x
	}
	ae = m.G31
	*(*int32)(unsafe.Add(a, uint32(ae))) = z + 1
x:
	A = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	r = A
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af != 0 {
		goto y
	}
	ag = m.G30
	B = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < B {
		goto z
	}
	ah = m.G30
	*(*int32)(unsafe.Add(a, uint32(ah))) = B + 1
z:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
y:
	if l2 != 0 {
		d = r
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aj != 0 {
		d = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 48730
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 123923
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, f+123345, b+32)
	a = m.M
	goto c
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	goto i
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	if s != 0 {
		I = s
		goto D
	}
	an = m.G31
	G = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < G {
		goto E
	}
	ao = m.G31
	*(*int32)(unsafe.Add(a, uint32(ao))) = G + 1
E:
	H = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = H
D:
	ap = m.G30
	J = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < J {
		goto F
	}
	aq = m.G30
	*(*int32)(unsafe.Add(a, uint32(aq))) = J + 1
F:
	ar = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	d = I
	goto f
v:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	s = h
	goto l
o:
	S = c + 7301
	goto p
q:
	T = 1
	goto r
s:
	U = c + 123923
	goto t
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
	Fn13446(m, bk+90931, 246, bk+2870)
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
	bn = Fn13492(m, l3, l1+l2<<2, b+36, d, b+24, Y, K, bm+90967, 1)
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
	Fn13446(m, a4+90931, 251, a4+2870)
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
	Fn13446(m, a6+90931, 252, a6+2870)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = bM
	H = 0
	goto s
t:
	a5 = m.G1
	Fn13446(m, a5+90931, 251, a5+2870)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 90967
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30434
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, A+123345, b)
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
	Fn13446(m, aN+90931, 251, aN+2870)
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
func Fn14181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bj, b, bk, F, G, U, H, bl, bm, k, x, bn, bo, bp, y int32
	var V, j, bq, W, br, X, bs, z, bt, bu, bv, Y, Z, bw, c, I int32
	var aa, bx, J, by, s, ab, ac, bz, bA, bB, ad, h, bC, ae, bD, af int32
	var bE, bF, i, ag, ah, bG, bH, K, L, ai, aj, ak, al, l, t, am int32
	var an, ao, f, ap, aq, ar, as, bI, bJ, at, A, au, bK, av, bL, bM int32
	var bN, N, B, aw, ax, ay, az, aA, aB, aC, bO, O, bP, u, aD, aE int32
	var bQ, bR, bS, aF, g, bT, aG, bU, aH, bV, bW, d, C, aI, bX, aJ int32
	var bY, aK, bZ, b0, n, b1, b2, P, Q, aL, aM, aN, aO, o, v, aP int32
	var aQ, D, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, p, q, a8, a9, ba, bb, bc, bd, be, R, S, e, bf int32
	var r, E, bg, bh, bi, w int32
	var b3 int64
	_, _ = bp, bv
	T = 0
	bj = m.G0
	b = bj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	bk = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	if l3 == T {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 109839
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 123923
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+123345, b)
	a = m.M
b:
	bi = m.G1
	Fn13806(m, bi+109157, 854, bi+2798)
	a = m.M
	w = 0
c:
	m.G0 = b + 64
	return w
n:
	I = 855
	if c == 0 {
		e = I
		goto a
	}
	aa = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[262])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[263])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bx, J, by)
	a = m.M
	if s == 0 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		h = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
	h = s
o:
	bC = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[264])))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if af == 0 {
		goto I
	}
	bE = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	i = bE
J:
	if i == 0 {
		a7 = h
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bH = m.G43
	if bG == bH {
		goto K
	}
	l = 0
	t = i
	am = b + 60
	an = -2147483648
L:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	f = Fn13804(m, t, am, an)
	a = m.M
	if l == ao {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if f == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = m.G20
	if bI != bJ {
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at <= A {
		goto s
	}
	if A <= at>>1 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A + 1
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bK+A<<2))) = f
d:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[262])))
	O = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[263])))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bO, O, bP)
	a = m.M
	if u == 0 {
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		g = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
	g = u
v:
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[265])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aH == 0 {
		goto P
	}
	bV = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, g, aG)
	a = m.M
	d = bV
Q:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto R
	}
	if 1073741823 < C {
		goto w
	}
	aI = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bX = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[266])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aK == 0 {
		goto S
	}
	bZ = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, j, aJ)
	a = m.M
	n = bZ
T:
	if n == 0 {
		goto U
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G43
	if b1 == b2 {
		goto V
	}
	o = 0
	v = d
	aP = b + 60
	aQ = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	D = Fn13804(m, v, aP, aQ)
	a = m.M
	if o == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if D != 0 {
		goto X
	}
	e = 856
a:
	bf = m.G1
	Fn13806(m, bf+109157, e, bf+2798)
	a = m.M
	r = 0
z:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		w = r
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		w = r
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		w = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = r
	goto c
Y:
	bw = m.Env.PyObject_GetAttr(m, j, W)
	a = m.M
	c = bw
	goto n
Z:
	if k == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
h:
	bq = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[261])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if X == 0 {
		goto Y
	}
	bs = m.T0[X].(func(*base.Module, int32, int32) int32)(m, j, W)
	a = m.M
	c = bs
	goto n
l:
	if l2 != 1 {
		goto G
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	j = y
	goto h
m:
	H = 0
	bl = m.G1
	bm = Fn14062(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, bl+109839, H)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bm < H {
		goto Z
	}
	if l2 != 0 {
		j = k
		goto h
	}
	if k != 0 {
		j = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 109839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 123923
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+123345, b+32)
	a = m.M
	goto b
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto m
i:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	e = S
	goto a
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if q == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		e = I
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		e = I
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	be = 855
	if bd != 0 {
		e = be
		goto a
	}
	R = p
	S = be
	goto i
p:
	p = a7
	q = 0
	goto j
f:
	a7 = 0
	goto p
H:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto ac
	}
	bz = m.G11
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, ac, bA)
	a = m.M
	if bB == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ad = Fn13809(m, J)
	a = m.M
	if ad == 0 {
		goto f
	}
	h = ad
	goto o
I:
	bF = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	i = bF
	goto J
K:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto B
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	l = L
	t = K
	am = b + 56
	an = 1
	goto L
M:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = 0
	B = m.Env.PyObject_VectorcallMethod(m, bN, b+56, int32(-2147483646), N)
	a = m.M
	if B == N {
		p = N
		q = f
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
s:
	av = 0
	bL = m.Env.PyList_Append(m, c, f)
	a = m.M
	if bL < av {
		p = av
		q = f
		goto j
	}
	goto d
O:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto C
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aE, bR)
	a = m.M
	if bS != 0 {
		goto af
	}
	e = 856
	goto a
C:
	aF = Fn13809(m, O)
	a = m.M
	if aF != 0 {
		g = aF
		goto v
	}
	e = 856
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
P:
	bW = m.Env.PyObject_GetAttr(m, g, aG)
	a = m.M
	d = bW
	goto Q
R:
	if C <= 1073741823 {
		goto ag
	}
	e = 856
	goto a
S:
	b0 = m.Env.PyObject_GetAttr(m, j, aJ)
	a = m.M
	n = b0
	goto T
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 <= 1073741823 {
		goto ah
	}
	e = 856
	goto a
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL + 1
ai:
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aM + 1
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto D
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	o = Q
	v = P
	aP = b + 56
	aQ = 2
	goto W
X:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		r = aZ
		goto z
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	r = a1
	goto z
ah:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	a4 = 856
	if a3 == 0 {
		R = d
		S = a4
		goto i
	}
	e = a4
	goto a
ag:
	a5 = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	a6 = 856
	if a5 != 0 {
		e = a6
		goto a
	}
	R = g
	S = a6
	goto i
}
