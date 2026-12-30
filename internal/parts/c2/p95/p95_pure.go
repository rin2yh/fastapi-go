//go:build !arm64 && !amd64

package p95

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p94"
	"unsafe"
)

func Fn2825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, cg, b, as, I, at, Z, au, aa, av, ab, aw, ac, ch, ci, ad int32
	var ax, ae, ay, af, az, J, cj, ck, cl, ag, cm, cn, aA, aB, ah, ai int32
	var co, aj, ak, v, w, cp, cq, cr, cs, aC, aD, K, aE, L, al, aF int32
	var ct, aG, aH, A, cu, cv, aI, aJ, aK, aL, aM, c, aN, N, aO, x int32
	var aP, cw, cx, h, aQ, aR, t, cy, cz, cA, cB, aS, aT, aU, aV, aW int32
	var cC, am, cD, B, aX, aY, cE, cF, cG, aZ, i, cH, a0, cI, a1, cJ int32
	var cK, o, O, a2, cL, cM, an, ao, a3, a4, a5, a6, C, a7, y, a8 int32
	var j, a9, ba, bb, bc, cN, cO, cP, cQ, bd, be, bf, bg, bh, cR, cS int32
	var cT, cU, bi, cV, cW, f, bj, ap, cX, cY, bk, D, u, bl, bm, bn int32
	var bo, bp, cZ, bq, c0, br, c1, c2, p, bs, bt, bu, c3, c4, c5, c6 int32
	var c7, aq, c8, c9, k, bv, bw, bx, P, by, da, bz, bA, z, db, dc int32
	var bB, bC, bD, bE, s, bF, bG, dd, E, de, df, dg, dh, di, l, bH int32
	var bI, bJ, bK, dj, dk, bL, dl, dm, dn, F, Q, bM, bN, bO, bP, bQ int32
	var do, dp, bR, R, bS, bT, q, r, bU, bV, d, e, bW, bX, bY, bZ int32
	var n, g, b0, b1, S, b2, b3, T, b4, b5, U, b6, b7, G, V, dq int32
	var dr, ds, W, b8, b9, X, ca, cb, Y, cc, cd, ce, H int32
	var dt, du, cf int64
	_, _, _, _, _, _ = cl, cu, c7, db, dp, ds
	ar = 0
	cg = m.G0
	b = cg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	as = m.G1
	dt = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	if l3 == ar {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto p
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 69038
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 27538
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, J+124398, b+16)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		goto j
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cb
	if cb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	ce = m.G1
	Fn2715(m, ce+69011, 93, ce+1481)
	a = m.M
	H = 0
g:
	m.G0 = b + 112
	return H
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b9
	if b9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 69038
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 27538
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, V+124398, b+48)
	a = m.M
	goto e
P:
	G = w + 2
	goto d
Q:
	G = w + 3
	goto d
R:
	G = l2 + ai
	goto d
h:
	aD = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[2])))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3])))
	if aF < 1 {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if ct != 12 {
		goto s
	}
	aG = m.G1
	aH = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[3]))) = aH
	A = *(*int32)(unsafe.Add(a, uint32(aG+968356+aH<<2)+740))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	cu = m.Env.PyObject_Init(m, A, K)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	c = A
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aN {
		x = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aN + 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		x = N
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aO + 1
	x = N
t:
	aP = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	h = m.Env.PyObject_VectorcallMethod(m, cx, b+80, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	t = 94
	if h == 0 {
		d = c
		e = t
		goto a
	}
	cy = m.G18
	if h == cy {
		goto v
	}
	cz = m.G17
	if h == cz {
		goto v
	}
	cA = m.G5
	if h != cA {
		goto T
	}
v:
	cB = m.G18
	aT = base.B2i32(h == cB)
U:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if aT != 0 {
		goto x
	}
	aW = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[6])))
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[7])))
	cD = *(*int32)(unsafe.Add(a, uint32(am)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cC, am, cD)
	a = m.M
	if B == 0 {
		goto V
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		i = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX + 1
	i = B
y:
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[8])))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a1 == 0 {
		goto W
	}
	cJ = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, i, a0)
	a = m.M
	o = cJ
X:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if o == 0 {
		goto Y
	}
	if 1073741823 < O {
		goto z
	}
	a2 = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cM = m.G12
	if cL == cM {
		goto Z
	}
	C = o
	a7 = b + 84
	y = 0
	a8 = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	j = Fn2706(m, C, a7, a8)
	a = m.M
	if y == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if j == 0 {
		d = c
		e = t
		goto a
	}
	cN = m.G18
	if j == cN {
		goto B
	}
	cO = m.G17
	if j == cO {
		goto B
	}
	cP = m.G5
	if j != cP {
		goto ab
	}
B:
	cQ = m.G18
	bf = base.B2i32(j == cQ)
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if bf == 0 {
		goto x
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[9])))
	cT = m.Env.PyObject_GetOptionalAttr(m, aE, cS, b+80)
	a = m.M
	if cT != 0 {
		goto ad
	}
	cU = m.G17
	bi = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < bi {
		goto ae
	}
	cV = m.G17
	*(*int32)(unsafe.Add(a, uint32(cV))) = bi + 1
ae:
	cW = m.G17
	D = 0
	u = cW
i:
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if D == 0 {
		goto af
	}
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		n = c
		g = bn
		goto b
	}
	bp = m.G17
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	n = c
	g = bp
b:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		H = g
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		H = g
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		H = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = g
	goto g
F:
	aA = 3
	aB = l2 & aA
	if aB == aA {
		ak = l2
		goto ag
	}
	ah = b + 96 + l2<<2
	ai = 0
ah:
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if co == 0 {
		goto R
	}
	aj = ai + 1
	if aB^aj != 3 {
		ah = ah + 4
		ai = aj
		goto ah
	}
	ak = l2 + aj
ag:
	if uint32(l2) < 3 {
		goto h
	}
	v = b + 96 + ak<<2
	w = ak
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if cp == 0 {
		G = w
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cq != 0 {
		goto aj
	}
	G = w + 1
	goto d
M:
	ag = 0
	cm = m.G1
	cn = Fn2803(m, l3, at, b+80, ag, b+96, l2, I, cm+69038, ag)
	a = m.M
	if cn < ag {
		goto e
	}
	goto F
p:
	if l2 != 3 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ay + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	goto h
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = 0
	ch = m.G1
	ci = Fn2803(m, l3, at, b+80, ac, b+96, l2, I, ch+69038, ac)
	a = m.M
	if ci < ac {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto F
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto q
N:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	goto r
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cr == 0 {
		goto P
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cs == 0 {
		goto Q
	}
	aC = w + 4
	if aC != 3 {
		v = v + 16
		w = aC
		goto ai
	}
	goto h
x:
	bX = m.G17
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		n = c
		g = bX
		goto b
	}
	bZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	n = c
	g = bZ
	goto b
a:
	bW = m.G1
	Fn2715(m, bW+69011, e, bW+1481)
	a = m.M
	n = d
	g = 0
	goto b
s:
	cv = *(*int32)(unsafe.Add(a, uint32(K)+152))
	aI = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, K, 0)
	a = m.M
	if aI != 0 {
		c = aI
		goto S
	}
	aJ = 93
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		d = aK
		e = aJ
		goto a
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	d = aM
	e = aJ
	goto a
c:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		d = c
		e = r
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		d = c
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = c
	e = r
	goto a
T:
	aS = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto U
	}
	q = h
	r = 94
	goto c
V:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto aq
	}
	cE = m.G22
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aY, cF)
	a = m.M
	if cG == 0 {
		d = c
		e = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aZ = Fn2718(m, am)
	a = m.M
	if aZ == 0 {
		d = c
		e = t
		goto a
	}
	i = aZ
	goto y
W:
	cK = m.Env.PyObject_GetAttr(m, i, a0)
	a = m.M
	o = cK
	goto X
Y:
	if 1073741823 < O {
		d = c
		e = t
		goto a
	}
	be = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		d = c
		e = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = c
	e = t
	goto a
Z:
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a3 + 1
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a4 + 1
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	C = an
	a7 = b + 80
	y = ao
	a8 = 2
	goto aa
ab:
	bd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bd {
		bf = bd
		goto ac
	}
	q = j
	r = 94
	goto c
ad:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f == 0 {
		d = c
		e = 96
		goto a
	}
	bj = m.G18
	ap = base.B2i32(f == bj)
	if f == bj {
		D = ap
		u = f
		goto i
	}
	cX = m.G17
	if f == cX {
		D = ap
		u = f
		goto i
	}
	cY = m.G5
	if f == cY {
		D = ap
		u = f
		goto i
	}
	bk = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bk {
		D = bk
		u = f
		goto i
	}
	q = f
	r = 96
	goto c
af:
	cZ = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[10])))
	c0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if br == 0 {
		goto at
	}
	c1 = m.T0[br].(func(*base.Module, int32, int32) int32)(m, al, bq)
	a = m.M
	p = c1
au:
	if p != 0 {
		goto av
	}
	d = c
	e = 100
	goto a
at:
	c2 = m.Env.PyObject_GetAttr(m, al, bq)
	a = m.M
	p = c2
	goto au
av:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if bt == 0 {
		goto aw
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if bu != 0 {
		goto ax
	}
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	c4 = m.G1
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, c4+65605, b)
	a = m.M
	q = p
	r = 100
	goto c
ax:
	aq = 100
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[11])))
	k = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, p, c9)
	a = m.M
	if k == 0 {
		q = p
		r = aq
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	bx = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[12])))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[13])))
	if by < 1 {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if da != 20 {
		goto I
	}
	bz = m.G1
	bA = by + -1
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[13]))) = bA
	z = *(*int32)(unsafe.Add(a, uint32(bz+968356+bA<<2)+776))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(z))) = cf
	db = m.Env.PyObject_Init(m, z, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	s = z
ay:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
az:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
aA:
	dd = m.G2
	E = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	df = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[16])))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[17])))
	di = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	l = Fn2812(m, de, dd+1388, df, s, dg, dh, di)
	a = m.M
	if l == 0 {
		F = s
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(dk)
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	if dj != bL {
		dl = m.G1
		dm = m.G9
		dn = *(*int32)(unsafe.Add(a, uint32(dm)))
		m.Env.PyErr_SetString(m, dn, dl+54673)
		a = m.M
		q = l
		r = aq
		goto c
	}
	do = m.G5
	dp = Fn2731(m, l, do, b+80)
	a = m.M
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(bR)
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == bR {
		q = l
		r = aq
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		n = c
		g = R
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		n = c
		g = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = c
	g = R
	goto b
o:
	Q = 100
	bM = m.G1
	Fn2715(m, bM+34413, Q, bM+1481)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		d = c
		e = Q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		d = c
		e = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = c
	e = Q
	goto a
I:
	dc = *(*int32)(unsafe.Add(a, uint32(P)+152))
	bB = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, P, 0)
	a = m.M
	if bB != 0 {
		s = bB
		goto ay
	}
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		F = bC
		goto o
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	F = bE
	goto o
}
func Fn3709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cE, b, w, cF, aa, ab, aE, ac, aF, ad, aG, ae, aH, af, aI, ag int32
	var aJ, ah, cG, cH, aK, cI, x, aL, ai, aM, cJ, y, aN, aj, aO, cK int32
	var aP, cL, aQ, ak, aR, cM, aS, cN, aT, al, aU, cO, aV, cP, aW, am int32
	var cQ, z, cR, cS, cT, A, aX, aY, d, B, aZ, a0, C, a1, a2, a3 int32
	var D, a4, a5, a6, a7, E, a8, a9, ba, bb, bc, F, bd, an, ao, ap int32
	var aq, ar, as, be, cU, G, bf, at, cV, H, bg, au, cW, bh, cX, bi int32
	var av, cY, bj, cZ, bk, aw, c0, bl, c1, bm, p, c, I, J, K, c2 int32
	var bn, bo, c3, c4, bp, l, c5, bq, br, bs, c6, c7, c8, L, bt, bu int32
	var N, bv, bw, O, bx, by, P, bz, bA, Q, bB, bC, bD, bE, c9, ax int32
	var da, q, bF, bG, db, dc, dd, bH, g, de, bI, df, bJ, dg, dh, i int32
	var R, bK, di, dj, ay, az, bL, bM, bN, bO, n, r, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, j, bZ, dk, aA, dl, s, b0, b1, dm, dn int32
	var do, b2, b3, b4, h, dp, b5, dq, b6, dr, ds, k, S, b7, dt, du int32
	var aB, aC, b8, b9, ca, cb, o, t, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, e, f, cp, T, u, cq, cr, U, cs, ct, V int32
	var cu, cv, W, cw, cx, X, cy, cz, Y, cA, cB, Z, cC, cD, v int32
	var aD, dv, dw, dx int64
	_, _, _ = cT, c5, c8
	cE = m.G0
	b = cE - 128
	m.G0 = b
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	w = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cF
	dv = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dx
	if l3 == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto e
	}
	if aa == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49727
	c5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	bq = l + 6718
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	if l2 < 1 {
		goto W
	}
	br = 6
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	if l2 < 1 {
		goto Y
	}
	bs = l + 27538
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, l+124398, b)
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bD = m.G1
	Fn3445(m, bD+49714, 962, bD+4445)
	a = m.M
	v = 0
c:
	m.G0 = b + 128
	return v
z:
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		goto A
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cs {
		goto k
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto l
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	if cx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y == 0 {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cA {
		goto o
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB
	if cB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		v = u
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cC {
		v = u
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD
	if cD != 0 {
		v = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	v = u
	goto c
a:
	cp = m.G1
	Fn3445(m, cp+49714, e, cp+4445)
	a = m.M
	T = f
	u = bo
	goto z
aa:
	if bp != 0 {
		j = c
		goto B
	}
	bE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[26])))
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[27])))
	da = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ax, da)
	a = m.M
	if q == 0 {
		goto ab
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		g = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bF + 1
	g = q
C:
	de = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[29])))
	df = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bJ == 0 {
		goto ac
	}
	dg = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, g, bI)
	a = m.M
	i = dg
ad:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto ae
	}
	if 1073741823 < R {
		goto D
	}
	bK = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	di = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dj = m.G12
	if di == dj {
		goto af
	}
	n = 0
	r = i
	bP = b + 100
	bQ = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	bR = 0
	bS = Fn3456(m, r, bP, bQ, bR)
	a = m.M
	if n == bR {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if bS != 0 {
		goto ah
	}
	e = 969
	f = c
	goto a
d:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
ai:
	bo = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[25])))
	bp = m.Env.PySequence_Contains(m, p, c4)
	a = m.M
	if bo <= bp {
		goto aa
	}
	e = 968
	f = c
	goto a
s:
	d = 0
	switch l2 + -1 {
	case 0:
		an = d
		ao = d
		ap = d
		aq = d
		ar = d
		goto F
	case 1:
		a9 = d
		ba = d
		bb = d
		bc = d
		goto G
	case 2:
		a5 = d
		a6 = d
		a7 = d
		goto H
	case 3:
		a2 = d
		a3 = d
		goto I
	case 4:
		a0 = d
		goto J
	case 5:
		goto aj
	default:
		goto T
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
t:
	ah = 0
	cG = m.G1
	cH = Fn3571(m, l3, l1+l2<<2, b+96, ah, b+64, l2, aa, cG+49727, ah)
	a = m.M
	if cH < ah {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK != 0 {
		ai = aK
		goto ak
	}
	cI = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[23])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	ai = x
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		aj = aM
		goto am
	}
	cJ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[24])))
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aj = y
am:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO != 0 {
		ak = aO
		goto ao
	}
	cK = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aP {
		goto ap
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aP + 1
ap:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	ak = aQ
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR != 0 {
		al = aR
		goto aq
	}
	cM = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aS {
		goto ar
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aS + 1
ar:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	al = aT
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU != 0 {
		am = aU
		goto as
	}
	cO = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aV {
		goto at
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = aV + 1
at:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	am = aW
as:
	if l2 != 0 {
		p = ai
		c = ak
		I = aj
		J = al
		K = am
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cQ != 0 {
		p = ai
		c = ak
		I = aj
		J = al
		K = am
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 49727
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 124857
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, z+124398, b+32)
	a = m.M
	goto e
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	goto t
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto u
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	goto v
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aG {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aG + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aF + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	goto x
S:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto y
F:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	if an != 0 {
		at = an
		goto aB
	}
	cU = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[23])))
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	at = G
aB:
	if ap != 0 {
		au = ap
		goto aD
	}
	cV = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[24])))
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	au = H
aD:
	if ao != 0 {
		av = ao
		goto aF
	}
	cW = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < bh {
		goto aG
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = bh + 1
aG:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	av = bi
aF:
	if aq != 0 {
		aw = aq
		goto aH
	}
	cY = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < bj {
		goto aI
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bj + 1
aI:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	aw = bk
aH:
	if ar != 0 {
		p = at
		c = av
		I = au
		J = aw
		K = ar
		goto d
	}
	c0 = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < bl {
		goto aJ
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = bl + 1
aJ:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	p = at
	c = av
	I = au
	J = aw
	K = bm
	goto d
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	an = F
	ao = bb
	ap = bc
	aq = ba
	ar = a9
	goto F
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	a9 = a5
	ba = a6
	bb = a7
	bc = E
	goto G
I:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	a5 = a2
	a6 = a3
	a7 = D
	goto H
J:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a1 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	a2 = a0
	a3 = C
	goto I
aj:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	a0 = B
	goto J
U:
	bq = l + 7192
	goto V
W:
	br = 1
	goto X
Y:
	bs = l + 124857
	goto Z
K:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	e = cn
	f = co
	goto a
q:
	dp = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[28])))
	dq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if b6 == 0 {
		goto aP
	}
	dr = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, h, b5)
	a = m.M
	k = dr
aQ:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if k == 0 {
		goto aR
	}
	if 1073741823 < S {
		goto L
	}
	b7 = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	du = m.G12
	if dt == du {
		goto aS
	}
	o = 0
	t = k
	cc = b + 96 | 4
	cd = -2147483642
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	ce = 0
	cf = Fn3456(m, t, cc, cd, ce)
	a = m.M
	if o == ce {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	if cf == 0 {
		goto aU
	}
	T = j
	u = cf
	goto z
ae:
	if R <= 1073741823 {
		goto aV
	}
	e = 969
	f = c
	goto a
B:
	bZ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[26])))
	aA = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[27])))
	dl = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aA, dl)
	a = m.M
	if s == 0 {
		goto aW
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		h = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b0 + 1
	h = s
	goto q
ab:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto N
	}
	db = m.G22
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bG, dc)
	a = m.M
	if dd != 0 {
		goto aX
	}
	e = 969
	f = c
	goto a
N:
	bH = Fn3464(m, ax)
	a = m.M
	if bH != 0 {
		g = bH
		goto C
	}
	e = 969
	f = c
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
ac:
	dh = m.Env.PyObject_GetAttr(m, g, bI)
	a = m.M
	i = dh
	goto ad
af:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bL {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bL + 1
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bM {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bM + 1
aZ:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	n = az
	r = ay
	bP = b + 96
	bQ = 2
	goto ag
ah:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	j = bS
	goto B
aW:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto Q
	}
	dm = m.G22
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, b1, dn)
	a = m.M
	if do != 0 {
		goto a0
	}
	e = 970
	f = j
	goto a
Q:
	b2 = Fn3464(m, aA)
	a = m.M
	if b2 != 0 {
		h = b2
		goto q
	}
	e = 970
	f = j
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aV:
	b3 = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	b4 = 969
	if b3 != 0 {
		e = b4
		f = c
		goto a
	}
	cm = g
	cn = b4
	co = c
	goto K
aP:
	ds = m.Env.PyObject_GetAttr(m, h, b5)
	a = m.M
	k = ds
	goto aQ
aR:
	if S <= 1073741823 {
		goto a1
	}
	e = 970
	f = j
	goto a
aS:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b8 + 1
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b9 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b9 + 1
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	o = aC
	t = aB
	cc = b + 96
	cd = 7
	goto aT
aU:
	e = 970
	f = j
	goto a
a1:
	ck = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	cl = 970
	if ck != 0 {
		e = cl
		f = j
		goto a
	}
	cm = h
	cn = cl
	co = j
	goto K
}
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, cz, b, aH, al, am, aI, an, aJ, ao, aK, ap, cA, cB, aL, cC int32
	var aM, cD, aN, L, cE, aq, cF, N, aO, ar, as, aP, at, aQ, cG, aR int32
	var cH, aS, z, cI, aT, aU, cJ, cK, cL, A, c, aV, f, aW, k, cM int32
	var au, t, cN, aX, av, aY, aw, aZ, cO, O, d, e, a0, cP, ax, cQ int32
	var B, a1, a2, cR, cS, cT, a3, g, cU, a4, cV, a5, cW, cX, i, P int32
	var a6, cY, cZ, C, D, a7, a8, ay, az, a9, ba, Q, l, R, u, bb int32
	var v, bc, bd, be, bf, bg, bh, bi, c0, aA, c1, E, bj, bk, c2, c3 int32
	var c4, bl, h, c5, c6, bm, bn, bo, F, c7, S, T, w, n, c8, bp int32
	var c9, da, db, dc, dd, aB, bq, aC, br, de, bs, aD, bt, df, dg, aE int32
	var dh, U, bu, V, bv, bw, bx, W, by, bz, bA, bB, bC, bD, bE, di int32
	var dj, X, bF, bG, bH, bI, bJ, bK, bL, bM, y, dk, dl, G, H, bN int32
	var bO, aF, aG, bP, bQ, Y, o, x, Z, bR, aa, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, dm, b0, dn, b1, ab, b2, b3, b4, b5, do, b6, dp, b7 int32
	var dq, dr, b8, p, q, r, b9, ac, ca, cb, cc, cd, ce, cf, cg, ch int32
	var I, J, ci, j, s, cj, ck, ad, cl, cm, ae, cn, co, af, cp, cq int32
	var cr, ag, ds, dt, du, ah, cs, ct, ai, cu, cv, aj, cw, cx, cy, K int32
	var dv, dw int64
	_, _, _ = cI, cL, du
	ak = 0
	cz = m.G0
	b = cz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aH = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == ak {
		goto C
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto i
	}
	if al == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 65288
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27538
	cI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Y
	}
	aT = z + 6718
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto aa
	}
	aU = 3
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, z+124398, b)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	cy = m.G1
	Fn3445(m, cy+65275, 1348, cy+4445)
	a = m.M
	K = 0
g:
	m.G0 = b + 96
	return K
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 65288
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 27538
	ds = m.G15
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ag+124398, b+32)
	a = m.M
	goto i
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
ac:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aW = b + 68
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(k)+92))
	au = cM
ad:
	t = *(*int32)(unsafe.Add(a, uint32(au)))
	if t == 0 {
		goto ae
	}
	cN = m.G5
	if t != cN {
		goto af
	}
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if aX != 0 {
		au = aX
		goto ad
	}
	av = 0
	O = av
	d = av
	e = av
ag:
	a0 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[26])))
	ax = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[32])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ax, cQ)
	a = m.M
	if B == 0 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		g = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 + 1
	g = B
