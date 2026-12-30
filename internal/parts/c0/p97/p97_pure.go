//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p96"
	"unsafe"
)

func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 4458
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 98896
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, B+98279, b)
	a = m.M
b:
	aa = m.G1
	Fn393(m, aa+4447, 372, aa+1936)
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
	Fn393(m, bf+4447, d, bf+1936)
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
	E = Fn404(m, v, aZ, a0)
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
	ab = Fn397(m, c, k)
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
	ai = Fn397(m, c, l)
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
	ap = Fn397(m, c, n)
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
	Z = Fn415(m, J)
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
	bn = Fn529(m, l3, l1+l2<<2, b+56, I, b+52, l2, G, bm+4458, I)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 4458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 98896
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, y+98279, b+32)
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
	ah = Fn415(m, K)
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
	ao = Fn415(m, L)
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
	aR = Fn415(m, O)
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
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bs, b, ag, P, Q, ah, R, ai, S, aj, T, bt, bu, ak, bv int32
	var al, bw, am, y, bx, U, by, z, an, V, W, ao, X, ap, bz, aq int32
	var bA, ar, q, bB, as, at, bC, bD, bE, o, e, au, d, av, bF, Y int32
	var bG, r, aw, ax, bH, bI, bJ, ay, f, bK, bL, p, i, az, aA, aB int32
	var aC, bM, bN, aD, bO, Z, bP, aE, aF, j, s, t, aG, aH, g, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, bQ, bR, aR, c, aS, aT, bS, bT int32
	var bU, bV, aU, aa, ab, aV, aW, aX, aY, aZ, a0, bW, k, a1, bX, bY int32
	var a2, a3, a4, a5, a6, u, v, w, l, a7, a8, a9, A, B, C, ba int32
	var ac, ad, D, bZ, E, ae, af, F, bb, n, h, bc, bd, G, be, bf int32
	var H, bg, bh, I, bi, bj, bk, J, b0, b1, b2, K, bl, bm, L, bn int32
	var bo, N, bp, bq, br, x int32
	var b3, b4 int64
	_, _, _ = bB, bE, b2
	O = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == O {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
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
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 47597
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	bB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto J
	}
	as = q + 5792
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 2 {
		goto L
	}
	at = 3
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, q+98279, b)
	a = m.M
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto g
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	br = m.G1
	Fn393(m, br+47578, 2987, br+1936)
	a = m.M
	x = 0
d:
	m.G0 = b + 96
	return x
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 47597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 24710
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, J+98279, b+32)
	a = m.M
	goto f
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
N:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	av = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[11])))
	bG = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, Y, bG)
	a = m.M
	if r == 0 {
		goto O
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		f = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	f = r
s:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G43
	if bK != bL {
		goto P
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
R:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bM = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bN = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[12])))
	if aD == 0 {
		goto S
	}
	aF = b + 64
	j = aD
	s = p
	t = i
	aG = 2
T:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aH + 1
U:
	g = m.Env.PyObject_Vectorcall(m, s, aF, aG, j)
	a = m.M
	if t == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if g == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aR = 0
	c = m.Env.PyObject_VectorcallMethod(m, bR, b+64, int32(-2147483645), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if c != 0 {
		goto W
	}
	A = 2994
	B = g
	C = aR
k:
	ba = m.G1
	Fn393(m, ba+47578, A, ba+1936)
	a = m.M
	ac = 0
	ad = B
	D = C
X:
	if D != 0 {
		goto Y
	}
	n = ad
	h = ac
e:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		x = h
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		x = h
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	if bj != 0 {
		x = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = h
	goto d
n:
	switch l2 + -2 {
	case 0:
		V = O
		goto z
	case 1:
		goto Z
	default:
		goto I
	}
o:
	T = 0
	bt = m.G1
	bu = Fn529(m, l3, l1+l2<<2, b+64, T, b+80, l2, P, bt+47597, T)
	a = m.M
	if bu < T {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak != 0 {
		y = ak
		goto aa
	}
	bv = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < al {
		goto ab
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = al + 1
ab:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	y = am
aa:
	if 1 < uint32(l2) {
		o = y
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bx == 0 {
		bk = l2
		goto r
	}
	U = l2 + 1
	if U == 2 {
		o = y
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+80+U<<2)))
	if by == 0 {
		bk = U
		goto r
	}
	o = y
	goto a
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	goto o
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto p
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto q
z:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if V != 0 {
		o = V
		goto a
	}
	bz = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aq {
		goto ah
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aq + 1
ah:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	o = ar
	goto a
Z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	V = z
	goto z
J:
	as = q + 6863
	goto K
L:
	at = 2
	goto M
A:
	if 1073741823 < ae {
		n = E
		h = F
		goto e
	}
	bb = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bb
	if bb != 0 {
		n = E
		h = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	n = E
	h = F
	goto e
j:
	A = 2993
	B = e
	C = 0
	goto k
O:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto aj
	}
	bH = m.G11
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ax, bI)
	a = m.M
	if bJ == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	ay = Fn415(m, Y)
	a = m.M
	if ay == 0 {
		goto j
	}
	f = ay
	goto s
B:
	A = a9
	B = g
	C = c
	goto k
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	A = v
	B = w
	C = u
	goto k
D:
	if aX == 0 {
		goto ak
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY <= 1073741823 {
		goto al
	}
	n = g
	h = c
	goto e
am:
	u = 0
	v = 2993
	w = e
	l = f
	goto b
S:
	aa = 0
	ab = 2993
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if aV <= 1073741823 {
		goto an
	}
	u = aa
	v = ab
	w = e
	l = p
	goto b
P:
	bO = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[12])))
	if aE == Z {
		goto am
	}
	aF = b + 68
	j = aE
	s = f
	t = Z
	aG = -2147483647
	goto T
W:
	bS = m.G31
	if c == bS {
		goto E
	}
	bT = m.G30
	if c == bT {
		goto E
	}
	bU = m.G5
	if c != bU {
		goto ao
	}
E:
	bV = m.G31
	aX = base.B2i32(c == bV)
	goto D
ao:
	aU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aU {
		aX = aU
		goto D
	}
	a9 = 2995
	goto B
an:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		u = aa
		v = ab
		w = e
		l = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	u = aa
	v = ab
	w = e
	l = p
	goto b
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bW = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[14])))
	if k == 0 {
		goto aq
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 + 1
ar:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[15])))
	a2 = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), k)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if a2 == 0 {
		goto as
	}
	ac = a2
	ad = g
	D = c
	goto X
al:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	E = g
	ae = aZ
	af = c
	F = c
	goto A
aq:
	u = c
	v = 2997
	w = g
	l = d
	goto b
as:
	a9 = 2997
	goto B
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ad
	ae = bZ
	af = D
	F = ac
	goto A
}
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bv, b, bw, R, S, ab, T, bx, by, k, B, bz, bA, bB, C int32
	var ac, c, bC, ad, bD, ae, bE, D, bF, bG, bH, af, ag, bI, d, ah int32
	var bJ, bK, bL, bM, ai, aj, ak, al, am, bN, E, bO, h, an, ao, bP int32
	var bQ, bR, ap, aq, ar, bS, bT, bU, as, at, au, av, f, bV, aw, bW int32
	var ax, bX, bY, i, bZ, ay, b0, az, b1, b2, l, b3, aA, b4, aB, b5 int32
	var b6, o, b7, b8, U, V, aC, aD, aE, aF, aG, t, p, aH, b9, ca int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, g, cb, aT, cc, aU int32
	var cd, ce, j, W, cf, aV, cg, aW, ch, ci, n, cj, aX, ck, aY, cl int32
	var cm, q, F, aZ, a0, X, a1, G, H, I, J, a2, a3, u, v, w int32
	var K, L, N, a4, a5, x, y, O, P, a6, a7, cn, co, Y, Z, a8 int32
	var a9, ba, bb, bc, z, r, bd, cp, cq, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, e, br, s, Q, bs, bt, bu, A int32
	var cr int64
	_, _ = bB, bH
	aa = 0
	bv = m.G0
	b = bv - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	bw = m.G1
	cr = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == aa {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 59479
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 98896
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, D+98279, b)
	a = m.M
b:
	bu = m.G1
	Fn393(m, bu+59460, 3088, bu+1936)
	a = m.M
	A = 0
c:
	m.G0 = b + 96
	return A
l:
	ah = 3090
	if d == 0 {
		e = ah
		goto a
	}
	bJ = m.G31
	if d == bJ {
		goto m
	}
	bK = m.G30
	if d == bK {
		goto m
	}
	bL = m.G5
	if d != bL {
		goto H
	}
m:
	bM = m.G31
	aj = base.B2i32(d == bM)
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[1])))
	E = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[18])))
	bO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bN, E, bO)
	a = m.M
	if aj == 0 {
		goto J
	}
	if h == 0 {
		goto K
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		g = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
	g = h
o:
	cb = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[19])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aU == 0 {
		goto L
	}
	cd = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	j = cd
M:
	W = 0
	if j == W {
		F = W
		goto p
	}
	cf = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[20])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aW == 0 {
		goto N
	}
	ch = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	n = ch
O:
	if n == 0 {
		F = W
		goto p
	}
	cj = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[21])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aY == 0 {
		goto P
	}
	cl = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	q = cl
Q:
	if q != 0 {
		goto R
	}
	F = n
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	X = 0
	a1 = 3091
	if j == X {
		u = X
		v = a1
		w = F
		goto d
	}
	G = j
	H = X
	I = a1
	J = F
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		u = H
		v = I
		w = J
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		u = H
		v = I
		w = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	u = H
	v = I
	w = J
d:
	if w == 0 {
		x = u
		y = v
		goto e
	}
	K = u
	L = v
	N = w
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a4 {
		x = K
		y = L
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a5
	if a5 != 0 {
		x = K
		y = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	x = K
	y = L
e:
	if x == 0 {
		e = y
		goto a
	}
	O = x
	P = y
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a6 {
		e = P
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a7
	if a7 == 0 {
		bp = O
		bq = P
		goto r
	}
	e = P
a:
	br = m.G1
	Fn393(m, br+59460, e, br+1936)
	a = m.M
	s = 0
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		A = s
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		A = s
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		A = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	A = s
	goto c
V:
	bI = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	d = bI
	goto l
W:
	if k == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
f:
	bC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[17])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ae == 0 {
		goto V
	}
	bE = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	d = bE
	goto l
j:
	if l2 != 1 {
		goto G
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	c = C
	goto f
k:
	T = 0
	bx = m.G1
	by = Fn529(m, l3, l1+l2<<2, b+64, T, b+60, l2, R, bx+59479, T)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if by < T {
		goto W
	}
	if l2 != 0 {
		c = k
		goto f
	}
	if k != 0 {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 59479
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, B+98279, b+32)
	a = m.M
	goto b
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ab {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ab + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto k
r:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	e = bq
	goto a
R:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = m.G43
	if cn == co {
		goto Z
	}
	bc = b + 64 | 4
	z = g
	r = 0
	bd = -2147483644
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cq
	be = Fn404(m, z, bc, bd)
	a = m.M
	if r == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto u
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto w
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if be != 0 {
		s = be
		goto s
	}
	e = 3091
	goto a
h:
	bV = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[19])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ax == 0 {
		goto ab
	}
	bX = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	i = bX
ac:
	if i != 0 {
		goto ad
	}
	O = f
	P = 3093
	goto U
ae:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		e = ah
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = 3090
	if au != 0 {
		e = av
		goto a
	}
	bp = d
	bq = av
	goto r
H:
	ai = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ai < 0 {
		goto ae
	}
	aj = ai
	goto I
J:
	if h == 0 {
		goto af
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		f = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
	f = h
	goto h
K:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto x
	}
	bP = m.G11
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, ao, bQ)
	a = m.M
	if bR != 0 {
		goto ag
	}
	e = 3091
	goto a
x:
	ap = Fn415(m, E)
	a = m.M
	if ap != 0 {
		g = ap
		goto o
	}
	e = 3091
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
af:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto y
	}
	bS = m.G11
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, ar, bT)
	a = m.M
	if bU != 0 {
		goto ah
	}
	e = 3093
	goto a
y:
	as = Fn415(m, E)
	a = m.M
	if as != 0 {
		f = as
		goto h
	}
	e = 3093
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ab:
	bY = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	i = bY
	goto ac
ad:
	bZ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[20])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if az == 0 {
		goto ai
	}
	b1 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	l = b1
aj:
	if l != 0 {
		goto ak
	}
	K = f
	L = 3093
	N = i
	goto T
ai:
	b2 = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	l = b2
	goto aj
ak:
	b3 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[21])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aB == 0 {
		goto al
	}
	b5 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	o = b5
am:
	if o != 0 {
		goto an
	}
	G = l
	H = f
	I = 3093
	J = i
	goto S
al:
	b6 = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	o = b6
	goto am
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b8 = m.G43
	if b7 == b8 {
		goto ao
	}
	aG = b + 64 | 4
	t = f
	p = 0
	aH = -2147483644
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	aI = Fn404(m, t, aG, aH)
	a = m.M
	if p == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if aI != 0 {
		s = aI
		goto s
	}
	e = 3093
	goto a
ao:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ar:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto D
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aG = b + 64
	t = U
	p = V
	aH = 5
	goto ap
L:
	ce = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	j = ce
	goto M
N:
	ci = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	n = ci
	goto O
P:
	cm = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	q = cm
	goto Q
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8 + 1
as:
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a9 + 1
at:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	bc = b + 64
	z = Y
	r = Z
	bd = 5
	goto aa
}
func Fn914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bJ, b, bK, ac, ad, at, ae, bL, bM, o, J, bN, bO, bP, K int32
	var au, f, bQ, s, bR, bS, L, bT, bU, bV, av, aw, af, bW, bX, bY int32
	var bZ, ax, g, b0, b1, b2, b3, b4, ag, ay, az, aA, aB, b5, aC, b6 int32
	var j, b7, b8, c, t, aD, aE, aF, b9, ca, u, v, aG, aH, ah, ai int32
	var aI, aJ, e, N, h, O, aj, cb, cc, p, aK, P, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, cd, ak, ce, w, aU, aV, cf, cg, ch, aW, aX int32
	var ci, al, cj, x, aY, aZ, ck, cl, cm, a0, a1, a2, a3, am, a4, k int32
	var cn, an, a5, Q, co, cp, cq, a6, i, a7, a8, cr, a9, ao, R, cs int32
	var ct, cu, ba, l, bb, cv, cw, bc, cx, cy, ap, bd, be, bf, bg, y int32
	var bh, bi, bj, bk, cz, cA, z, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var d, bu, bv, A, S, T, U, V, bw, bx, W, X, Y, Z, by, bz int32
	var B, C, D, E, F, G, bA, bB, H, aa, bC, aq, ar, bD, q, r int32
	var bE, bF, n, ab, bG, bH, bI, I int32
	var cB int64
	_, _ = bP, bV
	as = 0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	bK = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == as {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto b
	}
	if ac == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 83401
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 98896
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, L+98279, b)
	a = m.M
b:
	bI = m.G1
	Fn393(m, bI+83390, 6508, bI+1936)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == 0 {
		I = n
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bG {
		I = n
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	if bH != 0 {
		I = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	I = n
	goto e
d:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		n = r
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		n = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = r
	goto c
j:
	bD = m.G1
	Fn393(m, bD+83390, ar, bD+1936)
	a = m.M
	q = c
	r = 0
	goto d
f:
	bC = m.G1
	Fn393(m, bC+83390, aa, bC+1936)
	a = m.M
	aq = 0
	if H == aq {
		n = aq
		goto c
	}
	q = H
	r = aq
	goto d
k:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		H = E
		aa = G
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		H = E
		aa = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	H = E
	aa = G
	goto f
g:
	if C == 0 {
		H = B
		aa = D
		goto f
	}
	E = B
	F = C
	G = D
	goto k
t:
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		B = W
		C = X
		D = Z
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		B = W
		C = X
		D = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	B = W
	C = X
	D = Z
	goto g
l:
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if U == 0 {
		B = S
		C = T
		D = V
		goto g
	}
	W = S
	X = T
	Y = U
	Z = V
	goto t
v:
	bv = 0
	A = i
	S = ao
	T = bv
	U = bv
	V = a9
	goto l
a:
	bu = m.G1
	Fn393(m, bu+83390, d, bu+1936)
	a = m.M
	n = 0
	goto c
w:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	d = bs
	goto a
m:
	cn = m.G1
	an = 0
	a5 = 6514
	Q = m.Env.PyObject_Repr(m, k)
	a = m.M
	if Q == an {
		E = an
		F = k
		G = a5
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[26])))
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cq = m.G17
	if cp == cq {
		i = Q
		goto M
	}
	a6 = Fn802(m, Q, co)
	a = m.M
	if a6 == 0 {
		E = an
		F = k
		G = a5
		goto k
	}
	i = a6
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	cr = m.G1
	a9 = 6514
	ao = 0
	R = m.Env.PyObject_Repr(m, f)
	a = m.M
	if R == ao {
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[26])))
	ct = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cu = m.G17
	if ct == cu {
		l = R
		goto N
	}
	ba = Fn802(m, R, cs)
	a = m.M
	if ba == 0 {
		goto v
	}
	l = ba
N:
	bb = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	cx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = 25
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	be = 31
	bf = 2
	bg = 7
	y = Fn556(m, b+64, 4, cx+cy+ap, bd<<(uint(ap)%32)>>(uint(be)%32)+int32(uint32(bd)>>(uint(bf)%32))&bg|(bc<<(uint(ap)%32)>>(uint(be)%32)+int32(uint32(bc)>>(uint(bf)%32))&bg))
	a = m.M
	if y != 0 {
		goto O
	}
	A = i
	S = ao
	T = l
	U = 0
	V = a9
	goto l
P:
	am = 0
	a4 = 6512
	if e == am {
		W = c
		X = am
		Y = h
		Z = a4
		goto t
	}
	A = e
	S = c
	T = am
	U = h
	V = a4
	goto l
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		d = aC
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	a3 = 6510
	if a2 == 0 {
		bs = a3
		bt = j
		goto w
	}
	d = a3
	goto a
R:
	aX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[1])))
	al = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[29])))
	cj = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ci, al, cj)
	a = m.M
	if x == 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		k = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY + 1
	k = x
	goto m
h:
	aB = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	aC = 6510
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[31])))
	j = Fn388(m, b6, b+64, 1)
	a = m.M
	if j == 0 {
		d = aC
		goto a
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[30])))
	c = Fn390(m, j, b8)
	a = m.M
	if c == 0 {
		goto Q
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	if t == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G43
	if b9 == ca {
		goto U
	}
	e = 0
	N = b + 68
	h = c
	O = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aj = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	p = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[33])))
	if p == 0 {
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
V:
	P = m.Env.PyObject_Vectorcall(m, h, N, O, p)
	a = m.M
	if e == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if P != 0 {
		goto W
	}
	ar = 6512
	goto j
B:
	if aA == 0 {
		goto R
	}
	goto h
i:
	ax = 6509
	g = m.Env.PyObject_RichCompare(m, f, s, int32(2))
	a = m.M
	if g == 0 {
		d = ax
		goto a
	}
	b0 = m.G31
	if g == b0 {
		goto C
	}
	b1 = m.G30
	if g == b1 {
		goto C
	}
	b2 = m.G5
	if g != b2 {
		goto X
	}
C:
	b3 = m.G31
	ag = base.B2i32(g == b3)
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto D
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if ag < 0 {
		d = ax
		goto a
	}
	aA = ag
	goto B
Z:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bW = m.G35
	if af == bW {
		goto i
	}
	bX = m.G36
	if af != bX {
		goto aa
	}
	if f == s {
		goto h
	}
	goto i
ab:
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
q:
	bQ = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[25])))
	bR = m.G5
	if s != bR {
		goto Z
	}
	bS = m.G5
	if f != bS {
		goto i
	}
	goto h
