//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p71"
	"unsafe"
)

func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b9, b, au, C, av, P, aw, Q, ax, R, ay, S, ca, cb, T int32
	var az, U, aA, V, aB, D, cc, cd, ce, W, cf, cg, aC, aD, X, Y int32
	var ch, Z, aa, o, p, ci, cj, ck, cl, aE, cm, u, cn, f, c, d int32
	var aF, ab, co, cp, cq, cr, aG, g, cs, ct, cu, cv, cw, ac, aH, aI int32
	var aJ, E, aK, ad, cx, cy, cz, aL, aM, aN, cA, v, cB, aO, ae, cC int32
	var cD, cE, cF, aP, h, cG, cH, cI, cJ, cK, af, aQ, aR, aS, F, aT int32
	var ag, cL, cM, cN, aU, aV, aW, cO, w, cP, aX, ah, cQ, cR, cS, cT int32
	var aY, i, cU, cV, cW, cX, cY, ai, aZ, a0, a1, G, a2, aj, cZ, c0 int32
	var c1, a3, a4, a5, c2, x, c3, a6, ak, c4, c5, c6, c7, a7, j, c8 int32
	var c9, da, db, dc, al, a8, a9, ba, H, bb, am, dd, de, df, bc, bd int32
	var be, dg, dh, bf, bg, an, di, dj, dk, bh, bi, bj, dl, dm, bk, bl int32
	var dn, do, l, bm, I, bn, dp, ao, dq, bo, dr, ds, dt, du, q, ap int32
	var dv, dw, y, bp, bq, br, bs, bt, bu, dx, r, bv, dy, dz, bw, bx int32
	var by, bz, dA, dB, bA, dC, dD, bB, bC, dE, dF, bD, bE, bF, dG, dH int32
	var bG, dI, s, bH, dJ, dK, bI, bJ, bK, dL, aq, dM, bL, dN, dO, dP int32
	var dQ, t, dR, dS, z, bM, bN, bO, bP, bQ, bR, bS, bT, bU, ar, as int32
	var e, bV, J, k, bW, bX, n, bY, bZ, b0, b1, A, K, dT, dU, dV int32
	var L, b2, b3, N, b4, b5, O, b6, b7, b8, B int32
	var dW, dX int64
	_, _ = ce, dV
	at = 0
	b9 = m.G0
	b = b9 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	dW = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dX
	if l3 == at {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto u
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 106159
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 30796
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, D+124823, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		goto l
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	b8 = m.G1
	Fn389(m, b8+106140, 4030, b8+2451)
	a = m.M
	B = 0
f:
	m.G0 = b + 112
	return B
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 106159
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 30796
	dT = m.G10
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, K+124823, b+32)
	a = m.M
	goto d
ab:
	A = p + 2
	goto c
ac:
	A = p + 3
	goto c
ad:
	A = l2 + Y
	goto c
g:
	cm = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[2])))
	cn = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u != cn {
		goto ae
	}
	aF = m.G5
	if c != aF {
		goto h
	}
	E = aF
n:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	ad = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aL = m.Env.PyObject_VectorcallMethod(m, cz, b+80, int32(-2147483643), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if aL != 0 {
		k = aL
		goto b
	}
	e = 4032
a:
	bV = m.G1
	Fn389(m, bV+106140, e, bV+2451)
	a = m.M
	J = 0
y:
	if d == 0 {
		n = J
		goto o
	}
	k = J
b:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		n = k
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		n = k
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = k
o:
	if c == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if f == 0 {
		B = n
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		B = n
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		B = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	B = n
	goto f
z:
	aC = 3
	aD = l2 & aC
	if aD == aC {
		aa = l2
		goto ag
	}
	X = b + 64 + l2<<2
	Y = 0
ah:
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if ch == 0 {
		goto ad
	}
	Z = Y + 1
	if aD^Z != 3 {
		X = X + 4
		Y = Z
		goto ah
	}
	aa = l2 + Z
ag:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 64 + aa<<2
	p = aa
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if ci == 0 {
		A = p
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cj != 0 {
		goto aj
	}
	A = p + 1
	goto c
Y:
	W = 0
	cf = m.G1
	cg = Fn526(m, l3, av, b+80, W, b+64, l2, C, cf+106159, W)
	a = m.M
	if cg < W {
		goto d
	}
	goto z
u:
	if l2 != 3 {
		goto aa
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto g
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ay + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = 0
	ca = m.G1
	cb = Fn526(m, l3, av, b+80, S, b+64, l2, C, ca+106159, S)
	a = m.M
	if cb < S {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto z
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto v
Z:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto w
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ck == 0 {
		goto ab
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cl == 0 {
		goto ac
	}
	aE = p + 4
	if aE != 3 {
		o = o + 16
		p = aE
		goto ai
	}
	goto g
aq:
	cA = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[6])))
	cB = m.G5
	if v != cB {
		goto ar
	}
	aO = m.G5
	if c != aO {
		goto i
	}
	F = aO
q:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	ag = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aU = m.Env.PyObject_VectorcallMethod(m, cN, b+80, int32(-2147483643), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if aU != 0 {
		k = aU
		goto b
	}
	e = 4034
	goto a
B:
	if aJ == 0 {
		goto aq
	}
	E = c
	goto n
h:
	aG = 4031
	g = m.Env.PyObject_RichCompare(m, c, u, int32(2))
	a = m.M
	if g == 0 {
		e = aG
		goto a
	}
	cs = m.G31
	if g == cs {
		goto C
	}
	ct = m.G30
	if g == ct {
		goto C
	}
	cu = m.G5
	if g != cu {
		goto at
	}
C:
	cv = m.G31
	ac = base.B2i32(g == cv)
au:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if ac < 0 {
		e = aG
		goto a
	}
	aJ = ac
	goto B
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G35
	if ab == co {
		goto h
	}
	cp = m.G36
	if ab != cp {
		goto av
	}
	if c == u {
		E = c
		goto n
	}
	goto h
av:
	cq = m.G17
	if ab != cq {
		goto h
	}
	if c == u {
		E = c
		goto n
	}
	cr = m.Env.PyUnicode_Equal(m, c, u)
	a = m.M
	aJ = base.B2i32(cr != 0)
	goto B
at:
	cw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ac = cw
	goto au
aw:
	cO = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[9])))
	cP = m.G5
	if w != cP {
		goto ax
	}
	aX = m.G5
	if c != aX {
		goto j
	}
	G = aX
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	aj = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	a3 = m.Env.PyObject_VectorcallMethod(m, c1, b+80, int32(-2147483643), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if a3 != 0 {
		k = a3
		goto b
	}
	e = 4036
	goto a
F:
	if aS == 0 {
		goto aw
	}
	F = c
	goto q
i:
	aP = 4033
	h = m.Env.PyObject_RichCompare(m, c, v, int32(2))
	a = m.M
	if h == 0 {
		e = aP
		goto a
	}
	cG = m.G31
	if h == cG {
		goto G
	}
	cH = m.G30
	if h == cH {
		goto G
	}
	cI = m.G5
	if h != cI {
		goto az
	}
G:
	cJ = m.G31
	af = base.B2i32(h == cJ)
aA:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto H
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if af < 0 {
		e = aP
		goto a
	}
	aS = af
	goto F
ar:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = m.G35
	if ae == cC {
		goto i
	}
	cD = m.G36
	if ae != cD {
		goto aB
	}
	if c == v {
		F = c
		goto q
	}
	goto i
aB:
	cE = m.G17
	if ae != cE {
		goto i
	}
	if c == v {
		F = c
		goto q
	}
	cF = m.Env.PyUnicode_Equal(m, c, v)
	a = m.M
	aS = base.B2i32(cF != 0)
	goto F
az:
	cK = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	af = cK
	goto aA
aC:
	c2 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[10])))
	c3 = m.G5
	if x != c3 {
		goto aD
	}
	a6 = m.G5
	if c != a6 {
		goto k
	}
	H = a6
s:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bb + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	am = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = de
	df = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bc = m.Env.PyObject_VectorcallMethod(m, df, b+80, int32(-2147483643), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if bc != 0 {
		k = bc
		goto b
	}
	e = 4038
	goto a
J:
	if a1 == 0 {
		goto aC
	}
	G = c
	goto r
j:
	aY = 4035
	i = m.Env.PyObject_RichCompare(m, c, w, int32(2))
	a = m.M
	if i == 0 {
		e = aY
		goto a
	}
	cU = m.G31
	if i == cU {
		goto K
	}
	cV = m.G30
	if i == cV {
		goto K
	}
	cW = m.G5
	if i != cW {
		goto aF
	}
K:
	cX = m.G31
	ai = base.B2i32(i == cX)
aG:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto L
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if ai < 0 {
		e = aY
		goto a
	}
	a1 = ai
	goto J
ax:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G35
	if ah == cQ {
		goto j
	}
	cR = m.G36
	if ah != cR {
		goto aH
	}
	if c == w {
		G = c
		goto r
	}
	goto j
aH:
	cS = m.G17
	if ah != cS {
		goto j
	}
	if c == w {
		G = c
		goto r
	}
	cT = m.Env.PyUnicode_Equal(m, c, w)
	a = m.M
	a1 = base.B2i32(cT != 0)
	goto J
aF:
	cY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ai = cY
	goto aG
aI:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[11])))
	bf = Fn757(m, c, dh)
	a = m.M
	if 0 <= bf {
		goto aJ
	}
	e = 4039
	goto a
M:
	if ba == 0 {
		goto aI
	}
	H = c
	goto s
k:
	a7 = 4037
	j = m.Env.PyObject_RichCompare(m, c, x, int32(2))
	a = m.M
	if j == 0 {
		e = a7
		goto a
	}
	c8 = m.G31
	if j == c8 {
		goto N
	}
	c9 = m.G30
	if j == c9 {
		goto N
	}
	da = m.G5
	if j != da {
		goto aK
	}
N:
	db = m.G31
	al = base.B2i32(j == db)
aL:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto O
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if al < 0 {
		e = a7
		goto a
	}
	ba = al
	goto M
aD:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = m.G35
	if ak == c4 {
		goto k
	}
	c5 = m.G36
	if ak != c5 {
		goto aM
	}
	if c == x {
		H = c
		goto s
	}
	goto k
aM:
	c6 = m.G17
	if ak != c6 {
		goto k
	}
	if c == x {
		H = c
		goto s
	}
	c7 = m.Env.PyUnicode_Equal(m, c, x)
	a = m.M
	ba = base.B2i32(c7 != 0)
	goto M
aK:
	dc = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	al = dc
	goto aL
aJ:
	if bf == 0 {
		goto aN
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	an = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bh = m.Env.PyObject_VectorcallMethod(m, dk, b+80, int32(-2147483643), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto P
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if bh != 0 {
		k = bh
		goto b
	}
	e = 4040
	goto a
aN:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[12])))
	bk = Fn757(m, c, dm)
	a = m.M
	if !(0 <= bk) {
		e = 4041
		goto a
	}
	if bk == 0 {
		goto aP
	}
	bl = 4042
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[13])))
	l = Fn383(m, do)
	a = m.M
	if l == 0 {
		e = bl
		goto a
	}
	bm = m.Env.PySequence_Contains(m, l, f)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if bm < 0 {
		goto aQ
	}
	if 1073741823 < I {
		goto Q
	}
	bn = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if bm != 0 {
		goto aR
	}
	dp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[14])))
	dq = m.G5
	if ao == dq {
		goto aS
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	ds = m.G17
	if bo == ds {
		goto R
	}
	if dr&268435456 == 0 {
		goto R
	}
aS:
	dt = m.Env.PyNumber_Remainder(m, ao, f)
	a = m.M
	q = dt
aT:
	ap = 4045
	if q == 0 {
		e = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	y = Fn400(m, dw, b+84, -2147483647)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto S
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if y == 0 {
		e = ap
		goto a
	}
	br = 0
	Fn402(m, y, br, br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		e = ap
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	bu = 4045
	if bt == 0 {
		ar = y
		as = bu
		goto t
	}
	e = bu
	goto a
t:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto a
aQ:
	if 1073741823 < I {
		e = bl
		goto a
	}
	bT = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	bU = 4042
	if bT != 0 {
		e = bU
		goto a
	}
	ar = l
	as = bU
	goto t
aP:
	bz = 4047
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[15])))
	bA = Fn757(m, c, dB)
	a = m.M
	if bA < 0 {
		e = bz
		goto a
	}
	if bA != 0 {
		goto aU
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[16])))
	bB = Fn757(m, c, dD)
	a = m.M
	if bB < 0 {
		e = bz
		goto a
	}
	if bB == 0 {
		goto aV
	}
aU:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bD = m.Env.PyObject_VectorcallMethod(m, dF, b+80, int32(-2147483645), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto T
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	if bD != 0 {
		k = bD
		goto b
	}
	e = 4048
	goto a
aR:
	dx = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[18])))
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bv + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	bw = m.Env.PyObject_VectorcallMethod(m, dz, b+80, int32(-2147483644), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto U
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bw != 0 {
		J = bw
		goto y
	}
	e = 4046
	goto a
R:
	du = m.Env.PyUnicode_Format(m, ao, f)
	a = m.M
	q = du
	goto aT
aV:
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[20])))
	bG = Fn757(m, c, dH)
	a = m.M
	if !(0 <= bG) {
		e = 4049
		goto a
	}
	if bG == 0 {
		goto aY
	}
	dI = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[18])))
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bH + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bI = m.Env.PyObject_VectorcallMethod(m, dK, b+80, int32(-2147483644), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if bI != 0 {
		J = bI
		goto y
	}
	e = 4050
	goto a
aY:
	dL = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[21])))
	dM = m.G5
	if aq == dM {
		goto a0
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bL)+84))
	dO = m.G17
	if bL == dO {
		goto W
	}
	if dN&268435456 == 0 {
		goto W
	}
a0:
	dP = m.Env.PyNumber_Remainder(m, aq, c)
	a = m.M
	t = dP
a1:
	if t != 0 {
		goto a2
	}
	e = 4053
	goto a
W:
	dQ = m.Env.PyUnicode_Format(m, aq, c)
	a = m.M
	t = dQ
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	dR = m.G4
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	z = Fn400(m, dS, b+84, -2147483647)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto X
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	bO = 4052
	if z == 0 {
		e = bO
		goto a
	}
	bP = 0
	Fn402(m, z, bP, bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		e = bO
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	bS = 4052
	if bR == 0 {
		ar = z
		as = bS
		goto t
	}
	e = bS
	goto a
}
func Fn1991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, c8, b, c9, aI, aJ, a9, da, db, p, ah, dc, dd, de, ai, ba int32
	var d, q, df, dg, dh, di, v, aj, dj, dk, dl, bb, bc, bd, be, bf int32
	var ak, dm, dn, do, bg, dp, bh, dq, dr, w, bi, bj, ds, bk, dt, bl int32
	var du, bm, dv, dw, l, aK, al, dx, bn, dy, bo, dz, dA, h, bp, bq int32
	var aL, dB, br, bs, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, am int32
	var dN, aM, an, bt, j, bu, dO, dP, dQ, bv, A, bw, bx, dR, dS, dT int32
	var B, dU, by, bz, bA, ao, C, bB, bC, bD, D, dV, dW, c, bE, bF int32
	var bG, dX, aN, dY, E, bH, bI, dZ, d0, d1, bJ, r, bK, bL, bM, bN int32
	var d2, aO, d3, F, bO, bP, d4, d5, d6, aP, d7, bQ, d8, bR, d9, ea int32
	var x, eb, bS, ec, bT, ed, ee, i, bU, aQ, bV, bW, aR, ef, bX, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, ap, bY, bZ, aS, er, es int32
	var y, b0, b1, et, b2, eu, b3, ev, ew, b4, b5, b6, b7, b8, ex, ey int32
	var G, H, I, aT, b9, ca, aU, ez, eA, J, cb, cc, aq, K, cd, ce int32
	var ar, eB, eC, aV, L, cf, cg, aW, aX, aY, ch, ci, n, as, at, eD int32
	var k, cj, ck, aZ, cl, cm, cn, eE, eF, eG, eH, co, cp, cq, cr, cs int32
	var ct, eI, eJ, eK, eL, N, eM, O, a0, cu, cv, eN, cw, eO, cx, eP int32
	var eQ, o, a1, P, eR, au, eS, eT, eU, cy, z, cz, cA, eV, eW, Q int32
	var cB, cC, eX, eY, eZ, R, av, cD, cE, cF, cG, cH, aw, S, cI, cJ int32
	var a2, cK, cL, ax, ay, az, cM, cN, cO, cP, cQ, cR, T, U, V, cS int32
	var cT, e, f, g, a3, a4, a5, a6, W, X, Y, Z, aa, aA, cU, cV int32
	var aB, aC, aD, aE, aF, cW, cX, ab, ac, s, aG, cY, cZ, c0, a7, ad int32
	var ae, af, c1, c2, t, u, c3, c4, aH, c5, c6, c7, ag int32
	var e0 int64
	_, _ = de, dl
	a8 = 0
	c8 = m.G0
	b = c8 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	c9 = m.G1
	e0 = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e0
	if l3 == a8 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto b
	}
	if aI == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 111274
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 125401
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, aj+124823, b)
	a = m.M
b:
	c7 = m.G1
	Fn1884(m, c7+110886, 40, c7+1201)
	a = m.M
	ag = 0
d:
	m.G0 = b + 80
	return ag
e:
	if t == 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto i
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH == 0 {
		ag = u
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c5 {
		ag = u
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c6
	if c6 != 0 {
		ag = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ag = u
	goto d
j:
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c1 {
		t = ad
		u = af
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c2
	if c2 != 0 {
		t = ad
		u = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	t = ad
	u = af
	goto e
f:
	if s == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	c0 = m.G1
	Fn1884(m, c0+110886, aG, c0+1201)
	a = m.M
	a7 = 0
	if ac == a7 {
		t = ab
		u = a7
		goto e
	}
	ad = ab
	ae = ac
	af = a7
	goto j
x:
	cW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cW {
		ab = aB
		ac = aC
		s = aE
		aG = aF
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cX
	if cX != 0 {
		ab = aB
		ac = aC
		s = aE
		aG = aF
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ab = aB
	ac = aC
	s = aE
	aG = aF
	goto f
g:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	if Y == 0 {
		ab = W
		ac = X
		s = Z
		aG = aa
		goto f
	}
	aB = W
	aC = X
	aD = Y
	aE = Z
	aF = aa
	goto x
m:
	W = a3
	X = a4
	Y = 0
	Z = a5
	aa = a6
	goto g
a:
	a3 = e
	a4 = f
	a5 = 0
	a6 = g
	goto m
n:
	cS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cS {
		e = q
		f = T
		g = V
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cT
	if cT != 0 {
		e = q
		f = T
		g = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = q
	f = T
	g = V
	goto a
y:
	do = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[24])))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bh == 0 {
		goto ad
	}
	dq = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, d, bg)
	a = m.M
	w = dq
ae:
	if w != 0 {
		goto af
	}
	e = q
	f = 0
	g = 44
	goto a
ag:
	bd = m.Env.PyObject_IsInstance(m, d, v)
	a = m.M
	if bd != -1 {
		goto ah
	}
	T = 0
	U = v
	V = 43
	goto n
ai:
	if p == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
o:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[23])))
	if dg == q {
		goto y
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[29])))
	v = Fn1876(m, di)
	a = m.M
	if v != 0 {
		goto ag
	}
	e = q
	f = 0
	g = 43
	goto a
v:
	if l2 != 1 {
		goto ac
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ba + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	d = ai
	goto o
w:
	da = m.G1
	db = Fn1985(m, l3, l1+l2<<2, b+64, b+52, l2, aI, da+111274)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if db < 0 {
		goto ai
	}
	if l2 != 0 {
		d = p
		goto o
	}
	if p != 0 {
		d = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 111274
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 125401
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ah+124823, b+32)
	a = m.M
	goto b
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a9 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a9 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	goto w
ah:
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if bd != 0 {
		goto y
	}
	ak = 0
	dm = m.G23
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	Fn1918(m, dn, ak, ak)
	a = m.M
	e = ak
	f = ak
	g = 43
	goto a
ad:
	dr = m.Env.PyObject_GetAttr(m, d, bg)
	a = m.M
	w = dr
	goto ae
af:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	ds = m.G5
	if w == ds {
		goto al
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	dt = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[30])))
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bm == bk {
		goto am
	}
	dv = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	l = dv
an:
	aK = 46
	al = 0
	if l == al {
		H = al
		I = aK
		goto c
	}
	dx = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[31])))
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bo == 0 {
		goto ao
	}
	dz = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, l, bn)
	a = m.M
	h = dz
ap:
	if h == 0 {
		cN = l
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dB = m.G17
	if aL != dB {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if br <= 1073741823 {
		goto ar
	}
	j = h
p:
	bu = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A = Fn1992(m, b+64, dQ+30, bv<<25>>31+int32(uint32(bv)>>2)&7)
	a = m.M
	if A == 0 {
		cN = j
		goto B
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	dS = m.G6
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	B = Fn1883(m, dT, b+60, -2147483647)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1866(m, dU)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	ao = 45
	if B == 0 {
		H = by
		I = ao
		goto c
	}
	C = 0
	Fn1918(m, B, C, C)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		H = C
		I = ao
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		H = C
		I = ao
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = 0
	f = C
	g = ao
	goto a
F:
	W = cO
	X = cP
	Y = cQ
	Z = 0
	aa = cR
	goto g
B:
	cO = 0
	cP = al
	cQ = cN
	cR = aK
	goto F
h:
	cM = 0
	W = cM
	X = ax
	Y = cM
	Z = ay
	aa = az
	goto g
G:
	ax = c
	ay = D
	az = 50
	goto h
q:
	cK = m.G1
	Fn1884(m, cK+110886, a2, cK+1201)
	a = m.M
	cL = 0
	ad = cL
	ae = c
	af = cL
	goto j
r:
	a2 = 51
	goto q
H:
	eB = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eC = m.G43
	if eB == eC {
		goto as
	}
	n = 0
	as = b + 68
	at = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	eD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn1883(m, eD, as, at)
	a = m.M
	if n == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto t
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cl {
		goto I
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cm
	if cm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
I:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	if k == cn {
		goto r
	}
	eE = m.G31
	if k == eE {
		goto J
	}
	eF = m.G30
	if k == eF {
		goto J
	}
	eG = m.G5
	if k != eG {
		goto at
	}
J:
	eH = m.G31
	cp = base.B2i32(k == eH)
au:
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto K
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	if cp == cs {
		goto av
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ
	eK = m.G10
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	N = Fn1883(m, eL, b+68, -2147483647)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1866(m, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ct
	if N != 0 {
		goto aw
	}
	a2 = 52
	goto q
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b9 {
		goto L
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ca
	if ca != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
L:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	J = Fn1883(m, eA, b+68, -2147483647)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto M
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	if cc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	aq = 64
	if J == 0 {
		e = aU
		f = c
		g = aq
		goto a
	}
	K = 0
	Fn1918(m, J, K, K)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cd {
		e = K
		f = c
		g = aq
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ce
	if ce != 0 {
		e = K
		f = c
		g = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e = K
	f = c
	g = aq
	goto a
c:
	e = 0
	f = H
	g = I
	goto a
al:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + 1
ay:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483647), D)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if c != 0 {
		goto az
	}
	ax = 0
	ay = D
	az = 49
	goto h
am:
	dw = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	l = dw
	goto an
ao:
	dA = m.Env.PyObject_GetAttr(m, l, bn)
	a = m.M
	h = dA
	goto ap
O:
	if 1073741823 < aM {
		j = an
		goto p
	}
	bt = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		j = an
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = an
	goto p
aq:
	dC = m.G36
	if aL != dC {
		goto aA
	}
	dD = m.G36
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
	dF = m.T0[dE].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	am = dF
P:
	if am == 0 {
		ax = al
		ay = h
		az = aK
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = dN
	an = am
	goto O
ar:
	bs = br + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	aM = bs
	an = h
	goto O
aA:
	dG = m.G35
	if aL == dG {
		dH = m.G35
		dI = *(*int32)(unsafe.Add(a, uint32(dH)+44))
		dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		am = dJ
		goto P
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[35])))
	dM = m.Env.PyObject_Format(m, h, dL)
	a = m.M
	am = dM
	goto P
az:
	bG = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[26])))
	aN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[27])))
	dY = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aN, dY)
	a = m.M
	if E == 0 {
		goto aB
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		r = E
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bH + 1
	r = E
Q:
	bK = m.Env.PyObject_IsInstance(m, c, r)
	a = m.M
	if bK != -1 {
		goto aC
	}
	T = c
	U = r
	V = 50
	goto n
aB:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aD
	}
	dZ = m.G11
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bI, d0)
	a = m.M
	if d1 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bJ = Fn1887(m, aN)
	a = m.M
	if bJ == 0 {
		goto G
	}
	r = bJ
	goto Q
