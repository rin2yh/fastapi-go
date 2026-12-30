//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p91"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 4897
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 122975
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, B+122397, b)
	a = m.M
b:
	aa = m.G1
	Fn388(m, aa+4886, 372, aa+2351)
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
	Fn388(m, bf+4886, d, bf+2351)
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
	bn = Fn524(m, l3, l1+l2<<2, b+56, I, b+52, l2, G, bm+4897, I)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 4897
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 122975
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, y+122397, b+32)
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
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, be, b, O, B, C, P, D, Q, E, R, F, bf, bg, bh, bi int32
	var S, bj, bk, bl, G, bm, H, T, U, I, V, J, W, bn, X, bo int32
	var bp, k, bq, Y, Z, br, bs, bt, e, aa, i, ab, bu, K, bv, l int32
	var ac, ad, bw, bx, by, ae, c, bz, bA, r, g, af, ag, ah, ai, bB int32
	var bC, aj, bD, L, bE, ak, h, n, o, al, am, an, f, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, bF, bG, d, ay, az, aA, aB, bH, bI int32
	var j, aC, aD, aE, bJ, bK, aF, aG, aH, aI, aJ, s, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, t, p, aY, aZ, u, a0 int32
	var a1, v, a2, a3, w, a4, a5, a6, x, bL, bM, bN, y, a7, a8, z int32
	var a9, ba, A, bb, bc, bd, q int32
	var bO, bP int64
	_, _, _ = bq, bt, bN
	N = 0
	be = m.G0
	b = be - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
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
		goto o
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 64479
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30144
	bq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	Y = k + 6181
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto K
	}
	Z = 3
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, k+122397, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	bd = m.G1
	Fn388(m, bd+64460, 3072, bd+2351)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 64479
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30144
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, x+122397, b+32)
	a = m.M
	goto e
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
M:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[11])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if l == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		c = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	c = l
q:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G43
	if bz != bA {
		goto O
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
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
	bB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bC = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[12])))
	if aj == 0 {
		goto R
	}
	h = aj
	n = r
	o = g
	al = b + 64
	am = 2
S:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
T:
	f = m.Env.PyObject_Vectorcall(m, n, al, am, h)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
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
	if f == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	d = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if d != 0 {
		goto V
	}
	aU = f
	aV = 3080
W:
	aW = m.G1
	Fn388(m, aW+64460, aV, aW+2351)
	a = m.M
	aX = aU
X:
	t = aX
	p = 0
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		q = p
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		q = p
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
l:
	switch l2 + -2 {
	case 0:
		U = 1
		goto x
	case 1:
		goto Z
	default:
		goto H
	}
m:
	F = 0
	bf = m.G1
	bg = Fn524(m, l3, l1+l2<<2, b+64, F, b+80, l2, B, bf+64479, F)
	a = m.M
	if bg < F {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bh != 0 {
		goto aa
	}
	bi = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < S {
		goto ab
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = S + 1
ab:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
aa:
	if 1 < uint32(l2) {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bl == 0 {
		a6 = l2
		goto p
	}
	G = l2 + 1
	if G == 2 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+80+G<<2)))
	if bm == 0 {
		a6 = G
		goto p
	}
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto n
G:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto o
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	if U == 0 {
		goto a
	}
	bn = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < X {
		goto ah
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = X + 1
ah:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	goto a
Z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < T {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = T + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	U = 0
	goto x
I:
	Y = k + 7131
	goto J
K:
	Z = 2
	goto L
y:
	aU = e
	aV = 3078
	goto W
N:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto aj
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ad, bx)
	a = m.M
	if by == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	ae = Fn410(m, K)
	a = m.M
	if ae == 0 {
		goto y
	}
	c = ae
	goto q
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if j == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	t = f
	p = aP
	goto Y
B:
	aO = m.G1
	Fn388(m, aO+64460, aN, aO+2351)
	a = m.M
	aP = 0
	goto z
d:
	aM = m.G1
	Fn388(m, aM+64460, 3078, aM+2351)
	a = m.M
	aX = e
	goto X
C:
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
R:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto D
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	s = r
	goto C
O:
	bD = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	bE = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[12])))
	if ak == L {
		s = c
		goto C
	}
	h = ak
	n = c
	o = L
	al = b + 68
	am = -2147483647
	goto S
V:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
ak:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	j = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if j == 0 {
		aN = 3081
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aF = m.Env.PyObject_VectorcallMethod(m, bK, b+64, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if aF != 0 {
		aP = aF
		goto z
	}
	aN = 3082
	goto B
}
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, W, bm, I, J, X, K, Y, L, bn, bo, Z, bp, aa, bq int32
	var ab, N, br, x, bs, bt, bu, y, ac, ad, z, ae, O, P, af, bv int32
	var ag, bw, ah, g, d, ai, bx, aj, by, Q, bz, l, ak, i, bA, al int32
	var am, an, bB, bC, bD, A, ao, ap, aq, ar, bE, bF, bG, bH, bI, as int32
	var e, bJ, bK, R, S, at, au, av, aw, j, n, ax, ay, az, B, aA int32
	var aB, aC, aD, bL, bM, aE, bN, aF, bO, f, aG, aH, bP, T, bQ, o int32
	var aI, aJ, bR, bS, bT, aK, c, bU, aL, bV, aM, bW, bX, h, bY, bZ int32
	var p, aN, aO, b0, b1, U, V, aP, aQ, aR, aS, k, q, aT, aU, b2 int32
	var aV, r, aW, aX, aY, aZ, a0, a1, b3, b4, a2, a3, a4, a5, a6, a7 int32
	var s, t, a8, a9, ba, bb, C, bc, bd, u, D, E, be, F, v, bf int32
	var bg, G, bh, bi, H, bj, bk, w int32
	var b5 int64
	_, _, _ = bu, bA, bD
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	b5 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	if l3 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto g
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
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 9143
	bA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	al = i + 6181
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 1 {
		goto L
	}
	am = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	if l2 < 1 {
		goto N
	}
	an = i + 30144
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, i+122397, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aq = m.G1
	Fn388(m, aq+9124, 3465, aq+2351)
	a = m.M
	w = 0
c:
	m.G0 = b + 80
	return w
r:
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		w = v
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		w = v
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		w = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = v
	goto c
d:
	be = m.G1
	Fn388(m, be+9124, E, be+2351)
	a = m.M
	F = D
	v = 0
	goto r
e:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
P:
	aH = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[1])))
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[17])))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bP, T, bQ)
	a = m.M
	if o == 0 {
		goto Q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		c = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI + 1
	c = o
t:
	bU = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[18])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aM == 0 {
		goto R
	}
	bW = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, aL)
	a = m.M
	h = bW
S:
	if h == 0 {
		a7 = c
		goto u
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[19])))
	p = m.Env.PyNumber_Multiply(m, bZ, h)
	a = m.M
	if p == 0 {
		s = h
		t = c
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G43
	if b0 == b1 {
		goto T
	}
	k = 0
	q = c
	aT = b + 64 | 4
	aU = -2147483645
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	b2 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	r = Fn399(m, q, aT, aU)
	a = m.M
	if k == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if r == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	a2 = m.Env.PyObject_VectorcallMethod(m, b4, b+64, int32(-2147483645), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	if a2 == 0 {
		goto V
	}
	F = f
	v = a2
	goto r
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = m.G43
	if bJ == bK {
		goto W
	}
	j = 0
	n = e
	ax = b + 68
	ay = -2147483648
X:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	B = Fn399(m, n, ax, ay)
	a = m.M
	if j == az {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	bL = m.G5
	if B != 0 {
		goto Y
	}
	D = bL
	E = 3471
	goto d
Z:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto C
	}
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.G5
	bH = m.Env.PyErr_GivenExceptionMatches(m, ar, bF)
	a = m.M
	if bH != 0 {
		goto aa
	}
	D = bG
	E = 3471
	goto d
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
ab:
	bx = m.G5
	if g != bx {
		f = g
		goto e
	}
	aj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[1])))
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[22])))
	bz = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, by, Q, bz)
	a = m.M
	if l == 0 {
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		e = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
	e = l
	goto l
o:
	switch l2 + -1 {
	case 0:
		O = 0
		goto D
	case 1:
		goto ac
	default:
		goto I
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
p:
	L = 0
	bn = m.G1
	bo = Fn524(m, l3, l1+l2<<2, b+64, L, b+56, l2, I, bn+9143, L)
	a = m.M
	if bo < L {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z != 0 {
		N = Z
		goto ad
	}
	bp = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aa {
		goto ae
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aa + 1
ae:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	N = ab
ad:
	if l2 != 0 {
		g = N
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if br != 0 {
		g = N
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 9143
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 122975
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+122397, b+32)
	a = m.M
	goto g
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	goto p
H:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto q
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	if O != 0 {
		g = O
		goto f
	}
	bv = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ag {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ag + 1
ai:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	g = ah
	goto f
ac:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ae {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ae + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	O = z
	goto D
J:
	al = i + 7131
	goto K
L:
	am = 1
	goto M
N:
	an = i + 122975
	goto O
C:
	bI = m.G5
	as = Fn410(m, Q)
	a = m.M
	if as != 0 {
		e = as
		goto l
	}
	D = bI
	E = 3471
	goto d
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
W:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ak:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
al:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto E
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	j = S
	n = R
	ax = b + 64
	ay = 1
	goto X
Y:
	bM = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aE {
		f = B
		goto e
	}
	bN = m.G5
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = aF
	if aF != 0 {
		f = B
		goto e
	}
	bO = m.G5
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	f = B
	goto e
a:
	D = f
	E = u
	goto d
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if t == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	C = 3472
	if s == 0 {
		u = C
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		u = C
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		u = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = C
	goto a
u:
	s = 0
	t = a7
	goto v
k:
	a7 = 0
	goto u
Q:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto am
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aJ, bS)
	a = m.M
	if bT == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aK = Fn410(m, T)
	a = m.M
	if aK == 0 {
		goto k
	}
	c = aK
	goto t
R:
	bX = m.Env.PyObject_GetAttr(m, f, aL)
	a = m.M
	h = bX
	goto S
T:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aP + 1
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aQ + 1
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto G
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	k = V
	q = U
	aT = b + 64
	aU = 4
	goto U
V:
	u = 3472
	goto a
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, J, bk, x, ab, K, ac, L, ad, N, ae, O, af, P, bl int32
	var bm, Q, ag, R, ah, S, ai, T, aj, y, bn, bo, bp, U, bq, br int32
	var ak, al, V, am, W, bs, an, ao, X, o, p, bt, bu, bv, bw, ap int32
	var aq, c, ar, bx, by, bz, as, bA, Y, bB, r, at, au, bC, bD, bE int32
	var av, e, bF, bG, q, f, aw, ax, ay, az, bH, bI, aA, bJ, Z, bK int32
	var aB, s, g, t, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, bL, h, aO, bM, bN, aP, aQ, aR, aS, aT, aa, aU, aV, i, j int32
	var k, aW, aX, l, n, aY, u, z, aZ, a0, A, a1, a2, B, a3, a4 int32
	var C, a5, a6, D, a7, a8, v, E, bO, bP, bQ, F, a9, ba, G, bb int32
	var bc, H, bd, be, I, bf, bg, bh, w int32
	var bi, bR, bS int64
	_, _ = bp, bQ
	bj = m.G0
	b = bj - 112
	m.G0 = b
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	J = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	bR = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto o
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 92932
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, y+122397, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bh = m.G1
	Fn388(m, bh+92890, 4546, bh+2351)
	a = m.M
	w = 0
f:
	m.G0 = b + 112
	return w
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 92932
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30144
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, E+122397, b+32)
	a = m.M
	goto d
F:
	v = p + 2
	goto b
G:
	v = p + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
H:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	by = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	as = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[11])))
	bB = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bA, Y, bB)
	a = m.M
	if r == 0 {
		goto I
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		e = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
	e = r
s:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G43
	if bF != bG {
		goto J
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
K:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
L:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bH = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bI = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[12])))
	if aA == 0 {
		goto M
	}
	s = q
	g = aA
	t = f
	aC = b + 64
	aD = 2
N:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
O:
	d = m.Env.PyObject_Vectorcall(m, s, aC, aD, g)
	a = m.M
	if t == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if d != 0 {
		goto P
	}
	l = 4566
	n = c
a:
	aY = m.G1
	Fn388(m, aY+92890, l, aY+2351)
	a = m.M
	u = 0
	z = n
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		w = u
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		w = u
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = u
	goto f
x:
	ak = 0
	al = (ak - l2) & 3
	if al == ak {
		X = l2
		goto R
	}
	V = b + 96 + l2<<2
	am = al
	W = l2
S:
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	if bs == 0 {
		v = W
		goto b
	}
	an = W + 1
	ao = am + -1
	if ao != 0 {
		V = V + 4
		am = ao
		W = an
		goto S
	}
	X = an
R:
	if uint32(l2+-1) < 3 {
		goto g
	}
	o = b + 96 + X<<2
	p = X
T:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if bt == 0 {
		v = p
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bu != 0 {
		goto U
	}
	v = p + 1
	goto b
C:
	U = 0
	bq = m.G1
	br = Fn524(m, l3, ab, b+64, U, b+96, l2, x, bq+92932, U)
	a = m.M
	if br < U {
		goto d
	}
	goto x
o:
	if l2 != 4 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	goto g
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	P = 0
	bl = m.G1
	bm = Fn524(m, l3, ab, b+64, P, b+96, l2, x, bl+92932, P)
	a = m.M
	if bm < P {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto x
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto p
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto q
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto r
U:
	bv = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bv == 0 {
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bw == 0 {
		goto G
	}
	ap = 4
	aq = p + ap
	if aq != ap {
		o = o + 16
		p = aq
		goto T
	}
	goto g
I:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto y
	}
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, au, bD)
	a = m.M
	if bE != 0 {
		goto ad
	}
	l = 4566
	n = c
	goto a
y:
	av = Fn410(m, Y)
	a = m.M
	if av != 0 {
		e = av
		goto s
	}
	l = 4566
	n = c
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
c:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		l = j
		n = k
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
ae:
	i = e
	j = 4566
	k = c
	goto c
af:
	i = d
	j = 4567
	k = d
	goto c
M:
	aa = 4566
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU <= 1073741823 {
		goto ag
	}
	i = q
	j = aa
	k = c
	goto c
J:
	bJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bK = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[12])))
	if aB == Z {
		goto ae
	}
	s = e
	g = aB
	t = Z
	aC = b + 68
	aD = -2147483647
	goto N
P:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bL = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[26])))
	if h == 0 {
		goto af
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + 1
ai:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[27])))
	aP = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483645), h)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if aP != 0 {
		u = aP
		z = d
		goto Q
	}
	l = 4567
	n = d
	goto a
ag:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		i = q
		j = aa
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = aa
	k = c
	goto c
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
	bj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bX = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 106093
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 30144
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, x+122397, b)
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
	Fn936(m, bh+106073, 130, bh+740)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 106093
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 30144
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, I+122397, b+32)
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
	y = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[31])))
	if aj < 1 {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bw != 12 {
		goto n
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[31]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+895588+al<<2)+1252))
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
	B = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[32])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[33])))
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
	bq = Fn1068(m, l3, Y, b+56, b+72, l2, w, bp+106093)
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
	bl = Fn1068(m, l3, Y, b+56, b+72, l2, w, bk+106093)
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
	Fn936(m, a5+106073, g, a5+740)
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
	Fn936(m, aY+33073, s, aY+740)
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
	E = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[34])))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[35])))
	if aE < 1 {
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bI != 32 {
		goto t
	}
	aF = m.G1
	aG = aE + -1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[35]))) = aG
	j = *(*int32)(unsafe.Add(a, uint32(aF+895588+aG<<2)+1288))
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
	bM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[41])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	cc = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 110344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30144
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+122397, b)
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
	Fn1139(m, a3+110321, 33, a3+2297)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 110344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30144
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, E+122397, b+32)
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
	bi = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[44])))
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[45])))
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
	Fn1139(m, aT+110321, C, aT+2297)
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
	bc = Fn1181(m, l3, ac, b+56, b+72, l2, v, bb+110344)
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
	a7 = Fn1181(m, l3, ac, b+56, b+72, l2, v, a6+110344)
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
	y = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[46])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[47])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[47])))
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
	Fn1219(m, bo+109863, b, bo+2805)
	a = m.M
	E = ab
	goto c
h:
	ca = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[48])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[49])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[49])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[50])))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[51])))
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
	m.Env.PyErr_SetString(m, bu, bs+34003)
	a = m.M
	b = ac
	goto a
ac:
	bv = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[48])))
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
	h = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[52])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[50])))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[53])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	b4 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 70616
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30144
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, w+122397, b)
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
	Fn1370(m, bj+70602, 1171, bj+2711)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 70616
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, H+122397, b+32)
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
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[56])))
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
	bs = Fn1495(m, l3, ah, b+64, Q, b+56, l2, v, br+70616, Q)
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
	bn = Fn1495(m, l3, ah, b+64, N, b+56, l2, v, bm+70616, N)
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
	Fn1370(m, a7+70602, 1180, a7+2711)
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
	Fn1370(m, a6+70602, e, a6+2711)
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
	bI = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[57])))
	X = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[58])))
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
	q = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[59])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[60])))
	bU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bV = m.G17
	if bU != bV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
af:
	ab = 1180
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[61])))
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
	bR = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 67579
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 122975
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+122397, b)
	a = m.M
a:
	bh = m.G1
	Fn3437(m, bh+67558, 62, bh+976)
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
	bv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64])))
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
	bl = Fn3632(m, l3, l1+l2<<2, b+56, b+52, l2, N, bk+67579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 67579
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 122975
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+122397, b+32)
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
	v = by + 976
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
	Fn3437(m, bQ+67558, u, v)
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
	F = bx + 976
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
	Fn3437(m, W+67558, E, F)
	a = m.M
	Fn3634(m, s, b+76, b+72, b+68)
	a = m.M
	w = 0
	bK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[65])))
	e = Fn3420(m, bK, w, w, w, w)
	a = m.M
	if e != 0 {
		goto X
	}
	p = 0
	u = 66
	h = w
	v = W + 976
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
	v = bG + 976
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
	o = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[66])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[64])))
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
	v = bP + 976
	goto c
}
func Fn3641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, f, bk, N, O, U, P, V, bl, bm, W, bn, X, bo, Y int32
	var j, Z, bp, aa, bq, ab, k, ac, br, ad, bs, ae, l, af, bt, ag int32
	var bu, ah, n, ai, bv, aj, bw, ak, o, bx, Q, by, R, bz, bA, bB int32
	var bC, p, bD, bE, bF, al, q, bG, bH, bI, r, am, bJ, bK, bL, bM int32
	var bN, s, an, ao, t, ap, aq, u, ar, as, v, at, au, w, av, aw int32
	var x, ax, ay, y, az, aA, z, aB, aC, aD, aE, A, S, T, aF, bO int32
	var aG, aH, d, bP, bQ, aI, aJ, aK, aL, c, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, bR, B, bS, bT, aU, bU, C, aV, aW, g, aX, aY, aZ, a0 int32
	var a1, a2, e, D, a3, a4, E, a5, a6, F, a7, a8, G, a9, ba, H int32
	var bb, bc, I, bd, be, J, bf, bg, K, bh, bi, h int32
	var L, bV, bW, bX, bY, i int64
	_, _, _, _, _ = bC, bF, bI, bN, bP
	bj = m.G0
	b = bj - 176
	m.G0 = b
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	f = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	bV = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	if l3 == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 30144
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, p+122397, b+16)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if t == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if v == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if w == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if x == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if y == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if z == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aD = m.G1
	Fn3437(m, aD+44436, 72, aD+976)
	a = m.M
	h = 0
c:
	m.G0 = b + 176
	return h
C:
	aE = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[73])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+148))
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[74])))
	if aF < 1 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bO != 40 {
		goto x
	}
	aG = m.G1
	aH = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[74]))) = aH
	d = *(*int32)(unsafe.Add(a, uint32(aG+914116+aH<<2)+1880))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	bP = m.Env.PyObject_Init(m, d, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aM {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aN + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
L:
	bR = m.G2
	B = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	C = Fn3643(m, bS, bR+2095, bT, c, aU, aU, bU)
	a = m.M
	if C == 0 {
		g = c
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		e = C
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW == 0 {
		a1 = C
		a2 = c
		goto y
	}
	e = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if D == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if E == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if F == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if G == 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if H == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if I == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if J == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if K == 0 {
		h = e
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		h = e
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = e
	goto c
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if s == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r != 0 {
		goto C
	}
	am = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, am+113406, b+48)
	a = m.M
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 30144
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, q+122397, b+64)
	a = m.M
	goto a
u:
	if l2 != 2 {
		goto B
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 44503
	bz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, R+113406, b)
	a = m.M
	goto a
v:
	bl = m.G1
	bm = Fn3632(m, l3, l1+l2<<2, b+96, b+144, l2, N, bl+44503)
	a = m.M
	if bm < 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if W != 0 {
		j = W
		goto M
	}
	bn = m.G61
	X = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < X {
		goto N
	}
	bo = m.G61
	*(*int32)(unsafe.Add(a, uint32(bo))) = X + 1
N:
	Y = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Y
	j = Y
M:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if Z != 0 {
		k = Z
		goto O
	}
	bp = m.G61
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aa {
		goto P
	}
	bq = m.G61
	*(*int32)(unsafe.Add(a, uint32(bq))) = aa + 1
P:
	ab = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ab
	k = ab
O:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ac != 0 {
		l = ac
		goto Q
	}
	br = m.G61
	ad = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ad {
		goto R
	}
	bs = m.G61
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad + 1
R:
	ae = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ae
	l = ae
Q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if af != 0 {
		n = af
		goto S
	}
	bt = m.G61
	ag = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ag {
		goto T
	}
	bu = m.G61
	*(*int32)(unsafe.Add(a, uint32(bu))) = ag + 1
T:
	ah = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ah
	n = ah
S:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ai != 0 {
		o = ai
		goto U
	}
	bv = m.G61
	aj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aj {
		goto V
	}
	bw = m.G61
	*(*int32)(unsafe.Add(a, uint32(bw))) = aj + 1
V:
	ak = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	o = ak
U:
	if 2 <= uint32(l2) {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if bx == 0 {
		al = l2
		goto z
	}
	Q = l2 + 1
	if Q == 2 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+144+Q<<2)))
	if by != 0 {
		goto t
	}
	al = Q
	goto z
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	goto v
A:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	goto w
y:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	e = a1
	goto d