H:
	cU = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[33])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a5 == 0 {
		goto ai
	}
	cW = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	i = cW
aj:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto ak
	}
	if 1073741823 < P {
		goto I
	}
	a6 = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cZ = m.G12
	if cY == cZ {
		goto al
	}
	Q = -2147483647
	l = 0
	R = aW
	u = i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bb = 0
	v = Fn3456(m, u, R, Q, bb)
	a = m.M
	if l == bb {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	if v == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bi = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[26])))
	aA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[34])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aA, c1)
	a = m.M
	if E == 0 {
		goto am
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		h = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bj + 1
	h = E
L:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G27
	if c5 != c6 {
		goto an
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		y = f
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bm + 1
	y = f
M:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = m.G12
	if dk == dl {
		goto ao
	}
	Y = -2147483646
	o = 0
	x = h
	Z = aW
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bR = 0
	aa = Fn3456(m, x, Z, Y, bR)
	a = m.M
	if o == bR {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	if aa == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
P:
	dm = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < b0 {
		goto ap
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = b0 + 1
ap:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = O
	if ab == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	do = m.G5
	if e == 0 {
		j = do
		s = v
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	dp = m.G5
	if 1073741823 < b6 {
		j = dp
		s = v
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b7
	dq = m.G5
	if b7 != 0 {
		j = dq
		s = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dr = m.G5
	j = dr
	s = v
c:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto Q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		K = j
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		K = j
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		K = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	K = j
	goto g
C:
	switch l2 + -2 {
	case 0:
		ar = ak
		goto R
	case 1:
		goto aq
	default:
		goto X
	}
D:
	ap = 0
	cA = m.G1
	cB = Fn3571(m, l3, l1+l2<<2, b+64, ap, b+80, l2, al, cA+65288, ap)
	a = m.M
	if cB < ap {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aL != 0 {
		L = aL
		goto ar
	}
	cC = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aM {
		goto as
	}
	cD = m.G17
	*(*int32)(unsafe.Add(a, uint32(cD))) = aM + 1
as:
	aN = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	L = aN
ar:
	if 1 < uint32(l2) {
		A = L
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cE == 0 {
		cr = l2
		goto G
	}
	aq = l2 + 1
	if aq == 2 {
		A = L
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+80+aq<<2)))
	if cF == 0 {
		cr = aq
		goto G
	}
	A = L
	goto b
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aK + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	goto D
F:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	goto E
W:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	goto F
R:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	if ar != 0 {
		A = ar
		goto b
	}
	cG = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aR {
		goto ay
	}
	cH = m.G17
	*(*int32)(unsafe.Add(a, uint32(cH))) = aR + 1
ay:
	aS = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	A = aS
	goto b
aq:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aO + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ar = N
	goto R
Y:
	aT = z + 7192
	goto Z
aa:
	aU = 2
	goto ab
af:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aY + 1
aA:
	aw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aZ + 1
aB:
	cO = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	O = t
	d = aw
	e = cO
	goto ag
d:
	ci = m.G1
	Fn3445(m, ci+65275, J, ci+4445)
	a = m.M
	j = 0
	s = I
	goto c
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = O
	if ac == 0 {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ca {
		goto u
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cb
	if cb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto v
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto w
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if q == 0 {
		I = p
		J = r
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		I = p
		J = r
		goto d
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		I = p
		J = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = p
	J = r
	goto d
S:
	p = v
	q = b8
	r = 1354
	goto e
p:
	b8 = 0
	goto S
a:
	F = *(*int32)(unsafe.Add(a, uint32(k)+88))
	c7 = m.G15
	S = 0
	T = 1350
	if F != 0 {
		goto aC
	}
	p = c
	q = S
	r = T
	goto e
ah:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto aD
	}
	cR = m.G22
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, a2, cS)
	a = m.M
	if cT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a3 = Fn3464(m, ax)
	a = m.M
	if a3 == 0 {
		goto a
	}
	g = a3
	goto H
ai:
	cX = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	i = cX
	goto aj
ak:
	if 1073741823 < P {
		goto a
	}
	bo = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
al:
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a7 + 1
aE:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a8 + 1
aF:
	ay = 2
	az = b + 64
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		Q = ay
		l = D
		R = az
		u = C
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		Q = ay
		l = D
		R = az
		u = C
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	Q = ay
	l = D
	R = az
	u = C
	goto l
am:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto aG
	}
	c2 = m.G22
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bk, c3)
	a = m.M
	if c4 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bl = Fn3464(m, aA)
	a = m.M
	if bl == 0 {
		goto p
	}
	h = bl
	goto L
an:
	bn = m.Env.PyObject_Str(m, f)
	a = m.M
	if bn == 0 {
		b8 = h
		goto S
	}
	y = bn
	goto M
aC:
	w = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c7)))
	if w != n {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	V = F
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		goto x
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bw
	if bw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = O
	if W == 0 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		goto y
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bz
	if bz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto z
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto A
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bE + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	X = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483645), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto T
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	if X != 0 {
		goto aK
	}
	I = c
	J = 1356
	goto d
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c8)+84))
	if bp&67108864 == 0 {
		goto aL
	}
	c9 = Fn3462(m, w, n)
	a = m.M
	aE = c9
U:
	if aE != 0 {
		goto aM
	}
	p = c
	q = S
	r = T
	goto e
B:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = bu
	if U == bu {
		goto x
	}
	V = U
	goto aI
aL:
	da = *(*int32)(unsafe.Add(a, uint32(w)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+84))
	if -1 < db {
		goto h
	}
	if -1 < bp {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if dc&1073741824 == 0 {
		goto h
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if dd&64 == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if aB == 0 {
		goto aN
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if 1 <= bq {
		goto aO
	}
	p = c
	q = S
	r = T
	goto e
h:
	dg = m.Env.PyErr_GivenExceptionMatches(m, w, n)
	a = m.M
	aE = dg
	goto U
aN:
	aD = w
aP:
	if aD == 0 {
		goto aQ
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	if bt != n {
		aD = bt
		goto aP
	}
	U = F
	goto B
aO:
	aC = aB + 16
	br = bq
aR:
	de = *(*int32)(unsafe.Add(a, uint32(aC)))
	if de == n {
		U = F
		goto B
	}
	bs = br + -1
	if bs != 0 {
		aC = aC + 4
		br = bs
		goto aR
	}
	p = c
	q = S
	r = T
	goto e
aQ:
	df = m.G24
	aE = base.B2i32(n == df)
	goto U
aM:
	dh = *(*int32)(unsafe.Add(a, uint32(k)+88))
	U = dh
	goto B
aK:
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bH {
		goto V
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	if bI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		bM = bJ
		goto aS
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	bM = bL
aS:
	j = bM
	s = c
	goto c
ao:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bN + 1
aT:
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bO + 1
aU:
	aF = 3
	aG = b + 64
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		Y = aF
		o = H
		x = G
		Z = aG
		goto n
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		Y = aF
		o = H
		x = G
		Z = aG
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	Y = aF
	o = H
	x = G
	Z = aG
	goto n
}
func Fn3748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, cq, b, au, aa, ab, av, ac, aw, ad, ax, ae, cr, cs, ay, ct int32
	var az, cu, aA, L, cv, af, cw, N, aB, ag, ah, aC, ai, aD, cx, aE int32
	var cy, aF, x, cz, aG, aH, cA, cB, cC, i, aI, d, aJ, cD, aj, cE int32
	var y, aK, aL, cF, cG, cH, aM, j, cI, aN, cJ, aO, cK, cL, c, aP int32
	var aQ, aR, aS, cM, ak, cN, z, aT, aU, cO, cP, cQ, aV, g, aW, aX int32
	var cR, cS, A, aY, aZ, a0, cT, cU, al, am, a1, a2, a3, a4, B, a5 int32
	var a6, p, a7, k, a8, a9, ba, bb, bc, bd, cV, be, cW, bf, cX, cY int32
	var e, bg, bh, an, cZ, c0, C, bi, ao, bj, bk, bl, c1, c2, ap, aq int32
	var bm, bn, bo, bp, q, D, bq, br, bs, O, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, c3, c4, c5, c6, bD, bE, bF, c7, ar, c8, E, bG int32
	var bH, c9, da, db, bI, h, dc, bJ, dd, bK, de, df, l, dg, dh, as int32
	var at, bL, bM, bN, bO, r, bP, n, bQ, di, dj, o, bR, P, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, F, s, G, H, b5 int32
	var b6, t, u, v, b7, b8, I, J, Q, R, b9, ca, f, cb, w, S int32
	var cc, cd, T, ce, cf, U, cg, ch, ci, V, dk, dl, dm, W, cj, ck int32
	var X, cl, cm, Y, cn, co, cp, K int32
	var dn, do int64
	_, _, _ = cz, cC, dm
	Z = 0
	cq = m.G0
	b = cq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	if l3 == Z {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto f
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
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 52467
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	cz = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto W
	}
	aG = x + 6718
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 2 {
		goto Y
	}
	aH = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, x+124398, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cn {
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = co
	if co != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	cp = m.G1
	Fn3445(m, cp+52454, 1362, cp+4445)
	a = m.M
	K = 0
d:
	m.G0 = b + 96
	return K
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ck
	if ck != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 52467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 27538
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, V+124398, b+32)
	a = m.M
	goto f
b:
	aI = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[26])))
	aj = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[32])))
	cE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cD, aj, cE)
	a = m.M
	if y == 0 {
		goto aa
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		j = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	j = y
w:
	cI = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[36])))
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aO == 0 {
		goto ab
	}
	cK = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, j, aN)
	a = m.M
	c = cK
ac:
	if c != 0 {
		goto ad
	}
	aP = 0
	F = aP
	s = j
	G = aP
	H = 1363
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if G == 0 {
		I = F
		J = H
		goto j
	}
	t = F
	u = G
	v = H
k:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b7 {
		I = t
		J = v
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		I = t
		J = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	I = t
	J = v
j:
	if I == 0 {
		f = J
		goto a
	}
	Q = I
	R = J
ae:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		f = R
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca
	if ca != 0 {
		f = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = R
a:
	cb = m.G1
	Fn3445(m, cb+52454, f, cb+4445)
	a = m.M
	w = 0
y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		goto l
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		goto m
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		K = w
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		K = w
		goto d
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		K = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	K = w
	goto d
r:
	switch l2 + -2 {
	case 0:
		ag = Z
		goto z
	case 1:
		goto af
	default:
		goto V
	}
s:
	ae = 0
	cr = m.G1
	cs = Fn3571(m, l3, l1+l2<<2, b+80, ae, b+64, l2, aa, cr+52467, ae)
	a = m.M
	if cs < ae {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay != 0 {
		L = ay
		goto ag
	}
	ct = m.G17
	az = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < az {
		goto ah
	}
	cu = m.G17
	*(*int32)(unsafe.Add(a, uint32(cu))) = az + 1
ah:
	aA = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	L = aA
ag:
	if 1 < uint32(l2) {
		i = L
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cv == 0 {
		ci = l2
		goto v
	}
	af = l2 + 1
	if af == 2 {
		i = L
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+64+af<<2)))
	if cw == 0 {
		ci = af
		goto v
	}
	i = L
	goto b
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto s
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto t
U:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto u
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	if ag != 0 {
		i = ag
		goto b
	}
	cx = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aE {
		goto an
	}
	cy = m.G17
	*(*int32)(unsafe.Add(a, uint32(cy))) = aE + 1
an:
	aF = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	i = aF
	goto b
af:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aB + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	ag = N
	goto z
W:
	aG = x + 7192
	goto X
Y:
	aH = 2
	goto Z
aa:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto A
	}
	cF = m.G22
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aL, cG)
	a = m.M
	if cH != 0 {
		goto ap
	}
	f = 1363
	goto a
A:
	aM = Fn3464(m, aj)
	a = m.M
	if aM != 0 {
		j = aM
		goto w
	}
	f = 1363
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ab:
	cL = m.Env.PyObject_GetAttr(m, j, aN)
	a = m.M
	c = cL
	goto ac
B:
	t = 0
	u = c
	v = 1363
	goto k
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	aS = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[26])))
	ak = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[37])))
	cN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cM, ak, cN)
	a = m.M
	if z == 0 {
		goto aq
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		g = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aT + 1
	g = z
D:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aW + 1
ar:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	A = m.Env.PyObject_VectorcallMethod(m, cS, b+80, int32(-2147483647), aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	a0 = 1363
	if A == 0 {
		t = g
		u = c
		v = a0
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = m.G12
	if cT == cU {
		goto as
	}
	B = g
	a5 = b + 84
	a6 = -2147483647
	p = 0
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	a7 = 0
	k = Fn3456(m, B, a5, a6, a7)
	a = m.M
	if p == a7 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if k != 0 {
		goto au
	}
	t = 0
	u = c
	v = a0
	goto k
aq:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto av
	}
	cO = m.G22
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, aU, cP)
	a = m.M
	if cQ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aV = Fn3464(m, ak)
	a = m.M
	if aV == 0 {
		goto B
	}
	g = aV
	goto D
as:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a1 + 1
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a2 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a2 + 1
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	B = al
	a5 = b + 80
	a6 = 2
	p = am
	goto at
au:
	cV = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[39])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bf == 0 {
		goto ay
	}
	cX = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, be)
	a = m.M
	e = cX
az:
	bg = 1363
	if e != 0 {
		goto aA
	}
	F = 0
	s = k
	G = c
	H = bg
	goto i
ay:
	cY = m.Env.PyObject_GetAttr(m, d, be)
	a = m.M
	e = cY
	goto az
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
aB:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	C = m.Env.PyObject_VectorcallMethod(m, c0, b+80, int32(-2147483647), an)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto o
	}
	ao = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		bk = ao
		goto aC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj
aC:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if C == 0 {
		F = an
		s = k
		G = c
		H = bg
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G12
	if c1 == c2 {
		goto aD
	}
	q = 0
	D = c
	bq = b + 80 | 4
	br = -2147483645
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	bs = 0
	O = Fn3456(m, D, bq, br, bs)
	a = m.M
	if q == bs {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	if O != 0 {
		goto aF
	}
	f = 1363
	goto a
aD:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bm + 1
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	q = aq
	D = ap
	bq = b + 80
	br = 4
	goto aE
aF:
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	c3 = m.G18
	if i == c3 {
		goto N
	}
	c4 = m.G17
	if i == c4 {
		goto N
	}
	c5 = m.G5
	if i != c5 {
		goto aI
	}
N:
	c6 = m.G18
	bE = base.B2i32(i == c6)
aJ:
	if bE == 0 {
		goto e
	}
	bF = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[26])))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[41])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c7, ar, c8)
	a = m.M
	if E == 0 {
		goto aK
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		h = E
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bG + 1
	h = E
O:
	dc = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[39])))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bK == 0 {
		goto aL
	}
	de = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, d, bJ)
	a = m.M
	l = de
aM:
	if l != 0 {
		goto aN
	}
	Q = h
	R = 1365
	goto ae
aI:
	bD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bD {
		bE = bD
		goto aJ
	}
	f = 1364
	goto a
aO:
	F = r
	s = l
	G = n
	H = 1365
	goto i
e:
	b2 = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < b3 {
		w = b2
		goto y
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 + 1
	w = b4
	goto y
aK:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto P
	}
	c9 = m.G22
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bH, da)
	a = m.M
	if db != 0 {
		goto aP
	}
	f = 1365
	goto a
P:
	bI = Fn3464(m, ar)
	a = m.M
	if bI != 0 {
		h = bI
		goto O
	}
	f = 1365
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aL:
	df = m.Env.PyObject_GetAttr(m, d, bJ)
	a = m.M
	l = df
	goto aM
aN:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dh = m.G12
	if dg == dh {
		goto aQ
	}
	r = h
	bP = b + 80 | 4
	n = 0
	bQ = -2147483646
aR:
	di = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	dj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[42])))
	if o == 0 {
		goto aO
	}
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bR + 1
aS:
	P = m.Env.PyObject_Vectorcall(m, r, bP, bQ, o)
	a = m.M
	if n == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	if P != 0 {
		goto aT
	}
	f = 1365
	goto a
aQ:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bL {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bL + 1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto T
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	r = as
	bP = b + 80
	n = at
	bQ = 3
	goto aR
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
}
func Fn4069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, ck, b, cl, X, Y, ao, Z, cm, cn, l, G, co, cp, cq, H int32
	var ap, aa, ab, aq, cr, ac, cs, B, ar, I, ct, cu, cv, as, at, au int32
	var cw, cx, cy, av, ad, aw, i, cz, cA, J, K, ax, ay, az, aA, u int32
	var C, aB, aC, aD, cB, n, aE, aF, aG, aH, aI, aJ, aK, aL, aM, cC int32
	var o, aN, aO, p, cD, aP, aQ, aR, d, cE, aS, aT, q, aU, aV, aW int32
	var L, cF, aX, r, cG, N, ae, aY, aZ, a0, a1, v, D, a2, a3, af int32
	var c, a4, a5, a6, a7, a8, a9, ba, E, cH, ag, s, cI, bb, ah, bc int32
	var ai, bd, cJ, O, e, f, be, bf, cK, cL, P, bg, bh, bi, bj, Q int32
	var bk, bl, bm, bn, bo, bp, bq, cM, br, cN, bs, cO, bt, w, x, y int32
	var z, cP, bu, cQ, cR, cS, bv, cT, cU, cV, cW, g, bw, bx, by, bz int32
	var cX, cY, cZ, c0, c1, aj, bA, bB, c2, ak, bC, R, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, S, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, c3, c4, b2, c5, c6, c7, c8, A, b3, b4 int32
	var b5, b6, c9, da, al, b7, b8, db, dc, h, T, b9, ca, U, cb, cc int32
	var V, cd, ce, cf, am, j, k, cg, ch, t, W, ci, cj, F int32
	var dd int64
	_, _ = cq, cv
	an = 0
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	cl = m.G1
	dd = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	if l3 == an {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto b
	}
	if X == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 23194
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 124857
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, I+124398, b)
	a = m.M
b:
	aw = m.G1
	Fn3922(m, aw+23142, 301, aw+2454)
	a = m.M
	F = 0
e:
	m.G0 = b + 80
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W == 0 {
		F = t
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		F = t
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cj
	if cj != 0 {
		F = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = t
	goto e
c:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		t = k
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		t = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = k
	goto f
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto h
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cd {
		goto i
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	cf = m.G1
	Fn3922(m, cf+23142, 305, cf+2454)
	a = m.M
	am = 0
	if h == am {
		t = am
		goto f
	}
	j = h
	k = am
	goto c
d:
	h = 0
	goto a
B:
	cz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cA = m.G12
	if cz == cA {
		goto W
	}
	u = 0
	C = i
	aB = b + 60
	aC = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aD = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cB
	n = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[45])))
	if n == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
Y:
	aF = m.Env.PyObject_Vectorcall(m, C, aB, aC, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if u == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	if aF == aM {
		goto d
	}
	cC = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[46])))
	p = m.Env.X_PyType_Lookup(m, aN, aO)
	a = m.M
	if p == 0 {
		goto Z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cD)+136))
	if aP != 0 {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		d = p
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
	d = p
E:
	cE = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[47])))
	q = m.Env.X_PyType_Lookup(m, aS, aT)
	a = m.M
	if q == 0 {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+136))
	if aV != 0 {
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aW + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aX = aU
	r = q
ae:
	cG = m.G12
	if aX == cG {
		goto af
	}
	v = 0
	D = r
	a2 = b + 60
	a3 = -2147483648
ag:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	c = Fn3921(m, D, a2, a3, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	if v == af {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	if c == a8 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ag = cH
ah:
	s = *(*int32)(unsafe.Add(a, uint32(ag)))
	if s == 0 {
		goto ai
	}
	cI = m.G5
	if s != cI {
		goto aj
	}
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bb != 0 {
		ag = bb
		goto ah
	}
	ah = 0
	O = ah
	e = ah
	f = ah
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
al:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, cL, b+56, int32(-2147483647), bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	if P == bi {
		goto am
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = O
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	if Q == bk {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	cM = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[49])))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cN)+64))
	if bs != 0 {
		goto an
	}
	cO = m.Env.PyObject_Call(m, d, br, int32(0))
	a = m.M
	A = cO
I:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto J
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if A == 0 {
		h = c
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		j = c
		k = P
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		j = c
		k = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = c
	k = P
	goto c
ao:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto K
	}
	cw = m.G22
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, au, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	h = av
	goto a
aq:
	if l == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
p:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	aq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[50])))
	ac = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[51])))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ac, cs)
	a = m.M
	if B == ab {
		goto ao
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ar + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	i = B
	goto B
z:
	if l2 != 1 {
		goto V
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ap {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aa = H
	goto p
A:
	Z = 0
	cm = m.G1
	cn = Fn4005(m, l3, l1+l2<<2, b+56, Z, b+52, l2, X, cm+23194, Z)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cn < Z {
		goto aq
	}
	if l2 != 0 {
		aa = l
		goto p
	}
	if l != 0 {
		aa = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 23194
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 124857
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, G+124398, b+32)
	a = m.M
	goto b
U:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ao {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ao + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	goto A
K:
	ad = Fn3929(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	if ad != 0 {
		i = ad
		goto B
	}
	goto d
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
W:
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ax + 1
au:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto L
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	u = J
	C = K
	aB = b + 56
	aC = 2
	goto X
Z:
	db = m.G4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	m.Env.PyErr_SetObject(m, dc, aO)
	a = m.M
	goto d
aa:
	aR = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, p, o, aN)
	a = m.M
	if aR == 0 {
		goto d
	}
	d = aR
	goto E
l:
	al = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		h = al
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		h = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = al
	goto a
ab:
	c9 = m.G4
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.Env.PyErr_SetObject(m, da, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto l
ac:
	L = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, q, o, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if L == 0 {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aX = cF
	r = L
	goto ae
af:
	N = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY + 1
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aZ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto M
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	v = ae
	D = N
	a2 = b + 56
	a3 = 1
	goto ag
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bc + 1
ay:
	ai = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd + 1
az:
	cJ = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	O = s
	e = ai
	f = cJ
	goto ak
an:
	c3 = m.G1
	c4 = m.Env.Py_EnterRecursiveCall(m, c3+12755)
	a = m.M
	if c4 != 0 {
		goto N
	}
	b2 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, d, br, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b2 != 0 {
		A = b2
		goto I
	}
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 != 0 {
		goto N
	}
	c6 = m.G1
	c7 = m.G20
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+51292)
	a = m.M
N:
	A = 0
	goto I
am:
	bt = m.G1
	Fn3922(m, bt+23142, 306, bt+2454)
	a = m.M
	Fn4030(m, E, b+72, b+76, b+68)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if z == 0 {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(cP)+64))
	if bu != 0 {
		goto aA
	}
	cQ = m.Env.PyObject_Call(m, d, z, int32(0))
	a = m.M
	g = cQ
O:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto P
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto Q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	if g == 0 {
		goto q
	}
	cX = m.G18
	if g == cX {
		goto R
	}
	cY = m.G17
	if g == cY {
		goto R
	}
	cZ = m.G5
	if g != cZ {
		goto aB
	}
R:
	c0 = m.G18
	aj = base.B2i32(g == c0)
aC:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	if aj < 0 {
		goto q
	}
	if aj != 0 {
		goto aD
	}
	c2 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3945(m, c2, w, x, y)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
q:
	bC = *(*int32)(unsafe.Add(a, uint32(E)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = O
	if R == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto s
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f == 0 {
		h = c
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		h = c
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		h = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = c
	goto a
aD:
	if w == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	if x == bL {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	if y == bO {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	bR = *(*int32)(unsafe.Add(a, uint32(E)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = O
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	if S == bS {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bZ = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		j = c
		k = bZ
		goto c
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 + 1
	j = c
	k = b1
	goto c
aA:
	cR = m.G1
	cS = m.Env.Py_EnterRecursiveCall(m, cR+12755)
	a = m.M
	if cS != 0 {
		goto T
	}
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, d, z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		g = bv
		goto O
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT != 0 {
		goto T
	}
	cU = m.G1
	cV = m.G20
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+51292)
	a = m.M
T:
	g = 0
	goto O
aB:
	c1 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	aj = c1
	goto aC
}
func Fn4279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cr, b, aJ, cs, ab, aK, an, aL, ao, aM, ct, cu, ap, aN, aq, aO int32
	var ac, cv, cw, cx, cy, cz, aP, ar, as, aQ, cA, aR, aS, at, n, o int32
	var cB, cC, cD, cE, aT, cF, aU, ad, p, cG, aV, cH, cI, k, ae, cJ int32
	var cK, aW, aX, aY, aZ, cL, au, cM, C, a0, a1, cN, cO, cP, a2, cQ int32
	var a3, cR, a4, cS, cT, e, cU, cV, cW, cX, a5, a6, a7, a8, a9, cY int32
	var cZ, ba, c0, bb, c1, av, c2, D, bc, bd, c3, c4, c5, be, c6, aw int32
	var c7, E, bf, bg, c8, c9, da, bh, bi, db, ax, dc, F, bj, bk, dd int32
	var de, df, bl, f, l, dg, bm, dh, di, dj, dk, q, bn, bo, r, bp int32
	var bq, br, bs, dl, dm, af, bt, bu, bv, g, bw, dn, ay, do, G, bx int32
	var by, dp, dq, dr, bz, h, ds, dt, az, aA, bA, bB, bC, bD, H, s int32
	var bE, bF, du, dv, t, bG, bH, bI, bJ, bK, ag, bL, bM, bN, bO, i int32
	var bP, dw, aB, dx, I, bQ, bR, dy, dz, dA, bS, j, dB, dC, aC, aD int32
	var bT, bU, bV, bW, J, bX, u, bY, dD, dE, v, bZ, b0, b1, b2, b3 int32
	var b4, ah, b5, b6, b7, b8, aE, aF, aG, aH, K, L, N, b9, ca, O int32
	var P, Q, aI, w, x, y, z, cb, cc, R, S, T, U, V, W, cd int32
	var ce, X, Y, A, B, cf, cg, c, ch, d, ai, ci, cj, aj, ck, cl int32
	var Z, ak, dF, dG, dH, al, cm, cn, am, co, cp, cq, aa int32
	var dI int64
	_, _, _ = cx, dj, dH
	cr = m.G0
	b = cr - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	dI = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	if l3 == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto t
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto u
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 6714
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac + 27538
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, ac+124398, b+16)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
h:
	cq = m.G1
	Fn4106(m, cq+6698, 541, cq+3479)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cm {
		goto e
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cn
	if cn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 6714
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 27538
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, ak+124398, b+48)
	a = m.M
	goto d
X:
	Z = n + 2
	goto c
Y:
	Z = n + 3
	goto c
g:
	cF = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[54])))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aV == 0 {
		goto Z
	}
	cH = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, aU)
	a = m.M
	k = cH
aa:
	if k != 0 {
		goto ab
	}
	c = 542
a:
	ch = m.G1
	Fn4106(m, ch+6698, c, ch+3479)
	a = m.M
	d = 0
b:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ci {
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cj
	if cj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		aa = d
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ck {
		aa = d
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cl
	if cl != 0 {
		aa = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	aa = d
	goto f
v:
	aP = (2 - l2) & 3
	if aP == 0 {
		at = l2
		goto ac
	}
	ar = l2
	as = b + 72 + l2<<2
	aQ = aP
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(as)))
	if cA == 0 {
		Z = ar
		goto c
	}
	aR = ar + 1
	aS = aQ + -1
	if aS != 0 {
		ar = aR
		as = as + 4
		aQ = aS
		goto ad
	}
	at = aR
ac:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = at
	o = b + 72 + at<<2
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if cB == 0 {
		Z = n
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cC != 0 {
		goto af
	}
	Z = n + 1
	goto c
U:
	cy = m.G1
	cz = Fn4198(m, l3, aK, b+80, b+72, l2, ab, cy+6714)
	a = m.M
	if cz < 0 {
		goto d
	}
	goto v
t:
	if l2 != 2 {
		goto W
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aO + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto g
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ct = m.G1
	cu = Fn4198(m, l3, aK, b+80, b+72, l2, ab, ct+6714)
	a = m.M
	if cu < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
V:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto u
af:
	cD = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cD == 0 {
		goto X
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cE == 0 {
		goto Y
	}
	aT = n + 4
	if aT != 2 {
		n = aT
		o = o + 16
		goto ae
	}
	goto g
Z:
	cI = m.Env.PyObject_GetAttr(m, p, aU)
	a = m.M
	k = cI
	goto aa
ab:
	ae = 0
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[55])))
	aW = Fn4277(m, k, cK)
	a = m.M
	if ae <= aW {
		goto ak
	}
	aG = k
	aH = 542
w:
	K = aG
	L = 0
	N = aH
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b9 {
		O = ae
		P = L
		Q = N
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ca
	if ca != 0 {
		O = ae
		P = L
		Q = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	O = ae
	P = L
	Q = N
j:
	aI = 0
	if P == aI {
		R = O
		S = aI
		T = Q
		goto k
	}
	w = O
	x = aI
	y = P
	z = Q
l:
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		R = w
		S = x
		T = z
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cc
	if cc != 0 {
		R = w
		S = x
		T = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	R = w
	S = x
	T = z
k:
	if R == 0 {
		X = S
		Y = T
		goto m
	}
	U = R
	V = S
	W = T
y:
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		X = V
		Y = W
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce != 0 {
		X = V
		Y = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	X = V
	Y = W
m:
	if X == 0 {
		c = Y
		goto a
	}
	A = X
	B = Y
n:
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cf {
		c = B
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cg
	if cg != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	c = B
	goto a
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if aW == 0 {
		goto al
	}
	aZ = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[56])))
	au = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[57])))
	cM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cL, au, cM)
	a = m.M
	if C == 0 {
		goto am
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		d = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 + 1
	d = C
	goto b
al:
	cQ = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[58])))
	cR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a4 == 0 {
		goto an
	}
	cS = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, p, a3)
	a = m.M
	e = cS
ao:
	if e != 0 {
		goto ap
	}
	c = 544
	goto a
am:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto A
	}
	cN = m.G22
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, a1, cO)
	a = m.M
	if cP != 0 {
		goto aq
	}
	c = 543
	goto a
A:
	a2 = Fn4119(m, au)
	a = m.M
	if a2 != 0 {
		d = a2
		goto b
	}
	c = 543
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
an:
	cT = m.Env.PyObject_GetAttr(m, p, a3)
	a = m.M
	e = cT
	goto ao
ap:
	cU = m.G18
	if e == cU {
		goto B
	}
	cV = m.G17
	if e == cV {
		goto B
	}
	cW = m.G5
	if e != cW {
		goto ar
	}
B:
	cX = m.G18
	a7 = base.B2i32(e == cX)
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if a7 == 0 {
		goto at
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[59])))
	ba = Fn4223(m, ad, cZ)
	a = m.M
	if 0 <= ba {
		goto au
	}
	c = 545
	goto a
ar:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a5 <= a6 {
		a7 = a6
		goto as
	}
	K = e
	L = a5
	N = 544
	goto x
D:
	aG = i
	aH = 546
	goto w
o:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	d = aE
	goto b
p:
	bP = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[56])))
	aB = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[60])))
	dx = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aB, dx)
	a = m.M
	if I == 0 {
		goto av
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		j = I
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ + 1
	j = I
E:
	dB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dC = m.G12
	if dB == dC {
		goto aw
	}
	J = j
	bX = b + 84
	u = 0
	bY = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dE
	v = Fn4115(m, J, bX, bY)
	a = m.M
	if u == 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto F
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	b3 = 546
	if v == 0 {
		aG = i
		aH = b3
		goto w
	}
	b4 = 0
	ah = Fn4217(m, i, v, b4)
	a = m.M
	if ah == b4 {
		K = i
		L = v
		N = b3
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		d = ah
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		d = ah
		goto b
	}
	aE = ah
	aF = v
	goto o
r:
	bw = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[56])))
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[60])))
	do = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dn, ay, do)
	a = m.M
	if G == 0 {
		goto ay
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		h = G
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bx + 1
	h = G
H:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dt = m.G12
	if ds == dt {
		goto az
	}
	H = h
	s = 0
	bE = b + 84
	bF = -2147483646
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	t = Fn4115(m, H, bE, bF)
	a = m.M
	if s == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if t != 0 {
		goto aB
	}
	A = g
	B = 548
	goto n
at:
	bi = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[56])))
	ax = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[63])))
	dc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, db, ax, dc)
	a = m.M
	if F == 0 {
		goto aC
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		f = F
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bj + 1
	f = F
J:
	l = m.Env.PyObject_Repr(m, ad)
	a = m.M
	if l != 0 {
		goto aD
	}
	U = f
	V = 0
	W = 550
	goto y
au:
	c0 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[56])))
	if ba == 0 {
		goto aE
	}
	c1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[64])))
	c2 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, bb, av, c2)
	a = m.M
	if D == 0 {
		goto aF
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		i = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bc + 1
	i = D
	goto p
aE:
	c6 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[65])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bb, aw, c7)
	a = m.M
	if E == 0 {
		goto aG
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		g = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bf + 1
	g = E
	goto r
aF:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto K
	}
	c3 = m.G22
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bd, c4)
	a = m.M
	if c5 != 0 {
		goto aH
	}
	c = 546
	goto a
K:
	be = Fn4119(m, av)
	a = m.M
	if be != 0 {
		i = be
		goto p
	}
	c = 546
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aG:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto L
	}
	c8 = m.G22
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bg, c9)
	a = m.M
	if da != 0 {
		goto aI
	}
	c = 548
	goto a
L:
	bh = Fn4119(m, aw)
	a = m.M
	if bh != 0 {
		g = bh
		goto r
	}
	c = 548
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aC:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto M
	}
	dd = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bk, de)
	a = m.M
	if df != 0 {
		goto aJ
	}
	c = 550
	goto a
M:
	bl = Fn4119(m, ax)
	a = m.M
	if bl != 0 {
		f = bl
		goto J
	}
	c = 550
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aD:
	dg = m.G5
	if l == dg {
		bm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bm + 66912
		dh = m.G4
		di = *(*int32)(unsafe.Add(a, uint32(dh)))
		dj = m.Env.PyErr_Format(m, di, bm+124562, b)
		a = m.M
		dk = m.G5
		w = f
		x = 0
		y = dk
		z = 550
		goto l
	}
	q = m.Env.PyUnicode_AsASCIIString(m, l)
	a = m.M
	if q == 0 {
		O = f
		P = l
		Q = 550
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	r = m.Env.PyNumber_Add(m, f, q)
	a = m.M
	if r == 0 {
		U = f
		V = q
		W = 550
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto O
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[66])))
	af = m.Env.PyNumber_Add(m, r, dm)
	a = m.M
	if af == 0 {
		bt = 0
		w = bt
		x = bt
		y = r
		z = 550
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		d = af
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		d = af
		goto b
	}
	aE = af
	aF = r
	goto o
ay:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto Q
	}
	dp = m.G22
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, by, dq)
	a = m.M
	if dr != 0 {
		goto aK
	}
	A = g
	B = 548
	goto n
Q:
	bz = Fn4119(m, ay)
	a = m.M
	if bz != 0 {
		h = bz
		goto H
	}
	A = g
	B = 548
	goto n
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
az:
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bA + 1
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bB {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bB + 1
aM:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	H = az
	s = aA
	bE = b + 80
	bF = 3
	goto aA
aB:
	bK = 0
	ag = Fn4217(m, g, t, bK)
	a = m.M
	if ag == 0 {
		w = bK
		x = g
		y = t
		z = 548
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		d = ag
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO == 0 {
		aE = ag
		aF = t
		goto o
	}
	d = ag
	goto b
av:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aN
	}
	dy = m.G22
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bR, dz)
	a = m.M
	if dA == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bS = Fn4119(m, aB)
	a = m.M
	if bS == 0 {
		goto D
	}
	j = bS
	goto E
aw:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bT + 1
aO:
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU + 1
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	J = aC
	bX = b + 80
	u = aD
	bY = 3
	goto ax
}
func Fn5157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cL, c, aP, ar, as, aQ, cM, cN, aR, cO, aS, cP, aT, at, aU int32
	var cQ, aV, cR, aW, au, cS, G, cT, cU, cV, H, aX, aY, av, aZ, cW int32
	var I, cX, a0, cY, aw, i, g, J, a1, a2, cZ, ax, c0, t, a3, K int32
	var c1, c2, c3, L, a4, a5, N, a6, a7, a8, a9, c4, c5, c6, ba, O int32
	var ay, e, az, c7, aA, bb, c8, c9, da, db, bc, bd, be, bf, dc, aB int32
	var dd, u, bg, bh, de, df, dg, bi, v, bj, dh, aC, di, w, bk, bl int32
	var dj, dk, dl, bm, P, Q, dm, aD, bn, dn, do, j, k, bo, bp, bq int32
	var br, bs, dp, dq, dr, bt, ds, bu, bv, bw, bx, by, aE, bz, bA, aF int32
	var bB, bC, bD, bE, dt, l, q, bF, bG, bH, bI, bJ, du, b, d, dv int32
	var bK, bL, bM, dw, dx, dy, dz, dA, dB, dC, bN, dD, bO, dE, dF, x int32
	var bP, bQ, bR, dG, aG, dH, y, bS, bT, dI, dJ, dK, bU, f, bV, dL int32
	var aH, dM, z, bW, bX, dN, dO, dP, bY, h, dQ, dR, bZ, b0, b1, b2 int32
	var R, dS, dT, dU, b3, b4, b5, b6, dV, b7, dW, b8, dX, dY, A, b9 int32
	var ca, dZ, cb, d0, cc, d1, d2, B, cd, ce, d3, d4, aI, d5, d6, r int32
	var cf, cg, ch, aJ, d7, d8, d9, ci, ea, cj, eb, ec, C, ck, cl, S int32
	var cm, cn, co, cp, n, o, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var aK, aL, aM, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, D int32
	var af, ag, ah, ai, aj, ak, E, cA, aN, al, am, an, cB, cC, s, p int32
	var cD, cE, ao, cF, cG, ap, cH, cI, aq, cJ, cK, F int32
	var ed, ee int64
	_, _ = cV, c3
	aO = 0
	cL = m.G0
	c = cL - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	aP = m.G1
	ed = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ee
	if l3 == aO {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto k
	}
	if ar == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 48014
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 124857
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, K+124398, c)
	a = m.M
c:
	L = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if L == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if N == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	a8 = m.G1
	Fn5002(m, a8+47983, 786, a8+1555)
	a = m.M
	F = 0
d:
	m.G0 = c + 96
	return F
e:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if ao == 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ap == 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cH {
		goto o
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cI
	if cI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if aq == 0 {
		F = p
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cJ {
		F = p
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cK
	if cK != 0 {
		F = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	F = p
	goto d
w:
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		s = al
		p = am
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		s = al
		p = am
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	s = al
	p = am
	goto e
f:
	Fn4980(m, ag)
	a = m.M
	Fn4980(m, af)
	a = m.M
	Fn4980(m, aj)
	a = m.M
	Fn4980(m, ai)
	a = m.M
	Fn4980(m, ah)
	a = m.M
	cA = m.G1
	Fn5002(m, cA+47983, ak, cA+1555)
	a = m.M
	aN = 0
	if E == aN {
		s = D
		p = aN
		goto e
	}
	al = D
	am = aN
	an = E
	goto w
g:
	D = J
	af = Z
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	E = 0
	goto f
h:
	Z = U
	aa = 0
	ab = V
	ac = W
	ad = X
	ae = Y
	goto g
x:
	T = 0
	U = T
	V = T
	W = T
	X = T
	Y = 806
	goto h
p:
	ay = 0
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto X
	}
	az = 0
	Z = az
	aa = O
	ab = az
	ac = az
	ad = ay
	ae = 806
	goto g
Y:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto Z
	}
	c4 = m.G22
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a9, c5)
	a = m.M
	if c6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ba = Fn5005(m, ax)
	a = m.M
	if ba == 0 {
		goto x
	}
	O = ba
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a1 + 1
aa:
	a2 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[69])))
	ax = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[70])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ax, c0)
	a = m.M
	if t == 0 {
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		O = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
	O = t
	goto p
t:
	if l2 != 1 {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = av
	cW = m.G18
	I = *(*int32)(unsafe.Add(a, uint32(cW)))
	if I < 1073741824 {
		goto ac
	}
	cX = m.G18
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cX
y:
	aw = m.G18
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aw
	i = aw
	g = aw
	goto q
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if H == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	if aY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
u:
	cM = m.G1
	cN = Fn5104(m, l3, l1+l2<<2, c+64, c+80, l2, ar, cM+48014)
	a = m.M
	if cN < 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aR != 0 {
		at = aR
		goto ad
	}
	cO = m.G18
	aS = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aS {
		goto ae
	}
	cP = m.G18
	*(*int32)(unsafe.Add(a, uint32(cP))) = aS + 1
ae:
	aT = m.G18
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aT
	at = aT
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if aU != 0 {
		au = aU
		goto af
	}
	cQ = m.G18
	aV = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aV {
		goto ag
	}
	cR = m.G18
	*(*int32)(unsafe.Add(a, uint32(cR))) = aV + 1
ag:
	aW = m.G18
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aW
	au = aW
af:
	if l2 != 0 {
		i = at
		g = au
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cS != 0 {
		i = at
		g = au
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + 48014
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 124857
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, G+124398, c+32)
	a = m.M
	goto k
V:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aQ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = as
	goto u
ac:
	a0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a0))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a0
	if I == 1073741823 {
		goto y
	}
	cY = m.G18
	*(*int32)(unsafe.Add(a, uint32(cY))) = I + 2
	goto y
X:
	c7 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[71])))
	bb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bb {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bb + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aA
	c8 = m.G18
	if i == c8 {
		goto z
	}
	c9 = m.G17
	if i == c9 {
		goto z
	}
	da = m.G5
	if i != da {
		goto aj
	}
z:
	db = m.G18
	be = base.B2i32(i == db)
ak:
	if be == 0 {
		goto al
	}
	bf = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[69])))
	aB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[72])))
	dd = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dc, aB, dd)
	a = m.M
	if u == 0 {
		goto am
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		v = u
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bg + 1
	v = u
A:
	bj = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[69])))
	aC = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[73])))
	di = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dh, aC, di)
	a = m.M
	if w == 0 {
		goto an
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		P = w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bk + 1
	P = w
B:
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto ao
	}
	U = e
	V = 0
	W = P
	X = v
	Y = 807
	goto h
r:
	U = e
	V = 0
	W = aK
	X = aL
	Y = aM
	goto h
aj:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bc <= bd {
		be = bd
		goto ak
	}
	aK = bc
	aL = 0
	aM = 807
	goto r
C:
	cz = 0
	aK = cz
	aL = cz
	aM = 807
	goto r
D:
	aK = 0
	aL = v
	aM = 807
	goto r
s:
	k = m.Env.PyNumber_Add(m, e, j)
	a = m.M
	if k != 0 {
		goto ap
	}
	bo = 0
	Z = e
	aa = j
	ab = bo
	ac = bo
	ad = ay
	ae = 807
	goto g
al:
	dm = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[74])))
	bn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bn {
		j = aD
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bn + 1
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[74])))
	j = do
	goto s
am:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aq
	}
	de = m.G22
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bh, df)
	a = m.M
	if dg == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bi = Fn5005(m, aB)
	a = m.M
	if bi == 0 {
		goto C
	}
	v = bi
	goto A
an:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto ar
	}
	dj = m.G22
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, bl, dk)
	a = m.M
	if dl == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bm = Fn5005(m, aC)
	a = m.M
	if bm == 0 {
		goto D
	}
	P = bm
	goto B
ao:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = v
	j = Q
	goto s
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	dp = m.G5
	dq = m.G17
	dr = m.G18
	bt = base.B2i32(g == dr) | (base.B2i32(g == dq) | base.B2i32(g == dp))
	if bt != 1 {
		goto as
	}
	ds = m.G18
	bx = base.B2i32(g == ds)
at:
	if bx == 0 {
		goto au
	}
	by = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[75])))
	bz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= bz {
		l = aE
		goto G
	}
	bC = by + 989088
	bD = bz
	bE = aE
av:
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	dt = *(*int32)(unsafe.Add(a, uint32(bC)))
	l = dt
G:
	q = m.Env.PyNumber_Add(m, k, l)
	a = m.M
	if q != 0 {
		goto aw
	}
	bF = 0
	Z = bF
	aa = l
	ab = k
	ac = bF
	ad = ay
	ae = 808
	goto g
as:
	bu = 0
	bv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bu <= bv {
		bx = bv
		goto at
	}
	bw = 0
	U = bw
	V = k
	W = bu
	X = bw
	Y = 808
	goto h
au:
	bA = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[74])))
	bB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bB {
		l = aF
		goto G
	}
	bC = bA + 988944
	bD = bB
	bE = aF
	goto av
aw:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	du = m.G18
	b = J
a:
	d = 0
	dv = m.Env.PyObject_IsInstance(m, b, q)
	a = m.M
	switch dv + 1 {
	case 0:
		D = b
		af = d
		ag = d
		ah = d
		ai = d
		aj = d
		ak = 811
		E = q
		goto f
	case 1:
		goto ax
	default:
	}
	if bt != 0 {
		bM = base.B2i32(g == du)
		goto J
	}
	bK = 0
	bL = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bK <= bL {
		bM = bL
		goto J
	}
	cq = bK
	cr = 0
	cs = 812
ay:
	ct = 0
	cu = ct
	cv = ct
	cw = cq
	cx = cr
	cy = cs
az:
	D = b
	af = cu
	ag = 0
	ah = cv
	ai = cw
	aj = cx
	ak = cy
	E = q
	goto f
b:
	cq = 0
	cr = n
	cs = o
	goto ay
K:
	n = d
	o = 814
	goto b
L:
	cp = 0
	cu = cn
	cv = cp
	cw = cp
	cx = d
	cy = co
	goto az