aC:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	if bK != 0 {
		goto aE
	}
	bN = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[26])))
	aO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[36])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aO, d3)
	a = m.M
	if F == 0 {
		goto aF
	}
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bO + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	ar = F
	goto H
aE:
	if c != d {
		goto aH
	}
	d7 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[30])))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bR == 0 {
		goto aI
	}
	d9 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	x = d9
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if x != 0 {
		goto aK
	}
	a2 = 65
	goto q
aF:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto S
	}
	d4 = m.G11
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bP, d5)
	a = m.M
	if d6 != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto r
S:
	aP = Fn1887(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	if aP != 0 {
		ar = aP
		goto H
	}
	goto r
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[37])))
	G = Fn1993(m, b+76, ey)
	a = m.M
	if G != 0 {
		goto ax
	}
	H = c
	I = bU
	goto c
aH:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aM:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, es, b+64, int32(-2147483647), aS)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto V
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if y != 0 {
		goto aN
	}
	e = aS
	f = c
	g = 70
	goto a
aI:
	ea = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	x = ea
	goto aJ
aK:
	eb = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[31])))
	ec = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bT == 0 {
		goto aO
	}
	ed = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, x, bS)
	a = m.M
	i = ed
aP:
	bU = 65
	if i == 0 {
		ax = c
		ay = D
		az = bU
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bV {
		goto W
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bW
	if bW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ef = m.G17
	if aR != ef {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bX + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto T
aO:
	ee = m.Env.PyObject_GetAttr(m, x, bS)
	a = m.M
	i = ee
	goto aP
aQ:
	eg = m.G36
	if aR != eg {
		goto aS
	}
	eh = m.G36
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+44))
	ej = m.T0[ei].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ap = ej
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	if ap != 0 {
		goto T
	}
	bY = 0
	aB = bY
	aC = c
	aD = i
	aE = bY
	aF = 65
	goto x
aS:
	ek = m.G35
	if aR == ek {
		el = m.G35
		em = *(*int32)(unsafe.Add(a, uint32(el)+44))
		en = m.T0[em].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ap = en
		goto X
	}
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[35])))
	eq = m.Env.PyObject_Format(m, i, ep)
	a = m.M
	ap = eq
	goto X
aN:
	et = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[24])))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eu)+76))
	if b3 == 0 {
		goto aT
	}
	ev = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, d, b2, c)
	a = m.M
	b4 = ev
aU:
	b5 = 0
	if b5 <= b4 {
		goto aV
	}
	W = y
	X = c
	Y = 0
	Z = b5
	aa = 71
	goto g
aT:
	ew = m.Env.PyObject_SetAttr(m, d, b2, c)
	a = m.M
	b4 = ew
	goto aU
aV:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b6 + 1
aW:
	ad = y
	ae = c
	af = y
	goto j
as:
	aV = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cf + 1
aX:
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cg {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cg + 1
aY:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aX = 2
	aY = b + 64
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ch {
		n = L
		as = aY
		at = aX
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ci
	if ci != 0 {
		n = L
		as = aY
		at = aX
		goto s
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	n = L
	as = aY
	at = aX
	goto s
at:
	co = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= co {
		cp = co
		goto au
	}
	T = c
	U = k
	V = 51
	goto n
av:
	eN = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[30])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cx == 0 {
		goto aZ
	}
	eP = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, cw)
	a = m.M
	o = eP
a0:
	a1 = 60
	P = 0
	if o == P {
		e = P
		f = c
		g = a1
		goto a
	}
	eR = m.G1
	au = m.Env.PyObject_Repr(m, o)
	a = m.M
	if au == 0 {
		a3 = P
		a4 = c
		a5 = o
		a6 = a1
		goto m
	}
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[35])))
	eT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eU = m.G17
	if eT == eU {
		z = au
		goto a1
	}
	cy = Fn1994(m, au, eS)
	a = m.M
	if cy == 0 {
		a3 = P
		a4 = c
		a5 = o
		a6 = a1
		goto m
	}
	z = cy
a1:
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[38])))
	Q = m.Env.PyUnicode_Concat(m, eW, z)
	a = m.M
	if Q != 0 {
		goto a2
	}
	cO = P
	cP = c
	cQ = z
	cR = 59
	goto F
aw:
	O = 0
	Fn1918(m, N, O, O)
	a = m.M
	a0 = 52
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		e = O
		f = c
		g = a0
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cv
	if cv != 0 {
		e = O
		f = c
		g = a0
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	e = O
	f = c
	g = a0
	goto a
aZ:
	eQ = m.Env.PyObject_GetAttr(m, c, cw)
	a = m.M
	o = eQ
	goto a0
a2:
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	eX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eX
	eY = m.G10
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	R = Fn1883(m, eZ, b+68, -2147483647)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == 0 {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cD {
		goto u
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cE
	if cE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	aw = 58
	if R == 0 {
		e = cF
		f = c
		g = aw
		goto a
	}
	S = 0
	Fn1918(m, R, S, S)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		e = S
		f = c
		g = aw
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		e = S
		f = c
		g = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	e = S
	f = c
	g = aw
	goto a
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dp, b, dq, ay, az, ba, dr, ds, G, aA, bb, aB, bc, H, dt int32
	var bd, be, du, dv, dw, bf, bg, aC, bh, af, aD, S, T, aE, bi, dx int32
	var bj, bk, dy, aF, dz, U, bl, bm, dA, dB, dC, dD, dE, bn, l, dF int32
	var dG, ag, aG, bo, bp, bq, br, bs, V, bt, bu, bv, dH, ah, bw, bx int32
	var by, bz, bA, d, dI, dJ, bB, dK, bC, dL, dM, dN, dO, dP, bD, bE int32
	var bF, dQ, dR, n, aH, aI, dS, dT, q, dU, dV, aJ, aK, bG, bH, bI int32
	var bJ, W, bK, aL, bL, I, bM, bN, ai, dW, dX, J, bO, bP, dY, dZ int32
	var K, aM, bQ, bR, d0, d1, aj, aN, bS, bT, bU, bV, X, bW, aO, bX int32
	var L, bY, bZ, b0, b1, b2, b3, ak, b4, b5, c, N, d2, aP, v, d3 int32
	var b6, aQ, b7, aR, b8, d4, al, w, x, b9, d5, aS, d6, Y, ca, cb int32
	var d7, d8, d9, cc, aT, cd, o, ce, cf, cg, ch, ea, eb, ec, ed, r int32
	var ci, cj, ck, am, aU, cl, cm, cn, co, cp, cq, aV, y, ee, ef, eg int32
	var eh, ei, cr, aW, an, ej, f, cs, aX, ek, ct, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ao, z, ew, ex, Z, cu, cv, ey, ez, aY int32
	var aZ, cw, cx, cy, cz, aa, a0, cA, cB, e, cC, cD, cE, cF, a1, eA int32
	var cG, eB, cH, eC, eD, s, a2, eE, eF, O, cI, eG, cJ, cK, cL, cM int32
	var eH, cN, eI, cO, eJ, eK, a3, a4, cP, cQ, a5, cR, cS, a6, cT, cU int32
	var cV, cW, cX, ab, ac, ad, cY, A, B, C, D, E, ap, cZ, c0, a7 int32
	var aq, c1, P, Q, R, ar, t, g, h, u, F, i, j, as, c2, c3 int32
	var c4, c5, at, c6, c7, c8, c9, da, db, dc, dd, de, a8, au, av, aw int32
	var df, dg, dh, di, dj, p, k, dk, dl, ax, dm, dn, do, ae int32
	var eL int64
	_ = dw
	a9 = 0
	dp = m.G0
	b = dp - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	dq = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(dq)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eL
	if l3 == a9 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay <= -1 {
		goto c
	}
	if ay == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 87177
	dt = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dt
	if -1 < l2 {
		goto af
	}
	bd = H + 7330
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	if -1 < l2 {
		goto ah
	}
	be = H + 30796
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, H+124823, b)
	a = m.M
c:
	do = m.G1
	Fn2025(m, do+87154, 195, do+2220)
	a = m.M
	ae = 0
e:
	m.G0 = b + 48
	return ae
v:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bi + 1
aj:
	dx = m.G5
	if T != dx {
		c = T
		goto w
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[40])))
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[41])))
	dz = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aF, dz)
	a = m.M
	if U == bj {
		goto ak
	}
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bl {
		l = U
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bl + 1
	l = U
x:
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dG = m.G43
	if dF == dG {
		goto al
	}
	bs = b + 28
	V = l
	bt = 0
	bu = -2147483648
am:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	dH = Fn2028(m, V, bs, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ah == bv {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bx
	if bx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto y
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dI = m.G5
	if d != 0 {
		goto an
	}
	P = dI
	Q = by
	R = 197
d:
	ar = 0
	t = P
	g = ar
	h = ar
	u = Q
	F = R
	i = ar
	j = ar
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if as == 0 {
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c2 {
		goto i
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c3
	if c3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if at == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c6 {
		goto k
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c7
	if c7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto l
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		goto m
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = db
	if db != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dc {
		goto n
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dd
	if dd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	de = m.G1
	Fn2025(m, de+87154, F, de+2220)
	a = m.M
	a8 = 0
	if u == a8 {
		p = t
		k = a8
		goto b
	}
	au = t
	av = a8
	aw = u
ao:
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		p = au
		k = av
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg
	if dg != 0 {
		p = au
		k = av
		goto b
	}
	dh = au
	di = av
	dj = aw
ap:
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	p = dh
	k = di
b:
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dk {
		goto z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dl
	if dl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ax == 0 {
		ae = k
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dm {
		ae = k
		goto e
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dn
	if dn != 0 {
		ae = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ae = k
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	T = S
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
	S = af
	goto f
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741824 <= bh {
		S = aC
		goto f
	}
	af = aC
	aD = bh
	goto o
ar:
	if G == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
t:
	switch l2 {
	case 0:
		goto as
	case 1:
		goto aq
	default:
		goto ae
	}
u:
	dr = m.G1
	ds = Fn2136(m, l3, l1+l2<<2, b+24, b+20, l2, ay, dr+87177)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ds < 0 {
		goto ar
	}
	if G != 0 {
		T = G
		goto v
	}
	aA = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bb < 1073741824 {
		af = aA
		aD = bb
		goto o
	}
	S = aA
	goto f
ad:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	goto u
as:
	aB = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bc < 1073741824 {
		af = aB
		aD = bc
		goto o
	}
	S = aB
	goto f
af:
	bd = H + 6360
	goto ag
ah:
	be = H + 125401
	goto ai
A:
	P = c1
	Q = 0
	R = 197
	goto d
p:
	aq = 0
	t = d
	g = aq
	h = aq
	u = a7
	F = 201
	i = aq
	j = aq
	goto a
w:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aP = d2
au:
	v = *(*int32)(unsafe.Add(a, uint32(aP)))
	if v == 0 {
		goto av
	}
	d3 = m.G5
	if v != d3 {
		goto aw
	}
av:
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if b6 != 0 {
		aP = b6
		goto au
	}
	aQ = 0
	al = aQ
	w = aQ
	x = aQ
ax:
	b9 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[40])))
	aS = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[42])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aS, d6)
	a = m.M
	if Y == 0 {
		goto ay
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	o = Y
aA:
	ce = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(ce)+56))
	if cg == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch == 0 {
		goto B
	}
	ea = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	r = ea
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if r != 0 {
		goto aB
	}
	aV = o
D:
	Fn2009(m, aV)
	a = m.M
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	ee = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2009(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	ef = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2009(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	eg = m.G54
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = Fn2024(m, N, eh)
	a = m.M
	if ei != 0 {
		goto aC
	}
	cr = 0
	ab = cr
	ac = cr
	ad = 208
g:
	cY = 0
	A = ab
	B = ac
	C = cY
	D = ad
	E = cY
q:
	Fn2027(m, N, w, al, x)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ap == 0 {
		t = c
		g = A
		h = B
		u = C
		F = D
		i = y
		j = E
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cZ {
		t = c
		g = A
		h = B
		u = C
		F = D
		i = y
		j = E
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c0
	if c0 != 0 {
		t = c
		g = A
		h = B
		u = C
		F = D
		i = y
		j = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	t = c
	g = A
	h = B
	u = C
	F = D
	i = y
	j = E
	goto a
ak:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aD
	}
	dA = m.G11
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.G5
	dD = m.Env.PyErr_GivenExceptionMatches(m, bm, dB)
	a = m.M
	if dD == 0 {
		c1 = dC
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	dE = m.G5
	bn = Fn2032(m, aF)
	a = m.M
	if bn == 0 {
		c1 = dE
		goto A
	}
	l = bn
	goto x
al:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bo {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bo + 1
aE:
	bp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bp {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bp + 1
aF:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bs = b + 24
	V = aG
	bt = ag
	bu = 1
	goto am
an:
	dJ = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < bB {
		goto F
	}
	dK = m.G5
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = bC
	if bC != 0 {
		goto F
	}
	dL = m.G5
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dM = m.G31
	if d == dM {
		goto G
	}
	dN = m.G30
	if d == dN {
		goto G
	}
	dO = m.G5
	if d != dO {
		goto aG
	}
G:
	dP = m.G31
	bF = base.B2i32(d == dP)
aH:
	if bF != 0 {
		c = d
		goto w
	}
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[43])))
	n = Fn2021(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	aH = 199
	aI = 0
	if n == aI {
		P = d
		Q = aI
		R = aH
		goto d
	}
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[44])))
	q = Fn2021(m, dT)
	a = m.M
	if q == 0 {
		a7 = aI
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G43
	if dU == dV {
		goto aI
	}
	W = q
	bK = b + 28
	aL = 0
	bL = -2147483648
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	I = Fn2028(m, W, bK, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	Fn2009(m, aL)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bM {
		goto H
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bN
	if bN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	ai = 0
	if I == ai {
		a7 = ai
		goto p
	}
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[45])))
	J = m.Env.PyUnicode_Join(m, dX, I)
	a = m.M
	if J == 0 {
		a7 = ai
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[46])))
	K = m.Env.PyUnicode_Concat(m, dZ, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	if K != 0 {
		goto aK
	}
	aM = 0
	t = d
	g = aM
	h = aM
	u = ai
	F = 200
	i = J
	j = aM
	goto a
aG:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bD <= bE {
		bF = bE
		goto aH
	}
	P = d
	Q = bD
	R = 198
	goto d
aI:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bG {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bG + 1
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bH + 1
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	W = aJ
	bK = b + 24
	aL = aK
	bL = 1
	goto aJ
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d1 = m.G43
	if d0 == d1 {
		goto aN
	}
	X = n
	bW = b + 28
	aO = 0
	bX = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	L = Fn2028(m, X, bW, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	Fn2009(m, aO)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto L
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b1 {
		goto M
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b2
	if b2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
M:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	if L == b3 {
		P = d
		Q = b0
		R = aH
		goto d
	}
	ak = 0
	Fn2062(m, L, ak, ak, ak)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b4 {
		goto N
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b5
	if b5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	P = d
	Q = ak
	R = aH
	goto d
aN:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bS + 1
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	X = aj
	bW = b + 24
	aO = aN
	bX = 2
	goto aO
aw:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = b7 + 1
aR:
	aR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b8 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b8 + 1
aS:
	d4 = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	al = v
	w = aR
	x = d4
	goto ax
ay:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto P
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cb, d8)
	a = m.M
	if d9 != 0 {
		goto aT
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cc
	aV = cc
	goto D
P:
	aT = Fn2032(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT
	cd = 0
	if aT == cd {
		aV = cd
		goto D
	}
	o = aT
	goto aA
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
B:
	if cf == 0 {
		goto aU
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	if eb != 0 {
		ec = Fn2162(m, o, c)
		a = m.M
		r = ec
		goto C
	}
aU:
	ed = Fn2163(m, o, c)
	a = m.M
	r = ed
	goto C
aB:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(N)+92))
	am = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = al
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	if am == aU {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cl {
		goto r
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cm
	if cm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if x == 0 {
		p = c
		k = r
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		p = c
		k = r
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cq
	if cq == 0 {
		dh = c
		di = r
		dj = x
		goto ap
	}
	p = c
	k = r
	goto b
aC:
	aW = m.G1
	Fn2025(m, aW+87154, 208, aW+2220)
	a = m.M
	Fn2026(m, N, b+40, b+44, b+36)
	a = m.M
	an = 210
	ej = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[47])))
	f = Fn2021(m, ej)
	a = m.M
	if f == 0 {
		cs = 0
		ab = cs
		ac = cs
		ad = an
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = m.G17
	if aX != ek {
		goto aV
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		z = c
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ct + 1
	z = c
R:
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[48])))
	Z = m.Env.PyUnicode_Concat(m, ex, z)
	a = m.M
	if Z == 0 {
		ab = f
		ac = z
		ad = an
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cu {
		goto S
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cv
	if cv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	ey = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ez = m.G43
	if ey == ez {
		goto aW
	}
	aa = f
	a0 = 0
	cA = -2147483647
	cB = b + 28
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	e = Fn2028(m, aa, cB, cA)
	a = m.M
	Fn2009(m, a0)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	cE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cE {
		goto U
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cF
	if cF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	a1 = 0
	if e != 0 {
		goto aY
	}
	ab = 0
	ac = a1
	ad = an
	goto g
aV:
	el = m.G36
	if aX != el {
		goto aZ
	}
	em = m.G36
	en = *(*int32)(unsafe.Add(a, uint32(em)+44))
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ao = eo
V:
	if ao != 0 {
		z = ao
		goto R
	}
	ab = f
	ac = 0
	ad = an
	goto g
aZ:
	ep = m.G35
	if aX == ep {
		eq = m.G35
		er = *(*int32)(unsafe.Add(a, uint32(eq)+44))
		es = m.T0[er].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ao = es
		goto V
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[49])))
	ev = m.Env.PyObject_Format(m, c, eu)
	a = m.M
	ao = ev
	goto V
aW:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cw {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cw + 1
a0:
	cx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cx + 1
a1:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	aa = aY
	a0 = aZ
	cA = 2
	cB = b + 24
	goto aX
aY:
	eA = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[50])))
	eB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cH == 0 {
		goto a2
	}
	eC = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, e, cG)
	a = m.M
	s = eC
a3:
	a2 = 211
	if s == 0 {
		cV = a1
		cW = a2
		goto X
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[42])))
	O = Fn2021(m, eF)
	a = m.M
	if O != 0 {
		goto a4
	}
	A = 0
	B = a1
	C = e
	D = a2
	E = s
	goto q
a2:
	eD = m.Env.PyObject_GetAttr(m, e, cG)
	a = m.M
	s = eD
	goto a3
X:
	cX = 0
	A = cX
	B = cV
	C = e
	D = cW
	E = cX
	goto q
a4:
	cI = 0
	eG = m.Env.PyObject_SetItem(m, O, c, s)
	a = m.M
	if eG < cI {
		A = O
		B = cI
		C = e
		D = a2
		E = s
		goto q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cJ {
		goto Y
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cK
	if cK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto Z
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	if cM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	eH = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[50])))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cO == 0 {
		goto a5
	}
	eJ = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, e, cN)
	a = m.M
	a3 = eJ
a6:
	if a3 != 0 {
		goto a7
	}
	cV = 0
	cW = 212
	goto X
a5:
	eK = m.Env.PyObject_GetAttr(m, e, cN)
	a = m.M
	a3 = eK
	goto a6
a7:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn2027(m, N, w, al, x)
	a = m.M
	au = c
	av = a3
	aw = e
	goto ao
}
func Fn4297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dz, b, as, dA, at, au, a0, av, a1, dB, dC, a2, dD, a3, dE, a4 int32
	var O, a5, dF, a6, dG, a7, P, dH, aw, dI, ax, a8, ay, a9, dJ, ba int32
	var dK, dL, dM, bb, dN, bc, dO, Q, dP, dQ, dR, D, R, bd, be, bf int32
	var i, dS, az, r, dT, bg, aA, bh, aB, bi, dU, S, e, f, bj, dV int32
	var aC, dW, E, bk, bl, dX, dY, dZ, bm, aD, bn, l, d0, d1, x, F int32
	var bo, bp, aE, aF, bq, br, n, s, T, U, bs, g, bt, bu, bv, bw int32
	var aG, bx, d2, o, by, d3, d4, y, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, bM, bN, p, W, bO, bP, bQ, bR, bS, X int32
	var bT, bU, Y, bV, bW, q, aH, bX, z, bY, A, bZ, j, c, b0, d5 int32
	var aI, d6, G, b1, b2, d7, d8, d9, b3, d, ea, eb, ec, ed, b4, ee int32
	var b5, aJ, b6, aK, aL, b7, b8, aM, b9, ef, H, ca, aN, aO, cb, eg int32
	var cc, aP, B, eh, ei, ej, Z, aQ, cd, aR, ce, ek, cf, aS, cg, el int32
	var ch, I, aT, em, aa, ci, cj, en, eo, ab, ck, cl, cm, cn, co, cp int32
	var J, ac, ep, aU, eq, K, cq, cr, er, es, et, cs, k, eu, ev, aV int32
	var aW, ct, cu, cv, cw, C, t, cx, cy, ew, u, cz, L, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, aX, cJ, cK, aY, cL, cM, aZ, cN, cO, cP int32
	var ad, cQ, cR, cS, cT, cU, cV, cW, cX, v, w, ae, cY, af, cZ, c0 int32
	var c1, c2, c3, c4, ag, c5, c6, ah, c7, c8, c9, da, ai, db, dc, dd int32
	var de, df, h, aj, dg, dh, ak, di, dj, al, dk, dl, am, dm, dn, do int32
	var an, ex, ey, ez, ao, dp, dq, ap, dr, ds, aq, dt, du, ar, dv, dw int32
	var dx, N int32
	var dy, eA, eB int64
	_, _, _ = dR, eo, ez
	dz = m.G0
	b = dz - 128
	m.G0 = b
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dy
	as = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	eA = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eB
	if l3 == 0 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto i
	}
	if at == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 95816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30796
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, Q+124823, b)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto j
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dt {
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = du
	if du != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dv {
		goto l
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dw
	if dw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	dx = m.G1
	Fn4009(m, dx+95717, 391, dx+2358)
	a = m.M
	N = 0
f:
	m.G0 = b + 128
	return N
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao == 0 {
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dp {
		goto e
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dq
	if dq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = do
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 95816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 30796
	ex = m.G10
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, an+124823, b+32)
	a = m.M
	goto i
g:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	bf = b + 68
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(i)+92))
	az = dS
ap:
	r = *(*int32)(unsafe.Add(a, uint32(az)))
	if r == 0 {
		goto aq
	}
	dT = m.G5
	if r != dT {
		goto ar
	}
aq:
	bg = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if bg != 0 {
		az = bg
		goto ap
	}
	aA = 0
	S = aA
	e = aA
	f = aA
as:
	bj = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[54])))
	aC = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[55])))
	dW = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aC, dW)
	a = m.M
	if E == 0 {
		goto at
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	l = E
av:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d1 = m.G43
	if d0 == d1 {
		goto aw
	}
	n = 0
	s = l
	T = bf
	U = -2147483648
m:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	g = Fn4001(m, s, T, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	if n == bs {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		goto T
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bw
	if bw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	if g == aG {
		p = aG
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bx + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d2 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	if o != 0 {
		goto ay
	}
	p = g
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if W == 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		goto o
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bP
	if bP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	if p == bQ {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Y == 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	q = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	if q != 0 {
		goto az
	}
	bX = 0
	j = bX
	c = bX
s:
	b0 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[54])))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[57])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aI, d6)
	a = m.M
	if G == 0 {
		goto aA
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		d = G
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b1 + 1
	d = G
U:
	if c == d {
		aa = 1
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+84))
	if -1 < eb {
		goto u
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ec&64 == 0 {
		goto u
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ed)+84))
	if -1 < b4 {
		goto V
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if ee&64 == 0 {
		goto V
	}
	b5 = 1
	if c == d {
		H = b5
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aJ == 0 {
		goto aB
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if 1 <= b6 {
		goto aC
	}
	ca = 0
aD:
	aa = ca
t:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if q == 0 {
		goto X
	}
	en = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if en == j {
		goto X
	}
	eo = m.Env.PyException_SetTraceback(m, q, j)
	a = m.M
X:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = q
	if ab == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if j == 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	if aa != 0 {
		goto aE
	}
	v = 0
	w = J
	ae = 399
y:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = S
	if af == 0 {
		goto z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c1 {
		goto A
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	if c2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ag == 0 {
		goto C
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c5 {
		goto C
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6
	if c6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto D
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		goto D
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c8
	if c8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	if v == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == 0 {
		goto F
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	if w == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	df = m.G1
	Fn4009(m, df+95717, ae, df+2358)
	a = m.M
	h = 0
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aj == 0 {
		goto H
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dg {
		goto H
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dh
	if dh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto I
	}
	di = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al == 0 {
		goto J
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		goto J
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dl
	if dl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
J:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		N = h
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		N = h
		goto f
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		N = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	N = h
	goto f
P:
	if l2 != 2 {
		goto ao
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a9 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	dJ = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ba {
		goto aH
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = ba + 1
aH:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dL
	dM = m.G30
	bb = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < bb {
		goto aI
	}
	dN = m.G30
	*(*int32)(unsafe.Add(a, uint32(dN))) = bb + 1
aI:
	bc = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	dO = m.G5
	D = dO
	R = bc
	goto g
Q:
	dB = m.G1
	dC = Fn4222(m, l3, l1+l2<<2, b+64, b+96, l2, at, dB+95816)
	a = m.M
	if dC < 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a2 != 0 {
		O = a2
		goto aJ
	}
	dD = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < a3 {
		goto aK
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = a3 + 1
aK:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	O = a4
aJ:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 != 0 {
		P = a5
		goto aL
	}
	dF = m.G30
	a6 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < a6 {
		goto aM
	}
	dG = m.G30
	*(*int32)(unsafe.Add(a, uint32(dG))) = a6 + 1
aM:
	a7 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	P = a7
aL:
	if 1 < uint32(l2) {
		D = O
		R = P
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if dH == 0 {
		do = l2
		goto S
	}
	aw = l2 + 1
	if aw == 2 {
		D = O
		R = P
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b+96+aw<<2)))
	if dI == 0 {
		do = aw
		goto S
	}
	D = O
	R = P
	goto g
R:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a1 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	goto Q
an:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a0 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	goto R
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bh + 1
aP:
	aB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bi {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bi + 1
aQ:
	dU = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	S = r
	e = aB
	f = dU
	goto as
Y:
	cX = 0
	v = cX
	w = cX
	ae = 402
	goto y
Z:
	v = 0
	w = J
	ae = 403
	goto y
aa:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = cW
	goto a
at:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto ab
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bl, dY)
	a = m.M
	if dZ != 0 {
		goto aR
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	p = bm
	goto h
ab:
	aD = Fn4012(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	bn = 0
	if aD == bn {
		p = bn
		goto h
	}
	l = aD
	goto av
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
aw:
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bo + 1
aS:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	aE = 1
	aF = b + 64
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		n = F
		s = x
		T = aF
		U = aE
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		n = F
		s = x
		T = aF
		U = aE
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = F
	s = x
	T = aF
	U = aE
	goto m
ay:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
aU:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[58])))
	y = m.Env.PyObject_VectorcallMethod(m, d4, b+64, int32(-2147483646), o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto ac
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto ad
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto ae
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	if y == bG {
		p = bD
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = S
	if V == 0 {
		goto K
	}
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
K:
	if e == 0 {
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if f == 0 {
		h = y
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		h = y
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN == 0 {
		cW = y
		goto aa
	}
	h = y
	goto a
az:
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bY + 1
aV:
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	if A == 0 {
		j = 0
		c = z
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		j = A
		c = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ + 1
	j = A
	c = z
	goto s
aA:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aW
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, b2, d8)
	a = m.M
	if d9 == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b3 = Fn4012(m, aI)
	a = m.M
	if b3 == 0 {
		goto Y
	}
	d = b3
	goto U
u:
	em = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	aa = em
	goto t
V:
	if b4&67108864 == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aN {
		goto aX
	}
	aT = 0
af:
	aa = aT
	goto t
b:
	ca = H
	goto aD
aB:
	aM = c
aY:
	if aM == 0 {
		goto aZ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if b9 != d {
		aM = b9
		goto aY
	}
	H = b5
	goto b
aC:
	aK = aJ + 16
	aL = b6 + -1
a0:
	b7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b8 = base.B2i32(b7 == d)
	if b7 == d {
		H = b8
		goto b
	}
	if aL != 0 {
		aK = aK + 4
		aL = aL + -1
		goto a0
	}
	H = b8
	goto b
aZ:
	ef = m.G14
	H = base.B2i32(d == ef)
	goto b
aX:
	aO = d + 16
	cb = aN
a1:
	eg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if c == eg {
		goto a2
	}
	cc = cb + -1
	if cc != 0 {
		aO = aO + 4
		cb = cc
		goto a1
	}
	aP = 0
a3:
	B = *(*int32)(unsafe.Add(a, uint32(d+16+aP<<2)))
	eh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+84))
	if -1 < ei {
		goto c
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if ej&64 == 0 {
		goto c
	}
	Z = 1
	if c == B {
		I = Z
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aQ == 0 {
		goto a4
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cd < 1 {
		goto c
	}
	aR = aQ + 16
	ce = cd
a5:
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ek == B {
		I = Z
		goto d
	}
	cf = ce + -1
	if cf == 0 {
		goto c
	}
	aR = aR + 4
	ce = cf
	goto a5
a2:
	aT = 1
	goto af
d:
	aT = I
	goto af
a6:
	I = 0
	goto d
c:
	ch = aP + 1
	if ch != aN {
		aP = ch
		goto a3
	}
	goto a6
a4:
	aS = c
a7:
	if aS == 0 {
		goto a8
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cg != B {
		aS = cg
		goto a7
	}
	I = Z
	goto d
a8:
	el = m.G14
	if B == el {
		I = Z
		goto d
	}
	goto c
aE:
	ac = m.G1
	Fn4009(m, ac+95717, 399, ac+2358)
	a = m.M
	Fn4223(m, i, b+116, b+120, b+124)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[54])))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[59])))
	eq = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aU, eq)
	a = m.M
	if K == 0 {
		goto a9
	}
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		k = K
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cq + 1
	k = K
ag:
	eu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ev = m.G43
	if eu == ev {
		goto ba
	}
	C = k
	t = 0
	cx = -2147483647
	cy = bf
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	ew = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[60])))
	if u != 0 {
		goto bc
	}
	cH = t
	cI = C
bd:
	v = cH
	w = cI
	ae = 403
	goto y
a9:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto be
	}
	er = m.G11
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, cr, es)
	a = m.M
	if et == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cs = Fn4012(m, aU)
	a = m.M
	if cs == 0 {
		goto Z
	}
	k = cs
	goto ag
ba:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ct {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ct + 1
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cu {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cu + 1
bg:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto ah
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	C = aV
	t = aW
	cx = 2
	cy = b + 64
	goto bb
bh:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cJ {
		goto ai
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK
	if cK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cL {
		goto aj
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cM
	if cM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aj:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cN {
		goto ak
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cO
	if cO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ak:
	cP = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = S
	if ad == 0 {
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cQ {
		goto M
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cR
	if cR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	if e == 0 {
		goto N
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if f == 0 {
		h = L
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cU {
		h = L
		goto a
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	if cV != 0 {
		h = L
		goto a
	}
	cW = L
	goto aa
bc:
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cz {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cz + 1
bi:
	L = m.Env.PyObject_Vectorcall(m, C, cy, cx, u)
	a = m.M
	if t == 0 {
		goto O
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cA {
		goto O
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto al
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto am
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
am:
	if L != 0 {
		goto bh
	}
	cG = 0
	cH = cG
	cI = cG
	goto bd
}
func Fn7028(m *base.Module) int32 {
	a := m.M
	var aE, b, P, c, B, aF, aG, aH, aI, aJ, aK, Q, C, aL, aM, aN int32
	var aO, aP, aQ, R, s, aR, aS, aT, aU, aV, aW, aX, aY, S, H, aZ int32
	var a0, a1, a2, T, j, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, U int32
	var k, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, V, g, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, W, p, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, X, q, bH, bI, bJ, bK, bL, bM, bN, bO, bP, Y, h int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, Z, t, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, aa, w, b9, ca, cb, cc, cd, ce, cf, ab, r int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, ac, x, cp, cq, cr, cs, ct int32
	var cu, ad, f, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, ae int32
	var d, cH, cI, cJ, cK, cL, cM, af, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, ag, y, cW, cX, cY, cZ, c0, c1, c2, ah, l, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, ai, n, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, aj, i, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, ak int32
	var z, dy, dz, dA, dB, dC, dD, dE, al, o, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, am, I, dP, dQ, dR, dS, dT, an, A, dU, dV, dW int32
	var dX, dY, dZ, ao, e, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ap, J, ef, eg, eh, ei, ej, aq, D, ek, el, em int32
	var en, eo, ep, ar, E, eq, er, es, et, eu, ev, as, K, ew, ex, ey int32
	var ez, eA, at, F, eB, eC, eD, eE, eF, eG, au, G, eH, eI, eJ, eK int32
	var eL, eM, av, u, eN, eO, eP, eQ, eR, eS, eT, eU, aw, v, eV, eW int32
	var ax, eX, eY, eZ, e0, ay, az, aA, N, aB, O, aC, aD, L int32
	var e1, e2, e3, e4, e5 int64
	aE = m.G0
	b = aE - 208
	m.G0 = b
	P = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		L = P
		goto b
	}
	B = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[66])))
	Q = Fn7069(m, b+140, b+144, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[67]))) = Q
	if Q == 0 {
		goto a
	}
	C = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[64])))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	R = Fn7069(m, b+136, b+144, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72]))) = R
	if R == 0 {
		goto a
	}
	s = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[64])))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	S = Fn7069(m, b+132, b+144, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77]))) = S
	if S == 0 {
		goto a
	}
	H = m.G1
	e1 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e1
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[64])))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[80])))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[81])))
	T = Fn7069(m, b+128, b+144, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[82]))) = T
	if T == 0 {
		goto a
	}
	j = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	U = Fn7069(m, b+124, b+144, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92]))) = U
	if U == 0 {
		goto a
	}
	k = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	V = Fn7069(m, b+120, b+144, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100]))) = V
	if V == 0 {
		goto a
	}
	g = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	W = Fn7069(m, b+116, b+144, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108]))) = W
	if W == 0 {
		goto a
	}
	p = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	X = Fn7069(m, b+112, b+144, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115]))) = X
	if X == 0 {
		goto a
	}
	q = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64])))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	bP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	Y = Fn7069(m, b+108, b+144, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118]))) = Y
	if Y == 0 {
		goto a
	}
	h = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	Z = Fn7069(m, b+104, b+144, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))) = Z
	if Z == 0 {
		goto a
	}
	t = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[64])))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[132])))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	aa = Fn7069(m, b+100, b+144, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[134]))) = aa
	if aa == 0 {
		goto a
	}
	w = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[137])))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	ab = Fn7069(m, b+96, b+144, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139]))) = ab
	if ab == 0 {
		goto a
	}
	r = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	ac = Fn7069(m, b+92, b+144, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145]))) = ac
	if ac == 0 {
		goto a
	}
	x = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	e2 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(e2, int64(32))
	cs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	ct = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[147])))
	cu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[144])))
	ad = Fn7069(m, b+88, b+144, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[148]))) = ad
	if ad == 0 {
		goto a
	}
	f = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cG
	ae = Fn7069(m, b+84, b+144, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157]))) = ae
	if ae == 0 {
		goto a
	}
	d = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cM
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = af
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	e3 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = base.I64_rotl(e3, int64(32))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	ag = Fn7069(m, b+80, b+144, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169]))) = ag
	if ag == 0 {
		goto a
	}
	y = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[163])))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
	ah = Fn7069(m, b+76, b+144, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173]))) = ah
	if ah == 0 {
		goto a
	}
	l = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	db = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	ai = Fn7069(m, b+72, b+144, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178]))) = ai
	if ai == 0 {
		goto a
	}
	n = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = de
	df = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	dl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	dm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	aj = Fn7069(m, b+68, b+144, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183]))) = aj
	if aj == 0 {
		goto a
	}
	i = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	dv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	dw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	dx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dx
	ak = Fn7069(m, b+64, b+144, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189]))) = ak
	if ak == 0 {
		goto a
	}
	z = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
	dD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[184])))
	dE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[193])))
	al = Fn7069(m, b+60, b+144, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[194]))) = al
	if al == 0 {
		goto a
	}
	o = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	dN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198])))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199])))
	am = Fn7069(m, b+56, b+144, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200]))) = am
	if am == 0 {
		goto a
	}
	I = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[202])))
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[203])))
	an = Fn7069(m, b+52, b+144, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[204]))) = an
	if an == 0 {
		goto a
	}
	A = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dW
	e4 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(e4, int64(32))
	dX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	dY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[206])))
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[144])))
	ao = Fn7069(m, b+48, b+144, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207]))) = ao
	if ao == 0 {
		goto a
	}
	e = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	ap = Fn7069(m, b+44, b+144, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216]))) = ap
	if ap == 0 {
		goto a
	}
	J = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[64])))
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[218])))
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[219])))
	aq = Fn7069(m, b+40, b+144, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[220]))) = aq
	if aq == 0 {
		goto a
	}
	D = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = el
	em = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = em
	en = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[64])))
	eo = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[222])))
	ep = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[223])))
	ar = Fn7069(m, b+36, b+144, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[224]))) = ar
	if ar == 0 {
		goto a
	}
	E = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = er
	es = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = es
	et = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
	eu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[226])))
	ev = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[227])))
	as = Fn7069(m, b+32, b+144, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[228]))) = as
	if as == 0 {
		goto a
	}
	K = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[64])))
	ez = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	eA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[230])))
	at = Fn7069(m, b+28, b+144, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[231]))) = at
	if at == 0 {
		goto a
	}
	F = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[64])))
	eF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[154])))
	eG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[233])))
	au = Fn7069(m, b+24, b+144, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[234]))) = au
	if au == 0 {
		goto a
	}
	G = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	eL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[167])))
	eM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[236])))
	av = Fn7069(m, b+20, b+144, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[237]))) = av
	if av == 0 {
		goto a
	}
	u = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[64])))
	eT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[167])))
	eU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[239])))
	aw = Fn7069(m, b+16, b+144, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240]))) = aw
	if aw == 0 {
		goto a
	}
	v = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eW
	e5 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e5
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ax
	eX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64])))
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[242])))
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[243])))
	ay = Fn7069(m, b+12, b+144, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[244]))) = ay
	if ay == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		L = 0
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	N = 0
	if aA == N {
		aD = N
		goto c
	}
	L = N