l:
	aX = m.G1
	Fn3437(m, aX+44436, 72, aX+976)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		e = 0
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	a0 = 0
	if aZ != 0 {
		e = a0
		goto d
	}
	a1 = a0
	a2 = g
	goto y
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+152))
	aI = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if aI != 0 {
		c = aI
		goto D
	}
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		g = aJ
		goto l
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	g = aL
	goto l
}
func Fn3645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, f, bk, N, O, U, P, V, bl, bm, W, bn, X, bo, Y int32
	var j, Z, bp, aa, bq, ab, k, ac, br, ad, bs, ae, l, af, bt, ag int32
	var bu, ah, n, ai, bv, aj, bw, ak, o, bx, Q, by, R, bz, bA, bB int32
	var bC, p, bD, bE, bF, al, q, bG, bH, bI, r, am, bJ, bK, bL, bM int32
	var bN, s, an, ao, t, ap, aq, u, ar, as, v, at, au, w, av, aw int32
	var x, ax, ay, y, az, aA, z, aB, aC, aD, aE, A, S, T, aF, bO int32
	var aG, aH, d, bP, bQ, aI, aJ, aK, aL, c, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, bR, B, bS, bT, aU, bU, C, aV, aW, g, aX, aY, aZ, a0 int32
	var a1, a2, e, D, a3, a4, E, a5, a6, F, a7, a8, G, a9, ba, H int32
	var bb, bc, I, bd, be, J, bf, bg, K, bh, bi, h int32
	var L, bV, bW, bX, bY, i int64
	_, _, _, _, _ = bC, bF, bI, bN, bP
	bj = m.G0
	b = bj - 176
	m.G0 = b
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	f = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	bV = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	if l3 == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 30144
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, p+122397, b+16)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if t == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if v == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if w == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if x == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if y == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if z == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aD = m.G1
	Fn3437(m, aD+44436, 87, aD+976)
	a = m.M
	h = 0
c:
	m.G0 = b + 176
	return h
C:
	aE = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[85])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+148))
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[86])))
	if aF < 1 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bO != 40 {
		goto x
	}
	aG = m.G1
	aH = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[86]))) = aH
	d = *(*int32)(unsafe.Add(a, uint32(aG+914116+aH<<2)+1916))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	bP = m.Env.PyObject_Init(m, d, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aM {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aN + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aR + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
L:
	bR = m.G2
	B = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	C = Fn3643(m, bS, bR+2096, bT, c, aU, aU, bU)
	a = m.M
	if C == 0 {
		g = c
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		e = C
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW == 0 {
		a1 = C
		a2 = c
		goto y
	}
	e = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if D == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if E == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if F == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if G == 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if H == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if I == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if J == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if K == 0 {
		h = e
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		h = e
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = e
	goto c
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if s == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r != 0 {
		goto C
	}
	am = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, am+113406, b+48)
	a = m.M
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 30144
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, q+122397, b+64)
	a = m.M
	goto a
u:
	if l2 != 2 {
		goto B
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 44503
	bz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, R+113406, b)
	a = m.M
	goto a
v:
	bl = m.G1
	bm = Fn3632(m, l3, l1+l2<<2, b+96, b+144, l2, N, bl+44503)
	a = m.M
	if bm < 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if W != 0 {
		j = W
		goto M
	}
	bn = m.G61
	X = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < X {
		goto N
	}
	bo = m.G61
	*(*int32)(unsafe.Add(a, uint32(bo))) = X + 1
N:
	Y = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Y
	j = Y
M:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if Z != 0 {
		k = Z
		goto O
	}
	bp = m.G61
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aa {
		goto P
	}
	bq = m.G61
	*(*int32)(unsafe.Add(a, uint32(bq))) = aa + 1
P:
	ab = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ab
	k = ab
O:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ac != 0 {
		l = ac
		goto Q
	}
	br = m.G61
	ad = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ad {
		goto R
	}
	bs = m.G61
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad + 1
R:
	ae = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ae
	l = ae
Q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if af != 0 {
		n = af
		goto S
	}
	bt = m.G61
	ag = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ag {
		goto T
	}
	bu = m.G61
	*(*int32)(unsafe.Add(a, uint32(bu))) = ag + 1
T:
	ah = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ah
	n = ah
S:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ai != 0 {
		o = ai
		goto U
	}
	bv = m.G61
	aj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aj {
		goto V
	}
	bw = m.G61
	*(*int32)(unsafe.Add(a, uint32(bw))) = aj + 1
V:
	ak = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	o = ak
U:
	if 2 <= uint32(l2) {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if bx == 0 {
		al = l2
		goto z
	}
	Q = l2 + 1
	if Q == 2 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+144+Q<<2)))
	if by != 0 {
		goto t
	}
	al = Q
	goto z
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	goto v
A:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	goto w
y:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	e = a1
	goto d
l:
	aX = m.G1
	Fn3437(m, aX+44436, 87, aX+976)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		e = 0
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	a0 = 0
	if aZ != 0 {
		e = a0
		goto d
	}
	a1 = a0
	a2 = g
	goto y
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+152))
	aI = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if aI != 0 {
		c = aI
		goto D
	}
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		g = aJ
		goto l
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	g = aL
	goto l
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
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	cd = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 110344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30144
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+122397, b)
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
	Fn4778(m, a3+110194, 36, a3+2419)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 110344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30144
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, G+122397, b+32)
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
	bi = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[90])))
	R = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[91])))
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
	Fn4778(m, aU+110194, C, aU+2419)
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
	bc = Fn4864(m, l3, ad, b+56, b+72, l2, v, bb+110344)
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
	a7 = Fn4864(m, l3, ad, b+56, b+72, l2, v, a6+110344)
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
	au = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[92])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[92])))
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
	z = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[93])))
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
	Fn7957(m, bc+46938, u, bc+1407)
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
	Fn7957(m, V+46910, 187, V+1407)
	a = m.M
	Fn8136(m, l1, b+20, b+24, b+16)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[94])))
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
	m.Env.PyErr_SetString(m, br, bp+77816)
	a = m.M
	d = Y
	goto a
G:
	bs = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[95])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[96])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[95])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[97])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[98])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[99])))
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
	b3 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 55868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 122975
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, E+122397, b)
	a = m.M
b:
	an = m.G1
	Fn8628(m, an+55864, 51, an+726)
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
	Fn8628(m, bh+55864, e, bh+726)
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
	bW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[101])))
	Q = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[104])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[106])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	n = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[108])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[103])))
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
	N = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[102])))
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
	X = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[101])))
	if bu&16 == 0 {
		goto S
	}
	bw = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[109])))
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
	bp = Fn8746(m, l3, l1+l2<<2, b+64, K, b+60, l2, I, bo+55868, K)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 55868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 122975
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+122397, b+32)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[103])))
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
func Fn9346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, G, aY, p, H, w, I, x, J, y, aZ, a0, z, K, A int32
	var L, q, a1, a2, a3, B, a4, a5, N, C, D, O, a6, P, Q, E int32
	var i, j, a7, a8, a9, ba, R, bb, S, e, c, bc, T, bd, be, f int32
	var U, V, bf, bg, r, W, F, X, Y, Z, aa, ab, ac, ad, bh, bi int32
	var d, ae, af, ag, bj, bk, bl, bm, ah, ai, aj, ak, al, bn, am, bo int32
	var an, bp, bq, g, ao, ap, br, bs, l, aq, ar, bt, bu, s, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, h, aN, k, aO, aP, aQ, aR, n, t, bv, bw, bx, u int32
	var aS, aT, v, aU, aV, aW, o int32
	var by int64
	_, _ = a3, bx
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	by = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto l
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 57766
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, q+122397, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aW = m.G1
	Fn8947(m, aW+57732, 561, aW+918)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 57766
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, t+122397, b+32)
	a = m.M
	goto c
B:
	n = i + 2
	goto b
C:
	n = i + 3
	goto b
f:
	bb = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[112])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if T == 0 {
		goto D
	}
	bd = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	f = bd
E:
	U = 562
	if f == 0 {
		h = U
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	r = m.Env.PyObject_VectorcallMethod(m, bg, b+64, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto j
	}
	F = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		Y = F
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto j
	}
	Y = X
G:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if r == 0 {
		h = U
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
H:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ag = 563
	if d == 0 {
		h = ag
		goto a
	}
	bj = m.G31
	if d == bj {
		goto o
	}
	bk = m.G30
	if d == bk {
		goto o
	}
	bl = m.G5
	if d != bl {
		goto I
	}
o:
	bm = m.G31
	ai = base.B2i32(d == bm)
J:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if ai != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
K:
	bn = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[115])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if an == 0 {
		goto L
	}
	bp = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = bp
M:
	if g == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
N:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	l = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483647), ap)
	a = m.M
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
	if l == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bu, b+64, int32(-2147483645), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if s != 0 {
		goto P
	}
	h = 564
a:
	aN = m.G1
	Fn8947(m, aN+57732, h, aN+918)
	a = m.M
	k = 0
u:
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
	if e == 0 {
		o = k
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		o = k
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		o = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = k
	goto e
w:
	N = (2 - l2) & 3
	if N == 0 {
		E = l2
		goto Q
	}
	C = l2
	D = b + 56 + l2<<2
	O = N
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a6 == 0 {
		n = C
		goto b
	}
	P = C + 1
	Q = O + -1
	if Q != 0 {
		C = P
		D = D + 4
		O = Q
		goto R
	}
	E = P
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 56 + E<<2
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a7 == 0 {
		n = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a8 != 0 {
		goto T
	}
	n = i + 1
	goto b
y:
	B = 0
	a4 = m.G1
	a5 = Fn9245(m, l3, H, b+64, B, b+56, l2, p, a4+57766, B)
	a = m.M
	if a5 < B {
		goto c
	}
	goto w
k:
	if l2 != 2 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = 0
	aZ = m.G1
	a0 = Fn9245(m, l3, H, b+64, y, b+56, l2, p, aZ+57766, y)
	a = m.M
	if a0 < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
z:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a9 == 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ba == 0 {
		goto C
	}
	R = i + 4
	if R != 2 {
		i = R
		j = j + 16
		goto S
	}
	goto f
D:
	be = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	f = be
	goto E
x:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	h = aM
	goto a
h:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto Y
	}
	h = 564
	goto a
O:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		h = ag
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = 563
	if aE == 0 {
		aL = d
		aM = aF
		goto x
	}
	h = aF
	goto a
I:
	ah = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ah < 0 {
		goto Z
	}
	ai = ah
	goto J
g:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		k = aA
		goto u
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	k = aC
	goto u
L:
	bq = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = bq
	goto M
P:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto g
Y:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	aK = 564
	if aJ != 0 {
		h = aK
		goto a
	}
	aL = c
	aM = aK
	goto x
}
func Fn9358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, bl, b, bm, I, J, T, K, bn, bo, i, q, bp, bq, br, r int32
	var U, c, L, V, W, bs, bt, s, X, Y, t, bu, bv, bw, Z, aa int32
	var ab, ac, ad, ae, bx, by, u, af, ag, ah, ai, bz, aj, bA, ak, bB int32
	var bC, d, al, bD, bE, bF, bG, am, an, ao, ap, aq, ar, bH, bI, v int32
	var as, at, au, av, bJ, aw, bK, bL, ax, l, n, j, w, ay, az, aA int32
	var e, N, bM, aB, aC, O, aD, o, aE, P, aF, f, g, Q, aG, aH int32
	var bN, bO, x, aI, aJ, aK, aL, aM, y, aN, aO, aP, aQ, aR, aS, k int32
	var z, A, bP, bQ, B, aT, aU, aV, aW, aX, aY, aZ, C, a0, a1, a2 int32
	var a3, a4, a5, D, a6, a7, E, a8, a9, ba, F, bb, bc, bd, be, bf int32
	var h, bg, R, bh, G, H, bi, bj, bk, p int32
	var bR int64
	_, _, _ = br, bw, bQ
	S = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	bm = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == S {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 36079
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122975
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, t+122397, b)
	a = m.M