M:
	cn = f
	co = 814
	goto L
ax:
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 1
aA:
	al = b
	am = b
	an = q
	goto w
J:
	if bM == 0 {
		goto N
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[76])))
	dy = m.Env.PyObject_IsInstance(m, b, dx)
	a = m.M
	if dy != 0 {
		goto aB
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[77])))
	dB = m.Env.PyObject_IsInstance(m, b, dA)
	a = m.M
	if dB == 0 {
		goto N
	}
aB:
	dC = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[78])))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bO == 0 {
		goto aC
	}
	dE = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, b, bN)
	a = m.M
	x = dE
aD:
	if x != 0 {
		goto aE
	}
	n = d
	o = 813
	goto b
i:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b = S
	goto a
N:
	bR = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[69])))
	aG = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[72])))
	dH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aG, dH)
	a = m.M
	if y == 0 {
		goto aF
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		f = y
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bS + 1
	f = y
O:
	bV = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[69])))
	aH = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[73])))
	dM = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aH, dM)
	a = m.M
	if z == 0 {
		goto aG
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		h = z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bW + 1
	h = z
P:
	dQ = m.Env.PyObject_IsInstance(m, b, f)
	a = m.M
	if dQ != 0 {
		goto aH
	}
	dR = m.Env.PyObject_IsInstance(m, b, h)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto Q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if dR != 0 {
		goto j
	}
	R = 0
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[71])))
	dU = m.Env.PyObject_IsInstance(m, b, dT)
	a = m.M
	switch dU + 1 {
	case 0:
		D = b
		af = R
		ag = R
		ah = R
		ai = R
		aj = d
		ak = 816
		E = q
		goto f
	case 1:
		goto aI
	default:
	}
	dZ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[79])))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if cc == 0 {
		goto aJ
	}
	d1 = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, b, cb)
	a = m.M
	B = d1
aK:
	if B != 0 {
		goto aL
	}
	n = d
	o = 817
	goto b
aC:
	dF = m.Env.PyObject_GetAttr(m, b, bN)
	a = m.M
	x = dF
	goto aD
aE:
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bP {
		b = x
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	if bQ != 0 {
		b = x
		goto a
	}
	S = x
	goto i
aF:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aM
	}
	dI = m.G22
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bT, dJ)
	a = m.M
	if dK == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bU = Fn5005(m, aG)
	a = m.M
	if bU == 0 {
		goto K
	}
	f = bU
	goto O
aG:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aN
	}
	dN = m.G22
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bX, dO)
	a = m.M
	if dP == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bY = Fn5005(m, aH)
	a = m.M
	if bY == 0 {
		goto M
	}
	h = bY
	goto P
aI:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[80])))
	if d4 == 0 {
		goto S
	}
	aI = 820
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[70])))
	r = Fn4993(m, d6)
	a = m.M
	if r == 0 {
		n = d
		o = aI
		goto b
	}
	cf = m.Env.PyObject_IsInstance(m, b, r)
	a = m.M
	if cf == -1 {
		cn = r
		co = aI
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	if cf != 0 {
		goto S
	}
	aJ = 0
	d7 = m.G57
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	Fn5037(m, d8, aJ, aJ)
	a = m.M
	n = aJ
	o = aI
	goto b
j:
	dV = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[81])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if b8 == 0 {
		goto aO
	}
	dX = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, b, b7)
	a = m.M
	A = dX
aP:
	if A != 0 {
		goto aQ
	}
	n = d
	o = 815
	goto b
aH:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto j
aO:
	dY = m.Env.PyObject_GetAttr(m, b, b7)
	a = m.M
	A = dY
	goto aP
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b9 {
		b = A
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	if ca != 0 {
		b = A
		goto a
	}
	S = A
	goto i
aJ:
	d2 = m.Env.PyObject_GetAttr(m, b, cb)
	a = m.M
	B = d2
	goto aK
aL:
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cd {
		b = B
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	if ce != 0 {
		b = B
		goto a
	}
	S = B
	goto i
S:
	d9 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[81])))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if cj == 0 {
		goto aR
	}
	eb = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, b, ci)
	a = m.M
	C = eb
aS:
	if C != 0 {
		goto aT
	}
	n = d
	o = 821
	goto b
aR:
	ec = m.Env.PyObject_GetAttr(m, b, ci)
	a = m.M
	C = ec
	goto aS
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ck {
		b = C
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	if cl != 0 {
		b = C
		goto a
	}
	S = C
	goto i
}
func Fn5982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, ap, bZ, H, aq, X, ar, Y, as, b0, b1, Z, at, aa, au int32
	var I, b2, b3, b4, b5, b6, av, ab, ac, aw, b7, ax, ay, ad, o, p int32
	var b8, b9, ca, cb, az, f, c, aA, aB, cc, ae, cd, w, aC, aD, ce int32
	var cf, cg, aE, g, ch, aF, ci, aG, cj, ck, d, q, aH, aI, cl, aJ int32
	var cm, cn, co, aK, cp, aL, cq, cr, cs, aM, ct, aN, cu, cv, cw, aO int32
	var cx, aP, cy, cz, cA, aQ, cB, cC, af, ag, aR, aS, aT, aU, aV, r int32
	var k, aW, cD, cE, cF, cG, cH, l, aX, x, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, cI, cJ, y, z, a7, a8, ah, ai, a9, ba, i, n, J int32
	var K, h, bb, bc, bd, be, bf, bg, bh, bi, cK, cL, e, bj, bk, bl int32
	var bm, bn, cM, cN, cO, aj, cP, cQ, L, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, s, t, u, v, bA, ak, A, B, N, C, al int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, am, cR, O, an, P int32
	var ao, bM, D, E, Q, R, bN, bO, j, S, bP, bQ, T, bR, bS, F int32
	var U, cS, cT, cU, V, bT, bU, W, bV, bW, bX, G int32
	var cV int64
	_, _, _, _, _, _, _ = b4, co, cs, cw, cA, cO, cU
	bY = m.G0
	b = bY - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	ap = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bZ
	cV = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cV
	if l3 == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto q
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto r
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I + 24235
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I + 27538
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, I+124398, b+80)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if W == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	bX = m.G1
	Fn5680(m, bX+24171, 621, bX+3791)
	a = m.M
	G = 0
e:
	m.G0 = b + 176
	return G
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if V == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto d
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 24235
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U + 27538
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, U+124398, b+112)
	a = m.M
	goto c
K:
	F = o + 2
	goto a
L:
	F = o + 3
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
M:
	aB = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[84])))
	ae = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[85])))
	cd = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ae, cd)
	a = m.M
	if w == 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		g = w
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aC + 1
	g = w
s:
	ch = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[86])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aG == 0 {
		goto O
	}
	cj = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, g, aF)
	a = m.M
	d = cj
P:
	q = 622
	if d != 0 {
		goto Q
	}
	bx = g
	by = 0
	bz = q
R:
	s = bx
	t = 0
	u = by
	v = bz
b:
	bA = 0
	ak = bA
	A = s
	B = t
	N = c
	C = u
	al = bA
	bB = v
S:
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	if C == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	if A == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if B == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	bK = m.G1
	Fn5680(m, bK+24171, bB, bK+3791)
	a = m.M
	if al != 0 {
		bL = ak
		am = al
		goto u
	}
	D = ak
	E = 0
l:
	if D == 0 {
		j = E
		goto g
	}
	Q = D
	R = E
T:
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		j = R
		goto g
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		j = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	j = R
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if S == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if T == 0 {
		G = j
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		G = j
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS != 0 {
		G = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = j
	goto e
v:
	av = (2 - l2) & 3
	if av == 0 {
		ad = l2
		goto U
	}
	ab = l2
	ac = b + 136 + l2<<2
	aw = av
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b7 == 0 {
		F = ab
		goto a
	}
	ax = ab + 1
	ay = aw + -1
	if ay != 0 {
		ab = ax
		ac = ac + 4
		aw = ay
		goto V
	}
	ad = ax
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = ad
	p = b + 136 + ad<<2
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b8 == 0 {
		F = o
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b9 != 0 {
		goto X
	}
	F = o + 1
	goto a
H:
	b5 = m.G1
	b6 = Fn5882(m, l3, aq, b+144, b+136, l2, H, b5+24235)
	a = m.M
	if b6 < 0 {
		goto c
	}
	goto v
q:
	if l2 != 2 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	goto f
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	b0 = m.G1
	b1 = Fn5882(m, l3, aq, b+144, b+136, l2, H, b0+24235)
	a = m.M
	if b1 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
I:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	goto r
X:
	ca = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ca == 0 {
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cb == 0 {
		goto L
	}
	az = o + 4
	if az != 2 {
		o = az
		p = p + 16
		goto W
	}
	goto f
w:
	if 1073741823 < an {
		D = O
		E = P
		goto l
	}
	bM = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM
	if bM != 0 {
		D = O
		E = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	D = O
	E = P
	goto l
u:
	cR = *(*int32)(unsafe.Add(a, uint32(am)))
	O = bL
	an = cR
	P = 0
	ao = am
	goto w
x:
	bw = 0
	bx = bw
	by = bw
	bz = 622
	goto R
N:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ac
	}
	ce = m.G22
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aD, cf)
	a = m.M
	if cg == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aE = Fn5683(m, ae)
	a = m.M
	if aE == 0 {
		goto x
	}
	g = aE
	goto s
O:
	ck = m.Env.PyObject_GetAttr(m, g, aF)
	a = m.M
	d = ck
	goto P
Q:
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
	cl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cl == 0 {
		aJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 61457
		cm = m.G11
		cn = *(*int32)(unsafe.Add(a, uint32(cm)))
		co = m.Env.PyErr_Format(m, cn, aJ+62460, b)
		a = m.M
		aK = 0
		s = aK
		t = d
		u = aK
		v = q
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cp == 0 {
		aL = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 24254
		cq = m.G11
		cr = *(*int32)(unsafe.Add(a, uint32(cq)))
		cs = m.Env.PyErr_Format(m, cr, aL+62460, b+16)
		a = m.M
		aM = 0
		s = aM
		t = d
		u = aM
		v = q
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ct == 0 {
		aN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 62080
		cu = m.G11
		cv = *(*int32)(unsafe.Add(a, uint32(cu)))
		cw = m.Env.PyErr_Format(m, cv, aN+62460, b+32)
		a = m.M
		aO = 0
		s = aO
		t = d
		u = aO
		v = q
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cx == 0 {
		aP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 57137
		cy = m.G11
		cz = *(*int32)(unsafe.Add(a, uint32(cy)))
		cA = m.Env.PyErr_Format(m, cz, aP+62460, b+48)
		a = m.M
		aQ = 0
		s = aQ
		t = d
		u = aQ
		v = q
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = m.G12
	if cB == cC {
		goto ad
	}
	aV = b + 144 | 4
	r = d
	k = 0
	aW = -2147483646
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	cF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cD
	cG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	cH = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[87])))
	if l == 0 {
		a5 = r
		a6 = k
		goto af
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + 1
ag:
	x = m.Env.PyObject_Vectorcall(m, r, aV, aW, l)
	a = m.M
	if k == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	if x != 0 {
		goto ah
	}
	a4 = 0
	a5 = a4
	a6 = a4
af:
	s = 0
	t = a5
	u = a6
	v = q
	goto b
ad:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aR + 1
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aV = b + 144
	r = af
	k = ag
	aW = 3
	goto ae
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G12
	if cI == cJ {
		goto ak
	}
	i = 0
	n = c
	J = b + 148
	K = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	h = Fn5667(m, n, J, K)
	a = m.M
	if i == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if h != 0 {
		goto al
	}
	bh = m.G1
	Fn5680(m, bh+24171, 622, bh+3791)
	a = m.M
	j = 0
	goto g
ak:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7 + 1
am:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a8 + 1
an:
	ah = 2
	ai = b + 144
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		i = z
		n = y
		J = ai
		K = ah
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		i = z
		n = y
		J = ai
		K = ah
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = z
	n = y
	J = ai
	K = ah
	goto o
al:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	e = m.Env.PyObject_VectorcallMethod(m, cL, b+144, int32(-2147483646), int32(0))
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if e != 0 {
		goto ap
	}
	bu = 623
aq:
	bv = m.G1
	Fn5680(m, bv+24171, bu, bv+3791)
	a = m.M
	bL = e
	am = h
	goto u
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bl + 1
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bm == 0 {
		bn = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn + 23859
		cM = m.G11
		cN = *(*int32)(unsafe.Add(a, uint32(cM)))
		cO = m.Env.PyErr_Format(m, cN, bn+62460, b+64)
		a = m.M
		aj = 0
		ak = e
		A = aj
		B = aj
		N = e
		C = aj
		al = h
		bB = 624
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	L = m.Env.PyObject_VectorcallMethod(m, cQ, b+144, int32(-2147483646), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if L == 0 {
		bu = 624
		goto aq
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bs <= 1073741823) {
		Q = e
		R = h
		goto T
	}
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	O = e
	an = bt
	P = h
	ao = h
	goto w
}
func Fn6152(m *base.Module, l0 int32) int32 {
	a := m.M
	var b8, d, b9, am, ca, cb, cc, an, ao, J, W, ap, aq, ar, as, at int32
	var au, X, cd, ce, cf, cg, Y, av, Z, aw, ch, ax, aa, ci, ay, cj int32
	var az, aA, aB, aC, ab, aD, aE, ac, K, ad, ae, aF, ck, aG, aH, L int32
	var cl, N, cm, aI, aJ, aK, aL, aM, af, O, cn, aN, aO, ag, co, cp int32
	var cq, aP, cr, aQ, D, aR, aS, aT, aU, cs, ct, aV, cu, cv, cw, cx int32
	var ah, cy, cz, cA, cB, ai, cC, cD, aW, cE, cF, u, aX, cG, cH, aY int32
	var cI, cJ, o, aZ, cK, a0, v, cL, cM, cN, a1, a2, a3, a4, a5, cO int32
	var e, cP, p, a6, cQ, a7, w, cR, cS, cT, a8, a9, ba, bb, cU, cV int32
	var h, cW, cX, cY, cZ, bc, bd, be, bf, bg, bh, c0, c1, q, bi, c2 int32
	var bj, x, c3, c4, c5, bk, bl, bm, bn, bo, c6, c7, r, bp, c8, bq int32
	var y, c9, da, db, br, bs, bt, bu, z, dc, dd, l, f, bv, de, df int32
	var dg, E, dh, di, dj, dk, s, dl, F, A, bw, bx, by, bz, bA, bB int32
	var dm, dn, do, bC, bD, dp, dq, n, k, bE, bF, dr, ds, dt, G, du int32
	var dv, dw, dx, t, dy, H, B, bG, bH, bI, bJ, bK, bL, dz, dA, dB int32
	var bM, bN, C, bO, bP, dC, dD, dE, bQ, bR, bS, bT, bU, bV, P, Q int32
	var g, i, j, bW, bX, R, I, S, bY, bZ, T, U, aj, b0, b1, b2 int32
	var b, c, dF, b3, dG, dH, ak, b4, V, dI, b5, b6, dJ, dK, dL, dM int32
	var dN, dO, b7, al int32
	_, _, _ = ch, dl, dy
	b8 = m.G0
	d = b8 - 256
	m.G0 = d
	b9 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[90])))
	if am == 0 {
		goto G
	}
	if am != l0 {
		goto H
	}
	al = 0
k:
	m.G0 = d + 256
	return al
G:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = an + 1
I:
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[90]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[91]))) = J
	W = 0
	if J != 0 {
		goto J
	}
	b = W
	c = 1
a:
	dF = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[90])))
	if b3 == 0 {
		goto K
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[91])))
	if b^1|base.B2i32(dH == 0) != 0 {
		V = b3
		goto L
	}
	ak = m.G1
	Fn6161(m, ak+20447, c, ak+1927)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[90])))
	if b4 == 0 {
		goto c
	}
	V = b4
L:
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[90]))) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
c:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[90])))
	if dO != 0 {
		goto M
	}
	b7 = -1
N:
	al = b7
	goto k
H:
	ca = m.G1
	cb = m.G6
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.Env.PyErr_SetString(m, cc, ca+119277)
	a = m.M
	al = -1
	goto k
J:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
O:
	aq = m.G1
	ar = m.Env.PyImport_AddModuleRef(m, aq+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[92]))) = ar
	if ar == 0 {
		b = W
		c = 1
		goto a
	}
	as = m.G1
	at = m.Env.PyImport_AddModuleRef(m, as+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[93]))) = at
	if at == 0 {
		b = W
		c = 1
		goto a
	}
	au = 0
	X = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[90])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[92])))
	cf = m.Env.PyObject_SetAttrString(m, cd, X+95542, ce)
	a = m.M
	if !(au <= cf) {
		b = au
		c = 1
		goto a
	}
	cg = m.G7
	Y = *(*int32)(unsafe.Add(a, uint32(cg)))
	if Y&-65536 == 51314688 {
		goto P
	}
	av = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(Y) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(Y)>>(uint(av)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z + 20452
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z + 54148
	aw = d + 48
	ch = m.Env.PyOS_snprintf(m, aw, int32(200), Z+72410, d+av)
	a = m.M
	ax = 1
	aa = 0
	ci = m.Env.PyErr_WarnEx(m, aa, aw, ax)
	a = m.M
	if ci < aa {
		b = aa
		c = ax
		goto a
	}
P:
	ay = 0
	cj = m.G1
	az = m.Env.PyTuple_New(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[94]))) = az
	if az == 0 {
		b = ay
		c = 1
		goto a
	}
	aA = 0
	aB = m.G1
	aC = m.Env.PyBytes_FromStringAndSize(m, aB+124857, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[95]))) = aC
	if aC == 0 {
		b = aA
		c = 1
		goto a
	}
	ab = 0
	aD = m.G1
	aE = m.Env.PyUnicode_FromStringAndSize(m, aD+124857, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[96]))) = aE
	if aE == ab {
		b = ab
		c = 1
		goto a
	}
	ac = 0
	K = ac
	ad = ac
	ae = ac
Q:
	aF = m.G1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aF+438848+K))))
	aG = ck & 63
	aH = 0
	L = m.Env.PyUnicode_DecodeUTF8(m, aF+438976+ad, aG, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = L
	if L == aH {
		N = L
		goto l
	}
	if uint32(ae) < 5 {
		N = L
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(d)+48))
	N = cl
l:
	if N != 0 {
		goto R
	}
	b = 0
	c = 1
	goto a
S:
	aK = m.G1
	aL = aK + 438976 + aI
	aM = m.Env.PyBytes_FromStringAndSize(m, aL, int32(18))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[97]))) = aM
	af = 1
	O = 0
	if aM == O {
		b = O
		c = af
		goto a
	}
	cn = m.G1
	aN = 18
	aO = m.Env.PyBytes_FromStringAndSize(m, aL+aN, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[98]))) = aO
	if aO == 0 {
		b = O
		c = af
		goto a
	}
	ag = 72
T:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co+1003476+ag)))
	cq = m.Env.PyObject_Hash(m, cp)
	a = m.M
	if cq == -1 {
		b = O
		c = af
		goto a
	}
	aP = ag + 4
	if aP != 204 {
		ag = aP
		goto T
	}
	cr = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	aQ = 1
	D = m.Env.PyTuple_Pack(m, aQ, d)
	a = m.M
	if D == 0 {
		goto U
	}
	aR = m.G1
	aS = Fn6153(m, 0, aR+855728, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[99]))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		aV = aS
		goto V
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[99])))
	aV = ct
V:
	if aV != 0 {
		goto m
	}
U:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto m
	}
	b = aQ
	c = 1
	goto a
R:
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(cm+1003476+K+72))) = N
	aI = ad + aG
	aJ = ae + 1
	if aJ != 31 {
		K = K + 4
		ad = aI
		ae = aJ
		goto Q
	}
	goto S
m:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv != 0 {
		goto d
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[100])))
	if cx == 0 {
		goto X
	}
	ah = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[90])))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[101])))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[102])))
	cB = m.Env.PyObject_SetAttr(m, cy, cz, cA)
	a = m.M
	if cB < 0 {
		goto d
	}
X:
	ai = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ai == 0 {
		goto d
	}
	cC = m.G1
	cD = m.Env.PyDict_GetItemString(m, ai, cC+20452)
	a = m.M
	if cD != 0 {
		goto Y
	}
	aW = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[90])))
	cF = m.Env.PyDict_SetItemString(m, ai, aW+20452, cE)
	a = m.M
	if cF < 0 {
		goto d
	}
Y:
	u = m.G1
	aX = m.G16
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103]))) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104]))) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105]))) = u + 1003668
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106]))) = u + 1003640
	cG = Fn6154(m)
	a = m.M
	if cG < 0 {
		goto d
	}
	cH = Fn6155(m)
	a = m.M
	if cH < 0 {
		goto d
	}
	aY = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[108])))
	o = Fn6156(m, cJ, d+48)
	a = m.M
	if o == 0 {
		goto d
	}
	aZ = 1
	cK = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[107])))
	v = Fn6157(m, o, a0)
	a = m.M
	if v == 0 {
		P = o
		Q = aZ
		goto e
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[91])))
	cN = m.Env.PyDict_SetItem(m, cM, a0, v)
	a = m.M
	if cN < 0 {
		g = o
		i = aZ
		j = v
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	a5 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cO
	e = 1
	cP = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[110])))
	p = Fn6156(m, cP, d+48)
	a = m.M
	if p != 0 {
		goto Z
	}
	b = e
	c = 2
	goto a
d:
	b2 = 1
	b = b2
	c = b2
	goto a
p:
	aj = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		b = aj
		c = T
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		b = aj
		c = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	b = aj
	c = T
	goto a
g:
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		goto q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ
	if bZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if S != 0 {
		T = R
		U = S
		goto p
	}
	b = 1
	c = R
	goto a
b:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto r
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if j != 0 {
		R = i
		I = j
		S = 0
		goto g
	}
	b = 1
	c = i
	goto a
e:
	g = P
	i = Q
	j = 0
	goto b
Z:
	a6 = 2
	cQ = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[109])))
	w = Fn6157(m, p, a7)
	a = m.M
	if w == 0 {
		P = p
		Q = a6
		goto e
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[91])))
	cT = m.Env.PyDict_SetItem(m, cS, a7, w)
	a = m.M
	if cT < 0 {
		g = p
		i = a6
		j = w
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto t
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[109])))
	h = Fn6158(m, cV)
	a = m.M
	if h == 0 {
		b = e
		c = 4
		goto a
	}
	cW = m.G18
	if h == cW {
		goto u
	}
	cX = m.G17
	if h == cX {
		goto u
	}
	cY = m.G5
	if h != cY {
		goto aa
	}
u:
	cZ = m.G18
	be = base.B2i32(h == cZ)
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if be == 0 {
		goto f
	}
	bh = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[112])))
	q = Fn6156(m, c1, d+48)
	a = m.M
	if q != 0 {
		goto ac
	}
	b = e
	c = 5
	goto a
aa:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bc <= bd {
		be = bd
		goto ab
	}
	g = h
	i = 4
	j = bc
	goto b