b:
	m.G0 = b + 208
	return L
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = aD
	goto b
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		L = P
		goto b
	}
	O = -1
	aC = aB + O
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		L = O
		goto b
	}
	aD = O
	goto c
}
func Fn8418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, dh, b, c, di, dj, aU, dk, dl, dm, dn, aV, ap, do, aW, dp int32
	var dq, k, aX, aY, aZ, dr, ds, G, a0, aq, a1, a2, a3, a4, a5, a6 int32
	var ad, a7, a8, a9, dt, ar, du, as, C, dv, ba, at, bb, au, bc, dw int32
	var g, h, i, bd, dx, av, dy, N, be, bf, dz, dA, dB, bg, t, dC int32
	var bh, dD, bi, dE, dF, q, bj, bk, bl, dG, bm, aw, dH, bn, dI, dJ int32
	var l, dK, bo, ax, dL, bp, dM, dN, u, dO, bq, ay, dP, br, dQ, dR int32
	var r, dS, dT, ae, az, bs, bt, bu, bv, O, bw, D, bx, dU, dV, y int32
	var P, Q, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, z, bR, bS, bT, af, bU, bV, aA, aB, aC, aD int32
	var bW, dW, aE, aF, H, I, bX, ag, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, aG, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, R, S, T, U int32
	var V, ch, d, s, v, e, f, w, ah, ci, cj, ck, cl, cm, cn, co int32
	var ai, cp, cq, cr, cs, dX, E, A, dY, ct, dZ, d0, d1, d2, d3, aH int32
	var cu, aI, cv, d4, cw, aJ, cx, d5, d6, aK, aj, d7, aL, d8, W, cy int32
	var cz, d9, ea, eb, cA, aM, aN, aO, x, ec, ed, aP, aQ, cB, cC, cD int32
	var cE, X, J, cF, cG, ee, Y, cH, cI, cJ, cK, cL, cM, cN, cO, aR int32
	var cP, cQ, ef, eg, eh, cR, F, cS, cT, Z, aa, cU, ei, ej, ak, cV int32
	var cW, cX, cY, cZ, c0, aS, ek, el, em, B, n, o, p, c1, al, c2 int32
	var c3, c4, c5, c6, c7, j, am, c8, c9, ab, an, da, db, ao, dc, dd int32
	var en, de, K, ac, eo, df, dg int32
	var aT int64
	_ = ej
	L = 0
	dh = m.G0
	b = dh - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	di = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch di {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	default:
		df = b
		dg = L
	}
ae:
	m.G0 = df + 48
	return dg