b:
	bk = m.G1
	Fn8947(m, bk+36045, 677, bk+918)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
t:
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		p = G
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		p = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	p = G
	goto c
a:
	bg = m.G1
	Fn8947(m, bg+36045, h, bg+918)
	a = m.M
	R = 0
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bh == R {
		p = R
		goto c
	}
	G = R
	H = bh
	goto t
I:
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
J:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, by, b+56, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if u != 0 {
		goto K
	}
	ax = 682
L:
	l = 0
	n = ax
M:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	if l == w {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+92))
	e = *(*int32)(unsafe.Add(a, uint32(aA)))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = N
	if e == N {
		goto N
	}
	bM = m.G5
	if e != bM {
		goto O
	}
N:
	if e == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	aF = 0
	f = aF
	g = aF
	Q = N
P:
	Fn8948(m, j, b+76, b+72, b+68)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
Q:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bO, b+56, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if x == 0 {
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+92))
	y = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = Q
	if y == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	if g == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if bP == k {
		goto x
	}
	bQ = m.Env.PyException_SetTraceback(m, A, k)
	a = m.M
x:
	B = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = A
	if B == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if k == 0 {
		h = n
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		h = n
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY == 0 {
		be = k
		bf = n
		goto y
	}
	h = n
	goto a
S:
	if i == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
T:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bt, b+56, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto z
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if s != 0 {
		goto I
	}
	h = 679
	goto a
r:
	if l2 != 1 {
		goto H
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto l
s:
	K = 0
	bn = m.G1
	bo = Fn9245(m, l3, l1+l2<<2, b+56, K, b+52, l2, I, bn+36079, K)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bo < K {
		goto S
	}
	if l2 != 0 {
		c = i
		goto l
	}
	if i != 0 {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 36079
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 122975
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, q+122397, b+32)
	a = m.M
	goto b
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto s
W:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
X:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bI, b+56, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto A
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if v != 0 {
		goto Y
	}
	h = 686
	goto a
K:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto B
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	bz = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[122])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ak == 0 {
		goto Z
	}
	bB = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	d = bB
aa:
	al = 683
	if d == 0 {
		ax = al
		goto L
	}
	bD = m.G31
	if d == bD {
		goto C
	}
	bE = m.G30
	if d == bE {
		goto C
	}
	bF = m.G5
	if d != bF {
		goto ab
	}
C:
	bG = m.G31
	an = base.B2i32(d == bG)
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto D
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if an == 0 {
		goto d
	}
	goto W
Z:
	bC = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	d = bC
	goto aa
ab:
	am = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if am < 0 {
		l = d
		n = al
		goto M
	}
	an = am
	goto ac
Y:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto E
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	bJ = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aw {
		goto ad
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw + 1
ad:
	bL = m.G5
	G = bL
	H = c
	goto t
O:
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
ae:
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if o != 0 {
		goto af
	}
	P = 0
F:
	f = P
	g = O
	Q = e
	goto P
af:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		P = o
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aE + 1
	P = o
	goto F
y:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	h = bf
	goto a
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Q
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
	if g == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	ba = 686
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		h = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		h = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	bd = 686
	if bc != 0 {
		h = bd
		goto a
	}
	be = F
	bf = bd
	goto y
}
func Fn9390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, r, bu, L, N, ag, O, ah, P, ai, Q, aj, R, ak, S int32
	var bv, bw, al, bx, s, am, i, an, by, ao, bz, ap, j, aq, bA, ar int32
	var bB, as, k, bC, T, bD, U, bE, V, t, at, au, u, av, W, X int32
	var Y, aw, Z, ax, aa, ay, bF, v, az, aA, bG, aB, bH, aC, aD, bI int32
	var aE, bJ, aF, l, bK, aG, aH, bL, bM, bN, f, g, h, aI, w, ab int32
	var ac, ad, aJ, bO, aK, aL, d, bP, bQ, aM, aN, aO, aP, c, aQ, aR int32
	var aS, aT, aU, aV, bR, n, bS, bT, bU, bV, bW, x, aW, aX, o, aY int32
	var aZ, a0, a1, a2, a3, e, y, a4, a5, z, a6, a7, A, a8, a9, B int32
	var ba, bb, C, bc, bd, D, be, bf, ae, E, bX, bY, bZ, F, bg, bh int32
	var G, bi, bj, H, bk, bl, I, bm, bn, J, bo, bp, K, bq, br, bs int32
	var p int32
	var af, b0, b1, b2, q int64
	_, _, _, _ = bK, bN, bP, bZ
	bt = m.G0
	b = bt - 128
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	r = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	b0 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	if l3 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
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
		goto v
	case 4:
		goto w
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 79605
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30144
	bK = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto D
	}
	aG = l + 6181
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 3 {
		goto F
	}
	aH = 5
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, l+122397, b)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bs = m.G1
	Fn8947(m, bs+79571, 948, bs+918)
	a = m.M
	p = 0
c:
	m.G0 = b + 128
	return p
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 79605
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30144
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, E+122397, b+32)
	a = m.M
	goto e
a:
	aI = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[128])))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[129])))
	if aJ < 1 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bO != 44 {
		goto x
	}
	aK = m.G1
	aL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[129]))) = aL
	d = *(*int32)(unsafe.Add(a, uint32(aK+952004+aL<<2)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	bP = m.Env.PyObject_Init(m, d, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aV + 1
N:
	bR = m.G2
	n = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	x = Fn9271(m, bS, bR+5616, bT, c, bU, bV, bW)
	a = m.M
	if x == 0 {
		o = c
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		e = x
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX == 0 {
		a2 = c
		a3 = x
		goto y
	}
	e = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		p = e
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		p = e
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	p = e
	goto c
r:
	V = 0
	switch l2 + -3 {
	case 0:
		W = V
		X = V
		goto z
	case 1:
		au = V
		goto A
	case 2:
		goto O
	default:
		goto C
	}
s:
	S = 0
	bv = m.G1
	bw = Fn9245(m, l3, l1+l2<<2, b+64, S, b+96, l2, L, bv+79605, S)
	a = m.M
	if bw < S {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		i = al
		goto P
	}
	bx = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[127])))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	i = s
P:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an != 0 {
		j = an
		goto R
	}
	by = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ao {
		goto S
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ao + 1
S:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	j = ap
R:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq != 0 {
		k = aq
		goto T
	}
	bA = m.G31
	ar = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ar {
		goto U
	}
	bB = m.G31
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar + 1
U:
	as = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	k = as
T:
	if 2 < uint32(l2) {
		f = j
		g = i
		h = k
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bC != 0 {
		goto V
	}
	ae = l2
	goto k
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto s
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto t
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto u
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto v
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto w
V:
	T = l2 + 1
	if T == 3 {
		f = j
		g = i
		h = k
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bD == 0 {
		ae = T
		goto k
	}
	U = l2 + 2
	if U == 3 {
		f = j
		g = i
		h = k
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bE == 0 {
		ae = U
		goto k
	}
	f = j
	g = i
	h = k
	goto a
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if X != 0 {
		aA = X
		goto ae
	}
	bF = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[127])))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aA = v
ae:
	if W != 0 {
		aD = W
		goto ag
	}
	bG = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aB {
		goto ah
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aB + 1
ah:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = aC
ag:
	bI = m.G31
	aE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aE {
		goto ai
	}
	bJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aE + 1
ai:
	aF = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	f = aD
	g = aA
	h = aF
	goto a
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	W = au
	X = u
	goto z
O:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	au = t
	goto A
D:
	aG = l + 7131
	goto E
F:
	aH = 3
	goto G
y:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	e = a3
	goto d
l:
	aY = m.G1
	Fn8947(m, aY+79571, 948, aY+918)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		e = 0
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	a1 = 0
	if a0 != 0 {
		e = a1
		goto d
	}
	a2 = o
	a3 = a1
	goto y
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aM = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aM != 0 {
		c = aM
		goto H
	}
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		o = aN
		goto l
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	o = aP
	goto l
}
func Fn9423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, r, bu, L, N, ag, O, ah, P, ai, Q, aj, R, ak, S int32
	var bv, bw, al, bx, s, am, j, an, by, ao, bz, ap, k, aq, bA, ar int32
	var bB, as, l, bC, T, bD, U, bE, V, t, at, au, u, av, W, X int32
	var Y, aw, Z, ax, aa, ay, bF, v, az, aA, bG, aB, bH, aC, aD, bI int32
	var aE, bJ, aF, n, bK, aG, aH, bL, bM, bN, f, g, h, aI, w, ab int32
	var ac, ad, aJ, bO, aK, aL, d, bP, bQ, aM, aN, aO, aP, c, aQ, aR int32
	var aS, aT, aU, aV, bR, o, bS, bT, bU, bV, bW, x, aW, aX, p, aY int32
	var aZ, a0, a1, a2, a3, e, y, a4, a5, z, a6, a7, A, a8, a9, B int32
	var ba, bb, C, bc, bd, D, be, bf, ae, E, bX, bY, bZ, F, bg, bh int32
	var G, bi, bj, H, bk, bl, I, bm, bn, J, bo, bp, K, bq, br, bs int32
	var q int32
	var af, b0, b1, b2, i int64
	_, _, _, _ = bK, bN, bP, bZ
	bt = m.G0
	b = bt - 128
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	r = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	b0 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	if l3 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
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
		goto v
	case 4:
		goto w
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79704
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	bK = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto D
	}
	aG = n + 6181
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 3 {
		goto F
	}
	aH = 5
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, n+122397, b)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bs = m.G1
	Fn8947(m, bs+79670, 1251, bs+918)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 79704
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30144
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, E+122397, b+32)
	a = m.M
	goto e