f:
	z = 9
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[107])))
	l = Fn6158(m, dd)
	a = m.M
	if l == 0 {
		b = e
		c = z
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto h
	}
	bv = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[113])))
	df = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[114])))
	dg = m.Env.PyDict_SetItem(m, f, de, df)
	a = m.M
	if dg < 0 {
		goto h
	}
	E = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
	di = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[116])))
	dj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	s = Fn6159(m, E+855696, dh, di, dj, dk)
	a = m.M
	if s == 0 {
		goto h
	}
	dl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = f
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	if F == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = s
	A = Fn6160(m, l, d+52)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto w
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if A == 0 {
		b = e
		c = z
		goto a
	}
	bA = 0
	bB = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[91])))
	dn = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[115])))
	do = m.Env.PyDict_SetItem(m, dm, dn, A)
	a = m.M
	if bA <= do {
		goto ad
	}
	g = A
	i = 9
	j = bA
	goto b
ac:
	bi = 5
	c2 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[111])))
	x = Fn6157(m, q, bj)
	a = m.M
	if x == 0 {
		P = q
		Q = bi
		goto e
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[91])))
	c5 = m.Env.PyDict_SetItem(m, c4, bj, x)
	a = m.M
	if c5 < 0 {
		g = q
		i = bi
		j = x
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto z
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bo = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[119])))
	r = Fn6156(m, c7, d+48)
	a = m.M
	if r == 0 {
		b = e
		c = 6
		goto a
	}
	bp = 6
	c8 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[118])))
	y = Fn6157(m, r, bq)
	a = m.M
	if y == 0 {
		P = r
		Q = bp
		goto e
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[91])))
	db = m.Env.PyDict_SetItem(m, da, bq, y)
	a = m.M
	if db < 0 {
		g = r
		i = bp
		j = y
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto A
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
h:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto B
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if f == 0 {
		b = e
		c = z
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		b = e
		c = z
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		b = e
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = e
	c = z
	goto a
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[107])))
	n = Fn6158(m, dq)
	a = m.M
	if n == 0 {
		b = e
		c = 16
		goto a
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		T = 16
		U = n
		goto p
	}
	bE = 16
	bF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[113])))
	ds = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[120])))
	dt = m.Env.PyDict_SetItem(m, k, dr, ds)
	a = m.M
	if dt < 0 {
		R = bE
		I = k
		S = n
		goto g
	}
	G = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[121])))
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[122])))
	t = Fn6159(m, G+855712, du, dv, dw, dx)
	a = m.M
	if t == 0 {
		R = bE
		I = k
		S = n
		goto g
	}
	dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = k
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	if H == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = t
	B = Fn6160(m, n, d+52)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto D
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if B == 0 {
		b = e
		c = 16
		goto a
	}
	bK = 0
	bL = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[91])))
	dA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[121])))
	dB = m.Env.PyDict_SetItem(m, dz, dA, B)
	a = m.M
	if !(bK <= dB) {
		g = B
		i = 16
		j = bK
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto d
	}
	bO = 0
	bP = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[91])))
	dD = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[123])))
	dE = m.Env.PyDict_SetItem(m, dC, dD, C)
	a = m.M
	if !(bO <= dE) {
		g = C
		i = 1
		j = bO
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
K:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ != 0 {
		goto c
	}
	dK = m.G1
	dL = m.G3
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	m.Env.PyErr_SetString(m, dM, dK+20447)
	a = m.M
	goto c
M:
	b7 = 0
	goto N
}
func Fn6326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, c1, c, b, c2, c3, aM, c4, c5, c6, aN, c7, Z, c8, C, aO int32
	var aP, c9, da, db, aQ, aR, aa, aS, ab, dc, dd, aT, aU, aV, aW, ac int32
	var de, df, l, dg, dh, ad, ae, aX, aY, aZ, a0, a1, u, D, a2, af int32
	var a3, a4, a5, a6, a7, E, a8, di, dj, a9, ba, O, dk, bb, ag, d int32
	var p, q, dl, dm, bc, dn, ah, bd, ai, be, bf, aj, ak, bg, bh, do int32
	var dp, dq, bi, bj, bk, bl, dr, v, bm, P, bn, bo, bp, ds, al, dt int32
	var F, bq, br, du, dv, dw, bs, n, dx, dy, am, an, bt, bu, bv, bw int32
	var bx, by, G, w, dz, bz, j, bA, bB, bC, bD, x, bE, dA, dB, dC int32
	var dD, bF, bG, bH, bI, bJ, bK, ao, bL, bM, Q, bN, bO, dE, dF, dG int32
	var bP, ap, dH, bQ, dI, dJ, y, bR, bS, bT, bU, aq, bV, bW, bX, H int32
	var bY, bZ, dK, ar, dL, I, b0, b1, dM, dN, dO, b2, o, dP, dQ, as int32
	var at, b3, b4, b5, b6, J, z, b7, b8, dR, b9, ca, cb, cc, cd, ce int32
	var au, cf, cg, av, ch, r, dS, ci, aw, dT, cj, dU, dV, ck, cl, cm int32
	var ax, cn, dW, co, R, cp, cq, ay, cr, dX, cs, ct, cu, e, f, g int32
	var S, T, U, cv, cw, s, t, cx, cy, k, dY, cz, cA, dZ, h, d0 int32
	var i, d1, d2, d3, d4, cB, d5, cC, az, cD, aA, aB, cE, cF, aC, cG int32
	var d6, K, cH, aD, aE, cI, d7, cJ, aF, A, d8, d9, ea, V, aG, cK int32
	var aH, cL, eb, cM, aI, cN, ec, cO, L, aJ, ed, aK, W, cP, cQ, X int32
	var cR, cS, cT, ee, ef, B, N, cU, cV, eg, eh, cW, cX, cY, cZ, ei int32
	var Y, c0 int32
	aL = 0
	c1 = m.G0
	c = c1 - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aL
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	default:
		Y = aL
	}
j:
	m.G0 = c + 32
	return Y
k:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = ei
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6240(m, l0)
	a = m.M
	goto k
b:
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dY == 0 {
		goto g
	}
	cz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+88))
	if cA != 0 {
		goto ae
	}
	h = 0
af:
	d0 = m.G25
	i = *(*int32)(unsafe.Add(a, uint32(d0)))
	if h == i {
		goto ag
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if -1 < d2 {
		goto l
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if d3&64 == 0 {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(d4)+84))
	if -1 < cB {
		goto y
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if d5&64 == 0 {
		goto y
	}
	cC = 1
	if h == i {
		K = cC
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if az == 0 {
		goto ah
	}
	cD = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 1 <= cD {
		goto ai
	}
	cH = 0
aj:
	aK = cH
z:
	if aK == 0 {
		goto c
	}
ag:
	Fn6328(m, cz, c+12, c+28, c+24)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 48525
	ee = m.G6
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	B = m.Env.PyObject_CallFunction(m, ef, cT+27538, c)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B != 0 {
		goto ak
	}
	if N == 0 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cU {
		goto c
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cV
	if cV == 0 {
		cY = N
		goto A
	}
c:
	cZ = m.G1
	Fn6224(m, cZ+74765, k, cZ+3705)
	a = m.M
	goto g
h:
	if t == 0 {
		k = s
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		k = s
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy != 0 {
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = s
	goto b
B:
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		s = S
		t = U
		goto h
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		s = S
		t = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	s = S
	t = U
	goto h
a:
	if f == 0 {
		s = e
		t = g
		goto h
	}
	S = e
	T = f
	U = g
	goto B
C:
	e = 136
	f = d
	g = 0
	goto a
o:
	e = 145
	f = H
	g = 0
	goto a
D:
	e = 137
	f = ct
	g = cu
	goto a
al:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cr {
		cs = ay
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cr + 1
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cs = dX
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn6251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	Y = cs
	goto j
E:
	bZ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[124])))
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[125])))
	dL = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ar, dL)
	a = m.M
	if I == 0 {
		goto an
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b0 {
		o = I
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b0 + 1
	o = I
F:
	dP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dQ = m.G12
	if dP == dQ {
		goto ao
	}
	J = o
	z = 0
	b7 = c + 16
	b8 = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dR
	b9 = 0
	ca = Fn6217(m, J, b7, b8, b9)
	a = m.M
	if z == b9 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if ca == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ca
	cf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cf {
		goto H
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cg
	if cg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	av = 0
	ch = 146
	r = m.Env.PyList_New(m, av)
	a = m.M
	if r == av {
		e = ch
		f = H
		g = av
		goto a
	}
	dS = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[126])))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if cj == 0 {
		goto aq
	}
	dU = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, aw, ci, r)
	a = m.M
	ck = dU
ar:
	if 0 <= ck {
		goto as
	}
	e = ch
	f = H
	g = r
	goto a
q:
	c0 = 16
	q = ag
at:
	if p != 0 {
		goto au
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G14
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dl != dm {
		goto av
	}
	if bc <= q {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(dn+q<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bd < 1073741824 {
		bf = bd
		aj = ah
		goto I
	}
	ak = ah
J:
	v = q + 1
	bm = ak
aw:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm
	if P == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	bp = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[124])))
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[127])))
	dt = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ds, al, dt)
	a = m.M
	if F == 0 {
		goto ax
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		n = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bq + 1
	n = F
K:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = m.G12
	if dx == dy {
		goto ay
	}
	bx = -2147483647
	by = c + c0
	G = n
	w = 0
az:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	dz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dz
	bz = 0
	j = Fn6217(m, G, by, bx, bz)
	a = m.M
	if w == bz {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	x = 0
	bE = 136
	if j == x {
		e = bE
		f = d
		g = x
		goto a
	}
	dA = m.G18
	if j == dA {
		goto M
	}
	dB = m.G17
	if j == dB {
		goto M
	}
	dC = m.G5
	if j != dC {
		goto aA
	}
M:
	dD = m.G18
	bG = base.B2i32(j == dD)
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bG == 0 {
		goto aC
	}
	bK = Fn6327(m, l0, bJ, c+20)
	a = m.M
	if bK == 1 {
		goto aD
	}
	if bK != 0 {
		ct = d
		cu = x
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	q = v
	goto at
t:
	dg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dh = m.G12
	if dg == dh {
		goto aE
	}
	a1 = c + 16
	u = 0
	D = l
	a2 = -2147483648
aF:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	a3 = Fn6217(m, D, a1, a2, af)
	a = m.M
	if u == af {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto P
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if a3 != 0 {
		goto aG
	}
	k = 133
	goto b
v:
	de = *(*int32)(unsafe.Add(a, uint32(b)+28))
	df = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = df
	d = ac
	p = de
	goto q
aH:
	e = 139
	f = aS
	g = ab
	goto a
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	if l2 != 0 {
		ac = aV
		goto v
	}
	e = 149
	f = aV
	g = aW
	goto a
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	if l2 != 0 {
		ac = aT
		goto v
	}
	e = 147
	f = aT
	g = aU
	goto a
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	if l2 == ab {
		goto aH
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bX = dd
	H = aS
	bY = dc
	goto E
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	if l2 == aa {
		ct = aR
		cu = aa
		goto D
	}
	ac = aR
	goto v
Z:
	c3 = m.G5
	if l2 == c3 {
		goto aI
	}
	aM = 114
	if l2 == 0 {
		k = aM
		goto b
	}
	c4 = m.G1
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.Env.PyErr_SetString(m, c6, c4+36494)
	a = m.M
	k = aM
	goto b
aI:
	aN = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[124])))
	Z = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[128])))
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c7, Z, c8)
	a = m.M
	if C == 0 {
		goto aJ
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		l = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
	l = C
	goto t
aJ:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto Q
	}
	c9 = m.G22
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, aP, da)
	a = m.M
	if db != 0 {
		goto aK
	}
	k = 133
	goto b
Q:
	aQ = Fn6227(m, Z)
	a = m.M
	if aQ != 0 {
		l = aQ
		goto t
	}
	k = 133
	goto b
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aE:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
aL:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY + 1
aM:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto R
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	a1 = c + 12
	u = ae
	D = ad
	a2 = 1
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	di = m.G14
	if a8 == di {
		goto aN
	}
	dj = m.G13
	if a8 != dj {
		goto aO
	}
aN:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		ba = 0
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
	ba = 0
aP:
	ag = 0
	d = E
	p = ba
	goto q
aO:
	O = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if O == 0 {
		k = 135
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	if bb != 0 {
		ag = -1
		d = O
		p = bb
		goto q
	}
	S = 135
	T = O
	U = 0
	goto B
aC:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dF = m.Env.PyObject_IsInstance(m, bJ, dE)
	a = m.M
	switch dF + 1 {
	case 0:
		e = 138
		f = d
		g = x
		goto a
	case 1:
		goto al
	default:
	}
	dG = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[126])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bQ == 0 {
		goto aQ
	}
	dI = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, ap, bP)
	a = m.M
	y = dI
aR:
	bR = 139
	if y == 0 {
		e = bR
		f = d
		g = x
		goto a
	}
	bS = Fn6327(m, l0, y, c+20)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if bS == 1 {
		goto aS
	}
	if bS != 0 {
		e = bR
		f = d
		g = x
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	bX = v
	H = d
	bY = p
	goto E
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
i:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto U
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		goto g
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = bl + 1
	goto g
au:
	bg = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bg != 0 {
		v = q
		bm = bg
		goto aw
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto i
	}
	do = m.G25
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = Fn6219(m, bh, dp)
	a = m.M
	if dq != 0 {
		goto aT
	}
	e = 135
	f = d
	g = 0
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(aj))) = bf + 1
	ak = aj
	goto J
av:
	if bc <= q {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+c0+q<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		ak = ai
		goto J
	}
	bf = be
	aj = ai
	goto I
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
ax:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aU
	}
	du = m.G22
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, br, dv)
	a = m.M
	if dw == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bs = Fn6227(m, al)
	a = m.M
	if bs == 0 {
		goto C
	}
	n = bs
	goto K
ay:
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bt {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bt + 1
aV:
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
aW:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	bx = 2
	by = c + 12
	G = am
	w = an
	goto az
aA:
	bF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto aB
	}
	e = bE
	f = d
	g = j
	goto a
aQ:
	dJ = m.Env.PyObject_GetAttr(m, ap, bP)
	a = m.M
	y = dJ
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn6251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto k
an:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aX
	}
	dM = m.G22
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, b1, dN)
	a = m.M
	if dO == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b2 = Fn6227(m, ar)
	a = m.M
	if b2 == 0 {
		goto o
	}
	o = b2
	goto F
ao:
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b3 + 1
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b4 + 1
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	J = as
	z = at
	b7 = c + 12
	b8 = 2
	goto ap
aq:
	dV = m.Env.PyObject_SetAttr(m, aw, ci, r)
	a = m.M
	ck = dV
	goto ar
as:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto X
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cn {
		co = ax
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cn + 1
	dW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	co = dW
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bX
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto x
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	Y = co
	goto j
ae:
	dZ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	h = dZ
	goto af
l:
	ed = m.Env.PyErr_GivenExceptionMatches(m, h, i)
	a = m.M
	aK = ed
	goto z
y:
	if cB&67108864 == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= aD {
		goto a1
	}
	aJ = 0
Y:
	aK = aJ
	goto z
d:
	cH = K
	goto aj
ah:
	aC = h
a2:
	if aC == 0 {
		goto a3
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if cG != i {
		aC = cG
		goto a2
	}
	K = cC
	goto d
ai:
	aA = az + 16
	aB = cD + -1
a4:
	cE = *(*int32)(unsafe.Add(a, uint32(aA)))
	cF = base.B2i32(cE == i)
	if cE == i {
		K = cF
		goto d
	}
	if aB != 0 {
		aA = aA + 4
		aB = aB + -1
		goto a4
	}
	K = cF
	goto d
a3:
	d6 = m.G24
	K = base.B2i32(i == d6)
	goto d
a1:
	aE = i + 16
	cI = aD
a5:
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if h == d7 {
		goto a6
	}
	cJ = cI + -1
	if cJ != 0 {
		aE = aE + 4
		cI = cJ
		goto a5
	}
	aF = 0
a7:
	A = *(*int32)(unsafe.Add(a, uint32(i+16+aF<<2)))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+84))
	if -1 < d9 {
		goto e
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if ea&64 == 0 {
		goto e
	}
	V = 1
	if h == A {
		L = V
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if aG == 0 {
		goto a8
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if cK < 1 {
		goto e
	}
	aH = aG + 16
	cL = cK
a9:
	eb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eb == A {
		L = V
		goto f
	}
	cM = cL + -1
	if cM == 0 {
		goto e
	}
	aH = aH + 4
	cL = cM
	goto a9
a6:
	aJ = 1
	goto Y
f:
	aJ = L
	goto Y
ba:
	L = 0
	goto f
e:
	cO = aF + 1
	if cO != aD {
		aF = cO
		goto a7
	}
	goto ba
a8:
	aI = h
bb:
	if aI == 0 {
		goto bc
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	if cN != A {
		aI = cN
		goto bb
	}
	L = V
	goto f
bc:
	ec = m.G24
	if A == ec {
		L = V
		goto f
	}
	goto e
A:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	goto c
ak:
	m.Env.PyException_SetCause(m, B, N)
	a = m.M
	eg = m.G6
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetObject(m, eh, B)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		goto c
	}
	cY = B
	goto A
}
func Fn7283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cs, b, ct, ai, aj, aI, cu, cv, B, N, cw, cx, cy, O, aJ int32
	var C, aK, l, aL, P, cz, cA, cB, aM, aN, aO, cC, cD, aP, aQ, Q int32
	var aR, cE, aS, aT, aU, e, ak, al, aV, y, c, f, cF, cG, aW, cH int32
	var am, aX, an, aY, ao, aZ, ap, a0, a1, cI, cJ, cK, a2, a3, cL, cM int32
	var cN, z, a4, cO, cP, a5, cQ, a6, a7, R, a8, a9, cR, aq, ba, cS int32
	var cT, d, ar, bb, bc, S, cU, cV, bd, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, T, be, c7, as, c8, H, bf, bg, c9, da, db, bh int32
	var w, dc, bi, dd, bj, de, df, D, I, bk, bl, at, g, bm, bn, au int32
	var dg, bo, bp, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, U, ds int32
	var av, V, bq, k, dt, du, aw, h, ax, dv, br, bs, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, W, dH, X, ay, bt, o, dI, dJ, bu int32
	var dK, dL, bv, bw, bx, by, bz, J, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, n, dM, dN, az, bJ, i, bK, bL, bM, aA, dO, bN, bO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, Y, d0, aB, Z, bP, p, d1 int32
	var d2, bQ, aC, d3, d4, bR, bS, bT, bU, K, bV, bW, bX, bY, bZ, b0 int32
	var b1, j, b2, aa, b3, d5, d6, b4, aD, aE, aF, aG, b5, ab, ac, ad int32
	var ae, af, ag, q, r, s, x, E, F, G, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, t, u, v, cj, ck, cl, cm, cn, co int32
	var A, ah, cp, cq, cr, L int32
	var d7 int64
	_, _ = cy, cB
	aH = 0
	cs = m.G0
	b = cs - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	ct = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d7
	if l3 == aH {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 56958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 124857
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, P+124398, b)
	a = m.M
b:
	cr = m.G1
	Fn7238(m, cr+56928, 19, cr+2193)
	a = m.M
	L = 0
f:
	m.G0 = b + 80
	return L
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah == 0 {
		L = A
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cp {
		L = A
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cq
	if cq != 0 {
		L = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	L = A
	goto f
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cC = m.G14
	if aO == cC {
		goto Z
	}
	cD = m.G13
	if aO != cD {
		goto aa
	}
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		aQ = 0
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aP + 1
	aQ = 0
ab:
	aU = 0
	e = C
	ak = aQ
ac:
	al = b + 76
	aV = 0
	y = aU
	c = aV
	f = aV
u:
	if ak != 0 {
		goto ad
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cG = m.G14
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cF != cG {
		goto ae
	}
	if aW <= y {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(cH+y<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	if aX < 1073741824 {
		ao = am
		aZ = aX
		goto v
	}
	ap = am
w:
	d = ap
	ar = y + 1
af:
	if f == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if cU&16 == 0 {
		goto ag
	}
	cV = m.G27
	if S != cV {
		goto ah
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		n = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd + 1
	n = d
x:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	bJ = 25
	i = Fn7235(m, dN, al, -2147483647)
	a = m.M
	if i != 0 {
		goto ai
	}
	bK = n
	bL = az
	bM = bJ
aj:
	q = bK
	r = 0
	s = bL
	x = e
	E = c
	F = d
	G = bM
c:
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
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
	if r == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if s == 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		goto l
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	ce = m.G1
	Fn7238(m, ce+56928, G, ce+2193)
	a = m.M
	t = 0
	u = E
	v = F
d:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if v == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if u == 0 {
		A = t
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		A = t
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		A = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	A = t
	goto e
ak:
	if B == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
n:
	aK = 0
	l = m.Env.PyList_New(m, aK)
	a = m.M
	if l != 0 {
		goto Y
	}
	aL = m.G1
	Fn7238(m, aL+56928, 20, aL+2193)
	a = m.M
	A = aK
	goto e
s:
	if l2 != 1 {
		goto X
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	C = O
	goto n
t:
	cu = m.G1
	cv = Fn7284(m, l3, l1+l2<<2, b+56, b+52, l2, ai, cu+56958)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cv < 0 {
		goto ak
	}
	if l2 != 0 {
		C = B
		goto n
	}
	if B != 0 {
		C = B
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 56958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 124857
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, N+124398, b+32)
	a = m.M
	goto b
W:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	goto t
A:
	ci = m.G1
	Fn7238(m, ci+56928, cf, ci+2193)
	a = m.M
	t = 0
	u = cg
	v = ch
	goto d
h:
	q = ab
	r = ac
	s = 0
	x = ad
	E = ae
	F = af
	G = ag
	goto c
o:
	b5 = 0
	ab = b5
	ac = b5
	ad = aD
	ae = aE
	af = aF
	ag = aG
	goto h
aa:
	Q = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if Q == 0 {
		aR = 0
		cf = 21
		cg = aR
		ch = aR
		goto A
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cE)+112))
	if aS != 0 {
		aU = -1
		e = Q
		ak = aS
		goto ac
	}
	aT = 0
	aD = Q
	aE = aT
	aF = aT
	aG = 21
	goto o
B:
	b4 = 0
	ab = b4
	ac = b4
	ad = e
	ae = j
	af = d
	ag = 28
	goto h
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	cL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cL == 0 {
		goto an
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[131])))
	z = m.Env.PyUnicode_Join(m, cN, l)
	a = m.M
	if z != 0 {
		goto ao
	}
	cf = 31
	cg = c
	ch = f
	goto A
ad:
	a0 = m.T0[ak].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if a0 != 0 {
		d = a0
		ar = y
		goto af
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto g
	}
	cI = m.G25
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = Fn7285(m, a1, cJ)
	a = m.M
	if cK != 0 {
		goto ap
	}
	aD = e
	aE = c
	aF = f
	aG = 21
	goto o
v:
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ + 1
	ap = ao
	goto w
ae:
	if aW <= y {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+16+y<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aY {
		ap = an
		goto w
	}
	ao = an
	aZ = aY
	goto v
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
an:
	cR = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[132])))
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ba {
		t = aq
		u = c
		v = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ba + 1
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[132])))
	t = cT
	u = c
	v = f
	goto d
ao:
	a4 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	a5 = 31
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a6 = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	R = Fn7286(m, b+56, 3, cQ+a6, a7<<25>>(uint(a5)%32)+int32(uint32(a7)>>(uint(a6)%32))&7)
	a = m.M
	if R == 0 {
		aD = z
		aE = c
		aF = f
		aG = a5
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		t = R
		u = c
		v = f
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		t = R
		u = c
		v = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = R
	u = c
	v = f
	goto d
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if b2 <= aa {
		goto D
	}
	if aa <= b2>>1 {
		goto D
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b3 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aa + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(d5+aa<<2))) = j
	y = ar
	c = j
	f = d
	goto u
E:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = b1
	goto a
ai:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dO = m.G27
	if aA != dO {
		goto ar
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if bN <= 1073741823 {
		goto as
	}
	p = i
p:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aC = 25
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bS = 31
	bT = 2
	bU = 7
	K = Fn7286(m, b+56, 3, d3+d4+5, bR<<(uint(aC)%32)>>(uint(bS)%32)+int32(uint32(bR)>>(uint(bT)%32))&bU|(bQ<<(uint(aC)%32)>>(uint(bS)%32)+int32(uint32(bQ)>>(uint(bT)%32))&bU))
	a = m.M
	if K != 0 {
		goto at
	}
	q = n
	r = 0
	s = p
	x = e
	E = c
	F = d
	G = aC
	goto c
F:
	bI = 0
	ab = bI
	ac = bI
	ad = e
	ae = c
	af = d
	ag = bH
	goto h
ag:
	be = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[136])))
	as = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[137])))
	c8 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c7, as, c8)
	a = m.M
	if H == 0 {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		w = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bf + 1
	w = H
G:
	dc = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[138])))
	dd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bj == 0 {
		goto av
	}
	de = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, w, bi)
	a = m.M
	D = de