g:
	eo = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	df = ac
	dg = eo
	goto ae
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8211(m, l0)
	a = m.M
	ac = K
	goto g
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an == 0 {
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < da {
		goto i
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = db
	if db != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ao == 0 {
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		goto j
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dd
	if dd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	en = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if en == 0 {
		K = b
		goto c
	}
	de = m.G1
	Fn8376(m)
	a = m.M
	Fn8198(m, de+19434, ab, de+1478)
	a = m.M
	K = b
	goto c
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if am == 0 {
		ab = j
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		ab = j
		goto e
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c9
	if c9 != 0 {
		ab = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ab = j
	goto e
b:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	al = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = B
	if al == 0 {
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c2 {
		goto k
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c3
	if c3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c5
	if c5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if p == 0 {
		j = n
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		j = n
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		j = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = n
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	ek = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = el
	em = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = em
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ac = b
	goto g
G:
	cU = m.Env.PyThreadState_Get(m)
	a = m.M
	if Z == 0 {
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if ei == F {
		goto H
	}
	ej = m.Env.PyException_SetTraceback(m, Z, F)
	a = m.M
H:
	ak = *(*int32)(unsafe.Add(a, uint32(cU)+88))
	*(*int32)(unsafe.Add(a, uint32(cU)+88)) = Z
	if ak == 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cW
	if cW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	if aa == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cX {
		goto n
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cY
	if cY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	if F == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	B = cR
	n = 450
	o = cS
	p = cT
	goto b
p:
	ec = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ed = m.G43
	if ec == ed {
		goto ag
	}
	X = x
	J = 0
	cF = b + 4
	cG = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	ee = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ee
	Y = Fn8190(m, X, cF, cG)
	a = m.M
	if J == 0 {
		goto q
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		goto q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		goto I
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cK
	if cK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	cL = 449
	if Y == 0 {
		B = d
		n = cL
		o = e
		p = f
		goto b
	}
	cM = Fn8375(m, l0, Y, b+44)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		goto J
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cO
	if cO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	if cM == 1 {
		goto af
	}
	if cM != 0 {
		B = d
		n = cL
		o = e
		p = f
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cP {
		goto K
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cQ
	if cQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cR = d
	F = eh
	cS = e
	cT = f
	Z = ef
	aa = eg
	goto G
r:
	B = aM
	n = 449
	o = aN
	p = aO
	goto b
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ah == 0 {
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		goto s
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	if cj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ck
	if v == ck {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cl {
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ai == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dX = m.G70
	if cs == cr {
		B = d
		n = s
		o = e
		p = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	A = *(*int32)(unsafe.Add(a, uint32(dX)))
	if E == A {
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(dY)+84))
	if ct&67108864 == 0 {
		goto ai
	}
	dZ = Fn8381(m, E, A)
	a = m.M
	aK = dZ
L:
	if aK == 0 {
		B = d
		n = s
		o = e
		p = f
		goto b
	}
w:
	aj = m.G1
	Fn8198(m, aj+19357, s, aj+1478)
	a = m.M
	Fn8378(m, l1, b+40, b+36, b+32)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[245])))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[246])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aL, d8)
	a = m.M
	if W == 0 {
		goto aj
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		x = W
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cy + 1
	x = W
	goto p
f:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ch
	d = R
	s = S
	v = T
	e = U
	f = V
	w = ch
	goto d
M:
	R = cd
	S = 442
	T = ce
	U = cf
	V = cg
	goto f
N:
	cd = g
	ce = 0
	cf = h
	cg = i
	goto M
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT
	cb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cb
	if l2 != 0 {
		cR = ca
		F = cb
		cS = b7
		cT = b9
		Z = cc
		aa = b8
		goto G
	}
	aM = ca
	aN = b7
	aO = b9
	goto r
ak:
	if z == 0 {
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	d = g
	s = 442
	v = aG
	e = h
	f = i
	w = aG
	goto d
y:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aF
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	if ag == bY {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if H == 0 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b2
	if b2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	if I == 0 {
		K = b
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		K = b
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b4
	if b4 != 0 {
		K = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	K = b
	goto c
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aE = dW
	aF = g
	H = h
	I = i
	goto y
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	if l2 == aD {
		cd = aA
		ce = aD
		cf = aB
		cg = aC
		goto M
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bW {
		aE = l2
		aF = aA
		H = aB
		I = aC
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW + 1
	aE = l2
	aF = aA
	H = aB
	I = aC
	goto y
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	as = du
am:
	C = *(*int32)(unsafe.Add(a, uint32(as)))
	if C == 0 {
		goto an
	}
	dv = m.G5
	if C != dv {
		goto ao
	}
an:
	ba = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if ba != 0 {
		as = ba
		goto am
	}
	at = 0
	g = at
	h = at
	i = at
ap:
	bd = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[245])))
	av = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[247])))
	dy = *(*int32)(unsafe.Add(a, uint32(av)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dx, av, dy)
	a = m.M
	if N == 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		t = N
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = be + 1
	t = N
O:
	dC = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[248])))
	dD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bi == 0 {
		goto ar
	}
	dE = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, t, bh)
	a = m.M
	q = dE
as:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	bj = 442
	if q == 0 {
		R = g
		S = bj
		T = t
		U = h
		V = i
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto P
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	dG = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[249])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bn == 0 {
		goto at
	}
	dI = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, aw, bm)
	a = m.M
	l = dI
au:
	if l != 0 {
		goto av
	}
	R = g
	S = 444
	T = 0
	U = h
	V = i
	goto f
aw:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ar = dt
	goto B
ab:
	if l2 != 0 {
		goto ax
	}
	j = 440
	goto a
aa:
	dj = m.G5
	if l2 == dj {
		goto ay
	}
	aU = 438
	if l2 == 0 {
		j = aU
		goto a
	}
	dk = m.G1
	dl = m.G10
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	m.Env.PyErr_SetString(m, dm, dk+79133)
	a = m.M
	j = aU
	goto a
ay:
	dn = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[250])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if aW == 0 {
		goto az
	}
	dp = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, ap, aV)
	a = m.M
	k = dp
aA:
	aX = 440
	if k == 0 {
		j = aX
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aY + 1
aB:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	G = m.Env.PyObject_VectorcallMethod(m, ds, b, int32(-2147483647), aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto C
	}
	aq = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		a2 = aq
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1
aC:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if G == 0 {
		j = aX
		goto a
	}
	a4 = Fn8375(m, l0, G, b+44)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto Q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	if a4 == 1 {
		goto aD
	}
	if a4 == 0 {
		goto aw
	}
	ab = 440
	goto e
az:
	dq = m.Env.PyObject_GetAttr(m, ap, aV)
	a = m.M
	k = dq
	goto aA
aD:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ac = b
	goto g
ax:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a9 {
		ar = l2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9 + 1
	ar = l2
	goto B
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bb + 1
aE:
	au = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bc {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bc + 1
aF:
	dw = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	g = C
	h = au
	i = dw
	goto ap
aq:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aG
	}
	dz = m.G11
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bf, dA)
	a = m.M
	if dB == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bg = Fn8201(m, av)
	a = m.M
	if bg == 0 {
		goto N
	}
	t = bg
	goto O
ar:
	dF = m.Env.PyObject_GetAttr(m, t, bh)
	a = m.M
	q = dF
	goto as
at:
	dJ = m.Env.PyObject_GetAttr(m, aw, bm)
	a = m.M
	l = dJ
	goto au
av:
	dK = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[252])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bp == 0 {
		goto aH
	}
	dM = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, ax, bo)
	a = m.M
	u = dM
aI:
	if u != 0 {
		goto aJ
	}
	R = g
	S = 445
	T = l
	U = h
	V = i
	goto f
aH:
	dN = m.Env.PyObject_GetAttr(m, ax, bo)
	a = m.M
	u = dN
	goto aI
aJ:
	dO = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[253])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if br == 0 {
		goto aK
	}
	dQ = m.T0[br].(func(*base.Module, int32, int32) int32)(m, ay, bq)
	a = m.M
	r = dQ
aL:
	if r != 0 {
		goto aM
	}
	P = 446
	Q = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	if r == 0 {
		d = g
		s = P
		v = l
		e = h
		f = i
		w = Q
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		d = g
		s = P
		v = l
		e = h
		f = i
		w = Q
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		d = g
		s = P
		v = l
		e = h
		f = i
		w = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = g
	s = P
	v = l
	e = h
	f = i
	w = Q
	goto d
aK:
	dR = m.Env.PyObject_GetAttr(m, ay, bq)
	a = m.M
	r = dR
	goto aL
aO:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bC + 1
aP:
	bD = m.Env.PyObject_Vectorcall(m, O, bw, bx, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	if D == 0 {
		goto E
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto T
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto U
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto V
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bO {
		goto W
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	if bP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bQ
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bD == bQ {
		goto ak
	}
	bR = Fn8375(m, l0, z, b+44)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto X
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	if bR == 1 {
		goto aQ
	}
	if bR == 0 {
		goto al
	}
	R = g
	S = bj
	T = 0
	U = h
	V = i
	goto f
aM:
	dS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dT = m.G43
	if dS == dT {
		goto aR
	}
	O = q
	bw = b | 4
	D = 0
	bx = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	dU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
	dV = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	if y != 0 {
		goto aO
	}
	P = 442
	Q = D
	goto aN
aR:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	az = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bs {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bs + 1
aT:
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bt {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bt + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto Y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	O = ae
	bw = b
	D = az
	bx = 2
	goto aS
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		goto F
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bV
	if bV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ac = b
	goto g
ai:
	d0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+84))
	if -1 < d1 {
		goto h
	}
	if -1 < ct {
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if d2&1073741824 == 0 {
		goto h
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if d3&64 == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if aH == 0 {
		goto aV
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if cu < 1 {
		B = d
		n = s
		o = e
		p = f
		goto b
	}
	aI = aH + 16
	cv = cu
aW:
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d4 == A {
		goto w
	}
	cw = cv + -1
	if cw == 0 {
		B = d
		n = s
		o = e
		p = f
		goto b
	}
	aI = aI + 4
	cv = cw
	goto aW
h:
	d6 = m.Env.PyErr_GivenExceptionMatches(m, E, A)
	a = m.M
	aK = d6
	goto L
aV:
	aJ = E
aX:
	if aJ == 0 {
		goto aY
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if cx != A {
		aJ = cx
		goto aX
	}
	goto w
aY:
	d5 = m.G14
	aK = base.B2i32(A == d5)
	goto L
aj:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto aZ
	}
	d9 = m.G11
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, cz, ea)
	a = m.M
	if eb == 0 {
		aM = d
		aN = e
		aO = f
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cA = Fn8201(m, aL)
	a = m.M
	if cA != 0 {
		x = cA
		goto p
	}
	aM = d
	aN = e
	aO = f
	goto r
ag:
	aP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cB {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cB + 1
a0:
	cC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cC + 1
a1:
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	X = aP
	J = aQ
	cF = b
	cG = 2
	goto ah
}
func Fn9073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dT, b, bs, dU, ap, bt, aN, bu, aO, bv, aP, dV, dW, aQ, bw, aR int32
	var bx, aq, dX, dY, dZ, aS, d0, d1, by, aT, aU, bz, d2, bA, bB, aV int32
	var S, T, d3, d4, d5, d6, bC, bD, d7, j, d8, aW, d9, Z, bE, bF int32
	var ea, eb, ec, bG, q, ed, ee, aX, aY, bH, bI, bJ, bK, aa, bL, U int32
	var bM, bN, k, bO, bP, bQ, bR, bS, ef, eg, bT, bU, bV, bW, bX, ar int32
	var as, eh, bY, aZ, ei, a0, at, au, av, bZ, aw, d, ab, a1, ax, ay int32
	var az, h, f, g, r, ej, ek, b0, el, a2, b1, a3, b2, b3, a4, a5 int32
	var b4, b5, em, en, eo, b6, b7, b8, b9, ca, e, B, cb, ep, eq, cc int32
	var cd, aA, ce, er, cf, a6, cg, ch, ac, es, et, eu, ev, a7, ci, cj int32
	var ck, ew, ex, ey, aB, cl, a8, cm, a9, cn, co, ad, ae, cp, cq, l int32
	var cr, cs, ez, ba, s, af, eA, eB, ct, cu, cv, cw, cx, c, i, cy int32
	var cz, cA, cB, bb, eC, eD, eE, cC, cD, cE, aC, eF, cF, cG, eG, bc int32
	var eH, ag, cH, cI, eI, eJ, eK, cJ, C, cK, cL, cM, cN, eL, eM, aD int32
	var cO, cP, cQ, cR, bd, n, be, aE, p, o, eN, eO, cS, eP, bf, cT int32
	var bg, cU, cV, bh, bi, cW, cX, eQ, eR, eS, cY, cZ, ah, u, c0, c1 int32
	var c2, eT, bj, eU, ai, c3, c4, eV, eW, eX, c5, D, c6, c7, c8, c9 int32
	var eY, eZ, aF, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, e0, dr, ds, e1, e2, e3, bk, aG, aH, bl, dt, du int32
	var bm, bn, bo, bp, v, t, w, x, y, z, A, dv, dw, bq, E, F int32
	var G, H, I, J, K, dx, dy, L, N, O, P, Q, R, dz, dA, dB int32
	var dC, br, aj, ak, al, am, dD, V, W, X, Y, dE, dF, dG, dH, dI int32
	var dJ, aI, dK, dL, aJ, dM, dN, an, aK, e4, e5, e6, aL, dO, dP, aM int32
	var dQ, dR, dS, ao int32
	var e7 int64
	_, _, _, _, _ = dZ, ev, ey, e3, e6
	dT = m.G0
	b = dT - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bs = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dU
	e7 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e7
	if l3 == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto c
	}
	if ap == 0 {
		goto D
	}
	bt = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto E
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 12130
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 30796
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, aq+124823, b+48)
	a = m.M
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dQ {
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dR
	if dR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	dS = m.G1
	Fn8873(m, dS+12080, 544, dS+775)
	a = m.M
	ao = 0
e:
	m.G0 = b + 128
	return ao
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dO {
		goto d
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dP
	if dP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 12130
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 30796
	e4 = m.G10
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, aK+124823, b+80)
	a = m.M
	goto c
aq:
	an = S + 2
	goto b
ar:
	an = S + 3
	goto b
f:
	bD = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d8 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[257])))
	aW = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[258])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aW, d9)
	a = m.M
	if Z == 0 {
		goto as
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bE {
		q = Z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bE + 1
	q = Z
F:
	ed = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ee = m.G43
	if ed == ee {
		goto at
	}
	aa = q
	bL = b + 108
	U = 0
	bM = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	bN = 0
	k = Fn8871(m, aa, bL, bM, bN)
	a = m.M
	if U == bN {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bQ {
		goto G
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR
	if bR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	if k == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ef = m.G20
	if bS == ef {
		goto av
	}
	eg = m.G21
	if bS != eg {
		goto aw
	}
av:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if bT <= 1073741823 {
		goto ax
	}
	aw = 0
	d = k
	ab = 0
p:
	a1 = 0
	ax = a1
	ay = aw
	az = a1
	h = a1
q:
	f = ax
	g = az
	r = ay
r:
	if ab != 0 {
		goto ay
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = m.G20
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ej != ek {
		goto az
	}
	if b0 <= r {
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(el+r<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if b1 < 1073741824 {
		b3 = b1
		a4 = a2
		goto H
	}
	a5 = a2
I:
	e = a5
	B = r + 1
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ep = m.G21
	if cb == ep {
		goto aB
	}
	eq = m.G20
	if cb != eq {
		goto aC
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cc != 2 {
		ac = cc
		goto J
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ce {
		cf = cd
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce + 1
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = er
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cg <= 1073741823 {
		a9 = a6
		cn = aA
		co = cg
		goto K
	}
	ad = a6
	ae = aA
L:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		c = ad
		i = ae
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq == 0 {
		cv = ad
		cw = e
		cx = ae
		goto M
	}
	c = ad
	i = ae
h:
	if g == 0 {
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto s
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if eC&2 == 0 {
		goto aE
	}
	eD = m.G20
	if bb == eD {
		goto aF
	}
	eE = m.G21
	if bb != eE {
		goto aG
	}
aF:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		n = c
		be = cC
		aE = cC
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
	cE = 0
	n = c
	be = cE
	aE = cE
N:
	p = be
	o = h
i:
	if aE != 0 {
		goto aH
	}
	eN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eO = m.G20
	cS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eN != eO {
		goto aI
	}
	if cS <= p {
		goto j
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(eP+p<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cT < 1073741824 {
		cV = cT
		bh = bf
		goto O
	}
	bi = bf
P:
	ah = p + 1
	u = bi
aJ:
	if o == 0 {
		goto u
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c0 {
		goto u
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c1
	if c1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	c2 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[257])))
	bj = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[259])))
	eU = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, eT, bj, eU)
	a = m.M
	if ai == 0 {
		goto aK
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c3 {
		D = ai
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c3 + 1
	D = ai
Q:
	c6 = m.Env.PyObject_IsInstance(m, u, D)
	a = m.M
	if c6 != -1 {
		goto aL
	}
	dh = 549
	di = D
aM:
	v = c
	t = n
	w = i
	x = dh
	y = d
	z = u
	A = di
a:
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto R
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	if dw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	bq = 0
	if y == bq {
		L = v
		N = w
		O = x
		P = z
		Q = A
		R = bq
		goto v
	}
	E = v
	F = w
	G = x
	H = y
	I = z
	J = A
	K = bq
k:
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		L = E
		N = F
		O = G
		P = I
		Q = J
		R = K
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		L = E
		N = F
		O = G
		P = I
		Q = J
		R = K
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	L = E
	N = F
	O = G
	P = I
	Q = J
	R = K
v:
	if Q == 0 {
		goto w
	}
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dz {
		goto w
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA
	if dA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if R == 0 {
		aj = L
		ak = N
		al = O
		am = P
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dB {
		aj = L
		ak = N
		al = O
		am = P
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dC
	if dC != 0 {
		aj = L
		ak = N
		al = O
		am = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aj = L
	ak = N
	al = O
	am = P
l:
	dD = m.G1
	Fn8873(m, dD+12080, al, dD+775)
	a = m.M
	V = aj
	W = 0
	X = ak
	Y = am
S:
	if X == 0 {
		goto x
	}
	dE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dE {
		goto x
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dF
	if dF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if V == 0 {
		goto y
	}
	dG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dG {
		goto y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dH
	if dH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if Y == 0 {
		goto z
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dI {
		goto z
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dJ
	if dJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aI == 0 {
		goto A
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dK {
		goto A
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dL
	if dL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		ao = W
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dM {
		ao = W
		goto e
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dN
	if dN != 0 {
		ao = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ao = W
	goto e
T:
	by = (2 - l2) & 3
	if by == 0 {
		aV = l2
		goto aN
	}
	aT = l2
	aU = b + 120 + l2<<2
	bz = by
aO:
	d2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if d2 == 0 {
		an = aT
		goto b
	}
	bA = aT + 1
	bB = bz + -1
	if bB != 0 {
		aT = bA
		aU = aU + 4
		bz = bB
		goto aO
	}
	aV = bA
aN:
	if uint32(l2+1) < 3 {
		goto f
	}
	S = aV
	T = b + 120 + aV<<2
aP:
	d3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if d3 == 0 {
		an = S
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if d4 != 0 {
		goto aQ
	}
	an = S + 1
	goto b
an:
	aS = 0
	d0 = m.G1
	d1 = Fn8992(m, l3, bt, b+104, aS, b+120, l2, ap, d0+12130, aS)
	a = m.M
	if d1 < aS {
		goto c
	}
	goto T
D:
	if l2 != 2 {
		goto ap
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bw {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bw + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	goto f
E:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bv {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bv + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = 0
	dV = m.G1
	dW = Fn8992(m, l3, bt, b+104, aP, b+120, l2, ap, dV+12130, aP)
	a = m.M
	if dW < aP {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto T
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bu {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bu + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	goto E
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if d5 == 0 {
		goto aq
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if d6 == 0 {
		goto ar
	}
	bC = S + 4
	if bC != 2 {
		S = bC
		T = T + 16
		goto aP
	}
	goto f
o:
	br = 0
	aj = br
	ak = br
	al = 546
	am = br
	goto l
as:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aV
	}
	ea = m.G11
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bF, eb)
	a = m.M
	if ec == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bG = Fn8880(m, aW)
	a = m.M
	if bG == 0 {
		goto o
	}
	q = bG
	goto F
at:
	aX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bH {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bH + 1
aW:
	bI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bI {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bI + 1
aX:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	aa = aX
	bL = b + 104
	U = aY
	bM = 2
	goto au
V:
	if 1073741823 < a0 {
		aw = at
		d = au
		ab = av
		goto p
	}
	bZ = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		aw = at
		d = au
		ab = av
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aw = at
	d = au
	ab = av
	goto p
aw:
	bW = 546
	bX = 0
	ar = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if ar != 0 {
		goto aY
	}
	as = 0
	v = as
	t = k
	w = bX
	x = bW
	y = as
	z = as
	A = as
	goto a
ax:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	bV = 0
	a0 = bU
	at = bV
	au = k
	av = bV
	goto V
aY:
	eh = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+112))
	if bY == 0 {
		aZ = 0
		v = aZ
		t = k
		w = bX
		x = bW
		y = ar
		z = aZ
		A = aZ
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	a0 = ei
	at = -1
	au = ar
	av = bY
	goto V
B:
	E = bm
	F = bn
	G = bo
	H = d
	I = h
	J = bp
	K = 0
	goto k
aZ:
	bm = f
	bn = g
	bo = 546
	bp = bk
	goto B
W:
	bl = 546
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		E = f
		F = g
		G = bl
		H = d
		I = h
		J = aG
		K = aH
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = du
	if du != 0 {
		E = f
		F = g
		G = bl
		H = d
		I = h
		J = aG
		K = aH
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	E = f
	F = g
	G = bl
	H = d
	I = h
	J = aG
	K = aH
	goto k
X:
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto Y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	e0 = Fn8997(m)
	a = m.M
	if e0 != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = do
	dr = m.G1
	if s != 0 {
		goto a1
	}
	ds = 30796
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dr + ds
	e1 = m.G25
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, dr+60307, b+32)
	a = m.M
a0:
	bk = 0
	if s == bk {
		goto aZ
	}
	aG = bk
	aH = 0
	goto W
Z:
	v = c
	t = dl
	w = i
	x = dm
	y = d
	z = dn
	A = 0
	goto a
aa:
	dl = dj
	dm = 548
	dn = dk
	goto Z
ab:
	dh = dg
	di = 0
	goto aM
a3:
	dg = 549
	goto ab
ac:
	goto a3
ad:
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	ax = c
	ay = B
	az = i
	h = df
	goto q
C:
	bm = c
	bn = i
	bo = bd
	bp = 0
	goto B
a4:
	bd = 551
	goto C
g:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto ae
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < b9 {
		V = f
		W = b8
		X = g
		Y = h
		goto S
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9 + 1
	V = f
	W = ca
	X = g
	Y = h
	goto S
ay:
	b4 = m.T0[ab].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b4 != 0 {
		e = b4
		B = r
		goto aA
	}
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto g
	}
	em = m.G22
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = Fn8895(m, b5, en)
	a = m.M
	if eo != 0 {
		goto a5
	}
	bm = f
	bn = g
	bo = 546
	bp = 0
	goto B
H:
	*(*int32)(unsafe.Add(a, uint32(a4))) = b3 + 1
	a5 = a4
	goto I
az:
	if b0 <= r {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b2 {
		a5 = a3
		goto I
	}
	b3 = b2
	a4 = a3
	goto H
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
M:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	c = cv
	i = cx
	goto h
a6:
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto af
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	ez = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ez)+112))
	s = m.T0[ba].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if s != 0 {
		goto a7
	}
	do = 0
	goto X
ag:
	v = f
	t = e
	w = g
	x = 546
	y = d
	z = h
	A = 0
	goto a
aC:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto a6
	}
	goto ag
K:
	*(*int32)(unsafe.Add(a, uint32(a9))) = co + 1
	ad = a9
	ae = cn
	goto L
a8:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cl + 1
a9:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741824 <= cm {
		ad = a8
		ae = aB
		goto L
	}
	a9 = a8
	cn = aB
	co = cm
	goto K
J:
	if ac < 3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	es = m.G1
	et = m.G25
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, es+124907, b)
	a = m.M
	goto ag
aB:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ch == 2 {
		goto a8
	}
	ac = ch
	goto J
ba:
	a7 = 0
	ci = 546
	if ac < a7 {
		v = f
		t = e
		w = g
		x = ci
		y = d
		z = h
		A = a7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	cj = m.G1
	if ac != 0 {
		goto bb
	}
	ck = 30796
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj + ck
	ew = m.G25
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cj+60307, b+16)
	a = m.M
	v = f
	t = e
	w = g
	x = ci
	y = d
	z = h
	A = a7
	goto a
bb:
	ck = 125401
	goto bc
a7:
	af = m.T0[ba].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if af == 0 {
		do = 1
		goto X
	}
	eA = m.T0[ba].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	eB = Fn8996(m, eA)
	a = m.M
	if !(0 <= eB) {
		aG = af
		aH = l
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		c = af
		i = s
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		c = af
		i = s
		goto h
	}
	cv = af
	cw = l
	cx = s
	goto M
aE:
	cG = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[257])))
	bc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[259])))
	eH = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eG, bc, eH)
	a = m.M
	if ag == 0 {
		goto bd
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		C = ag
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH + 1
	C = ag
ah:
	cK = m.Env.PyObject_IsInstance(m, c, C)
	a = m.M
	if cK != -1 {
		goto be
	}
	dl = C
	dm = 551
	dn = h
	goto Z
aG:
	aC = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aC == 0 {
		bd = 548
		goto C
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eF)+112))
	if cF != 0 {
		n = aC
		be = -1
		aE = cF
		goto N
	}
	dj = aC
	dk = h
	goto aa
ai:
	goto a4
bd:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bf
	}
	eI = m.G11
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cI, eJ)
	a = m.M
	if eK == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cJ = Fn8880(m, bc)
	a = m.M
	if cJ == 0 {
		goto ai
	}
	C = cJ
	goto ah
be:
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cL {
		goto aj
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cM
	if cM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	if cK == 0 {
		f = c
		g = i
		r = B
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cN + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	aD = m.Env.PyObject_VectorcallMethod(m, eM, b+104, int32(-2147483646), int32(0))
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	if aD == 0 {
		bd = 552
		goto C
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cQ {
		f = c
		g = i
		r = B
		goto r
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR
	if cR != 0 {
		f = c
		g = i
		r = B
		goto r
	}
	de = aD
	df = h
	goto ad
j:
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		ax = c
		ay = B
		az = i
		h = o
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		ax = c
		ay = B
		az = i
		h = o
		goto q
	}
	de = n
	df = o
	goto ad
aH:
	cW = m.T0[aE].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if cW != 0 {
		ah = p
		u = cW
		goto aJ
	}
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto j
	}
	eQ = m.G22
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = Fn8895(m, cX, eR)
	a = m.M
	if eS == 0 {
		dj = n
		dk = o
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(bh))) = cV + 1
	bi = bh
	goto P
aI:
	if cS <= p {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n+16+p<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cU {
		bi = bg
		goto P
	}
	cV = cU
	bh = bg
	goto O
aK:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bh
	}
	eV = m.G11
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, c4, eW)
	a = m.M
	if eX == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	c5 = Fn8880(m, bj)
	a = m.M
	if c5 == 0 {
		goto ac
	}
	D = c5
	goto Q
aL:
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	if c6 == 0 {
		p = ah
		o = u
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c9 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	aF = m.Env.PyObject_VectorcallMethod(m, eZ, b+104, int32(-2147483646), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if aF == 0 {
		dg = 550
		goto ab
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		p = ah
		o = u
		goto i
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dd
	if dd != 0 {
		p = ah
		o = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	p = ah
	o = u
	goto i
a1:
	ds = 125401
	goto a2
}
func Fn9616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cT, b, aD, aE, n, ae, cU, af, ag, aF, ah, aG, ai, aH, aI int32
	var aJ, cV, aK, cW, aL, cX, aM, cY, aN, H, aO, aP, aj, ak, cZ, al int32
	var am, q, r, c0, c1, c2, c3, aQ, an, aR, ao, aS, ap, aT, c4, aU int32
	var c5, aV, I, c6, aW, aq, c7, c8, J, c9, da, w, ar, aX, aY, K int32
	var db, dc, dd, c, aZ, a0, a1, de, df, L, a2, a3, a4, a5, dg, a6 int32
	var dh, a7, di, dj, e, dk, dl, dm, dn, a8, a9, ba, bb, bc, bd, be int32
	var do, dp, N, bf, bg, bh, bi, bj, bk, dq, dr, O, bl, bm, bn, bo int32
	var bp, ds, as, dt, x, bq, br, du, dv, dw, bs, j, dx, bt, dy, bu int32
	var dz, dA, k, bv, bw, dB, dC, at, au, bx, by, bz, bA, s, bB, y int32
	var bC, bD, d, bE, bF, bG, bH, dD, bI, dE, bJ, dF, dG, f, dH, dI int32
	var dJ, dK, bK, bL, bM, bN, dL, bO, dM, bP, dN, dO, p, dP, bQ, bR int32
	var bS, dQ, av, dR, z, bT, bU, dS, dT, dU, bV, h, dV, bW, dW, bX int32
	var dX, dY, i, P, bY, dZ, bZ, d0, b0, d1, d2, t, d3, d4, aw, ax int32
	var b1, b2, b3, b4, A, b5, u, b6, b7, Q, b8, b9, ca, cb, cc, cd int32
	var ce, cf, d5, cg, d6, ch, d7, d8, d9, ea, ci, cj, ck, ay, cl, l int32
	var cm, R, S, T, cn, co, B, C, D, cp, cq, cr, cs, ct, E, v int32
	var cu, az, eb, aA, aB, U, cv, g, cw, o, V, cx, cy, W, cz, cA int32
	var X, cB, cC, Y, cD, cE, cF, cG, F, Z, ec, ed, ee, aa, cH, cI int32
	var ab, cJ, cK, ac, cL, cM, ad, cN, cO, cP, cQ, cR, G int32
	var cS, ef, eg int64
	_, _ = dd, ee
	aC = 0
	cT = m.G0
	b = cT - 112
	m.G0 = b
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	aD = 3
	if aD < l2 {
		goto V
	}
	aE = aD
W:
	n = m.Env.PyTuple_FromArray(m, l1+12, aE+-3)
	a = m.M
	if n == 0 {
		G = aC
		goto e
	}
	ae = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	ef = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eg
	if l3 == 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto v
	}
	if af == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
X:
	aI = 3
	if l2 < aI {
		goto ad
	}
	aJ = aI
ae:
	cV = m.G1
	aK = 0
	cW = Fn9492(m, l3, l1+l2<<2, b+80, 0, b+64, aJ, af, cV+20435, aK)
	a = m.M
	if cW < aK {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL != 0 {
		H = aL
		goto af
	}
	cX = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aM {
		goto ag
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM + 1
ag:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	H = aN
af:
	if 2 < l2 {
		I = H
		goto f
	}
	aO = 3
	aP = l2 & aO
	if aP == aO {
		am = l2
		goto ah
	}
	aj = b + 64 + l2<<2
	ak = 0
ai:
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cZ == 0 {
		goto aj
	}
	al = ak + 1
	if aP^al != 3 {
		aj = aj + 4
		ak = al
		goto ai
	}
	am = l2 + al
ah:
	if uint32(l2) < 3 {
		I = H
		goto f
	}
	q = am
	r = b + 64 + am<<2
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c0 == 0 {
		F = q
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if c1 != 0 {
		goto al
	}
	F = q + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 20435
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 30796
	ec = m.G10
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, Z+124823, b+32)
	a = m.M
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cH {
		goto h
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI
	if cI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cM
	if cM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	cR = m.G1
	Fn9193(m, cR+20401, 804, cR+967)
	a = m.M
	G = aC
e:
	m.G0 = b + 112
	return G
V:
	aE = l2
	goto W
am:
	F = q + 2
	goto g
an:
	F = q + 3
	goto g
aj:
	F = l2 + ak
	goto g
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto p
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		goto q
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= cF {
		G = o
		goto e
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		G = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	G = o
	goto e
a:
	cw = m.G1
	Fn9193(m, cw+20401, g, cw+967)
	a = m.M
	o = 0
	goto c
ao:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	L = m.Env.PyObject_VectorcallMethod(m, df, b+80, int32(-2147483647), a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if L != 0 {
		goto aq
	}
	g = 811
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 20435
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 30796
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, K+124823, b)
	a = m.M
	goto h
f:
	c6 = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c6 != aW {
		goto ao
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	J = 810
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	w = Fn9203(m, da, b+84, -2147483647, aq)
	a = m.M
	if w == aq {
		g = J
		goto a
	}
	ar = 0
	Fn9242(m, w, ar, ar, ar)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		g = J
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		g = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = J
	goto a
u:
	if l2 < 3 {
		goto ar
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aT + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	c4 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aU {
		goto av
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aU + 1
av:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	I = aV
	goto f
ad:
	aJ = l2
	goto ae
al:
	c2 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if c2 == 0 {
		goto am
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if c3 == 0 {
		goto an
	}
	aQ = q + 4
	if aQ != 3 {
		q = aQ
		r = r + 16
		goto ak
	}
	I = H
	goto f
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	dg = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[266])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if a7 == 0 {
		goto aw
	}
	di = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	e = di
ax:
	if e != 0 {
		goto ay
	}
	g = 812
	goto a
aw:
	dj = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	e = dj
	goto ax
ay:
	dk = m.G31
	if e == dk {
		goto z
	}
	dl = m.G30
	if e == dl {
		goto z
	}
	dm = m.G5
	if e != dm {
		goto az
	}
z:
	dn = m.G31
	ba = base.B2i32(e == dn)
aA:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if ba == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
aB:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	N = m.Env.PyObject_VectorcallMethod(m, dp, b+80, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if N != 0 {
		goto aC
	}
	g = 813
	goto a
C:
	if 1073741823 < aA {
		o = U
		goto c
	}
	cv = aA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cv
	if cv != 0 {
		o = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	o = U
	goto c
D:
	eb = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = eb
	aB = az
	U = 0
	goto C
d:
	cu = m.G1
	Fn9193(m, cu+20401, E, cu+967)
	a = m.M
	if v != 0 {
		az = v
		goto D
	}
	o = 0
	goto c
E:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	E = cr
	v = ct
	goto d
r:
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cp {
		E = B
		v = D
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cq
	if cq != 0 {
		E = B
		v = D
		goto d
	}
	cr = B
	cs = C
	ct = D
	goto E
az:
	a8 = 0
	a9 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a8 <= a9 {
		ba = a9
		goto aA
	}
	B = 812
	C = e
	D = a8
	goto r
i:
	bp = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[268])))
	as = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[269])))
	dt = *(*int32)(unsafe.Add(a, uint32(as)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ds, as, dt)
	a = m.M
	if x == 0 {
		goto aD
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		j = x
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bq + 1
	j = x
F:
	dx = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[270])))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bu == 0 {
		goto aE
	}
	dz = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, j, bt)
	a = m.M
	k = dz
aF:
	if k != 0 {
		goto aG
	}
	R = 815
	S = j
	T = 0
aH:
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		E = R
		v = T
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co == 0 {
		cr = R
		cs = S
		ct = T
		goto E
	}
	E = R
	v = T
	goto d
aC:
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	bk = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	O = m.Env.PyObject_VectorcallMethod(m, dr, b+80, int32(-2147483645), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if O == 0 {
		g = 814
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto i
aD:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto I
	}
	du = m.G11
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, br, dv)
	a = m.M
	if dw != 0 {
		goto aJ
	}
	g = 815
	goto a
I:
	bs = Fn9213(m, as)
	a = m.M
	if bs != 0 {
		j = bs
		goto F
	}
	g = 815
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aE:
	dA = m.Env.PyObject_GetAttr(m, j, bt)
	a = m.M
	k = dA
	goto aF
aG:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	dB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dC = m.G43
	if dB == dC {
		goto aK
	}
	s = 0
	bB = b + 80 | 4
	y = k
	bC = -2147483643
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bD = 0
	d = Fn9203(m, y, bB, bC, bD)
	a = m.M
	if s == bD {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if d != 0 {
		goto aM
	}
	g = 815
	goto a
aK:
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bx + 1
aN:
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < by {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = by + 1
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	s = au
	bB = b + 80
	y = at
	bC = 6
	goto aL
aM:
	dD = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[273])))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bJ == 0 {
		goto aP
	}
	dF = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	f = dF
aQ:
	if f != 0 {
		goto aR
	}
	l = 816
b:
	cm = m.G1
	Fn9193(m, cm+20401, l, cm+967)
	a = m.M
	az = d
	goto D
aP:
	dG = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	f = dG
	goto aQ
aR:
	dH = m.G31
	if f == dH {
		goto M
	}
	dI = m.G30
	if f == dI {
		goto M
	}
	dJ = m.G5
	if f != dJ {
		goto aS
	}
M:
	dK = m.G31
	bL = base.B2i32(f == dK)
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if bL == 0 {
		goto j
	}
	dL = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[273])))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bP == 0 {
		goto aU
	}
	dN = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	p = dN
aV:
	if p != 0 {
		goto aW
	}
	l = 817
	goto b
aS:
	bK = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bK {
		bL = bK
		goto aT
	}
	B = 816
	C = f
	D = d
	goto r
j:
	bS = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[268])))
	av = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[274])))
	dR = *(*int32)(unsafe.Add(a, uint32(av)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, av, dR)
	a = m.M
	if z == 0 {
		goto aX
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		h = z
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bT + 1
	h = z
O:
	dV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[275])))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bX == 0 {
		goto aY
	}
	dX = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, h, bW)
	a = m.M
	i = dX
aZ:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto a0
	}
	if 1073741823 < P {
		goto P
	}
	bY = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	dZ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[276])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if b0 == 0 {
		goto a1
	}
	d1 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	t = d1
a2:
	if t != 0 {
		goto a3
	}
	R = 818
	S = i
	T = d
	goto aH
aU:
	dO = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	p = dO
	goto aV
aW:
	dP = Fn9572(m, p)
	a = m.M
	if !(0 <= dP) {
		B = 817
		C = p
		D = d
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto j
aX:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto Q
	}
	dS = m.G11
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bU, dT)
	a = m.M
	if dU != 0 {
		goto a4
	}
	l = 818
	goto b
Q:
	bV = Fn9213(m, av)
	a = m.M
	if bV != 0 {
		h = bV
		goto O
	}
	l = 818
	goto b
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aY:
	dY = m.Env.PyObject_GetAttr(m, h, bW)
	a = m.M
	i = dY
	goto aZ
a0:
	ay = 818
	if 1073741823 < P {
		l = ay
		goto b
	}
	cl = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		l = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = ay
	goto b
a1:
	d2 = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	t = d2
	goto a2
a3:
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d4 = m.G43
	if d3 == d4 {
		goto a5
	}
	A = i
	b5 = b + 84
	u = 0
	b6 = -2147483646
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	b7 = 0
	Q = Fn9203(m, A, b5, b6, b7)
	a = m.M
	if u == b7 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cc {
		goto S
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cd
	if cd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if Q != 0 {
		goto a7
	}
	l = 818
	goto b
a5:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b1 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b1 + 1
a8:
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b2 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b2 + 1
a9:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	A = aw
	b5 = b + 80
	u = ax
	b6 = 3
	goto a6
a7:
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	d5 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[276])))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(d6)+76))
	if ch == 0 {
		goto ba
	}
	d7 = m.G31
	d8 = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, d, cg, d7)
	a = m.M
	ci = d8
bb:
	if 0 <= ci {
		goto bc
	}
	l = 819
	goto b
ba:
	d9 = m.G31
	ea = m.Env.PyObject_SetAttr(m, d, cg, d9)
	a = m.M
	ci = ea
	goto bb
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(cj <= 1073741823) {
		o = d
		goto c
	}
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	aA = ck
	aB = d
	U = d
	goto C
}
func Fn9622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, de, b, aU, aV, o, aW, as, at, aX, au, aY, av, aZ, a0, a1 int32
	var df, a2, dg, a3, a4, aw, ax, dh, ay, az, H, I, di, dj, dk, dl int32
	var a5, aA, a6, aB, a7, aC, a8, X, dm, dn, do, c, k, a9, ba, Y int32
	var bb, dp, dq, Z, bc, bd, be, bf, dr, bg, ds, bh, dt, du, f, aa int32
	var dv, dw, dx, dy, bi, bj, bk, bl, bm, bn, dz, dA, ab, bo, bp, bq int32
	var br, dB, dC, bs, dD, bt, dE, dF, O, dG, dH, bu, dI, bv, dJ, bw int32
	var bx, dK, dL, ac, by, bz, bA, bB, dM, bC, dN, aD, dO, P, bD, bE int32
	var dP, dQ, dR, dS, dT, bF, bG, bH, l, dU, bI, dV, bJ, dW, dX, g int32
	var dY, bK, bL, bM, bN, dZ, w, bO, d0, d1, Q, bP, bQ, bR, bS, bT int32
	var bU, aE, d2, d3, bV, d4, bW, d5, d6, bX, d7, bY, d8, d9, bZ, d int32
	var b0, ea, aF, eb, R, b1, b2, ec, ed, ee, b3, i, j, b4, n, ef int32
	var b5, eg, b6, eh, ei, e, b7, b8, ej, b9, ek, ca, el, em, h, ad int32
	var S, aG, x, cb, cc, p, cd, ce, en, cf, eo, ep, aH, cg, eq, er int32
	var es, et, aI, ch, J, ci, cj, ck, cl, eu, ev, aJ, aK, cm, cn, co int32
	var cp, cq, cr, y, K, ew, z, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, aL, cC, cD, cE, aM, aN, aO, aP, aQ, aR, aS, A, B, C, D int32
	var E, q, F, cF, cG, cH, cI, cJ, cK, cL, ae, af, ag, ah, ai, aj int32
	var cM, cN, r, s, t, u, v, cO, cP, cQ, cR, cS, cT, G, L, cU int32
	var aT, T, U, cV, cW, N, ak, cX, cY, al, cZ, c0, am, c1, c2, c3 int32
	var c4, V, an, ex, ey, ez, ao, c5, c6, ap, c7, c8, aq, c9, da, db int32
	var dc, dd, W int32
	var eA, eB int64
	_, _ = do, ez
	ar = 0
	de = m.G0
	b = de - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aU = 3
	if aU < l2 {
		goto ac
	}
	aV = aU
ad:
	o = m.Env.PyTuple_FromArray(m, l1+12, aV+-3)
	a = m.M
	if o == 0 {
		W = ar
		goto e
	}
	aW = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eB
	if l3 == 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto x
	}
	if as == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
ag:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aY {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aY + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
af:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
ae:
	a0 = 3
	if l2 < a0 {
		goto ak
	}
	a1 = a0
al:
	df = m.G1
	a2 = 0
	dg = Fn9492(m, l3, l1+l2<<2, b+64, 0, b+80, a1, as, df+34314, a2)
	a = m.M
	if dg < a2 {
		goto x
	}
	if 2 < l2 {
		goto f
	}
	a3 = 3
	a4 = l2 & a3
	if a4 == a3 {
		az = l2
		goto am
	}
	aw = b + 80 + l2<<2
	ax = 0
an:
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dh == 0 {
		goto ao
	}
	ay = ax + 1
	if a4^ay != 3 {
		aw = aw + 4
		ax = ay
		goto an
	}
	az = l2 + ay
am:
	if uint32(l2) < 3 {
		goto f
	}
	H = az
	I = b + 80 + az<<2
ap:
	di = *(*int32)(unsafe.Add(a, uint32(I)))
	if di == 0 {
		V = H
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dj != 0 {
		goto aq
	}
	V = H + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 34314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 30796
	ex = m.G10
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, an+124823, b+32)
	a = m.M
x:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c5 {
		goto h
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c6
	if c6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto j
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto k
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= db {
		goto y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dc
	if dc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	dd = m.G1
	Fn9193(m, dd+34280, 889, dd+967)
	a = m.M
	W = ar
e:
	m.G0 = b + 96
	return W
ac:
	aV = l2
	goto ad
ar:
	V = H + 2
	goto g
as:
	V = H + 3
	goto g
ao:
	V = l2 + ax
	goto g
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a9 + 1
at:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
au:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, dq, b+64, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if Z != 0 {
		goto av
	}
	i = k
	j = 890
a:
	b4 = m.G1
	Fn9193(m, b4+34280, j, b4+967)
	a = m.M
	T = i
	U = 0
A:
	cV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cV {
		N = U
		goto l
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cW
	if cW != 0 {
		N = U
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	N = U
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= c3 {
		W = N
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		W = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	W = N
	goto e
w:
	if l2 < 3 {
		goto aw
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a6 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a8 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	goto f
ak:
	a1 = l2
	goto al
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if dk == 0 {
		goto ar
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if dl == 0 {
		goto as
	}
	a5 = H + 4
	if a5 != 3 {
		H = a5
		I = I + 16
		goto ap
	}
	goto f
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 34314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 30796
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, X+124823, b)
	a = m.M
	goto h
b:
	cU = m.G1
	Fn9193(m, cU+34280, L, cU+967)
	a = m.M
	aT = 0
	if G == aT {
		N = aT
		goto l
	}
	T = G
	U = aT
	goto A
d:
	if t == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if s == 0 {
		G = r
		L = v
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cS {
		G = r
		L = v
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cT
	if cT != 0 {
		G = r
		L = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	G = r
	L = v
	goto b
B:
	cM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cM {
		r = ae
		s = ag
		t = ah
		u = ai
		v = aj
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cN
	if cN != 0 {
		r = ae
		s = ag
		t = ah
		u = ai
		v = aj
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	r = ae
	s = ag
	t = ah
	u = ai
	v = aj
	goto d
C:
	cL = 0
	ae = cH
	af = cI
	ag = cJ
	ah = cL
	ai = cL
	aj = cK
	goto B
c:
	cF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cF {
		goto D
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cG
	if cG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if B == 0 {
		r = A
		s = C
		t = D
		u = E
		v = F
		goto d
	}
	ae = A
	af = B
	ag = C
	ah = D
	ai = E
	aj = F
	goto B
r:
	A = d
	B = h
	C = p
	D = 0
	E = aS
	q = e
	F = S
	goto c
E:
	aR = 0
	if aP != 0 {
		A = aM
		B = aR
		C = aR
		D = aN
		E = aO
		q = aP
		F = aQ
		goto c
	}
	r = aM
	s = aR
	t = aN
	u = aO
	v = aQ
	goto d
s:
	ef = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[279])))
	eg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if b6 == 0 {
		goto aA
	}
	eh = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, n, b5)
	a = m.M
	e = eh
aB:
	if e != 0 {
		goto aC
	}
	cH = d
	cI = n
	cJ = 0
	cK = 902
	goto C
av:
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	dr = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[266])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bh == 0 {
		goto aD
	}
	dt = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	f = dt
aE:
	aa = 891
	if f == 0 {
		i = k
		j = aa
		goto a
	}
	dv = m.G31
	if f == dv {
		goto G
	}
	dw = m.G30
	if f == dw {
		goto G
	}
	dx = m.G5
	if f != dx {
		goto aF
	}
G:
	dy = m.G31
	bj = base.B2i32(f == dy)
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if bj == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	bn = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, dA, b+64, int32(-2147483645), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if ab != 0 {
		goto aI
	}
	i = k
	j = 892
	goto a
aD:
	du = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	f = du
	goto aE
t:
	b0 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[268])))
	aF = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[281])))
	eb = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aF, eb)
	a = m.M
	if R == 0 {
		goto aJ
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		n = R
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b1 + 1
	n = R
	goto s
u:
	dU = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[281])))
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bJ == 0 {
		goto aK
	}
	dW = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	g = dW