r:
	if l2 != 1 {
		goto L
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	f = K
	goto q
s:
	ae = 0
	bL = m.G1
	bM = Fn529(m, l3, l1+l2<<2, b+64, ae, b+52, l2, ac, bL+83401, ae)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bM < ae {
		goto ab
	}
	if l2 != 0 {
		f = o
		goto q
	}
	if o != 0 {
		f = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 83401
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 98896
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, J+98279, b+32)
	a = m.M
	goto b
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	goto s
aa:
	bY = m.G17
	if af != bY {
		goto i
	}
	if f == s {
		goto h
	}
	bZ = m.Env.PyUnicode_Equal(m, f, s)
	a = m.M
	aA = base.B2i32(bZ != 0)
	goto B
X:
	b4 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ag = b4
	goto Y
U:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aG + 1
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
af:
	ah = 2
	ai = b + 64
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		e = v
		N = ai
		h = u
		O = ah
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		e = v
		N = ai
		h = u
		O = ah
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = v
	N = ai
	h = u
	O = ah
	goto o
W:
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	aT = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[1])))
	ak = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[34])))
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ak, ce)
	a = m.M
	if w == 0 {
		goto ag
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		q = c
		r = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aU + 1
	q = c
	r = w
	goto d
ag:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto F
	}
	cf = m.G11
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aV, cg)
	a = m.M
	if ch != 0 {
		goto ah
	}
	ar = 6513
	goto j
F:
	aW = Fn415(m, ak)
	a = m.M
	if aW != 0 {
		q = c
		r = aW
		goto d
	}
	ar = 6513
	goto j
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
S:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto G
	}
	ck = m.G11
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aZ, cl)
	a = m.M
	if cm != 0 {
		goto ai
	}
	d = 6514
	goto a
G:
	a0 = Fn415(m, al)
	a = m.M
	if a0 != 0 {
		k = a0
		goto m
	}
	d = 6514
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
O:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	cz = m.G4
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	z = Fn404(m, cA, b+60, -2147483647)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	bn = 6514
	if z == 0 {
		d = bn
		goto a
	}
	bo = 0
	Fn406(m, z, bo, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		d = bn
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	br = 6514
	if bq != 0 {
		d = br
		goto a
	}
	bs = br
	bt = z
	goto w
}
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bb, b, bc, Q, R, V, S, bd, be, q, C, bf, bg, bh, D int32
	var W, c, T, d, bi, X, bj, Y, bk, E, bl, bm, bn, Z, aa, bo int32
	var u, ab, ac, bp, bq, ad, br, ae, bs, bt, l, y, bu, F, bv, bw int32
	var bx, af, v, ag, ah, by, bz, i, ai, aj, ak, G, al, bA, bB, am int32
	var an, ao, bC, ap, bD, aq, bE, bF, e, ar, bG, bH, bI, bJ, as, at int32
	var au, av, aw, ax, H, bK, I, ay, bL, bM, bN, az, bO, aA, bP, bQ int32
	var w, aB, aC, bR, bS, aD, bT, aE, bU, bV, n, z, bW, J, bX, bY int32
	var bZ, aF, x, aG, aH, b0, b1, j, aI, aJ, aK, K, aL, b2, b3, aM int32
	var aN, b4, aO, b5, aP, b6, b7, o, A, b8, L, b9, ca, cb, aQ, k int32
	var aR, aS, cc, cd, p, aT, ce, cf, aU, cg, ch, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, N, r, s, f, g, h, a5, O, a6, a7, t int32
	var P, a8, a9, ba, B int32
	var ci int64
	_, _ = bh, bn
	U = 0
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	bc = m.G1
	ci = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == U {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 98896
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, E+98279, b)
	a = m.M
c:
	ba = m.G1
	Fn1375(m, ba+85304, 351, ba+2201)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		B = t
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		B = t
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a9
	if a9 != 0 {
		B = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = t
	goto d
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		t = O
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		t = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = O
	goto e
a:
	Fn1344(m, g)
	a = m.M
	Fn1344(m, f)
	a = m.M
	a5 = m.G1
	Fn1375(m, a5+85304, h, a5+2201)
	a = m.M
	O = 0
	goto l
b:
	f = r
	g = 0
	h = s
	goto a
f:
	r = 0
	s = N
	goto b
g:
	bC = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[37])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aq == 0 {
		goto I
	}
	bE = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	e = bE
J:
	ar = 355
	if e == 0 {
		N = ar
		goto f
	}
	bG = m.G31
	if e == bG {
		goto m
	}
	bH = m.G30
	if e == bH {
		goto m
	}
	bI = m.G5
	if e != bI {
		goto K
	}
m:
	bJ = m.G31
	au = base.B2i32(e == bJ)
L:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if au == 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[40])))
	if ax <= H {
		goto p
	}
	if H <= ax>>1 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H + 1
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bL+H<<2))) = I
o:
	bN = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[38])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aA == 0 {
		goto N
	}
	bP = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	w = bP
O:
	if w != 0 {
		goto P
	}
	r = 0
	s = 357
	goto b
q:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto g
Q:
	am = m.G1
	Fn1375(m, am+85304, 352, am+2201)
	a = m.M
	t = T
	goto e
r:
	if u != 0 {
		goto R
	}
	r = 0
	s = 353
	goto b
S:
	bo = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	u = bo
	goto r
T:
	if q == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
i:
	T = 0
	d = m.Env.PyList_New(m, T)
	a = m.M
	if d == T {
		goto Q
	}
	bi = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[36])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if Y == 0 {
		goto S
	}
	bk = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	u = bk
	goto r
j:
	if l2 != 1 {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto i
k:
	S = 0
	bd = m.G1
	be = Fn1500(m, l3, l1+l2<<2, b+64, S, b+60, l2, Q, bd+85637, S)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if be < S {
		goto T
	}
	if l2 != 0 {
		c = q
		goto i
	}
	if q != 0 {
		c = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 98896
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, C+98279, b+32)
	a = m.M
	goto c
G:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto k
R:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bp = m.G5
	if u == bp {
		goto g
	}
	bq = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[36])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ae == 0 {
		goto W
	}
	bs = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	l = bs
X:
	y = 354
	if l == 0 {
		N = y
		goto f
	}
	bu = m.G1
	F = m.Env.PyObject_Repr(m, l)
	a = m.M
	if F != 0 {
		goto Y
	}
	f = 0
	g = l
	h = y
	goto a
W:
	bt = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	l = bt
	goto X
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[41])))
	bw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bx = m.G17
	if bw == bx {
		v = F
		goto t
	}
	af = Fn1501(m, F, bv)
	a = m.M
	if af != 0 {
		v = af
		goto t
	}
	f = 0
	g = l
	h = y
	goto a
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[42])))
	i = m.Env.PyUnicode_Concat(m, bz, v)
	a = m.M
	if i == 0 {
		r = v
		s = y
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak <= G {
		goto w
	}
	if G <= ak>>1 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G + 1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bA+G<<2))) = i
	goto q
w:
	bB = m.Env.PyList_Append(m, d, i)
	a = m.M
	if bB != -1 {
		goto q
	}
	f = 0
	g = i
	h = y
	goto a
I:
	bF = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	e = bF
	goto J
K:
	as = 0
	at = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if at < as {
		f = as
		g = e
		h = ar
		goto a
	}
	au = at
	goto L
p:
	bM = m.Env.PyList_Append(m, d, I)
	a = m.M
	if bM != -1 {
		goto o
	}
	r = 0
	s = 356
	goto b
N:
	bQ = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	w = bQ
	goto O
P:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	bR = m.G5
	if w == bR {
		goto h
	}
	bS = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[38])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aE == 0 {
		goto aa
	}
	bU = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	n = bU
ab:
	z = 358
	if n == 0 {
		N = z
		goto f
	}
	bW = m.G1
	J = m.Env.PyObject_Repr(m, n)
	a = m.M
	if J != 0 {
		goto ac
	}
	f = 0
	g = n
	h = z
	goto a
h:
	b4 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[39])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aP == 0 {
		goto ad
	}
	b6 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	o = b6
ae:
	A = 359
	if o == 0 {
		N = A
		goto f
	}
	b8 = m.G1
	L = m.Env.PyObject_Repr(m, o)
	a = m.M
	if L != 0 {
		goto af
	}
	f = 0
	g = o
	h = A
	goto a
aa:
	bV = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	n = bV
	goto ab
ac:
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[41])))
	bY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bZ = m.G17
	if bY == bZ {
		x = J
		goto y
	}
	aF = Fn1501(m, J, bX)
	a = m.M
	if aF != 0 {
		x = aF
		goto y
	}
	f = 0
	g = n
	h = z
	goto a
y:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[43])))
	j = m.Env.PyUnicode_Concat(m, b1, x)
	a = m.M
	if j == 0 {
		r = x
		s = z
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK <= K {
		goto B
	}
	if K <= aK>>1 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b2+K<<2))) = j
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto h
B:
	b3 = m.Env.PyList_Append(m, d, j)
	a = m.M
	if b3 != -1 {
		goto ah
	}
	f = 0
	g = j
	h = z
	goto a
ad:
	b7 = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	o = b7
	goto ae
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[41])))
	ca = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cb = m.G17
	if ca == cb {
		k = L
		goto C
	}
	aQ = Fn1501(m, L, b9)
	a = m.M
	if aQ != 0 {
		k = aQ
		goto C
	}
	f = 0
	g = o
	h = A
	goto a
C:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[44])))
	p = m.Env.PyUnicode_Join(m, cd, d)
	a = m.M
	if p == 0 {
		r = k
		s = A
		goto b
	}
	aT = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	cg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aW = 25
	aX = 31
	aY = 2
	aZ = 7
	a0 = Fn1549(m, b+64, 4, cg+ch+12, aV<<(uint(aW)%32)>>(uint(aX)%32)+int32(uint32(aV)>>(uint(aY)%32))&aZ|(aU<<(uint(aW)%32)>>(uint(aX)%32)+int32(uint32(aU)>>(uint(aY)%32))&aZ))
	a = m.M
	if a0 == 0 {
		f = k
		g = p
		h = A
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	O = a0
	goto l
}
func Fn2374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, R, bn, S, H, I, T, J, U, K, bo, bp, V, u, W int32
	var L, bq, v, br, bs, bt, w, X, Y, x, Z, N, O, aa, y, ab int32
	var d, c, ac, ad, bu, bv, e, ae, af, p, bw, ag, ah, ai, bx, by int32
	var bz, z, aj, ak, al, bA, bB, bC, bD, am, an, ao, ap, aq, bE, ar int32
	var A, bF, bG, bH, as, q, bI, bJ, k, at, au, bK, bL, P, Q, av int32
	var aw, ax, ay, l, f, az, aA, bM, bN, bO, o, aB, B, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, bP, bQ, g, aO, aP, bR, bS int32
	var bT, bU, aQ, s, aR, aS, n, h, i, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, bV, bW, C, a6, a7, a8, a9, ba, bb, bc int32
	var D, E, bd, be, bf, bg, j, bh, r, F, bi, bj, G, bk, bl, t int32
	var bX int64
	_, _, _ = bt, bw, bz
	bm = m.G0
	b = bm - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	bX = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto g
	}
	if H == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 89170
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	ag = p + 5792
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto L
	}
	ah = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto N
	}
	ai = p + 24710
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, p+98279, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	al = m.G1
	Fn1958(m, al+89063, 761, al+1003)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		t = r
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		t = r
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = r
	goto e
a:
	bh = m.G1
	Fn1958(m, bh+89063, j, bh+1003)
	a = m.M
	r = 0
	goto i
P:
	bA = m.G31
	if e == bA {
		goto p
	}
	bB = m.G30
	if e == bB {
		goto p
	}
	bC = m.G5
	if e != bC {
		goto Q
	}
p:
	bD = m.G31
	an = base.B2i32(e == bD)
R:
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
	if an != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
S:
	bE = m.G1
	ar = 0
	A = m.Env.PyObject_Repr(m, c)
	a = m.M
	if A != 0 {
		goto T
	}
	n = d
	h = 0
	i = ar
b:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if i == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aX = 763
	if h == 0 {
		j = aX
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		j = aX
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	a0 = 763
	if aZ != 0 {
		j = a0
		goto a
	}
	bf = h
	bg = a0
U:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	j = bg
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
V:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483647), ad)
	a = m.M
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
	if e != 0 {
		goto P
	}
	j = 762
	goto a
m:
	switch l2 + -1 {
	case 0:
		N = 0
		goto t
	case 1:
		goto W
	default:
		goto I
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
n:
	K = 0
	bo = m.G1
	bp = Fn2256(m, l3, l1+l2<<2, b+64, K, b+56, l2, H, bo+89170, K)
	a = m.M
	if bp < K {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		L = V
		goto X
	}
	u = *(*int32)(unsafe.Add(a, uint32(S)+8))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	L = u
X:
	if l2 != 0 {
		d = L
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bq != 0 {
		d = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 89170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+98279, b+32)
	a = m.M
	goto g
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < U {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = U + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	goto n
H:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < T {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = T + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto o
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	if N != 0 {
		d = N
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	d = y
	goto f
W:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	N = x
	goto t
J:
	ag = p + 6863
	goto K
L:
	ah = 1
	goto M
N:
	ai = p + 98896
	goto O
u:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		j = E
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		j = E
		goto a
	}
	bf = D
	bg = E
	goto U
Q:
	am = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= am {
		an = am
		goto R
	}
	D = e
	E = 762
	goto u
c:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		r = ba
		goto i
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	r = bc
	goto i
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if a1 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
ae:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto x
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if C != 0 {
		goto af
	}
	j = 765
	goto a
T:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[50])))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bH = m.G17
	if bG == bH {
		q = A
		goto y
	}
	as = Fn2310(m, A, bF)
	a = m.M
	if as != 0 {
		q = as
		goto y
	}
	n = d
	h = 0
	i = ar
	goto b
y:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[51])))
	k = m.Env.PyUnicode_Concat(m, bJ, q)
	a = m.M
	if k == 0 {
		n = d
		h = 0
		i = q
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = m.G43
	if bK == bL {
		goto ag
	}
	l = d
	f = 0
	az = b + 64 | 4
	aA = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bM = m.G69
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[52])))
	if o == 0 {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
aj:
	B = m.Env.PyObject_Vectorcall(m, l, az, aA, o)
	a = m.M
	if f == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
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
	if B != 0 {
		goto ak
	}
	j = 763
	goto a
ag:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
al:
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
am:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto D
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	l = P
	f = Q
	az = b + 64
	aA = 3
	goto ah
ai:
	s = 0
	if f == s {
		n = l
		h = k
		i = s
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		n = l
		h = k
		i = s
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		n = l
		h = k
		i = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = l
	h = k
	i = s
	goto b
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto E
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
an:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto F
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if g == 0 {
		j = 764
		goto a
	}
	bR = m.G31
	if g == bR {
		goto G
	}
	bS = m.G30
	if g == bS {
		goto G
	}
	bT = m.G5
	if g != bT {
		goto ao
	}
G:
	bU = m.G31
	a1 = base.B2i32(g == bU)
	goto v
ao:
	aQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aQ {
		a1 = aQ
		goto v
	}
	D = g
	E = 764
	goto u
af:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
}
func Fn2397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bs, b, s, U, V, ak, W, al, X, am, Y, bt, bu, an, bv int32
	var t, ao, j, ap, bw, u, aq, k, ar, bx, v, as, l, at, by, w int32
	var au, n, bz, Z, bA, aa, bB, ab, av, ac, aw, ad, ax, bC, x, ay int32
	var bD, y, az, bE, z, aA, bF, A, aB, B, bG, bH, bI, f, g, h int32
	var i, aC, C, ae, af, ag, aD, bJ, aE, aF, d, bK, bL, aG, aH, aI int32
	var aJ, c, aK, aL, aM, aN, aO, aP, aQ, bM, o, bN, bO, bP, bQ, bR int32
	var D, aR, aS, p, aT, aU, aV, aW, aX, aY, e, E, aZ, a0, F, a1 int32
	var a2, G, a3, a4, H, a5, a6, I, a7, a8, J, a9, ba, K, bb, bc int32
	var ah, L, bS, bT, bU, N, bd, be, O, bf, bg, P, bh, bi, Q, bj int32
	var bk, R, bl, bm, S, bn, bo, T, bp, bq, br, q int32
	var ai, bV, bW, bX, bY, r int64
	_, _, _ = bI, bK, bU
	aj = 0
	bs = m.G0
	b = bs - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	s = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	if l3 == aj {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 39592
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24710
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+98279, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if T == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	br = m.G1
	Fn1958(m, br+39558, 934, br+1003)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 39592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24710
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, L+98279, b+32)
	a = m.M
	goto e
a:
	aC = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[60])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[61])))
	if aD < 1 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bJ != 40 {
		goto x
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[61]))) = aF
	d = *(*int32)(unsafe.Add(a, uint32(aE+787972+aF<<2)+uint32(_consts[67])))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	bK = m.Env.PyObject_Init(m, d, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
I:
	bM = m.G2
	o = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	D = Fn2282(m, bN, bM+1065, bO, c, bP, bQ, bR)
	a = m.M
	if D == 0 {
		p = c
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		e = D
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS == 0 {
		aX = D
		aY = c
		goto y
	}
	e = D
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto s
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		q = e
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		q = e
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	q = e
	goto c
t:
	if l2 != 3 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bC = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[59])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	bD = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[59])))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	bE = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[59])))
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	bF = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[59])))
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	f = x
	g = y
	h = z
	i = A
	goto a
u:
	Y = 0
	bt = m.G1
	bu = Fn2256(m, l3, l1+l2<<2, b+64, Y, b+96, l2, U, bt+39592, Y)
	a = m.M
	if bu < Y {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an != 0 {
		j = an
		goto Q
	}
	bv = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[59])))
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	j = t
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap != 0 {
		k = ap
		goto S
	}
	bw = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[59])))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	k = u
S:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar != 0 {
		l = ar
		goto U
	}
	bx = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[59])))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	l = v
U:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at != 0 {
		n = at
		goto W
	}
	by = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[59])))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	n = w
W:
	if 2 < uint32(l2) {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bz != 0 {
		goto Y
	}
	ah = l2
	goto l
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto u
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto v
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto w
Y:
	Z = l2 + 1
	if Z == 3 {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if bA == 0 {
		ah = Z
		goto l
	}
	aa = l2 + 2
	if aa == 3 {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+96+aa<<2)))
	if bB == 0 {
		ah = aa
		goto l
	}
	f = j
	g = k
	h = l
	i = n
	goto a
y:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	e = aX
	goto d
m:
	aT = m.G1
	Fn1958(m, aT+39558, 934, aT+1003)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		e = 0
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	aW = 0
	if aV != 0 {
		e = aW
		goto d
	}
	aX = aW
	aY = p
	goto y
x:
	bL = *(*int32)(unsafe.Add(a, uint32(C)+152))
	aG = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if aG != 0 {
		c = aG
		goto B
	}
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		p = aH
		goto m
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	p = aJ
	goto m
}
func Fn4277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, br, b, bs, L, N, Y, bt, bu, j, E, bv, bw, bx, F, Z int32
	var i, by, aa, bz, ab, bA, G, bB, bC, bD, ac, ad, bE, d, ae, bF int32
	var O, bG, r, af, ag, bH, bI, bJ, ah, e, bK, ai, bL, aj, bM, bN int32
	var k, ak, al, P, am, an, ao, ap, aq, bO, Q, bP, s, ar, as, bQ int32
	var bR, bS, at, f, bT, au, bU, av, bV, bW, l, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, bX, aG, bY, aH, bZ, b0, c, aI, aJ, aK, b1 int32
	var R, b2, t, aL, aM, b3, b4, b5, aN, g, b6, aO, b7, aP, b8, b9 int32
	var h, aQ, aR, aS, ca, cb, S, T, aT, aU, aV, aW, p, u, aX, aY int32
	var cc, cd, v, aZ, a0, a1, a2, ce, cf, H, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, U, V, w, x, y, bf, bg, W, z, A int32
	var B, C, bh, bi, n, o, I, bj, bk, bl, bm, J, bn, q, K, bo int32
	var bp, bq, D int32
	var cg int64
	_, _ = bx, bD
	X = 0
	br = m.G0
	b = br - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	bs = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	if l3 == X {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 5567
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 98896
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+98279, b)
	a = m.M