a:
	aI = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[140])))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[141])))
	if aJ < 1 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bO != 48 {
		goto x
	}
	aK = m.G1
	aL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[141]))) = aL
	d = *(*int32)(unsafe.Add(a, uint32(aK+952004+aL<<2)+uint32(_consts[145])))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	bP = m.Env.PyObject_Init(m, d, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aV + 1
N:
	bR = m.G2
	o = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	x = Fn9271(m, bS, bR+5626, bT, c, bU, bV, bW)
	a = m.M
	if x == 0 {
		p = c
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		e = x
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX == 0 {
		a2 = c
		a3 = x
		goto y
	}
	e = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		q = e
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		q = e
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = e
	goto c
r:
	V = 0
	switch l2 + -3 {
	case 0:
		W = V
		X = V
		goto z
	case 1:
		au = V
		goto A
	case 2:
		goto O
	default:
		goto C
	}
s:
	S = 0
	bv = m.G1
	bw = Fn9245(m, l3, l1+l2<<2, b+64, S, b+96, l2, L, bv+79704, S)
	a = m.M
	if bw < S {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		j = al
		goto P
	}
	bx = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[127])))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	j = s
P:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an != 0 {
		k = an
		goto R
	}
	by = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ao {
		goto S
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ao + 1
S:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	k = ap
R:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq != 0 {
		l = aq
		goto T
	}
	bA = m.G31
	ar = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ar {
		goto U
	}
	bB = m.G31
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar + 1
U:
	as = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	l = as
T:
	if 2 < uint32(l2) {
		f = k
		g = j
		h = l
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bC != 0 {
		goto V
	}
	ae = l2
	goto k
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto s
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto t
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto u
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto v
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto w
V:
	T = l2 + 1
	if T == 3 {
		f = k
		g = j
		h = l
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bD == 0 {
		ae = T
		goto k
	}
	U = l2 + 2
	if U == 3 {
		f = k
		g = j
		h = l
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bE == 0 {
		ae = U
		goto k
	}
	f = k
	g = j
	h = l
	goto a
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if X != 0 {
		aA = X
		goto ae
	}
	bF = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[127])))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aA = v
ae:
	if W != 0 {
		aD = W
		goto ag
	}
	bG = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aB {
		goto ah
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aB + 1
ah:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = aC
ag:
	bI = m.G31
	aE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aE {
		goto ai
	}
	bJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aE + 1
ai:
	aF = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	f = aD
	g = aA
	h = aF
	goto a
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	W = au
	X = u
	goto z
O:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	au = t
	goto A
D:
	aG = n + 7131
	goto E
F:
	aH = 3
	goto G
y:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	e = a3
	goto d
l:
	aY = m.G1
	Fn8947(m, aY+79670, 1251, aY+918)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		e = 0
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	a1 = 0
	if a0 != 0 {
		e = a1
		goto d
	}
	a2 = p
	a3 = a1
	goto y
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aM = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aM != 0 {
		c = aM
		goto H
	}
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		p = aN
		goto l
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	p = aP
	goto l
}
func Fn10281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bp, b, bq, O, P, X, br, bs, l, F, bt, bu, bv, G, Y int32
	var c, bw, Z, bx, aa, by, H, bz, bA, bB, ab, ac, bC, e, bD, ad int32
	var ae, bE, bF, bG, af, bH, ag, I, ah, ai, bI, aj, bJ, ak, bK, bL int32
	var d, al, bM, Q, bN, s, am, an, bO, bP, bQ, ao, h, bR, ap, bS int32
	var aq, bT, bU, n, t, ar, as, R, at, au, av, aw, bV, S, bW, u int32
	var ax, ay, bX, bY, bZ, az, i, b0, aA, b1, aB, b2, b3, o, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, b4, T, b5, v, aN, aO, b6 int32
	var b7, b8, aP, j, b9, aQ, ca, aR, cb, cc, k, aS, aT, cd, aU, ce int32
	var aV, cf, cg, aW, aX, aY, aZ, ch, a0, ci, a1, cj, ck, f, a2, a3 int32
	var a4, cl, cm, J, a5, U, a6, a7, a8, a9, ba, bb, bc, bd, w, x int32
	var y, z, r, A, B, be, bf, K, L, N, bg, bh, p, q, bi, bj int32
	var g, bk, V, bl, C, D, bm, bn, bo, E int32
	var cn int64
	var co float64
	_, _ = bv, bB
	W = 0
	bp = m.G0
	b = bp - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	bq = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	if l3 == W {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 11805
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 122975
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, H+122397, b)
	a = m.M
b:
	bo = m.G1
	Fn10022(m, bo+11783, 569, bo+1667)
	a = m.M
	E = 0
d:
	m.G0 = b + 64
	return E
o:
	if e != 0 {
		goto H
	}
	g = 572
a:
	bk = m.G1
	Fn10022(m, bk+11783, g, bk+1667)
	a = m.M
	V = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bl == V {
		E = V
		goto d
	}
	C = bl
	D = V
p:
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		E = D
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		E = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	E = D
	goto d
I:
	bC = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	e = bC
	goto o
J:
	if l == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	bw = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[147])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aa == 0 {
		goto I
	}
	by = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	e = by
	goto o
m:
	if l2 != 1 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	c = G
	goto j
n:
	br = m.G1
	bs = Fn10194(m, l3, l1+l2<<2, b+56, b+52, l2, O, br+11805)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs < 0 {
		goto J
	}
	if l2 != 0 {
		c = l
		goto j
	}
	if l != 0 {
		c = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 11805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 122975
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, F+122397, b+32)
	a = m.M
	goto b
F:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto n
H:
	bD = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[148])))
	if e != ad {
		goto M
	}
	I = 1
k:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if I == 0 {
		goto e
	}
	bI = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[149])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ak == 0 {
		goto N
	}
	bK = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	d = bK
O:
	if d != 0 {
		goto P
	}
	g = 573
	goto a
f:
	if p == 0 {
		g = q
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		g = q
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		g = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = q
	goto a
r:
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		p = L
		q = N
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		p = L
		q = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	p = L
	q = N
	goto f
g:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if z == 0 {
		p = A
		q = B
		goto f
	}
	K = z
	L = A
	N = B
	goto r
c:
	z = w
	r = x
	A = 0
	B = y
	goto g
M:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G36
	if ae == bE {
		bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
		I = bF & 1
		goto k
	}
	bG = m.G35
	if ae == bG {
		co = *(*float64)(unsafe.Add(a, uint32(e)+8))
		I = base.F64_eq(co, float64(0))
		goto k
	}
	af = 0
	bH = m.Env.PyObject_RichCompare(m, e, ad, int32(2))
	a = m.M
	ag = Fn10237(m, bH)
	a = m.M
	if af <= ag {
		I = ag
		goto k
	}
	w = af
	x = e
	y = 572
	goto c
t:
	w = 0
	x = d
	y = 573
	goto c
u:
	w = 0
	x = d
	y = t
	goto c
e:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		C = c
		D = bb
		goto p
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	C = c
	D = bd
	goto p
N:
	bL = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	d = bL
	goto O
P:
	al = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[150])))
	Q = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[151])))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bM, Q, bN)
	a = m.M
	if s == 0 {
		goto Q
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		h = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
	h = s
v:
	bR = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[152])))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aq == 0 {
		goto R
	}
	bT = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	n = bT
S:
	t = 573
	if n == 0 {
		w = h
		x = d
		y = t
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	R = 0
	at = Fn10263(m, d, n)
	a = m.M
	if at < R {
		z = R
		r = d
		A = n
		B = t
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if at != 0 {
		goto T
	}
	aw = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[150])))
	S = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[151])))
	bW = *(*int32)(unsafe.Add(a, uint32(S)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bV, S, bW)
	a = m.M
	if u == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		i = u
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	i = u
y:
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[153])))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aB == 0 {
		goto V
	}
	b2 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, i, aA)
	a = m.M
	o = b2
W:
	if o == 0 {
		z = R
		r = d
		A = i
		B = t
		goto g
	}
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
	aE = 0
	aF = Fn10263(m, d, o)
	a = m.M
	if aE <= aF {
		goto X
	}
	z = o
	r = d
	A = aE
	B = t
	goto g
Q:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto Y
	}
	bO = m.G11
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, an, bP)
	a = m.M
	if bQ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ao = Fn10029(m, Q)
	a = m.M
	if ao == 0 {
		goto t
	}
	h = ao
	goto v
R:
	bU = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	n = bU
	goto S
h:
	ch = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[154])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if a1 == 0 {
		goto Z
	}
	cj = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	f = cj
aa:
	a2 = 575
	if f == 0 {
		g = a2
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a3 + 1
ab:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	J = m.Env.PyObject_VectorcallMethod(m, cm, b+56, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto l
	}
	U = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		a7 = U
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6
ac:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if J == 0 {
		g = a2
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
i:
	aM = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[150])))
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[151])))
	b5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b4, T, b5)
	a = m.M
	if v == 0 {
		goto ad
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		j = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
	j = v
A:
	b9 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[156])))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aR == 0 {
		goto ae
	}
	cb = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, j, aQ)
	a = m.M
	k = cb
af:
	if k != 0 {
		goto ag
	}
	w = 0
	x = j
	y = 574
	goto c
T:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto i
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ah
	}
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, ay, bY)
	a = m.M
	if bZ == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	az = Fn10029(m, S)
	a = m.M
	if az == 0 {
		goto u
	}
	i = az
	goto y
V:
	b3 = m.Env.PyObject_GetAttr(m, i, aA)
	a = m.M
	o = b3
	goto W
X:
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
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if aF != 0 {
		goto i
	}
	goto h
ad:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto D
	}
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aO, b7)
	a = m.M
	if b8 != 0 {
		goto ai
	}
	g = 574
	goto a
D:
	aP = Fn10029(m, T)
	a = m.M
	if aP != 0 {
		j = aP
		goto A
	}
	g = 574
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ae:
	cc = m.Env.PyObject_GetAttr(m, j, aQ)
	a = m.M
	k = cc
	goto af
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	cd = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[149])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+76))
	if aV == 0 {
		goto aj
	}
	cf = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, k)
	a = m.M
	aW = cf
ak:
	aX = 0
	if aX <= aW {
		goto al
	}
	K = k
	L = aX
	N = 574
	goto r
aj:
	cg = m.Env.PyObject_SetAttr(m, c, aU, k)
	a = m.M
	aW = cg
	goto ak
al:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto h
Z:
	ck = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	f = ck
	goto aa
}
func Fn10959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, a9, c, ba, x, y, I, bb, bc, j, p, bd, be, bf, q, J int32
	var b, K, bg, L, bh, N, bi, r, bj, bk, bl, O, P, bm, g, Q int32
	var R, bn, bo, n, S, z, T, U, V, bp, bq, s, W, X, Y, Z int32
	var aa, ab, br, ac, bs, ad, bt, bu, h, ae, af, ag, bv, bw, t, ah int32
	var A, ai, aj, ak, al, am, bx, an, by, ao, bz, bA, bB, bC, ap, bD int32
	var aq, bE, ar, bF, bG, i, as, at, au, bH, bI, u, av, B, aw, ax int32
	var ay, az, aA, bJ, aB, bK, aC, bL, bM, bN, bO, aD, bP, aE, bQ, aF int32
	var bR, bS, d, C, aG, bT, bU, aH, D, bV, aI, aJ, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, aK, aL, aM, aN, aO, b4, f, v, aP, b5, aQ, b6 int32
	var aR, b7, b8, aS, w, aT, aU, aV, aW, aX, aY, aZ, a0, e, a1, E int32
	var F, a2, a3, G, k, l, a4, a5, a6, o int32
	var b9, ca, cb, a7, a8 int64
	var cc float64
	_, _ = bf, bl
	H = 0
	a9 = m.G0
	c = a9 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	ba = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b9
	if l3 == H {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 76648
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 122975
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, r+122397, c)
	a = m.M