aL:
	dY = m.G5
	if g != 0 {
		goto aM
	}
	cH = dY
	cI = l
	cJ = 0
	cK = 898
	goto C
aN:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		i = k
		j = aa
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		i = k
		j = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = k
	j = aa
	goto a
aF:
	bi = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bi < 0 {
		goto aN
	}
	bj = bi
	goto aG
i:
	dB = m.G5
	if k != dB {
		d = k
		goto t
	}
	dC = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[282])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bt == 0 {
		goto aO
	}
	dE = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, bs)
	a = m.M
	O = dE
aP:
	dG = m.G5
	if O != 0 {
		goto aQ
	}
	i = dG
	j = 894
	goto a
aI:
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto i
aO:
	dF = m.Env.PyObject_GetAttr(m, c, bs)
	a = m.M
	O = dF
	goto aP
aQ:
	dH = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bu {
		goto J
	}
	dI = m.G5
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = bv
	if bv != 0 {
		goto J
	}
	dJ = m.G5
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
J:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aR:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, dL, b+64, int32(-2147483647), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if ac == 0 {
		i = O
		j = 896
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
L:
	dM = m.G5
	if O != dM {
		d = O
		goto t
	}
	bC = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[268])))
	aD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[284])))
	dO = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aD, dO)
	a = m.M
	if P == 0 {
		goto aS
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		l = P
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bD + 1
	l = P
	goto u
aS:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto M
	}
	dP = m.G11
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.G5
	dS = m.Env.PyErr_GivenExceptionMatches(m, bE, dQ)
	a = m.M
	if dS != 0 {
		goto aT
	}
	i = dR
	j = 898
	goto a
M:
	dT = m.G5
	bF = Fn9213(m, aD)
	a = m.M
	if bF != 0 {
		l = bF
		goto u
	}
	i = dT
	j = 898
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aK:
	dX = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	g = dX
	goto aL
aM:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bM + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bN = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	w = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[286])))
	if w == 0 {
		aE = g
		goto aV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bO + 1
aW:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[287])))
	Q = m.Env.PyObject_VectorcallMethod(m, d1, b+64, int32(-2147483647), w)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if Q != 0 {
		goto aX
	}
	aE = 0
aV:
	d2 = m.G5
	aM = d2
	aN = aE
	aO = 0
	aP = aE
	aQ = 898
	goto E
aX:
	d3 = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bV {
		goto R
	}
	d4 = m.G5
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = bW
	if bW != 0 {
		goto R
	}
	d5 = m.G5
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
R:
	d6 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[282])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d7)+76))
	if bY == 0 {
		goto aY
	}
	d8 = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, c, bX, Q)
	a = m.M
	bZ = d8
aZ:
	if 0 <= bZ {
		d = Q
		goto t
	}
	i = Q
	j = 901
	goto a
aY:
	d9 = m.Env.PyObject_SetAttr(m, c, bX, Q)
	a = m.M
	bZ = d9
	goto aZ
aJ:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto S
	}
	ec = m.G11
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, b2, ed)
	a = m.M
	if ee != 0 {
		goto a0
	}
	G = d
	L = 902
	goto b
S:
	b3 = Fn9213(m, aF)
	a = m.M
	if b3 != 0 {
		n = b3
		goto s
	}
	G = d
	L = 902
	goto b
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aA:
	ei = m.Env.PyObject_GetAttr(m, n, b5)
	a = m.M
	e = ei
	goto aB
aC:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	ej = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[288])))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if ca == 0 {
		goto a1
	}
	el = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	h = el
a2:
	ad = 0
	S = 903
	if h != 0 {
		goto a3
	}
	aG = 0
	A = d
	B = aG
	C = aG
	D = ad
	E = aG
	q = e
	F = S
	goto c
a1:
	em = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	h = em
	goto a2
a3:
	x = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if x == 0 {
		cb = 0
		A = d
		B = h
		C = cb
		D = ad
		E = cb
		q = e
		F = S
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cc + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Y
	p = m.Env.PyNumber_Add(m, x, o)
	a = m.M
	if p == 0 {
		A = d
		B = h
		C = 0
		D = ad
		E = x
		q = e
		F = S
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(en)+64))
	if cf == 0 {
		goto a5
	}
	eo = m.G1
	ep = m.Env.Py_EnterRecursiveCall(m, eo+19531)
	a = m.M
	if ep == 0 {
		goto a6
	}
	A = d
	B = h
	C = p
	D = ad
	E = 0
	q = e
	F = S
	goto c
V:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	eu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ev = m.G43
	if eu == ev {
		goto a7
	}
	cq = b + 68
	cr = -2147483647
	y = 0
	K = e
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	ew = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[289])))
	if z != 0 {
		goto a9
	}
	cC = y
	cD = J
	cE = K
ba:
	aM = d
	aN = cC
	aO = cD
	aP = cE
	aQ = 902
	goto E
a5:
	aI = 0
	ch = m.Env.PyObject_Call(m, h, p, aI)
	a = m.M
	if ch == aI {
		aS = aI
		goto r
	}
	J = ch
	goto V
a6:
	aH = 0
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, h, p, aH)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cg != 0 {
		J = cg
		goto V
	}
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq != 0 {
		aS = aH
		goto r
	}
	er = m.G1
	es = m.G12
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	m.Env.PyErr_SetString(m, et, er+56327)
	a = m.M
	aS = aH
	goto r