a:
	bq = m.G1
	Fn4117(m, bq+5538, 633, bq+1880)
	a = m.M
	D = 0
b:
	m.G0 = b + 64
	return D
n:
	if d != 0 {
		goto M
	}
	J = 635
e:
	bn = m.G1
	Fn4117(m, bn+5538, J, bn+1880)
	a = m.M
	q = 0
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		D = q
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		D = q
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		D = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = q
	goto b
N:
	bE = m.Env.PyObject_GetAttr(m, i, aa)
	a = m.M
	d = bE
	goto n
O:
	if j == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	by = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[69])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ab == 0 {
		goto N
	}
	bA = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, i, aa)
	a = m.M
	d = bA
	goto n
l:
	if l2 != 1 {
		goto L
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	i = F
	goto f
m:
	bt = m.G1
	bu = Fn4188(m, l3, l1+l2<<2, b+56, b+52, l2, L, bt+5567)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bu < 0 {
		goto O
	}
	if l2 != 0 {
		i = j
		goto f
	}
	if j != 0 {
		i = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 5567
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 98896
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, E+98279, b+32)
	a = m.M
	goto a
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto m
M:
	ae = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[70])))
	O = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[71])))
	bG = *(*int32)(unsafe.Add(a, uint32(O)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, O, bG)
	a = m.M
	if r == 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
p:
	bK = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[72])))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aj == 0 {
		goto S
	}
	bM = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	k = bM
T:
	if k != 0 {
		goto U
	}
	U = e
	V = 636
q:
	w = 0
	x = U
	y = V
g:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	W = 0
	if x == W {
		n = W
		o = w
		I = y
		goto h
	}
	z = W
	A = w
	B = x
	C = y
s:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		n = z
		o = A
		I = C
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		n = z
		o = A
		I = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	n = z
	o = A
	I = C
h:
	if o == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	J = I
	goto e
t:
	U = 0
	V = 636
	goto q
R:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto V
	}
	bH = m.G11
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ag, bI)
	a = m.M
	if bJ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ah = Fn4133(m, O)
	a = m.M
	if ah == 0 {
		goto t
	}
	e = ah
	goto p
S:
	bN = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	k = bN
	goto T
U:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	P = 0
	am = 635
	an = Fn4240(m, d, k)
	a = m.M
	if an < P {
		w = k
		x = P
		y = am
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if an != 0 {
		goto W
	}
	aq = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[70])))
	Q = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[71])))
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, Q, bP)
	a = m.M
	if s == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		f = s
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
	f = s
w:
	bT = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[73])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if av == 0 {
		goto Y
	}
	bV = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	l = bV
Z:
	if l != 0 {
		goto aa
	}
	w = f
	x = P
	y = 637
	goto g
x:
	U = 0
	V = 637
	goto q
y:
	z = 0
	A = c
	B = c
	C = be
	goto s
z:
	be = 641
	goto y
c:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		q = bb
		goto o
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	q = bd
	goto o
d:
	bX = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[74])))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aH == 0 {
		goto ab
	}
	bZ = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, i, aG)
	a = m.M
	c = bZ
ac:
	aI = 640
	if c == 0 {
		J = aI
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
ad:
	aK = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[70])))
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[75])))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b1, R, b2)
	a = m.M
	if t == 0 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		g = t
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aL + 1
	g = t
A:
	b6 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[76])))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aP == 0 {
		goto af
	}
	b8 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	h = b8
ag:
	aQ = 641
	if h != 0 {
		goto ah
	}
	z = g
	A = c
	B = c
	C = aQ
	goto s
W:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
X:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ai
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, as, bR)
	a = m.M
	if bS == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	at = Fn4133(m, Q)
	a = m.M
	if at == 0 {
		goto x
	}
	f = at
	goto w
Y:
	bW = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	l = bW
	goto Z
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto B
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ay = 0
	az = Fn4240(m, d, l)
	a = m.M
	if !(ay <= az) {
		w = ay
		x = l
		y = am
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if az != 0 {
		goto d
	}
	goto c
ab:
	b0 = m.Env.PyObject_GetAttr(m, i, aG)
	a = m.M
	c = b0
	goto ac
ae:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto aj
	}
	b3 = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aM, b4)
	a = m.M
	if b5 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aN = Fn4133(m, R)
	a = m.M
	if aN == 0 {
		goto z
	}
	g = aN
	goto A
af:
	b9 = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	h = b9
	goto ag
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cb = m.G43
	if ca == cb {
		goto ak
	}
	p = 0
	u = h
	aX = b + 60
	aY = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd
	v = Fn4128(m, u, aX, aY)
	a = m.M
	if p == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if v == 0 {
		be = aQ
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	H = m.Env.PyObject_VectorcallMethod(m, cf, b+56, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if H == 0 {
		J = aI
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
ak:
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aT + 1
am:
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aU + 1
an:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto J
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	p = T
	u = S
	aX = b + 56
	aY = 2
	goto al
}
func Fn4513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bF, b, d, L, ag, N, O, ah, P, ai, Q, aj, R, ak, S int32
	var al, bG, bH, am, bI, an, bJ, ao, T, ap, bK, aq, bL, ar, U, as int32
	var bM, at, bN, au, V, av, r, aw, W, bO, s, bP, bQ, bR, t, ax int32
	var ay, e, u, az, aA, v, aB, aC, aD, w, aE, aF, aG, aH, x, aI int32
	var X, Y, Z, aa, ab, aJ, bS, aK, bT, aL, ac, bU, aM, bV, aN, ad int32
	var bW, aO, bX, aP, ae, y, aQ, h, i, j, k, aR, z, af, aS, bY int32
	var aT, aU, f, bZ, l, b0, aV, aW, aX, b1, b2, b3, b4, aY, aZ, a0 int32
	var a1, c, a2, a3, a4, a5, a6, a7, b5, A, b6, b7, a8, b8, B, a9 int32
	var ba, o, bb, bc, bd, be, bf, bg, g, C, bh, bi, D, bj, bk, E int32
	var bl, bm, F, bn, bo, G, bp, bq, br, bs, H, bt, bu, I, bv, bw int32
	var J, bx, by, K, bz, bA, bB, bC, bD, p int32
	var bE, b9, ca, cb, n int64
	_, _, _, _ = bR, bZ, b0, b3
	q = 0
	bF = m.G0
	b = bF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == q {
		p = q
		goto b
	}
	L = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 46152
	b0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto F
	}
	aV = l + 5792
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 1 {
		goto H
	}
	aW = 5
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	if l2 < 1 {
		goto J
	}
	aX = l + 24710
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, l+98279, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bB {
		goto v
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bD = m.G1
	Fn4344(m, bD+46133, 206, bD+1095)
	a = m.M
	p = q
b:
	m.G0 = b + 128
	return p
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= br {
		p = g
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		p = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = g
	goto b
w:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	g = bg
	goto a
o:
	bb = m.G1
	Fn4344(m, bb+46133, 206, bb+1095)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		g = 0
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	be = 0
	if bd != 0 {
		g = be
		goto a
	}
	bf = o
	bg = be
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a3 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a4 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a5 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
Q:
	b5 = m.G2
	A = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[87])))
	B = Fn4493(m, b6, b5+2471, b7, c, a8, a8, b8)
	a = m.M
	if B == 0 {
		o = c
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		g = B
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba == 0 {
		bf = c
		bg = B
		goto w
	}
	g = B
	goto a
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+152))
	aY = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if aY != 0 {
		c = aY
		goto x
	}
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		o = aZ
		goto o
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	o = a1
	goto o
d:
	aR = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[82])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[83])))
	if aS < 1 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bY != 48 {
		goto y
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[83]))) = aU
	f = *(*int32)(unsafe.Add(a, uint32(aT+807844+aU<<2)+1224))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(f))) = n
	bZ = m.Env.PyObject_Init(m, f, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto x
p:
	e = 0
	switch l2 + -1 {
	case 0:
		X = e
		Y = e
		Z = e
		aa = e
		goto z
	case 1:
		aF = e
		aG = e
		aH = e
		goto A
	case 2:
		aC = e
		aD = e
		goto B
	case 3:
		aA = e
		goto C
	case 4:
		goto R
	default:
		goto E
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
q:
	bG = m.G1
	bH = Fn4471(m, l3, l1+l2<<2, b+64, d, b+96, l2, N, bG+46152, 1)
	a = m.M
	if bH < 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am != 0 {
		T = am
		goto S
	}
	bI = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < an {
		goto T
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = an + 1
T:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	T = ao
S:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		U = ap
		goto U
	}
	bK = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aq {
		goto V
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aq + 1
V:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	U = ar
U:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as != 0 {
		V = as
		goto W
	}
	bM = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < at {
		goto X
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = at + 1
X:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	V = au
W:
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av != 0 {
		W = av
		goto Y
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	W = r
Y:
	if l2 != 0 {
		h = U
		i = W
		j = T
		k = V
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		h = U
		i = W
		j = T
		k = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 46152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, s+98279, b+32)
	a = m.M
	goto e
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	goto q
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto t
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto u
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	if Z != 0 {
		ac = Z
		goto ag
	}
	bS = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aK {
		goto ah
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aK + 1
ah:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	ac = aL
ag:
	if X != 0 {
		ad = X
		goto ai
	}
	bU = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aM {
		goto aj
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aM + 1
aj:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	ad = aN
ai:
	if aa != 0 {
		ae = aa
		goto ak
	}
	bW = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aO {
		goto al
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aO + 1
al:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	ae = aP
ak:
	if Y != 0 {
		h = ad
		i = Y
		j = ac
		k = ae
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	h = ad
	i = y
	j = ac
	k = ae
	goto d
A:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	X = aH
	Y = aF
	Z = x
	aa = aG
	goto z
B:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aF = aC
	aG = aD
	aH = w
	goto A
C:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aC = aA
	aD = v
	goto B
R:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aA = u
	goto C
F:
	aV = l + 6863
	goto G
H:
	aW = 1
	goto I
J:
	aX = l + 98896
	goto K
}
func Fn4669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, a7, c, a8, x, y, E, z, a9, ba, o, s, bb, bc, bd, t int32
	var F, b, be, G, bf, H, bg, u, bh, bi, bj, I, J, bk, e, bl int32
	var bm, bn, bo, K, L, N, O, P, bp, Q, R, bq, br, bs, bt, S int32
	var T, U, bu, V, W, bv, bw, f, X, bx, by, bz, bA, Y, Z, aa int32
	var ab, bB, ac, bC, ad, bD, bE, g, bF, bG, bH, bI, ae, af, ag, ah int32
	var ai, aj, bJ, ak, bK, al, bL, bM, h, bN, bO, bP, bQ, am, an, ao int32
	var ap, aq, ar, bR, bS, v, as, at, au, av, bT, aw, bU, ax, bV, bW int32
	var i, ay, bX, bY, bZ, b0, az, aA, aB, aC, b1, aD, b2, aE, b3, b4 int32
	var j, b5, b6, b7, b8, aF, aG, aH, aI, b9, aJ, ca, aK, cb, cc, cd int32
	var ce, aL, cf, aM, cg, aN, ch, ci, k, aO, aP, aQ, cj, ck, w, aR int32
	var A, aS, aT, aU, aV, aW, aX, aY, B, aZ, l, n, a0, a1, d, a2 int32
	var C, a3, p, q, a4, a5, a6, r int32
	var cl int64
	_, _ = bd, bj
	D = 0
	a7 = m.G0
	c = a7 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	a8 = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cl
	if l3 == D {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 47196
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 98896
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+98279, c)
	a = m.M
b:
	a6 = m.G1
	Fn4538(m, a6+47064, 309, a6+1246)
	a = m.M
	r = 0
e:
	m.G0 = c + 64
	return r
l:
	if e != 0 {
		goto D
	}
	d = 325
a:
	a2 = m.G1
	Fn4538(m, a2+47064, d, a2+1246)
	a = m.M
	C = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if a3 == C {
		r = C
		goto e
	}
	p = a3
	q = C
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		r = q
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		r = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = q
	goto e
E:
	bk = m.Env.PyObject_GetAttr(m, b, G)
	a = m.M
	e = bk
	goto l
F:
	if o == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
g:
	be = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[89])))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if H == 0 {
		goto E
	}
	bg = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	e = bg
	goto l
j:
	if l2 != 1 {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	b = t
	goto g
k:
	z = 0
	a9 = m.G1
	ba = Fn4639(m, l3, l1+l2<<2, c+56, z, c+52, l2, x, a9+47196, z)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ba < z {
		goto F
	}
	if l2 != 0 {
		b = o
		goto g
	}
	if o != 0 {
		b = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s + 47196
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s + 98896
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+98279, c+32)
	a = m.M
	goto b
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	goto k
D:
	bl = m.G31
	if e == bl {
		goto m
	}
	bm = m.G30
	if e == bm {
		goto m
	}
	bn = m.G5
	if e != bn {
		goto I
	}
m:
	bo = m.G31
	L = base.B2i32(e == bo)
J:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L != 0 {
		goto K
	}
	bp = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[92])))
	R = *(*int32)(unsafe.Add(a, uint32(P)+76))
	if R == 0 {
		goto L
	}
	bq = m.G31
	br = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, b, Q, bq)
	a = m.M
	S = br
M:
	if 0 <= S {
		goto N
	}
	d = 326
	goto a
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		d = n
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
	goto a
I:
	K = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= K {
		L = K
		goto J
	}
	l = e
	n = 325
	goto c
h:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = B + 1
	p = b
	q = aZ
	goto f
K:
	bu = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[90])))
	W = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if W == 0 {
		goto O
	}
	bv = m.T0[W].(func(*base.Module, int32, int32) int32)(m, b, V)
	a = m.M
	f = bv
P:
	X = 328
	if f == 0 {
		d = X
		goto a
	}
	bx = m.G31
	if f == bx {
		goto o
	}
	by = m.G30
	if f == by {
		goto o
	}
	bz = m.G5
	if f != bz {
		goto Q
	}
o:
	bA = m.G31
	Z = base.B2i32(f == bA)
R:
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
	if Z == 0 {
		goto q
	}
	bB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[93])))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ad == 0 {
		goto S
	}
	bD = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	g = bD
T:
	if g == 0 {
		d = X
		goto a
	}
	bF = m.G31
	if g == bF {
		goto r
	}
	bG = m.G30
	if g == bG {
		goto r
	}
	bH = m.G5
	if g != bH {
		goto U
	}
r:
	bI = m.G31
	af = base.B2i32(g == bI)
V:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if af != 0 {
		goto q
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj < 1073741824 {
		B = aj
		goto h
	}
	p = b
	q = ai
	goto f
L:
	bs = m.G31
	bt = m.Env.PyObject_SetAttr(m, b, Q, bs)
	a = m.M
	S = bt
	goto M
N:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U < 1073741824 {
		B = U
		goto h
	}
	p = b
	q = T
	goto f
O:
	bw = m.Env.PyObject_GetAttr(m, b, V)
	a = m.M
	f = bw
	goto P
Q:
	Y = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= Y {
		Z = Y
		goto R
	}
	l = f
	n = 328
	goto c
q:
	bJ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[91])))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if al == 0 {
		goto W
	}
	bL = m.T0[al].(func(*base.Module, int32, int32) int32)(m, b, ak)
	a = m.M
	h = bL
X:
	if h != 0 {
		goto Y
	}
	d = 330
	goto a
S:
	bE = m.Env.PyObject_GetAttr(m, b, ac)
	a = m.M
	g = bE
	goto T
U:
	ae = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ae {
		af = ae
		goto V
	}
	l = g
	n = 328
	goto c
W:
	bM = m.Env.PyObject_GetAttr(m, b, ak)
	a = m.M
	h = bM
	goto X
Y:
	bN = m.G31
	if h == bN {
		goto t
	}
	bO = m.G30
	if h == bO {
		goto t
	}
	bP = m.G5
	if h != bP {
		goto Z
	}
t:
	bQ = m.G31
	an = base.B2i32(h == bQ)
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if an != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
ab:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ar
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	v = m.Env.PyObject_VectorcallMethod(m, bS, c+56, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	if v != 0 {
		goto ac
	}
	d = 331
	goto a
Z:
	am = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= am {
		an = am
		goto aa
	}
	l = h
	n = 330
	goto c
d:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741824 <= aY {
		p = b
		q = aX
		goto f
	}
	B = aY
	goto h
ac:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bT = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[95])))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ax == 0 {
		goto ad
	}
	bV = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, b, aw)
	a = m.M
	i = bV
ae:
	ay = 332
	if i == 0 {
		d = ay
		goto a
	}
	bX = m.G31
	if i == bX {
		goto x
	}
	bY = m.G30
	if i == bY {
		goto x
	}
	bZ = m.G5
	if i != bZ {
		goto af
	}
x:
	b0 = m.G31
	aA = base.B2i32(i == b0)
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if aA == 0 {
		goto d
	}
	b1 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[96])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aE == 0 {
		goto ah
	}
	b3 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, aD)
	a = m.M
	j = b3
ai:
	if j == 0 {
		d = ay
		goto a
	}
	b5 = m.G31
	if j == b5 {
		goto z
	}
	b6 = m.G30
	if j == b6 {
		goto z
	}
	b7 = m.G5
	if j != b7 {
		goto aj
	}
z:
	b8 = m.G31
	aG = base.B2i32(j == b8)
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if aG != 0 {
		goto d
	}
	b9 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[96])))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if aK == 0 {
		goto al
	}
	cb = m.G31
	cc = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, b, aJ, cb)
	a = m.M
	aL = cc
am:
	if 0 <= aL {
		goto an
	}
	d = 333
	goto a
ad:
	bW = m.Env.PyObject_GetAttr(m, b, aw)
	a = m.M
	i = bW
	goto ae
af:
	az = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= az {
		aA = az
		goto ag
	}
	l = i
	n = 332
	goto c
ah:
	b4 = m.Env.PyObject_GetAttr(m, b, aD)
	a = m.M
	j = b4
	goto ai
aj:
	aF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aF {
		aG = aF
		goto ak
	}
	l = j
	n = 332
	goto c
al:
	cd = m.G31
	ce = m.Env.PyObject_SetAttr(m, b, aJ, cd)
	a = m.M
	aL = ce
	goto am
an:
	cf = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[95])))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aN == 0 {
		goto ao
	}
	ch = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	k = ch