b:
	a6 = m.G1
	Fn10781(m, a6+76602, 111, a6+884)
	a = m.M
	o = 0
d:
	m.G0 = c + 64
	return o
m:
	if g == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
x:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = R
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	n = m.Env.PyObject_VectorcallMethod(m, bo, c+56, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto e
	}
	z = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		U = z
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto e
	}
	U = T
y:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if n == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	s = m.Env.PyObject_VectorcallMethod(m, bq, c+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if s != 0 {
		goto z
	}
	e = 112
a:
	a1 = m.G1
	Fn10781(m, a1+76602, e, a1+884)
	a = m.M
	k = 0
	l = b
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		o = k
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		o = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = k
	goto d
A:
	bm = m.Env.PyObject_GetAttr(m, b, L)
	a = m.M
	g = bm
	goto m
B:
	if j == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
C:
	bg = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[158])))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if N == 0 {
		goto A
	}
	bi = m.T0[N].(func(*base.Module, int32, int32) int32)(m, b, L)
	a = m.M
	g = bi
	goto m
k:
	if l2 != 1 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	b = q
	goto g
l:
	bb = m.G1
	bc = Fn10947(m, l3, l1+l2<<2, c+56, c+52, l2, x, bb+76648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bc < 0 {
		goto B
	}
	if l2 != 0 {
		b = j
		goto g
	}
	if j != 0 {
		b = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 76648
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 122975
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, p+122397, c+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	goto l
h:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn10781(m, a2+76602, E, a2+884)
	a = m.M
	G = 0
	if a3 == G {
		o = G
		goto d
	}
	k = G
	l = a3
	goto f
c:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto F
	}
	if 1073741823 < v {
		goto q
	}
	aP = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	b5 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[161])))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aR == 0 {
		goto G
	}
	b7 = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, b, aQ, f)
	a = m.M
	aS = b7
H:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if aS < 0 {
		goto I
	}
	if 1073741823 < w {
		goto r
	}
	aT = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		k = aU
		l = b
		goto f
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	k = aW
	l = b
	goto f
J:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aI != 0 {
		goto K
	}
	aO = aN
L:
	b4 = m.Env.PyLong_FromLong(m, aO+-1)
	a = m.M
	f = b4
	goto c
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if aK <= 1073741823 {
		goto M
	}
	e = 112
	goto a
z:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	br = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[158])))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ad == 0 {
		goto N
	}
	bt = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	h = bt
O:
	ae = 113
	if h == 0 {
		e = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
P:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	t = m.Env.PyObject_VectorcallMethod(m, bw, c+56, int32(-2147483647), ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto i
	}
	A = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		aj = A
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai
Q:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if t == 0 {
		e = ae
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bx = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[158])))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if ao == 0 {
		goto R
	}
	bz = m.G5
	bA = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, b, an, bz)
	a = m.M
	ap = bA
S:
	if 0 <= ap {
		goto T
	}
	e = 114
	goto a
N:
	bu = m.Env.PyObject_GetAttr(m, b, ac)
	a = m.M
	h = bu
	goto O
R:
	bB = m.G5
	bC = m.Env.PyObject_SetAttr(m, b, an, bB)
	a = m.M
	ap = bC
	goto S
T:
	bD = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[163])))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ar == 0 {
		goto U
	}
	bF = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, b, aq)
	a = m.M
	i = bF
V:
	as = 115
	if i == 0 {
		e = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
W:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	u = m.Env.PyObject_VectorcallMethod(m, bI, c+56, int32(-2147483647), au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto j
	}
	B = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		ax = B
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw
X:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if u == 0 {
		e = as
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	bJ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[163])))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+76))
	if aC == 0 {
		goto Y
	}
	bL = m.G5
	bM = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, b, aB, bL)
	a = m.M
	aD = bM
Z:
	if 0 <= aD {
		goto aa
	}
	e = 116
	goto a
U:
	bG = m.Env.PyObject_GetAttr(m, b, aq)
	a = m.M
	i = bG
	goto V
Y:
	bN = m.G5
	bO = m.Env.PyObject_SetAttr(m, b, aB, bN)
	a = m.M
	aD = bO
	goto Z
aa:
	bP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[161])))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aF == 0 {
		goto ab
	}
	bR = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, b, aE)
	a = m.M
	d = bR
ac:
	C = 117
	if d == 0 {
		e = C
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = m.G36
	bU = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[164])))
	if aG != bT {
		goto ad
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D&1 == 0 {
		goto ae
	}
	bV = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	f = bV
	goto c
ab:
	bS = m.Env.PyObject_GetAttr(m, b, aE)
	a = m.M
	d = bS
	goto ac
ad:
	b1 = m.G35
	if aG != b1 {
		goto af
	}
	cc = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b2 = m.Env.PyFloat_FromDouble(m, base.F64_add(cc, float64(-1)))
	a = m.M
	f = b2
	goto c
ae:
	aI = D & 2
	aJ = int32(uint32(D) >> 3)
	if aJ == 1 {
		goto J
	}
	if aJ != 2 {
		goto ag
	}
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	a7 = ca<<30 | cb
	if aI != 0 {
		goto ah
	}
	a8 = a7
ai:
	bW = m.Env.PyLong_FromLongLong(m, a8+-1)
	a = m.M
	f = bW
	goto c
ag:
	bX = m.G36
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, aH)
	a = m.M
	f = b0
	goto c
ah:
	a8 = 0 - a7
	goto ai
af:
	b3 = m.Env.PyNumber_InPlaceSubtract(m, d, aH)
	a = m.M
	f = b3
	goto c
M:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = 112
	if aL != 0 {
		e = aM
		goto a
	}
	E = aM
	F = b
	goto h
K:
	aO = 0 - aN
	goto L
I:
	if 1073741823 < w {
		e = C
		goto a
	}
	aZ = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	a0 = 117
	if aZ == 0 {
		E = a0
		F = f
		goto h
	}
	e = a0
	goto a
F:
	if 1073741823 < v {
		e = C
		goto a
	}
	aX = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = 117
	if aX != 0 {
		e = aY
		goto a
	}
	E = aY
	F = d
	goto h
G:
	b8 = m.Env.PyObject_SetAttr(m, b, aQ, f)
	a = m.M
	aS = b8
	goto H
}
func Fn11297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bl, b, E, F, Q, bm, bn, bo, bp, R, bq, S, br, bs, k, T int32
	var bt, J, bu, u, U, V, bv, bw, bx, W, g, by, X, bz, Y, bA int32
	var bB, l, Z, aa, ab, K, ac, ad, ae, af, ag, d, ah, bC, bD, bE int32
	var ai, aj, bF, bG, G, ak, al, am, an, ao, bH, bI, bJ, bK, ap, bL int32
	var aq, bM, bN, f, ar, bO, L, bP, v, as, at, bQ, bR, bS, au, h int32
	var bT, av, bU, aw, bV, bW, n, ax, ay, az, aA, aB, aC, aD, e, aE int32
	var bX, bY, bZ, aF, aG, b0, b1, H, aH, aI, aJ, aK, aL, b2, b3, b4 int32
	var b5, aM, b6, aN, b7, b8, i, aO, b9, N, ca, w, aP, aQ, cb, cc int32
	var cd, aR, j, ce, aS, cf, aT, cg, ch, o, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, p, a2, ci, cj, ck, a3, a4, cl, cm, I, a5, a6, a7, a8 int32
	var O, a9, ba, bb, bc, bd, x, y, q, z, be, bf, r, s, t, bg int32
	var bh, A, B, C, D, bi, bj, c, bk, P int32
	_, _, _, _, _, _ = bo, bE, bJ, bZ, b4, ck
	bl = m.G0
	b = bl - 96
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F != 0 {
		goto C
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 66154
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, Q+76502, b)
	a = m.M
	c = 879
a:
	bk = m.G1
	Fn11106(m, bk+78230, c, bk+2201)
	a = m.M
	P = 0
h:
	m.G0 = b + 96
	return P
C:
	bp = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[165])))
	bq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if S == 0 {
		goto D
	}
	br = m.T0[S].(func(*base.Module, int32, int32) int32)(m, F, R)
	a = m.M
	k = br
E:
	if k != 0 {
		goto F
	}
	c = 879
	goto a
D:
	bs = m.Env.PyObject_GetAttr(m, F, R)
	a = m.M
	k = bs
	goto E
F:
	T = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[166])))
	J = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[167])))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bt, J, bu)
	a = m.M
	if u == 0 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		g = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
	g = u
i:
	by = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[168])))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if Y == 0 {
		goto H
	}
	bA = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, g, X)
	a = m.M
	l = bA
I:
	Z = 879
	if l == 0 {
		bc = g
		bd = Z
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	K = 0
	ac = Fn11229(m, k, l)
	a = m.M
	if ac < K {
		x = K
		y = Z
		q = k
		z = l
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	d = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ac == 0 {
		goto J
	}
	if d != 0 {
		goto K
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 66154
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, ah+76502, b+80)
	a = m.M
L:
	c = 880
	goto a
f:
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		c = C
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = C
	goto a
d:
	if B == 0 {
		c = A
		goto a
	}
	C = A
	D = B
	goto f
e:
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		A = s
		B = t
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		A = s
		B = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	A = s
	B = t
	goto d
c:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if x == 0 {
		A = y
		B = z
		goto d
	}
	r = x
	s = y
	t = z
	goto e
j:
	x = bc
	y = bd
	q = k
	z = 0
	goto c
o:
	bc = 0
	bd = 879
	goto j
G:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto M
	}
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, V, bw)
	a = m.M
	if bx == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	W = Fn11122(m, J)
	a = m.M
	if W == 0 {
		goto o
	}
	g = W
	goto i
H:
	bB = m.Env.PyObject_GetAttr(m, g, X)
	a = m.M
	l = bB
	goto I
p:
	r = i
	s = 883
	t = 0
	goto e
b:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		P = a9
		goto h
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	P = bb
	goto h
g:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
J:
	if d != 0 {
		goto N
	}
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao + 66154
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, ao+76502, b+16)
	a = m.M
	c = 881
	goto a
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
O:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	G = m.Env.PyObject_VectorcallMethod(m, bG, b+88, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if G == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = an
	if an == 0 {
		O = G
		goto g
	}
	goto b
N:
	bK = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[165])))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aq == 0 {
		goto P
	}
	bM = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	f = bM
Q:
	if f != 0 {
		goto R
	}
	c = 881
	goto a
P:
	bN = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	f = bN
	goto Q
R:
	ar = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[166])))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[167])))
	bP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bO, L, bP)
	a = m.M
	if v == 0 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		h = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
	h = v
r:
	bT = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[170])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aw == 0 {
		goto T
	}
	bV = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	n = bV
U:
	if n != 0 {
		goto V
	}
	x = K
	y = 881
	q = h
	z = f
	goto c
S:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto s
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, at, bR)
	a = m.M
	if bS != 0 {
		goto W
	}
	C = 881
	D = f
	goto f