a7:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cm {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cm + 1
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cn + 1
bc:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	cq = b + 64
	cr = 2
	y = aK
	K = aJ
	goto a8
a9:
	cs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cs {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cs + 1
bd:
	ct = m.Env.PyObject_Vectorcall(m, K, cq, cr, z)
	a = m.M
	if y == 0 {
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		goto v
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		goto ab
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cB
	if cB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	if ct != 0 {
		T = d
		U = ct
		goto A
	}
	aL = 0
	cC = aL
	cD = aL
	cE = aL
	goto ba
}
func Fn9651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, cN, b, at, T, aU, au, aV, av, aW, aw, aX, ax, aY, ay, aZ int32
	var az, cO, cP, aA, a0, aB, a1, aC, a2, aD, a3, aE, a4, U, cQ, cR int32
	var cS, aF, cT, cU, a5, aG, a6, aH, cV, a7, a8, aI, q, r, cW, cX int32
	var cY, cZ, a9, ba, V, H, W, aJ, c0, c1, c2, bb, bc, bd, o, be int32
	var c3, c4, bf, bg, bh, X, c5, c6, Y, c7, c8, I, s, bi, bj, c9 int32
	var bk, da, bl, db, dc, h, J, Z, bm, bn, bo, bp, dd, aK, de, K int32
	var bq, br, df, dg, dh, bs, i, di, bt, dj, bu, dk, dl, p, bv, bw int32
	var bx, by, bz, bA, bB, bC, aa, dm, dn, ab, do, dp, L, t, bD, bE int32
	var dq, dr, ds, dt, u, bF, du, dv, aL, j, bG, bH, bI, bJ, dw, dx int32
	var bK, dy, dz, dA, dB, aM, dC, dD, N, bL, bM, ac, v, bN, bO, bP int32
	var dE, dF, bQ, dG, w, bR, dH, dI, aN, k, bS, bT, bU, bV, dJ, dK int32
	var bW, dL, dM, dN, dO, aO, dP, dQ, O, bX, bY, ad, x, bZ, b0, dR int32
	var dS, dT, y, b1, dU, dV, aP, l, b2, b3, b4, b5, dW, dX, b6, dY int32
	var dZ, d0, d1, aQ, d2, d3, P, b7, b8, ae, z, b9, ca, cb, d4, d5 int32
	var cc, d6, A, cd, d7, d8, aR, n, ce, cf, cg, ch, d9, ea, ci, eb int32
	var ec, ed, ee, aS, ef, eg, Q, cj, ck, af, B, cl, cm, cn, co, cp int32
	var c, d, ag, ah, e, f, g, C, D, E, F, cq, G, ai, cr, cs int32
	var aj, ct, cu, ak, cv, cw, al, cx, cy, am, cz, cA, R, an, eh, ei int32
	var ej, ao, cB, cC, ap, cD, cE, aq, cF, cG, ar, cH, cI, as, cJ, cK int32
	var cL, S int32
	var cM, ek, el, em int64
	_, _, _, _, _, _ = cS, dB, dO, d1, ee, ej
	aT = 0
	cN = m.G0
	b = cN - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cM
	at = m.G1
	ek = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = el
	em = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = em
	if l3 == aT {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
		goto r
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 5
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U + 25707
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U + 30796
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, U+124823, b+64)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ap == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cD {
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cE
	if cE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aq == 0 {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cF {
		goto k
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cG
	if cG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ar == 0 {
		goto l
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cH {
		goto l
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cI
	if cI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if as == 0 {
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		goto m
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cK
	if cK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	cL = m.G1
	Fn9193(m, cL+25673, 996, cL+967)
	a = m.M
	S = 0
g:
	m.G0 = b + 192
	return S
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao == 0 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cB {
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cC
	if cC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 5
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an + 25707
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an + 30796
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, an+124823, b+96)
	a = m.M
	goto e
V:
	R = r + 2
	goto c
W:
	R = r + 3
	goto c
h:
	ba = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[293])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	W = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[294])))
	c2 = m.Env.PyObject_GetOptionalAttr(m, c0, c1, b+128)
	a = m.M
	if c2 != 0 {
		goto X
	}
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bb {
		o = V
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bb + 1
	o = V
w:
	be = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[293])))
	bf = m.Env.PySequence_Contains(m, o, c4)
	a = m.M
	if be <= bf {
		goto Y
	}
	e = o
	f = be
	g = 997
b:
	C = e
	D = f
	E = g
	F = 0
d:
	Fn9145(m, C)
	a = m.M
	Fn9145(m, D)
	a = m.M
	Fn9145(m, F)
	a = m.M
	cq = m.G1
	Fn9193(m, cq+25673, E, cq+967)
	a = m.M
	G = 0
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ai == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aj == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ak == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if al == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if am == 0 {
		S = G
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cz {
		S = G
		goto g
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cA
	if cA != 0 {
		S = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	S = G
	goto g
y:
	a5 = (1 - l2) & 3
	if a5 == 0 {
		aI = l2
		goto Z
	}
	aG = b + 160 + l2<<2
	a6 = a5
	aH = l2
aa:
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cV == 0 {
		R = aH
		goto c
	}
	a7 = aH + 1
	a8 = a6 + -1
	if a8 != 0 {
		aG = aG + 4
		a6 = a8
		aH = a7
		goto aa
	}
	aI = a7
Z:
	if uint32(l2+-2) < 3 {
		goto h
	}
	q = b + 160 + aI<<2
	r = aI
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if cW == 0 {
		R = r
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cX != 0 {
		goto ac
	}
	R = r + 1
	goto c
S:
	aF = 0
	cT = m.G1
	cU = Fn9492(m, l3, aU, b+128, aF, b+160, l2, T, cT+25707, aF)
	a = m.M
	if cU < aF {
		goto e
	}
	goto y
r:
	if l2 != 5 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a1 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a1 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a4 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a4 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aE
	goto h
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ay
	az = 0
	cO = m.G1
	cP = Fn9492(m, l3, aU, b+128, az, b+160, l2, T, cO+25707, az)
	a = m.M
	if cP < az {
		goto e
	}
	if 4 < uint32(l2) {
		goto h
	}
	goto y
t:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aY + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ax
	goto s
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aX + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	goto t
v:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aW + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	goto u
T:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aV + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	goto v
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cY == 0 {
		goto V
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cZ == 0 {
		goto W
	}
	a9 = r + 4
	if a9 != 5 {
		q = q + 16
		r = a9
		goto ab
	}
	goto h
X:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bc != 0 {
		o = bc
		goto w
	}
	bd = 0
	e = bd
	f = bd
	g = 997
	goto b
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto z
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if bf != 0 {
		goto an
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	Y = 998
	c7 = m.G25
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	I = Fn9203(m, c8, b+132, -2147483647, X)
	a = m.M
	if I == X {
		bm = Y
		bn = X
		goto A
	}
	s = 0
	Fn9242(m, I, s, s, s)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		c = s
		d = Y
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	if bj != 0 {
		c = s
		d = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = s
	f = 0
	g = Y
	goto b
i:
	e = 0
	f = ag
	g = ah
	goto b
a:
	e = c
	f = 0
	g = d
	goto b
ao:
	bp = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[268])))
	aK = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[296])))
	de = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aK, de)
	a = m.M
	if K == 0 {
		goto ap
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		i = K
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bq + 1
	i = K
B:
	di = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[297])))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bu == 0 {
		goto aq
	}
	dk = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, i, bt)
	a = m.M
	p = dk
ar:
	if p == 0 {
		C = h
		D = i
		E = J
		F = Z
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bx = 0
	by = Fn9500(m, h, p)
	a = m.M
	if bx <= by {
		goto as
	}
	C = h
	D = bx
	E = J
	F = p
	goto d
A:
	bo = 0
	C = bo
	D = bo
	E = bm
	F = bn
	goto d
an:
	c9 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[298])))
	da = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bl == 0 {
		goto at
	}
	db = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, aJ, bk)
	a = m.M
	h = db
au:
	J = 999
	Z = 0
	if h != 0 {
		goto ao
	}
	bm = J
	bn = Z
	goto A
at:
	dc = m.Env.PyObject_GetAttr(m, aJ, bk)
	a = m.M
	h = dc
	goto au
ap:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto D
	}
	df = m.G11
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, br, dg)
	a = m.M
	if dh != 0 {
		goto av
	}
	C = h
	D = 0
	E = J
	F = Z
	goto d
D:
	bs = Fn9213(m, aK)
	a = m.M
	if bs != 0 {
		i = bs
		goto B
	}
	C = h
	D = 0
	E = J
	F = Z
	goto d
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aq:
	dl = m.Env.PyObject_GetAttr(m, i, bt)
	a = m.M
	p = dl
	goto ar
as:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto F
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if by != 0 {
		goto aw
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	ab = 1000
	do = m.G25
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	L = Fn9203(m, dp, b+132, -2147483647, aa)
	a = m.M
	if L == aa {
		c = aa
		d = ab
		goto a
	}
	t = 0
	Fn9242(m, L, t, t, t)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		c = t
		d = ab
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		c = t
		d = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	e = t
	f = 0
	g = ab
	goto b
aw:
	dq = m.G5
	if H == dq {
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+87)))
	if ds&1 != 0 {
		goto ax
	}
	dt = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[300])))
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bF + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	aL = 0
	j = m.Env.PyObject_VectorcallMethod(m, dv, b+128, int32(-2147483646), aL)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	bI = 1004
	if j == 0 {
		c = aL
		d = bI
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dw = m.G17
	if bJ == dw {
		goto I
	}
	dx = m.G5
	if j == dx {
		goto I
	}
	bK = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK + 30862
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, bK+30561, b+32)
	a = m.M
	e = aL
	f = j
	g = bI
	goto b
G:
	dR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+87)))
	if dS&1 != 0 {
		goto az
	}
	dT = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[302])))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	aP = 0
	l = m.Env.PyObject_VectorcallMethod(m, dV, b+128, int32(-2147483646), aP)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	b4 = 1010
	if l == 0 {
		c = aP
		d = b4
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G17
	if b5 == dW {
		goto K
	}
	dX = m.G5
	if l == dX {
		goto K
	}
	b6 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6 + 30862
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dY
	dZ = m.G10
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, b6+30561, b)
	a = m.M
	e = aP
	f = l
	g = b4
	goto b
ax:
	bP = 0
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[303])))
	bQ = Fn9644(m, H, dF)
	a = m.M
	if bP <= bQ {
		goto aB
	}
	e = bP
	f = 0
	g = 1005
	goto b
I:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	N = Fn9203(m, dD, b+132, -2147483647, aM)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	ac = 1003
	if N == 0 {
		c = aM
		d = ac
		goto a
	}
	v = 0
	Fn9242(m, N, v, v, v)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		c = v
		d = ac
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		c = v
		d = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	e = v
	f = 0
	g = ac
	goto b
aB:
	if bQ == 0 {
		goto G
	}
	dG = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[300])))
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bR + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	aN = 0
	k = m.Env.PyObject_VectorcallMethod(m, dI, b+128, int32(-2147483646), aN)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	bU = 1007
	if k == 0 {
		ag = aN
		ah = bU
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dJ = m.G17
	if bV == dJ {
		goto aD
	}
	dK = m.G5
	if k != dK {
		bW = m.G1
		dL = *(*int32)(unsafe.Add(a, uint32(bV)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW + 30862
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = dL
		dM = m.G10
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		dO = m.Env.PyErr_Format(m, dN, bW+30561, b+48)
		a = m.M
		e = k
		f = aN
		g = bU
		goto b
	}
aD:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	dP = m.G25
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	O = Fn9203(m, dQ, b+132, -2147483647, aO)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	ad = 1006
	if O == 0 {
		ag = aO
		ah = ad
		goto i
	}
	x = 0
	Fn9242(m, O, x, x, x)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		c = x
		d = ad
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		c = x
		d = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	e = x
	f = 0
	g = ad
	goto b
az:
	cb = 0
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[303])))
	cc = Fn9652(m, W, d5)
	a = m.M
	if cb <= cc {
		goto aE
	}
	e = cb
	f = 0
	g = 1012
	goto b
K:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	P = Fn9203(m, d3, b+132, -2147483647, aQ)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	ae = 1009
	if P == 0 {
		c = aQ
		d = ae
		goto a
	}
	z = 0
	Fn9242(m, P, z, z, z)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		c = z
		d = ae
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		c = z
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	e = z
	f = 0
	g = ae
	goto b
aE:
	if cc == 0 {
		goto aF
	}
	d6 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[302])))
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cd {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cd + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	aR = 0
	n = m.Env.PyObject_VectorcallMethod(m, d8, b+128, int32(-2147483646), aR)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto P
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	cg = 1014
	if n == 0 {
		ag = aR
		ah = cg
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d9 = m.G17
	if ch == d9 {
		goto Q
	}
	ea = m.G5
	if n == ea {
		goto Q
	}
	ci = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci + 30862
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eb
	ec = m.G10
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, ci+30561, b+16)
	a = m.M
	e = n
	f = aR
	g = cg
	goto b
aF:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		G = cn
		goto x
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = co + 1
	G = cp
	goto x
Q:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	ef = m.G25
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	Q = Fn9203(m, eg, b+132, -2147483647, aS)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	af = 1013
	if Q == 0 {
		ag = aS
		ah = af
		goto i
	}
	B = 0
	Fn9242(m, Q, B, B, B)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		c = B
		d = af
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		c = B
		d = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = B
	f = 0
	g = af
	goto b
}
func Fn9694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, dm, b, d, dn, do, aP, dp, dq, dr, ds, aQ, ao, dt, aR, du int32
	var dv, h, aS, dw, ap, dx, D, aT, aU, dy, dz, dA, aV, i, dB, aW int32
	var dC, aX, dD, dE, o, aY, aZ, a0, a1, a2, a3, a4, a5, a6, dF, a7 int32
	var dG, W, dH, dI, dJ, a8, t, dK, dL, E, a9, ba, bb, bc, dM, dN int32
	var F, bd, be, X, aq, bf, bg, dO, dP, G, dQ, dR, dS, dT, bh, bi int32
	var bj, ar, dU, dV, Y, dW, dX, H, as, bk, bl, dY, dZ, I, d0, d1 int32
	var d2, d3, bm, bn, at, d4, d5, Z, d6, d7, J, au, bo, bp, bq, d8 int32
	var av, d9, K, br, bs, ea, eb, ec, bt, j, ed, ee, aw, ax, bu, bv int32
	var bw, bx, L, u, by, bz, ef, bA, aa, bB, bC, bD, bE, bF, bG, p int32
	var bH, eg, eh, ei, ej, ek, el, bI, em, q, bJ, en, eo, N, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, ep, ab, bS, bT, e, bU, eq, er, bV, bW int32
	var ac, bX, es, bY, ay, bZ, b0, O, et, eu, ev, ew, az, b1, b2, b3 int32
	var ex, ey, ez, ad, b4, aA, b5, aB, b6, b7, P, Q, b8, b9, f, ca int32
	var cb, eA, aC, n, R, cc, eB, eC, cd, ce, cf, cg, ch, S, T, eD int32
	var ci, aD, eE, cj, eF, eG, g, eH, eI, eJ, eK, ck, cl, cm, cn, co int32
	var v, cp, cq, eL, eM, cr, cs, ct, aE, cu, cv, cw, eN, aF, eO, U int32
	var cx, cy, eP, eQ, eR, cz, k, eS, cA, eT, cB, eU, eV, l, cC, cD int32
	var eW, eX, aG, aH, cE, cF, cG, cH, V, w, cI, cJ, eY, eZ, e0, e1 int32
	var e2, cK, ae, cL, cM, cN, cO, cP, cQ, af, aI, cR, e3, cS, aJ, cT int32
	var e4, cU, ag, cV, cW, cX, cY, cZ, c0, e5, c1, c2, e6, e7, e8, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, aK, ah, aL, aM, aN, dc, dd, ai int32
	var aj, ak, al, de, df, x, y, z, A, B, C, dg, dh, r, s, am int32
	var an, di, dj, c, e9, dk, fa, dl int32
	_, _, _ = ew, ez, e8
	aO = 0
	dm = m.G0
	b = dm - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dn {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		dl = aO
	}
ah:
	m.G0 = b + 96
	return dl
l:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dl = fa
	goto ah
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	goto l
a:
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e9 == 0 {
		goto b
	}
	dk = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, dk+18048, c, dk+967)
	a = m.M
	goto b
m:
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < di {
		c = am
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dj
	if dj != 0 {
		c = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	c = am
	goto a
c:
	if s == 0 {
		c = r
		goto a
	}
	am = r
	an = s
	goto m
e:
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		r = B
		s = C
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dh
	if dh != 0 {
		r = B
		s = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = B
	s = C
	goto c
d:
	if x == 0 {
		r = y
		s = z
		goto c
	}
	A = x
	B = y
	C = z
	goto e
n:
	de = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < de {
		x = ai
		y = aj
		z = al
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = df
	if df != 0 {
		x = ai
		y = aj
		z = al
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	x = ai
	y = aj
	z = al
	goto d
o:
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		goto p
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dd
	if dd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if aM == 0 {
		x = aK
		y = aL
		z = aN
		goto d
	}
	ai = aK
	aj = aL
	ak = aM
	al = aN
	goto n
q:
	aK = c8
	ah = c9
	aL = da
	aM = db
	aN = 0
	goto o
r:
	c8 = 0
	c9 = c5
	da = c6
	db = c7
	goto q
s:
	c5 = c3
	c6 = c4
	c7 = 0
	goto r
t:
	c3 = h
	c4 = 1690
	goto s
u:
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto v
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	c0 = 1703
	e5 = Fn9576(m)
	a = m.M
	if e5 != 0 {
		r = c0
		s = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cX
	c1 = m.G1
	if n != 0 {
		goto ai
	}
	c2 = 30796
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c1 + c2
	e6 = m.G25
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, c1+60307, b+32)
	a = m.M
	r = c0
	s = n
	goto c
w:
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto x
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if cm == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cp {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cp + 1
ak:
	cq = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	cr = m.Env.PyObject_VectorcallMethod(m, eM, b+48, int32(-2147483646), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cs {
		goto y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if cr != 0 {
		goto al
	}
	c = 1710
	goto a
am:
	c3 = p
	c4 = 1703
	goto s
h:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eq = m.G21
	if bU == eq {
		goto an
	}
	er = m.G20
	if bU != er {
		goto ao
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bV != 2 {
		O = bV
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bX {
		bY = bW
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bX + 1
	es = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bY = es
ap:
	ay = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bZ <= 1073741823 {
		aB = ay
		b6 = bZ
		b7 = ac
		goto A
	}
	P = ay
	Q = ac
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		S = P
		T = Q
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 == 0 {
		cf = e
		cg = P
		ch = Q
		goto C
	}
	S = P
	T = Q
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	eD = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[266])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if cj == 0 {
		goto aq
	}
	eF = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, aD, ci)
	a = m.M
	g = eF
ar:
	if g != 0 {
		goto as
	}
	c = 1707
	goto a
D:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dZ = m.G5
	if dY == dZ {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d0 = m.G31
	if I == d0 {
		goto F
	}
	d1 = m.G30
	if I == d1 {
		goto F
	}
	d2 = m.G5
	if I != d2 {
		goto at
	}
F:
	d3 = m.G31
	bn = base.B2i32(I == d3)
au:
	if bn != 0 {
		goto E
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	Z = 1698
	d6 = m.G25
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	J = Fn9203(m, d7, b+52, -2147483647, at)
	a = m.M
	if J == at {
		c = Z
		goto a
	}
	au = 0
	Fn9242(m, J, au, au, au)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		c = Z
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		c = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = Z
	goto a
G:
	if bj != 0 {
		goto D
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	Y = 1694
	dW = m.G25
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	H = Fn9203(m, dX, b+52, -2147483647, ar)
	a = m.M
	if H == ar {
		c = Y
		goto a
	}
	as = 0
	Fn9242(m, H, as, as, as)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		c = Y
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		c = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = Y
	goto a
ag:
	if l2 != 0 {
		goto av
	}
	c = 1703
	goto a
af:
	do = m.G5
	if l2 == do {
		goto aw
	}
	aP = 1685
	if l2 == 0 {
		c = aP
		goto a
	}
	dp = m.G1
	dq = m.G10
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+79133)
	a = m.M
	c = aP
	goto a
aw:
	ds = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[298])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if aR == 0 {
		goto ax
	}
	du = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, ao, aQ)
	a = m.M
	h = du
ay:
	if h != 0 {
		goto az
	}
	c = 1690
	goto a
ax:
	dv = m.Env.PyObject_GetAttr(m, ao, aQ)
	a = m.M
	h = dv
	goto ay
az:
	aS = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[268])))
	ap = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[296])))
	dx = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dw, ap, dx)
	a = m.M
	if D == 0 {
		goto aA
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		i = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aT + 1
	i = D
H:
	dB = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[297])))
	dC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if aX == 0 {
		goto aB
	}
	dD = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	o = dD
aC:
	aY = 1690
	if o == 0 {
		c5 = h
		c6 = aY
		c7 = i
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	a1 = 0
	a2 = Fn9508(m, h, o)
	a = m.M
	if a2 < a1 {
		c8 = o
		c9 = h
		da = aY
		db = a1
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if a2 == 0 {
		goto aD
	}
	dF = m.G1
	a7 = 1691
	dG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = m.Env.PyObject_Repr(m, dG)
	a = m.M
	if W == 0 {
		c = a7
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[307])))
	dI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dJ = m.G17
	if dI == dJ {
		t = W
		goto aE
	}
	a8 = Fn9546(m, W, dH)
	a = m.M
	if a8 == 0 {
		c = a7
		goto a
	}
	t = a8
aE:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[308])))
	E = m.Env.PyUnicode_Concat(m, dL, t)
	a = m.M
	if E != 0 {
		goto aF
	}
	a9 = 0
	ai = a9
	aj = 1691
	ak = t
	al = a9
	goto n
aA:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto aG
	}
	dy = m.G11
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, aU, dz)
	a = m.M
	if dA == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	aV = Fn9213(m, ap)
	a = m.M
	if aV == 0 {
		goto t
	}
	i = aV
	goto H
aB:
	dE = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	o = dE
	goto aC
aD:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dP = m.G5
	if dO == dP {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dQ = m.G31
	if G == dQ {
		goto L
	}
	dR = m.G30
	if G == dR {
		goto L
	}
	dS = m.G5
	if G != dS {
		goto aH
	}
L:
	dT = m.G31
	bj = base.B2i32(G == dT)
	goto G
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	dM = m.G25
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	F = Fn9203(m, dN, b+52, -2147483647, bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto N
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	X = 1691
	if F == 0 {
		c = X
		goto a
	}
	aq = 0
	Fn9242(m, F, aq, aq, aq)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		c = X
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		c = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = X
	goto a
aH:
	bh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bh {
		bj = bh
		goto G
	}
	c = 1693
	goto a
av:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bi {
		e = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi + 1
	e = l2
	goto h
E:
	bq = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[268])))
	av = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[309])))
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d8, av, d9)
	a = m.M
	if K == 0 {
		goto aI
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < br {
		j = K
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = br + 1
	j = K
O:
	ed = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ee = m.G43
	if ed == ee {
		goto aJ
	}
	L = j
	u = 0
	by = b + 52
	bz = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	ef = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ef
	bA = 0
	aa = Fn9203(m, L, by, bz, bA)
	a = m.M
	if u == bA {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	if aa != 0 {
		goto aL
	}
	c = 1701
	goto a
at:
	bm = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= bm {
		bn = bm
		goto au
	}
	c = 1697
	goto a
aI:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto Q
	}
	ea = m.G11
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bs, eb)
	a = m.M
	if ec != 0 {
		goto aM
	}
	c = 1701
	goto a
Q:
	bt = Fn9213(m, av)
	a = m.M
	if bt != 0 {
		j = bt
		goto O
	}
	c = 1701
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aJ:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu + 1
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto R
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	L = aw
	u = ax
	by = b + 48
	bz = 2
	goto aK
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bF {
		goto S
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bG
	if bG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bH + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ek
	el = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	bI = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = em
	q = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[311])))
	if q == 0 {
		goto am
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ + 1
aQ:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[312])))
	N = m.Env.PyObject_VectorcallMethod(m, eo, b+48, int32(-2147483643), q)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	bO = 1703
	if N == 0 {
		c = bO
		goto a
	}
	bP = Fn9534(m, l0, N, b+92)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto V
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	if bP == 1 {
		goto aR
	}
	if bP != 0 {
		c = bO
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e = ep
	goto h
aR:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bT
	if bT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
C:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	S = cg
	T = ch
	goto g
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	eA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(eA)+112))
	n = m.T0[aC].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n != 0 {
		goto aT
	}
	cX = 0
	goto u
X:
	A = e
	B = 1703
	C = 0
	goto e
ao:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aS
	}
	goto X
A:
	*(*int32)(unsafe.Add(a, uint32(aB))) = b6 + 1
	P = aB
	Q = b7
	goto B
aU:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b4 + 1
aV:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= b5 {
		P = aA
		Q = ad
		goto B
	}
	aB = aA
	b6 = b5
	b7 = ad
	goto A
z:
	if O < 3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	et = m.G1
	eu = m.G25
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, et+124907, b)
	a = m.M
	goto X
an:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b0 == 2 {
		goto aU
	}
	O = b0
	goto z
aW:
	az = 0
	b1 = 1703
	if O < az {
		A = e
		B = b1
		C = az
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	b2 = m.G1
	if O == 1 {
		goto aX
	}
	b3 = 30796
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2 + b3
	ex = m.G25
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, b2+60307, b+16)
	a = m.M
	A = e
	B = b1
	C = az
	goto e
aX:
	b3 = 125401
	goto aY
aT:
	R = m.T0[aC].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if R == 0 {
		cX = 1
		goto u
	}
	cc = 0
	eB = m.T0[aC].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	eC = Fn9579(m, eB, 2)
	a = m.M
	if !(cc <= eC) {
		aK = cc
		ah = R
		aL = 1703
		aM = f
		aN = n
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		S = R
		T = n
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		S = R
		T = n
		goto g
	}
	cf = f
	cg = R
	ch = n
	goto C
aq:
	eG = m.Env.PyObject_GetAttr(m, aD, ci)
	a = m.M
	g = eG
	goto ar
as:
	eH = m.G31
	if g == eH {
		goto Y
	}
	eI = m.G30
	if g == eI {
		goto Y
	}
	eJ = m.G5
	if g != eJ {
		goto aZ
	}
Y:
	eK = m.G31
	cm = base.B2i32(g == eK)
	goto w
aZ:
	ck = 0
	cl = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ck <= cl {
		cm = cl
		goto w
	}
	x = g
	y = 1707
	z = ck
	goto d
f:
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af != 0 {
		goto a0
	}
	c = 1712
	goto a
al:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cr
	cu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cu {
		goto Z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cv
	if cv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Z:
	cw = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[268])))
	aF = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[313])))
	eO = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aF, eO)
	a = m.M
	if U == 0 {
		goto a1
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		k = U
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cx + 1
	k = U
aa:
	eS = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[314])))
	eT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cB == 0 {
		goto a2
	}
	eU = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, k, cA)
	a = m.M
	l = eU
a3:
	if l != 0 {
		goto a4
	}
	am = 1711
	an = k
	goto m
a1:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto ab
	}
	eP = m.G11
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, cy, eQ)
	a = m.M
	if eR != 0 {
		goto a5
	}
	c = 1711
	goto a
ab:
	cz = Fn9213(m, aF)
	a = m.M
	if cz != 0 {
		k = cz
		goto aa
	}
	c = 1711
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
a2:
	eV = m.Env.PyObject_GetAttr(m, k, cA)
	a = m.M
	l = eV
	goto a3
a4:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	eW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eX = m.G43
	if eW == eX {
		goto a6
	}
	V = l
	w = 0
	cI = b + 48 | 4
	cJ = -2147483644