ap:
	aO = 334
	if k == 0 {
		d = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
aq:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aQ
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	w = m.Env.PyObject_VectorcallMethod(m, ck, c+56, int32(-2147483647), aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto i
	}
	A = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		aT = A
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS
ar:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if w == 0 {
		d = aO
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
ao:
	ci = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	k = ci
	goto ap
}
func Fn4951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, Z, bs, G, H, aa, I, bt, bu, ab, bv, ac, bw, ad, J int32
	var bx, u, by, bz, bA, v, ae, af, K, ag, bB, ah, bC, ai, L, aj int32
	var N, bD, O, bE, l, ak, w, bF, bG, bH, x, al, am, an, ao, bI int32
	var bJ, bK, ap, f, bL, aq, bM, ar, bN, bO, g, as, at, bP, bQ, P int32
	var Q, au, av, aw, ax, j, n, ay, az, aA, e, aB, aC, aD, aE, aF int32
	var bR, bS, bT, bU, aG, aH, aI, aJ, bV, aK, R, bW, aL, bX, bY, d int32
	var aM, S, bZ, aN, aO, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var y, T, z, U, aP, i, cb, cc, o, aQ, aR, aS, cd, ce, p, aT int32
	var aU, aV, V, aW, aX, aY, aZ, cf, W, cg, q, a0, a1, ch, ci, cj int32
	var a2, a3, a4, a5, a6, a7, h, ck, cl, X, Y, a8, a9, ba, bb, k int32
	var bc, r, bd, be, bf, bg, bh, bi, bj, A, B, bk, bl, C, D, c int32
	var bm, s, E, bn, bo, F, bp, bq, t int32
	var cm int64
	_, _ = bA, bH
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	cm = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	if l3 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 72662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, w+98279, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	an = m.G1
	Fn4709(m, an+72610, 642, an+1425)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		t = s
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		t = s
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = s
	goto c
a:
	bm = m.G1
	Fn4709(m, bm+72610, c, bm+1425)
	a = m.M
	s = 0
	goto p
g:
	bL = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[102])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ar == 0 {
		goto F
	}
	bN = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	g = bN
G:
	if g != 0 {
		goto H
	}
	A = 690
	B = f
I:
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		c = A
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		c = A
		goto a
	}
	C = A
	D = B
h:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = C
	goto a
J:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto q
	}
	bI = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ao, bJ)
	a = m.M
	if bK != 0 {
		goto K
	}
	c = 690
	goto a
i:
	aj = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[100])))
	O = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[101])))
	bE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bD, O, bE)
	a = m.M
	if l == 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		f = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
	f = l
	goto g
n:
	if l2 != 1 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bB = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ah {
		goto M
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ah + 1
M:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	L = ai
	goto i
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
o:
	I = 0
	bt = m.G1
	bu = Fn4877(m, l3, l1+l2<<2, b+64, I, b+56, l2, G, bt+72662, I)
	a = m.M
	if bu < I {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab != 0 {
		J = ab
		goto N
	}
	bv = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ac {
		goto O
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ac + 1
O:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	J = ad
N:
	if l2 != 0 {
		L = J
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bx != 0 {
		L = J
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 72662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, u+98279, b+32)
	a = m.M
	goto d
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	goto o
q:
	ap = Fn4712(m, O)
	a = m.M
	if ap != 0 {
		f = ap
		goto g
	}
	c = 690
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
F:
	bO = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	g = bO
	goto G
H:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = m.G43
	if bP == bQ {
		goto Q
	}
	j = 0
	n = g
	ay = b + 68
	az = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aA = 0
	e = Fn4697(m, n, ay, az, aA)
	a = m.M
	if j == aA {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	aF = 690
	if e == 0 {
		c = aF
		goto a
	}
	bR = m.G31
	if e == bR {
		goto t
	}
	bS = m.G30
	if e == bS {
		goto t
	}
	bT = m.G5
	if e != bT {
		goto S
	}
t:
	bU = m.G31
	aH = base.B2i32(e == bU)
T:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aH == 0 {
		goto U
	}
	bV = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[104])))
	R = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aL == 0 {
		goto V
	}
	bX = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, R, aK)
	a = m.M
	d = bX
W:
	aM = 692
	if d == 0 {
		c = aM
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = m.G17
	if S != bZ {
		goto X
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN <= 1073741823 {
		goto Y
	}
	i = d
k:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[105])))
	o = m.Env.PyUnicode_Concat(m, cc, i)
	a = m.M
	if o != 0 {
		goto Z
	}
	A = 692
	B = i
	goto I
Q:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	j = Q
	n = P
	ay = b + 64
	az = 2
	goto R
l:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = m.G43
	if ck == cl {
		goto ac
	}
	k = 0
	bc = b + 68
	r = h
	bd = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	be = 0
	bf = Fn4697(m, r, bc, bd, be)
	a = m.M
	if k == be {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if bf != 0 {
		s = bf
		goto p
	}
	c = 695
	goto a
ae:
	if 1073741823 < T {
		c = aM
		goto a
	}
	a6 = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	a7 = 692
	if a6 != 0 {
		c = a7
		goto a
	}
	C = a7
	D = d
	goto h
af:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		c = aF
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	a5 = 690
	if a4 == 0 {
		C = a5
		D = e
		goto h
	}
	c = a5
	goto a
S:
	aG = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aG < 0 {
		goto af
	}
	aH = aG
	goto T
U:
	aZ = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[100])))
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[103])))
	cg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, cf, W, cg)
	a = m.M
	if q == 0 {
		goto ag
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		h = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a0 + 1
	h = q
	goto l
V:
	bY = m.Env.PyObject_GetAttr(m, R, aK)
	a = m.M
	d = bY
	goto W
x:
	if 1073741823 < U {
		i = z
		goto k
	}
	aP = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		i = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = z
	goto k
X:
	b0 = m.G36
	if S != b0 {
		goto ah
	}
	b1 = m.G36
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
	b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	y = b3
y:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == 0 {
		goto ae
	}
	z = y
	U = T
	goto x
Y:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	z = d
	U = aO
	goto x
ah:
	b4 = m.G35
	if S == b4 {
		b5 = m.G35
		b6 = *(*int32)(unsafe.Add(a, uint32(b5)+44))
		b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		y = b7
		goto y
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[106])))
	ca = m.Env.PyObject_Format(m, d, b9)
	a = m.M
	y = ca
	goto y
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	p = Fn4697(m, ce, b+68, -2147483647, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	aV = 691
	if p == 0 {
		c = aV
		goto a
	}
	V = 0
	Fn4743(m, p, V, V, V)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		c = aV
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	aY = 691
	if aX == 0 {
		C = aY
		D = p
		goto h
	}
	c = aY
	goto a
ag:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto B
	}
	ch = m.G11
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, a1, ci)
	a = m.M
	if cj != 0 {
		goto ai
	}
	c = 695
	goto a
B:
	a2 = Fn4712(m, W)
	a = m.M
	if a2 != 0 {
		h = a2
		goto l
	}
	c = 695
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ac:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a9 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a9 + 1
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	k = Y
	bc = b + 64
	r = X
	bd = 3
	goto ad
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, a1, b, a2, q, N, C, O, D, a3, a4, E, a5, a6, a7, r int32
	var a8, a9, ba, F, P, g, j, Q, bb, bc, bd, s, be, bf, bg, R int32
	var S, bh, bi, d, T, U, t, bj, bk, bl, bm, V, W, X, Y, h int32
	var Z, bn, bo, bp, aa, bq, ab, br, bs, u, ac, ad, ae, af, ag, ah int32
	var bt, bu, bv, bw, i, ai, bx, by, bz, aj, bA, ak, bB, bC, v, al int32
	var am, an, ao, ap, bD, G, bE, n, aq, ar, bF, bG, bH, as, at, au int32
	var f, bI, av, bJ, aw, bK, bL, e, w, ax, bM, bN, bO, bP, bQ, bR int32
	var H, I, ay, az, aA, aB, aC, o, k, aD, aE, x, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, J, aO, aP, bS, bT, bU, bV, K, aQ, aR, y int32
	var aS, z, bW, bX, bY, bZ, aT, aU, c, aV, l, A, aW, aX, B, aY int32
	var aZ, a0, p int32
	var b0, b1 int64
	_, _, _, _, _, _, _, _ = ba, bd, bg, bp, bv, bz, bV, bZ
	L = 0
	a1 = m.G0
	b = a1 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	a2 = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	if l3 == L {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s + 50078
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s + 98896
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, s+98279, b+96)
	a = m.M
b:
	a0 = m.G1
	Fn4709(m, a0+50057, 1003, a0+1425)
	a = m.M
	p = 0
d:
	m.G0 = b + 176
	return p
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if B == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if A == 0 {
		p = l
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		p = l
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = l
	goto d
a:
	aV = m.G1
	Fn4709(m, aV+50057, c, aV+1425)
	a = m.M
	l = 0
	goto e
A:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
B:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = S
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	d = m.Env.PyObject_VectorcallMethod(m, bi, b+160, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	t = 1004
	if d == 0 {
		c = t
		goto a
	}
	bj = m.G31
	if d == bj {
		goto l
	}
	bk = m.G30
	if d == bk {
		goto l
	}
	bl = m.G5
	if d != bl {
		goto C
	}
l:
	bm = m.G31
	W = base.B2i32(d == bm)
D:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if W != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h != 0 {
		goto E
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z + 33704
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, Z+63452, b+16)
	a = m.M
	c = 1005
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j != 0 {
		goto A
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 33704
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, Q+63452, b)
	a = m.M
	c = 1004
	goto a
i:
	if l2 != 1 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	goto f
x:
	E = 0
	a5 = m.G1
	a6 = Fn4877(m, l3, N, b+160, E, b+156, l2, q, a5+50078, E)
	a = m.M
	if a6 < E {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a7 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r + 50078
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r + 98896
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, r+98279, b+128)
	a = m.M
	goto b
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	D = 0
	a3 = m.G1
	a4 = Fn4877(m, l3, N, b+160, D, b+156, l2, q, a3+50078, D)
	a = m.M
	if D <= a4 {
		goto f
	}
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	bW = m.G1
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, bW+63452, b+32)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		c = y
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = y
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	bS = m.G1
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, bS+63452, b+80)
	a = m.M
	K = 1008
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		c = K
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		c = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = K
	goto a
H:
	J = 1008
	if 1073741823 < w {
		c = J
		goto a
	}
	aO = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = J
	goto a
c:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		l = aL
		goto e
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	l = aN
	goto e
g:
	bI = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[110])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aw == 0 {
		goto I
	}
	bK = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	e = bK
J:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto H
	}
	if 1073741823 < w {
		goto p
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bN != 0 {
		goto K
	}
	aP = bM + 33704
	goto o
L:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		c = t
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = t
	goto a
C:
	V = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if V < 0 {
		goto L
	}
	W = V
	goto D
E:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
M:
	bq = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ab == 0 {
		y = 1005
		aS = bq + 50120
		z = h
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ab
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	u = m.Env.PyObject_VectorcallMethod(m, bs, b+160, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if u == 0 {
		c = 1005
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ag == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 48320
		bt = m.G15
		bu = *(*int32)(unsafe.Add(a, uint32(bt)))
		bv = m.Env.PyErr_Format(m, bu, ah+63452, b+48)
		a = m.M
		c = 1006
		goto a
	}
	bw = m.G5
	if ag == bw {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if i == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai + 33704
		bx = m.G15
		by = *(*int32)(unsafe.Add(a, uint32(bx)))
		bz = m.Env.PyErr_Format(m, by, ai+63452, b+64)
		a = m.M
		c = 1007
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
N:
	bA = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ak == 0 {
		y = 1007
		aS = bA + 49719
		z = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	v = m.Env.PyObject_VectorcallMethod(m, bC, b+160, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if v == 0 {
		c = 1007
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	ap = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[100])))
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[111])))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bD, G, bE)
	a = m.M
	if n == 0 {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		f = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	f = n
	goto g
O:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto u
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, ar, bG)
	a = m.M
	if bH != 0 {
		goto P
	}
	c = 1008
	goto a
u:
	as = Fn4712(m, G)
	a = m.M
	if as != 0 {
		f = as
		goto g
	}
	c = 1008
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
I:
	bL = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	e = bL
	goto J
K:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bP == 0 {
		aP = bO + 48320
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G43
	if bQ == bR {
		goto Q
	}
	aC = b + 164
	o = e
	k = 0
	aD = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k
	b1 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(b1, int64(32))
	aE = 0
	x = Fn4697(m, o, aC, aD, aE)
	a = m.M
	if k == aE {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if x != 0 {
		goto S
	}
	c = 1008
	goto a
Q:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
T:
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
U:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aC = b + 160
	o = H
	k = I
	aD = 3
	goto R
S:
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
}
func Fn4980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, ah, bC, w, ai, N, aj, O, ak, P, bD, bE, Q, al, R int32
	var am, x, bF, bG, bH, S, bI, bJ, an, T, U, ao, bK, ap, aq, V int32
	var l, n, bL, bM, bN, bO, ar, as, at, au, bP, W, bQ, p, av, aw int32
	var bR, bS, bT, ax, f, bU, ay, bV, az, bW, bX, g, aA, aB, bY, bZ int32
	var X, Y, aC, aD, aE, aF, q, o, aG, aH, aI, c, aJ, aK, aL, aM int32
	var b0, b1, aN, y, b2, b3, b4, aO, d, b5, aP, Z, z, b6, b7, b8 int32
	var aQ, i, aa, b9, ca, cb, aR, cc, cd, aS, aT, aU, aV, aW, r, A int32
	var B, aX, aY, C, D, E, aZ, a0, a1, a2, a3, a4, a5, ce, cf, s int32
	var a6, a7, a8, ab, a9, ba, bb, bc, bd, be, bf, cg, ac, ch, t, bg int32
	var bh, ci, cj, ck, bi, j, cl, F, bj, bk, bl, ad, bm, bn, bo, cm int32
	var bp, h, e, bq, ae, cn, af, G, ag, br, k, H, bs, bt, I, bu int32
	var bv, u, J, co, cp, cq, K, bw, bx, L, by, bz, bA, v int32
	var cr int64
	_, _ = bH, cq
	bB = m.G0
	b = bB - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ah = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	cr = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto m
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto n
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 48403
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24710
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, x+98279, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bA = m.G1
	Fn4709(m, bA+48389, 1093, bA+1425)
	a = m.M
	v = 0
f:
	m.G0 = b + 112
	return v
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 48403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 24710
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, J+98279, b+32)
	a = m.M
	goto d
F:
	u = l + 2
	goto b
G:
	u = l + 3
	goto b
g:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[100])))
	W = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[114])))
	bQ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bP, W, bQ)
	a = m.M
	if p == 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		f = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
	f = p
o:
	bU = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[115])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if az == 0 {
		goto I
	}
	bW = m.T0[az].(func(*base.Module, int32, int32) int32)(m, f, ay)
	a = m.M
	g = bW
J:
	if g != 0 {
		goto K
	}
	C = 1094
	D = f
	E = 0
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		h = C
		e = E
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 == 0 {
		bc = C
		bd = D
		be = E
		goto p
	}
	h = C
	e = E
a:
	bq = m.G1
	Fn4709(m, bq+48389, h, bq+1425)
	a = m.M
	if e == 0 {
		goto q
	}
	ae = e
M:
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = cn
	G = 0
	ag = ae
N:
	if 1073741823 < af {
		k = G
		goto h
	}
	br = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = br
	if br != 0 {
		k = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k = G
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		v = k
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		v = k
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		v = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	v = k
	goto f
r:
	an = (2 - l2) & 3
	if an == 0 {
		V = l2
		goto O
	}
	T = l2
	U = b + 64 + l2<<2
	ao = an
P:
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	if bK == 0 {
		u = T
		goto b
	}
	ap = T + 1
	aq = ao + -1
	if aq != 0 {
		T = ap
		U = U + 4
		ao = aq
		goto P
	}
	V = ap
O:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = V
	n = b + 64 + V<<2
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if bL == 0 {
		u = l
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bM != 0 {
		goto R
	}
	u = l + 1
	goto b
C:
	S = 0
	bI = m.G1
	bJ = Fn4877(m, l3, ai, b+80, S, b+64, l2, w, bI+48403, S)
	a = m.M
	if bJ < S {
		goto d
	}
	goto r
m:
	if l2 != 2 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	P = 0
	bD = m.G1
	bE = Fn4877(m, l3, ai, b+80, P, b+64, l2, w, bD+48403, P)
	a = m.M
	if bE < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	goto n
R:
	bN = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bN == 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bO == 0 {
		goto G
	}
	ar = l + 4
	if ar != 2 {
		l = ar
		n = n + 16
		goto Q
	}
	goto g
q:
	k = 0
	goto h
k:
	bp = m.G1
	Fn4709(m, bp+48389, 1094, bp+1425)
	a = m.M
	goto q
H:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto W
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aw, bS)
	a = m.M
	if bT == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ax = Fn4712(m, W)
	a = m.M
	if ax == 0 {
		goto k
	}
	f = ax
	goto o
I:
	bX = m.Env.PyObject_GetAttr(m, f, ay)
	a = m.M
	g = bX
	goto J
X:
	bf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[100])))
	ac = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[114])))
	ch = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ac, ch)
	a = m.M
	if t == 0 {
		goto Y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		j = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bg + 1
	j = t
s:
	cl = m.Env.PyObject_SetItem(m, j, au, at)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if cl < 0 {
		goto Z
	}
	if 1073741823 < F {
		goto t
	}
	bj = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bk = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		k = bk
		goto h
	}
	ad = m.G5
	bm = bl + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bm
	af = bm
	G = ad
	ag = ad
	goto N
p:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	h = bc
	e = be
	goto a
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	ce = m.G6
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	s = Fn4697(m, cf, b+76, -2147483647, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	a8 = 1096
	if s == 0 {
		h = a8
		e = c
		goto a
	}
	ab = 0
	Fn4743(m, s, ab, ab, ab)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		h = a8
		e = c
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	bb = 1096
	if ba != 0 {
		h = bb
		e = c
		goto a
	}
	bc = bb
	bd = s
	be = c
	goto p
K:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G43
	if bY == bZ {
		goto ab
	}
	q = g
	o = 0
	aG = b + 84
	aH = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	aI = 0
	c = Fn4697(m, q, aG, aH, aI)
	a = m.M
	if o == aI {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if c == 0 {
		goto k
	}
	b0 = m.G5
	if c == b0 {
		goto X
	}
	b1 = m.G1
	aN = 1096
	y = m.Env.PyObject_Repr(m, at)
	a = m.M
	if y == 0 {
		h = aN
		e = c
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[106])))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b4 = m.G17
	if b3 == b4 {
		d = y
		goto ad
	}
	aO = Fn4887(m, y, b2)
	a = m.M
	if aO == 0 {
		h = aN
		e = c
		goto a
	}
	d = aO
ad:
	b5 = m.G1
	aP = 1097
	Z = 0
	z = m.Env.PyObject_Repr(m, c)
	a = m.M
	if z == Z {
		A = aP
		B = Z
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[106])))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b8 = m.G17
	if b7 == b8 {
		i = z
		goto ae
	}
	aQ = Fn4887(m, z, b6)
	a = m.M
	if aQ == 0 {
		A = aP
		B = Z
		goto z
	}
	i = aQ
ae:
	aa = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aT = 25
	aU = 31
	aV = 2
	aW = 7
	r = Fn4914(m, b+80, 5, cc+cd+62, aS<<(uint(aT)%32)>>(uint(aU)%32)+int32(uint32(aS)>>(uint(aV)%32))&aW|(aR<<(uint(aT)%32)>>(uint(aU)%32)+int32(uint32(aR)>>(uint(aV)%32))&aW))
	a = m.M
	if r != 0 {
		goto aa
	}
	A = 1096
	B = i
z:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if B == 0 {
		h = A
		e = c
		goto a
	}
	C = A
	D = B
	E = c
	goto L
ab:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC + 1
af:
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	q = X
	o = Y
	aG = b + 80
	aH = 2
	goto ac
c:
	bo = m.G1
	Fn4709(m, bo+48389, 1098, bo+1425)
	a = m.M
	cm = m.G5
	ae = cm
	goto M
Y:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto ah
	}
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, bh, cj)
	a = m.M
	if ck == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	bi = Fn4712(m, ac)
	a = m.M
	if bi == 0 {
		goto c
	}
	j = bi
	goto s