s:
	au = Fn11122(m, L)
	a = m.M
	if au != 0 {
		h = au
		goto r
	}
	C = 881
	D = f
	goto f
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
T:
	bW = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	n = bW
	goto U
V:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	az = Fn11229(m, f, n)
	a = m.M
	if !(0 <= az) {
		r = n
		s = 881
		t = f
		goto e
	}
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
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	e = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if az == 0 {
		goto X
	}
	if e != 0 {
		goto Y
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE + 66154
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aE+76502, b+64)
	a = m.M
	c = 882
	goto a
X:
	if e != 0 {
		goto Z
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 66154
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, aL+76502, b+32)
	a = m.M
	c = 883
	goto a
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
aa:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	H = m.Env.PyObject_VectorcallMethod(m, b1, b+88, int32(-2147483647), aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if H == 0 {
		c = 882
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aK
	if aK == 0 {
		O = H
		goto g
	}
	goto b
Z:
	b5 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[165])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aN == 0 {
		goto ab
	}
	b7 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	i = b7
ac:
	if i != 0 {
		goto ad
	}
	c = 883
	goto a
ab:
	b8 = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	i = b8
	goto ac
ad:
	aO = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[166])))
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[167])))
	ca = *(*int32)(unsafe.Add(a, uint32(N)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b9, N, ca)
	a = m.M
	if w == 0 {
		goto ae
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		j = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aP + 1
	j = w
x:
	ce = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[172])))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aT == 0 {
		goto af
	}
	cg = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	o = cg
ag:
	if o != 0 {
		goto ah
	}
	r = i
	s = 883
	t = j
	goto e
ae:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto ai
	}
	cb = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aQ, cc)
	a = m.M
	if cd == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aR = Fn11122(m, N)
	a = m.M
	if aR == 0 {
		goto p
	}
	j = aR
	goto x
af:
	ch = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	o = ch
	goto ag
ah:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aW = 0
	aX = Fn11229(m, i, o)
	a = m.M
	if !(aW <= aX) {
		x = i
		y = 883
		q = o
		z = aW
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if aX == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if p == 0 {
		a2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2 + 66154
		ci = m.G15
		cj = *(*int32)(unsafe.Add(a, uint32(ci)))
		ck = m.Env.PyErr_Format(m, cj, a2+76502, b+48)
		a = m.M
		c = 884
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a3 + 1
aj:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	I = m.Env.PyObject_VectorcallMethod(m, cm, b+88, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if I == 0 {
		c = 884
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto b
	}
	O = I
	goto g
}
func Fn11509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, bu, b, c, Z, aa, e, ab, ac, Q, ad, R, S, ae, af, ag int32
	var bv, bw, ah, bx, ai, by, aj, u, ak, bz, al, bA, am, v, an, bB int32
	var ao, bC, ap, w, aq, x, ar, y, as, at, T, U, bD, au, av, V int32
	var j, k, bE, bF, bG, bH, aw, W, ax, bI, l, bJ, ay, bK, az, bL int32
	var bM, z, aA, X, n, o, p, q, aB, A, Y, aC, bN, aD, aE, f int32
	var bO, B, bP, bQ, bR, bS, aF, aG, aH, aI, d, aJ, aK, aL, aM, aN int32
	var aO, aP, bT, C, bU, bV, aQ, bW, D, aR, aS, s, aT, aU, aV, aW int32
	var aX, aY, h, E, aZ, a0, F, a1, a2, G, a3, a4, H, a5, a6, I int32
	var a7, a8, a9, ba, bb, bc, bd, t, J, bX, bY, bZ, K, be, bf, L int32
	var bg, bh, N, bi, bj, O, bk, bl, P, bm, bn, bo, bp, bq, br, bs int32
	var i int32
	var bt, b0, b1, b2, r int64
	_, _, _ = bO, bR, bZ
	g = 0
	bu = m.G0
	b = bu - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == g {
		i = g
		goto a
	}
	Z = 1
	if Z < l2 {
		goto A
	}
	aa = Z
B:
	e = m.Env.PyTuple_FromArray(m, l1+4, aa+-1)
	a = m.M
	if e != 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		i = g
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		bd = g
		goto q
	}
	i = g
a:
	m.G0 = b + 128
	return i
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bs = m.G1
	Fn11333(m, bs+91752, 218, bs+1070)
	a = m.M
	i = g
	goto a
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 91771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 122975
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, J+122397, b+32)
	a = m.M
	goto j
D:
	t = j + 2
	goto c
E:
	t = j + 3
	goto c
q:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = bd
	goto a
C:
	Q = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto j
	}
	if R == 0 {
		goto t
	}
	if l2 == 0 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
F:
	af = 1
	if l2 < af {
		goto H
	}
	ag = af
I:
	bv = m.G1
	bw = Fn11460(m, l3, l1+l2<<2, b+64, c, b+96, ag, R, bv+91771, 1)
	a = m.M
	if bw < 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah != 0 {
		u = ah
		goto J
	}
	bx = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ai {
		goto K
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ai + 1
K:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	u = aj
J:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		v = ak
		goto L
	}
	bz = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < al {
		goto M
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = al + 1
M:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	v = am
L:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an != 0 {
		w = an
		goto N
	}
	bB = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ao {
		goto O
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao + 1
O:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	w = ap
N:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq != 0 {
		y = aq
		goto P
	}
	x = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ar + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	y = x
P:
	if 0 < l2 {
		n = y
		o = w
		p = u
		q = v
		goto e
	}
	as = (1 - l2) & 3
	if as == 0 {
		V = l2
		goto R
	}
	at = as
	T = l2
	U = b + 96 + l2<<2
S:
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if bD == 0 {
		t = T
		goto c
	}
	au = T + 1
	av = at + -1
	if av != 0 {
		at = av
		T = au
		U = U + 4
		goto S
	}
	V = au
R:
	if uint32(l2+2) < 3 {
		n = y
		o = w
		p = u
		q = v
		goto e
	}
	j = V
	k = b + 96 + V<<2
T:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if bE == 0 {
		t = j
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bF != 0 {
		goto U
	}
	t = j + 1
	goto c
A:
	aa = l2
	goto B
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		i = h
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		i = h
		goto a
	}
	bd = h
	goto q
v:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	h = aY
	goto d
p:
	aT = m.G1
	Fn11333(m, aT+91752, 218, aT+1070)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		h = 0
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	aW = 0
	if aV != 0 {
		h = aW
		goto d
	}
	aX = s
	aY = aW
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aJ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
W:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
X:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = o
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aM + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
ab:
	bT = m.G2
	C = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[177])))
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179])))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180])))
	D = Fn11482(m, bU, bT+7021, bV, d, aQ, aQ, bW)
	a = m.M
	if D == 0 {
		s = d
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		h = D
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS == 0 {
		aX = d
		aY = D
		goto v
	}
	h = D
	goto d
x:
	bS = *(*int32)(unsafe.Add(a, uint32(A)+152))
	aF = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if aF != 0 {
		d = aF
		goto w
	}
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		s = aG
		goto p
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	s = aI
	goto p
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 91771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 122975
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, B+122397, b)
	a = m.M
	goto b
e:
	aB = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[181])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[182])))
	if aC < 1 {
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bN != 52 {
		goto x
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[182]))) = aE
	f = *(*int32)(unsafe.Add(a, uint32(aD+971876+aE<<2)+1260))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	bO = m.Env.PyObject_Init(m, f, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	d = f
	goto w
t:
	if l2 < 1 {
		goto ac
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	bI = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(bI)))
	if l < 1073741824 {
		goto ae
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
y:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
z:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	z = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	X = m.G5
	n = z
	o = X
	p = X
	q = X
	goto e
H:
	ag = l2
	goto I
U:
	bG = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bG == 0 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bH == 0 {
		goto E
	}
	aw = j + 4
	if aw != 1 {
		j = aw
		k = k + 16
		goto T
	}
	n = y
	o = w
	p = u
	q = v
	goto e
ag:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = l + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	if 1073741821 < l {
		goto z
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = l + 3
	goto z
ae:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	if l != 1073741823 {
		goto ag
	}
	goto y
	goto y
}
func Fn11950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, ah, bC, T, U, ai, V, aj, W, bD, bE, ak, bF, al, bG int32
	var am, X, bH, A, bI, bJ, bK, B, an, ao, C, ap, Y, Z, aq, bL int32
	var ar, bM, as, D, e, at, E, bN, bO, g, au, av, n, bP, aw, ax int32
	var ay, bQ, bR, bS, F, az, aA, aB, bT, bU, bV, bW, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, bX, aK, bY, aL, bZ, b0, d, aM, b1, b2, aN, aO int32
	var aP, aQ, aa, G, b3, aR, b4, ab, H, I, J, aS, K, c, t, aT int32
	var i, k, ac, b5, b6, aU, b7, ad, aV, ae, aW, aX, af, ag, aY, aZ int32
	var b8, b9, ca, a0, a1, cb, cc, a2, cd, a3, ce, cf, cg, ch, a4, ci int32
	var u, a5, f, a6, a7, a8, a9, cj, l, ba, ck, cl, h, bb, bc, bd int32
	var be, bf, cm, cn, co, cp, bg, bh, bi, bj, bk, bl, bm, bn, v, L int32
	var N, O, bo, bp, o, p, q, w, bq, br, bs, bt, x, y, P, Q int32
	var bu, r, s, bv, bw, j, R, bx, by, S, bz, bA, z int32
	var cq int64
	_, _, _ = bK, bP, bS
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	cq = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto h
	}
	if T == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55850
	bP = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	aw = n + 6181
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto M
	}
	ax = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto O
	}
	ay = n + 30144
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, n+122397, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aB = m.G1
	Fn11698(m, aB+55745, 776, aB+1643)
	a = m.M
	z = 0
d:
	m.G0 = b + 80
	return z
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		z = j
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		z = j
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		z = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	z = j
	goto d
k:
	if r == 0 {
		j = s
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		j = s
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		j = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = s
	goto a
e:
	bu = m.G1
	Fn11698(m, bu+55745, Q, bu+1643)
	a = m.M
	r = P
	s = 0
	goto k
Q:
	bT = m.G31
	if g == bT {
		goto s
	}
	bU = m.G30
	if g == bU {
		goto s
	}
	bV = m.G5
	if g != bV {
		goto R
	}
s:
	bW = m.G31
	aE = base.B2i32(g == bW)
S:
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
	if aE == 0 {
		goto T
	}
	aH = m.G30
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		j = aH
		goto a
	}
	aJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	j = aJ
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
U:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bO, b+56, int32(-2147483647), E)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if g != 0 {
		goto Q
	}
	P = E
	Q = 777
	goto e