aw:
	I = 27
	if D == 0 {
		bG = w
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	g = Fn7235(m, D, al, -2147483647)
	a = m.M
	if g == at {
		bK = at
		bL = D
		bM = I
		goto aj
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dg = m.G27
	if au != dg {
		goto ax
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if bo <= 1073741823 {
		goto ay
	}
	k = g
q:
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	h = Fn7235(m, du, al, -2147483647)
	a = m.M
	if h != 0 {
		goto az
	}
	q = 0
	r = aw
	s = k
	x = e
	E = c
	F = d
	G = I
	goto c
ah:
	cW = m.G26
	if S != cW {
		goto aA
	}
	cX = m.G26
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = cZ
K:
	if T != 0 {
		n = T
		goto x
	}
	bH = 25
	goto F
aA:
	c0 = m.G10
	if S == c0 {
		c1 = m.G10
		c2 = *(*int32)(unsafe.Add(a, uint32(c1)+44))
		c3 = m.T0[c2].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		T = c3
		goto K
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[139])))
	c6 = m.Env.PyObject_Format(m, d, c5)
	a = m.M
	T = c6
	goto K
L:
	bH = 27
	goto F
au:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aB
	}
	c9 = m.G22
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bg, da)
	a = m.M
	if db == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bh = Fn7240(m, as)
	a = m.M
	if bh == 0 {
		goto L
	}
	w = bh
	goto G
av:
	df = m.Env.PyObject_GetAttr(m, w, bi)
	a = m.M
	D = df
	goto aw
H:
	ab = 0
	ac = bG
	ad = e
	ae = c
	af = d
	ag = I
	goto h
M:
	if 1073741823 < av {
		k = V
		goto q
	}
	bq = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		k = V
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = V
	goto q
ax:
	dh = m.G26
	if au != dh {
		goto aC
	}
	di = m.G26
	dj = *(*int32)(unsafe.Add(a, uint32(di)+44))
	dk = m.T0[dj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	U = dk
N:
	if U == 0 {
		bG = g
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	av = ds
	V = U
	goto M
ay:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	av = bp
	V = g
	goto M
aC:
	dl = m.G10
	if au == dl {
		dm = m.G10
		dn = *(*int32)(unsafe.Add(a, uint32(dm)+44))
		do = m.T0[dn].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		U = do
		goto N
	}
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[139])))
	dr = m.Env.PyObject_Format(m, g, dq)
	a = m.M
	U = dr
	goto N
az:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dv = m.G27
	if ax != dv {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if br <= 1073741823 {
		goto aE
	}
	o = h
r:
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	bu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	dK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bw = 25
	bx = 31
	by = 2
	bz = 7
	J = Fn7286(m, b+56, 3, dK+dL+1, bv<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(bv)>>(uint(by)%32))&bz|(bu<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(bu)>>(uint(by)%32))&bz))
	a = m.M
	if J != 0 {
		goto aF
	}
	q = o
	r = aw
	s = k
	x = e
	E = c
	F = d
	G = I
	goto c
O:
	if 1073741823 < ay {
		o = X
		goto r
	}
	bt = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		o = X
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = X
	goto r
aD:
	dw = m.G26
	if ax != dw {
		goto aG
	}
	dx = m.G26
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	dz = m.T0[dy].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	W = dz
P:
	if W != 0 {
		goto aH
	}
	q = 0
	r = h
	s = k
	x = e
	E = c
	F = d
	G = I
	goto c
aE:
	bs = br + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	X = h
	ay = bs
	goto O
aG:
	dA = m.G10
	if ax == dA {
		dB = m.G10
		dC = *(*int32)(unsafe.Add(a, uint32(dB)+44))
		dD = m.T0[dC].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		W = dD
		goto P
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[139])))
	dG = m.Env.PyObject_Format(m, h, dF)
	a = m.M
	W = dG
	goto P
aH:
	dH = *(*int32)(unsafe.Add(a, uint32(h)))
	X = W
	ay = dH
	goto O
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto Q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if c == 0 {
		j = J
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		j = J
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		j = J
		goto a
	}
	b1 = J
	goto E
S:
	if 1073741823 < aB {
		p = Z
		goto p
	}
	bP = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		p = Z
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = Z
	goto p
ar:
	dP = m.G26
	if aA != dP {
		goto aI
	}
	dQ = m.G26
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
	dS = m.T0[dR].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	Y = dS
T:
	if Y != 0 {
		goto aJ
	}
	q = n
	r = i
	s = az
	x = e
	E = c
	F = d
	G = bJ
	goto c
as:
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	aB = bO
	Z = i
	goto S
aI:
	dT = m.G10
	if aA == dT {
		dU = m.G10
		dV = *(*int32)(unsafe.Add(a, uint32(dU)+44))
		dW = m.T0[dV].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		Y = dW
		goto T
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[139])))
	dZ = m.Env.PyObject_Format(m, i, dY)
	a = m.M
	Y = dZ
	goto T
aJ:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = d0
	Z = Y
	goto S
at:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	if c == 0 {
		j = K
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		j = K
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		j = K
		goto a
	}
	b1 = K
	goto E
D:
	d6 = m.Env.PyList_Append(m, l, j)
	a = m.M
	if d6 != -1 {
		y = ar
		c = j
		f = d
		goto u
	}
	goto B
	goto B
}
func Fn7300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, b, aw, co, ax, X, Y, ay, Z, az, cp, cq, aA, L, aB, aa int32
	var cr, N, cs, ct, cu, O, aC, aD, P, aE, ab, ac, aF, Q, aG, c int32
	var R, aH, aI, cv, ad, cw, v, aJ, n, cx, aK, aL, aM, cy, cz, cA int32
	var S, aN, aO, aP, aQ, cB, cC, cD, aR, g, cE, cF, ae, af, aS, aT int32
	var aU, aV, aW, o, w, aX, aY, x, aZ, a0, a1, a2, a3, cG, ag, cH int32
	var y, a4, a5, cI, cJ, cK, a6, a7, h, cL, cM, ah, ai, a8, a9, ba int32
	var bb, bc, z, p, bd, f, be, bf, bg, bh, T, cN, cO, cP, cQ, bi int32
	var bj, bk, bl, cR, bm, cS, aj, cT, A, bn, bo, cU, cV, cW, bp, cX int32
	var ak, cY, B, bq, br, bs, cZ, c0, c1, al, c2, am, C, bt, bu, c3 int32
	var an, c4, D, bv, bw, c5, c6, c7, bx, by, bz, i, c8, c9, ao, ap int32
	var bA, bB, bC, bD, q, E, bE, bF, bG, bH, bI, bJ, bK, da, bL, bM int32
	var aq, U, bN, r, bO, db, ar, dc, F, bP, bQ, dd, de, df, bR, j int32
	var dg, dh, as, at, bS, bT, bU, bV, s, bW, G, bX, bY, bZ, b0, b1 int32
	var b2, k, di, dj, au, av, b3, b4, b5, b6, H, b7, t, b8, b9, ca int32
	var cb, cc, cd, d, e, ce, I, J, cf, cg, l, u, ch, ci, V, cj int32
	var ck, W, cl, cm, K int32
	var dk int64
	_, _, _ = cu, cx, cA
	cn = m.G0
	b = cn - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = co
	dk = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto g
	}
	if X == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57346
	cx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	aK = n + 6718
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if l2 < 1 {
		goto aa
	}
	aL = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if l2 < 1 {
		goto ac
	}
	aM = n + 27538
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, n+124398, b)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	aP = m.G1
	Fn7238(m, aP+57316, 72, aP+2193)
	a = m.M
	K = 0
c:
	m.G0 = b + 80
	return K
d:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		K = l
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		K = l
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cm
	if cm != 0 {
		K = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	K = l
	goto c
j:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		l = I
		u = J
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		l = I
		u = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = I
	u = J
	goto d
a:
	ce = m.G1
	Fn7238(m, ce+57316, d, ce+2193)
	a = m.M
	I = 0
	J = e
	goto j
k:
	cL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cM = m.G12
	if cL == cM {
		goto ae
	}
	bc = b + 68
	z = h
	p = 0
	bd = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	f = Fn7235(m, z, bc, bd)
	a = m.M
	if p == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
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
	T = 76
	if f == 0 {
		d = T
		e = c
		goto a
	}
	cN = m.G18
	if f == cN {
		goto B
	}
	cO = m.G17
	if f == cO {
		goto B
	}
	cP = m.G5
	if f != cP {
		goto ag
	}
B:
	cQ = m.G18
	bj = base.B2i32(f == cQ)
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cR = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[136])))
	if bj == 0 {
		goto ai
	}
	cS = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[144])))
	cT = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bm, aj, cT)
	a = m.M
	if A == 0 {
		goto aj
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		k = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bn + 1
	k = A
D:
	di = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dj = m.G12
	if di == dj {
		goto ak
	}
	H = k
	b7 = b + 68
	t = 0
	b8 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	b9 = Fn7235(m, H, b7, b8)
	a = m.M
	if t == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if b9 != 0 {
		I = b9
		J = c
		goto j
	}
	d = 77
	e = c
	goto a
n:
	a7 = m.G1
	Fn7238(m, a7+57316, 74, a7+2193)
	a = m.M
	l = 0
	u = c
	goto d
o:
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = m.G12
	if cE == cF {
		goto am
	}
	aW = b + 68
	o = 0
	w = g
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	x = Fn7235(m, w, aW, aX)
	a = m.M
	if o == aY {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if x == 0 {
		goto n
	}
	a3 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[136])))
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[145])))
	cH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ag, cH)
	a = m.M
	if y == 0 {
		goto ao
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		h = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a4 + 1
	h = y
	goto k
ap:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aq
	}
	cB = m.G22
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aQ, cC)
	a = m.M
	if cD == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aR = Fn7240(m, ad)
	a = m.M
	if aR == 0 {
		goto n
	}
	g = aR
	goto o
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
ar:
	aI = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[136])))
	ad = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[143])))
	cw = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ad, cw)
	a = m.M
	if v == 0 {
		goto ap
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		g = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ + 1
	g = v
	goto o
w:
	switch l2 + -1 {
	case 0:
		ab = 0
		goto G
	case 1:
		goto as
	default:
		goto X
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
x:
	cp = m.G1
	cq = Fn7284(m, l3, l1+l2<<2, b+64, b+56, l2, X, cp+57346)
	a = m.M
	if cq < 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA != 0 {
		aa = aA
		goto at
	}
	L = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aa = L
at:
	if l2 != 0 {
		c = aa
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cr != 0 {
		c = aa
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 57346
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 124857
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, N+124398, b+32)
	a = m.M
	goto g
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	goto x
W:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto y
G:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aF {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aF + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ab != 0 {
		c = ab
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	c = Q
	goto e
as:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aE + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	ab = P
	goto G
Y:
	aK = n + 7192
	goto Z
aa:
	aL = 1
	goto ab
ac:
	aM = n + 124857
	goto ad
am:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
aA:
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aT + 1
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	aW = b + 64
	o = af
	w = ae
	aX = 1
	goto an
ao:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto I
	}
	cI = m.G22
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a5, cJ)
	a = m.M
	if cK != 0 {
		goto aC
	}
	d = 76
	e = c
	goto a
I:
	a6 = Fn7240(m, ag)
	a = m.M
	if a6 != 0 {
		h = a6
		goto k
	}
	d = 76
	e = c
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a8 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a8 + 1
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9 + 1
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto J
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bc = b + 64
	z = ah
	p = ai
	bd = 3
	goto af
f:
	bO = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[136])))
	ar = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[146])))
	dc = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, db, ar, dc)
	a = m.M
	if F == 0 {
		goto aF
	}
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		j = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bP + 1
	j = F
K:
	dg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dh = m.G12
	if dg == dh {
		goto aG
	}
	s = 0
	bW = b + 68
	G = j
	bX = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bY = Fn7235(m, G, bW, bX)
	a = m.M
	if s == 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	if bY == 0 {
		goto r
	}
	I = bY
	J = r
	goto j
M:
	if 1073741823 < aq {
		r = U
		goto f
	}
	bN = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		r = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = U
	goto f
s:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL <= 1073741823 {
		goto aI
	}
	r = c
	goto f
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = m.G12
	if c8 == c9 {
		goto aJ
	}
	q = 0
	E = i
	bE = b + 68
	bF = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bG = Fn7235(m, E, bE, bF)
	a = m.M
	if q == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if bG != 0 {
		goto aL
	}
	d = 79
	e = c
	goto a
aM:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		d = T
		e = c
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		d = T
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = T
	e = c
	goto a
ag:
	bi = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bi < 0 {
		goto aM
	}
	bj = bi
	goto ah
ai:
	cX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[147])))
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, bm, ak, cY)
	a = m.M
	if B == 0 {
		goto aN
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if bq < 1073741824 {
		goto aO
	}
	if c == B {
		goto v
	}
	goto s
aj:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto O
	}
	cU = m.G22
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, bo, cV)
	a = m.M
	if cW != 0 {
		goto aP
	}
	d = 77
	e = c
	goto a
O:
	bp = Fn7240(m, aj)
	a = m.M
	if bp != 0 {
		k = bp
		goto D
	}
	d = 77
	e = c
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
v:
	bu = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[136])))
	an = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[148])))
	c4 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, c3, an, c4)
	a = m.M
	if D == 0 {
		goto aQ
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		i = D
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bv + 1
	i = D
	goto t
P:
	if 1073741823 < am {
		goto Q
	}
	bt = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	if c != C {
		goto s
	}
	goto v
aN:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto R
	}
	cZ = m.G22
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bs, c0)
	a = m.M
	if c1 != 0 {
		goto aR
	}
	d = 79
	e = c
	goto a
aO:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	am = br
	C = B
	goto P
R:
	al = Fn7240(m, ak)
	a = m.M
	if al != 0 {
		goto aS
	}
	d = 79
	e = c
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aS:
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = c2
	C = al
	goto P
Q:
	if c != C {
		goto s
	}
	goto v
aQ:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto S
	}
	c5 = m.G22
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, bw, c6)
	a = m.M
	if c7 != 0 {
		goto aT
	}
	d = 79
	e = c
	goto a
S:
	bx = Fn7240(m, an)
	a = m.M
	if bx != 0 {
		i = bx
		goto t
	}
	d = 79
	e = c
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bA {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bA + 1
aU:
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
aV:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	q = ap
	E = ao
	bE = b + 64
	bF = 2
	goto aK
aL:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = da
	U = bG
	goto M
aI:
	bM = bL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	aq = bM
	U = c
	goto M
r:
	d = 80
	e = r
	goto a
aF:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aW
	}
	dd = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bQ, de)
	a = m.M
	if df == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bR = Fn7240(m, ar)
	a = m.M
	if bR == 0 {
		goto r
	}
	j = bR
	goto K
aG:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bS {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bS + 1
aX:
	bT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bT {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bT + 1
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	s = at
	bW = b + 64
	G = as
	bX = 3
	goto aH
ak:
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b4 + 1
a0:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	H = au
	b7 = b + 64
	t = av
	b8 = 2
	goto al
}
func Fn7558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cq, b, cr, ai, aj, aC, cs, ct, o, N, cu, cv, cw, O, aD int32
	var i, z, cx, cy, A, cz, ak, p, cA, aE, al, P, cB, cC, cD, aF int32
	var aG, aH, am, aI, cE, an, f, g, aJ, aK, cF, ao, cG, B, aL, aM int32
	var cH, cI, cJ, ap, j, cK, cL, Q, R, aN, aO, aP, aQ, C, v, aR int32
	var aS, w, aT, aU, aV, aW, aX, S, aY, aZ, a0, a1, a2, a3, T, a4 int32
	var a5, a6, U, a7, a8, aq, a9, cM, V, q, k, cN, ba, cO, cP, cQ int32
	var cR, cS, ar, bb, bc, as, cT, bd, at, be, cU, cV, au, bf, c, bg int32
	var bh, cW, av, cX, D, bi, bj, cY, cZ, c0, bk, d, bl, l, c1, c2 int32
	var bm, bn, r, c3, c4, c5, bo, bp, c6, c7, aw, ax, bq, br, bs, bt int32
	var E, x, bu, bv, bw, c8, c9, F, bx, by, bz, bA, bB, bC, G, bD int32
	var bE, bF, W, bG, s, t, u, H, X, bH, bI, bJ, bK, bL, bM, bN int32
	var h, ay, da, bO, bP, az, bQ, I, bR, aA, bS, J, bT, K, bU, bV int32
	var bW, Y, bX, bY, bZ, b0, b1, b2, y, Z, aa, db, dc, ab, b3, b4 int32
	var b5, b6, ac, b7, b8, n, b9, ad, ca, cb, cc, cd, ce, cf, ae, cg int32
	var ch, af, ci, cj, ag, ck, cl, cm, e, ah, cn, co, cp, L int32
	var dd int64
	_, _, _ = cw, cD, dc
	aB = 0
	cq = m.G0
	b = cq - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	cr = m.G1
	dd = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	if l3 == aB {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 54832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 124857
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, P+124398, b)
	a = m.M
c:
	cp = m.G1
	Fn7462(m, cp+54801, 70, cp+1676)
	a = m.M
	L = 0
e:
	m.G0 = b + 112
	return L
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == 0 {
		L = e
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cn {
		L = e
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	if co != 0 {
		L = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	L = e
	goto e
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = an
	if ad == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	cm = m.G1
	Fn7462(m, cm+54801, n, cm+1676)
	a = m.M
	e = 0
	goto b
f:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	if s == X {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bN = *(*int32)(unsafe.Add(a, uint32(H)+92))
	h = *(*int32)(unsafe.Add(a, uint32(bN)))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = ay
	if h == ay {
		goto W
	}
	da = m.G5
	if h != da {
		goto X
	}
W:
	if h == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bS = 0
	J = bS
	bT = ay
	K = bS
Y:
	Fn7560(m, H, b+96, b+92, b+88)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bW = *(*int32)(unsafe.Add(a, uint32(H)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bT
	if Y == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if K == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto I
	}
	db = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if db == y {
		goto I
	}
	dc = m.Env.PyException_SetTraceback(m, aa, y)
	a = m.M
I:
	ab = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = aa
	if ab == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	ac = 75
	if y == 0 {
		n = ac
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		n = ac
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		n = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = ac
	goto a
g:
	bG = 0
	s = bG
	t = bG
	u = W
	goto f
x:
	W = 0
	goto g
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
	e = i
	goto b
J:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[150])))
	ao = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[151])))
	cG = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cF, ao, cG)
	a = m.M
	if B == aJ {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	j = B
ac:
	cK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cL = m.G12
	if cK == cL {
		goto ad
	}
	C = j
	v = 0
	aR = b + 68
	aS = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = Fn7459(m, C, aR, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if v == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto K
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if w == 0 {
		goto af
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)+92))
	S = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = an
	if S == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if g == 0 {
		e = w
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		e = w
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		e = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = w
	goto b
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
ah:
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
ai:
	cE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	an = p
	f = am
	g = cE
	goto J
aj:
	if o == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
B:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+87)))
	if cy&16 == z {
		goto Z
	}
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ak = cz
ak:
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	if p == 0 {
		goto al
	}
	cA = m.G5
	if p != cA {
		goto ag
	}
al:
	aE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aE != 0 {
		ak = aE
		goto ak
	}
	al = 0
	an = al
	f = al
	g = al
	goto J
F:
	if l2 != 1 {
		goto V
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	i = O
	goto B
G:
	cs = m.G1
	ct = Fn7553(m, l3, l1+l2<<2, b+64, b+60, l2, ai, cs+54832)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ct < 0 {
		goto aj
	}
	if l2 != 0 {
		i = o
		goto B
	}
	if o != 0 {
		i = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 54832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 124857
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, N+124398, b+32)
	a = m.M
	goto c
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aC + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto G
d:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == a6 {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	cM = m.G3
	V = 73
	if a9 == aq {
		n = V
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	if q == k {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if ba&67108864 == 0 {
		goto ao
	}
	cO = Fn7559(m, q, k)
	a = m.M
	au = cO
L:
	if au == 0 {
		n = V
		goto a
	}
D:
	bf = m.G1
	Fn7462(m, bf+54801, 73, bf+1676)
	a = m.M
	Fn7560(m, A, b+108, b+100, b+104)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
ap:
	bh = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[150])))
	av = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[152])))
	cX = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cW, av, cX)
	a = m.M
	if D == 0 {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		d = D
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bi + 1
	d = D
M:
	bl = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto ar
	}
	s = d
	t = 0
	u = bl
	goto f
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto as
	}
	cH = m.G22
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, aM, cI)
	a = m.M
	if cJ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	ap = Fn7469(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	if ap == 0 {
		goto d
	}
	j = ap
	goto ac
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
at:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto N
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	C = R
	v = Q
	aR = b + 64
	aS = 2
	goto ae
af:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto d
ao:
	cP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+84))
	if -1 < cQ {
		goto h
	}
	if -1 < ba {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cR&1073741824 == 0 {
		goto h
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cS&64 == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ar == 0 {
		goto av
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bb < 1 {
		n = V
		goto a
	}
	bc = bb
	as = ar + 16
aw:
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if cT == k {
		goto D
	}
	bd = bc + -1
	if bd == 0 {
		n = V
		goto a
	}
	bc = bd
	as = as + 4
	goto aw
h:
	cV = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	au = cV
	goto L
av:
	at = q
ax:
	if at == 0 {
		goto ay
	}
	be = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if be != k {
		at = be
		goto ax
	}
	goto D
ay:
	cU = m.G24
	au = base.B2i32(k == cU)
	goto L
aq:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto az
	}
	cY = m.G22
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bj, cZ)
	a = m.M
	if c0 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bk = Fn7469(m, av)
	a = m.M
	if bk == 0 {
		goto x
	}
	d = bk
	goto M
ar:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G27
	if c1 != c2 {
		goto aA
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		r = c
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
	r = c
O:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[153])))
	c5 = m.Env.PyDict_SetItem(m, l, c4, r)
	a = m.M
	if 0 <= c5 {
		goto aB
	}
	s = d
	t = l
	u = r
	goto f