Z:
	if 1073741823 < F {
		goto c
	}
	bn = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
}
func Fn4981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, ae, by, x, af, L, ag, N, ah, O, bz, bA, P, ai, Q int32
	var aj, y, bB, bC, bD, R, bE, bF, ak, S, T, al, bG, am, an, U int32
	var k, l, bH, bI, bJ, bK, ao, ap, aq, ar, bL, V, bM, q, as, at int32
	var bN, bO, bP, au, d, bQ, av, bR, aw, bS, bT, e, ax, ay, bU, bV int32
	var W, X, az, aA, aB, aC, r, n, aD, aE, aF, j, aG, aH, aI, aJ int32
	var bW, aK, z, bX, bY, bZ, aL, c, b0, aM, Y, A, b1, b2, b3, aN int32
	var f, Z, b4, b5, b6, aO, b7, b8, aP, aQ, aR, aS, aT, s, B, C int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, b9, ca, t, a2, a3, D, aa, a4 int32
	var a5, a6, cb, ab, cc, u, a7, a8, cd, ce, cf, a9, ba, g, cg, E int32
	var bb, bc, bd, be, bf, bg, h, bh, F, ac, bi, bj, bk, bl, ad, o int32
	var p, bm, bn, i, G, bo, bp, H, bq, br, v, I, ch, ci, cj, J int32
	var bs, bt, K, bu, bv, bw, w int32
	var ck int64
	_, _ = bD, cj
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ae = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	ck = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto o
	}
	af = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 48501
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+98279, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bw = m.G1
	Fn4709(m, bw+48487, 1101, bw+1425)
	a = m.M
	w = 0
e:
	m.G0 = b + 112
	return w
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 48501
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 24710
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, I+98279, b+32)
	a = m.M
	goto c
H:
	v = k + 2
	goto b
I:
	v = k + 3
	goto b
f:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[100])))
	V = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[114])))
	bM = *(*int32)(unsafe.Add(a, uint32(V)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bL, V, bM)
	a = m.M
	if q == 0 {
		goto J
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		d = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	d = q
q:
	bQ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[115])))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aw == 0 {
		goto K
	}
	bS = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, av)
	a = m.M
	e = bS
L:
	if e != 0 {
		goto M
	}
	F = d
	ac = 0
	bi = 1102
N:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	bl = m.G1
	Fn4709(m, bl+48487, bi, bl+1425)
	a = m.M
	ad = 0
	if ac == ad {
		i = ad
		goto g
	}
	o = ad
	p = ac
i:
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		i = o
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		i = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = o
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		w = i
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		w = i
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		w = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = i
	goto e
s:
	ak = (2 - l2) & 3
	if ak == 0 {
		U = l2
		goto O
	}
	S = l2
	T = b + 64 + l2<<2
	al = ak
P:
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if bG == 0 {
		v = S
		goto b
	}
	am = S + 1
	an = al + -1
	if an != 0 {
		S = am
		T = T + 4
		al = an
		goto P
	}
	U = am
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = U
	l = b + 64 + U<<2
Q:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if bH == 0 {
		v = k
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bI != 0 {
		goto R
	}
	v = k + 1
	goto b
E:
	R = 0
	bE = m.G1
	bF = Fn4877(m, l3, af, b+80, R, b+64, l2, x, bE+48501, R)
	a = m.M
	if bF < R {
		goto c
	}
	goto s
o:
	if l2 != 2 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto f
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = 0
	bz = m.G1
	bA = Fn4877(m, l3, af, b+80, O, b+64, l2, x, bz+48501, O)
	a = m.M
	if bA < O {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	goto p
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bJ == 0 {
		goto H
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bK == 0 {
		goto I
	}
	ao = k + 4
	if ao != 2 {
		k = ao
		l = l + 16
		goto Q
	}
	goto f
k:
	o = 0
	p = j
	goto i
a:
	bh = m.G1
	Fn4709(m, bh+48487, h, bh+1425)
	a = m.M
	goto k
l:
	cg = m.Env.PyObject_DelItem(m, g, ar)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if cg < 0 {
		goto W
	}
	if 1073741823 < E {
		goto t
	}
	bb = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		o = bc
		p = j
		goto i
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	o = be
	p = j
	goto i
m:
	ba = m.G1
	Fn4709(m, ba+48487, 1102, ba+1425)
	a = m.M
	i = 0
	goto g
J:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto X
	}
	bN = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, at, bO)
	a = m.M
	if bP == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	au = Fn4712(m, V)
	a = m.M
	if au == 0 {
		goto m
	}
	d = au
	goto q
K:
	bT = m.Env.PyObject_GetAttr(m, d, av)
	a = m.M
	e = bT
	goto L
M:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G43
	if bU == bV {
		goto Y
	}
	r = e
	n = 0
	aD = b + 84
	aE = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aF = 0
	j = Fn4697(m, r, aD, aE, aF)
	a = m.M
	if n == aF {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if j == 0 {
		goto m
	}
	if j == aq {
		goto aa
	}
	bW = m.G1
	aK = 1104
	z = m.Env.PyObject_Repr(m, aq)
	a = m.M
	if z == 0 {
		h = aK
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[106])))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bZ = m.G17
	if bY == bZ {
		c = z
		goto ab
	}
	aL = Fn4887(m, z, bX)
	a = m.M
	if aL == 0 {
		h = aK
		goto a
	}
	c = aL
ab:
	b0 = m.G1
	aM = 1105
	Y = 0
	A = m.Env.PyObject_Repr(m, j)
	a = m.M
	if A == Y {
		B = Y
		C = aM
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[106])))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b3 = m.G17
	if b2 == b3 {
		f = A
		goto ac
	}
	aN = Fn4887(m, A, b1)
	a = m.M
	if aN == 0 {
		B = Y
		C = aM
		goto w
	}
	f = aN
ac:
	Z = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = 25
	aR = 31
	aS = 2
	aT = 7
	s = Fn4914(m, b+80, 5, b7+b8+47, aP<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(aP)>>(uint(aS)%32))&aT|(aO<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(aO)>>(uint(aS)%32))&aT))
	a = m.M
	if s != 0 {
		goto ad
	}
	B = f
	C = 1104
w:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if B != 0 {
		F = B
		ac = j
		bi = C
		goto N
	}
	aW = m.G1
	Fn4709(m, aW+48487, C, aW+1425)
	a = m.M
	goto k
Y:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
af:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	r = W
	n = X
	aD = b + 80
	aE = 2
	goto Z
aa:
	a6 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[100])))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[114])))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ab, cc)
	a = m.M
	if u == 0 {
		goto ag
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		g = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a7 + 1
	g = u
	goto l
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	b9 = m.G6
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	t = Fn4697(m, ca, b+76, -2147483647, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	D = 1104
	if t == 0 {
		h = D
		goto a
	}
	aa = 0
	Fn4743(m, t, aa, aa, aa)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		h = D
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		h = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = D
	goto a
ag:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto C
	}
	cd = m.G11
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, a8, ce)
	a = m.M
	if cf != 0 {
		goto ah
	}
	h = 1106
	goto a
C:
	a9 = Fn4712(m, ab)
	a = m.M
	if a9 != 0 {
		g = a9
		goto l
	}
	h = 1106
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
W:
	if 1073741823 < E {
		goto D
	}
	bf = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bg = m.G1
	Fn4709(m, bg+48487, 1106, bg+1425)
	a = m.M
	goto k
}
func Fn4988(m *base.Module, l0 int32) int32 {
	a := m.M
	var bg, d, bh, T, bi, bj, bk, U, V, s, z, W, X, Y, Z, aa int32
	var ab, A, bl, bm, bn, bo, B, ac, C, ad, bp, ae, D, bq, af, br int32
	var ag, ah, ai, aj, E, ak, al, F, t, G, H, am, bs, an, ao, u int32
	var bt, v, bu, ap, aq, ar, as, I, at, J, bv, bw, bx, au, by, av int32
	var r, aw, ax, ay, az, bz, bA, K, bB, bC, bD, aA, aB, aC, aD, aE int32
	var aF, aG, bE, bF, bG, bH, bI, L, bJ, bK, bL, bM, N, bN, bO, aH int32
	var bP, bQ, e, O, bR, aI, aJ, bS, bT, i, bU, bV, bW, w, l, aK int32
	var aL, bX, bY, bZ, aM, aN, n, b0, b1, o, aO, b2, b3, b4, aP, aQ int32
	var P, b5, b6, aR, b7, j, aS, b8, aT, p, b9, ca, cb, aU, aV, aW int32
	var aX, Q, cc, cd, ce, cf, x, cg, ch, ci, cj, k, ck, aY, aZ, cl int32
	var cm, cn, a0, a1, q, a2, a3, co, cp, cq, a4, a5, h, f, g, a6 int32
	var a7, a8, a9, ba, b, c, cr, bb, cs, ct, R, bc, y, cu, bd, be int32
	var cv, cw, cx, cy, cz, cA, bf, S int32
	_, _ = bp, ck
	bg = m.G0
	d = bg - 256
	m.G0 = d
	bh = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[122])))
	if T == 0 {
		goto n
	}
	if T != l0 {
		goto o
	}
	S = 0
e:
	m.G0 = d + 256
	return S
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
p:
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[122]))) = l0
	s = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[123]))) = s
	z = 0
	if s != 0 {
		goto q
	}
	b = z
	c = 1
a:
	cr = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[122])))
	if bb == 0 {
		goto r
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[123])))
	if b^1|base.B2i32(ct == 0) != 0 {
		y = bb
		goto s
	}
	R = m.G1
	Fn4996(m, R+24331, c, R+1645)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[122])))
	if bc == 0 {
		goto c
	}
	y = bc
s:
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[122]))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[122])))
	if cA != 0 {
		goto t
	}
	bf = -1
u:
	S = bf
	goto e
o:
	bi = m.G1
	bj = m.G6
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+95932)
	a = m.M
	S = -1
	goto e
q:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
v:
	X = m.G1
	Y = m.Env.PyImport_AddModuleRef(m, X+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[124]))) = Y
	if Y == 0 {
		b = z
		c = 1
		goto a
	}
	Z = m.G1
	aa = m.Env.PyImport_AddModuleRef(m, Z+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[125]))) = aa
	if aa == 0 {
		b = z
		c = 1
		goto a
	}
	ab = 0
	A = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
	bm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124])))
	bn = m.Env.PyObject_SetAttrString(m, bl, A+83040, bm)
	a = m.M
	if !(ab <= bn) {
		b = ab
		c = 1
		goto a
	}
	bo = m.G7
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	if B&-65536 == 51314688 {
		goto w
	}
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(B) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(B)>>(uint(ac)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C + 24336
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C + 50801
	ad = d + 48
	bp = m.Env.PyOS_snprintf(m, ad, int32(200), C+74492, d+ac)
	a = m.M
	ae = 1
	D = 0
	bq = m.Env.PyErr_WarnEx(m, D, ad, ae)
	a = m.M
	if bq < D {
		b = D
		c = ae
		goto a
	}
w:
	af = 0
	br = m.G1
	ag = m.Env.PyTuple_New(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[126]))) = ag
	if ag == 0 {
		b = af
		c = 1
		goto a
	}
	ah = 0
	ai = m.G1
	aj = m.Env.PyBytes_FromStringAndSize(m, ai+98896, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[127]))) = aj
	if aj == 0 {
		b = ah
		c = 1
		goto a
	}
	E = 0
	ak = m.G1
	al = m.Env.PyUnicode_FromStringAndSize(m, ak+98896, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[128]))) = al
	if al == E {
		b = E
		c = 1
		goto a
	}
	F = 0
	t = F
	G = F
	H = F
x:
	am = m.G1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(am+376480+t))))
	an = bs & 31
	ao = 0
	u = m.Env.PyUnicode_DecodeUTF8(m, am+376672+G, an, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	if u == ao {
		v = u
		goto f
	}
	if uint32(H) < 8 {
		v = u
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(d)+48))
	v = bt
f:
	if v != 0 {
		goto y
	}
	b = 0
	c = 1
	goto a
z:
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+376672+ap, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[129]))) = as
	I = 0
	at = 1
	if as == I {
		b = I
		c = at
		goto a
	}
	J = 100
A:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv+812740+J)))
	bx = m.Env.PyObject_Hash(m, bw)
	a = m.M
	if bx == -1 {
		b = I
		c = at
		goto a
	}
	au = J + 4
	if au != 292 {
		J = au
		goto A
	}
	by = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	av = 1
	r = m.Env.PyTuple_Pack(m, av, d)
	a = m.M
	if r == 0 {
		goto B
	}
	aw = m.G1
	ax = Fn4989(m, 0, aw+693472, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[130]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		K = ax
		goto C
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[130])))
	K = bA
C:
	if K != 0 {
		aA = K
		goto g
	}
B:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto E
	}
	b = 1
	c = av
	goto a
y:
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(bu+812740+t+100))) = v
	ap = G + an
	aq = H + 1
	if aq != 47 {
		t = t + 4
		G = ap
		H = aq
		goto x
	}
	goto z
g:
	aB = m.G1
	aC = 0
	aD = Fn4989(m, aA, aB+693560, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[131]))) = aD
	if aD == aC {
		goto F
	}
	aE = m.G1
	aF = 0
	aG = Fn4989(m, aF, aE+693580, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[132]))) = aG
	if aG != 0 {
		goto G
	}
F:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE != 0 {
		goto b
	}
G:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF != 0 {
		goto b
	}
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG != 0 {
		goto b
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[133])))
	if bI == 0 {
		goto H
	}
	L = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[122])))
	bK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[134])))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[135])))
	bM = m.Env.PyObject_SetAttr(m, bJ, bK, bL)
	a = m.M
	if bM < 0 {
		goto b
	}
H:
	N = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if N == 0 {
		goto b
	}
	bN = m.G1
	bO = m.Env.PyDict_GetItemString(m, N, bN+24336)
	a = m.M
	if bO != 0 {
		goto I
	}
	aH = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[122])))
	bQ = m.Env.PyDict_SetItemString(m, N, aH+24336, bP)
	a = m.M
	if bQ < 0 {
		goto b
	}
I:
	e = m.G1
	O = m.G9
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136]))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137]))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))) = e + 813024
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))) = e + 812992
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141]))) = e + 812972
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bR
	aI = 1
	aJ = m.Env.PyTuple_FromArray(m, d+48, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143]))) = aJ
	if aJ != 0 {
		goto J
	}
	b = 1
	c = aI
	goto a
E:
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[130])))
	aA = bD
	goto g
b:
	ba = 1
	b = ba
	c = ba
	goto a
J:
	bS = Fn4990(m)
	a = m.M
	if bS < 0 {
		goto b
	}
	bT = Fn4991(m)
	a = m.M
	if bT < 0 {
		goto b
	}
	i = 1
	bU = Fn4992(m)
	a = m.M
	if !(0 <= bU) {
		b = i
		c = 1
		goto a
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[144])))
	w = 0
	l = Fn4993(m, bW, w, w, w, w)
	a = m.M
	if l == 0 {
		b = i
		c = 3
		goto a
	}
	aK = 0
	aL = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[123])))
	bY = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[144])))
	bZ = m.Env.PyDict_SetItem(m, bX, bY, l)
	a = m.M
	if aK <= bZ {
		goto K
	}
	h = l
	f = 3
	g = aK
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if g == 0 {
		b = i
		c = f
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		b = i
		c = f
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		b = i
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = i
	c = f
	goto a
K:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = 0
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[145])))
	o = Fn4993(m, b1, n, n, n, n)
	a = m.M
	if o == 0 {
		b = i
		c = 4
		goto a
	}
	aO = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[123])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[145])))
	b4 = m.Env.PyDict_SetItem(m, b2, b3, o)
	a = m.M
	if !(0 <= b4) {
		h = o
		f = 4
		g = n
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	P = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[147])))
	aR = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[148])))
	j = Fn4993(m, b6, d+48, aR, b7, aR)
	a = m.M
	if j == 0 {
		b = 1
		c = 6
		goto a
	}
	aS = 6
	b8 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[146])))
	p = Fn4994(m, j, aT)
	a = m.M
	if p == 0 {
		h = j
		f = aS
		g = n
		goto d
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[123])))
	cb = m.Env.PyDict_SetItem(m, ca, aT, p)
	a = m.M
	if !(0 <= cb) {
		h = j
		f = aS
		g = p
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	Q = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[123])))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[149])))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
	cf = m.Env.PyDict_SetItem(m, cc, cd, ce)
	a = m.M
	if !(0 <= cf) {
		b = 1
		c = 9
		goto a
	}
	x = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[150])))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[123])))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[151])))
	k = Fn4995(m, cg, ch, ci, cj)
	a = m.M
	if k == 0 {
		b = 1
		c = 12
		goto a
	}
	ck = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	aY = 0
	aZ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[123])))
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[142])))
	cn = m.Env.PyDict_SetItem(m, cl, cm, k)
	a = m.M
	if !(aY <= cn) {
		h = k
		f = 12
		g = aY
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		goto b
	}
	a2 = 0
	a3 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[123])))
	cp = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[152])))
	cq = m.Env.PyDict_SetItem(m, co, cp, q)
	a = m.M
	if !(a2 <= cq) {
		h = q
		f = 1
		g = a2
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
r:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv != 0 {
		goto c
	}
	cw = m.G1
	cx = m.G3
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.Env.PyErr_SetString(m, cy, cw+24331)
	a = m.M
	goto c
t:
	bf = 0
	goto u
}
func Fn5626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, f, br, v, Q, R, ae, S, af, T, ag, U, bs, bt, ah int32
	var bu, ai, bv, aj, w, ak, bw, al, bx, am, x, an, by, y, ao, z int32
	var ap, bz, aq, bA, ar, A, as, bB, at, bC, au, B, av, bD, aw, bE int32
	var ax, C, ay, bF, az, bG, aA, D, aB, bH, aC, bI, aD, E, bJ, V int32
	var bK, F, aE, W, X, aF, Y, aG, bL, aH, bM, aI, aJ, bN, aK, bO int32
	var bP, bQ, G, aL, bR, g, bS, aM, bT, aN, bU, bV, bW, H, bX, aO int32
	var bY, Z, I, q, bZ, aP, aQ, b0, b1, b2, h, i, j, k, l, n int32
	var o, p, aR, J, aa, ab, aS, b3, aT, aU, d, b4, b5, aV, aW, aX int32
	var aY, c, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, b6, r, b7, b8 int32
	var b9, ca, cb, K, a9, ba, s, bb, bc, bd, be, bf, bg, t, ac, L int32
	var bh, bi, bj, bk, N, cc, cd, ce, O, ad, P, bl, bm, bn, bo, bp int32
	var u, cf, cg, ch, ci, cj, e int64
	_, _, _, _ = bZ, b2, b4, ce
	bq = m.G0
	b = bq - 160
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	f = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	cf = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	if l3 == 0 {
		goto g
	}
	v = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < v {
		O = v
		goto c
	}
	if Q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 31388
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	bZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto s
	}
	aP = q + 5792
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if l2 < 2 {
		goto u
	}
	aQ = 3
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, q+98279, b)
	a = m.M
	O = 0
c:
	ad = O
w:
	P = *(*int32)(unsafe.Add(a, uint32(b+112+ad)))
	if P == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
d:
	bn = ad + 4
	if bn != 40 {
		ad = bn
		goto w
	}
	bo = m.G1
	Fn5456(m, bo+31345, 273, bo+939)
	a = m.M
	bp = 0
x:
	m.G0 = b + 160
	return bp
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 31388
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 24710
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, N+98279, b+32)
	a = m.M
	O = v
	goto c