a7:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e2
	cK = 0
	ae = Fn9203(m, V, cI, cJ, cK)
	a = m.M
	if w == cK {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto k
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cN {
		goto ad
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cO
	if cO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	if ae != 0 {
		goto a8
	}
	c = 1711
	goto a
a6:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cE + 1
a9:
	cF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cF {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cF + 1
ba:
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	V = aG
	w = aH
	cI = b + 48
	cJ = 5
	goto a7
a8:
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto f
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto f
a0:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cR {
		cS = aI
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cR + 1
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cS = e3
bb:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = cS
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cT {
		cU = aJ
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cT + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cU = e4
bc:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = cU
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	if ag == 0 {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cV {
		goto b
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	if cW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto b
ai:
	c2 = 125401
	goto aj
}
func Fn10072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, b, aP, cU, W, aQ, ay, aR, az, aS, cV, cW, aA, aT, aB, aU int32
	var X, cX, cY, cZ, c0, c1, aV, aC, aD, aW, c2, aX, aY, aE, H, I int32
	var c3, c4, c5, c6, aZ, h, a0, c, a1, i, a2, c7, a3, c8, a4, c9 int32
	var da, y, a5, db, dc, a6, a7, a8, dd, Y, de, Z, df, dg, p, a9 int32
	var dh, ba, di, bb, dj, dk, O, bc, bd, dl, dm, z, be, dn, do, bf int32
	var bg, bh, dp, aa, dq, ab, dr, ds, q, bi, dt, bj, du, bk, dv, dw int32
	var P, bl, bm, dx, dy, A, bn, dz, dA, bo, bp, bq, dB, br, dC, bs int32
	var dD, dE, r, bt, dF, bu, dG, bv, dH, dI, Q, bw, bx, dJ, by, dK int32
	var aF, aG, v, dL, j, l, bz, aH, dM, dN, bA, bB, dO, dP, bC, aI int32
	var dQ, bD, bE, dR, dS, dT, dU, dV, dW, dX, dY, bF, bG, dZ, s, bH int32
	var bI, B, bJ, ac, bK, d0, d1, d2, bL, d3, bM, d4, d5, ad, bN, bO int32
	var bP, aJ, aK, bQ, d6, d7, bR, d8, bS, d9, ea, J, eb, bT, bU, bV int32
	var ec, bW, ed, bX, ee, ef, t, eg, eh, bY, ei, bZ, ej, ek, ae, el int32
	var b0, b1, aL, k, n, b2, em, en, b3, eo, ep, b4, eq, er, b5, aM int32
	var es, b6, b7, et, eu, ev, ew, ex, ey, ez, eA, b8, b9, eB, u, eC int32
	var ca, cb, w, eD, cc, eE, cd, eF, eG, o, eH, ce, af, cf, eI, eJ int32
	var eK, cg, ch, eL, ci, eM, cj, eN, eO, ag, eP, ck, cl, aN, K, L int32
	var N, cm, cn, R, S, T, co, cp, cq, ah, ai, aj, ak, al, am, an int32
	var ao, cr, cs, ct, cu, cv, cw, cx, d, e, f, g, cy, eQ, ap, aq int32
	var aO, ar, as, cz, C, D, E, F, cA, cB, cC, cD, G, x, cE, cF int32
	var at, cG, cH, au, cI, cJ, U, av, eR, eS, eT, aw, cK, cL, ax, cM int32
	var cN, cO, V int32
	var eU, eV, eW, cP, cQ, eX, eY, cR, cS int64
	var eZ, e0 float64
	_, _ = cZ, eT
	cT = m.G0
	b = cT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aP = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cU
	eU = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eU
	if l3 == 0 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto v
	}
	aQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto w
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 60227
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 30796
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, X+124823, b)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
n:
	cO = m.G1
	Fn10023(m, cO+60208, 34, cO+1658)
	a = m.M
	V = 0
i:
	m.G0 = b + 80
	return V
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cL
	if cL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 60227
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 30796
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, av+124823, b+32)
	a = m.M
	goto g
N:
	U = H + 2
	goto c
O:
	U = H + 3
	goto c
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a0 + 1
P:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = 0
	i = m.Env.PyList_New(m, a1)
	a = m.M
	if i != 0 {
		goto Q
	}
	a2 = m.G1
	Fn10023(m, a2+60208, 35, a2+1658)
	a = m.M
	G = h
	x = a1
k:
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto o
	}
	cG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cG {
		goto o
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cH
	if cH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == 0 {
		V = x
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cI {
		V = x
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cJ
	if cJ != 0 {
		V = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	V = x
	goto i
y:
	aV = (2 - l2) & 3
	if aV == 0 {
		aE = l2
		goto R
	}
	aC = l2
	aD = b + 72 + l2<<2
	aW = aV
S:
	c2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c2 == 0 {
		U = aC
		goto c
	}
	aX = aC + 1
	aY = aW + -1
	if aY != 0 {
		aC = aX
		aD = aD + 4
		aW = aY
		goto S
	}
	aE = aX
R:
	if uint32(l2+1) < 3 {
		goto j
	}
	H = aE
	I = b + 72 + aE<<2
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if c3 == 0 {
		U = H
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if c4 != 0 {
		goto U
	}
	U = H + 1
	goto c
K:
	c0 = m.G1
	c1 = Fn10063(m, l3, aQ, b+56, b+72, l2, W, c0+60227)
	a = m.M
	if c1 < 0 {
		goto g
	}
	goto y
v:
	if l2 != 2 {
		goto M
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aT {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aT + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aU {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aU + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	goto j
w:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aS {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aS + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	cV = m.G1
	cW = Fn10063(m, l3, aQ, b+56, b+72, l2, W, cV+60227)
	a = m.M
	if cW < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto y
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aR {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aR + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	goto w
U:
	c5 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if c5 == 0 {
		goto N
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if c6 == 0 {
		goto O
	}
	aZ = H + 4
	if aZ != 2 {
		H = aZ
		I = I + 16
		goto T
	}
	goto j
Q:
	c7 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[318])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if a4 == 0 {
		goto Z
	}
	c9 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	y = c9
aa:
	if y != 0 {
		goto ab
	}
	a5 = 0
	d = h
	e = a5
	f = a5
	g = 36
a:
	cy = m.G1
	Fn10023(m, cy+60208, g, cy+1658)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = d
	aq = e
	aO = eQ
	ar = f
	as = 0
ac:
	if 1073741823 < aO {
		C = ap
		D = aq
		E = ar
		F = as
		goto p
	}
	cz = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cz
	if cz != 0 {
		C = ap
		D = aq
		E = ar
		F = as
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	C = ap
	D = aq
	E = ar
	F = as
p:
	if D == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	if E == 0 {
		G = C
		x = F
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cC {
		G = C
		x = F
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cD
	if cD != 0 {
		G = C
		x = F
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	G = C
	x = F
	goto k
Z:
	da = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	y = da
	goto aa
ab:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[319])))
	a6 = m.Env.PyObject_HasAttrWithError(m, y, dc)
	a = m.M
	if a6 != -1 {
		goto ad
	}
	ah = 0
	ai = y
	aj = 36
r:
	ak = h
	al = 0
	am = ah
	an = ai
	ao = aj
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cr {
		d = ak
		e = al
		f = am
		g = ao
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cs
	if cs != 0 {
		d = ak
		e = al
		f = am
		g = ao
		goto a
	}
	ct = ak
	cu = al
	cv = am
	cw = an
	cx = ao
af:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	d = ct
	e = cu
	f = cv
	g = cx
	goto a
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	dd = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[318])))
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if a6 == 0 {
		goto ag
	}
	if Z == 0 {
		goto ah
	}
	df = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	p = df
ai:
	if p != 0 {
		goto aj
	}
	a9 = 0
	d = h
	e = a9
	f = a9
	g = 38
	goto a
s:
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if co <= 1073741823 {
		goto ak
	}
	d = h
	e = R
	f = 0
	g = T
	goto a
d:
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if cm <= 1073741823 {
		goto al
	}
	C = K
	D = L
	E = N
	F = i
	goto p
t:
	d7 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[320])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bS == 0 {
		goto am
	}
	d9 = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	J = d9
an:
	eb = m.G5
	if J != 0 {
		goto ao
	}
	d = h
	e = eb
	f = 0
	g = 57
	goto a
b:
	dL = m.G5
	if v == dL {
		goto t
	}
	j = h
	l = v
ap:
	bz = m.G5
	if j == bz {
		B = bz
		goto l
	}
	aH = 0
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[321])))
	bA = Fn10073(m, j, dN)
	a = m.M
	if aH <= bA {
		goto aq
	}
	d = j
	e = l
	f = aH
	g = 51
	goto a
u:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	v = aF
	goto b
ag:
	if Z == 0 {
		goto ar
	}
	dl = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	z = dl
as:
	if z != 0 {
		goto at
	}
	be = 0
	d = h
	e = be
	f = be
	g = 39
	goto a
ah:
	dg = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	p = dg
	goto ai
aj:
	dh = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[319])))
	di = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bb == 0 {
		goto au
	}
	dj = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, p, ba)
	a = m.M
	O = dj
av:
	if O != 0 {
		goto aw
	}
	ah = 0
	ai = p
	aj = 38
	goto r
au:
	dk = m.Env.PyObject_GetAttr(m, p, ba)
	a = m.M
	O = dk
	goto av
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		v = O
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		v = O
		goto b
	}
	aF = O
	aG = p
	goto u
ar:
	dm = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	z = dm
	goto as
at:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[322])))
	bf = m.Env.PyObject_HasAttrWithError(m, z, do)
	a = m.M
	if bf == -1 {
		R = 0
		S = z
		T = 39
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	dp = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[318])))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bf == 0 {
		goto ax
	}
	if ab == 0 {
		goto ay
	}
	dr = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	q = dr
az:
	if q != 0 {
		goto aA
	}
	bi = 0
	d = h
	e = bi
	f = bi
	g = 41
	goto a
ax:
	if ab == 0 {
		goto aB
	}
	dx = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	A = dx
aC:
	if A != 0 {
		goto aD
	}
	bn = 0
	d = h
	e = bn
	f = bn
	g = 42
	goto a
ay:
	ds = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	q = ds
	goto az
aA:
	dt = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[322])))
	du = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bk == 0 {
		goto aE
	}
	dv = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, q, bj)
	a = m.M
	P = dv
aF:
	if P != 0 {
		goto aG
	}
	R = 0
	S = q
	T = 41
	goto s
aE:
	dw = m.Env.PyObject_GetAttr(m, q, bj)
	a = m.M
	P = dw
	goto aF
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		v = P
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm == 0 {
		aF = P
		aG = q
		goto u
	}
	v = P
	goto b
aB:
	dy = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	A = dy
	goto aC
aD:
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[323])))
	bo = m.Env.PyObject_HasAttrWithError(m, A, dA)
	a = m.M
	if bo == -1 {
		ah = 0
		ai = A
		aj = 42
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	if bo == 0 {
		goto aH
	}
	dB = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[318])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bs == 0 {
		goto aI
	}
	dD = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	r = dD
aJ:
	if r != 0 {
		goto aK
	}
	bt = 0
	d = h
	e = bt
	f = bt
	g = 44
	goto a
aH:
	dJ = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < by {
		goto t
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = by + 1
	goto t
aI:
	dE = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	r = dE
	goto aJ
aK:
	dF = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[323])))
	dG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bv == 0 {
		goto aL
	}
	dH = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, r, bu)
	a = m.M
	Q = dH
aM:
	if Q != 0 {
		goto aN
	}
	ah = 0
	ai = r
	aj = 44
	goto r
aL:
	dI = m.Env.PyObject_GetAttr(m, r, bu)
	a = m.M
	Q = dI
	goto aM
aN:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		v = Q
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx == 0 {
		aF = Q
		aG = r
		goto u
	}
	v = Q
	goto b
C:
	bQ = 0
	d6 = m.Env.PyList_Reverse(m, i)
	a = m.M
	if d6 != -1 {
		K = aJ
		L = aK
		N = bQ
		goto d
	}
	d = aJ
	e = aK
	f = bQ
	g = 56
	goto a
aO:
	aJ = B
	aK = bP
	goto C
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bJ <= ac {
		goto D
	}
	if ac <= bJ>>1 {
		goto D
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bK + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d0+ac<<2))) = l
aQ:
	d2 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[324])))
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bM == 0 {
		goto aR
	}
	d4 = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, l, bL)
	a = m.M
	ad = d4
aS:
	if ad != 0 {
		goto aT
	}
	d = B
	e = l
	f = 0
	g = 55
	goto a
aq:
	if bA != 0 {
		aJ = j
		aK = l
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = m.G36
	dP = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[325])))
	if bB != dO {
		goto aU
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aI&1 == 0 {
		goto aV
	}
	dQ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	s = dQ
e:
	if s != 0 {
		goto aW
	}
	d = j
	e = l
	f = aH
	g = 53
	goto a
aX:
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bD != 0 {
		goto aY
	}
	bG = bF
aZ:
	dZ = m.Env.PyLong_FromLong(m, bG+-1)
	a = m.M
	s = dZ
	goto e
aU:
	dW = m.G35
	if bB != dW {
		goto a0
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	dX = m.Env.PyFloat_FromDouble(m, base.F64_add(eZ, float64(-1)))
	a = m.M
	s = dX
	goto e
aV:
	bD = aI & 2
	bE = int32(uint32(aI) >> 3)
	if bE == 1 {
		goto aX
	}
	if bE != 2 {
		goto a1
	}
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	cP = eV<<30 | eW
	if bD != 0 {
		goto a2
	}
	cQ = cP
a3:
	dR = m.Env.PyLong_FromLongLong(m, cQ+-1)
	a = m.M
	s = dR
	goto e
a1:
	dS = m.G36
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+48))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	dV = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, j, bC)
	a = m.M
	s = dV
	goto e
a2:
	cQ = 0 - cP
	goto a3
a0:
	dY = m.Env.PyNumber_InPlaceSubtract(m, j, bC)
	a = m.M
	s = dY
	goto e
aY:
	bG = 0 - bF
	goto aZ
aW:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		B = s
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		B = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	B = s
	goto l
D:
	d1 = m.Env.PyList_Append(m, i, l)
	a = m.M
	if d1 != -1 {
		goto aQ
	}
	d = B
	e = l
	f = 0
	g = 54
	goto a
aR:
	d5 = m.Env.PyObject_GetAttr(m, l, bL)
	a = m.M
	ad = d5
	goto aS
aT:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto E
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bP = m.G5
	if ad != bP {
		j = B
		l = ad
		goto ap
	}
	goto aO
am:
	ea = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	J = ea
	goto an
ao:
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bT {
		goto F
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bU
	if bU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	bV = m.G5
	if J == bV {
		K = h
		L = bV
		N = 0
		goto d
	}
	ec = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[320])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bX == 0 {
		goto a4
	}
	ee = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	t = ee
a5:
	eg = m.G5
	if t != 0 {
		goto a6
	}
	d = h
	e = eg
	f = 0
	g = 58
	goto a
a4:
	ef = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	t = ef
	goto a5
a6:
	eh = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[326])))
	ei = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bZ == 0 {
		goto a7
	}
	ej = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, t, bY)
	a = m.M
	ae = ej
a8:
	el = m.G5
	if ae != 0 {
		goto a9
	}
	R = el
	S = t
	T = 58
	goto s
a7:
	ek = m.Env.PyObject_GetAttr(m, t, bY)
	a = m.M
	ae = ek
	goto a8
a9:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	aL = m.G5
	if ae == aL {
		K = h
		L = aL
		N = aL
		goto d
	}
	k = h
	n = ae
ba:
	b2 = m.G5
	if k == b2 {
		w = b2
		goto m
	}
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[321])))
	b3 = Fn10073(m, k, en)
	a = m.M
	eo = m.G5
	if 0 <= b3 {
		goto bb
	}
	d = k
	e = eo
	f = n
	g = 61
	goto a
bc:
	K = w
	L = aN
	N = aN
	goto d
m:
	eD = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[327])))
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if cd == 0 {
		goto bd
	}
	eF = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, n, cc)
	a = m.M
	o = eF
be:
	eH = m.G5
	if o != 0 {
		goto bf
	}
	d = w
	e = eH
	f = n
	g = 64
	goto a
bb:
	ep = m.G5
	if b3 != 0 {
		K = k
		L = ep
		N = n
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eq = m.G36
	er = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[325])))
	if b4 != eq {
		goto bg
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aM&1 == 0 {
		goto bh
	}
	es = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	u = es
f:
	eC = m.G5
	if u != 0 {
		goto bi
	}
	d = k
	e = eC
	f = n
	g = 63
	goto a
bj:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if b6 != 0 {
		goto bk
	}
	b9 = b8
bl:
	eB = m.Env.PyLong_FromLong(m, b9+-1)
	a = m.M
	u = eB
	goto f
bg:
	ey = m.G35
	if b4 != ey {
		goto bm
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	ez = m.Env.PyFloat_FromDouble(m, base.F64_add(e0, float64(-1)))
	a = m.M
	u = ez
	goto f
bh:
	b6 = aM & 2
	b7 = int32(uint32(aM) >> 3)
	if b7 == 1 {
		goto bj
	}
	if b7 != 2 {
		goto bn
	}
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	cR = eX<<30 | eY
	if b6 != 0 {
		goto bo
	}
	cS = cR
bp:
	et = m.Env.PyLong_FromLongLong(m, cS+-1)
	a = m.M
	u = et
	goto f
bn:
	eu = m.G36
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+48))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ex = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, k, b5)
	a = m.M
	u = ex
	goto f
bo:
	cS = 0 - cR
	goto bp
bm:
	eA = m.Env.PyNumber_InPlaceSubtract(m, k, b5)
	a = m.M
	u = eA
	goto f
bk:
	b9 = 0 - b8
	goto bl
bi:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		w = u
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		w = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	w = u
	goto m
bd:
	eG = m.Env.PyObject_GetAttr(m, n, cc)
	a = m.M
	o = eG
	goto be
bf:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+16))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ce <= af {
		goto H
	}
	if af <= ce>>1 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cf + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af + 1
	eI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(eI+af<<2))) = o
br:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto I
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	eL = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[328])))
	eM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if cj == 0 {
		goto bs
	}
	eN = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, n, ci)
	a = m.M
	ag = eN
bt:
	eP = m.G5
	if ag != 0 {
		goto bu
	}
	d = w
	e = eP
	f = n
	g = 65
	goto a
H:
	eJ = m.Env.PyList_Append(m, i, o)
	a = m.M
	eK = m.G5
	if eJ != -1 {
		goto br
	}
	ak = w
	al = eK
	am = n
	an = o
	ao = 64
	goto ae
bs:
	eO = m.Env.PyObject_GetAttr(m, n, ci)
	a = m.M
	ag = eO
	goto bt
bu:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	aN = m.G5
	if ag != aN {
		k = w
		n = ag
		goto ba
	}
	goto bc
al:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	ap = K
	aq = L
	aO = cn
	ar = N
	as = i
	goto ac
ak:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	cq = 0
	if cp != 0 {
		d = h
		e = R
		f = cq
		g = T
		goto a
	}
	ct = h
	cu = R
	cv = cq
	cw = S
	cx = T
	goto af
}
func Fn13295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, cP, b, a6, ab, a7, ay, a8, az, a9, aA, ba, cQ, cR, aB, bb int32
	var aC, bc, aD, bd, ac, cS, cT, cU, cV, cW, be, bf, aE, aF, cX, aG int32
	var aH, K, L, cY, cZ, c0, c1, bg, c2, aI, c3, i, j, aJ, c4, c5 int32
	var c6, c7, c8, c9, l, bh, bi, w, bj, bk, bl, da, aK, db, dc, dd int32
	var de, df, dg, dh, n, bm, bn, d, bo, bp, bq, br, di, aL, dj, dk int32
	var dl, dm, dn, do, dp, o, N, bs, bt, bu, bv, dq, aM, dr, ds, dt int32
	var du, dv, dw, dx, p, e, bw, bx, by, bz, bA, bB, bC, bD, bE, dy int32
	var aN, dz, dA, dB, dC, dD, dE, dF, q, bF, x, bG, bH, dG, aO, dH int32
	var dI, dJ, dK, dL, dM, dN, r, f, ad, ae, bI, bJ, bK, bL, bM, dO int32
	var O, dP, bN, dQ, dR, dS, dT, dU, aP, bO, dV, dW, af, bP, dX, dY int32
	var Q, bQ, bR, R, dZ, d0, y, h, d1, bS, d2, d3, d4, d5, d6, aQ int32
	var bT, bU, d7, d8, ag, bV, d9, ea, S, bW, bX, T, eb, ec, g, z int32
	var ed, bY, ee, ef, eg, eh, ei, aR, bZ, b0, ej, ek, ah, b1, el, em int32
	var ai, b2, b3, c, en, P, eo, b4, ep, eq, er, es, et, aS, b5, b6 int32
	var eu, ev, aj, b7, ew, ex, U, b8, b9, V, ey, ez, A, s, eA, ca int32
	var eB, eC, eD, eE, eF, aT, cb, cc, eG, eH, ak, cd, eI, eJ, W, ce int32
	var cf, X, eK, eL, B, C, eM, cg, eN, eO, eP, eQ, eR, aU, ch, ci int32
	var eS, eT, al, cj, eU, eV, am, ck, cl, k, Y, cm, cn, co, aV, aW int32
	var aX, aY, aZ, a0, cp, cq, cr, cs, ct, cu, a1, a2, a3, a4, t, D int32
	var u, E, F, v, G, cv, an, ao, ap, aq, cw, cx, H, I, J, cy int32
	var cz, cA, cB, ar, cC, cD, as, cE, cF, at, cG, cH, Z, au, eW, eX int32
	var eY, av, cI, cJ, aw, cK, cL, ax, cM, cN, cO, aa int32
	var eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg float64
	var fh, fi, fj, fk, fl, fm, fn, fo float64
	_, _ = cU, eY
	a5 = 0
	cP = m.G0
	b = cP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a6 = m.G1
	eZ = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e0
	if l3 == a5 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto e
	}
	if ab == 0 {
		goto v
	}
	a7 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 93893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 30796
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, ac+124823, b)
	a = m.M
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		goto m
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cL
	if cL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
n:
	cO = m.G1
	Fn13246(m, cO+93884, 46, cO+828)
	a = m.M
	aa = 0
g:
	m.G0 = b + 96
	return aa
e:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if av == 0 {
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cI {
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cJ
	if cJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 93893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 30796
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, au+124823, b+32)
	a = m.M
	goto e
ak:
	Z = L + 2
	goto b
al:
	Z = L + 3
	goto b
am:
	Z = l2 + aF
	goto b
h:
	c2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[331])))
	c3 = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aI == c3 {
		goto an
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G35
	if c4 != c5 {
		goto ao
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	e2 = *(*float64)(unsafe.Add(a, uint32(aI)+8))
	c6 = m.Env.PyFloat_FromDouble(m, base.F64_mul(e1, e2))
	a = m.M
	l = c6
y:
	bh = 0
	if l != 0 {
		goto ap
	}
	bi = 0
	bm = bi
	bn = bi
aq:
	a1 = 0
	a2 = bm
	a3 = bn
z:
	a4 = 0
	t = a4
	D = a1
	u = a4
	E = a2
	F = a3
	v = a4
	G = 51
a:
	Fn13239(m, D)
	a = m.M
	Fn13239(m, F)
	a = m.M
	Fn13239(m, E)
	a = m.M
	cv = m.G1
	Fn13246(m, cv+93884, G, cv+828)
	a = m.M
	if v == 0 {
		H = t
		I = u
		J = bh
		goto o
	}
	an = t
	ao = u
	ap = v
	aq = bh
ar:
	cw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cw {
		H = an
		I = ao
		J = aq
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cx
	if cx != 0 {
		H = an
		I = ao
		J = aq
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	H = an
	I = ao
	J = aq
o:
	if H == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	if I == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar == 0 {
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cC {
		goto r
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cD
	if cD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if as == 0 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		aa = J
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cG {
		aa = J
		goto g
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cH
	if cH != 0 {
		aa = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aa = J
	goto g
A:
	be = 3
	bf = l2 & be
	if bf == be {
		aH = l2
		goto as
	}
	aE = b + 80 + l2<<2
	aF = 0
at:
	cX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cX == 0 {
		goto am
	}
	aG = aF + 1
	if bf^aG != 3 {
		aE = aE + 4
		aF = aG
		goto at
	}
	aH = l2 + aG
as:
	if uint32(l2) < 3 {
		goto h
	}
	K = b + 80 + aH<<2
	L = aH
au:
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	if cY == 0 {
		Z = L
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if cZ != 0 {
		goto av
	}
	Z = L + 1
	goto b
ah:
	cV = m.G1
	cW = Fn13286(m, l3, a7, b+64, b+80, l2, ab, cV+93893)
	a = m.M
	if cW < 0 {
		goto e
	}
	goto A
v:
	if l2 != 3 {
		goto aj
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bc + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bd {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bd + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	goto h
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	cQ = m.G1
	cR = Fn13286(m, l3, a7, b+64, b+80, l2, ab, cQ+93893)
	a = m.M
	if cR < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto A
x:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a9 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a9 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	goto w
ai:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a8 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	goto x
av:
	c0 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if c0 == 0 {
		goto ak
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if c1 == 0 {
		goto al
	}
	bg = L + 4
	if bg != 3 {
		K = K + 16
		L = bg
		goto au
	}
	goto h
an:
	c8 = m.G5
	c9 = m.Env.PyNumber_Multiply(m, c8, j)
	a = m.M
	l = c9
	goto y
ao:
	c7 = Fn13287(m, aI, j)
	a = m.M
	l = c7
	goto y
aC:
	d = Fn13288(m, w, n)
	a = m.M
	if d != 0 {
		goto aD
	}
	a1 = n
	a2 = 0
	a3 = w
	goto z
ap:
	w = Fn13288(m, aJ, l)
	a = m.M
	if w == 0 {
		bj = 0
		a1 = l
		a2 = bj
		a3 = bj
		goto z
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	da = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[332])))
	db = m.G5
	if aK == db {
		goto aE
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dd = m.G35
	if dc != dd {
		goto aF
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	e4 = *(*float64)(unsafe.Add(a, uint32(aK)+8))
	de = m.Env.PyFloat_FromDouble(m, base.F64_mul(e3, e4))
	a = m.M
	n = de
C:
	if n != 0 {
		goto aC
	}
	bm = 0
	bn = w
	goto aq
aE:
	dg = m.G5
	dh = m.Env.PyNumber_Multiply(m, dg, i)
	a = m.M
	n = dh
	goto C
aF:
	df = Fn13287(m, aK, i)
	a = m.M
	n = df
	goto C
aD:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	di = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[333])))
	dj = m.G5
	if aL == dj {
		goto aG
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dl = m.G35
	if dk != dl {
		goto aH
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	e6 = *(*float64)(unsafe.Add(a, uint32(aL)+8))
	dm = m.Env.PyFloat_FromDouble(m, base.F64_mul(e5, e6))
	a = m.M
	o = dm
F:
	if o != 0 {
		goto aI
	}
	bs = 0
aJ:
	bt = 0
	bx = bt
	by = bs
	bz = bt
aK:
	bA = 0
	t = bA
	D = bx
	u = bA
	E = by
	F = bz
	v = d
	G = 52
	goto a
aG:
	do = m.G5
	dp = m.Env.PyNumber_Multiply(m, do, j)
	a = m.M
	o = dp
	goto F
aH:
	dn = Fn13287(m, aL, j)
	a = m.M
	o = dn
	goto F
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	dy = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[334])))
	dz = m.G5
	if aN == dz {
		goto aM
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dB = m.G35
	if dA != dB {
		goto aN
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fa = *(*float64)(unsafe.Add(a, uint32(aN)+8))
	dC = m.Env.PyFloat_FromDouble(m, base.F64_mul(e9, fa))
	a = m.M
	q = dC
I:
	if q != 0 {
		goto aO
	}
	bF = 0
	ad = bF
	ae = bF
t:
	bI = 0
	t = e
	D = bI
	u = bI
	E = ad
	F = ae
	v = d
	G = 53
	goto a
aP:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	dq = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[335])))
	dr = m.G5
	if aM == dr {
		goto aQ
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dt = m.G35
	if ds != dt {
		goto aR
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	e8 = *(*float64)(unsafe.Add(a, uint32(aM)+8))
	du = m.Env.PyFloat_FromDouble(m, base.F64_mul(e7, e8))
	a = m.M
	p = du
K:
	if p != 0 {
		goto aS
	}
	bw = 0
aT:
	bx = N
	by = bw
	bz = 0
	goto aK
aI:
	N = Fn13289(m, aJ, o)
	a = m.M
	if N != 0 {
		goto aP
	}
	bs = o
	goto aJ
aQ:
	dw = m.G5
	dx = m.Env.PyNumber_Multiply(m, dw, i)
	a = m.M
	p = dx
	goto K
aR:
	dv = Fn13287(m, aM, i)
	a = m.M
	p = dv
	goto K
aS:
	e = Fn13289(m, N, p)
	a = m.M
	if e != 0 {
		goto aL
	}
	bw = p
	goto aT
aM:
	dE = m.G5
	dF = m.Env.PyNumber_Multiply(m, dE, j)
	a = m.M
	q = dF
	goto I
aN:
	dD = Fn13287(m, aN, j)
	a = m.M
	q = dD
	goto I
aU:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	dO = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[336])))
	dP = m.G5
	if O == dP {
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dQ = m.G35
	if bN != dQ {
		goto aV
	}
	fd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fe = *(*float64)(unsafe.Add(a, uint32(O)+8))
	if base.F64_lt(fd, fe) != 0 {
		af = O
		goto O
	}
	R = d
i:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[336])))
	y = d0
	h = R
aW:
	d1 = m.G5
	if y == d1 {
		goto P
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = m.G35
	if bS != d2 {
		goto aX
	}
	ff = *(*float64)(unsafe.Add(a, uint32(e)+8))
	fg = *(*float64)(unsafe.Add(a, uint32(y)+8))
	if base.F64_lt(ff, fg) != 0 {
		ag = y
		goto Q
	}
	T = e
j:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[336])))
	g = T
	z = ec
aY:
	ed = m.G5
	if z == ed {
		goto R
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ee = m.G35
	if bY != ee {
		goto aZ
	}
	fh = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fi = *(*float64)(unsafe.Add(a, uint32(z)+8))
	if base.F64_lt(fh, fi) != 0 {
		ah = z
		goto S
	}
	c = f
c:
	en = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[337])))
	eo = m.G5
	if P == eo {
		goto T
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ep = m.G35
	if b4 != ep {
		goto a0
	}
	fj = *(*float64)(unsafe.Add(a, uint32(h)+8))
	fk = *(*float64)(unsafe.Add(a, uint32(P)+8))
	if base.F64_gt(fj, fk) != 0 {
		aj = P
		goto U
	}
	V = h
k:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[337])))
	A = ez
	s = V
a1:
	eA = m.G5
	if A == eA {
		goto V
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eB = m.G35
	if ca != eB {
		goto a2
	}
	fl = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fm = *(*float64)(unsafe.Add(a, uint32(A)+8))
	if base.F64_gt(fl, fm) != 0 {
		ak = A
		goto W
	}
	X = g
l:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[337])))
	B = X
	C = eL
a3:
	eM = m.G5
	if C == eM {
		goto X
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = m.G35
	if cg != eN {
		goto a4
	}
	fn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fo = *(*float64)(unsafe.Add(a, uint32(C)+8))
	if base.F64_gt(fn, fo) != 0 {
		al = C
		goto Y
	}
	k = c
d:
	Y = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Y != 0 {
		goto a5
	}
	cp = B
	cq = k
	cr = 0
	cs = s
	ct = 67
a6:
	cu = 0
	t = cp
	D = cu
	u = cq
	E = cr
	F = cu
	v = cs
	G = ct
	goto a
aO:
	x = Fn13289(m, aJ, q)
	a = m.M
	if x == 0 {
		ad = 0
		ae = q
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto Z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	dG = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[338])))
	dH = m.G5
	if aO == dH {
		goto a7
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dJ = m.G35
	if dI != dJ {
		goto a8
	}
	fb = *(*float64)(unsafe.Add(a, uint32(i)+8))
	fc = *(*float64)(unsafe.Add(a, uint32(aO)+8))
	dK = m.Env.PyFloat_FromDouble(m, base.F64_mul(fb, fc))
	a = m.M
	r = dK
aa:
	if r != 0 {
		goto a9
	}
	ad = x
	ae = 0
	goto t
a7:
	dM = m.G5
	dN = m.Env.PyNumber_Multiply(m, dM, i)
	a = m.M
	r = dN
	goto aa
a8:
	dL = Fn13287(m, aO, i)
	a = m.M
	r = dL
	goto aa
a9:
	f = Fn13288(m, x, r)
	a = m.M
	if f != 0 {
		goto aU
	}
	ad = x
	ae = r
	goto t
O:
	bP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bP {
		Q = af
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bP + 1
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[336])))
	Q = dY
ba:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bQ <= 1073741823 {
		goto bb
	}
	y = Q
	h = Q
	goto aW
ab:
	bO = 0
	if bO <= aP {
		goto bc
	}
	cp = e
	cq = f
	cr = bO
	cs = d
	ct = 55
	goto a6
N:
	dT = m.Env.PyObject_RichCompare(m, d, O, int32(0))
	a = m.M
	dU = Fn13297(m, dT)
	a = m.M
	aP = dU
	goto ab
aV:
	dR = m.G36
	if bN != dR {
		goto N
	}
	if d == O {
		R = d
		goto i
	}
	dS = Fn13296(m, d, O)
	a = m.M
	aP = dS
	goto ab
bc:
	if aP == 0 {
		R = d
		goto i
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[336])))
	af = dW
	goto O
bb:
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		R = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	R = Q
	goto i
u:
	t = aV
	D = aW
	u = aX
	E = aY
	F = aZ
	v = h
	G = a0
	goto a
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bV {
		S = ag
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV + 1
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[336])))
	S = ea
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if bW <= 1073741823 {
		goto be
	}
	g = S
	z = S
	goto aY
ac:
	bT = 0
	if bT <= aQ {
		goto bf
	}
	bU = 0
	aV = e
	aW = bU
	aX = f
	aY = bT
	aZ = bU
	a0 = 57
	goto u
P:
	d5 = m.Env.PyObject_RichCompare(m, e, y, int32(0))
	a = m.M
	d6 = Fn13297(m, d5)
	a = m.M
	aQ = d6
	goto ac
aX:
	d3 = m.G36
	if bS != d3 {
		goto P
	}
	if e == y {
		T = e
		goto j
	}
	d4 = Fn13296(m, e, y)
	a = m.M
	aQ = d4
	goto ac
bf:
	if aQ == 0 {
		T = e
		goto j
	}
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[336])))
	ag = d8
	goto Q
be:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		T = S
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	T = S
	goto j
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b1 {
		ai = ah
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1 + 1
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[336])))
	ai = em
bg:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		c = ai
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		c = ai
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = ai
	goto c
ad:
	bZ = 0
	if bZ <= aR {
		goto bh
	}
	b0 = 0
	aV = g
	aW = b0
	aX = f
	aY = bZ
	aZ = b0
	a0 = 59
	goto u
R:
	eh = m.Env.PyObject_RichCompare(m, f, z, int32(0))
	a = m.M
	ei = Fn13297(m, eh)
	a = m.M
	aR = ei
	goto ad
aZ:
	ef = m.G36
	if bY != ef {
		goto R
	}
	if f == z {
		c = f
		goto c
	}
	eg = Fn13296(m, f, z)
	a = m.M
	aR = eg
	goto ad
bh:
	if aR == 0 {
		c = f
		goto c
	}
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[336])))
	ah = ek
	goto S
U:
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b7 {
		U = aj
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7 + 1
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[337])))
	U = ex
bi:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b8 <= 1073741823 {
		goto bj
	}
	A = U
	s = U
	goto a1
ae:
	b5 = 0
	if b5 <= aS {
		goto bk
	}
	b6 = 0
	aV = g
	aW = b6
	aX = c
	aY = b5
	aZ = b6
	a0 = 61
	goto u
T:
	es = m.Env.PyObject_RichCompare(m, h, P, int32(4))
	a = m.M
	et = Fn13297(m, es)
	a = m.M
	aS = et
	goto ae
a0:
	eq = m.G36
	if b4 != eq {
		goto T
	}
	if h == P {
		V = h
		goto k
	}
	er = Fn13298(m, h, P)
	a = m.M
	aS = er
	goto ae
bk:
	if aS == 0 {
		V = h
		goto k
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[337])))
	aj = ev
	goto U
bj:
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		V = U
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	V = U
	goto k
W:
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cd {
		W = ak
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cd + 1
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[337])))
	W = eJ
bl:
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if ce <= 1073741823 {
		goto bm
	}
	B = W
	C = W
	goto a3
af:
	cb = 0
	if cb <= aT {
		goto bn
	}
	cc = 0
	t = g
	D = cc
	u = c
	E = cb
	F = cc
	v = s
	G = 63
	goto a
V:
	eE = m.Env.PyObject_RichCompare(m, g, A, int32(4))
	a = m.M
	eF = Fn13297(m, eE)
	a = m.M
	aT = eF
	goto af
a2:
	eC = m.G36
	if ca != eC {
		goto V
	}
	if g == A {
		X = g
		goto l
	}
	eD = Fn13298(m, g, A)
	a = m.M
	aT = eD
	goto af
bn:
	if aT == 0 {
		X = g
		goto l
	}
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[337])))
	ak = eH
	goto W
bm:
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf != 0 {
		X = W
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = W
	goto l
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cj {
		am = al
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cj + 1
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[337])))
	am = eV
bo:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		k = am
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		k = am
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = am
	goto d
ag:
	ch = 0
	if ch <= aU {
		goto bp
	}
	ci = 0
	t = B
	D = ci
	u = c
	E = ch
	F = ci
	v = s
	G = 65
	goto a
X:
	eQ = m.Env.PyObject_RichCompare(m, c, C, int32(4))
	a = m.M
	eR = Fn13297(m, eQ)
	a = m.M
	aU = eR
	goto ag
a4:
	eO = m.G36
	if cg != eO {
		goto X
	}
	if c == C {
		k = c
		goto d
	}
	eP = Fn13298(m, c, C)
	a = m.M
	aU = eP
	goto ag
bp:
	if aU == 0 {
		k = c
		goto d
	}
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[337])))
	al = eT
	goto Y
a5:
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cm + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = s
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cn + 1
br:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = B
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = co + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = k
	an = B
	ao = k
	ap = s
	aq = Y
	goto ar
}
func Fn13592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, b, au, cM, L, av, ac, aw, ad, ax, cN, ay, cO, ae, az, af int32
	var aA, N, cP, cQ, cR, cS, aB, cT, aC, ag, ah, aD, cU, aE, aF, ai int32
	var u, v, cV, cW, cX, cY, aG, cZ, n, aj, c0, aH, c1, aI, c2, c3 int32
	var j, c4, aJ, aK, o, c5, aL, aM, aN, c, c6, aO, aP, p, aQ, aR int32
	var aS, O, c7, aT, q, c8, P, ak, aU, aV, aW, aX, w, D, aY, aZ int32
	var a0, E, a1, a2, a3, a4, a5, a6, a7, a8, a9, Q, c9, al, r, da int32
	var ba, am, bb, an, bc, db, s, d, e, bd, dc, ao, dd, F, be, bf int32
	var de, df, dg, bg, dh, di, ap, bh, bi, dj, dk, x, bj, bk, R, aq int32
	var dl, dm, dn, bl, bm, do, dp, f, bn, bo, bp, bq, dq, dr, G, br int32
	var ar, bs, bt, bu, bv, bw, bx, ds, by, dt, bz, du, dv, g, bA, bB int32
	var bC, dw, dx, H, bD, as, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, dy, bR, dz, bS, dA, dB, dC, bT, dD, dE, dF, dG, y int32
	var bU, bV, bW, bX, I, bY, z, A, k, B, dH, bZ, dI, dJ, dK, b0 int32
	var dL, dM, dN, dO, h, b1, b2, b3, b4, dP, dQ, dR, dS, dT, at, b5 int32
	var b6, dU, S, t, b7, T, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, U, cl, cm, cn, co, cp, cq, cr, i, V, cs, ct, l int32
	var W, cu, cv, cw, cx, cy, cz, cA, cB, C, X, cC, cD, Y, cE, cF int32
	var J, Z, dV, dW, dX, aa, cG, cH, ab, cI, cJ, cK, K int32
	var dY int64
	_, _ = cR, dX
	cL = m.G0
	b = cL - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM
	dY = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dY
	if l3 == 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto D
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto E
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 11807
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 30796
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, N+124823, b)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto j
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	cK = m.G1
	Fn13461(m, cK+11663, 75, cK+2597)
	a = m.M
	K = 0
g:
	m.G0 = b + 96
	return K
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		goto f
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cH
	if cH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 11807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 30796
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, Z+124823, b+32)
	a = m.M
	goto e
ae:
	J = u + 2
	goto c
af:
	J = u + 3
	goto c
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	c0 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[341])))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aI == aj {
		goto ag
	}
	c2 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, n, aH)
	a = m.M
	j = c2
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto ai
	}
	l = 0
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	cy = m.G1
	Fn13461(m, cy+11663, 76, cy+2597)
	a = m.M
	C = 0
F:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto m
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		K = C
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		K = C
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF
	if cF != 0 {
		K = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	K = C
	goto g
G:
	aC = (2 - l2) & 3
	if aC == 0 {
		ai = l2
		goto aj
	}
	ag = l2
	ah = b + 64 + l2<<2
	aD = aC
ak:
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cU == 0 {
		J = ag
		goto c
	}
	aE = ag + 1
	aF = aD + -1
	if aF != 0 {
		ag = aE
		ah = ah + 4
		aD = aF
		goto ak
	}
	ai = aE
aj:
	if uint32(l2+1) < 3 {
		goto h
	}
	u = ai
	v = b + 64 + ai<<2
al:
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if cV == 0 {
		J = u
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cW != 0 {
		goto am
	}
	J = u + 1
	goto c
ab:
	cS = m.G1
	aB = 0
	cT = Fn13583(m, l3, av, b+72, b+64, l2, L, cS+11807, aB)
	a = m.M
	if cT < aB {
		goto e
	}
	goto G
D:
	if l2 != 2 {
		goto ad
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto h
E:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	cN = m.G1
	ay = 0
	cO = Fn13583(m, l3, av, b+72, b+64, l2, L, cN+11807, ay)
	a = m.M
	if cO < ay {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
ac:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto E
am:
	cX = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cX == 0 {
		goto ae
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cY == 0 {
		goto af
	}
	aG = u + 4
	if aG != 2 {
		u = aG
		v = v + 16
		goto al
	}
	goto h
ag:
	c3 = m.Env.PyObject_GetAttr(m, n, aH)
	a = m.M
	j = c3
	goto ah
b:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		C = cz
		goto F
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	C = cB
	goto F
ai:
	c4 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[342])))
	o = m.Env.X_PyType_Lookup(m, aJ, aK)
	a = m.M
	if o == 0 {
		goto ar
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c5)+136))
	if aL != 0 {
		goto as
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		c = o
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aM + 1
	c = o
H:
	c6 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[343])))
	p = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if p == 0 {
		goto at
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+136))
	if aR != 0 {
		goto au
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	aT = aQ
	q = p
aw:
	c8 = m.G43
	if aT == c8 {
		goto ax
	}
	w = 0
	D = q
	aY = b + 76
	aZ = -2147483648
ay:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	E = Fn13451(m, D, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if w == a0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	if E == a5 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	al = c9
az:
	r = *(*int32)(unsafe.Add(a, uint32(al)))
	if r == 0 {
		goto aA
	}
	da = m.G5
	if r != da {
		goto aB
	}
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if ba != 0 {
		al = ba
		goto az
	}
	am = 0
	s = am
	d = am
	e = am
aC:
	bd = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[344])))
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[345])))
	dd = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dc, ao, dd)
	a = m.M
	if F == 0 {
		goto aD
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		x = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = be + 1
	x = F
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bj = b + 76
	bk = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[346])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[347])))
	if aq != dl {
		goto aE
	}
	bl = 24
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(R+bl)))
	if bm == 0 {
		goto M
	}
	do = m.T0[bm].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, bj, -2147483646, 0)
	a = m.M
	f = do
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	bp = 77
	if f == 0 {
		I = bp
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bq + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cZ
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	G = m.Env.PyObject_VectorcallMethod(m, dr, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br < 1073741824 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
p:
	if G == 0 {
		I = bp
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	ds = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[349])))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bz == bx {
		goto aJ
	}
	du = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, n, by)
	a = m.M
	g = du
aK:
	bA = 78
	if g == 0 {
		I = bA
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 1
aL:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	H = m.Env.PyObject_VectorcallMethod(m, dx, b+72, int32(-2147483647), bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bD < 1073741824 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
q:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	if H == bH {
		I = bA
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	if e == bK {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	dy = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[351])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dz)+64))
	if bS != 0 {
		goto aN
	}
	dA = m.Env.PyObject_Call(m, c, bR, int32(0))
	a = m.M
	y = dA
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if y == 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto b
	}
	cr = y
aO:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto b
a:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		l = i
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		l = i
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ct
	if ct != 0 {
		l = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	l = i
	goto i
d:
	bY = m.G1
	Fn13461(m, bY+11663, I, bY+2597)
	a = m.M
	Fn13593(m, Q, b+92, b+88, b+84)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	B = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if B == 0 {
		t = k
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dH)+64))
	if bZ != 0 {
		goto aP
	}
	dI = m.Env.PyObject_Call(m, c, B, int32(0))
	a = m.M
	h = dI
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if h == 0 {
		t = k
		goto v
	}
	dP = m.G31
	if h == dP {
		goto V
	}
	dQ = m.G30
	if h == dQ {
		goto V
	}
	dR = m.G5
	if h != dR {
		goto aQ
	}
V:
	dS = m.G31
	at = base.B2i32(h == dS)
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if at < 0 {
		t = k
		goto v
	}
	if at != 0 {
		goto aS
	}
	dU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13485(m, dU, z, A, k)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	t = S
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	T = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = s
	if T == 0 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if d == 0 {
		i = t
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		i = t
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		i = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = t
	goto a
u:
	i = 0
	goto a
X:
	I = 77
	goto d
ar:
	dj = m.G4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.Env.PyErr_SetObject(m, dk, aK)
	a = m.M
	goto u
as:
	aN = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, o, j, aJ)
	a = m.M
	if aN == 0 {
		goto u
	}
	c = aN
	goto H
o:
	ap = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		i = ap
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		i = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = ap
	goto a
at:
	dh = m.G4
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetObject(m, di, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto o
au:
	O = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, p, j, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	if O == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aT = c7
	q = O
	goto aw
ax:
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aU {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU + 1
aT:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto Y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	w = ak
	D = P
	aY = b + 72
	aZ = 1
	goto ay
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
aV:
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
aW:
	db = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	d = db
	e = an
	goto aC
aD:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aX
	}
	de = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bf, df)
	a = m.M
	if dg == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bg = Fn13464(m, ao)
	a = m.M
	if bg != 0 {
		x = bg
		goto L
	}
	goto X
M:
	dp = m.Env.PyObject_VectorcallDict(m, R, bj, int32(-2147483646), int32(0))
	a = m.M
	f = dp
	goto aG
aE:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+85)))
	if dm&8 == 0 {
		goto M
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	bl = dn
	goto aF
aI:
	ar = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bt = ar
aZ:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto p
aY:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs
	goto aZ
aJ:
	dv = m.Env.PyObject_GetAttr(m, n, by)
	a = m.M
	g = dv
	goto aK
aM:
	as = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bF = as
a1:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto q
a0:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE
	goto a1
aN:
	dB = m.G1
	dC = m.Env.Py_EnterRecursiveCall(m, dB+19531)
	a = m.M
	if dC != 0 {
		goto Z
	}
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, c, bR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bT != 0 {
		y = bT
		goto Q
	}
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD != 0 {
		goto Z
	}
	dE = m.G1
	dF = m.G12
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetString(m, dG, dE+56327)
	a = m.M
Z:
	y = 0
	goto Q
aS:
	if z == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	U = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = s
	if U == 0 {
		goto B
	}
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cl {
		goto B
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cm
	if cm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if d == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto b
	}
	cr = d
	goto aO
aP:
	dJ = m.G1
	dK = m.Env.Py_EnterRecursiveCall(m, dJ+19531)
	a = m.M
	if dK != 0 {
		goto aa
	}
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, c, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b0 != 0 {
		h = b0
		goto S
	}
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL != 0 {
		goto aa
	}
	dM = m.G1
	dN = m.G12
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	m.Env.PyErr_SetString(m, dO, dM+56327)
	a = m.M
aa:
	h = 0
	goto S
aQ:
	dT = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	at = dT
	goto aR
}