aA:
	bn = m.Env.PyObject_Str(m, c)
	a = m.M
	if bn == 0 {
		s = d
		t = l
		u = bl
		goto f
	}
	r = bn
	goto O
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto P
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = m.G12
	if c6 == c7 {
		goto aC
	}
	E = d
	x = 0
	bu = b + 64 | 4
	bv = -2147483645
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	bw = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	F = Fn7459(m, E, bu, bv)
	a = m.M
	if x == 0 {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto R
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if F == 0 {
		goto x
	}
	G = 0
	Fn7495(m, F, G, G, c)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		W = G
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		W = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	W = G
	goto g
aC:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
aE:
	br = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = br + 1
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	E = aw
	x = ax
	bu = b + 64
	bv = 4
	goto aD
X:
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bQ + 1
aG:
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if I != 0 {
		goto aH
	}
	aA = 0
T:
	J = aA
	bT = h
	K = az
	goto Y
aH:
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		aA = I
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bR + 1
	aA = I
	goto T
}
func Fn8952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, ai, b4, L, aj, X, ak, Y, al, b5, b6, Z, am, aa, an int32
	var N, b7, b8, b9, ca, cb, ao, ab, ac, ap, cc, aq, ar, ad, x, y int32
	var cd, ce, cf, cg, as, ch, d, c, at, au, av, ci, cj, ck, aw, cl int32
	var ax, cm, ay, cn, co, f, cp, az, cq, aA, cr, cs, z, aB, aC, ct int32
	var cu, O, aD, aE, aF, aG, aH, aI, aJ, cv, cw, aK, cx, aL, cy, aM int32
	var cz, cA, n, cB, aN, cC, aO, cD, cE, g, aP, aQ, cF, cG, cH, cI int32
	var aR, aS, aT, P, aU, aV, aW, aX, aY, cJ, aZ, cK, a0, cL, cM, o int32
	var cN, a1, cO, a2, cP, cQ, t, a3, a4, a5, cR, cS, cT, a6, a7, a8 int32
	var cU, cV, a9, cW, ba, cX, bb, cY, cZ, p, c0, bc, c1, bd, c2, c3 int32
	var A, be, bf, bg, bh, c4, c5, bi, c6, bj, c7, c8, q, c9, bk, da int32
	var bl, db, dc, u, bm, bn, bo, dd, de, df, bp, bq, dg, dh, br, di int32
	var dj, r, bs, bt, dk, ae, dl, E, bu, bv, dm, dn, do, bw, v, bx int32
	var by, bz, bA, bB, dp, dq, bC, dr, ds, h, bD, dt, bE, du, bF, dv int32
	var dw, w, bG, bH, bI, dx, dy, dz, bJ, bK, bL, bM, e, bN, i, j int32
	var k, l, bO, bP, F, G, H, B, C, D, bQ, bR, I, Q, bS, af int32
	var dA, ag, R, ah, bT, s, S, bU, bV, T, bW, bX, J, U, dB, dC int32
	var dD, V, bY, bZ, W, b0, b1, b2, K int32
	var dE int64
	_, _ = b9, dD
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	dE = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dE
	if l3 == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto g
	}
	if L == 0 {
		goto q
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto r
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 77777
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 27538
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, N+124398, b)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	b2 = m.G1
	Fn8736(m, b2+77737, 816, b2+3760)
	a = m.M
	K = 0
i:
	m.G0 = b + 80
	return K
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 77777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27538
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, U+124398, b+32)
	a = m.M
	goto g
T:
	J = x + 2
	goto c
U:
	J = x + 3
	goto c
j:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto V
	}
	at = m.G1
	Fn8736(m, at+77737, 825, at+3760)
	a = m.M
	s = 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		K = s
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		K = s
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bX
	if bX != 0 {
		K = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	K = s
	goto i
s:
	ao = (2 - l2) & 3
	if ao == 0 {
		ad = l2
		goto W
	}
	ab = l2
	ac = b + 56 + l2<<2
	ap = ao
X:
	cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cc == 0 {
		J = ab
		goto c
	}
	aq = ab + 1
	ar = ap + -1
	if ar != 0 {
		ab = aq
		ac = ac + 4
		ap = ar
		goto X
	}
	ad = aq
W:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ad
	y = b + 56 + ad<<2
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if cd == 0 {
		J = x
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if ce != 0 {
		goto Z
	}
	J = x + 1
	goto c
Q:
	ca = m.G1
	cb = Fn8873(m, l3, aj, b+64, b+56, l2, L, ca+77777)
	a = m.M
	if cb < 0 {
		goto g
	}
	goto s
q:
	if l2 != 2 {
		goto S
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto j
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	b5 = m.G1
	b6 = Fn8873(m, l3, aj, b+64, b+56, l2, L, b5+77777)
	a = m.M
	if b6 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto s
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto r
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cf == 0 {
		goto T
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cg == 0 {
		goto U
	}
	as = x + 4
	if as != 2 {
		x = as
		y = y + 16
		goto Y
	}
	goto j
V:
	au = 0
	av = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[158])))
	cj = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[159])))
	ck = m.Env.PyDict_SetItem(m, c, ci, cj)
	a = m.M
	if au <= ck {
		goto ae
	}
	i = 0
	j = 825
	k = au
	l = c
b:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		F = i
		G = j
		H = k
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		F = i
		G = j
		H = k
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	F = i
	G = j
	H = k
n:
	if H == 0 {
		I = F
		Q = G
		goto o
	}
	B = F
	C = G
	D = H
p:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		I = B
		Q = C
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		I = B
		Q = C
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	I = B
	Q = C
o:
	bS = m.G1
	Fn8736(m, bS+77737, Q, bS+3760)
	a = m.M
	if I != 0 {
		af = I
		goto t
	}
	s = 0
	goto d
u:
	if 1073741823 < ah {
		s = R
		goto d
	}
	bT = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bT
	if bT != 0 {
		s = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	s = R
	goto d
t:
	dA = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = af
	R = 0
	ah = dA
	goto u
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
af:
	cl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[160])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if ay == 0 {
		goto ag
	}
	cn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	f = cn
ah:
	if f == 0 {
		goto v
	}
	cp = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[159])))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aA == 0 {
		goto ai
	}
	cr = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	z = cr
aj:
	if z == 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	O = m.Env.PyObject_VectorcallMethod(m, cu, b+64, int32(-2147483644), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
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
	if O != 0 {
		goto ak
	}
	e = 826
a:
	bN = m.G1
	Fn8736(m, bN+77737, e, bN+3760)
	a = m.M
	af = c
	goto t
ag:
	co = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	f = co
	goto ah
z:
	i = c
	j = 831
	k = 0
	l = r
	goto b
e:
	a8 = 829
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[162])))
	a9 = m.Env.PyDict_Contains(m, c, cV)
	a = m.M
	if a9 < 0 {
		e = a8
		goto a
	}
	if a9 != 0 {
		goto f
	}
	cW = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[163])))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bb == 0 {
		goto al
	}
	cY = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	p = cY
am:
	if p == 0 {
		e = a8
		goto a
	}
	c0 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[164])))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bd == 0 {
		goto an
	}
	c2 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, p, bc)
	a = m.M
	A = c2
ao:
	if A != 0 {
		goto ap
	}
	i = c
	j = 829
	k = 0
	l = p
	goto b
A:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if aW == 0 {
		goto e
	}
	cJ = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[163])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a0 == 0 {
		goto aq
	}
	cL = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	o = cL
ar:
	if o != 0 {
		goto as
	}
	e = 828
	goto a
v:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	P = 826
	if f == 0 {
		e = P
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		e = P
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		e = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = P
	goto a
ai:
	cs = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	z = cs
	goto aj
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	aJ = 827
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[165])))
	aK = m.Env.PyDict_Contains(m, c, cw)
	a = m.M
	if aK < 0 {
		e = aJ
		goto a
	}
	if aK != 0 {
		goto e
	}
	cx = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[163])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aM == 0 {
		goto at
	}
	cz = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, d, aL)
	a = m.M
	n = cz
au:
	if n == 0 {
		e = aJ
		goto a
	}
	cB = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[166])))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aO == 0 {
		goto av
	}
	cD = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, n, aN)
	a = m.M
	g = cD
aw:
	if g != 0 {
		goto ax
	}
	i = c
	j = 827
	k = 0
	l = n
	goto b
at:
	cA = m.Env.PyObject_GetAttr(m, d, aL)
	a = m.M
	n = cA
	goto au
av:
	cE = m.Env.PyObject_GetAttr(m, n, aN)
	a = m.M
	g = cE
	goto aw
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	cF = m.G18
	if g == cF {
		goto F
	}
	cG = m.G17
	if g == cG {
		goto F
	}
	cH = m.G5
	if g != cH {
		goto ay
	}
F:
	cI = m.G18
	aW = base.B2i32(g == cI)
	goto A
ay:
	aR = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aR {
		aW = aR
		goto A
	}
	F = c
	G = 827
	H = g
	goto n
aq:
	cM = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	o = cM
	goto ar
as:
	cN = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[166])))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a2 == 0 {
		goto az
	}
	cP = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, o, a1)
	a = m.M
	t = cP
aA:
	if t != 0 {
		goto aB
	}
	B = c
	C = 828
	D = o
	goto p
az:
	cQ = m.Env.PyObject_GetAttr(m, o, a1)
	a = m.M
	t = cQ
	goto aA
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	a5 = 0
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[165])))
	cT = m.Env.PyDict_SetItem(m, c, cS, t)
	a = m.M
	if !(a5 <= cT) {
		i = c
		j = 828
		k = a5
		l = t
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
f:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[167])))
	br = m.Env.PyDict_GetItemWithError(m, c, dh)
	a = m.M
	if br != 0 {
		r = br
		goto H
	}
	di = m.G5
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		r = di
		goto H
	}
	e = 831
	goto a
al:
	cZ = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	p = cZ
	goto am
an:
	c3 = m.Env.PyObject_GetAttr(m, p, bc)
	a = m.M
	A = c3
	goto ao
ap:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	c4 = m.G5
	if A == c4 {
		goto f
	}
	c5 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[163])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bj == 0 {
		goto aC
	}
	c7 = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, d, bi)
	a = m.M
	q = c7
aD:
	if q != 0 {
		goto aE
	}
	e = 830
	goto a
aC:
	c8 = m.Env.PyObject_GetAttr(m, d, bi)
	a = m.M
	q = c8
	goto aD
aE:
	c9 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[164])))
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bl == 0 {
		goto aF
	}
	db = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, q, bk)
	a = m.M
	u = db
aG:
	if u != 0 {
		goto aH
	}
	B = c
	C = 830
	D = q
	goto p
aF:
	dc = m.Env.PyObject_GetAttr(m, q, bk)
	a = m.M
	u = dc
	goto aG
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	bo = 0
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[162])))
	df = m.Env.PyDict_SetItem(m, c, de, u)
	a = m.M
	if !(bo <= df) {
		i = c
		j = 830
		k = bo
		l = u
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto f
H:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bs + 1
aI:
	bt = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[168])))
	ae = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[169])))
	dl = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dk, ae, dl)
	a = m.M
	if E == 0 {
		goto aJ
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		v = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bu + 1
	v = E
L:
	bx = m.Env.PyObject_IsInstance(m, r, v)
	a = m.M
	if bx != -1 {
		goto aK
	}
	i = c
	j = 831
	k = v
	l = r
	goto b
aJ:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aL
	}
	dm = m.G22
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bv, dn)
	a = m.M
	if do == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bw = Fn8739(m, ae)
	a = m.M
	if bw == 0 {
		goto z
	}
	v = bw
	goto L
aK:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if bx == 0 {
		goto k
	}
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[167])))
	bC = m.Env.PyDict_GetItemWithError(m, c, dq)
	a = m.M
	if bC != 0 {
		h = bC
		goto O
	}
	dr = m.G5
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		h = dr
		goto O
	}
	e = 833
	goto a
k:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL <= 1073741823 {
		goto aM
	}
	s = c
	goto d
O:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bD + 1
aN:
	dt = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[167])))
	du = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bF == 0 {
		goto aO
	}
	dv = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, h, bE)
	a = m.M
	w = dv
aP:
	if w != 0 {
		goto aQ
	}
	B = c
	C = 833
	D = h
	goto p
aO:
	dw = m.Env.PyObject_GetAttr(m, h, bE)
	a = m.M
	w = dw
	goto aP
aQ:
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bI = 0
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[167])))
	dz = m.Env.PyDict_SetItem(m, c, dy, w)
	a = m.M
	if !(bI <= dz) {
		i = c
		j = 833
		k = bI
		l = w
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto k
aM:
	bM = bL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	ag = c
	R = c
	ah = bM
	goto u
}
func Fn10163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, b, ak, cI, al, am, aI, cJ, cK, u, cL, aJ, cM, aK, an, aL int32
	var cN, aM, cO, aN, ao, aO, cP, aP, cQ, aQ, ap, aR, cR, aS, cS, aT int32
	var aq, aU, ar, aV, aW, as, P, cT, v, cU, aX, cV, aY, cW, Q, w int32
	var cX, aZ, a0, cY, cZ, c0, a1, a2, R, a3, a4, S, a5, a6, T, a7 int32
	var a8, a9, C, D, l, E, ba, U, bb, c1, bc, bd, x, c2, c3, be int32
	var bf, bg, bh, bi, c, bj, bk, bl, c4, c5, c6, c7, bm, bn, bo, c8 int32
	var at, c9, F, bp, bq, da, db, dc, br, i, bs, bt, dd, de, df, au int32
	var bu, dg, dh, di, G, dj, dk, dl, dm, g, H, I, av, bv, j, dn int32
	var do, aw, ax, bw, bx, by, bz, y, J, bA, bB, dp, d, bC, bD, bE int32
	var bF, bG, dq, ay, dr, K, bH, bI, ds, dt, du, bJ, k, bK, dv, az int32
	var dw, L, bL, bM, dx, dy, dz, bN, h, dA, bO, dB, bP, dC, dD, n int32
	var bQ, dE, dF, aA, aB, bR, bS, bT, bU, z, bV, o, bW, dG, p, bX int32
	var A, bY, bZ, b0, b1, b2, b3, b4, b5, aC, b6, b7, b8, dH, aD, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, aE, V, W, X, Y, B, ci, cj int32
	var ck, cl, Z, aa, ab, ac, ad, cm, cn, q, N, r, ae, co, cp, cq int32
	var cr, cs, aF, dI, af, aG, aH, ct, s, t, cu, e, f, cv, cw, ag int32
	var cx, cy, ah, cz, cA, ai, cB, cC, aj, cD, cE, O int32
	var cF, dJ, dK, cG, dL int64
	_, _ = c0, c2
	cH = m.G0
	b = cH - 80
	m.G0 = b
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	ak = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cI
	dJ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dK
	if l3 == 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al <= -1 {
		goto c
	}
	if al == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 36967
	cX = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	if -1 < l2 {
		goto X
	}
	aZ = w + 7192
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if -1 < l2 {
		goto Z
	}
	a0 = w + 27538
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, w+124398, b)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	a9 = m.G1
	Fn10027(m, a9+36938, 119, a9+1596)
	a = m.M
	O = 0
d:
	m.G0 = b + 80
	return O
i:
	ba = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[173])))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[174])))
	if bb < 1 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if c1 != 20 {
		goto w
	}
	bc = m.G1
	bd = bb + -1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[174]))) = bd
	x = *(*int32)(unsafe.Add(a, uint32(bc+1044740+bd<<2)+1420))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(x))) = cG
	c2 = m.Env.PyObject_Init(m, x, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	c = x
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bl + 1
ae:
	c4 = m.G18
	if l == c4 {
		goto x
	}
	c5 = m.G17
	if l == c5 {
		goto x
	}
	c6 = m.G5
	if l != c6 {
		goto af
	}
x:
	c7 = m.G18
	bn = base.B2i32(l == c7)
ag:
	if bn == 0 {
		goto ah
	}
	bo = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[175])))
	at = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[176])))
	c9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c8, at, c9)
	a = m.M
	if F == 0 {
		goto ai
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		j = F
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bp + 1
	j = F
y:
	dn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	do = m.G12
	if dn == do {
		goto aj
	}
	y = 0
	J = j
	bA = b + 36
	bB = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	d = Fn10026(m, J, bA, bB)
	a = m.M
	if y == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	if d != 0 {
		goto al
	}
	s = c
	t = 127
b:
	cu = m.G1
	Fn10027(m, cu+36938, t, cu+1596)
	a = m.M
	e = 0
	f = s
a:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto A
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto k
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cz {
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cA
	if cA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		O = e
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		O = e
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		O = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	O = e
	goto d
am:
	if u == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
u:
	switch l2 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
		goto W
	}
v:
	cJ = m.G1
	cK = Fn10147(m, l3, l1+l2<<2, b+32, b+64, l2, al, cJ+36967)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cK < 0 {
		goto am
	}
	if u != 0 {
		an = u
		goto ap
	}
	cL = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aJ {
		goto aq
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aJ + 1
aq:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	an = aK
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aL != 0 {
		ao = aL
		goto ar
	}
	cN = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aM {
		goto as
	}
	cO = m.G17
	*(*int32)(unsafe.Add(a, uint32(cO))) = aM + 1
as:
	aN = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	ao = aN
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		ap = aO
		goto at
	}
	cP = m.G17
	aP = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aP {
		goto au
	}
	cQ = m.G17
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aP + 1
au:
	aQ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	ap = aQ
at:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR != 0 {
		C = ao
		D = aR
		l = an
		E = ap
		goto i
	}
	cR = m.G17
	aS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aS {
		goto av
	}
	cS = m.G17
	*(*int32)(unsafe.Add(a, uint32(cS))) = aS + 1
av:
	aT = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	C = ao
	D = aT
	l = an
	E = ap
	goto i
V:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto v
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	cT = m.G17
	v = *(*int32)(unsafe.Add(a, uint32(cT)))
	if v < 1073741824 {
		goto ax
	}
	cU = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
ay:
	cV = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
B:
	Q = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	C = Q
	D = Q
	l = P
	E = Q
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(as))) = aW + 1
	P = as
	goto n
an:
	ar = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aV {
		P = ar
		goto n
	}
	aW = aV
	as = ar
	goto C
ao:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if aU < 1073741824 {
		aW = aU
		as = aq
		goto C
	}
	P = aq
	goto n
az:
	aY = m.G17
	*(*int32)(unsafe.Add(a, uint32(aY))) = v + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	if 1073741821 < v {
		goto B
	}
	cW = m.G17
	*(*int32)(unsafe.Add(a, uint32(cW))) = v + 3
	goto B
ax:
	aX = m.G17
	*(*int32)(unsafe.Add(a, uint32(aX))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	if v != 1073741823 {
		goto az
	}
	goto ay
X:
	aZ = w + 6718
	goto Y
Z:
	a0 = w + 124857
	goto aa
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)+152))
	be = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if be != 0 {
		c = be
		goto ab
	}
	bf = 119
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		s = bg
		t = bf
		goto b
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	s = bi
	t = bf
	goto b
af:
	bm = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bm {
		bn = bm
		goto ag
	}
	s = c
	t = 126
	goto b
D:
	if 1073741823 < aG {
		e = af
		f = c
		goto a
	}
	ct = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ct
	if ct != 0 {
		e = af
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	e = af
	f = c
	goto a
E:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	af = 0
	aG = dI
	aH = aF
	goto D
e:
	if q == 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto o
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cr
	if cr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	cs = m.G1
	Fn10027(m, cs+36938, ae, cs+1596)
	a = m.M
	if N != 0 {
		aF = N
		goto E
	}
	e = 0
	f = c
	goto a
F:
	cm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cm {
		q = Z
		N = ab
		r = ac
		ae = ad
		goto e
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cn
	if cn != 0 {
		q = Z
		N = ab
		r = ac
		ae = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	q = Z
	N = ab
	r = ac
	ae = ad
	goto e
ah:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto aA
	}
	s = c
	t = 133
	goto b
ai:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto G
	}
	da = m.G22
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bq, db)
	a = m.M
	if dc != 0 {
		goto aB
	}
	s = c
	t = 127
	goto b
G:
	br = Fn10030(m, at)
	a = m.M
	if br != 0 {
		j = br
		goto y
	}
	s = c
	t = 127
	goto b
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aA:
	bs = 0
	bt = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[177])))
	de = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[178])))
	df = m.Env.PyDict_SetItem(m, i, dd, de)
	a = m.M
	if df < bs {
		av = bs
		goto q
	}
	au = 0
	bu = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[179])))
	dh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[180])))
	di = m.Env.PyDict_SetItem(m, i, dg, dh)
	a = m.M
	if di < au {
		av = au
		goto q
	}
	G = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[181])))
	dk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[182])))
	dl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[175])))
	dm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[183])))
	g = Fn10022(m, G+916916, dj, c, dk, dl, dm)
	a = m.M
	if g == 0 {
		av = au
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = i
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	if H == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= I {
		e = g
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	if I == 1073741823 {
		e = g
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		e = g
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = g
	f = c
	goto a
q:
	bv = 0
	Z = bv
	aa = i
	ab = av
	ac = bv
	ad = 133
	goto F
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bw {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bw + 1
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bx {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bx + 1
aD:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	y = ax
	J = aw
	bA = b + 32
	bB = 3
	goto ak
al:
	bG = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[175])))
	ay = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[184])))
	dr = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dq, ay, dr)
	a = m.M
	if K == 0 {
		goto aE
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		k = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH + 1
	k = K
I:
	bK = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[175])))
	az = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[185])))
	dw = *(*int32)(unsafe.Add(a, uint32(az)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dv, az, dw)
	a = m.M
	if L == 0 {
		goto aF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bL {
		h = L
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bL + 1
	h = L
J:
	dA = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[186])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bP == 0 {
		goto aG
	}
	dC = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	n = dC
aH:
	bQ = 129
	if n == 0 {
		cg = h
		ch = bQ
		goto K
	}
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = m.G12
	if dE == dF {
		goto aI
	}
	z = h
	bV = b + 32 | 4
	o = 0
	bW = -2147483648
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	dL = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dL
	dG = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[187])))
	if p == 0 {
		b6 = z
		b7 = n
		b8 = o
		goto aK
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bX + 1
aL:
	A = m.Env.PyObject_Vectorcall(m, z, bV, bW, p)
	a = m.M
	if o == 0 {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto s
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b2 {
		goto M
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b3
	if b3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto N
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	if A != 0 {
		goto aM
	}
	aC = 0
	b6 = aC
	b7 = aC
	b8 = aC
aK:
	V = b6
	W = 0
	X = b7
	Y = bQ
	B = b8
O:
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	if B == 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ck {
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cl
	if cl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if W == 0 {
		q = V
		N = d
		r = X
		ae = Y
		goto e
	}
	Z = V
	aa = W
	ab = d
	ac = X
	ad = Y
	goto F
K:
	aE = 0
	V = cg
	W = aE
	X = aE
	Y = ch
	B = aE
	goto O
Q:
	cg = 0
	ch = 129
	goto K
R:
	cf = m.G1
	Fn10027(m, cf+36938, 129, cf+1596)
	a = m.M
	aF = d
	goto E
aE:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aN
	}
	ds = m.G22
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bI, dt)
	a = m.M
	if du == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bJ = Fn10030(m, ay)
	a = m.M
	if bJ == 0 {
		goto R
	}
	k = bJ
	goto I
aF:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aO
	}
	dx = m.G22
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bM, dy)
	a = m.M
	if dz == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bN = Fn10030(m, az)
	a = m.M
	if bN == 0 {
		goto Q
	}
	h = bN
	goto J