a:
	aR = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[160])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[161])))
	if aS < 1 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if b3 != 64 {
		goto l
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[161]))) = aU
	d = *(*int32)(unsafe.Add(a, uint32(aT+815524+aU<<2)+2596))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	b4 = m.Env.PyObject_Init(m, d, J)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aZ {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a0 + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a2 + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a3 + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a6 + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a7 + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a8 + 1
I:
	b6 = m.G2
	r = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	K = Fn5608(m, b7, b6+3146, b8, c, b9, ca, cb)
	a = m.M
	if K == 0 {
		s = c
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		t = K
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba == 0 {
		bf = K
		bg = c
		goto m
	}
	t = K
b:
	ac = 0
J:
	L = *(*int32)(unsafe.Add(a, uint32(b+112+ac)))
	if L == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	bj = ac + 4
	if bj != 40 {
		ac = bj
		goto J
	}
	bp = t
	goto x
g:
	switch l2 + -2 {
	case 0:
		W = 0
		goto n
	case 1:
		goto K
	default:
		goto r
	}
h:
	U = 0
	bs = m.G1
	bt = Fn5575(m, l3, l1+l2<<2, b+64, U, b+112, l2, Q, bs+31388, U)
	a = m.M
	if bt < U {
		O = v
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah != 0 {
		w = ah
		goto L
	}
	bu = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ai {
		goto M
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ai + 1
M:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	w = aj
L:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ak != 0 {
		x = ak
		goto N
	}
	bw = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < al {
		goto O
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = al + 1
O:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	x = am
N:
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if an != 0 {
		z = an
		goto P
	}
	by = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[159])))
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ao + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	z = y
P:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap != 0 {
		A = ap
		goto R
	}
	bz = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aq {
		goto S
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aq + 1
S:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	A = ar
R:
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if as != 0 {
		B = as
		goto T
	}
	bB = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < at {
		goto U
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = at + 1
U:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	B = au
T:
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if av != 0 {
		C = av
		goto V
	}
	bD = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aw {
		goto W
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aw + 1
W:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	C = ax
V:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ay != 0 {
		D = ay
		goto X
	}
	bF = m.G31
	az = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < az {
		goto Y
	}
	bG = m.G31
	*(*int32)(unsafe.Add(a, uint32(bG))) = az + 1
Y:
	aA = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
	D = aA
X:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB != 0 {
		E = aB
		goto Z
	}
	bH = m.G31
	aC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aC {
		goto aa
	}
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(bI))) = aC + 1
aa:
	aD = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	E = aD
Z:
	if 1 < uint32(l2) {
		h = C
		i = w
		j = z
		k = E
		l = x
		n = A
		o = B
		p = D
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bJ == 0 {
		bk = l2
		goto k
	}
	V = l2 + 1
	if V == 2 {
		h = C
		i = w
		j = z
		k = E
		l = x
		n = A
		o = B
		p = D
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+112+V<<2)))
	if bK == 0 {
		bk = V
		goto k
	}
	h = C
	i = w
	j = z
	k = E
	l = x
	n = A
	o = B
	p = D
	goto a
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	goto h
j:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	goto i
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	goto j
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	if W != 0 {
		aJ = W
		goto ag
	}
	bL = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aH {
		goto ah
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aH + 1
ah:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = aI
ag:
	bN = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aK {
		goto ai
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aK + 1
ai:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bP
	bQ = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[159])))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	bR = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bR)))
	if g < 1073741824 {
		goto ak
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
al:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
o:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bV
	bW = m.G31
	H = *(*int32)(unsafe.Add(a, uint32(bW)))
	if H < 1073741824 {
		goto am
	}
	bX = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bX
p:
	Z = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	I = m.G5
	h = I
	i = aJ
	j = G
	k = Z
	l = I
	n = I
	o = I
	p = Z
	goto a
K:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	W = F
	goto n
ao:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	if 1073741821 < g {
		goto o
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = g + 3
	goto o
ak:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	if g != 1073741823 {
		goto ao
	}
	goto al
am:
	aO = m.G31
	*(*int32)(unsafe.Add(a, uint32(aO))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	if H == 1073741823 {
		goto p
	}
	bY = m.G31
	*(*int32)(unsafe.Add(a, uint32(bY))) = H + 2
	goto p
s:
	aP = q + 6863
	goto t
u:
	aQ = 2
	goto v
m:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	t = bf
	goto b
e:
	bb = m.G1
	Fn5456(m, bb+31345, 273, bb+939)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		t = 0
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	be = 0
	if bd != 0 {
		t = be
		goto b
	}
	bf = be
	bg = s
	goto m
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+152))
	aV = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, J, 0)
	a = m.M
	if aV != 0 {
		c = aV
		goto y
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		s = aW
		goto e
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	s = aY
	goto e
}
func Fn5982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bp, b, N, O, P, af, Q, ag, R, ah, S, ai, T, bq, br int32
	var aj, bs, ak, bt, al, k, am, bu, s, an, l, bv, U, bw, V, bx int32
	var t, ao, W, X, ap, Y, aq, Z, ar, by, as, bz, at, au, bA, u int32
	var av, n, bB, aw, ax, bC, bD, bE, c, d, bF, bG, bH, ay, bI, bJ int32
	var bK, bL, az, aA, aB, bM, aa, bN, o, aC, aD, bO, bP, bQ, aE, g int32
	var h, v, aF, aG, aH, aI, bR, ab, bS, p, aJ, aK, bT, bU, bV, aL int32
	var i, w, x, aM, aN, aO, j, aP, aQ, y, ac, bW, bX, bY, aR, aS int32
	var bZ, b0, ad, aT, aU, aV, aW, aX, aY, aZ, e, f, a0, z, q, a1 int32
	var a2, A, a3, a4, B, a5, a6, C, a7, a8, D, a9, ba, E, bb, bc int32
	var ae, F, b1, b2, b3, G, bd, be, H, bf, bg, I, bh, bi, J, bj int32
	var bk, K, bl, bm, bn, r int32
	var bo, b4, b5, b6 int64
	_, _, _ = bB, bE, b3
	L = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	N = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	if l3 == L {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 66303
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	bB = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto I
	}
	aw = n + 5792
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 3 {
		goto K
	}
	ax = 4
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, n+98279, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bn = m.G1
	Fn5925(m, bn+66296, 77, bn+1863)
	a = m.M
	r = 0
d:
	m.G0 = b + 128
	return r
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 66303
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24710
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, F+98279, b+32)
	a = m.M
	goto e
b:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
M:
	bI = m.G31
	if d == bI {
		goto v
	}
	bJ = m.G30
	if d == bJ {
		goto v
	}
	bK = m.G5
	if d != bK {
		goto N
	}
v:
	bL = m.G31
	aA = base.B2i32(d == bL)
O:
	if aA == 0 {
		j = c
		goto k
	}
	aB = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[173])))
	aa = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[174])))
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bM, aa, bN)
	a = m.M
	if o == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		g = o
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aC + 1
	g = o
w:
	h = Fn5983(m, c, g, 1)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto Q
	}
	if 1073741823 < v {
		goto x
	}
	aF = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aI = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[173])))
	ab = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[175])))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bR, ab, bS)
	a = m.M
	if p == 0 {
		goto R
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		i = p
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
	i = p
z:
	w = Fn5983(m, h, i, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		goto S
	}
	if 1073741823 < x {
		goto A
	}
	aM = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		j = w
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		j = w
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = w
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aP = b + 64 | 4
	aQ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[171])))
	ac = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[172])))
	if ac != bW {
		goto T
	}
	aR = 24
U:
	aS = *(*int32)(unsafe.Add(a, uint32(y+aR)))
	if aS == 0 {
		goto B
	}
	bZ = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, aP, -2147483644, 0)
	a = m.M
	ad = bZ
V:
	if ad != 0 {
		z = j
		q = ad
		goto W
	}
	e = j
	f = 81
a:
	a0 = m.G1
	Fn5925(m, a0+66296, f, a0+1863)
	a = m.M
	z = e
	q = 0
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		r = q
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		r = q
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	r = q
	goto d
q:
	switch l2 + -3 {
	case 0:
		W = L
		goto D
	case 1:
		goto X
	default:
		goto H
	}
r:
	T = 0
	bq = m.G1
	br = Fn5967(m, l3, l1+l2<<2, b+64, T, b+96, l2, O, bq+66303, T)
	a = m.M
	if br < T {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		k = aj
		goto Y
	}
	bs = m.G31
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto Z
	}
	bt = m.G31
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
Z:
	al = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	k = al
Y:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		l = am
		goto aa
	}
	bu = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[170])))
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	l = s
aa:
	if 2 < uint32(l2) {
		c = l
		d = k
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bv != 0 {
		goto ac
	}
	ae = l2
	goto j
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	goto r
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto s
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	goto t
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto u
ac:
	U = l2 + 1
	if U == 3 {
		c = l
		d = k
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bw == 0 {
		ae = U
		goto j
	}
	V = l2 + 2
	if V == 3 {
		c = l
		d = k
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if bx == 0 {
		ae = V
		goto j
	}
	c = l
	d = k
	goto b
D:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	if W != 0 {
		au = W
		goto ak
	}
	by = m.G31
	as = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < as {
		goto al
	}
	bz = m.G31
	*(*int32)(unsafe.Add(a, uint32(bz))) = as + 1
al:
	at = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = at
ak:
	bA = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[170])))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	c = u
	d = au
	goto b
X:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	W = t
	goto D
I:
	aw = n + 6863
	goto J
K:
	ax = 3
	goto L
N:
	az = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= az {
		aA = az
		goto O
	}
	e = c
	f = 78
	goto a
p:
	e = h
	f = 80
	goto a
E:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	e = aX
	f = aZ
	goto a
S:
	if 1073741823 < x {
		goto p
	}
	aV = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	aW = 80
	if aV != 0 {
		e = h
		f = aW
		goto a
	}
	aX = h
	aY = i
	aZ = aW
	goto E
Q:
	if v <= 1073741823 {
		goto ao
	}
	e = c
	f = 79
	goto a
P:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto F
	}
	bO = m.G11
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aD, bP)
	a = m.M
	if bQ != 0 {
		goto ap
	}
	e = c
	f = 79
	goto a
F:
	aE = Fn5924(m, aa)
	a = m.M
	if aE != 0 {
		g = aE
		goto w
	}
	e = c
	f = 79
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
R:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto aq
	}
	bT = m.G11
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aK, bU)
	a = m.M
	if bV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aL = Fn5924(m, ab)
	a = m.M
	if aL == 0 {
		goto p
	}
	i = aL
	goto z
B:
	b0 = m.Env.PyObject_VectorcallDict(m, y, aP, int32(-2147483644), int32(0))
	a = m.M
	ad = b0
	goto V
T:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+85)))
	if bX&8 == 0 {
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	aR = bY
	goto U
ao:
	aT = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	aU = 79
	if aT == 0 {
		aX = c
		aY = g
		aZ = aU
		goto E
	}
	e = c
	f = aU
	goto a
}
func Fn6523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b9, b, aD, ca, ae, cb, w, aE, aF, cc, cd, ce, aG, h, cf, aH int32
	var cg, aI, ch, ci, i, af, aJ, aK, cj, ck, ag, ah, aL, aM, aN, aO int32
	var aP, v, x, aQ, ai, c, aR, aS, aT, aU, aV, cl, cm, aW, aX, P int32
	var aY, cn, aZ, aj, a0, a1, y, co, cp, cq, cr, ak, a2, a3, a4, cs int32
	var ct, cu, Q, a5, al, a6, a7, am, a8, z, A, a9, ba, e, bb, bc int32
	var cv, an, j, B, bd, cw, cx, be, bf, bg, bh, bi, d, f, cy, cz int32
	var cA, cB, k, cC, bj, cD, bk, cE, cF, r, bl, bm, bn, bo, bp, bq int32
	var R, C, cG, cH, br, bs, bt, cI, ao, cJ, D, bu, bv, cK, cL, cM int32
	var bw, bx, g, cN, cO, S, E, by, bz, bA, bB, cP, bC, ap, cQ, bD int32
	var F, s, bE, G, bF, bG, bH, bI, bJ, bK, bL, bM, bN, l, bO, aq int32
	var ar, as, at, au, T, bP, bQ, U, V, W, X, Y, bR, bS, bT, bU int32
	var bV, bW, av, cR, bX, bY, cS, cT, cU, aw, ax, bZ, H, ay, az, aA int32
	var aB, b0, b1, n, o, p, q, Z, aa, ab, ac, b2, b3, I, ad, J int32
	var b4, aC, K, L, N, b5, b6, t, u, b7, b8, O int32
	_, _, _ = cr, cu, cU
	b9 = m.G0
	b = b9 - 64
	m.G0 = b
	aD = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[176])))
	ae = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[177])))
	cb = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ae, cb)
	a = m.M
	if w == 0 {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		h = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
	h = w
m:
	cf = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[178])))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aI == 0 {
		goto K
	}
	ch = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, h, aH)
	a = m.M
	i = ch
L:
	if i != 0 {
		goto M
	}
	af = 0
	U = h
	V = af
	W = 89
	X = af
	Y = af
N:
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		n = V
		o = W
		p = X
		q = Y
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		n = V
		o = W
		p = X
		q = Y
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = V
	o = W
	p = X
	q = Y
b:
	if q == 0 {
		I = n
		ad = o
		J = p
		goto e
	}
	Z = n
	aa = o
	ab = p
	ac = q
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		I = Z
		ad = aa
		J = ab
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		I = Z
		ad = aa
		J = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	I = Z
	ad = aa
	J = ab
e:
	b4 = m.G1
	Fn6457(m, b4+43140, ad, b4+2252)
	a = m.M
	aC = 0
	if J == aC {
		t = I
		u = aC
		goto f
	}
	K = I
	L = J
	N = aC
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		t = K
		u = N
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		t = K
		u = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	t = K
	u = N
f:
	if t == 0 {
		O = u
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		O = u
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		O = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	O = u
c:
	m.G0 = b + 64
	return O
g:
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	n = ay
	o = az
	p = aA
	q = aB
	goto b
h:
	bZ = 0
	H = c
	ay = bZ
	az = aw
	aA = ax
	aB = bZ
	goto g
p:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bW = 89
	av = 0
	cR = Fn6521(m)
	a = m.M
	if cR == av {
		goto P
	}
	n = 0
	o = bW
	p = av
	q = j
	goto b
r:
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	if aq == 0 {
		n = ar
		o = as
		p = at
		q = au
		goto b
	}
	U = aq
	V = ar
	W = as
	X = at
	Y = au
	goto N
a:
	bO = m.G1
	Fn6457(m, bO+43140, l, bO+2252)
	a = m.M
	K = d
	L = f
	N = 0
	goto n
i:
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cO = m.G43
	if cN != cO {
		goto Q
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by + 1
R:
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bz + 1
S:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto t
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	cP = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[179])))
	if bC == 0 {
		goto T
	}
	F = E
	s = bC
	bE = b + 52
	G = S
	bF = 2
U:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bG + 1
V:
	bH = m.Env.PyObject_Vectorcall(m, G, bE, bF, s)
	a = m.M
	if F == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto u
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto v
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if bH != 0 {
		K = d
		L = f
		N = bH
		goto n
	}
	l = 91
	goto a
k:
	bx = m.G1
	Fn6457(m, bx+43140, 89, bx+2252)
	a = m.M
	O = 0
	goto c
J:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto W
	}
	cc = m.G11
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aF, cd)
	a = m.M
	if ce == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aG = Fn6459(m, ae)
	a = m.M
	if aG == 0 {
		goto k
	}
	h = aG
	goto m
K:
	ci = m.Env.PyObject_GetAttr(m, h, aH)
	a = m.M
	i = ci
	goto L
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ck = m.G43
	if cj == ck {
		goto X
	}
	aP = b + 56
	v = 0
	x = i
	aQ = -2147483648
Y:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	c = Fn6454(m, x, aP, aQ, ai)
	a = m.M
	if v == ai {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	if c == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G21
	if aV == cl {
		goto Z
	}
	cm = m.G20
	if aV != cm {
		goto aa
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aW != 2 {
		y = aW
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		aZ = aX
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = cn
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a0 <= 1073741823 {
		a7 = a0
		am = aj
		a8 = P
		goto z
	}
	z = aj
	A = P
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		d = z
		f = A
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba == 0 {
		bg = c
		bh = z
		bi = A
		goto B
	}
	d = z
	f = A
d:
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[180])))
	if cz == 0 {
		goto C
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[177])))
	k = Fn6447(m, cB)
	a = m.M
	if k != 0 {
		goto ac
	}
	l = 90
	goto a
X:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL + 1
ad:
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto D
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aP = b + 52
	v = ah
	x = ag
	aQ = 1
	goto Y
B:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	d = bh
	f = bi
	goto d
af:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cv)+112))
	j = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto ag
	}
	bT = 0
	goto p
F:
	aw = 89
	ax = 0
	goto h
aa:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto af
	}
	goto F
z:
	*(*int32)(unsafe.Add(a, uint32(am))) = a7 + 1
	z = am
	A = a8
	goto A
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5 + 1
ai:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= a6 {
		z = al
		A = Q
		goto A
	}
	a7 = a6
	am = al
	a8 = Q
	goto z
y:
	if y < 3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	co = m.G1
	cp = m.G25
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, co+98363, b)
	a = m.M
	goto F
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 == 2 {
		goto ah
	}
	y = a1
	goto y
aj:
	ak = 0
	a2 = 89
	if y < ak {
		aw = a2
		ax = ak
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	a3 = m.G1
	if y != 0 {
		goto ak
	}
	a4 = 24710
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3 + a4
	cs = m.G25
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, a3+49421, b+16)
	a = m.M
	aw = a2
	ax = ak
	goto h
ak:
	a4 = 98896
	goto al
ag:
	B = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if B == 0 {
		bT = 1
		goto p
	}
	bd = 0
	cw = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cx = Fn6520(m, cw)
	a = m.M
	if !(bd <= cx) {
		aq = e
		ar = 0
		as = 89
		at = bd
		au = j
		T = B
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(be <= 1073741823) {
		d = B
		f = j
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		d = B
		f = j
		goto d
	}
	bg = e
	bh = B
	bi = j
	goto B
C:
	bt = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[176])))
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[181])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ao, cJ)
	a = m.M
	if D == 0 {
		goto am
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		g = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bu + 1
	g = D
	goto i
ac:
	cC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[182])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bk == 0 {
		goto an
	}
	cE = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, k, bj)
	a = m.M
	r = cE
ao:
	if r != 0 {
		goto ap
	}
	H = k
	ay = d
	az = 90
	aA = f
	aB = 0
	goto g
an:
	cF = m.Env.PyObject_GetAttr(m, k, bj)
	a = m.M
	r = cF
	goto ao
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	bn = 0
	bo = Fn6524(m, d, r)
	a = m.M
	if !(bn <= bo) {
		aq = 0
		ar = d
		as = 90
		at = f
		au = bn
		T = r
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto H
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if bo != 0 {
		goto C
	}
	R = 90
	C = m.Env.PyObject_Repr(m, d)
	a = m.M
	if C == 0 {
		l = R
		goto a
	}
	cG = m.G23
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	Fn6525(m, cH, C)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		l = R
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		l = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	l = R
	goto a
am:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto I
	}
	cK = m.G11
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, bv, cL)
	a = m.M
	if cM != 0 {
		goto aq
	}
	l = 91
	goto a
I:
	bw = Fn6459(m, ao)
	a = m.M
	if bw != 0 {
		g = bw
		goto i
	}
	l = 91
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ar:
	Z = d
	aa = 91
	ab = f
	ac = g
	goto O
T:
	H = E
	ay = d
	az = 91
	aA = f
	aB = S
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	cQ = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[179])))
	if bD == ap {
		goto ar
	}
	F = ap
	s = bD
	bE = b + 56
	G = g
	bF = -2147483647
	goto U
P:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bT
	bX = m.G1
	if j != 0 {
		goto as
	}
	bY = 24710
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX + bY
	cS = m.G25
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, bX+49421, b+32)
	a = m.M
	n = 0
	o = bW
	p = av
	q = j
	goto b