p:
	switch l2 + -1 {
	case 0:
		Y = 0
		goto v
	case 1:
		goto V
	default:
		goto J
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
q:
	W = 0
	bD = m.G1
	bE = Fn11866(m, l3, l1+l2<<2, b+56, W, b+72, l2, T, bD+55850, W)
	a = m.M
	if bE < W {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak != 0 {
		X = ak
		goto W
	}
	bF = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < al {
		goto X
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = al + 1
X:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	X = am
W:
	if l2 != 0 {
		D = X
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bH != 0 {
		D = X
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 55850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 122975
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+122397, b+32)
	a = m.M
	goto h
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto q
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto r
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	if Y != 0 {
		D = Y
		goto f
	}
	bL = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ar {
		goto ab
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ar + 1
ab:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	D = as
	goto f
V:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	Y = C
	goto v
K:
	aw = n + 7131
	goto L
M:
	ax = 1
	goto N
O:
	ay = n + 122975
	goto P
b:
	P = x
	Q = y
	goto e
l:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto w
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if o == 0 {
		x = p
		y = q
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		x = p
		y = q
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		x = p
		y = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	x = p
	y = q
	goto b
m:
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if O == 0 {
		x = L
		y = N
		goto b
	}
	o = 0
	p = L
	q = N
	w = O
	goto l
y:
	v = bl
	L = bm
	N = bn
	O = 0
	goto m
R:
	aC = 0
	aD = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aC <= aD {
		aE = aD
		goto S
	}
	bl = g
	bm = aC
	bn = 777
	goto y
T:
	bX = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[186])))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aL == 0 {
		goto ad
	}
	bZ = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	d = bZ
ae:
	if d != 0 {
		goto af
	}
	P = E
	Q = 780
	goto e
ad:
	b0 = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	d = b0
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = m.G20
	if aM == b1 {
		goto ag
	}
	b2 = m.G21
	if aM != b2 {
		goto ah
	}
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN <= 1073741823 {
		goto ai
	}
	K = 0
	c = d
	t = 0
n:
	aT = 0
	i = aT
	k = K
	ac = aT
aj:
	if t != 0 {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b5 != b6 {
		goto al
	}
	if aU <= k {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b7+k<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aV < 1073741824 {
		aX = aV
		af = ad
		goto z
	}
	ag = ad
A:
	f = ag
	a6 = k + 1
am:
	if i == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a9 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	cj = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[187])))
	if l != 0 {
		goto ao
	}
	bf = f
ap:
	o = bf
	p = f
	q = 781
	w = c
	goto l
B:
	if 1073741823 < ab {
		K = H
		c = I
		t = J
		goto n
	}
	aS = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		K = H
		c = I
		t = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = H
	c = I
	t = J
	goto n
ah:
	aQ = 780
	aa = 0
	G = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if G == aa {
		bl = d
		bm = aa
		bn = aQ
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b3)+112))
	if aR == 0 {
		v = d
		L = aa
		N = aQ
		O = G
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = b4
	H = -1
	I = G
	J = aR
	goto B
ai:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	aP = 0
	ab = aO
	H = aP
	I = d
	J = aP
	goto B
g:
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
	cb = m.G30
	if ac == 0 {
		u = cb
		goto D
	}
	cc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[188])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if a3 == 0 {
		goto aq
	}
	ce = m.G31
	cf = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, e, a2, ce)
	a = m.M
	a4 = cf
ar:
	ci = m.G31
	if 0 <= a4 {
		u = ci
		goto D
	}
	P = i
	Q = 787
	goto e
ak:
	aY = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aY != 0 {
		f = aY
		a6 = k
		goto am
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto g
	}
	b8 = m.G22
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = Fn11733(m, aZ, b9)
	a = m.M
	if ca != 0 {
		goto as
	}
	o = 0
	p = i
	q = 780
	w = c
	goto l
z:
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
	ag = af
	goto A
al:
	if aU <= k {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		ag = ae
		goto A
	}
	aX = aW
	af = ae
	goto z
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		r = i
		s = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a5 + 1
	r = i
	s = u
	goto k
aq:
	cg = m.G31
	ch = m.Env.PyObject_SetAttr(m, e, a2, cg)
	a = m.M
	a4 = ch
	goto ar
at:
	cm = m.G31
	if h == cm {
		goto E
	}
	cn = m.G30
	if h == cn {
		goto E
	}
	co = m.G5
	if h != co {
		goto au
	}
E:
	cp = m.G31
	bh = base.B2i32(h == cp)
av:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if bh != 0 {
		goto aw
	}
	bk = ac
ax:
	i = f
	k = a6
	ac = bk
	goto aj
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ba + 1
ay:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[189])))
	h = m.Env.PyObject_VectorcallMethod(m, cl, b+56, int32(-2147483647), l)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if h != 0 {
		goto at
	}
	bf = 0
	goto ap
au:
	bg = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bg {
		bh = bg
		goto av
	}
	v = h
	L = f
	N = 781
	O = c
	goto m
aw:
	bk = 1
	goto ax
}
func Fn12806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bd, b, be, G, H, Y, bf, bg, i, x, bh, bi, bj, y, Z int32
	var z, aa, bk, I, bl, q, ab, A, bm, bn, bo, ac, ad, ae, bp, bq int32
	var br, af, ag, e, bs, bt, J, K, ah, ai, aj, ak, o, r, al, am int32
	var B, an, ao, ap, aq, ar, as, at, bu, L, bv, s, au, av, bw, bx int32
	var by, aw, f, bz, ax, bA, ay, bB, bC, d, az, aA, aB, aC, bD, N int32
	var bE, t, aD, aE, bF, bG, bH, aF, j, bI, bJ, O, P, aG, aH, aI int32
	var aJ, p, k, aK, aL, bK, l, aM, c, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, bL, n, bM, bN, Q, bO, bP, bQ, R, bR, bS, bT, aV, bU, g int32
	var bV, bW, bX, bY, bZ, S, aW, aX, b0, T, aY, b1, b2, aZ, U, b3 int32
	var a0, a1, V, C, a2, W, D, u, a3, a4, a5, a6, v, a7, a8, a9 int32
	var E, ba, h, F, bb, bc, w int32
	var b4 int64
	_, _ = bj, bo
	X = 0
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	be = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == X {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 26381
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 122975
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, A+122397, b)
	a = m.M
a:
	ag = m.G1
	Fn12714(m, ag+26374, 446, ag+2921)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		w = h
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		w = h
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		w = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	w = h
	goto d
e:
	ba = m.G1
	Fn12714(m, ba+26374, E, ba+2921)
	a = m.M
	h = 0
	goto b
h:
	E = 449
	goto e
i:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = m.G43
	if bs == bt {
		goto J
	}
	o = 0
	r = e
	al = b + 68
	am = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	B = Fn12713(m, r, al, am)
	a = m.M
	if o == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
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
	if B == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	at = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[191])))
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[193])))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, L, bv)
	a = m.M
	if s == 0 {
		goto L
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		f = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	f = s
s:
	bz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[194])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ay == 0 {
		goto M
	}
	bB = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	d = bB
N:
	if d != 0 {
		goto O
	}
	az = 0
	W = az
	D = f
	u = az
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	if u == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	if W == 0 {
		goto l
	}
	v = W
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	a9 = m.G1
	Fn12714(m, a9+26374, 450, a9+2921)
	a = m.M
	h = 0
	goto b
Q:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto R
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ae, bq)
	a = m.M
	if br == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	af = Fn12720(m, I)
	a = m.M
	if af != 0 {
		e = af
		goto i
	}
	goto h
S:
	if i == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
m:
	aa = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[191])))
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[192])))
	bl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bk, I, bl)
	a = m.M
	if q == 0 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		e = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	e = q
	goto i
o:
	if l2 != 1 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	z = y
	goto m
p:
	bf = m.G1
	bg = Fn12760(m, l3, l1+l2<<2, b+64, b+60, l2, G, bf+26381)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg < 0 {
		goto S
	}
	if l2 != 0 {
		z = i
		goto m
	}
	if i != 0 {
		z = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 26381
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 122975
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, x+122397, b+32)
	a = m.M
	goto a
H:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto p
J:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
V:
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
W:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto v
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	o = K
	r = J
	al = b + 64
	am = 2
	goto K
L:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto w
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, av, bx)
	a = m.M
	if by != 0 {
		goto X
	}
	E = 450
	goto e
w:
	aw = Fn12720(m, L)
	a = m.M
	if aw != 0 {
		f = aw
		goto s
	}
	E = 450
	goto e
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
M:
	bC = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	d = bC
	goto N
O:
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
	aC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[191])))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[195])))
	bE = *(*int32)(unsafe.Add(a, uint32(N)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bD, N, bE)
	a = m.M
	if t == 0 {
		goto Y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		j = t
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aD + 1
	j = t
y:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G43
	if bI == bJ {
		goto Z
	}
	p = d
	k = 0
	aK = b + 68
	aL = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bK = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[196])))
	if l == 0 {
		W = p
		D = j
		u = k
		goto P
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
ab:
	c = m.Env.PyObject_Vectorcall(m, p, aK, aL, l)
	a = m.M
	if k == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if c != 0 {
		goto ac
	}
	E = 450
	goto e
Y:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ad
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, aE, bG)
	a = m.M
	if bH == 0 {
		v = d
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aF = Fn12720(m, N)
	a = m.M
	if aF == 0 {
		v = d
		goto u
	}
	j = aF
	goto y
Z:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
af:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	p = O
	k = P
	aK = b + 64
	aL = 2
	goto aa
ac:
	bL = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[197])))
	bM = m.G5
	if n != bM {
		goto ag
	}
	bN = m.G5
	if c != bN {
		goto f
	}
c:
	b0 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[198])))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		U = T
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[198])))
	U = b2
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	V = b3
	C = U
ah:
	if 1073741823 < V {
		h = C
		goto b
	}
	a2 = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = C
	goto b
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0 <= 1073741823 {
		goto ai
	}
	h = c
	goto b
E:
	aZ = m.G1
	Fn12714(m, aZ+26374, 451, aZ+2921)
	a = m.M
	U = 0
	goto D
f:
	g = m.Env.PyObject_RichCompare(m, c, n, int32(2))
	a = m.M
	if g == 0 {
		goto E
	}
	bV = m.G31
	if g == bV {
		goto F
	}
	bW = m.G30
	if g == bW {
		goto F
	}
	bX = m.G5
	if g != bX {
		goto aj
	}
F:
	bY = m.G31
	S = base.B2i32(g == bY)
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if S < 0 {
		goto E
	}
	if S == 0 {
		goto g
	}
	goto c
ag:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = m.G35
	if Q == bO {
		goto f
	}
	bP = m.G36
	if Q != bP {
		goto al
	}
	if c == n {
		goto c
	}
	goto f
al:
	bQ = m.G37
	if Q != bQ {
		goto f
	}
	if c == n {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if R != bR {
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bS != bT {
		goto g
	}
	if R == 1 {
		goto c
	}
	aV = 16
	bU = m.Env.Memcmp(m, c+aV, n+aV, R)
	a = m.M
	if bU == 0 {
		goto c
	}
	goto g
aj:
	bZ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	S = bZ
	goto ak
ai:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	V = a1
	C = c
	goto ah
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
	b3 = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[199])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 122975
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+122397, b)
	a = m.M
b:
	bi = m.G1
	Fn13806(m, bi+108550, 854, bi+2690)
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
	bx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[201])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[202])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[203])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[201])))
	O = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[202])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[204])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[205])))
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
	Fn13806(m, bf+108550, e, bf+2690)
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
	W = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[200])))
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
	bm = Fn14062(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, bl+109232, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 122975
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+122397, b+32)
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
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[206])))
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