aG:
	dD = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	n = dD
	goto aH
aI:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bR {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR + 1
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bS + 1
aQ:
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	z = aA
	bV = b + 32
	o = aB
	bW = 1
	goto aJ
aM:
	dH = m.Env.PyObject_SetAttr(m, d, k, A)
	a = m.M
	if dH == -1 {
		aD = 0
		V = aD
		W = A
		X = aD
		Y = 128
		B = aD
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto U
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(cd <= 1073741823) {
		e = d
		f = c
		goto a
	}
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	af = d
	aG = ce
	aH = d
	goto D
}
func Fn10429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cl, b, aP, cm, aq, ar, aQ, as, aR, cn, co, aS, cp, S, aT, at int32
	var cq, T, cr, cs, ct, U, aU, aV, V, aW, au, av, aX, cu, W, aY int32
	var c, X, aw, aZ, Y, cv, ax, q, cw, a0, ay, v, cx, a1, a2, a3 int32
	var cy, cz, cA, Z, a4, a5, a6, a7, az, a8, cB, w, x, y, a9, cC int32
	var cD, cE, cF, cG, cH, ba, bb, bc, bd, be, bf, d, aa, aA, z, cI int32
	var f, cJ, cK, aB, aC, bg, bh, bi, bj, A, bk, bl, ab, bm, cL, r int32
	var bn, J, bo, bp, bq, br, K, aD, bs, bt, B, C, bu, bv, bw, cM int32
	var cN, D, cO, aE, cP, bx, e, cQ, cR, cS, cT, cU, ac, by, bz, cV int32
	var cW, L, bA, cX, bB, cY, cZ, c0, c1, c2, aF, ad, g, bC, bD, E int32
	var bE, N, ae, bF, bG, bH, c3, c4, h, bI, aG, c5, bJ, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, af, s, ag, dh, di, F, bK, bL int32
	var bM, dj, dk, dl, G, aH, bN, bO, aI, aJ, bP, bQ, ah, O, ai, dm int32
	var t, bR, aj, H, bS, bT, bU, bV, bW, bX, bY, aK, aL, ak, bZ, b0 int32
	var aM, aN, aO, b1, b2, b3, i, j, k, l, al, b4, b5, P, n, o int32
	var p, am, b6, b7, an, b8, b9, ca, cb, cc, cd, ce, cf, cg, u, ao int32
	var ch, ci, ap, cj, ck, Q int32
	var dn int64
	var do, dp, dq, R, I, dr, ds float64
	_, _, _ = ct, cx, cA
	cl = m.G0
	b = cl - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aP = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	dn = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dn
	if l3 == 0 {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto j
	}
	if aq == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 58707
	cx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a1 = v + 6718
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	if l2 < 1 {
		goto aa
	}
	a2 = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	if l2 < 1 {
		goto ac
	}
	a3 = v + 27538
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, v+124398, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	a6 = m.G1
	Fn10248(m, a6+58689, 284, a6+2765)
	a = m.M
	Q = 0
e:
	m.G0 = b + 96
	return Q
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cC = m.G10
	if a9 != cC {
		goto ae
	}
	do = *(*float64)(unsafe.Add(a, uint32(X)+8))
	R = do
D:
	if base.F64_ne(R, float64(-1)) != 0 {
		goto E
	}
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto E
	}
	cF = m.G9
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = Fn10391(m, Y, cG)
	a = m.M
	if cH != 0 {
		goto af
	}
	B = 290
	C = 0
c:
	bu = B
	bv = C
	bw = 0
ag:
	Fn10393(m, Y, x, y, w)
	a = m.M
	i = bu
	j = bv
	k = 0
	l = bw
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		P = i
		n = j
		o = k
		p = l
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b4 {
		P = i
		n = j
		o = k
		p = l
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	if b5 != 0 {
		P = i
		n = j
		o = k
		p = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	P = i
	n = j
	o = k
	p = l
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b6 {
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b7
	if b7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	cg = m.G1
	Fn10248(m, cg+58689, P, cg+2765)
	a = m.M
	u = 0
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		Q = u
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		Q = u
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		Q = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Q = u
	goto e
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a7 + 1
ai:
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aj:
	cB = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	w = cB
	x = az
	y = q
	goto C
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	aZ = b + 60
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ax = cv
ak:
	q = *(*int32)(unsafe.Add(a, uint32(ax)))
	if q == 0 {
		goto al
	}
	cw = m.G5
	if q != cw {
		goto ah
	}
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if a0 != 0 {
		ax = a0
		goto ak
	}
	ay = 0
	w = ay
	x = ay
	y = ay
	goto C
z:
	switch l2 + -1 {
	case 0:
		au = 0
		goto F
	case 1:
		goto am
	default:
		goto X
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
A:
	cn = m.G1
	co = Fn10381(m, l3, l1+l2<<2, b+56, b+72, l2, aq, cn+58707)
	a = m.M
	if co < 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS != 0 {
		at = aS
		goto an
	}
	cp = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[190])))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	at = S
an:
	if l2 != 0 {
		c = at
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cq != 0 {
		c = at
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 58707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 124857
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, T+124398, b+32)
	a = m.M
	goto j
B:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	goto A
W:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto B
F:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	if au != 0 {
		c = au
		goto h
	}
	cu = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[190])))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aY + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	c = W
	goto h
am:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	au = V
	goto F
Y:
	a1 = v + 7192
	goto Z
aa:
	a2 = 1
	goto ab
ac:
	a3 = v + 124857
	goto ad
ae:
	cD = m.G26
	if a9 == cD {
		dp = m.Env.PyLong_AsDouble(m, X)
		a = m.M
		R = dp
		goto D
	}
	dq = Fn10430(m, X)
	a = m.M
	R = dq
	goto D
G:
	i = b1
	j = b2
	k = 0
	l = b3
	goto f
s:
	b1 = aN
	b2 = 0
	b3 = aO
	goto G
t:
	aN = aM
	aO = 0
	goto s
au:
	cM = m.G5
	cN = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[191])))
	if d == cM {
		goto H
	}
	cO = m.G5
	if D == cO {
		goto H
	}
	if D == d {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 15 < uint32(aE) {
		goto av
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if base.F64_ge(I, base.F64_convert_i32_s(cP*(1-aE&3))) != 0 {
		goto b
	}
	g = 0
a:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if g == 0 {
		goto aw
	}
	E = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	bE = 294
	if E == 0 {
		aM = bE
		goto t
	}
	N = m.Env.PyNumber_TrueDivide(m, E, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ae = 0
	if N == ae {
		i = bE
		j = ae
		k = ae
		l = ae
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		u = N
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bG
	if bG != 0 {
		u = N
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = N
	goto q
af:
	aA = m.G1
	Fn10248(m, aA+58689, 290, aA+2765)
	a = m.M
	Fn10392(m, Y, b+92, b+88, b+84)
	a = m.M
	z = 292
	cI = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[192])))
	f = Fn10234(m, cI)
	a = m.M
	if f != 0 {
		goto ax
	}
	B = z
	C = 0
	goto c
E:
	if x == 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	d = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aa = 293
	if d != 0 {
		goto au
	}
	aM = aa
	goto t
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cK = m.G12
	if cJ == cK {
		goto ay
	}
	A = f
	bk = aZ
	bl = -2147483648
	ab = 0
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	bm = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	r = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[194])))
	if r == 0 {
		bu = z
		bv = A
		bw = ab
		goto ag
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bn + 1
aA:
	J = m.Env.PyObject_Vectorcall(m, A, bk, bl, r)
	a = m.M
	Fn10214(m, ab)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	K = 0
	if J == K {
		B = z
		C = K
		goto c
	}
	aD = 0
	Fn10286(m, J, aD, aD, aD)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		B = z
		C = K
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		B = z
		C = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	B = z
	C = K
	goto c
ay:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bh + 1
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto L
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	A = aB
	bk = b + 56
	bl = 1
	ab = aC
	goto az
aD:
	ak = 0
	Fn10286(m, H, ak, ak, ak)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aN = ag
	aO = ak
	goto s
x:
	b1 = aK
	b2 = aL
	b3 = 0
	goto G
N:
	ad = 0
	if aF < ad {
		i = aa
		j = ad
		k = ad
		l = ad
		goto f
	}
	g = aF
	goto a
O:
	c1 = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	c2 = Fn10431(m, c1)
	a = m.M
	aF = c2
	goto N
b:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G10
	if bB != cY {
		goto aE
	}
	dr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ds = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_le(dr, ds) == 0 {
		goto aF
	}
	g = 1
	goto a
i:
	bA = 0
	if L < bA {
		aK = aa
		aL = bA
		goto x
	}
	if L != 0 {
		goto aG
	}
	g = 0
	goto a
H:
	cV = m.Env.PyObject_RichCompare(m, D, d, int32(1))
	a = m.M
	cW = Fn10431(m, cV)
	a = m.M
	L = cW
	goto i
av:
	if uint64(base.I64_reinterpret_f64(I)<<1) < 18437736874454810624 {
		goto aH
	}
	if base.F64_ge(I, float64(0)) != 0 {
		goto b
	}
	g = 0
	goto a
aH:
	bx = aE & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aI
	}
	if 1 < uint32(bx) {
		goto b
	}
	if base.F64_lt(I, float64(1.073741824e+09)) != 0 {
		g = 0
		goto a
	}
aJ:
	e = m.Env.PyObject_RichCompare(m, D, d, int32(1))
	a = m.M
	if e == 0 {
		aM = aa
		goto t
	}
	cQ = m.G18
	if e == cQ {
		goto P
	}
	cR = m.G17
	if e == cR {
		goto P
	}
	cS = m.G5
	if e != cS {
		goto aK
	}
P:
	cT = m.G18
	ac = base.B2i32(e == cT)
aL:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		L = ac
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		L = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = ac
	goto i
aI:
	if bx == 0 {
		g = 0
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto aJ
aK:
	cU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	ac = cU
	goto aL
aG:
	cX = m.G5
	if d == cX {
		goto O
	}
	goto b
aF:
	g = 0
	goto a
aE:
	cZ = m.G26
	if bB != cZ {
		goto O
	}
	c0 = Fn10432(m, d, c)
	a = m.M
	aF = c0
	goto N
aw:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[192])))
	h = Fn10234(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if h == 0 {
		bI = 0
		P = 296
		n = bI
		o = bH
		p = bI
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = m.G27
	if aG != c5 {
		goto aM
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		s = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
	s = c
Q:
	ag = 296
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[195])))
	F = m.Env.PyUnicode_Concat(m, di, s)
	a = m.M
	if F != 0 {
		goto aN
	}
	bK = 0
	i = ag
	j = bK
	k = s
	l = bK
	goto f
aM:
	c6 = m.G26
	if aG != c6 {
		goto aO
	}
	c7 = m.G26
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	af = c9
R:
	if af != 0 {
		s = af
		goto Q
	}
	aN = 296
	aO = 0
	goto s
aO:
	da = m.G10
	if aG == da {
		db = m.G10
		dc = *(*int32)(unsafe.Add(a, uint32(db)+44))
		dd = m.T0[dc].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		af = dd
		goto R
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[196])))
	dg = m.Env.PyObject_Format(m, c, df)
	a = m.M
	af = dg
	goto R
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dk = m.G12
	if dj == dk {
		goto aP
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ah = -2147483648
	O = dl
	ai = aZ
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	dm = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[194])))
	if t == 0 {
		aK = ag
		aL = F
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bR + 1
aQ:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	H = m.Env.PyObject_Vectorcall(m, aj, ai, ah, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	Fn10214(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	bW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bW {
		goto V
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bX
	if bX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	if H != 0 {
		goto aD
	}
	aK = ag
	aL = bY
	goto x
aP:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bO + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = 1
	aJ = b + 56
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		ah = aI
		O = G
		ai = aJ
		goto y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		ah = aI
		O = G
		ai = aJ
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ah = aI
	O = G
	ai = aJ
	goto y
}
func Fn10703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, cj, b, d, ao, ap, e, aq, ar, ck, V, W, as, at, au, cl int32
	var cm, f, av, aw, ax, ay, az, aA, aB, aC, aD, aE, G, aF, H, cn int32
	var co, cp, g, X, aG, cq, Y, cr, A, aH, aI, cs, ct, cu, Z, k int32
	var cv, aJ, cw, aK, cx, cy, w, cz, cA, I, J, aL, aM, aN, aO, aP int32
	var B, x, aQ, cB, aR, h, aS, aT, aU, aV, aW, aX, aY, cC, aZ, a0 int32
	var o, cD, a1, a2, a3, c, cE, a4, a5, p, a6, a7, a8, K, cF, q int32
	var a9, cG, L, aa, ba, bb, bc, bd, C, y, be, bf, ab, D, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, E, cH, ac, r, cI, bp, ad, bq, ae int32
	var br, cJ, N, s, t, cK, bs, cL, bt, cM, cN, i, af, u, cO, bu int32
	var cP, cQ, ag, cR, cS, cT, cU, bv, ah, bw, ai, aj, ak, F, j, bx int32
	var by, bz, bA, cV, cW, cX, cY, cZ, al, bB, bC, c0, am, c1, c2, bD int32
	var bE, bF, bG, bH, c3, c4, O, bI, bJ, bK, bL, bM, P, an, bN, bO int32
	var bP, bQ, bR, bS, c5, bT, c6, bU, c7, c8, c9, bV, da, db, dc, dd int32
	var z, bW, bX, bY, bZ, Q, b0, b1, R, b2, b3, S, b4, b5, b6, l int32
	var T, b7, b8, b9, ca, cb, cc, cd, U, de, df, dg, ce, cf, cg, ch int32
	var ci, v int32
	var dh int64
	_, _ = cp, dg
	n = 0
	cj = m.G0
	b = cj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == n {
		v = n
		goto c
	}
	ao = 1
	if ao < l2 {
		goto Q
	}
	ap = ao
R:
	e = m.Env.PyTuple_FromArray(m, l1+4, ap+-1)
	a = m.M
	if e != 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		v = n
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar == 0 {
		cd = n
		goto s
	}
	v = n
c:
	m.G0 = b + 80
	return v
b:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto u
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ci = m.G1
	Fn10566(m, ci+102277, 258, ci+2275)
	a = m.M
	v = n
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 103879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 124857
	de = m.G15
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, U+124398, b+32)
	a = m.M
	goto b
s:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = cd
	goto c
S:
	ck = m.G1
	dh = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	if l3 == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto w
	}
	if l2 == 0 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
T:
	at = 1
	if l2 < at {
		goto V
	}
	au = at
W:
	cl = m.G1
	cm = Fn10684(m, l3, l1+l2<<2, b+56, d, b+52, au, V, cl+103879, 1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cm < 0 {
		goto X
	}
	if 0 < l2 {
		g = f
		goto f
	}
	av = (1 - l2) & 7
	if av == 0 {
		aA = l2
		goto Y
	}
	aw = l2
	ax = av
Z:
	if f == 0 {
		goto v
	}
	ay = aw + 1
	az = ax + -1
	if az != 0 {
		aw = ay
		ax = az
		goto Z
	}
	aA = ay
Y:
	if uint32(l2+6) < 7 {
		g = f
		goto f
	}
	aB = aA + -1
aa:
	if f == 0 {
		goto v
	}
	aC = aB + 8
	if aC != 0 {
		aB = aC
		goto aa
	}
	g = f
f:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	aG = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[198])))
	Y = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[199])))
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cq, Y, cr)
	a = m.M
	if A == X {
		goto ab
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	k = A
ad:
	cv = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[200])))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aK == 0 {
		goto ae
	}
	cx = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	w = cx
af:
	if w == 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cA = m.G12
	if cz == cA {
		goto ag
	}
	aP = b + 60
	B = k
	x = 0
	aQ = -2147483646
ah:
	cB = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aR = 0
	h = Fn10563(m, B, aP, aQ, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	if x == aR {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	if h == aY {
		goto a
	}
	cC = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[201])))
	o = m.Env.X_PyType_Lookup(m, aZ, a0)
	a = m.M
	if o == 0 {
		goto ai
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cD)+136))
	if a1 != 0 {
		goto aj
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		c = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
	c = o
z:
	cE = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[202])))
	p = m.Env.X_PyType_Lookup(m, a4, a5)
	a = m.M
	if p == 0 {
		goto ak
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+136))
	if a7 != 0 {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a8 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = p
	a9 = a6
an:
	cG = m.G12
	if a9 == cG {
		goto ao
	}
	C = q
	y = 0
	be = b + 60
	bf = -2147483648
ap:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	D = Fn10563(m, C, be, bf, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	if y == ab {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	if D == bk {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ac = cH
aq:
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	if r == 0 {
		goto ar
	}
	cI = m.G5
	if r != cI {
		goto as
	}
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if bp != 0 {
		ac = bp
		goto aq
	}
	ad = 0
	N = ad
	s = ad
	t = ad
at:
	cK = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[200])))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bt == 0 {
		goto au
	}
	cM = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, g, bs)
	a = m.M
	i = cM
av:
	af = 0
	if i == af {
		ah = af
		goto j
	}
	u = m.Env.PyDict_Copy(m, d)
	a = m.M
	if u == 0 {
		ah = af
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(cO)+64))
	if bu == 0 {
		goto aw
	}
	cP = m.G1
	cQ = m.Env.Py_EnterRecursiveCall(m, cP+12755)
	a = m.M
	if cQ != 0 {
		goto e
	}
	ag = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, i, e, u)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ag == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	O = ag
ay:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto D
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	bM = *(*int32)(unsafe.Add(a, uint32(E)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = N
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if P == an {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	if s == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	c5 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[203])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(c6)+64))
	if bU != 0 {
		goto az
	}
	c7 = m.Env.PyObject_Call(m, c, bT, int32(0))
	a = m.M
	z = c7
F:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto G
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if z == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		l = O
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		l = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = O
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T == 0 {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b7 {
		goto n
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b8
	if b8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto H
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		v = l
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		v = l
		goto c
	}
	cd = l
	goto s
Q:
	ap = l2
	goto R
w:
	if l2 < 1 {
		goto aA
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	g = G
	goto f
V:
	au = l2
	goto W
X:
	if f == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 103879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 124857
	cn = m.G15
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, H+124398, b)
	a = m.M
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	b6 = m.G1
	Fn10566(m, b6+102277, 259, b6+2275)
	a = m.M
	l = 0
	goto d
ab:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto I
	}
	cs = m.G22
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aI, ct)
	a = m.M
	if cu != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto a
I:
	Z = Fn10572(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	if Z == 0 {
		goto a
	}
	k = Z
	goto ad
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ae:
	cy = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	w = cy
	goto af
ag:
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aL + 1
aD:
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aM {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aM + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto J
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	aP = b + 56
	B = J
	x = I
	aQ = 3
	goto ah
ai:
	c3 = m.G4
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	m.Env.PyErr_SetObject(m, c4, a0)
	a = m.M
	goto a
aj:
	a3 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, o, h, aZ)
	a = m.M
	if a3 == 0 {
		goto a
	}
	c = a3
	goto z
aF:
	Fn10537(m, ai)
	a = m.M
	Fn10537(m, aj)
	a = m.M
	Fn10537(m, ak)
	a = m.M
	Fn10554(m, E, s, N, t)
	a = m.M
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		l = bF
		goto d
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG + 1
	l = bH
	goto d
i:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ak:
	c1 = m.G4
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	m.Env.PyErr_SetObject(m, c2, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto i
al:
	K = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, p, h, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	if K == 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	q = K
	a9 = cF
	goto an
ao:
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
aG:
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bb {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bb + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	C = L
	y = aa
	be = b + 56
	bf = 1
	goto ap
as:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bq + 1
aI:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
aJ:
	cJ = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	N = r
	s = ae
	t = cJ
	goto at
au:
	cN = m.Env.PyObject_GetAttr(m, g, bs)
	a = m.M
	i = cN
	goto av
j:
	Fn10537(m, i)
	a = m.M
	Fn10537(m, ah)
	a = m.M
	bw = m.G1
	Fn10566(m, bw+102277, 260, bw+2275)
	a = m.M
	Fn10700(m, E, b+72, b+68, b+76)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	F = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if F == 0 {
		goto r
	}
	j = Fn10604(m, c, F, 0)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	if j == 0 {
		goto r
	}
	cV = m.G18
	if j == cV {
		goto N
	}
	cW = m.G17
	if j == cW {
		goto N
	}
	cX = m.G5
	if j != cX {
		goto aK
	}
N:
	cY = m.G18
	al = base.B2i32(j == cY)
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if al < 0 {
		goto r
	}
	if al != 0 {
		goto aF
	}
	c0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10571(m, c0, ai, aj, ak)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
r:
	Fn10554(m, E, s, N, t)
	a = m.M
	goto a
e:
	ah = u
	goto j
aw:
	bv = m.Env.PyObject_Call(m, i, e, u)
	a = m.M
	if bv != 0 {
		O = bv
		goto ay
	}
	goto e
ax:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR != 0 {
		goto e
	}
	cS = m.G1
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.Env.PyErr_SetString(m, cU, cS+51292)
	a = m.M
	goto e
aK:
	cZ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	al = cZ
	goto aL
az:
	c8 = m.G1
	c9 = m.Env.Py_EnterRecursiveCall(m, c8+12755)
	a = m.M
	if c9 != 0 {
		goto P
	}
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, bT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bV != 0 {
		z = bV
		goto F
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da != 0 {
		goto P
	}
	db = m.G1
	dc = m.G20
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetString(m, dd, db+51292)
	a = m.M
P:
	z = 0
	goto F
}