as:
	bY = 98896
	goto at
}
func Fn7103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var br, b, B, X, bs, bt, bu, Y, Z, w, aa, C, N, h, ab, bv int32
	var bw, bx, ac, i, by, bz, f, ad, ae, af, bA, ag, ah, k, bB, ai int32
	var aj, ak, c, bC, al, am, l, an, ao, ap, D, bD, n, aq, bE, E int32
	var O, ar, as, at, au, x, s, av, aw, ax, y, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, z, bF, P, o, bG, aH, Q, aI, R, aJ, bH, F int32
	var p, q, bI, aK, bJ, bK, bL, e, S, bM, aL, bN, bO, aM, bP, bQ int32
	var bR, bS, aN, G, aO, aP, aQ, H, T, aR, aS, aT, aU, aV, aW, bT int32
	var aX, bU, aY, bV, bW, bX, aZ, bY, bZ, b0, b1, t, a0, a1, a2, a3 int32
	var b2, b3, a4, a5, b4, b5, u, a6, U, V, v, A, g, a7, a8, a9 int32
	var ba, b6, b7, b8, b9, ca, W, bb, bc, cb, I, J, bd, be, bf, d int32
	var K, bg, bh, L, bi, bj, bk, bl, bm, j, bn, bo, bp, bq, r int32
	_, _ = bx, bL
	br = m.G0
	b = br - 48
	m.G0 = b
	if l2 == 0 {
		goto n
	}
	B = 0
	X = m.Env.PyDict_Size(m, l2)
	a = m.M
	if X < B {
		r = B
		goto b
	}
	if X == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+87)))
	if bt&4 != 0 {
		goto E
	}
	bu = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if bu == 0 {
		r = B
		goto b
	}
E:
	Y = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if Y == 0 {
		r = B
		goto b
	}
	w = Y
F:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa + 1
G:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if h != 0 {
		goto H
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 55428
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, ab+63452, b)
	a = m.M
	d = C
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if K == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if L == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	if d == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bm = m.G1
	Fn6817(m, bm+33667, 115, bm+2180)
	a = m.M
	j = 0
c:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
o:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		r = j
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		r = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = j
b:
	m.G0 = b + 48
	return r
n:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z != 0 {
		w = Z
		goto F
	}
	r = 0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
I:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	f = m.Env.PyObject_VectorcallMethod(m, bz, b+24, int32(-2147483647), i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	if f == af {
		d = i
		goto a
	}
	bA = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[184])))
	k = m.Env.X_PyType_Lookup(m, ag, ah)
	a = m.M
	if k == 0 {
		goto J
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bB)+136))
	if ai != 0 {
		goto K
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		c = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	c = k
q:
	bC = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[185])))
	l = m.Env.X_PyType_Lookup(m, al, am)
	a = m.M
	if l == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+136))
	if ao != 0 {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = l
	aq = an
O:
	bE = m.G43
	if aq == bE {
		goto P
	}
	x = n
	s = 0
	av = b + 28
	aw = -2147483648
Q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	y = Fn6815(m, x, av, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if s == ax {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	if y == aC {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(z)+92))
	P = bF
R:
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	if o == 0 {
		goto S
	}
	bG = m.G5
	if o != bG {
		goto T
	}
S:
	aH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aH != 0 {
		P = aH
		goto R
	}
	Q = 0
	F = Q
	p = Q
	q = Q
U:
	bI = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if bI != 0 {
		goto V
	}
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK + 74698
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, aK+63452, b+16)
	a = m.M
	u = 0
d:
	Fn6772(m, u)
	a = m.M
	a6 = m.G1
	Fn6817(m, a6+33667, 116, a6+2180)
	a = m.M
	Fn7085(m, z, b+40, b+44, b+36)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	A = m.Env.PyTuple_FromArray(m, b+24, int32(3))
	a = m.M
	if A == 0 {
		J = v
		goto j
	}
	g = Fn6854(m, c, A, 0)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto u
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto v
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if g == 0 {
		J = v
		goto j
	}
	b6 = m.G31
	if g == b6 {
		goto w
	}
	b7 = m.G30
	if g == b7 {
		goto w
	}
	b8 = m.G5
	if g != b8 {
		goto W
	}
w:
	b9 = m.G31
	W = base.B2i32(g == b9)
X:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if W < 0 {
		J = v
		goto j
	}
	if W != 0 {
		goto Y
	}
	cb = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6845(m, cb, U, V, v)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	J = I
j:
	Fn7097(m, z, p, F, q)
	a = m.M
	d = J
	goto a
J:
	b4 = m.G4
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.Env.PyErr_SetObject(m, b5, ah)
	a = m.M
	d = i
	goto a
K:
	ak = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, k, f, ag)
	a = m.M
	if ak == 0 {
		d = i
		goto a
	}
	c = ak
	goto q
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		d = i
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = i
	goto a
L:
	b2 = m.G4
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	m.Env.PyErr_SetObject(m, b3, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto i
M:
	D = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l, f, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	if D == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	n = D
	aq = bD
	goto O
P:
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	O = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
Z:
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	x = E
	s = O
	av = b + 24
	aw = 1
	goto Q
T:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI + 1
ab:
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ + 1
ac:
	bH = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	F = o
	p = R
	q = bH
	goto U
V:
	e = m.Env.PyDict_Copy(m, w)
	a = m.M
	if e == 0 {
		u = 0
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bM)+64))
	if aL == 0 {
		goto ad
	}
	bN = m.G1
	bO = m.Env.Py_EnterRecursiveCall(m, bN+15237)
	a = m.M
	if bO != 0 {
		u = e
		goto d
	}
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, S, l1, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		G = aM
		goto z
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP != 0 {
		u = e
		goto d
	}
	bQ = m.G1
	bR = m.G12
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+46857)
	a = m.M
	u = e
	goto d
z:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+92))
	H = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = F
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	if H == T {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	bT = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[186])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(bU)+64))
	if aY != 0 {
		goto ae
	}
	bV = m.Env.PyObject_Call(m, c, aX, int32(0))
	a = m.M
	t = bV
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if t != 0 {
		goto af
	}
	d = 0
	goto a
ad:
	aN = m.Env.PyObject_Call(m, S, l1, e)
	a = m.M
	if aN == 0 {
		u = e
		goto d
	}
	G = aN
	goto z
ae:
	bW = m.G1
	bX = m.Env.Py_EnterRecursiveCall(m, bW+15237)
	a = m.M
	if bX != 0 {
		goto D
	}
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aZ != 0 {
		t = aZ
		goto B
	}
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY != 0 {
		goto D
	}
	bZ = m.G1
	b0 = m.G12
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+46857)
	a = m.M
D:
	t = 0
	goto B
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		j = G
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		j = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = G
	goto c
Y:
	Fn6772(m, U)
	a = m.M
	Fn6772(m, V)
	a = m.M
	Fn6772(m, v)
	a = m.M
	Fn7097(m, z, p, F, q)
	a = m.M
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		j = bd
		goto c
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	j = bf
	goto c
W:
	ca = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	W = ca
	goto X
}
func Fn7288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bP, b, au, av, aa, ab, aw, ac, ax, ad, ay, ae, bQ, bR, az int32
	var E, aA, F, bS, af, bT, G, aB, ag, ah, aC, ai, aD, H, aE, w int32
	var bU, aF, aG, bV, bW, bX, d, aH, u, aI, c, aJ, aK, bY, bZ, v int32
	var aL, b0, aM, aN, b1, aO, b2, aP, b3, b4, k, aQ, aR, b5, b6, aS int32
	var aT, I, b7, aU, aV, e, aj, g, f, b8, b9, aW, ca, ak, aX, al int32
	var aY, am, aZ, an, a0, a1, cb, cc, cd, a2, a3, a4, a5, J, l, a6 int32
	var a7, a8, ce, cf, x, y, a9, ba, ao, ap, bb, bc, K, i, n, L int32
	var bd, h, be, bf, bg, bh, bi, bj, N, bk, cg, ch, bl, bm, aq, ar int32
	var as, bn, bo, bp, bq, O, z, A, B, C, br, bs, bt, bu, o, p int32
	var q, bv, ci, at, P, Q, R, bw, r, s, t, bx, by, bz, bA, j int32
	var S, bB, bC, T, bD, bE, U, bF, bG, bH, V, cj, ck, cl, W, bI int32
	var bJ, X, bK, bL, Y, bM, bN, bO, D int32
	var cm, cn int64
	_, _, _ = bU, bX, cl
	Z = 0
	bP = m.G0
	b = bP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	au = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == Z {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 6642
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	bU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	aF = w + 5792
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 2 {
		goto J
	}
	aG = 3
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, w+98279, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	bO = m.G1
	Fn7225(m, bO+6637, 171, bO+772)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 6642
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 24710
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, V+98279, b+32)
	a = m.M
	goto g
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aI = 0
	c = m.Env.PyList_New(m, aI)
	a = m.M
	if c != 0 {
		goto L
	}
	aJ = m.G1
	Fn7225(m, aJ+6637, 172, aJ+772)
	a = m.M
	j = 0
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		D = j
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bF {
		D = j
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bG
	if bG != 0 {
		D = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	D = j
	goto d
r:
	switch l2 + -2 {
	case 0:
		ag = Z
		goto w
	case 1:
		goto M
	default:
		goto G
	}
s:
	ae = 0
	bQ = m.G1
	bR = Fn7273(m, l3, l1+l2<<2, b+64, ae, b+80, l2, aa, bQ+6642, ae)
	a = m.M
	if bR < ae {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if az != 0 {
		F = az
		goto N
	}
	E = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	F = E
N:
	if 1 < uint32(l2) {
		d = F
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bS == 0 {
		bH = l2
		goto v
	}
	af = l2 + 1
	if af == 2 {
		d = F
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+80+af<<2)))
	if bT == 0 {
		bH = af
		goto v
	}
	d = F
	goto b
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	goto s
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	goto t
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	goto u
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	if ag != 0 {
		d = ag
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aE {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aE + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	d = H
	goto b
M:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	ag = G
	goto w
H:
	aF = w + 6863
	goto I
J:
	aG = 2
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[189])))
	v = Fn7227(m, bZ, b+68, -2147483647, aK)
	a = m.M
	if v != 0 {
		goto W
	}
	o = 0
	p = aI
	q = 173
a:
	bv = m.G1
	Fn7225(m, bv+6637, q, bv+772)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	at = ci
	P = 0
	Q = o
	R = p
X:
	if 1073741823 < at {
		r = P
		s = Q
		t = R
		goto l
	}
	bw = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		r = P
		s = Q
		t = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = P
	s = Q
	t = R
l:
	if t == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if s == 0 {
		j = r
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bz {
		j = r
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bA
	if bA != 0 {
		j = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = r
	goto e
W:
	aL = 0
	b0 = m.Env.PyObject_SetItem(m, aH, v, c)
	a = m.M
	if aL <= b0 {
		goto Y
	}
	bn = v
	bo = aL
	bp = 173
Z:
	bq = 0
	O = bn
	z = bq
	A = bq
	B = bo
	C = bp
aa:
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	if z == 0 {
		o = A
		p = B
		q = C
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		o = A
		p = B
		q = C
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		o = A
		p = B
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = A
	p = B
	q = C
	goto a
Y:
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	b1 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[190])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aP == 0 {
		goto ab
	}
	b3 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	k = b3
ac:
	aQ = 0
	if k != 0 {
		goto ad
	}
	o = aQ
	p = 0
	q = 174
	goto a
ab:
	b4 = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	k = b4
	goto ac
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b5 = m.G20
	if aR == b5 {
		goto ae
	}
	b6 = m.G21
	if aR != b6 {
		goto af
	}
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		aT = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS + 1
	aT = 0
ag:
	aV = 0
	e = u
	aj = aT
ah:
	g = aV
	f = 0
n:
	if aj != 0 {
		goto ai
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b9 = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b8 != b9 {
		goto aj
	}
	if aW <= g {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(ca+g<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aX < 1073741824 {
		am = ak
		aZ = aX
		goto z
	}
	an = ak
A:
	J = g + 1
	l = an
ak:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 + 1
al:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = m.G43
	if ce == cf {
		goto am
	}
	K = -2147483646
	i = 0
	n = d
	L = b + 68
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bd = 0
	h = Fn7227(m, n, L, K, bd)
	a = m.M
	if i == bd {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	bi = 176
	if h != 0 {
		goto an
	}
	aq = 0
	ar = l
	as = bi
C:
	O = e
	z = aq
	A = ar
	B = k
	C = as
	goto aa
ao:
	bn = I
	bo = k
	bp = 175
	goto Z
af:
	I = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if I == 0 {
		o = aQ
		p = k
		q = 175
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	if aU == 0 {
		goto ao
	}
	aV = -1
	e = I
	aj = aU
	goto ah
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 <= 1073741823 {
		goto ap
	}
	r = c
	s = f
	t = k
	goto l
ai:
	a0 = m.T0[aj].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if a0 != 0 {
		J = g
		l = a0
		goto ak
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto f
	}
	cb = m.G22
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = Fn7289(m, a1, cc)
	a = m.M
	if cd != 0 {
		goto aq
	}
	aq = 0
	ar = f
	as = 175
	goto C
z:
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ + 1
	an = am
	goto A
aj:
	if aW <= g {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+16+g<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aY {
		an = al
		goto A
	}
	am = al
	aZ = aY
	goto z
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ap:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	at = a5
	P = c
	Q = f
	R = k
	goto X
am:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a9 + 1
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ba + 1
as:
	ao = 3
	ap = b + 64
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		K = ao
		i = y
		n = x
		L = ap
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		K = ao
		i = y
		n = x
		L = ap
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = ao
	i = y
	n = x
	L = ap
	goto p
an:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj <= N {
		goto E
	}
	if N <= bj>>1 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cg+N<<2))) = h
au:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		g = J
		f = l
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		g = J
		f = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = J
	f = l
	goto n
E:
	ch = m.Env.PyList_Append(m, c, h)
	a = m.M
	if ch != -1 {
		goto au
	}
	aq = h
	ar = l
	as = bi
	goto C
}
func Fn8599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, bx, b, c, by, U, V, ad, bz, bA, k, G, bB, bC, bD, H int32
	var ae, l, af, ag, ah, bE, ai, aj, q, r, bF, W, ak, bG, d, X int32
	var al, bH, e, am, an, ao, ap, h, bI, aq, bJ, Y, bK, z, ar, as int32
	var bL, bM, bN, at, s, au, I, Z, bO, bP, bQ, av, aw, bR, bS, f int32
	var ax, ay, az, aA, bT, bU, J, aB, aa, aC, aD, aE, aF, aG, bV, aH int32
	var aI, bW, bX, bY, aJ, bZ, i, aK, b0, aL, b1, aM, b2, b3, g, aN int32
	var b4, aO, b5, aP, b6, b7, t, aQ, aR, b8, b9, j, aS, aT, aU, aV int32
	var aW, ab, aX, ca, cb, aY, cc, cd, ce, cf, ac, cg, ch, A, aZ, a0 int32
	var K, B, a1, a2, a3, a4, a5, a6, a7, a8, L, N, a9, ba, u, v int32
	var w, x, y, n, O, P, o, p, Q, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, C, D, R, bk, bl, bm, bn, S, bo, bp, bq, br, bs, bt int32
	var T, ci, cj, ck, bu, bv, bw, E int32
	var cl int64
	_, _, _ = bD, cf, ck
	F = 0
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == F {
		E = F
		goto c
	}
	by = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	if l3 == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T + 98896
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, T+98279, b+16)
	a = m.M
a:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bw = m.G1
	Fn8517(m, bw+81403, 50, bw+2022)
	a = m.M
	E = F
c:
	m.G0 = b + 96
	return E
H:
	if k == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
e:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	ag = m.Env.PyDict_Size(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
I:
	bE = m.Env.PyDict_Size(m, c)
	a = m.M
	if ag != bE {
		aH = af
		aI = 0
		goto J
	}
	ai = b + 76
	aj = 0
	q = aj
	r = aj
K:
	bF = m.Env.PyDict_Next(m, c, b+88, b+72, b+92)
	a = m.M
	if bF == 0 {
		goto L
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		d = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = bG
M:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		e = X
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = bH
N:
	if r == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	if q == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	h = 0
	bI = m.Env.PyObject_HasAttrWithError(m, l, d)
	a = m.M
	switch bI + 1 {
	case 0:
		n = h
		O = e
		P = d
		o = h
		p = h
		Q = 57
		goto h
	case 1:
		goto O
	default:
	}
	aq = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[192])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[193])))
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, Y, bK)
	a = m.M
	if z == 0 {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		s = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
	s = z
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	au = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[194])))
	Z = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[195])))
	if Z != bO {
		goto Q
	}
	av = 24
R:
	aw = *(*int32)(unsafe.Add(a, uint32(I+av)))
	if aw == 0 {
		goto t
	}
	bR = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, ai, -2147483646, 0)
	a = m.M
	f = bR
S:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	az = 58
	if f == 0 {
		L = h
		N = az
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	J = m.Env.PyObject_VectorcallMethod(m, bU, b+72, int32(-2147483645), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto i
	}
	aa = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		aD = aa
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC
U:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if J == 0 {
		L = h
		N = az
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	bV = m.Env.PyDict_Size(m, c)
	a = m.M
	if ag == bV {
		q = e
		r = d
		goto K
	}
	aH = e
	aI = d
J:
	bW = m.G1
	bX = m.G6
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+42035)
	a = m.M
	aJ = 0
	u = aJ
	v = aH
	w = aI
	x = aJ
	y = 56
b:
	n = u
	O = v
	P = w
	o = x
	p = 0
	Q = y
h:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto w
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if o == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bj = m.G1
	Fn8517(m, bj+81403, Q, bj+2022)
	a = m.M
	C = O
	D = P
	R = 0
V:
	if D == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if C == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		E = R
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		E = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = R
	goto c
p:
	if l2 != 1 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	l = H
	goto e
q:
	bz = m.G1
	bA = Fn8592(m, l3, l1+l2<<2, b+72, c, b+68, l2, U, bz+81865, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bA < 0 {
		goto H
	}
	if l2 != 0 {
		l = k
		goto e
	}
	if k != 0 {
		l = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 98896
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+98279, b+48)
	a = m.M
	goto a
F:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	goto q
x:
	u = 0
	v = e
	w = d
	x = h
	y = 58
	goto b
y:
	u = a9
	v = e
	w = d
	x = 0
	y = ba
	goto b
d:
	u = 0
	v = e
	w = d
	x = L
	y = N
	goto b
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		a8 = a5
		goto Y
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	a8 = a7
Y:
	C = q
	D = r
	R = a8
	goto V
O:
	bZ = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[197])))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + 1
Z:
	b0 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[198])))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aM == 0 {
		goto aa
	}
	b2 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l, aL)
	a = m.M
	g = b2
ab:
	aN = 62
	if g != 0 {
		goto ac
	}
	n = 0
	O = e
	P = d
	o = h
	p = i
	Q = aN
	goto h
P:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ad
	}
	bL = m.G11
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, as, bM)
	a = m.M
	if bN == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	at = Fn8519(m, Y)
	a = m.M
	if at == 0 {
		goto x
	}
	s = at
	goto s
t:
	bS = m.Env.PyObject_VectorcallDict(m, I, ai, int32(-2147483646), int32(0))
	a = m.M
	f = bS
	goto S
Q:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if bP&8 == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	av = bQ
	goto R
aa:
	b3 = m.Env.PyObject_GetAttr(m, l, aL)
	a = m.M
	g = b3
	goto ab
ac:
	b4 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[199])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aP == 0 {
		goto ae
	}
	b6 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	t = b6
af:
	if t == 0 {
		n = g
		O = e
		P = d
		o = h
		p = i
		Q = aN
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	j = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483645), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aW = 61
	ab = 0
	if j == ab {
		a9 = ab
		ba = aW
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = m.G17
	if aX == ca {
		goto D
	}
	cb = m.G5
	if j == cb {
		goto D
	}
	aY = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, aY+24481, b)
	a = m.M
	u = ab
	v = e
	w = d
	x = j
	y = aW
	goto b
ae:
	b7 = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	t = b7
	goto af
D:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	A = Fn8511(m, ch, b+76, -2147483647, ac)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	K = 60
	if A == 0 {
		a9 = ac
		ba = K
		goto y
	}
	B = 0
	Fn8549(m, A, B, B)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		L = B
		N = K
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		L = B
		N = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = 0
	v = e
	w = d
	x = B
	y = K
	goto b
}
func Fn8833(m *base.Module) int32 {
	a := m.M
	var ab, b, z, c, q, ac, ad, ae, af, ag, A, r, ah, ai, aj, ak int32
	var al, B, s, am, an, ao, ap, aq, C, o, ar, as, at, au, av, aw int32
	var ax, D, k, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, E, p, aI int32
	var aJ, aK, aL, aM, aN, aO, F, l, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, G, g, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, H, n, bc, bd, be, bf, bg, bh, bi, bj, I, t, bk, bl, bm int32
	var bn, bo, J, u, bp, bq, br, bs, bt, K, v, bu, bv, bw, bx, by int32
	var L, i, bz, bA, bB, bC, bD, N, bE, bF, bG, bH, bI, O, j, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, P, d, bU, bV, bW, bX int32
	var bY, Q, R, bZ, b0, b1, b2, b3, b4, b5, b6, S, e, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, T, h, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, U, f, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, V, W, X, x, Y, y int32
	var Z, aa, w int32
	var cM, cN int64
	ab = m.G0
	b = ab - 144
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	q = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[204])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[205])))
	A = Fn8844(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[206]))) = A
	if A == 0 {
		goto a
	}
	r = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[203])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[208])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[209])))
	B = Fn8844(m, b+72, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[210]))) = B
	if B == 0 {
		goto a
	}
	s = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[203])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[214])))
	C = Fn8844(m, b+68, b+80, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[215]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220])))
	D = Fn8844(m, b+64, b+80, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[221]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[228])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[229])))
	E = Fn8844(m, b+60, b+80, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[230]))) = E
	if E == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[233])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234])))
	F = Fn8844(m, b+56, b+80, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[235]))) = F
	if F == 0 {
		goto a
	}
	l = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[238])))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[239])))
	G = Fn8844(m, b+52, b+80, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240]))) = G
	if G == 0 {
		goto a
	}
	g = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	H = Fn8844(m, b+48, b+80, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250]))) = H
	if H == 0 {
		goto a
	}
	n = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[203])))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[256])))
	I = Fn8844(m, b+44, b+80, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[257]))) = I
	if I == 0 {
		goto a
	}
	t = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[203])))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[259])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[260])))
	J = Fn8844(m, b+40, b+80, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[261]))) = J
	if J == 0 {
		goto a
	}
	u = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[203])))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[263])))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[264])))
	K = Fn8844(m, b+36, b+80, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[265]))) = K
	if K == 0 {
		goto a
	}
	v = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[203])))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[267])))
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[268])))
	L = Fn8844(m, b+32, b+80, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[269]))) = L
	if L == 0 {
		goto a
	}
	i = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bI
	O = Fn8844(m, b+28, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[284])))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[285])))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	P = Fn8844(m, b+24, b+80, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[287]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	cM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cM
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	S = Fn8844(m, b+20, b+80, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299]))) = S
	if S == 0 {
		goto a
	}
	e = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	cN = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = cN
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	T = Fn8844(m, b+16, b+80, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305]))) = T
	if T == 0 {
		goto a
	}
	h = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	U = Fn8844(m, b+12, b+80, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[310]))) = U
	if U == 0 {
		goto a
	}
	f = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	V = Fn8844(m, b+8, b+80, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		w = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	x = 0
	if X == x {
		aa = x
		goto c
	}
	w = x
b:
	m.G0 = b + 144
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		w = z
		goto b
	}
	y = -1
	Z = Y + y
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		w = y
		goto b
	}
	aa = y
	goto c
}
func Fn9419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cf, b, c, cg, ch, aH, ci, cj, ck, l, aI, cl, cm, cn, I, co int32
	var cp, aJ, aK, J, cq, aL, K, L, aM, aN, aO, cr, an, i, n, cs int32
	var aP, ct, ao, aQ, ap, aR, aq, aS, ar, u, aT, as, aU, aV, cu, cv int32
	var cw, v, aW, aX, aY, aZ, a0, d, f, a1, a2, a3, cx, cy, a4, a5 int32
	var N, a6, cz, a7, at, a8, a9, x, cA, cB, cC, cD, au, ba, bb, bc int32
	var cE, cF, cG, O, bd, av, be, bf, aw, bg, y, z, bh, bi, P, e int32
	var bj, bk, cH, ax, j, A, bl, cI, cJ, bm, bn, bo, bp, bq, B, C int32
	var Q, br, bs, R, bt, bu, bv, cK, ay, cL, D, bw, bx, cM, cN, cO int32
	var by, h, cP, bz, cQ, bA, cR, cS, g, az, bB, bC, bD, o, aA, bE int32
	var cT, bF, aB, bG, cU, bH, cV, cW, aC, aD, bI, bJ, bK, bL, bM, w int32
	var E, bN, bO, bP, bQ, bR, bS, bT, bU, S, bV, bW, F, G, H, bX int32
	var bY, bZ, b0, aE, cX, b1, b2, cY, cZ, c0, T, U, V, W, X, Y int32
	var Z, b3, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, b4, b5 int32
	var p, q, r, s, t, b6, b7, b8, b9, ca, cb, cc, cd, k, aF, c1 int32
	var ce, am, aG int32
	_, _, _, _ = cn, cD, cG, c0
	cf = m.G0
	b = cf - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cg {
	case 0:
		goto L
	case 1:
		goto M
	default:
		aG = 0
	}
r:
	m.G0 = b + 64
	return aG
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9265(m, l0)
	a = m.M
	aG = am
	goto r
a:
	aF = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c1 == aF {
		am = aF
		goto c
	}
	ce = m.G1
	Fn9408(m)
	a = m.M
	Fn9254(m, ce+29334, k, ce+1766)
	a = m.M
	am = aF
	goto c
d:
	if p == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	if s == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	if t == 0 {
		k = r
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		k = r
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		k = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = r
	goto a
s:
	b4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b4 {
		p = ag
		q = ah
		r = ai
		s = ak
		t = al
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b5
	if b5 != 0 {
		p = ag
		q = ah
		r = ai
		s = ak
		t = al
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	p = ag
	q = ah
	r = ai
	s = ak
	t = al
	goto d
l:
	if ad == 0 {
		p = aa
		q = ab
		r = ac
		s = ae
		t = af
		goto d
	}
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = af
	goto s
e:
	b3 = 0
	aa = d
	ab = b3
	ac = Y
	ad = f
	ae = b3
	af = Z
	goto l
f:
	aa = 0
	ab = T
	ac = U
	ad = V
	ae = W
	af = X
	goto l
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aE = 0
	cX = Fn9347(m)
	a = m.M
	if cX == aE {
		goto N
	}
	T = j
	U = P
	V = f
	W = 0
	X = aE
	goto f
b:
	bX = 0
	T = bX
	U = F
	V = G
	W = bX
	X = H
	goto f
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G21
	if a3 == cx {
		goto O
	}
	cy = m.G20
	if a3 != cy {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 != 2 {
		x = a4
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a6 {
		a7 = a5
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a6 + 1
	cz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = cz
Q:
	at = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 <= 1073741823 {
		bf = N
		aw = at
		bg = a8
		goto x
	}
	y = N
	z = at
y:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		B = y
		C = z
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi == 0 {
		bo = d
		bp = y
		bq = z
		goto z
	}
	B = y
	C = z
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	if Q == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if R == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	bv = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[315])))
	ay = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[316])))
	cL = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ay, cL)
	a = m.M
	if D == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		h = D
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bw + 1
	h = D
A:
	cP = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[317])))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bA == 0 {
		goto S
	}
	cR = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, h, bz)
	a = m.M
	g = cR
T:
	az = 569
	if g != 0 {
		goto U
	}
	bB = 0
	T = h
	U = az
	V = f
	W = bB
	X = bB
	goto f
h:
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		am = aY
		goto c
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	am = a0
	goto c
C:
	aU = m.T0[as].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aU != 0 {
		d = aU
		f = u
		a1 = aT
		a2 = as
		goto v
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		v = u
		goto h
	}
	cu = m.G22
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn9276(m, aV, cv)
	a = m.M
	if cw != 0 {
		goto V
	}
	F = 570
	G = u
	H = 0
	goto b
o:
	cs = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if an != cs {
		goto W
	}
	if aP <= n {
		v = i
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(ct+n<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aQ < 1073741824 {
		aq = ao
		aS = aQ
		goto D
	}
	ar = ao
E:
	d = ar
	f = i
	a1 = n + 1
	a2 = 0
	goto v
M:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	if l2 != 0 {
		goto X
	}
	F = 569
	G = L
	H = aM
	goto b
L:
	ch = m.G5
	if l2 == ch {
		goto Y
	}
	aH = 569
	if l2 == 0 {
		k = aH
		goto a
	}
	ci = m.G1
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.Env.PyErr_SetString(m, ck, ci+30419)
	a = m.M
	k = aH
	goto a
Y:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		aI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aI + 91938
		cl = m.G27
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		cn = m.Env.PyErr_Format(m, cm, aI+11032, b)
		a = m.M
		k = 570
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	co = m.G20
	if I == co {
		goto Z
	}
	cp = m.G21
	if I != cp {
		goto aa
	}
Z:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		an = I
		i = l
		n = aJ
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aK + 1
	an = I
	i = l
	n = aJ
	goto o
aa:
	J = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if J == 0 {
		k = 570
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cq)+112))
	if aL != 0 {
		u = J
		aT = -1
		as = aL
		goto C
	}
	K = 0
	ag = K
	ah = K
	ai = 570
	aj = J
	ak = K
	al = K
	goto s
X:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aO != 0 {
		u = L
		aT = aN
		as = aO
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, uint32(L)+4))
	an = cr
	i = L
	n = aN
	goto o
D:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
	ar = aq
	goto E
W:
	if aP <= n {
		v = i
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i+n<<2+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		ar = ap
		goto E
	}
	aq = ap
	aS = aR
	goto D
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	v = u
	goto h
z:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	B = bp
	C = bq
	goto g
P:
	P = 570
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ab
	}
	Y = P
	Z = 0
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bg + 1
	y = bf
	z = aw
	goto y
ac:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bd + 1
ad:
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= be {
		y = O
		z = av
		goto y
	}
	bf = O
	aw = av
	bg = be
	goto x
w:
	if x < 3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	cA = m.G1
	cB = m.G25
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+98363, b+16)
	a = m.M
	Y = 570
	Z = 0
	goto e
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9 == 2 {
		goto ac
	}
	x = a9
	goto w
ae:
	au = 0
	ba = 570
	if x < au {
		Y = ba
		Z = au
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	bb = m.G1
	if x == 1 {
		goto af
	}
	bc = 24710
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb + bc
	cE = m.G25
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, bb+49421, b+32)
	a = m.M
	Y = ba
	Z = au
	goto e
af:
	bc = 98896
	goto ag
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cH)+112))
	j = m.T0[ax].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j == 0 {
		bY = 0
		goto t
	}
	A = m.T0[ax].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if A == 0 {
		bY = 1
		goto t
	}
	bl = 0
	cI = m.T0[ax].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cJ = Fn9348(m, cI, 2)
	a = m.M
	if cJ < bl {
		aa = bl
		ab = j
		ac = P
		ad = f
		ae = A
		af = e
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		B = j
		C = A
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		B = j
		C = A
		goto g
	}
	bo = e
	bp = j
	bq = A
	goto z
G:
	F = 569
	G = f
	H = 0
	goto b
R:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto ah
	}
	cM = m.G11
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, bx, cN)
	a = m.M
	if cO == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	by = Fn9257(m, ay)
	a = m.M
	if by == 0 {
		goto G
	}
	h = by
	goto A
S:
	cS = m.Env.PyObject_GetAttr(m, h, bz)
	a = m.M
	g = cS
	goto T
U:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		F = az
		G = f
		H = g
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bE {
		bF = aA
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bE + 1
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = cT
ai:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bF
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bG {
		bH = aB
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bG + 1
	cU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = cU
aj:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bH
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = m.G43
	if cV == cW {
		goto ak
	}
	bM = b + 60
	w = 0
	E = g
	bN = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	bO = Fn9246(m, E, bM, bN)
	a = m.M
	if w == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto I
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bT {
		goto J
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bU
	if bU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if bO != 0 {
		goto am
	}
	F = az
	G = f
	H = 0
	goto b
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bI + 1
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	bM = b + 56
	w = aD
	E = aC
	bN = 2
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aG = bO
	goto r
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	b1 = m.G1
	if j != 0 {
		goto ap
	}
	b2 = 24710
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1 + b2
	cY = m.G25
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, b1+49421, b+48)
	a = m.M
	T = j
	U = P
	V = f
	W = 0
	X = aE
	goto f
ap:
	b2 = 98896
	goto aq
}
func Fn9612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, K, bA, q, L, N, ad, O, ae, P, af, Q, ag, R, bB int32
	var bC, ah, r, ai, S, aj, s, ak, T, al, bD, am, bE, an, U, bF int32
	var t, bG, bH, bI, u, ao, ap, h, v, aq, ar, w, as, at, au, x int32
	var av, V, W, X, Y, aw, y, ax, Z, z, ay, aa, bJ, az, bK, aA int32
	var f, l, n, d, aB, g, bL, aC, bM, aD, bN, i, bO, aE, aF, aG int32
	var bP, bQ, bR, A, aH, aI, B, aJ, aK, C, aL, aM, aN, bS, aO, D int32
	var aP, bT, aQ, bU, aR, bV, bW, aS, bX, aT, bY, aU, bZ, b0, aV, b1 int32
	var b2, b3, b4, aW, aX, aY, aZ, b5, a0, b6, a1, b7, b8, c, E, a2 int32
	var a3, b9, ab, ca, o, a4, a5, cb, cc, cd, a6, j, ce, cf, F, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, ac, bj, bk, bl, bm int32
	var bn, bo, e, bp, k, G, bq, br, H, bs, bt, I, bu, bv, J, bw int32
	var bx, p int32
	var by, cg, ch int64
	_, _, _ = bI, bO, bR
	bz = m.G0
	b = bz - 112
	m.G0 = b
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	K = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	cg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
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
		goto r
	case 4:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 81865
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	aE = i + 5792
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if l2 < 1 {
		goto J
	}
	aF = 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	if l2 < 1 {
		goto L
	}
	aG = i + 24710
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, i+98279, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aN = m.G1
	Fn9448(m, aN+78485, 578, aN+741)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		p = k
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		p = k
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		p = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	p = k
	goto c
a:
	bp = m.G1
	Fn9448(m, bp+78485, e, bp+741)
	a = m.M
	k = 0
	goto i
s:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO < 0 {
		goto N
	}
	if 1073741823 < D {
		goto t
	}
	aP = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bT = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[322])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if aR == 0 {
		goto O
	}
	bV = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, d, aQ, n)
	a = m.M
	aS = bV
P:
	if 0 <= aS {
		goto Q
	}
	e = 591
	goto a
R:
	bS = m.Env.PyObject_SetAttr(m, d, aC, g)
	a = m.M
	aO = bS
	goto s
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aB = 590
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		e = aB
		goto a
	}
	bL = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[321])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if aD == 0 {
		goto R
	}
	bN = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, d, aC, g)
	a = m.M
	aO = bN
	goto s
n:
	h = 0
	switch l2 + -1 {
	case 0:
		V = h
		W = h
		X = h
		goto u
	case 1:
		at = h
		au = h
		goto v
	case 2:
		ar = h
		goto w
	case 3:
		goto S
	default:
		goto G
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	R = 0
	bB = m.G1
	bC = Fn9537(m, l3, l1+l2<<2, b+64, R, b+96, l2, L, bB+81865, R)
	a = m.M
	if bC < R {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah != 0 {
		S = ah
		goto T
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	S = r
T:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		T = aj
		goto V
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	T = s
V:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		U = al
		goto X
	}
	bD = m.G31
	am = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < am {
		goto Y
	}
	bE = m.G31
	*(*int32)(unsafe.Add(a, uint32(bE))) = am + 1
Y:
	an = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	U = an
X:
	if l2 != 0 {
		f = U
		l = T
		n = S
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bF != 0 {
		f = U
		l = T
		n = S
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, t+98279, b+32)
	a = m.M
	goto e
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto p
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto q
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto r
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if X != 0 {
		Z = X
		goto ae
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	Z = y
ae:
	if W != 0 {
		aa = W
		goto ag
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	aa = z
ag:
	if V != 0 {
		f = V
		l = aa
		n = Z
		goto d
	}
	bJ = m.G31
	az = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < az {
		goto ai
	}
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(bK))) = az + 1
ai:
	aA = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	f = aA
	l = aa
	n = Z
	goto d
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	V = at
	W = au
	X = x
	goto u
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	at = ar
	au = w
	goto v
S:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	ar = v
	goto w
H:
	aE = i + 6863
	goto I
J:
	aF = 1
	goto K
L:
	aG = i + 98896
	goto M
x:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	e = bo
	goto a
y:
	if aZ == 0 {
		goto m
	}
	b5 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[321])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if a1 == 0 {
		goto am
	}
	b7 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, d, a0)
	a = m.M
	c = b7
an:
	E = 594
	if c == 0 {
		e = E
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
ao:
	a3 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[323])))
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[324])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, b9, ab, ca)
	a = m.M
	if o == 0 {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		j = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a4 + 1
	j = o
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if F == 0 {
		e = E
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		k = bf
		goto i
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	k = bh
	goto i
N:
	if 1073741823 < D {
		e = aB
		goto a
	}
	aX = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	aY = 590
	if aX == 0 {
		bn = g
		bo = aY
		goto x
	}
	e = aY
	goto a
O:
	bW = m.Env.PyObject_SetAttr(m, d, aQ, n)
	a = m.M
	aS = bW
	goto P
Q:
	bX = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[326])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if aU == 0 {
		goto aq
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, d, aT, l)
	a = m.M
	aV = bZ
ar:
	if 0 <= aV {
		goto as
	}
	e = 592
	goto a
aq:
	b0 = m.Env.PyObject_SetAttr(m, d, aT, l)
	a = m.M
	aV = b0
	goto ar
as:
	b1 = m.G31
	if f == b1 {
		goto D
	}
	b2 = m.G30
	if f == b2 {
		goto D
	}
	b3 = m.G5
	if f != b3 {
		goto at
	}
D:
	b4 = m.G31
	aZ = base.B2i32(f == b4)
	goto y
at:
	aW = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aW {
		aZ = aW
		goto y
	}
	e = 593
	goto a
E:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		e = E
		goto a
	}
	ac = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		bk = ac
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		e = E
		goto a
	}
	bk = bj
au:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	bm = 594
	if bl != 0 {
		e = bm
		goto a
	}
	bn = c
	bo = bm
	goto x
am:
	b8 = m.Env.PyObject_GetAttr(m, d, a0)
	a = m.M
	c = b8
	goto an
ap:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto av
	}
	cb = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, a5, cc)
	a = m.M
	if cd == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a6 = Fn9455(m, ab)
	a = m.M
	if a6 == 0 {
		goto E
	}
	j = a6
	goto z
}
