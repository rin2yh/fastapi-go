//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p88"
	"unsafe"
)

func Fn1065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dA, b, bf, dB, al, bg, aJ, bh, aK, bi, aL, dC, dD, aM, bj, aN int32
	var bk, am, dE, dF, dG, aO, dH, dI, bl, aP, aQ, bm, dJ, bn, bo, aR int32
	var K, L, dK, dL, dM, dN, bp, dO, N, dP, dQ, dR, dS, bq, br, bs int32
	var dT, aS, bt, dU, dV, bu, dW, aT, dX, W, bv, bw, dY, dZ, d0, bx int32
	var z, d1, d2, aU, aV, by, bz, bA, bB, X, bC, O, bD, d3, d4, P int32
	var bE, bF, bG, bH, Y, aW, r, bI, bJ, aX, d5, d6, c, k, bK, bL int32
	var aY, bM, bN, d7, d8, d9, an, bO, bP, bQ, bR, bS, ea, eb, ec, bT int32
	var bU, bV, f, ao, bW, ap, bX, Z, aZ, ed, Q, bY, bZ, g, ee, a0 int32
	var b0, b1, a1, b2, a2, R, a3, aq, ar, b3, ef, eg, b4, eh, ei, d int32
	var b5, b6, b7, b8, b9, ca, cb, ej, ek, el, em, e, a4, cc, en, cd int32
	var eo, ep, eq, er, aa, a5, ce, cf, es, cg, et, eu, ev, ew, ex, ch int32
	var ey, ci, ez, ab, cj, eA, ck, as, cl, cm, cn, co, ac, cp, cq, cr int32
	var cs, eB, eC, eD, eE, B, ct, cu, cv, cw, at, cx, cy, cz, cA, eF int32
	var eG, eH, eI, s, cB, au, cC, eJ, eK, a6, cD, cE, av, ad, a7, cF int32
	var cG, C, aw, cH, eL, eM, eN, cI, cJ, cK, cL, eO, eP, eQ, a8, cM int32
	var eR, eS, ax, cN, cO, cP, cQ, cR, l, ae, E, S, eT, eU, D, cS int32
	var cT, a9, eV, cU, af, eW, ba, cV, cW, eX, eY, eZ, e0, e1, cX, F int32
	var e2, T, cY, cZ, e3, e4, bb, c0, c1, e5, e6, ag, c2, ah, c3, c4 int32
	var v, w, x, y, U, V, bc, c5, c6, c7, c8, c9, bd, n, o, p int32
	var h, t, i, q, j, ay, da, db, dc, dd, de, df, dg, dh, di, be int32
	var az, aA, aB, aC, aD, dj, dk, G, H, I, J, dl, dm, dn, do, dp int32
	var dq, A, u, aE, dr, ds, aF, dt, du, ai, aG, e7, e8, e9, aH, dv int32
	var dw, aI, dx, dy, dz, aj, ak int32
	var fa int64
	_, _, _, _, _ = dG, ec, eQ, e1, e9
	dA = m.G0
	b = dA - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bf = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dB
	fa = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fa
	if l3 == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto h
	}
	if al == 0 {
		goto A
	}
	bg = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto B
	case 2:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 19793
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am + 29040
	dE = m.G16
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, am+106044, b+48)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI == 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dx {
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dy
	if dy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	dz = m.G1
	Fn780(m, dz+19766, 1036, dz+2244)
	a = m.M
	aj = 0
	ak = b
j:
	m.G0 = ak + 128
	return aj
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH == 0 {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dv {
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dw
	if dw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG + 19793
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG + 29040
	e7 = m.G16
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, aG+106044, b+80)
	a = m.M
	goto h
ap:
	ai = K + 2
	goto e
aq:
	ai = K + 3
	goto e
k:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dP = m.G26
	if N == dP {
		goto C
	}
	dQ = m.G14
	if N == dQ {
		goto C
	}
	dR = m.G5
	if N != dR {
		goto ar
	}
C:
	dS = m.G26
	bs = base.B2i32(N == dS)
as:
	if bs != 0 {
		goto at
	}
	dT = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[2])))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		A = aS
		u = b
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[2])))
	A = dV
	u = b
f:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+104))
	if aE == 0 {
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dr {
		goto o
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ds
	if ds != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+108))
	if aF == 0 {
		aj = A
		ak = u
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dt {
		aj = A
		ak = u
		goto j
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = du
	if du != 0 {
		aj = A
		ak = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aj = A
	ak = u
	goto j
D:
	bl = (2 - l2) & 3
	if bl == 0 {
		aR = l2
		goto au
	}
	aP = l2
	aQ = b + 104 + l2<<2
	bm = bl
av:
	dJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dJ == 0 {
		ai = aP
		goto e
	}
	bn = aP + 1
	bo = bm + -1
	if bo != 0 {
		aP = bn
		aQ = aQ + 4
		bm = bo
		goto av
	}
	aR = bn
au:
	if uint32(l2+1) < 3 {
		goto k
	}
	K = aR
	L = b + 104 + aR<<2
aw:
	dK = *(*int32)(unsafe.Add(a, uint32(L)))
	if dK == 0 {
		ai = K
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if dL != 0 {
		goto ax
	}
	ai = K + 1
	goto e
am:
	aO = 0
	dH = m.G1
	dI = Fn927(m, l3, bg, b+112, aO, b+104, l2, al, dH+19793, aO)
	a = m.M
	if dI < aO {
		goto h
	}
	goto D
A:
	if l2 != 2 {
		goto ao
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bj {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bj + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bk + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	goto k
B:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bi {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bi + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = 0
	dC = m.G1
	dD = Fn927(m, l3, bg, b+112, aL, b+104, l2, al, dC+19793, aL)
	a = m.M
	if dD < aL {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto D
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bh + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	goto B
ax:
	dM = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if dM == 0 {
		goto ap
	}
	dN = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if dN == 0 {
		goto aq
	}
	bp = K + 4
	if bp != 2 {
		K = bp
		L = L + 16
		goto aw
	}
	goto k
l:
	if J == 0 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dl {
		goto p
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dm
	if dm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if I == 0 {
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dn {
		goto q
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = do
	if do != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if G == 0 {
		A = H
		u = b
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dp {
		A = H
		u = b
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dq
	if dq != 0 {
		A = H
		u = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = H
	u = b
	goto f
E:
	dj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dj {
		G = az
		H = aA
		I = aC
		J = aD
		goto l
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk
	if dk != 0 {
		G = az
		H = aA
		I = aC
		J = aD
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	G = az
	H = aA
	I = aC
	J = aD
	goto l
a:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ay == 0 {
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < da {
		goto r
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = db
	if db != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	if dd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if j == 0 {
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto u
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	di = m.G1
	Fn780(m, di+19766, t, di+2244)
	a = m.M
	be = 0
	if o == be {
		G = n
		H = be
		I = p
		J = q
		goto l
	}
	az = n
	aA = be
	aB = o
	aC = p
	aD = q
	goto E
F:
	bd = 0
	n = c5
	o = bd
	p = bd
	h = c6
	t = c7
	i = c8
	q = bd
	j = c9
	goto a
c:
	bc = 0
	c5 = bc
	c6 = U
	c7 = V
	c8 = bc
	c9 = bc
	goto F
ar:
	bq = 0
	br = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if bq <= br {
		bs = br
		goto as
	}
	U = bq
	V = 1045
	goto c
at:
	bu = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	aT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	dX = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aT, dX)
	a = m.M
	if W == 0 {
		goto aC
	}
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bv {
		z = W
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bv + 1
	z = W
G:
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aD
	}
	X = z
	bC = b + 116
	O = 0
	bD = -2147483646
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d4
	P = Fn772(m, X, bC, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	if O == 0 {
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	Y = 1047
	aW = 0
	if P == aW {
		U = aW
		V = Y
		goto c
	}
	r = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if r == 0 {
		U = aW
		V = Y
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	d5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+112))
	c = m.T0[d6].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if c == aX {
		goto aF
	}
	k = m.Env.PySequence_List(m, r)
	a = m.M
	if k != 0 {
		goto aG
	}
	c5 = aX
	c6 = c
	c7 = Y
	c8 = r
	c9 = 0
	goto F
J:
	U = 0
	V = 1047
	goto c
aC:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aH
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bw, dZ)
	a = m.M
	if d0 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bx = Fn783(m, aT)
	a = m.M
	if bx == 0 {
		goto J
	}
	z = bx
	goto G
aD:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = by + 1
aI:
	bz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bz {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bz + 1
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	X = aU
	bC = b + 112
	O = aV
	bD = 3
	goto aE
aG:
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto L
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	bV = 0
	f = m.Env.PyList_New(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if f != 0 {
		goto aK
	}
	ao = 0
	n = ao
	o = c
	p = ao
	h = bV
	t = 1048
	i = ao
	q = k
	j = ao
	goto a
aF:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	aY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	if bM == 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto d
	}
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = Fn804(m, bN, d8)
	a = m.M
	if d9 != 0 {
		goto aL
	}
	U = 0
	V = Y
	goto c
d:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS + 29040
	ea = m.G34
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, bS+55209, b)
	a = m.M
	U = bR
	V = Y
	goto c
aL:
	an = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+88)) = bO
	if an == bO {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bP {
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bQ
	if bQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto d
aK:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	ap = 1051
	bX = m.Env.PyObject_Size(m, c)
	a = m.M
	if bX == -1 {
		goto N
	}
	Z = m.Env.PyLong_FromSsize_t(m, bX)
	a = m.M
	if Z == 0 {
		goto N
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	ed = m.G41
	Q = Fn772(m, ed, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	if Q == 0 {
		goto P
	}
	g = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if g == 0 {
		goto P
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ee)+112))
	if a0 == 0 {
		cI = aZ
		goto aM
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	if a1 != 0 {
		goto aN
	}
	b2 = 0
	C = b2
	aw = b2
aO:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto R
	}
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = Fn804(m, cH, eM)
	a = m.M
	if eN != 0 {
		goto aP
	}
	cI = C
aM:
	v = cI
	w = g
	x = ap
	y = 0
b:
	n = v
	o = c
	p = f
	h = w
	t = x
	i = 0
	q = k
	j = y
	goto a
N:
	c4 = 0
	v = c4
	w = bW
	x = ap
	y = c4
	goto b
P:
	c3 = 0
	v = aZ
	w = c3
	x = ap
	y = c3
	goto b
g:
	E = 1066
	S = 0
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[6])))
	D = m.Env.PyUnicode_Join(m, eU, f)
	a = m.M
	if D != 0 {
		goto aQ
	}
	cS = 0
	n = l
	o = c
	p = f
	h = cS
	t = E
	i = S
	q = k
	j = cS
	goto a
S:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	l = cP
	ae = cQ
	goto g
R:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto T
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	if C != 0 {
		goto aR
	}
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cL + 20368
	eO = m.G43
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, cL+10539, b+16)
	a = m.M
	a8 = 0
	v = a8
	w = a8
	x = 1065
	y = a8
	goto b
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aN:
	a2 = 0
	R = a2
	a3 = a2
	aq = a1
	ar = a2
aS:
	b3 = m.G5
	if aq == b3 {
		d = b3
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eg = m.G27
	if ef == eg {
		d = aq
		goto w
	}
	b4 = 0
	eh = Fn1066(m, b+124)
	a = m.M
	if b4 <= eh {
		goto aT
	}
	v = R
	w = g
	x = ap
	y = b4
	goto b
U:
	v = d
	w = g
	x = 1063
	y = a4
	goto b
aU:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		l = d
		ae = ac
		goto g
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG == 0 {
		cP = d
		cQ = ac
		cR = g
		goto S
	}
	l = d
	ae = ac
	goto g
w:
	if R == 0 {
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+52))
	ca = *(*int32)(unsafe.Add(a, uint32(b8)+56))
	if ca == b7 {
		goto V
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if cb == 0 {
		goto V
	}
	ej = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	e = ej
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	a4 = 0
	if e != 0 {
		goto aV
	}
	v = d
	w = g
	x = 1052
	y = a4
	goto b
aT:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d = ei
	goto w
V:
	if b9 == 0 {
		goto aW
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	if ek != 0 {
		el = Fn1067(m, c, d)
		a = m.M
		e = el
		goto W
	}
aW:
	em = Fn1068(m, c, d)
	a = m.M
	e = em
	goto W
aV:
	cc = 1
	en = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[7])))
	if e == cd {
		as = cc
		goto y
	}
	eo = m.G5
	if e == eo {
		goto X
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eq = m.G33
	if ep != eq {
		goto aX
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if er != 1 {
		goto X
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = aa & 32
	ce = int32(uint32(aa)>>2) & 7
	if ce == 1 {
		goto aY
	}
	if ce != 2 {
		goto aZ
	}
	if a5 == 0 {
		goto a0
	}
	if aa&64 != 0 {
		goto a1
	}
	cf = 28
a2:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(e+cf))))
	ab = es
m:
	if ab == 92 {
		as = cc
		goto y
	}
X:
	as = 0
y:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	if as == cn {
		goto a3
	}
	co = 1
	if a3 != 0 {
		ac = co
		goto Z
	}
	av = co
	ad = ar
z:
	a7 = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	if a7 == 0 {
		C = d
		aw = ad
		goto aO
	}
	R = d
	a3 = av
	aq = a7
	ar = ad
	goto aS
aX:
	cj = 0
	eA = m.Env.PyObject_RichCompare(m, e, cd, int32(2))
	a = m.M
	ck = Fn963(m, eA)
	a = m.M
	if cj <= ck {
		as = ck
		goto y
	}
	n = d
	o = c
	p = f
	h = g
	t = 1052
	i = cj
	q = k
	j = 0
	goto a
aZ:
	if a5 == 0 {
		goto a4
	}
	if aa&64 != 0 {
		goto a5
	}
	ch = 28
a6:
	ci = e + ch
a7:
	ez = *(*int32)(unsafe.Add(a, uint32(ci)))
	ab = ez
	goto m
a0:
	ew = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ew))))
	ab = ex
	goto m
aY:
	if a5 == 0 {
		goto a8
	}
	if aa&64 != 0 {
		goto a9
	}
	cg = 28
ba:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(e+cg))))
	ab = et
	goto m
a1:
	cf = 20
	goto a2
a8:
	eu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	ab = ev
	goto m
a9:
	cg = 20
	goto ba
a4:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ci = ey
	goto a7
a5:
	ch = 20
	goto a6
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+52))
	cz = *(*int32)(unsafe.Add(a, uint32(cx)+56))
	if cz == 0 {
		goto ab
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if cA == 0 {
		goto ab
	}
	eF = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	s = eF
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if s == 0 {
		goto U
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cB <= au {
		goto ad
	}
	if au <= cB>>1 {
		goto ad
	}
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cC + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au + 1
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(eJ+au<<2))) = s
bc:
	a6 = 0
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		av = a6
		ad = at
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		av = a6
		ad = at
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	av = a6
	ad = at
	goto z
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	if cr == 0 {
		goto ae
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs == 0 {
		goto ae
	}
	eB = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	B = eB
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if B != 0 {
		goto bd
	}
	v = d
	w = g
	x = 1061
	y = a4
	goto b
a3:
	if a3 != 0 {
		at = ar
		goto aa
	}
	ac = ar
	goto Z
ae:
	if cq == 0 {
		goto be
	}
	eC = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if eC != 0 {
		eD = Fn1067(m, c, d)
		a = m.M
		B = eD
		goto af
	}
be:
	eE = Fn1068(m, c, d)
	a = m.M
	B = eE
	goto af
bd:
	ct = 0
	cu = m.Env.PySequence_Contains(m, dO, B)
	a = m.M
	if !(ct <= cu) {
		n = d
		o = c
		p = f
		h = g
		t = 1061
		i = ct
		q = k
		j = 0
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if cu == 1 {
		goto aU
	}
	at = ac
	goto aa
ab:
	if cy == 0 {
		goto bf
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	if eG != 0 {
		eH = Fn1067(m, c, d)
		a = m.M
		s = eH
		goto ac
	}
bf:
	eI = Fn1068(m, c, d)
	a = m.M
	s = eI
	goto ac
ad:
	eK = m.Env.PyList_Append(m, f, s)
	a = m.M
	if eK == -1 {
		goto U
	}
	goto bc
aR:
	cM = 0
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[5])))
	ax = Fn1043(m, C, eS, 1, cM)
	a = m.M
	if ax == 0 {
		v = C
		w = cM
		x = 1065
		y = 0
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(cN <= 1073741823) {
		l = ax
		ae = aw
		goto g
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		l = ax
		ae = aw
		goto g
	}
	cP = ax
	cQ = aw
	cR = C
	goto S
aQ:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cT)+56))
	if a9 == 0 {
		goto ah
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if eV == 0 {
		goto ah
	}
	cU = m.G5
	af = m.Env.PySlice_New(m, l, cU, cU)
	a = m.M
	if af == 0 {
		goto ai
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ba = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cV {
		goto aj
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cW
	if cW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	if ba == 0 {
		n = l
		o = c
		p = f
		h = D
		t = E
		i = S
		q = k
		j = 0
		goto a
	}
	F = m.Env.PyList_New(m, int32(1))
	a = m.M
	if F != 0 {
		goto bg
	}
	n = l
	o = c
	p = f
	h = D
	t = E
	i = S
	q = k
	j = 0
	goto a
ai:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	v = l
	w = D
	x = E
	y = cX
	goto b
ah:
	eX = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eX
	eY = m.G1
	eZ = m.G16
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, eY+71107, b+32)
	a = m.M
	goto ai
bg:
	e2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(e2))) = ba
	T = m.Env.PyNumber_Add(m, F, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	if T == 0 {
		n = l
		o = c
		p = f
		h = D
		t = E
		i = S
		q = k
		j = F
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cY {
		goto ak
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cZ
	if cZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[6])))
	bb = m.Env.PyUnicode_Join(m, e4, T)
	a = m.M
	if bb == 0 {
		n = l
		o = c
		p = f
		h = D
		t = E
		i = S
		q = k
		j = 0
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto al
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c1
	if c1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	e5 = m.G14
	e6 = m.G26
	if ae != 0 {
		goto bh
	}
	ag = e5
bi:
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c2 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	ah = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ah == 0 {
		n = l
		o = c
		p = f
		h = D
		t = E
		i = S
		q = k
		j = bb
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	az = l
	aA = ah
	aB = c
	aC = f
	aD = k
	goto E
bh:
	ag = e6
	goto bi
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, bm, bn, ac, G, bo, bp, bq, br, H, ad, bs, bt, ae, bu, I int32
	var af, bv, bw, n, o, ag, bx, by, ah, ai, aj, ak, v, bz, al, am int32
	var an, bA, bB, ao, ap, bC, bD, r, s, d, f, h, c, bE, bF, aq int32
	var bG, J, ar, K, as, L, at, N, au, av, bH, bI, bJ, aw, ax, ay int32
	var az, bK, w, O, aA, bL, aB, bM, P, aC, bN, bO, aD, x, aE, aF int32
	var y, aG, z, aH, aI, aJ, Q, aK, aL, aM, bP, bQ, p, R, aN, aO int32
	var aP, bR, bS, bT, bU, bV, bW, bX, bY, aQ, aR, bZ, q, g, aS, aT int32
	var b0, aU, b1, b2, b3, S, A, T, aV, b4, aW, B, aX, aY, b5, e int32
	var aZ, b6, b7, b8, b9, t, U, a0, a1, ca, a2, cb, cc, cd, ce, cf int32
	var a3, cg, a4, ch, u, a5, ci, a6, a7, a8, a9, C, V, ba, cj, bb int32
	var W, bc, ck, bd, D, be, bf, bg, X, Y, Z, aa, ab, bh, i, j int32
	var k, l, E, cl, bi, F, bj int32
	var cm, cn, bk, bl int64
	var co float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bm {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		bj = 0
	}
D:
	return bj
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3072(m, l0)
	a = m.M
	bj = F
	goto D
a:
	Fn3045(m, i)
	a = m.M
	Fn3045(m, l)
	a = m.M
	Fn3045(m, k)
	a = m.M
	E = 0
	Fn3045(m, E)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cl == E {
		F = E
		goto d
	}
	bi = m.G1
	Fn3168(m)
	a = m.M
	Fn3061(m, bi+19880, j, bi+1860)
	a = m.M
	F = E
	goto d
h:
	bh = 0
	i = bh
	j = aa
	k = ab
	l = bh
	goto a
i:
	i = X
	j = Y
	k = 0
	l = Z
	goto a
o:
	X = c
	Y = 110
	Z = d
	goto i
p:
	i = g
	j = bg
	k = 0
	l = d
	goto a
e:
	C = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if C != 0 {
		goto E
	}
	bg = 117
	goto p
q:
	aa = 119
	ab = 0
	goto h
r:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		F = a7
		goto d
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	F = a9
	goto d
b:
	h = r
	c = s
F:
	if f != 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bE != bF {
		goto H
	}
	if aq <= h {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bG+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if ar < 1073741824 {
		L = J
		at = ar
		goto s
	}
	N = J
t:
	y = h + 1
	aG = N
I:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	if z == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G27
	bQ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[8])))
	if aM != bP {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R&1 == 0 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		g = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aN + 1
	g = p
v:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b0 == 0 {
		goto M
	}
	aU = 112
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[9])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = m.Env.PyNumber_Add(m, b2, b3)
	a = m.M
	if S == 0 {
		bg = aU
		goto p
	}
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto N
	}
	i = g
	j = aU
	k = S
	l = d
	goto a
O:
	X = ap
	Y = 117
	Z = ao
	goto i
C:
	if l2 == 0 {
		goto q
	}
	goto r
B:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 == 0 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = bD
	s = ap
	d = ao
	f = bC
	goto b
A:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto P
	}
	X = an
	Y = 112
	Z = am
	goto i
z:
	bn = m.G5
	if l2 == bn {
		goto Q
	}
	ac = 107
	G = 0
	if l2 == G {
		aa = ac
		ab = G
		goto h
	}
	bo = m.G1
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.Env.PyErr_SetString(m, bq, bo+38697)
	a = m.M
	aa = ac
	ab = G
	goto h
Q:
	br = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[10])))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		ae = H
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[10])))
	ae = bt
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bu = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[10])))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		n = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[10])))
	n = bw
S:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = m.G11
	if ag == bx {
		goto T
	}
	by = m.G13
	if ag != by {
		goto U
	}
T:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah <= 1073741823 {
		goto V
	}
	r = 0
	s = n
	d = o
	f = 0
	goto b
U:
	aj = 110
	ak = 0
	v = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if v != 0 {
		goto W
	}
	i = n
	j = aj
	k = ak
	l = 0
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	ai = 0
	r = ai
	s = n
	d = o
	f = ai
	goto b
W:
	bz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	if al == 0 {
		i = n
		j = aj
		k = ak
		l = v
		goto a
	}
	r = -1
	s = n
	d = v
	f = al
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = bA
	s = an
	d = am
	f = bB
	goto b
f:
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
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bK == 0 {
		goto r
	}
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if w == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		aB = O
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = bL
X:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aB
	bM = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[9])))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		aD = P
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[9])))
	aD = bO
Y:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aD
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return w
G:
	au = m.T0[f].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if au != 0 {
		y = h
		aG = au
		goto I
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto f
	}
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn3083(m, av, bI)
	a = m.M
	if bJ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
	N = L
	goto t
H:
	if aq <= h {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		N = K
		goto t
	}
	L = K
	at = as
	goto s
c:
	if q == 0 {
		goto o
	}
	g = q
	goto v
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aa
	}
	aR = aQ
ab:
	bZ = m.Env.PyLong_FromLong(m, aR+1)
	a = m.M
	q = bZ
	goto c
K:
	bW = m.G25
	if aM != bW {
		goto ac
	}
	co = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bX = m.Env.PyFloat_FromDouble(m, base.F64_add(co, float64(1)))
	a = m.M
	q = bX
	goto c
L:
	aO = R & 2
	aP = int32(uint32(R) >> 3)
	if aP == 1 {
		goto Z
	}
	if aP != 2 {
		goto ad
	}
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bk = cm<<30 | cn
	if aO != 0 {
		goto ae
	}
	bl = bk
af:
	bR = m.Env.PyLong_FromLongLong(m, bl+1)
	a = m.M
	q = bR
	goto c
ad:
	bS = m.G27
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	q = bV
	goto c
ae:
	bl = 0 - bk
	goto af
ac:
	bY = m.Env.PyNumber_Add(m, c, p)
	a = m.M
	q = bY
	goto c
aa:
	aR = 0 - aQ
	goto ab
M:
	b5 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[9])))
	if e == aZ {
		goto l
	}
	b6 = m.G5
	if e == b6 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b8 = m.G33
	if b7 != b8 {
		goto ag
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b9 != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = t & 32
	a0 = int32(uint32(t)>>2) & 7
	if a0 == 1 {
		goto ah
	}
	if a0 != 2 {
		goto ai
	}
	if U == 0 {
		goto aj
	}
	if t&64 != 0 {
		goto ak
	}
	a1 = 28
al:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(e+a1))))
	u = ca
g:
	if u == 92 {
		goto l
	}
	goto e
N:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		aW = T
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = b4
am:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return A
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	h = y
	c = g
	goto F
ag:
	a5 = 0
	ci = m.Env.PyObject_RichCompare(m, e, aZ, int32(2))
	a = m.M
	a6 = Fn3167(m, ci)
	a = m.M
	if a5 <= a6 {
		goto an
	}
	i = g
	j = 114
	k = a5
	l = d
	goto a
ai:
	if U == 0 {
		goto ao
	}
	if t&64 != 0 {
		goto ap
	}
	a3 = 28
aq:
	a4 = e + a3
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(a4)))
	u = ch
	goto g
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	u = cf
	goto g
ah:
	if U == 0 {
		goto as
	}
	if t&64 != 0 {
		goto at
	}
	a2 = 28
au:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e+a2))))
	u = cb
	goto g
ak:
	a1 = 20
	goto al
as:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	u = cd
	goto g
at:
	a2 = 20
	goto au
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a4 = cg
	goto ar
ap:
	a3 = 20
	goto aq
an:
	if a6 == 0 {
		goto e
	}
	goto l
E:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ba {
		bb = V
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ba + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = cj
av:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bb
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bc {
		bd = W
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bc + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = ck
aw:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return C
}
func Fn3697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dD, b, dE, aL, aM, ba, dF, dG, G, ag, dH, dI, dJ, ah, bb int32
	var o, ai, e, aj, dK, dL, dM, bc, bd, be, dN, bf, dO, bg, dP, dQ int32
	var d, ak, al, dR, bh, dS, dT, dU, bi, dV, dW, bj, dX, bk, bl, bm int32
	var bn, H, bo, bp, dY, dZ, aN, aO, bq, br, d0, am, an, aP, aQ, V int32
	var I, bs, bt, p, bu, bv, bw, f, q, r, h, c, bx, d1, aR, by int32
	var bz, bA, N, bB, bC, d2, bD, d3, bE, d4, d5, J, bF, bG, bH, aS int32
	var bI, d6, aT, d7, W, bJ, bK, d8, d9, ea, bL, g, bM, eb, aU, ec int32
	var X, bN, bO, ed, ee, ef, bP, ao, Y, K, eg, bQ, eh, ei, ej, ek int32
	var ap, aV, bR, bS, bT, bU, Z, bV, bW, bX, bY, el, aq, bZ, b0, b1 int32
	var b2, b3, b4, aW, i, em, en, eo, ep, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, eq, aX, er, aa, cf, cg, es, et, eu, ch, j, ev, ew int32
	var aY, aZ, ci, cj, ck, cl, ab, O, cm, cn, co, ex, cp, cq, cr, cs int32
	var a0, k, ey, ez, eA, eB, ct, cu, cv, cw, eC, cx, eD, cy, eE, eF int32
	var ar, cz, cA, a1, a2, cB, eG, cC, eH, eI, cD, eJ, cE, eK, eL, l int32
	var cF, eM, a3, eN, ac, cG, cH, eO, eP, eQ, cI, n, eR, eS, a4, a5 int32
	var cJ, cK, cL, cM, P, L, cN, cO, eT, ad, cP, eU, cQ, cR, a6, cS int32
	var cT, cU, cV, s, cW, cX, cY, cZ, as, c0, eV, eW, a7, c1, c2, c3 int32
	var c4, c5, c6, c7, t, u, v, w, x, c8, c9, da, db, dc, dd, at int32
	var au, av, aw, ax, ay, az, aA, de, df, aB, aC, Q, R, y, z, S int32
	var T, ae, U, A, aD, dg, dh, aE, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, eX, aF, a8, aG, aH, aI, aJ, dr, B, C, D, E, F, ds, dt int32
	var du, dv, dw, dx, dy, dz, aK, dA, dB, dC, af int32
	var eY int64
	_, _, _ = dJ, dM, dU
	a9 = 0
	dD = m.G0
	b = dD - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	dE = m.G1
	eY = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	if l3 == a9 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto b
	}
	if aL == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 27936
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj + 106664
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, aj+106044, b+16)
	a = m.M
b:
	dC = m.G1
	Fn3552(m, dC+27917, 458, dC+3459)
	a = m.M
	af = 0
f:
	m.G0 = b + 112
	return af
c:
	if B == 0 {
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ds {
		goto i
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dt
	if dt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if D == 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto j
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	if dv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if E == 0 {
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dw {
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dx
	if dx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if F == 0 {
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dy {
		goto l
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dz
	if dz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK == 0 {
		af = C
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dA {
		af = C
		goto f
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dB
	if dB != 0 {
		af = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	af = C
	goto f
D:
	if 1073741823 < a8 {
		B = aF
		C = aG
		D = aH
		E = aI
		F = aJ
		goto c
	}
	dr = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		B = aF
		C = aG
		D = aH
		E = aI
		F = aJ
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	B = aF
	C = aG
	D = aH
	E = aI
	F = aJ
	goto c
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		goto o
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if z == 0 {
		goto p
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dm {
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dn
	if dn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < do {
		goto q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	if dp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	dq = m.G1
	Fn3552(m, dq+27917, ae, dq+3459)
	a = m.M
	if e != 0 {
		goto ai
	}
	B = R
	C = 0
	D = S
	E = T
	F = U
	goto c
g:
	Q = 0
	R = aB
	y = Q
	z = Q
	S = Q
	T = Q
	ae = aC
	U = Q
	A = Q
	goto d
aj:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	dN = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[12])))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bg == be {
		goto ak
	}
	dP = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, o, bf)
	a = m.M
	d = dP
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	ak = 460
	al = 0
	if d == al {
		aB = al
		aC = ak
		goto g
	}
	dR = m.G5
	if d != dR {
		goto am
	}
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 21148
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, bh+106304, b)
	a = m.M
	aB = al
	aC = ak
	goto g
an:
	if G == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
r:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	e = m.Env.PyList_New(m, ai)
	a = m.M
	if e != 0 {
		goto aj
	}
	aB = ai
	aC = 459
	goto g
B:
	if l2 != 1 {
		goto ah
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	o = ah
	goto r
C:
	dF = m.G1
	dG = Fn3650(m, l3, l1+l2<<2, b+80, b+76, l2, aL, dF+27936)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dG < 0 {
		goto an
	}
	if l2 != 0 {
		o = G
		goto r
	}
	if G != 0 {
		o = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + 27936
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag + 106664
	dH = m.G16
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ag+106044, b+48)
	a = m.M
	goto b
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ba {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ba + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	goto C
ak:
	dQ = m.Env.PyObject_GetAttr(m, o, bf)
	a = m.M
	d = dQ
	goto al
am:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dV = m.G9
	dW = m.G1
	if bi == dV {
		goto aq
	}
	bj = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[13])))
	dX = m.G10
	if bi != dX {
		goto ar
	}
aq:
	bk = m.Env.PyDict_Size(m, d)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl <= 1073741823 {
		goto as
	}
	aP = bk
	aQ = 1
	V = d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	I = 0
	if V == I {
		R = al
		y = I
		z = I
		S = I
		T = I
		ae = ak
		U = I
		A = I
		goto d
	}
	bs = aP
	bt = aQ
	p = V
at:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bw = b + 84
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	q = f
	r = f
	h = f
	c = f
au:
	bx = 0
	d1 = Fn3677(m, p, bs, b+108, b+100, b+104, bt)
	a = m.M
	switch d1 + 1 {
	case 0:
		at = q
		au = bx
		av = bx
		aw = r
		ax = h
		ay = 460
		az = c
		aA = f
		goto av
	case 1:
		goto aw
	default:
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == bA {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	d2 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[14])))
	d3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bE == 0 {
		goto ax
	}
	d4 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, N, bD)
	a = m.M
	J = d4
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if J != 0 {
		goto az
	}
	bF = 0
	c8 = bF
	c9 = bF
	da = h
	db = 461
	dc = c
	dd = f
aA:
	at = aR
	au = c8
	av = c9
	aw = N
	ax = da
	ay = db
	az = dc
	aA = dd
av:
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		R = at
		y = au
		z = av
		S = aw
		T = ax
		ae = ay
		U = az
		A = aA
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = df
	if df != 0 {
		R = at
		y = au
		z = av
		S = aw
		T = ax
		ae = ay
		U = az
		A = aA
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	R = at
	y = au
	z = av
	S = aw
	T = ax
	ae = ay
	U = az
	A = aA
	goto d
G:
	bs = 0
	bt = bn
	p = H
	goto at
ar:
	if bj == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bn = 0
	H = m.Env.PyObject_VectorcallMethod(m, bj, b+80, int32(-2147483647), bn)
	a = m.M
	if H != 0 {
		goto aC
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	aB = bo
	aC = ak
	goto g
as:
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + bm
	aP = bk
	aQ = bm
	V = d
	goto E
h:
	aP = am
	aQ = 0
	V = an
	goto E
aB:
	d0 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	am = 0
	an = d0
	goto h
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dY = m.G13
	if bp == dY {
		goto G
	}
	dZ = m.G11
	if bp == dZ {
		goto G
	}
	aN = m.Env.PyObject_GetIter(m, H)
	a = m.M
	aO = 0
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		am = aO
		an = aN
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		am = aO
		an = aN
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	am = aO
	an = aN
	goto h
a:
	c8 = t
	c9 = u
	da = J
	db = v
	dc = w
	dd = x
	goto aA
H:
	c7 = 0
	t = c7
	u = c7
	v = c5
	w = c
	x = c6
	goto a
I:
	c5 = 462
	c6 = f
	goto H
J:
	t = g
	u = 0
	v = 462
	w = c
	x = f
	goto a
u:
	c4 = 0
	t = aW
	u = c4
	v = Y
	w = c
	x = c4
	goto a
aD:
	c3 = 0
	t = aW
	u = c3
	v = 467
	w = l
	x = c3
	goto a
e:
	cF = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[15])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[16])))
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a3, eN)
	a = m.M
	if ac == 0 {
		goto aE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		n = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG + 1
	n = ac
K:
	eR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eS = m.G32
	if eR == eS {
		goto aF
	}
	P = n
	L = 0
	cN = -2147483648
	cO = b + 80 | 4
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	eT = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	if ad != 0 {
		goto aH
	}
	cX = P
	cY = L
aI:
	t = cX
	u = 0
	v = 467
	w = l
	x = cY
	goto a
L:
	eG = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < cC {
		goto aJ
	}
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(eH))) = cC + 1
aJ:
	eI = m.G5
	if c == 0 {
		l = eI
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	eJ = m.G5
	if 1073741823 < cD {
		l = eJ
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	eK = m.G5
	if cE != 0 {
		l = eK
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	eL = m.G5
	l = eL
	goto e
v:
	cB = 0
	t = cB
	u = a1
	v = a2
	w = c
	x = cB
	goto a
M:
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if cb != 0 {
		goto L
	}
	ce = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[15])))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[18])))
	er = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eq, aX, er)
	a = m.M
	if aa == 0 {
		goto aK
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		j = aa
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf + 1
	j = aa
O:
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ew = m.G32
	if ev == ew {
		goto aL
	}
	ab = j
	O = 0
	cm = -2147483647
	cn = bw
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	co = 0
	ex = Fn3548(m, ab, cn, cm, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ex
	if O == co {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cp {
		goto w
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	if cq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto P
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	a0 = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == a0 {
		a1 = a0
		a2 = Y
		goto v
	}
	ey = m.G26
	if k == ey {
		goto Q
	}
	ez = m.G14
	if k == ez {
		goto Q
	}
	eA = m.G5
	if k != eA {
		goto aN
	}
Q:
	eB = m.G26
	cu = base.B2i32(k == eB)
aO:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto R
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if cu != 0 {
		goto L
	}
	eC = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[19])))
	eD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cy == 0 {
		goto aP
	}
	eE = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, o, cx)
	a = m.M
	ar = eE
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar != 0 {
		goto aR
	}
	a1 = a0
	a2 = 465
	goto v
aw:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b9 <= 1073741823 {
		goto aS
	}
	B = q
	C = e
	D = r
	E = h
	F = c
	goto c
ax:
	d5 = m.Env.PyObject_GetAttr(m, N, bD)
	a = m.M
	J = d5
	goto ay
az:
	if h == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	bI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[15])))
	aT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[20])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aT, d7)
	a = m.M
	if W == aS {
		goto aT
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bJ {
		g = W
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ + 1
	g = W
T:
	bM = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[15])))
	aU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[21])))
	ec = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aU, ec)
	a = m.M
	if X == 0 {
		goto aU
	}
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bN {
		ao = X
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bN + 1
	ao = X
U:
	Y = 462
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K == 0 {
		t = g
		u = ao
		v = Y
		w = c
		x = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ao
	eg = m.G9
	bQ = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bQ {
		goto aV
	}
	eh = m.G9
	*(*int32)(unsafe.Add(a, uint32(eh))) = bQ + 1
aV:
	ei = m.G9
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ek = m.G32
	if ej == ek {
		goto aW
	}
	Z = g
	bV = 0
	bW = -2147483646
	bX = bw
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bY = 0
	el = Fn3548(m, Z, bX, bW, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = el
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == bY {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto V
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if b2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	aW = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i == aW {
		goto u
	}
	em = m.G26
	if i == em {
		goto X
	}
	en = m.G14
	if i == en {
		goto X
	}
	eo = m.G5
	if i != eo {
		goto aY
	}
X:
	ep = m.G26
	cb = base.B2i32(i == ep)
	goto M
aT:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aZ
	}
	d8 = m.G20
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bK, d9)
	a = m.M
	if ea == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bL = Fn3555(m, aT)
	a = m.M
	if bL == 0 {
		goto I
	}
	g = bL
	goto T
aU:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto a0
	}
	ed = m.G20
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bO, ee)
	a = m.M
	if ef == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bP = Fn3555(m, aU)
	a = m.M
	if bP == 0 {
		goto J
	}
	ao = bP
	goto U
aW:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bR + 1
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bS + 1
a2:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto Y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	Z = aV
	bV = ap
	bW = 3
	bX = b + 80
	goto aX
aY:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if b5 <= b6 {
		cb = b6
		goto M
	}
	a1 = b5
	a2 = Y
	goto v
aS:
	ca = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	aF = q
	a8 = ca
	aG = e
	aH = r
	aI = h
	aJ = c
	goto D
aK:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a3
	}
	es = m.G20
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, cg, et)
	a = m.M
	if eu == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	ch = Fn3555(m, aX)
	a = m.M
	if ch == 0 {
		goto u
	}
	j = ch
	goto O
aL:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ci + 1
a4:
	cj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cj {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cj + 1
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	ab = aY
	O = aZ
	cm = 2
	cn = b + 80
	goto aM
aN:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto aO
	}
	c5 = Y
	c6 = 0
	goto H
aP:
	eF = m.Env.PyObject_GetAttr(m, o, cx)
	a = m.M
	ar = eF
	goto aQ
aR:
	if c == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l = ar
	goto e
aa:
	goto aD
aE:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto a6
	}
	eO = m.G20
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, cH, eP)
	a = m.M
	if eQ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cI = Fn3555(m, a3)
	a = m.M
	if cI == 0 {
		goto aa
	}
	n = cI
	goto K
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cJ + 1
a7:
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cK + 1
a8:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	P = a4
	L = a5
	cN = 1
	cO = b + 80
	goto aG
a9:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cZ <= as {
		goto ac
	}
	if as <= cZ>>1 {
		goto ac
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as + 1
	eV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(eV+as<<2))) = s
bb:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c1 {
		goto ad
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	if c2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	q = aR
	r = N
	h = J
	c = l
	goto au
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP + 1
bc:
	eU = m.Env.PyObject_Vectorcall(m, P, cO, cN, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	if L == 0 {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s != 0 {
		goto a9
	}
	cW = 0
	cX = cW
	cY = cW
	goto aI
ac:
	eW = m.Env.PyList_Append(m, e, s)
	a = m.M
	if eW != -1 {
		goto bb
	}
	a7 = 0
	t = a7
	u = a7
	v = 466
	w = l
	x = a7
	goto a
ai:
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = R
	a8 = eX
	aG = 0
	aH = S
	aI = T
	aJ = U
	goto D
}
func Fn5002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dk, b, aF, dl, aG, aY, dm, dn, d, c, aZ, aH, am, a0, do, dp int32
	var dq, dr, ds, a1, a2, aI, dt, du, dv, dw, a3, a4, dx, dy, dz, a5 int32
	var dA, a6, dB, dC, g, a7, dD, aJ, dE, V, a8, a9, dF, dG, dH, ba int32
	var n, dI, bb, dJ, bc, dK, dL, o, an, bd, be, bf, dM, aK, dN, W int32
	var bg, bh, dO, dP, dQ, bi, ao, dR, dS, dT, p, dU, bj, dV, bk, dW int32
	var dX, A, bl, bm, bn, dY, ap, bo, bp, bq, br, bs, bt, aq, bu, dZ int32
	var aL, d0, X, bv, bw, bx, d1, d2, d3, aM, d4, aN, Y, by, d5, bz int32
	var d6, bA, d7, d8, h, bB, bC, bD, d9, ea, k, bE, aO, bF, bG, bH int32
	var eb, ec, ed, ee, bI, bJ, bK, bL, bM, ef, bN, eg, aP, eh, Z, bO int32
	var bP, ei, ej, ek, bQ, el, aQ, em, aa, bR, bS, en, eo, ep, bT, l int32
	var eq, bU, er, bV, es, et, B, bW, eu, ev, aR, aS, bX, bY, bZ, b0 int32
	var ab, b1, C, b2, b3, i, b4, b5, b6, b7, b8, b9, ca, cb, ew, cc int32
	var ex, cd, ey, ez, q, eA, ce, eB, cf, eC, eD, j, cg, ch, eE, eF int32
	var eG, eH, ci, cj, ck, cl, cm, D, cn, eI, eJ, s, co, eK, t, cp int32
	var aT, ar, cq, cr, eL, eM, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var r, eN, eO, aU, aV, cC, cD, cE, cF, cG, cH, u, E, eP, v, cI int32
	var aW, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, as, eQ, at, eR, cS, eS int32
	var eT, ac, ad, ae, af, F, G, H, I, J, aX, cT, cU, K, L, N int32
	var O, P, ag, ah, ai, aj, ak, cV, cW, Q, R, S, T, au, av, aw int32
	var ax, cX, cY, w, x, y, cZ, c0, e, f, c1, U, z, c2, c3, ay int32
	var c4, c5, az, c6, c7, aA, c8, c9, aB, da, db, aC, dc, dd, aD, de int32
	var df, aE, dg, dh, di, al int32
	var dj, eU, eV int64
	_, _, _ = ds, dw, dT
	dk = m.G0
	b = dk - 112
	m.G0 = b
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	aF = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dl
	eU = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	if l3 == 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto b
	}
	if aG == 0 {
		goto z
	}
	if l2 != 0 {
		goto A
	}
	aY = 0
	dm = m.G1
	dn = Fn4926(m, l3, l1+l2<<2, b+80, b+64, aY, aG, dm+75708)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dn < aY {
		goto af
	}
	if d != 0 {
		goto ag
	}
	am = b + 80
k:
	a0 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0 + 75708
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dp
	dq = m.G16
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, a0+96156, b+48)
	a = m.M
af:
	if d == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC == 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aD == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < de {
		goto m
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dg {
		goto n
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dh
	if dh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	di = m.G1
	Fn4659(m, di+75681, 925, di+1823)
	a = m.M
	al = 0
f:
	m.G0 = b + 112
	return al
g:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		al = z
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < da {
		al = z
		goto f
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = db
	if db != 0 {
		al = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	al = z
	goto f
a:
	c1 = m.G1
	Fn4659(m, c1+75681, f, c1+1823)
	a = m.M
	U = e
	z = 0
	goto g
h:
	if x == 0 {
		e = w
		f = y
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		e = w
		f = y
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		e = w
		f = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = w
	f = y
	goto a
C:
	cX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cX {
		w = au
		x = av
		y = aw
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cY
	if cY != 0 {
		w = au
		x = av
		y = aw
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	w = au
	x = av
	y = aw
	goto h
c:
	if T == 0 {
		w = Q
		x = R
		y = S
		goto h
	}
	au = Q
	av = R
	aw = S
	ax = T
	goto C
r:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		Q = ag
		R = ai
		S = aj
		T = ak
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		Q = ag
		R = ai
		S = aj
		T = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = ag
	R = ai
	S = aj
	T = ak
	goto c
d:
	if L == 0 {
		Q = K
		R = N
		S = O
		T = P
		goto c
	}
	ag = K
	ah = L
	ai = N
	aj = O
	ak = P
	goto r
i:
	aX = 0
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cT {
		K = F
		L = G
		N = aX
		O = I
		P = J
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	if cU != 0 {
		K = F
		L = G
		N = aX
		O = I
		P = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	K = F
	L = G
	N = aX
	O = I
	P = J
	goto d
e:
	F = ac
	G = ad
	H = ae
	I = af
	J = 0
	goto i
D:
	ac = c
	ad = 0
	ae = g
	af = 929
	goto e
j:
	bu = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[26])))
	aL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[27])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aL, d0)
	a = m.M
	if X == 0 {
		goto ah
	}
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	if bv < 1073741824 {
		goto ai
	}
	if c == X {
		goto s
	}
	D = c
t:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
aj:
	eI = m.G14
	eJ = m.G26
	if aq != 0 {
		goto ak
	}
	s = eI
al:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = co + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	eK = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[28])))
	if t != 0 {
		goto an
	}
	cA = d
	cB = s
ao:
	K = D
	L = cA
	N = cB
	O = 937
	P = 0
	goto d
u:
	dU = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[29])))
	dV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bk == 0 {
		goto ap
	}
	dW = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, p, bj)
	a = m.M
	A = dW
aq:
	if A == 0 {
		F = c
		G = p
		H = g
		I = an
		J = o
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bn = m.Env.PyObject_IsInstance(m, g, o)
	a = m.M
	if bn != 0 {
		ap = bn
		goto ar
	}
	dY = m.Env.PyObject_IsInstance(m, g, A)
	a = m.M
	ap = dY
ar:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		aq = ap
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		aq = ap
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aq = ap
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao + 75708
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao + 29040
	dR = m.G16
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, ao+106044, b+16)
	a = m.M
	goto b
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
at:
	a4 = 0
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+87)))
	if dy&16 == a4 {
		aq = a4
		goto j
	}
	dz = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[30])))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if a6 == 0 {
		goto au
	}
	dB = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	g = dB
av:
	if g != 0 {
		goto aw
	}
	e = c
	f = 929
	goto a
z:
	if l2 != 0 {
		goto A
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 75708
	dt = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, aI+96156, b)
	a = m.M
	goto b
ag:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c == 0 {
		am = b + 80 | 4
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ == 0 {
		am = b + 80 | 8
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH != 0 {
		goto as
	}
	am = b + 80 | 12
	goto k
au:
	dC = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	g = dC
	goto av
aw:
	a7 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[26])))
	aJ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[31])))
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aJ, dE)
	a = m.M
	if V == 0 {
		goto ax
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a8 {
		n = V
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
	n = V
H:
	dI = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[32])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bc == 0 {
		goto ay
	}
	dK = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, n, bb)
	a = m.M
	o = dK
az:
	an = 929
	if o == 0 {
		ac = c
		ad = n
		ae = g
		af = an
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bf = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[26])))
	aK = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[31])))
	dN = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aK, dN)
	a = m.M
	if W == 0 {
		goto aA
	}
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bg {
		p = W
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bg + 1
	p = W
	goto u
ax:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aB
	}
	dF = m.G20
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, a9, dG)
	a = m.M
	if dH == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	ba = Fn4666(m, aJ)
	a = m.M
	if ba == 0 {
		goto D
	}
	n = ba
	goto H
ay:
	dL = m.Env.PyObject_GetAttr(m, n, bb)
	a = m.M
	o = dL
	goto az
aA:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto J
	}
	dO = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bh, dP)
	a = m.M
	if dQ != 0 {
		goto aC
	}
	F = c
	G = 0
	H = g
	I = an
	J = o
	goto i
J:
	bi = Fn4666(m, aK)
	a = m.M
	if bi != 0 {
		p = bi
		goto u
	}
	F = c
	G = 0
	H = g
	I = an
	J = o
	goto i
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ap:
	dX = m.Env.PyObject_GetAttr(m, p, bj)
	a = m.M
	A = dX
	goto aq
v:
	eN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eO = m.G32
	if eN == eO {
		goto aD
	}
	cG = -2147483648
	cH = b + 84
	u = 0
	E = r
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	eP = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[33])))
	if v == 0 {
		cQ = u
		cR = E
		goto aF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cI + 1
aG:
	aW = m.Env.PyObject_Vectorcall(m, E, cH, cG, v)
	a = m.M
	if u == 0 {
		goto w
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto w
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cL {
		goto K
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cM
	if cM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		goto L
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if aW != 0 {
		goto aH
	}
	cP = 0
	cQ = cP
	cR = cP
aF:
	Q = c
	R = cQ
	S = 933
	T = cR
	goto c
an:
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cr + 1
aI:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[34])))
	cs = m.Env.PyObject_VectorcallMethod(m, eM, b+80, int32(-2147483645), t)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto N
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		goto O
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if cs != 0 {
		U = D
		z = cs
		goto g
	}
	cz = 0
	cA = cz
	cB = cz
	goto ao
aJ:
	cp = 0
	aT = m.Env.PyList_New(m, cp)
	a = m.M
	if aT != 0 {
		goto aK
	}
	e = i
	f = 936
	goto a
s:
	d5 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[30])))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bA == 0 {
		goto aL
	}
	d7 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	h = d7
aM:
	bB = 932
	if h == 0 {
		e = c
		f = bB
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bC + 1
aN:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	k = m.Env.PyObject_VectorcallMethod(m, ea, b+80, int32(-2147483647), bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto x
	}
	aO = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		bG = aO
		goto aO
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto x
	}
	bG = bF
aO:
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if k == 0 {
		e = c
		f = bB
		goto a
	}
	eb = m.G26
	if k == eb {
		goto P
	}
	ec = m.G14
	if k == ec {
		goto P
	}
	ed = m.G5
	if k != ed {
		goto aP
	}
P:
	ee = m.G26
	bK = base.B2i32(k == ee)
aQ:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	ef = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[26])))
	if bK == 0 {
		goto aR
	}
	eg = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[36])))
	eh = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, bN, aP, eh)
	a = m.M
	if Z == 0 {
		goto aS
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		r = Z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO + 1
	r = Z
	goto v
R:
	if 1073741823 < aN {
		goto S
	}
	by = aN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	if c == Y {
		goto s
	}
	D = c
	goto t
ah:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto T
	}
	d1 = m.G20
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bx, d2)
	a = m.M
	if d3 != 0 {
		goto aT
	}
	e = c
	f = 931
	goto a
ai:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bw
	aN = bw
	Y = X
	goto R
T:
	aM = Fn4666(m, aL)
	a = m.M
	if aM != 0 {
		goto aU
	}
	e = c
	f = 931
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aU:
	d4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = d4
	Y = aM
	goto R
S:
	if c != Y {
		D = c
		goto t
	}
	goto s
aL:
	d8 = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	h = d8
	goto aM
aP:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aQ
	}
	ac = c
	ad = bI
	ae = k
	af = 932
	goto e
aR:
	el = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[37])))
	em = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, bN, aQ, em)
	a = m.M
	if aa == 0 {
		goto aV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		l = aa
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR + 1
	l = aa
U:
	eq = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[38])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bV == 0 {
		goto aW
	}
	es = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	B = es
aX:
	if B != 0 {
		goto aY
	}
	bW = 0
	ag = c
	ah = l
	ai = bW
	aj = 934
	ak = bW
	goto r
aS:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto V
	}
	ei = m.G20
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bP, ej)
	a = m.M
	if ek != 0 {
		goto aZ
	}
	e = c
	f = 933
	goto a
V:
	bQ = Fn4666(m, aP)
	a = m.M
	if bQ != 0 {
		r = bQ
		goto v
	}
	e = c
	f = 933
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aV:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto W
	}
	en = m.G20
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bS, eo)
	a = m.M
	if ep != 0 {
		goto a0
	}
	e = c
	f = 934
	goto a
W:
	bT = Fn4666(m, aQ)
	a = m.M
	if bT != 0 {
		l = bT
		goto U
	}
	e = c
	f = 934
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aW:
	et = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	B = et
	goto aX
aY:
	eu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ev = m.G32
	if eu == ev {
		goto a1
	}
	ab = l
	b1 = -2147483647
	C = 0
	b2 = b + 84
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	b3 = 0
	i = Fn4655(m, ab, b2, b1, b3)
	a = m.M
	if C == b3 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b4 {
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b5
	if b5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	if i != 0 {
		goto a3
	}
	e = c
	f = 934
	goto a
a1:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bX + 1
a4:
	bY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bY + 1
a5:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	ab = aR
	b1 = 2
	C = aS
	b2 = b + 80
	goto a2
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto aa
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	ew = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[30])))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cd == 0 {
		goto a6
	}
	ey = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, d, cc)
	a = m.M
	q = ey
a7:
	if q != 0 {
		goto a8
	}
	e = i
	f = 935
	goto a
a6:
	ez = m.Env.PyObject_GetAttr(m, d, cc)
	a = m.M
	q = ez
	goto a7
a8:
	eA = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[39])))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cf == 0 {
		goto a9
	}
	eC = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, q, ce)
	a = m.M
	j = eC
ba:
	if j != 0 {
		goto bb
	}
	ac = i
	ad = 0
	ae = q
	af = 935
	goto e
a9:
	eD = m.Env.PyObject_GetAttr(m, q, ce)
	a = m.M
	j = eD
	goto ba
bb:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	eE = m.G26
	if j == eE {
		goto ac
	}
	eF = m.G14
	if j == eF {
		goto ac
	}
	eG = m.G5
	if j != eG {
		goto bc
	}
ac:
	eH = m.G26
	ck = base.B2i32(j == eH)
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	if ck == 0 {
		goto aJ
	}
	D = i
	goto t
bc:
	ci = 0
	cj = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ci <= cj {
		ck = cj
		goto bd
	}
	K = i
	L = j
	N = 0
	O = 935
	P = ci
	goto d
ak:
	s = eJ
	goto al
aK:
	ar = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ar == 0 {
		ag = i
		ah = aT
		ai = cp
		aj = 936
		ak = 0
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cq + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = i
	U = i
	z = ar
	goto g
aD:
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cC {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cC + 1
bf:
	cD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cD {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cD + 1
bg:
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	cG = 1
	cH = b + 80
	u = aV
	E = aU
	goto aE
aH:
	as = m.Env.PyList_New(m, int32(1))
	a = m.M
	if as == 0 {
		ac = c
		ad = 0
		ae = aW
		af = 933
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aW
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at == 0 {
		au = c
		av = 0
		aw = 933
		ax = as
		goto C
	}
	eR = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < cS {
		goto bh
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = cS + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = as
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = eT
	U = c
	z = at
	goto g
}
func Fn6795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, dX, b, bs, a0, az, dY, dZ, w, bt, W, a1, bu, d0, d1, d2 int32
	var d3, d4, bv, bw, a2, d5, d6, d7, d8, bx, d9, a3, ea, X, by, bz int32
	var eb, ec, ed, bA, k, ee, ef, a4, a5, bB, bC, bD, bE, bF, s, x int32
	var bG, bH, eg, y, bI, c, bJ, bK, bL, bM, bN, bO, bP, eh, a6, bQ int32
	var bR, bS, bT, ei, ej, ek, el, d, a7, bU, em, en, bV, bW, bX, P int32
	var eo, bY, ep, a8, aA, aB, aC, bZ, f, aD, Y, a9, g, l, eq, er int32
	var b0, es, ba, b1, bb, b2, b3, bc, bd, b4, b5, et, eu, ev, b6, b7 int32
	var b8, ew, be, ex, Z, b9, ca, ey, ez, eA, cb, n, eB, eC, aa, ab int32
	var cc, cd, bf, bg, ce, cf, t, aE, z, aF, cg, j, ch, ci, cj, ck int32
	var aG, cl, eD, bh, eE, ac, cm, cn, eF, eG, eH, co, o, eI, eJ, ad int32
	var ae, cp, cq, bi, bj, cr, cs, u, aH, A, aI, ct, Q, cu, cv, cw int32
	var cx, af, cy, cz, cA, cB, v, aJ, cC, cD, eK, cE, eL, cF, eM, eN int32
	var e, cG, cH, eO, bk, eP, ag, cI, cJ, eQ, eR, eS, cK, p, eT, eU int32
	var bl, bm, cL, cM, cN, cO, cP, R, B, cQ, eV, C, cR, ah, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, eW, eX, aK, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, aL, eY, eZ, e0, db, i, dc, aM, dd, de, q, df int32
	var ai, aj, ak, al, am, an, ao, ap, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, aN, aO, aP, aQ, aR, aS, aT, dq, dr, ds, dt, D, E, F int32
	var G, H, I, J, du, dv, K, aq, L, ar, aU, N, dw, dx, dy, dz int32
	var dA, dB, dC, O, S, T, U, V, dD, bn, bo, bp, as, bq, dE, dF int32
	var at, au, av, aw, dG, dH, dI, dJ, dK, dL, r, h, aV, dM, dN, aW int32
	var dO, dP, aX, dQ, dR, aY, dS, dT, aZ, dU, dV, dW, ax, ay int32
	var e1, e2 int64
	_, _, _ = d4, d8, e0
	br = 0
	dX = m.G0
	b = dX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bs = m.G1
	e1 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e2
	if l3 == br {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto a
	}
	if a0 == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	az = 0
	dY = m.G1
	dZ = Fn6687(m, l3, l1+l2<<2, b+80, az, b+64, az, a0, dY+26535, az)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dZ < az {
		goto al
	}
	if w != 0 {
		goto am
	}
	a1 = b + 80
E:
	bu = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu + 26535
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d1
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, bu+96156, b+48)
	a = m.M
al:
	if w == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aY == 0 {
		goto h
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dS {
		goto h
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dT
	if dT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dU {
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dV
	if dV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
i:
	dW = m.G1
	Fn6255(m, dW+26519, 956, dW+2714)
	a = m.M
	ax = 0
	ay = b
e:
	m.G0 = ay + 96
	return ax
b:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if aV == 0 {
		goto j
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dM {
		goto j
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dN
	if dN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
j:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if aW == 0 {
		goto k
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dO {
		goto k
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dP
	if dP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if aX == 0 {
		ax = r
		ay = h
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dQ {
		ax = r
		ay = h
		goto e
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dR
	if dR != 0 {
		ax = r
		ay = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ax = r
	ay = h
	goto e
F:
	if aw == 0 {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	if dH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	if au == 0 {
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dI {
		goto m
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dJ
	if dJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	if at == 0 {
		r = av
		h = b
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dK {
		r = av
		h = b
		goto b
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dL
	if dL != 0 {
		r = av
		h = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	r = av
	h = b
	goto b
n:
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		goto G
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dF
	if dF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	at = bp
	au = bn
	av = bq
	aw = bo
	goto F
c:
	dD = m.G1
	Fn6255(m, dD+26519, S, dD+2714)
	a = m.M
	bn = T
	bo = U
	bp = V
	as = c
	bq = 0
	goto n
f:
	if K == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	if N == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dy {
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dz
	if dz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	if L == 0 {
		goto q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dA {
		goto q
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dB
	if dB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	dC = m.G1
	Fn6255(m, dC+26519, aU, dC+2714)
	a = m.M
	O = 0
	if ar == O {
		at = O
		au = O
		av = O
		aw = aq
		goto F
	}
	bn = O
	bo = aq
	bp = O
	as = ar
	bq = O
	goto n
d:
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		K = D
		aq = E
		L = G
		ar = H
		aU = I
		N = J
		goto f
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		K = D
		aq = E
		L = G
		ar = H
		aU = I
		N = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	K = D
	aq = E
	L = G
	ar = H
	aU = I
	N = J
	goto f
H:
	dt = 0
	D = dq
	E = dr
	F = f
	G = dt
	H = c
	I = ds
	J = dt
	goto d
I:
	dq = 0
	dr = v
	ds = 964
	goto H
r:
	if aP == 0 {
		K = aN
		aq = aO
		L = aQ
		ar = aR
		aU = aS
		N = aT
		goto f
	}
	D = aN
	E = aO
	F = aP
	G = aQ
	H = aR
	I = aS
	J = aT
	goto d
J:
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	aN = dp
	aO = dl
	aP = dk
	aQ = di
	aR = dm
	aS = dn
	aT = do
	goto r
s:
	dg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dg <= 1073741823 {
		goto an
	}
	D = ap
	E = al
	F = ak
	G = ai
	H = an
	I = ao
	J = am
	goto d
K:
	df = 0
	ai = df
	aj = e
	ak = f
	al = v
	am = df
	an = c
	ao = 966
	ap = e
	goto s
L:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if dc <= 1073741823 {
		goto ao
	}
	aM = 0
	aN = aM
	aO = aM
	aP = P
	aQ = aM
	aR = c
	aS = 963
	aT = aM
	goto r
ap:
	db = 962
	i = 0
	if s == i {
		D = i
		E = i
		F = x
		G = i
		H = i
		I = db
		J = i
		goto d
	}
	ai = i
	aj = s
	ak = x
	al = i
	am = i
	an = i
	ao = db
	ap = i
	goto s
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 26535
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 29040
	eY = m.G16
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, aL+106044, b+16)
	a = m.M
	goto a
aq:
	bx = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[42])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[43])))
	ea = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, d9, a3, ea)
	a = m.M
	if X == 0 {
		goto ar
	}
	by = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < by {
		k = X
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = by + 1
	k = X
M:
	ee = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ef = m.G32
	if ee == ef {
		goto as
	}
	bF = b + 80 | 4
	s = 0
	x = k
	bG = -2147483648
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bH = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eg
	y = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[45])))
	if y == 0 {
		goto ap
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bI + 1
au:
	c = m.Env.PyObject_Vectorcall(m, x, bF, bG, y)
	a = m.M
	if s == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	if c != 0 {
		goto av
	}
	bP = m.G1
	Fn6255(m, bP+26519, 962, bP+2714)
	a = m.M
	r = 0
	h = b
	goto b
C:
	if l2 != 0 {
		goto D
	}
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 26535
	d5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d5
	d6 = m.G16
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, a2+96156, b)
	a = m.M
	goto a
am:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bt == 0 {
		a1 = b + 80 | 4
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W != 0 {
		goto aq
	}
	a1 = b + 80 | 8
	goto E
P:
	da = m.G1
	Fn6255(m, da+26519, 962, da+2714)
	a = m.M
	r = 0
	h = b
	goto b
ar:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aw
	}
	eb = m.G20
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bz, ec)
	a = m.M
	if ed == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bA = Fn6258(m, a3)
	a = m.M
	if bA == 0 {
		goto P
	}
	k = bA
	goto M
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bB + 1
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bC + 1
ay:
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	bF = b + 80
	s = a5
	x = a4
	bG = 1
	goto at
av:
	eh = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[47])))
	bQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(bQ)+56))
	if bS == 0 {
		goto R
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT == 0 {
		goto R
	}
	ei = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, W, a6)
	a = m.M
	d = ei
S:
	if d != 0 {
		goto az
	}
	a7 = 0
	S = 963
	T = a7
	U = a7
	V = a7
	goto c
R:
	if bR == 0 {
		goto aA
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if ej != 0 {
		ek = Fn6259(m, W, a6)
		a = m.M
		d = ek
		goto S
	}
aA:
	el = Fn6260(m, W, a6)
	a = m.M
	d = el
	goto S
az:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = m.G11
	if bU == em {
		goto aB
	}
	en = m.G13
	if bU != en {
		goto aC
	}
aB:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if bV <= 1073741823 {
		goto aD
	}
	f = d
	aD = 0
	Y = 0
u:
	a9 = b + 84
	g = 0
	l = aD
v:
	if Y != 0 {
		goto aE
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	er = m.G11
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eq != er {
		goto aF
	}
	if b0 <= l {
		goto g
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(es+l<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if b1 < 1073741824 {
		b3 = b1
		bc = ba
		goto T
	}
	bd = ba
U:
	v = bd
	aJ = l + 1
aG:
	if g == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	eK = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[48])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cF == 0 {
		goto aH
	}
	eM = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	e = eM
aI:
	if e == 0 {
		goto I
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cG + 1
aJ:
	cH = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[42])))
	bk = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[49])))
	eP = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eO, bk, eP)
	a = m.M
	if ag == 0 {
		goto aK
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		p = ag
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI + 1
	p = ag
V:
	eT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eU = m.G32
	if eT == eU {
		goto aL
	}
	cP = -2147483648
	R = p
	B = 0
	cQ = a9
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	eV = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[50])))
	if C == 0 {
		cZ = R
		c0 = B
		goto aN
	}
	cR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cR {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cR + 1
aO:
	ah = m.Env.PyObject_Vectorcall(m, R, cQ, cP, C)
	a = m.M
	if B == 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	cU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cU {
		goto W
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cV
	if cV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cW {
		goto X
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	if cX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	if ah != 0 {
		goto aP
	}
	cY = 0
	cZ = cY
	c0 = cY
aN:
	ai = cZ
	aj = e
	ak = f
	al = v
	am = c0
	an = c
	ao = 966
	ap = e
	goto s
Y:
	if 1073741823 < a8 {
		f = aA
		aD = aB
		Y = aC
		goto u
	}
	bZ = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		f = aA
		aD = aB
		Y = aC
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = aA
	aD = aB
	Y = aC
	goto u
aC:
	P = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if P == 0 {
		goto L
	}
	eo = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	if bY == 0 {
		goto L
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = ep
	aA = P
	aB = -1
	aC = bY
	goto Y
aD:
	bW = bV + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	bX = 0
	a8 = bW
	aA = d
	aB = bX
	aC = bX
	goto Y
g:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	b8 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[42])))
	be = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[51])))
	ex = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ew, be, ex)
	a = m.M
	if Z == 0 {
		goto aQ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b9 {
		n = Z
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9 + 1
	n = Z
aa:
	eB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eC = m.G32
	if eB == eC {
		goto aR
	}
	t = 0
	aE = -2147483647
	z = n
	aF = a9
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	cg = 0
	j = Fn6235(m, z, aF, aE, cg)
	a = m.M
	if t == cg {
		goto z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	aG = 0
	if j == aG {
		cB = aG
		goto ac
	}
	cl = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[42])))
	bh = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[52])))
	eE = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eD, bh, eE)
	a = m.M
	if ac == 0 {
		goto aS
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		o = ac
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm + 1
	o = ac
ad:
	eI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eJ = m.G32
	if eI == eJ {
		goto aT
	}
	u = 0
	aH = -2147483647
	A = o
	aI = a9
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	ct = 0
	Q = Fn6235(m, A, aI, aH, ct)
	a = m.M
	if u == ct {
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	if Q != 0 {
		goto aU
	}
	S = 969
	T = j
	U = g
	V = 0
	goto c
aE:
	b4 = m.T0[Y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if b4 != 0 {
		v = b4
		aJ = l
		goto aG
	}
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto g
	}
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = Fn6292(m, b5, eu)
	a = m.M
	if ev != 0 {
		goto aV
	}
	dq = 0
	dr = g
	ds = 963
	goto H
T:
	*(*int32)(unsafe.Add(a, uint32(bc))) = b3 + 1
	bd = bc
	goto U
aF:
	if b0 <= l {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f+16+l<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b2 {
		bd = bb
		goto U
	}
	b3 = b2
	bc = bb
	goto T
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ac:
	S = 968
	T = 0
	U = g
	V = cB
	goto c
af:
	cB = 0
	goto ac
aQ:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aW
	}
	ey = m.G20
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, ca, ez)
	a = m.M
	if eA == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cb = Fn6258(m, be)
	a = m.M
	if cb == 0 {
		goto af
	}
	n = cb
	goto aa
aR:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc + 1
aX:
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd + 1
aY:
	bf = 2
	bg = b + 80
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		t = ab
		aE = bf
		z = aa
		aF = bg
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		t = ab
		aE = bf
		z = aa
		aF = bg
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	t = ab
	aE = bf
	z = aa
	aF = bg
	goto y
aS:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto ag
	}
	eF = m.G20
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, cn, eG)
	a = m.M
	if eH != 0 {
		goto aZ
	}
	S = 969
	T = j
	U = g
	V = aG
	goto c
ag:
	co = Fn6258(m, bh)
	a = m.M
	if co != 0 {
		o = co
		goto ad
	}
	S = 969
	T = j
	U = g
	V = aG
	goto c
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
aT:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cp + 1
a0:
	cq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cq {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq + 1
a1:
	bi = 2
	bj = b + 80
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		u = ae
		aH = bi
		A = ad
		aI = bj
		goto A
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		u = ae
		aH = bi
		A = ad
		aI = bj
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = ae
	aH = bi
	A = ad
	aI = bj
	goto A
aU:
	af = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if af == 0 {
		S = 970
		T = j
		U = g
		V = Q
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = c
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cz + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = j
	cA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cA {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cA + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = Q
	bn = j
	bo = g
	bp = Q
	as = c
	bq = af
	goto n
aH:
	eN = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	e = eN
	goto aI
aK:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto a5
	}
	eQ = m.G20
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, cJ, eR)
	a = m.M
	if eS == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cK = Fn6258(m, bk)
	a = m.M
	if cK == 0 {
		goto K
	}
	p = cK
	goto V
aL:
	bl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cL {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cL + 1
a6:
	cM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cM {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cM + 1
a7:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	cP = 1
	R = bl
	B = bm
	cQ = b + 80
	goto aM
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	c1 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aK = m.Env.PyObject_VectorcallMethod(m, eX, b+80, int32(-2147483645), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto ai
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c4 {
		goto aj
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c5
	if c5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aj:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		goto ak
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	if c7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	if aK == 0 {
		goto I
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c8 {
		g = v
		l = aJ
		goto v
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = c9
	if c9 != 0 {
		g = v
		l = aJ
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	g = v
	l = aJ
	goto v
ao:
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	de = 963
	q = 0
	if dd == q {
		di = q
		dj = d
		dk = P
		dl = q
		dm = c
		dn = de
		do = q
		dp = q
		goto J
	}
	aN = q
	aO = q
	aP = P
	aQ = q
	aR = c
	aS = de
	aT = q
	goto r
an:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dh
	if dh != 0 {
		D = ap
		E = al
		F = ak
		G = ai
		H = an
		I = ao
		J = am
		goto d
	}
	di = ai
	dj = aj
	dk = ak
	dl = al
	dm = an
	dn = ao
	do = am
	dp = ap
	goto J
}
func Fn6810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dF, b, a0, dG, Y, a1, as, a2, at, a3, au, dH, dI, av, a4, aw int32
	var a5, Z, dJ, dK, dL, ax, dM, dN, a6, ay, az, a7, dO, a8, a9, aA int32
	var v, w, dP, dQ, dR, dS, ba, bb, aB, aC, dT, aD, dU, D, bc, bd int32
	var dV, dW, dX, be, p, dY, dZ, aE, aF, bf, bg, bh, bi, E, bj, x int32
	var bk, bl, c, bm, bn, bo, bp, aG, bq, d0, d1, br, d2, bs, d3, d4 int32
	var y, bt, bu, bv, d5, d6, bw, g, bx, by, bz, d7, d8, bA, bB, aa int32
	var bC, d9, bD, aH, bE, bF, F, ea, eb, ec, ed, aI, bG, bH, bI, ee int32
	var ef, eg, ab, bJ, aJ, bK, bL, aK, bM, G, H, bN, bO, l, bP, bQ int32
	var eh, aL, r, I, bR, ei, ej, bS, bT, t, ek, el, em, bU, bV, bW int32
	var ac, aM, en, eo, ep, bX, bY, eq, er, o, bZ, b0, b1, b2, es, et int32
	var b3, d, b4, aN, b5, b6, b7, b8, eu, ev, b9, ca, ad, cb, ew, cc int32
	var aO, cd, ce, J, ex, ey, ez, eA, aP, cf, cg, ch, eB, eC, eD, ae int32
	var ci, aQ, cj, ck, aR, cl, K, L, cm, cn, n, co, cp, eE, aS, s int32
	var N, cq, eF, eG, cr, cs, af, ag, ah, e, f, ct, eH, aT, eI, O int32
	var cu, cv, eJ, eK, eL, cw, q, eM, cx, eN, cy, eO, eP, u, cz, cA int32
	var cB, cC, cD, cE, cF, eQ, eR, eS, ai, cG, cH, cI, cJ, cK, cL, cM int32
	var eT, cN, cO, eU, eV, eW, cP, cQ, cR, cS, cT, cU, aj, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, eX, c8, c9, eY, eZ, e0 int32
	var ak, al, am, aU, P, da, db, dc, Q, R, dd, de, df, dg, dh, di int32
	var aV, aW, dj, aX, aY, aZ, z, A, B, C, dk, dl, dm, dn, do, h int32
	var i, j, k, dp, S, T, U, V, dq, dr, ds, dt, du, dv, an, dw int32
	var dx, ao, dy, dz, W, ap, e1, e2, e3, aq, dA, dB, ar, dC, dD, dE int32
	var X int32
	var e4 int64
	_, _, _, _, _, _, _, _ = dL, ed, eg, eA, eD, eW, e0, e3
	dF = m.G0
	b = dF - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	a0 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	e4 = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e4
	if l3 == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto w
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto x
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z + 27278
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 29040
	dJ = m.G16
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, Z+106044, b+96)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ar == 0 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	dE = m.G1
	Fn6255(m, dE+27253, 1389, dE+2714)
	a = m.M
	X = 0
f:
	m.G0 = b + 176
	return X
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq == 0 {
		goto e
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dA {
		goto e
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB
	if dB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap + 27278
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap + 29040
	e1 = m.G16
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, ap+106044, b+128)
	a = m.M
	goto d
ah:
	W = v + 2
	goto c
ai:
	W = v + 3
	goto c
g:
	bb = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dT = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[42])))
	aD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[57])))
	dU = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aD, dU)
	a = m.M
	if D == 0 {
		goto aj
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		p = D
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bc + 1
	p = D
y:
	dY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dZ = m.G32
	if dY == dZ {
		goto ak
	}
	E = p
	bj = b + 164
	x = 0
	bk = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	bl = 0
	c = Fn6235(m, E, bj, bk, bl)
	a = m.M
	if x == bl {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	aG = 0
	if c != 0 {
		goto am
	}
	bq = 0
	h = aG
	i = bq
	j = bq
	k = 1390
a:
	dp = m.G1
	Fn6255(m, dp+27253, k, dp+2714)
	a = m.M
	S = h
	T = 0
	U = i
	V = j
an:
	if U == 0 {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dq {
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dr
	if dr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if S == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	if V == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if an == 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ao == 0 {
		X = T
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dy {
		X = T
		goto f
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dz
	if dz != 0 {
		X = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	X = T
	goto f
A:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aA = l2
		goto ao
	}
	ay = l2
	az = b + 152 + l2<<2
	a7 = a6
ap:
	dO = *(*int32)(unsafe.Add(a, uint32(az)))
	if dO == 0 {
		W = ay
		goto c
	}
	a8 = ay + 1
	a9 = a7 + -1
	if a9 != 0 {
		ay = a8
		az = az + 4
		a7 = a9
		goto ap
	}
	aA = a8
ao:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = aA
	w = b + 152 + aA<<2
aq:
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if dP == 0 {
		W = v
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if dQ != 0 {
		goto ar
	}
	W = v + 1
	goto c
ae:
	ax = 0
	dM = m.G1
	dN = Fn6687(m, l3, a1, b+160, ax, b+152, l2, Y, dM+27278, ax)
	a = m.M
	if dN < ax {
		goto d
	}
	goto A
w:
	if l2 != 2 {
		goto ag
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a4 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	goto g
x:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a3 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = at
	au = 0
	dH = m.G1
	dI = Fn6687(m, l3, a1, b+160, au, b+152, l2, Y, dH+27278, au)
	a = m.M
	if dI < au {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto A
af:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a2 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as
	goto x
ar:
	dR = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dR == 0 {
		goto ah
	}
	dS = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dS == 0 {
		goto ai
	}
	ba = v + 4
	if ba != 2 {
		v = ba
		w = w + 16
		goto aq
	}
	goto g
B:
	do = 0
	h = do
	i = dm
	j = do
	k = dn
	goto a
C:
	dm = 0
	dn = 1390
	goto B
aj:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aw
	}
	dV = m.G20
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bd, dW)
	a = m.M
	if dX == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	be = Fn6258(m, aD)
	a = m.M
	if be == 0 {
		goto C
	}
	p = be
	goto y
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf + 1
ax:
	bg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bg + 1
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	E = aE
	bj = b + 160
	x = aF
	bk = 2
	goto al
am:
	d0 = m.G5
	if c == d0 {
		goto E
	}
	d1 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[58])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bs == 0 {
		goto az
	}
	d3 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	y = d3
aA:
	if y != 0 {
		goto aB
	}
	h = aG
	i = c
	j = 0
	k = 1391
	goto a
h:
	dk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dk {
		h = z
		i = c
		j = B
		k = C
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dl
	if dl != 0 {
		h = z
		i = c
		j = B
		k = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	h = z
	i = c
	j = B
	k = C
	goto a
q:
	z = aX
	A = aY
	B = 0
	C = aZ
	goto h
r:
	dj = 0
	z = dj
	A = aV
	B = dj
	C = aW
	goto h
F:
	if P == 0 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dd {
		goto s
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = de
	if de != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	if Q == 0 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < df {
		goto t
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	if dg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	if R == 0 {
		goto u
	}
	dh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dh {
		goto u
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = di
	if di != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	h = da
	i = c
	j = db
	k = dc
	goto a
i:
	aU = 0
	P = ak
	da = aU
	db = aU
	dc = al
	Q = am
	R = aU
	goto F
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c4 {
		goto H
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c5
	if c5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	c6 = 1392
	c7 = 0
	eX = Fn6738(m)
	a = m.M
	if eX != 0 {
		ak = r
		al = c6
		am = c7
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c3
	c8 = m.G1
	if r != 0 {
		goto aC
	}
	c9 = 29040
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8 + c9
	eY = m.G34
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, c8+55209, b+80)
	a = m.M
	ak = r
	al = c6
	am = c7
	goto i
I:
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto J
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	P = cY
	da = cV
	db = cW
	dc = cX
	Q = cZ
	R = c0
	goto F
K:
	cU = 0
	aj = cQ
	cV = cU
	cW = cU
	cX = cR
	cY = cP
	cZ = cS
	c0 = cT
	goto I
L:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto M
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	cL = 1394
	cM = 0
	eT = Fn6738(m)
	a = m.M
	if eT != 0 {
		ak = s
		al = cL
		am = cM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cI
	cN = m.G1
	if s != 0 {
		goto aE
	}
	cO = 29040
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cN + cO
	eU = m.G34
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cN+55209, b+32)
	a = m.M
	ak = s
	al = cL
	am = cM
	goto i
b:
	ct = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[42])))
	aT = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[59])))
	eI = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aT, eI)
	a = m.M
	if O == 0 {
		goto aG
	}
	cu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cu {
		q = O
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cu + 1
	q = O
N:
	eM = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[60])))
	eN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cy == 0 {
		goto aH
	}
	eO = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, q, cx)
	a = m.M
	u = eO
aI:
	if u != 0 {
		goto aJ
	}
	z = e
	A = q
	B = f
	C = 1395
	goto h
j:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	e = af
	f = ah
	goto b
E:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto aK
	}
	ek = m.G1
	el = m.G6
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	m.Env.PyErr_SetString(m, em, ek+52746)
	a = m.M
	h = aG
	i = c
	j = 0
	k = 1394
	goto a
az:
	d4 = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	y = d4
	goto aA
aB:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto O
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if y != aC {
		goto E
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	bw = 0
	g = m.Env.PyObject_VectorcallMethod(m, d6, b+160, int32(-2147483646), bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if g == 0 {
		h = bw
		i = c
		j = 0
		k = 1392
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d7 = m.G13
	if bz == d7 {
		goto aM
	}
	d8 = m.G11
	if bz != d8 {
		goto aN
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bA != 2 {
		F = bA
		goto Q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		bD = bB
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bD = d9
aO:
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bE <= 1073741823 {
		bL = aa
		aK = aH
		bM = bE
		goto R
	}
	G = aa
	H = aH
S:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		e = G
		f = H
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO == 0 {
		af = G
		ag = g
		ah = H
		goto j
	}
	e = G
	f = H
	goto b
aP:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	eh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(eh)+112))
	r = m.T0[aL].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if r != 0 {
		goto aQ
	}
	c3 = 0
	goto G
U:
	aV = g
	aW = 1392
	goto r
aN:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l != 0 {
		goto aP
	}
	goto U
R:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bM + 1
	G = bL
	H = aK
	goto S
aR:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bJ + 1
aS:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bK {
		G = ab
		H = aJ
		goto S
	}
	bL = ab
	aK = aJ
	bM = bK
	goto R
Q:
	if F < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ea = m.G1
	eb = m.G34
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, ea+106128, b+48)
	a = m.M
	goto U
aM:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bF == 2 {
		goto aR
	}
	F = bF
	goto Q
aT:
	aI = 0
	bG = 1392
	if F < aI {
		aX = aI
		aY = g
		aZ = bG
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bH = m.G1
	if F == 1 {
		goto aU
	}
	bI = 29040
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH + bI
	ee = m.G34
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, bH+55209, b+64)
	a = m.M
	aX = aI
	aY = g
	aZ = bG
	goto q
aU:
	bI = 106664
	goto aV
aQ:
	I = m.T0[aL].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if I == 0 {
		c3 = 1
		goto G
	}
	bR = 0
	ei = m.T0[aL].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ej = Fn6741(m, ei, 2)
	a = m.M
	if !(bR <= ej) {
		cP = r
		cQ = I
		cR = 1392
		cS = l
		cT = bR
		goto K
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		e = r
		f = I
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT == 0 {
		af = r
		ag = l
		ah = I
		goto j
	}
	e = r
	f = I
	goto b
aK:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	bV = b + 164
	bW = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[62])))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	en = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[63])))
	if aM != en {
		goto aX
	}
	bX = 24
aY:
	bY = *(*int32)(unsafe.Add(a, uint32(ac+bX)))
	if bY == 0 {
		goto V
	}
	eq = m.T0[bY].(func(*base.Module, int32, int32, int32, int32) int32)(m, ac, bV, -2147483646, 0)
	a = m.M
	o = eq
aZ:
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	b1 = 1394
	if o == 0 {
		dm = c
		dn = b1
		goto B
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b2 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b2 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	b3 = 0
	d = m.Env.PyObject_VectorcallMethod(m, et, b+160, int32(-2147483646), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b4 {
		goto v
	}
	aN = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		b6 = aN
		goto a1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5
a1:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if d != 0 {
		goto a2
	}
	h = b3
	i = c
	j = 0
	k = b1
	goto a
V:
	er = m.Env.PyObject_VectorcallDict(m, ac, bV, int32(-2147483646), int32(0))
	a = m.M
	o = er
	goto aZ
aX:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+85)))
	if eo&8 == 0 {
		goto V
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	bX = ep
	goto aY
a2:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = m.G13
	if b8 == eu {
		goto a3
	}
	ev = m.G11
	if b8 != ev {
		goto a4
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b9 != 2 {
		J = b9
		goto X
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cb {
		cc = ca
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cb + 1
	ew = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cc = ew
a5:
	aO = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cd <= 1073741823 {
		ck = ad
		aR = aO
		cl = cd
		goto Y
	}
	K = ad
	L = aO
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		e = K
		f = L
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn == 0 {
		af = K
		ag = d
		ah = L
		goto j
	}
	e = K
	f = L
	goto b
a4:
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n != 0 {
		goto a6
	}
	aV = d
	aW = 1394
	goto r
Y:
	*(*int32)(unsafe.Add(a, uint32(aR))) = cl + 1
	K = ck
	L = aR
	goto Z
a7:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ci {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci + 1
a8:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= cj {
		K = ae
		L = aQ
		goto Z
	}
	ck = ae
	aR = aQ
	cl = cj
	goto Y
X:
	if J < 3 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ex = m.G1
	ey = m.G34
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, ex+106128, b)
	a = m.M
	aV = d
	aW = 1394
	goto r
a3:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce == 2 {
		goto a7
	}
	J = ce
	goto X
a9:
	aP = 0
	cf = 1394
	if J < aP {
		aX = aP
		aY = d
		aZ = cf
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	cg = m.G1
	if J == 1 {
		goto ba
	}
	ch = 29040
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg + ch
	eB = m.G34
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cg+55209, b+16)
	a = m.M
	z = aP
	A = d
	B = 0
	C = cf
	goto h
ba:
	ch = 106664
	goto bb
a6:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto aa
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(eE)+112))
	s = m.T0[aS].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if s == 0 {
		cI = 0
		goto L
	}
	N = m.T0[aS].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if N == 0 {
		cI = 1
		goto L
	}
	cq = 0
	eF = m.T0[aS].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	eG = Fn6741(m, eF, 2)
	a = m.M
	if !(cq <= eG) {
		cP = s
		cQ = N
		cR = 1394
		cS = cq
		cT = n
		goto K
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		e = s
		f = N
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		e = s
		f = N
		goto b
	}
	af = s
	ag = n
	ah = N
	goto j
aG:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto ab
	}
	eJ = m.G20
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cv, eK)
	a = m.M
	if eL != 0 {
		goto bc
	}
	h = e
	i = c
	j = f
	k = 1395
	goto a
ab:
	cw = Fn6258(m, aT)
	a = m.M
	if cw != 0 {
		q = cw
		goto N
	}
	h = e
	i = c
	j = f
	k = 1395
	goto a
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
aH:
	eP = m.Env.PyObject_GetAttr(m, q, cx)
	a = m.M
	u = eP
	goto aI
aJ:
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto ac
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	cB = 0
	cC = Fn6788(m, e, u)
	a = m.M
	if !(cB <= cC) {
		cD = 0
		aj = u
		cV = e
		cW = f
		cX = 1395
		cY = cD
		cZ = cB
		c0 = cD
		goto I
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto ad
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	if cC == 0 {
		goto bd
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[64])))
	eS = m.Env.PyObject_SetItem(m, f, eR, aC)
	a = m.M
	if !(0 <= eS) {
		h = e
		i = c
		j = f
		k = 1396
		goto a
	}
bd:
	ai = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ai == 0 {
		h = e
		i = c
		j = f
		k = 1397
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cG + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = e
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cH {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cH + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = f
	S = e
	T = ai
	U = c
	V = f
	goto an
aE:
	cO = 106664
	goto aF
aC:
	c9 = 106664
	goto aD
}
func Fn6827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, ei, b, bQ, aB, bR, bl, bS, bm, ej, ek, bn, el, em, en, eo int32
	var aC, ep, eq, er, bo, es, et, eu, aD, ev, ew, ex, aa, j, ey, bT int32
	var h, ez, bU, eA, eB, f, bV, eC, eD, eE, bW, bX, bY, ab, eF, bp int32
	var aE, bZ, c, eG, b0, eH, b1, eI, eJ, p, b2, bq, b3, eK, b4, b5 int32
	var b6, eL, b7, eM, b8, eN, eO, n, b9, br, eP, ca, eQ, cb, eR, eS int32
	var q, cc, eT, eU, bs, bt, cd, ce, cf, cg, r, H, ch, ci, eV, s int32
	var cj, d, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, aF, cu, cv, cw int32
	var cx, cy, eW, bu, eX, ac, cz, cA, eY, eZ, e0, cB, k, cC, e1, bv int32
	var e2, ad, cD, cE, e3, e4, e5, cF, t, e6, e7, bw, bx, cG, cH, cI int32
	var cJ, cK, I, u, cL, cM, e8, v, cN, e, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, by, cW, cX, cY, cZ, e9, fa, c0, c1, aG, c2, fb, bz, aH int32
	var c3, fc, c4, bA, c5, c6, ae, fd, fe, ff, fg, c7, c8, c9, fh, fi int32
	var fj, aI, da, aJ, db, bB, dc, dd, de, bC, df, af, ag, ah, dg, dh int32
	var g, di, dj, fk, fl, aK, w, dk, fm, J, fn, ai, fo, fp, dl, dm int32
	var dn, do, dp, dq, x, i, l, fq, dr, fr, ds, fs, ft, dt, du, dv int32
	var fu, dw, fv, dx, fw, fx, dy, dz, dA, dB, dC, dD, dE, aL, bD, bE int32
	var dF, dG, dH, dI, fy, fz, fA, fB, fC, aM, aN, aO, aP, K, dJ, dK int32
	var dL, bF, bG, bH, bI, bJ, bK, bL, aQ, aR, aS, aT, aU, aV, aW, bM int32
	var dM, dN, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var dO, dP, y, z, A, B, C, D, aX, aY, aZ, a0, a1, a2, dQ, dR int32
	var aj, ak, al, am, an, bN, a3, a4, a5, a6, a7, a8, dS, dT, ao, ap int32
	var aq, ar, as, a9, ba, bb, bc, bd, dU, dV, at, au, av, be, dW, bO int32
	var aw, ax, ay, az, dX, dY, E, F, G, dZ, d0, d1, d2, o, bf, d3 int32
	var d4, bg, d5, d6, bh, d7, d8, d9, ea, fD, fE, fF, fG, fH, bi, eb int32
	var ec, bj, ed, ee, bk, ef, eg, eh, aA int32
	var fI, fJ int64
	_, _, _, _, _, _, _ = eo, er, ex, fg, fj, fC, fH
	bP = 0
	ei = m.G0
	b = ei - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	bQ = m.G1
	fI = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fJ
	if l3 == bP {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto a
	}
	if aB == 0 {
		goto w
	}
	bR = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC + 44981
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC + 106664
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, aC+106044, b+16)
	a = m.M
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj == 0 {
		goto h
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ed {
		goto h
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ee
	if ee != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
h:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bk == 0 {
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ef {
		goto i
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eg
	if eg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
i:
	eh = m.G1
	Fn6255(m, eh+44942, 1663, eh+2714)
	a = m.M
	aA = 0
d:
	m.G0 = b + 192
	return aA
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bi == 0 {
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eb {
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ec
	if ec != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto c
x:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aa != 0 {
		goto ac
	}
	d9 = b + 160 | 4
ad:
	ea = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(d9)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea + 44981
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fE
	fF = m.G16
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, ea+96156, b+48)
	a = m.M
	goto a
Z:
	bo = 0
	es = m.G1
	et = Fn6687(m, l3, bR, b+160, bo, b+144, l2, aB, es+44981, bo)
	a = m.M
	if et < bo {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eu != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD + 44981
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD + 106664
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, aD+106044, b+112)
	a = m.M
	goto a
w:
	if l2 != 1 {
		goto ab
	}
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 44981
	el = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = el
	em = m.G16
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, bn+96156, b)
	a = m.M
	goto a
aa:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bS {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bS + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = 0
	ej = m.G1
	ek = Fn6687(m, l3, bR, b+160, bm, b+144, l2, aB, ej+44981, bm)
	a = m.M
	if ek < bm {
		goto a
	}
	goto x
ac:
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if j == 0 {
		d9 = b + 160 | 8
		goto ad
	}
	ey = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[48])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ez = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bU == 0 {
		goto af
	}
	eA = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, j, bT)
	a = m.M
	f = eA
ag:
	if f != 0 {
		goto ah
	}
	bV = m.G1
	Fn6255(m, bV+44942, 1670, bV+2714)
	a = m.M
	o = 0
e:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf == 0 {
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d3 {
		goto j
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d4
	if d4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
j:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bg == 0 {
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d5 {
		goto k
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = d6
	if d6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bh == 0 {
		aA = o
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d7 {
		aA = o
		goto d
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d8
	if d8 != 0 {
		aA = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aA = o
	goto d
af:
	eB = m.Env.PyObject_GetAttr(m, j, bT)
	a = m.M
	f = eB
	goto ag
ah:
	eC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eD = m.G11
	if eC != eD {
		goto y
	}
	eE = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if eE == 0 {
		goto y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if bW <= 1073741823 {
		goto ai
	}
	c = f
l:
	eG = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[48])))
	eH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if b1 == 0 {
		goto aj
	}
	eI = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, aa, b0)
	a = m.M
	p = eI
ak:
	b2 = 1670
	if p != 0 {
		goto al
	}
	bq = 0
	aM = bq
	aN = bq
	aO = bq
	aP = b2
	K = c
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	dL = 0
	bF = dL
	bG = aN
	bH = dL
	bI = aO
	bJ = aM
	bK = aP
	bL = 0
am:
	if bG == 0 {
		goto an
	}
	aQ = bF
	aR = bG
	aS = bH
	aT = bL
	aU = bI
	aV = bJ
	aW = bK
ao:
	bM = 0
	dM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dM {
		L = aQ
		N = aS
		O = bM
		P = aT
		Q = aU
		R = aV
		S = aW
		goto f
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dN
	if dN != 0 {
		L = aQ
		N = aS
		O = bM
		P = aT
		Q = aU
		R = aV
		S = aW
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	L = aQ
	N = aS
	O = bM
	P = aT
	Q = aU
	R = aV
	S = aW
f:
	if P == 0 {
		y = L
		z = N
		A = O
		B = Q
		C = R
		D = S
		goto b
	}
	T = L
	U = N
	V = O
	W = P
	X = Q
	Y = R
	Z = S
n:
	dO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dO {
		y = T
		z = U
		A = V
		B = X
		C = Y
		D = Z
		goto b
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dP
	if dP != 0 {
		y = T
		z = U
		A = V
		B = X
		C = Y
		D = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = T
	z = U
	A = V
	B = X
	C = Y
	D = Z
b:
	if y == 0 {
		aj = z
		ak = A
		al = B
		am = C
		an = D
		goto o
	}
	aX = y
	aY = z
	aZ = A
	a0 = B
	a1 = C
	a2 = D
ap:
	dQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dQ {
		aj = aY
		ak = aZ
		al = a0
		am = a1
		an = a2
		goto o
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dR
	if dR != 0 {
		aj = aY
		ak = aZ
		al = a0
		am = a1
		an = a2
		goto o
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aj = aY
	ak = aZ
	al = a0
	am = a1
	an = a2
o:
	bN = 0
	if aj == bN {
		ao = bN
		ap = ak
		aq = al
		ar = am
		as = an
		goto p
	}
	a3 = bN
	a4 = aj
	a5 = ak
	a6 = al
	a7 = am
	a8 = an
aq:
	dS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dS {
		ao = a3
		ap = a5
		aq = a6
		ar = a7
		as = a8
		goto p
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dT
	if dT != 0 {
		ao = a3
		ap = a5
		aq = a6
		ar = a7
		as = a8
		goto p
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	ao = a3
	ap = a5
	aq = a6
	ar = a7
	as = a8
p:
	if ap == 0 {
		at = ao
		au = aq
		av = ar
		be = as
		goto q
	}
	a9 = ao
	ba = ap
	bb = aq
	bc = ar
	bd = as
ar:
	dU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dU {
		at = a9
		au = bb
		av = bc
		be = bd
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dV
	if dV != 0 {
		at = a9
		au = bb
		av = bc
		be = bd
		goto q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	at = a9
	au = bb
	av = bc
	be = bd
q:
	dW = m.G1
	Fn6255(m, dW+44942, be, dW+2714)
	a = m.M
	bO = 0
	if av == bO {
		E = at
		F = bO
		G = au
		goto r
	}
	aw = at
	ax = bO
	ay = au
	az = av
A:
	dX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dX {
		E = aw
		F = ax
		G = ay
		goto r
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dY
	if dY != 0 {
		E = aw
		F = ax
		G = ay
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	E = aw
	F = ax
	G = ay
r:
	if G == 0 {
		goto s
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dZ {
		goto s
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d0
	if d0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if E == 0 {
		o = F
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		o = F
		goto e
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d2
	if d2 != 0 {
		o = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = F
	goto e
B:
	if 1073741823 < bp {
		c = aE
		goto l
	}
	bZ = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		c = aE
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = aE
	goto l
y:
	bY = m.Env.PySequence_List(m, f)
	a = m.M
	if bY != 0 {
		goto as
	}
	ab = 0
	aQ = ab
	aR = f
	aS = ab
	aT = ab
	aU = ab
	aV = ab
	aW = 1670
	goto ao
ai:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	bp = bX
	aE = f
	goto B
as:
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = eF
	aE = bY
	goto B
aj:
	eJ = m.Env.PyObject_GetAttr(m, aa, b0)
	a = m.M
	p = eJ
	goto ak
al:
	b3 = 0
	eK = m.Env.PyList_Extend(m, c, p)
	a = m.M
	if !(b3 <= eK) {
		aM = b3
		aN = p
		aO = 0
		aP = b2
		K = c
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto C
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b6 + 1
at:
	eL = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[67])))
	eM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if b8 == 0 {
		goto au
	}
	eN = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, j, b7)
	a = m.M
	n = eN
av:
	b9 = 0
	if n != 0 {
		goto aw
	}
	br = 0
	T = br
	U = br
	V = br
	W = h
	X = b9
	Y = c
	Z = 1673
	goto n
au:
	eO = m.Env.PyObject_GetAttr(m, j, b7)
	a = m.M
	n = eO
	goto av
aw:
	eP = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[68])))
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cb == 0 {
		goto ax
	}
	eR = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, j, ca)
	a = m.M
	q = eR
ay:
	if q != 0 {
		goto az
	}
	cc = 0
	T = n
	U = cc
	V = cc
	W = h
	X = b9
	Y = c
	Z = 1675
	goto n
ax:
	eS = m.Env.PyObject_GetAttr(m, j, ca)
	a = m.M
	q = eS
	goto ay
az:
	eT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eU = m.G32
	if eT == eU {
		goto aA
	}
	r = 0
	H = h
	ch = b + 160 | 4
	ci = -2147483648
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	eV = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[69])))
	if s != 0 {
		goto aC
	}
	cu = n
	cv = r
	cw = q
	cx = H
aD:
	bF = cu
	bG = cv
	bH = cw
	bI = 0
	bJ = c
	bK = 1671
	bL = cx
	goto am
aA:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cd + 1
aE:
	ce = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ce {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ce + 1
aF:
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		goto D
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	r = bt
	H = bs
	ch = b + 160
	ci = 1
	goto aB
aG:
	cy = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[42])))
	bu = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[70])))
	eX = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eW, bu, eX)
	a = m.M
	if ac == 0 {
		goto aH
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		k = ac
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz + 1
	k = ac
E:
	cC = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[42])))
	bv = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[71])))
	e2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, e1, bv, e2)
	a = m.M
	if ad == 0 {
		goto aI
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cD {
		t = ad
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD + 1
	t = ad
F:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e7 = m.G32
	if e6 == e7 {
		goto aJ
	}
	cK = b + 160 | 4
	I = k
	u = 0
	cL = -2147483648
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	cM = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e8
	v = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[73])))
	if v == 0 {
		cW = t
		cX = I
		cY = u
		goto aL
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cN + 1
aM:
	e = m.Env.PyObject_Vectorcall(m, I, cK, cL, v)
	a = m.M
	if u == 0 {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		goto t
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		goto H
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cU {
		goto I
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cV
	if cV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	if e != 0 {
		goto aN
	}
	by = 0
	cW = by
	cX = by
	cY = by
aL:
	L = 0
	N = cW
	O = cX
	P = cY
	Q = d
	R = c
	S = 1681
	goto f
aC:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cj + 1
aO:
	d = m.Env.PyObject_Vectorcall(m, H, ch, ci, s)
	a = m.M
	if r == 0 {
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto u
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		goto J
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto K
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if d != 0 {
		goto aG
	}
	aF = 0
	cu = aF
	cv = aF
	cw = aF
	cx = aF
	goto aD
N:
	a9 = 0
	ba = k
	bb = d
	bc = c
	bd = 1683
	goto ar
v:
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto O
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	dH = 0
	dI = 1678
	fy = Fn6738(m)
	a = m.M
	if fy != 0 {
		y = aL
		z = dH
		A = w
		B = d
		C = c
		D = dI
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	fz = m.G1
	fA = m.G34
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, fz+55209, b+96)
	a = m.M
	y = aL
	z = dH
	A = w
	B = d
	C = c
	D = dI
	goto b
P:
	dD = m.G1
	Fn6255(m, dD+44942, 1681, dD+2714)
	a = m.M
	dE = 0
	aw = dE
	ax = dE
	ay = d
	az = c
	goto A
aH:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto aP
	}
	eY = m.G20
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cA, eZ)
	a = m.M
	if e0 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	cB = Fn6258(m, bu)
	a = m.M
	if cB == 0 {
		goto P
	}
	k = cB
	goto E
aI:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto aQ
	}
	e3 = m.G20
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, cE, e4)
	a = m.M
	if e5 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	cF = Fn6258(m, bv)
	a = m.M
	if cF == 0 {
		goto N
	}
	t = cF
	goto F
aJ:
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cG {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cG + 1
aR:
	cH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cH {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cH + 1
aS:
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	cK = b + 160
	I = bw
	u = bx
	cL = 1
	goto aK
aN:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e9 = m.G13
	if cZ == e9 {
		goto aT
	}
	fa = m.G11
	if cZ != fa {
		goto aU
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c0 != 3 {
		ae = c0
		goto R
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c2 {
		bz = c1
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = c2 + 1
	fb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = fb
aV:
	aH = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c3 {
		c4 = bz
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = c3 + 1
	fc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c4 = fc
aW:
	bA = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if c5 <= 1073741823 {
		dd = aH
		de = c5
		bC = bA
		df = aG
		goto S
	}
	af = aH
	ag = bA
	ah = aG
T:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		x = af
		i = ag
		l = ah
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh == 0 {
		dn = af
		do = ag
		dp = ah
		dq = e
		goto U
	}
	x = af
	i = ag
	l = ah
g:
	fq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[74])))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(fr)+76))
	if ds == 0 {
		goto aX
	}
	fs = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, d, dr, l)
	a = m.M
	dt = fs
aY:
	if 0 <= dt {
		goto aZ
	}
	aX = x
	aY = i
	aZ = l
	a0 = d
	a1 = c
	a2 = 1678
	goto ap
U:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	x = dn
	i = do
	l = dp
	goto g
a0:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		goto V
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dj
	if dj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(fl)+112))
	w = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if w != 0 {
		goto a1
	}
	dk = 0
	aL = dk
	bD = dk
	bE = fk + 29040
	goto v
W:
	aM = c
	aN = 0
	aO = d
	aP = 1678
	K = e
	goto m
aU:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto a0
	}
	goto W
S:
	*(*int32)(unsafe.Add(a, uint32(bC))) = de + 1
	af = dd
	ag = bC
	ah = df
	goto T
a2:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	da = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < da {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = da + 1
a3:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	db = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < db {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = db + 1
a4:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741824 <= dc {
		af = aJ
		ag = bB
		ah = aI
		goto T
	}
	dd = aJ
	de = dc
	bC = bB
	df = aI
	goto S
R:
	if ae < 4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	fd = m.G1
	fe = m.G34
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, fd+106128, b+64)
	a = m.M
	goto W
aT:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c6 == 3 {
		goto a2
	}
	ae = c6
	goto R
a5:
	c7 = 0
	if ae < c7 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	c8 = m.G1
	if ae == 1 {
		goto a7
	}
	c9 = 29040
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8 + c9
	fh = m.G34
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, c8+55209, b+80)
	a = m.M
a6:
	aM = c
	aN = c7
	aO = d
	aP = 1678
	K = e
	goto m
a7:
	c9 = 106664
	goto a8
a1:
	fm = m.G1
	J = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if J == 0 {
		aL = 0
		bD = 1
		bE = fm + 106664
		goto v
	}
	fn = m.G1
	ai = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ai == 0 {
		aL = J
		bD = 2
		bE = fn + 29040
		goto v
	}
	fo = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	fp = Fn6741(m, fo, 3)
	a = m.M
	if !(0 <= fp) {
		T = J
		U = ai
		V = w
		W = g
		X = d
		Y = c
		Z = 1678
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		x = J
		i = ai
		l = w
		goto g
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		x = J
		i = ai
		l = w
		goto g
	}
	dn = J
	do = ai
	dp = w
	dq = g
	goto U
aX:
	ft = m.Env.PyObject_SetAttr(m, d, dr, l)
	a = m.M
	dt = ft
	goto aY
aZ:
	du = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < du {
		goto X
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dv
	if dv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	fu = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[75])))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if dx == 0 {
		goto a9
	}
	fw = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, d, dw, i)
	a = m.M
	dy = fw
ba:
	dz = 0
	if dz <= dy {
		goto bb
	}
	a3 = x
	a4 = i
	a5 = dz
	a6 = d
	a7 = c
	a8 = 1680
	goto aq
a9:
	fx = m.Env.PyObject_SetAttr(m, d, dw, i)
	a = m.M
	dy = fx
	goto ba
bb:
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto Y
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dC {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dC + 1
bc:
	aw = x
	ax = d
	ay = d
	az = c
	goto A
an:
	L = bF
	N = bH
	O = 0
	P = bL
	Q = bI
	R = bJ
	S = bK
	goto f
}
func Fn6833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, dE, b, bg, aq, bh, aT, bi, aU, bj, aV, bk, aW, dF, dG, aX int32
	var bl, aY, bm, aZ, bn, ar, dH, dI, dJ, a0, dK, dL, bo, bp, a1, a2 int32
	var dM, a3, a4, K, L, dN, dO, dP, dQ, bq, l, o, z, br, bs, dR int32
	var dS, h, bt, bu, bv, bw, dT, bx, dU, dV, dW, by, dX, dY, bz, dZ int32
	var bA, bB, bC, bD, A, bE, bF, bG, d0, d1, a5, a6, bH, bI, d2, as int32
	var at, X, a7, a8, bJ, p, bK, bL, N, c, d, au, d3, v, bM, bN int32
	var bO, Y, bP, bQ, bR, d4, bS, d5, bT, d6, d7, n, a9, bU, bV, bW int32
	var bX, d8, d9, ea, eb, i, bY, bZ, b0, ec, ed, O, b1, ba, b2, b3 int32
	var b4, b5, ee, b6, b7, b8, b9, ca, cb, cc, bb, Z, cd, ef, eg, aa int32
	var ce, cf, cg, ch, av, aw, ax, ci, P, eh, f, cj, ck, ay, cl, cm int32
	var e, ei, cn, ej, co, ek, el, B, bc, cp, cq, em, en, eo, cr, cs int32
	var ct, ep, eq, er, es, cu, et, cv, eu, ev, g, bd, ew, ex, ey, ez int32
	var cw, cx, cy, cz, eA, eB, cA, eC, eD, eE, C, cB, cC, cD, cE, eF int32
	var eG, w, cF, eH, cG, eI, cH, eJ, eK, az, cI, cJ, cK, aA, eL, eM int32
	var x, eN, cL, eO, cM, eP, eQ, aB, cN, cO, cP, aC, cQ, cR, cS, cT int32
	var aD, ab, ac, ad, ae, af, cU, cV, cW, cX, cY, cZ, c0, c1, c2, Q int32
	var R, S, T, U, V, W, c3, ag, D, ah, ai, aj, ak, al, am, an int32
	var c4, c5, j, q, r, s, t, u, y, k, aE, c6, c7, aF, c8, c9 int32
	var da, db, dc, dd, de, be, aG, aH, aI, aJ, aK, aL, df, dg, E, F int32
	var G, H, I, J, dh, di, dj, dk, dl, dm, dn, do, dp, dq, aM, dr int32
	var ds, aN, dt, du, aO, dv, dw, ao, aP, eR, eS, eT, aQ, dx, dy, aR int32
	var dz, dA, aS, dB, dC, dD, ap int32
	var eU, eV int64
	_, _, _ = dJ, dW, eT
	bf = 0
	dE = m.G0
	b = dE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bg = m.G1
	eU = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	if l3 == bf {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto E
	}
	bh = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 61589
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 29040
	dH = m.G16
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ar+106044, b+16)
	a = m.M
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aR == 0 {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dz {
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dA
	if dA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
l:
	dD = m.G1
	Fn6255(m, dD+61573, 1718, dD+2714)
	a = m.M
	ap = 0
g:
	m.G0 = b + 128
	return ap
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aQ == 0 {
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dx {
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dy
	if dy != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 61589
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP + 29040
	eR = m.G16
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, aP+106044, b+48)
	a = m.M
	goto e
ag:
	ao = L + 2
	goto c
ah:
	ao = L + 3
	goto c
ai:
	ao = l2 + a2
	goto c
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = br + 1
aj:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	h = m.Env.PyObject_VectorcallMethod(m, dS, b+80, int32(-2147483647), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	if h != 0 {
		goto ak
	}
	av = bv
	aw = 0
	ax = 1721
m:
	ci = 0
	ab = av
	ac = aw
	ad = ci
	ae = ax
	af = ci
i:
	cU = 0
	cV = cU
	cW = cU
	cX = ab
	cY = ac
	cZ = ad
	c0 = ae
	c1 = af
al:
	j = cV
	q = cW
	r = cX
	s = cY
	t = 0
	u = cZ
	y = c0
	k = c1
a:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aE == 0 {
		goto n
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c6 {
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c7
	if c7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF == 0 {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c8 {
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c9
	if c9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		goto q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dd
	if dd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	de = m.G1
	Fn6255(m, de+61573, y, de+2714)
	a = m.M
	be = 0
	if h == be {
		E = be
		F = q
		G = r
		H = s
		I = t
		J = u
		goto r
	}
	aG = be
	aH = q
	aI = r
	aJ = s
	aK = t
	aL = u
am:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		E = aG
		F = aH
		G = aI
		H = aJ
		I = aK
		J = aL
		goto r
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		E = aG
		F = aH
		G = aI
		H = aJ
		I = aK
		J = aL
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = aG
	F = aH
	G = aI
	H = aJ
	I = aK
	J = aL
r:
	if G == 0 {
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dh {
		goto s
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = di
	if di != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if H == 0 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dj {
		goto t
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dk
	if dk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dl {
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dm
	if dm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if F == 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dn {
		goto v
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = do
	if do != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	if I == 0 {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto w
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM == 0 {
		goto x
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dr {
		goto x
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ds
	if ds != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN == 0 {
		goto y
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dt {
		goto y
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = du
	if du != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aO == 0 {
		ap = E
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dv {
		ap = E
		goto g
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dw
	if dw != 0 {
		ap = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ap = E
	goto g
I:
	bo = 3
	bp = l2 & bo
	if bp == bo {
		a4 = l2
		goto an
	}
	a1 = b + 104 + l2<<2
	a2 = 0
ao:
	dM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if dM == 0 {
		goto ai
	}
	a3 = a2 + 1
	if bp^a3 != 3 {
		a1 = a1 + 4
		a2 = a3
		goto ao
	}
	a4 = l2 + a3
an:
	if uint32(l2) < 3 {
		goto h
	}
	K = b + 104 + a4<<2
	L = a4
ap:
	dN = *(*int32)(unsafe.Add(a, uint32(K)))
	if dN == 0 {
		ao = L
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if dO != 0 {
		goto aq
	}
	ao = L + 1
	goto c
ad:
	a0 = 0
	dK = m.G1
	dL = Fn6687(m, l3, bh, b+80, a0, b+104, l2, aq, dK+61589, a0)
	a = m.M
	if dL < a0 {
		goto e
	}
	goto I
E:
	if l2 != 3 {
		goto af
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bl {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bl + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bm {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bm + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bn {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bn + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	goto h
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bk + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = 0
	dF = m.G1
	dG = Fn6687(m, l3, bh, b+80, aW, b+104, l2, aq, dF+61589, aW)
	a = m.M
	if dG < aW {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto I
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	goto F
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	goto G
aq:
	dP = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if dP == 0 {
		goto ag
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if dQ == 0 {
		goto ah
	}
	bq = L + 4
	if bq != 3 {
		K = K + 16
		L = bq
		goto ap
	}
	goto h
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c4 {
		goto J
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c5
	if c5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	j = ag
	q = an
	r = ah
	s = ai
	t = aj
	u = ak
	y = al
	k = am
	goto a
b:
	c3 = 0
	ag = Q
	D = R
	ah = S
	ai = T
	aj = c3
	ak = U
	al = V
	am = W
	an = c3
	goto d
K:
	c2 = 0
	Q = c2
	R = p
	S = v
	T = Y
	U = N
	V = a9
	W = c2
	goto b
ax:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	eh = m.G9
	f = Fn6235(m, eh, b+84, -2147483647, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto L
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	if f != 0 {
		goto ay
	}
	ab = c
	ac = d
	ad = 0
	ae = bb
	af = P
	goto i
ak:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	dT = m.G5
	if h != dT {
		goto az
	}
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx + 21148
	dU = m.G4
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, bx+106304, b)
	a = m.M
	bF = bw
aA:
	av = bF
	aw = 0
	ax = 1722
	goto m
M:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	c = N
	d = N
aB:
	au = 0
	d3 = Fn6736(m, p, bK, b+120, b+124, b+116, bL)
	a = m.M
	switch d3 + 1 {
	case 0:
		ag = au
		D = p
		ah = c
		ai = d
		aj = au
		ak = N
		al = 1722
		am = au
		an = au
		goto d
	case 1:
		goto aC
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c == 0 {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d == bO {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	d4 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[79])))
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bT == bR {
		goto aD
	}
	d6 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, o, bS)
	a = m.M
	n = d6
aE:
	a9 = 1723
	if n == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+52))
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+56))
	if bW == 0 {
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if bX == 0 {
		goto N
	}
	d8 = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, n, v)
	a = m.M
	i = d8
O:
	if i != 0 {
		goto aF
	}
	Q = n
	R = p
	S = v
	T = Y
	U = N
	V = a9
	W = 0
	goto b
P:
	p = A
	bK = 0
	bL = bD
	goto M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	if X != 0 {
		p = X
		bK = a7
		bL = a8
		goto M
	}
	bJ = 0
	av = bJ
	aw = bJ
	ax = 1722
	goto m
j:
	X = as
	a7 = at
	a8 = 0
	goto B
aG:
	d2 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	as = d2
	at = 0
	goto j
aH:
	bG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d0 = m.G13
	if bG == d0 {
		goto P
	}
	d1 = m.G11
	if bG == d1 {
		goto P
	}
	a5 = m.Env.PyObject_GetIter(m, A)
	a = m.M
	a6 = 0
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		as = a5
		at = a6
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bI
	if bI != 0 {
		as = a5
		at = a6
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	as = a5
	at = a6
	goto j
az:
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dX = m.G9
	dY = m.G1
	if by == dX {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[80])))
	dZ = m.G10
	if by != dZ {
		goto aJ
	}
aI:
	bA = m.Env.PyDict_Size(m, h)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if bB <= 1073741823 {
		goto aK
	}
	X = h
	a7 = bA
	a8 = 1
	goto B
aJ:
	if bz == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bD = 0
	A = m.Env.PyObject_VectorcallMethod(m, bz, b+80, int32(-2147483647), bD)
	a = m.M
	if A != 0 {
		goto aH
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = bE
	goto aA
aK:
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB + bC
	X = h
	a7 = bA
	a8 = bC
	goto B
aC:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cc + 1
aL:
	bb = 1724
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z != 0 {
		goto aM
	}
	ab = c
	ac = d
	ad = cb
	ae = bb
	af = 0
	goto i
aD:
	d7 = m.Env.PyObject_GetAttr(m, o, bS)
	a = m.M
	n = d7
	goto aE
N:
	if bV == 0 {
		goto aN
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	if d9 != 0 {
		ea = Fn6259(m, n, v)
		a = m.M
		i = ea
		goto O
	}
aN:
	eb = Fn6260(m, n, v)
	a = m.M
	i = eb
	goto O
aF:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b0 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	O = m.Env.PyObject_VectorcallMethod(m, ed, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b1 < 1073741824 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
C:
	if O == 0 {
		goto K
	}
	b5 = 0
	ee = m.Env.PyObject_SetItem(m, h, v, O)
	a = m.M
	if b5 <= ee {
		goto aQ
	}
	b6 = 0
	Q = b6
	R = p
	S = v
	T = Y
	U = b6
	V = a9
	W = b5
	goto b
aP:
	ba = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b3 = ba
aS:
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto C
aR:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto C
	}
	b3 = b2
	goto aS
aQ:
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	c = v
	d = Y
	goto aB
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	cd = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	aa = m.Env.PyObject_VectorcallMethod(m, eg, b+80, int32(-2147483645), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	if aa != 0 {
		goto ax
	}
	av = c
	aw = d
	ax = bb
	goto m
ay:
	ay = Fn6834(m, f, h)
	a = m.M
	if ay == 0 {
		ab = c
		ac = d
		ad = f
		ae = 1725
		af = P
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cl {
		goto V
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cm
	if cm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
V:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		ab = c
		ac = d
		ad = f
		ae = 1726
		af = P
		goto i
	}
	ei = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[84])))
	ej = *(*int32)(unsafe.Add(a, uint32(o)+4))
	co = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if co == 0 {
		goto aT
	}
	ek = m.T0[co].(func(*base.Module, int32, int32) int32)(m, o, cn)
	a = m.M
	B = ek
aU:
	bc = 1726
	if B != 0 {
		goto aV
	}
	cp = 0
	Q = cp
	R = e
	S = c
	T = d
	U = f
	V = bc
	W = cp
	goto b
aT:
	el = m.Env.PyObject_GetAttr(m, o, cn)
	a = m.M
	B = el
	goto aU
aV:
	cq = 0
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[84])))
	eo = m.Env.PyDict_SetItem(m, e, en, B)
	a = m.M
	if eo < cq {
		Q = cq
		R = e
		S = c
		T = d
		U = f
		V = bc
		W = B
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	ct = 0
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[82])))
	er = m.Env.PyDict_SetItem(m, e, eq, f)
	a = m.M
	if !(ct <= er) {
		Q = 0
		R = e
		S = c
		T = d
		U = f
		V = bc
		W = ct
		goto b
	}
	es = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[85])))
	et = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cv == 0 {
		goto aW
	}
	eu = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, o, cu)
	a = m.M
	g = eu
aX:
	bd = 0
	if g != 0 {
		goto aY
	}
	cV = 0
	cW = e
	cX = c
	cY = d
	cZ = f
	c0 = 1727
	c1 = bd
	goto al
aW:
	ev = m.Env.PyObject_GetAttr(m, o, cu)
	a = m.M
	g = ev
	goto aX
aY:
	ew = m.G26
	if g == ew {
		goto X
	}
	ex = m.G14
	if g == ex {
		goto X
	}
	ey = m.G5
	if g != ey {
		goto aZ
	}
X:
	ez = m.G26
	cy = base.B2i32(g == ez)
a0:
	if cy == 0 {
		goto Y
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eA = m.G9
	eB = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[86])))
	if cz == eA {
		goto a1
	}
	eC = m.G10
	if cz != eC {
		goto a2
	}
a1:
	eD = Fn6799(m, l, cA)
	a = m.M
	C = eD
a3:
	if C != 0 {
		goto a4
	}
	j = 0
	q = e
	r = c
	s = d
	t = g
	u = f
	y = 1728
	k = bd
	goto a
aZ:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cw <= cx {
		cy = cx
		goto a0
	}
	j = cw
	q = e
	r = c
	s = d
	t = g
	u = f
	y = 1728
	k = 0
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = e
	aG = aD
	aH = e
	aI = c
	aJ = d
	aK = g
	aL = f
	goto am
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = cT + 1
	aD = cS
	goto D
a5:
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = az
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= cR {
		aD = aA
		goto D
	}
	cS = aA
	cT = cR
	goto Z
Y:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[59])))
	x = Fn6228(m, eM)
	a = m.M
	if x != 0 {
		goto a6
	}
	j = 0
	q = e
	r = c
	s = d
	t = g
	u = f
	y = 1730
	k = bd
	goto a
a2:
	eE = m.Env.PyObject_GetItem(m, l, cA)
	a = m.M
	C = eE
	goto a3
a4:
	cB = 0
	cC = m.Env.PySequence_Contains(m, g, C)
	a = m.M
	if !(cB <= cC) {
		ag = 0
		D = C
		ah = c
		ai = d
		aj = g
		ak = f
		al = 1728
		am = cB
		an = e
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	if cC != 0 {
		goto Y
	}
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[59])))
	w = Fn6228(m, eG)
	a = m.M
	if w == 0 {
		cF = 0
		j = cF
		q = e
		r = c
		s = d
		t = g
		u = f
		y = 1729
		k = cF
		goto a
	}
	eH = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[87])))
	eI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cH == 0 {
		goto a7
	}
	eJ = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, w, cG)
	a = m.M
	az = eJ
a8:
	if az != 0 {
		goto a9
	}
	cI = 0
	ag = cI
	D = w
	ah = c
	ai = d
	aj = g
	ak = f
	al = 1729
	am = cI
	an = e
	goto d
a7:
	eK = m.Env.PyObject_GetAttr(m, w, cG)
	a = m.M
	az = eK
	goto a8
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto ab
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cK
	if cK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	aA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aA != 0 {
		goto a5
	}
	j = 0
	q = e
	r = c
	s = d
	t = g
	u = f
	y = 1729
	k = az
	goto a
a6:
	eN = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[88])))
	eO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cM == 0 {
		goto ba
	}
	eP = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, x, cL)
	a = m.M
	aB = eP
bb:
	if aB != 0 {
		goto bc
	}
	cN = 0
	ag = cN
	D = x
	ah = c
	ai = d
	aj = g
	ak = f
	al = 1730
	am = cN
	an = e
	goto d
ba:
	eQ = m.Env.PyObject_GetAttr(m, x, cL)
	a = m.M
	aB = eQ
	goto bb
bc:
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto ac
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	aC = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aC == 0 {
		j = 0
		q = e
		r = c
		s = d
		t = g
		u = f
		y = 1730
		k = aB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = aB
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if cQ < 1073741824 {
		cS = aC
		cT = cQ
		goto Z
	}
	aD = aC
	goto D
}
func Fn6911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dM, b, dN, aK, aL, be, aM, dO, dP, z, aq, dQ, dR, dS, ar int32
	var bf, aN, bg, dT, aO, dU, J, bh, as, dV, dW, dX, bi, bj, bk, dY int32
	var dZ, d0, bl, o, d1, d2, aP, aQ, bm, bn, bo, bp, H, K, bq, br int32
	var bs, k, bt, bu, bv, bw, bx, by, d3, aR, d4, L, bz, bA, d5, d6 int32
	var d7, bB, n, d8, bC, d9, bD, ea, eb, p, aS, bE, ec, bF, ed, bG int32
	var ee, ef, l, bH, bI, eg, bJ, eh, bK, ei, ej, aT, bL, ek, el, em int32
	var en, aU, bM, N, bN, bO, eo, ep, aV, aW, bP, bQ, bR, bS, bT, I int32
	var bU, O, bV, i, bW, bX, bY, bZ, b0, b1, b2, eq, er, b3, b4, b5 int32
	var b6, b7, at, b8, es, b9, et, aX, au, av, aw, ca, ax, d, P, cb int32
	var q, g, h, eu, ev, cc, ew, aY, cd, aZ, ce, a0, cf, a1, cg, ch int32
	var ex, ey, ez, a2, ci, cj, ck, cl, cm, cn, e, ay, co, eA, eB, cp int32
	var cq, az, cr, eC, cs, a3, ct, cu, Q, eD, eE, eF, eG, cv, cw, cx int32
	var eH, eI, eJ, aA, cy, a4, cz, a5, cA, cB, R, S, cC, cD, j, cE int32
	var cF, eK, a6, u, T, eL, eM, cG, cH, cI, cJ, cK, f, c, cL, cM int32
	var cN, cO, a7, cP, aB, eN, U, eO, eP, a8, eQ, eR, eS, eT, cQ, r int32
	var eU, eV, eW, eX, eY, a9, cR, cS, cT, eZ, e0, V, e1, e2, ba, e3 int32
	var e4, e5, cU, s, e6, e7, e8, e9, fa, bb, cV, cW, fb, W, cX, cY int32
	var aC, X, cZ, fc, c0, c1, fd, fe, ff, c2, fg, c3, c4, bc, fh, c5 int32
	var fi, c6, fj, c7, fk, fl, c8, c9, da, db, dc, fm, dd, de, fn, fo int32
	var fp, t, A, B, C, D, df, dg, dh, di, dj, dk, dl, dm, Y, Z int32
	var aa, ab, ac, ad, ae, dn, af, ag, ah, do, ai, aj, ak, al, am, an int32
	var ao, dp, dq, E, F, aD, aE, aF, G, dr, ds, dt, du, dv, dw, dx int32
	var aG, aH, aI, dy, dz, dA, dB, dC, v, w, x, y, dD, dE, dF, dG int32
	var dH, dI, aJ, dJ, dK, dL, ap int32
	var fq int64
	var fr float64
	_, _, _, _, _ = dS, dX, eG, eJ, fp
	bd = 0
	dM = m.G0
	b = dM - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	dN = m.G1
	fq = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fq
	if l3 == bd {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto b
	}
	if aK == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 8099
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as + 106664
	dV = m.G16
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, as+106044, b+48)
	a = m.M
b:
	dL = m.G1
	Fn6255(m, dL+8083, 2413, dL+2714)
	a = m.M
	ap = 0
d:
	m.G0 = b + 112
	return ap
c:
	if y == 0 {
		goto n
	}
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto n
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		goto o
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dG
	if dG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ == 0 {
		ap = w
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dJ {
		ap = w
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dK
	if dK != 0 {
		ap = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ap = w
	goto d
G:
	dC = m.G1
	Fn6255(m, dC+8083, dB, dC+2714)
	a = m.M
	v = dy
	w = 0
	x = dz
	y = dA
	goto c
e:
	dy = 0
	dz = aG
	dA = aH
	dB = aI
	goto G
H:
	dx = 0
	aG = dx
	aH = dx
	aI = 2414
	goto e
q:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aq
	}
	H = 0
	K = o
	bq = b + 108
	br = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	bs = 0
	k = Fn6235(m, K, bq, br, bs)
	a = m.M
	if H == bs {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	bx = 0
	if k != 0 {
		goto as
	}
	aG = bx
	aH = 0
	aI = 2414
	goto e
at:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto au
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bk, dZ)
	a = m.M
	if d0 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bl = Fn6258(m, aO)
	a = m.M
	if bl == 0 {
		goto H
	}
	o = bl
	goto q
av:
	if z == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
s:
	bg = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[42])))
	aO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[90])))
	dU = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aO, dU)
	a = m.M
	if J == 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		o = J
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bh + 1
	o = J
	goto q
E:
	if l2 != 1 {
		goto ap
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bf {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bf + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	aN = ar
	goto s
F:
	aM = 0
	dO = m.G1
	dP = Fn6687(m, l3, l1+l2<<2, b+104, aM, b+100, l2, aK, dO+8099, aM)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dP < aM {
		goto av
	}
	if l2 != 0 {
		aN = z
		goto s
	}
	if z != 0 {
		aN = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq + 8099
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq + 106664
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, aq+106044, b+80)
	a = m.M
	goto b
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = be + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	goto F
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bm + 1
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	H = aQ
	K = aP
	bq = b + 104
	br = 2
	goto ar
as:
	by = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[42])))
	aR = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[91])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aR, d4)
	a = m.M
	if L == 0 {
		goto aA
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		n = L
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bz + 1
	n = L
K:
	d8 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[92])))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bD == 0 {
		goto aB
	}
	ea = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, k, bC)
	a = m.M
	p = ea
aC:
	aS = 0
	if p != 0 {
		goto aD
	}
	bE = 0
	af = aS
	ag = bE
	ah = bE
f:
	do = 0
	ai = af
	aj = ag
	ak = do
	al = do
	am = n
	an = 2416
	ao = ah
L:
	dp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dp {
		E = ai
		F = aj
		aD = ak
		aE = al
		aF = an
		G = ao
		goto t
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dq
	if dq != 0 {
		E = ai
		F = aj
		aD = ak
		aE = al
		aF = an
		G = ao
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	E = ai
	F = aj
	aD = ak
	aE = al
	aF = an
	G = ao
t:
	if E == 0 {
		goto u
	}
	dr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dr {
		goto u
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ds
	if ds != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if F == 0 {
		goto v
	}
	dt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dt {
		goto v
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = du
	if du != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dv {
		goto w
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dw
	if dw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	dy = aE
	dz = aD
	dA = k
	dB = aF
	goto G
M:
	aG = bx
	aH = k
	aI = 2415
	goto e
aA:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aE
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bA, d6)
	a = m.M
	if d7 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bB = Fn6258(m, aR)
	a = m.M
	if bB == 0 {
		goto M
	}
	n = bB
	goto K
aB:
	eb = m.Env.PyObject_GetAttr(m, k, bC)
	a = m.M
	p = eb
	goto aC
aD:
	ec = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[83])))
	ed = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bG == 0 {
		goto aF
	}
	ee = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, p, bF)
	a = m.M
	l = ee
aG:
	if l != 0 {
		goto aH
	}
	af = aS
	ag = p
	ah = 0
	goto f
aF:
	ef = m.Env.PyObject_GetAttr(m, p, bF)
	a = m.M
	l = ef
	goto aG
aH:
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	eg = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[93])))
	eh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eh)+64))
	if bK == 0 {
		goto aI
	}
	ei = m.G1
	ej = m.Env.Py_EnterRecursiveCall(m, ei+14034)
	a = m.M
	if ej == 0 {
		goto aJ
	}
	af = aS
	ag = 0
	ah = l
	goto f
O:
	af = 0
	ag = dn
	ah = l
	goto f
P:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ep = m.G32
	if eo == ep {
		goto aK
	}
	bT = b + 108
	I = 0
	bU = -2147483647
	O = n
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	bV = 0
	i = Fn6235(m, O, bT, bU, bV)
	a = m.M
	if I == bV {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	if i != 0 {
		goto aM
	}
	aG = 0
	aH = k
	aI = 2415
	goto e
aI:
	aU = 0
	bM = m.Env.PyObject_Call(m, l, bJ, aU)
	a = m.M
	if bM == aU {
		dn = aU
		goto O
	}
	N = bM
	goto P
aJ:
	aT = 0
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, l, bJ, aT)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bL != 0 {
		N = bL
		goto P
	}
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek != 0 {
		dn = aT
		goto O
	}
	el = m.G1
	em = m.G24
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	m.Env.PyErr_SetString(m, en, el+52899)
	a = m.M
	af = 0
	ag = aT
	ah = l
	goto f
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bP + 1
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bQ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bQ + 1
aO:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	bT = b + 104
	I = aW
	bU = 2
	O = aV
	goto aL
aM:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eq = m.G11
	if b2 == eq {
		goto aP
	}
	er = m.G13
	if b2 != er {
		goto aQ
	}
aP:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b3 <= 1073741823 {
		goto aR
	}
	ax = 0
	d = i
	P = 0
y:
	cb = 0
	q = ax
	g = cb
	h = cb
z:
	if P != 0 {
		goto aS
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eu != ev {
		goto aT
	}
	if cc <= q {
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ew+q<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cd < 1073741824 {
		a0 = aY
		cf = cd
		goto U
	}
	a1 = aY
V:
	e = a1
	ay = q + 1
aU:
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eA = m.G13
	if co == eA {
		goto aV
	}
	eB = m.G11
	if co != eB {
		goto aW
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cp != 2 {
		Q = cp
		goto W
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cr {
		cs = cq
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cr + 1
	eC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = eC
aX:
	a3 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ct <= 1073741823 {
		a5 = a3
		cA = az
		cB = ct
		goto X
	}
	R = a3
	S = az
Y:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		f = R
		c = S
		goto h
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD == 0 {
		cI = R
		cJ = e
		cK = S
		goto Z
	}
	f = R
	c = S
h:
	if g == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if h == 0 {
		goto B
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		aB = a7
		goto aY
	}
	cP = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	aB = cP
aY:
	eN = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[94])))
	eO = m.G5
	if U != eO {
		goto aZ
	}
	eP = m.G5
	if c != eP {
		goto i
	}
	X = aB
C:
	if 1073741823 < X {
		goto D
	}
	cZ = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	fc = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[53])))
	if f == c0 {
		q = ay
		g = c
		h = f
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fd = m.G27
	if c1 != fd {
		goto a0
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bc = (fe ^ -1) & 1
aa:
	if bc == 0 {
		q = ay
		g = c
		h = f
		goto z
	}
	fh = m.G26
	c5 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < c5 {
		goto a1
	}
	fi = m.G26
	*(*int32)(unsafe.Add(a, uint32(fi))) = c5 + 1
a1:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	fj = m.G26
	if 1073741823 < c6 {
		v = f
		w = fj
		x = c
		y = k
		goto c
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	fk = m.G26
	if c7 != 0 {
		v = f
		w = fk
		x = c
		y = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	fl = m.G26
	v = f
	w = fl
	x = c
	y = k
	goto c
j:
	if ac == 0 {
		E = Y
		F = Z
		aD = aa
		aE = ab
		aF = ad
		G = ae
		goto t
	}
	ai = Y
	aj = Z
	ak = aa
	al = ab
	am = ac
	an = ad
	ao = ae
	goto L
ab:
	Y = dh
	Z = di
	aa = dj
	ab = dk
	ac = dl
	ad = dm
	ae = 0
	goto j
a:
	df = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	dh = 0
	di = 0
	dj = A
	dk = B
	dl = C
	dm = D
	goto ab
ad:
	if 1073741823 < aX {
		ax = au
		d = av
		P = aw
		goto y
	}
	ca = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ca
	if ca != 0 {
		ax = au
		d = av
		P = aw
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ax = au
	d = av
	P = aw
	goto y
aQ:
	b6 = 2415
	b7 = 0
	at = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if at != 0 {
		goto a2
	}
	b8 = 0
	t = i
	A = b7
	B = b8
	C = b8
	D = b6
	goto a
aR:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	b5 = 0
	aX = b4
	au = b5
	av = i
	aw = b5
	goto ad
a2:
	es = *(*int32)(unsafe.Add(a, uint32(at)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(es)+112))
	if b9 == 0 {
		t = i
		A = b7
		B = 0
		C = at
		D = b6
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = et
	au = -1
	av = at
	aw = b9
	goto ad
ae:
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto af
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	db = 2415
	dc = 0
	fm = Fn6738(m)
	a = m.M
	if fm != 0 {
		dh = dc
		di = u
		dj = g
		dk = h
		dl = d
		dm = db
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c8
	dd = m.G1
	if u != 0 {
		goto a3
	}
	de = 29040
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd + de
	fn = m.G34
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, dd+55209, b+32)
	a = m.M
	Y = dc
	Z = u
	aa = g
	ab = h
	ac = d
	ad = db
	ae = 0
	goto j
g:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto ag
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	ck = m.G14
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		cn = ck
		goto a5
	}
	cm = m.G14
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	cn = cm
a5:
	v = h
	w = cn
	x = g
	y = k
	goto c
aS:
	cg = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cg != 0 {
		e = cg
		ay = q
		goto aU
	}
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto g
	}
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = Fn6292(m, ch, ey)
	a = m.M
	if ez != 0 {
		goto a6
	}
	a2 = 0
	ai = a2
	aj = a2
	ak = g
	al = h
	am = d
	an = 2415
	ao = a2
	goto L
U:
	*(*int32)(unsafe.Add(a, uint32(a0))) = cf + 1
	a1 = a0
	goto V
aT:
	if cc <= q {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ce {
		a1 = aZ
		goto V
	}
	a0 = aZ
	cf = ce
	goto U
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
Z:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	f = cI
	c = cK
	goto h
aW:
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j != 0 {
		goto a7
	}
	t = e
	A = g
	B = h
	C = d
	D = 2415
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cB + 1
	R = a5
	S = cA
	goto Y
a8:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cy + 1
a9:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741824 <= cz {
		R = a4
		S = aA
		goto Y
	}
	a5 = a4
	cA = aA
	cB = cz
	goto X
W:
	if Q < 3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eD = m.G1
	eE = m.G34
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, eD+106128, b)
	a = m.M
	t = e
	A = g
	B = h
	C = d
	D = 2415
	goto a
aV:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cu == 2 {
		goto a8
	}
	Q = cu
	goto W
ba:
	cv = 2415
	if Q < 0 {
		t = e
		A = g
		B = h
		C = d
		D = cv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	cw = m.G1
	if Q == 1 {
		goto bb
	}
	cx = 29040
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw + cx
	eH = m.G34
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, cw+55209, b+16)
	a = m.M
	t = e
	A = g
	B = h
	C = d
	D = cv
	goto a
bb:
	cx = 106664
	goto bc
a7:
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	eK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	u = m.T0[a6].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if u == 0 {
		c8 = 0
		goto ae
	}
	T = m.T0[a6].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if T == 0 {
		c8 = 1
		goto ae
	}
	eL = m.T0[a6].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eM = Fn6741(m, eL, 2)
	a = m.M
	if !(0 <= eM) {
		Y = T
		Z = u
		aa = g
		ab = h
		ac = d
		ad = 2415
		ae = j
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		f = T
		c = u
		goto h
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		f = T
		c = u
		goto h
	}
	cI = T
	cJ = j
	cK = u
	goto Z
k:
	t = c
	A = c
	B = f
	C = d
	D = aC
	goto a
ai:
	if cT == 0 {
		goto bd
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	X = eZ
	goto C
i:
	cQ = 2418
	r = m.Env.PyObject_RichCompare(m, c, U, int32(2))
	a = m.M
	if r == 0 {
		aC = cQ
		goto k
	}
	eU = m.G26
	if r == eU {
		goto aj
	}
	eV = m.G14
	if r == eV {
		goto aj
	}
	eW = m.G5
	if r != eW {
		goto be
	}
aj:
	eX = m.G26
	a9 = base.B2i32(r == eX)
bf:
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	if a9 < 0 {
		aC = cQ
		goto k
	}
	cT = a9
	goto ai
aZ:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = m.G25
	if a8 == eQ {
		goto i
	}
	eR = m.G27
	if a8 != eR {
		goto bg
	}
	if c == U {
		X = aB
		goto C
	}
	goto i
bg:
	eS = m.G33
	if a8 != eS {
		goto i
	}
	if c == U {
		X = aB
		goto C
	}
	eT = m.Env.PyUnicode_Equal(m, c, U)
	a = m.M
	cT = base.B2i32(eT != 0)
	goto ai
be:
	eY = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	a9 = eY
	goto bf
bd:
	e0 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[95])))
	e1 = m.G5
	if V != e1 {
		goto bh
	}
	e2 = m.G5
	if c != e2 {
		goto l
	}
	W = 1
m:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto al
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if W == 0 {
		q = ay
		g = c
		h = f
		goto z
	}
	goto D
bi:
	fb = m.Env.PyUnicode_Equal(m, c, V)
	a = m.M
	W = base.B2i32(fb != 0)
	goto m
l:
	cU = 2418
	s = m.Env.PyObject_RichCompare(m, c, V, int32(2))
	a = m.M
	if s == 0 {
		aC = cU
		goto k
	}
	e6 = m.G26
	if s == e6 {
		goto am
	}
	e7 = m.G14
	if s == e7 {
		goto am
	}
	e8 = m.G5
	if s != e8 {
		goto bj
	}
am:
	e9 = m.G26
	bb = base.B2i32(s == e9)
bk:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto an
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cW
	if cW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	if bb < 0 {
		aC = cU
		goto k
	}
	W = bb
	goto m
bh:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = m.G25
	if ba == e3 {
		goto l
	}
	e4 = m.G27
	if ba != e4 {
		goto bl
	}
	if c != V {
		goto l
	}
	W = 1
	goto m
bl:
	e5 = m.G33
	if ba != e5 {
		goto l
	}
	if c != V {
		goto bi
	}
	W = 1
	goto m
bj:
	fa = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bb = fa
	goto bk
a0:
	ff = m.G25
	if c1 == ff {
		fr = *(*float64)(unsafe.Add(a, uint32(f)+8))
		bc = base.F64_ne(fr, float64(0))
		goto aa
	}
	c2 = 0
	fg = m.Env.PyObject_RichCompare(m, f, c0, int32(3))
	a = m.M
	c3 = Fn6765(m, fg)
	a = m.M
	if c2 <= c3 {
		bc = c3
		goto aa
	}
	c4 = 0
	Y = c4
	Z = c4
	aa = c
	ab = f
	ac = d
	ad = 2418
	ae = c2
	goto j
a3:
	de = 106664
	goto a4
}
func Fn7786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, dq, b, dr, aq, ar, aX, ds, dt, x, af, du, dv, dw, ag, aY int32
	var d, aZ, dx, as, dy, W, a0, ah, dz, dA, dB, a1, a2, a3, dC, dD int32
	var dE, a4, j, dF, dG, at, au, a5, a6, a7, a8, X, a9, O, ba, av int32
	var c, bb, bc, bd, be, P, dH, bf, bg, aw, bh, dI, bi, dJ, bj, dK int32
	var dL, Q, bk, bl, dM, bm, dN, ax, dO, Y, bn, bo, dP, dQ, dR, bp int32
	var y, bq, br, bs, dS, bt, dT, bu, dU, dV, k, dW, bv, dX, bw, dY int32
	var dZ, l, bx, by, bz, bA, d0, bB, d1, bC, d2, d3, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, d4, d5, r, bL, bM, d6, bN, d7, bO, d8, d9, n int32
	var ay, ea, bP, eb, bQ, ec, ed, bR, bS, bT, bU, bV, bW, ee, bX, ef int32
	var bY, eg, eh, R, bZ, b0, ei, e, b1, ai, ej, ek, S, b2, b3, az int32
	var b4, b5, b6, T, b7, el, em, en, b8, b9, eo, ca, ep, cb, eq, er int32
	var U, cc, cd, es, et, ce, eu, cf, ev, ew, z, cg, ex, ey, ez, ch int32
	var ci, eA, cj, eB, ck, eC, eD, i, cl, cm, cn, eE, aA, eF, Z, co int32
	var cp, eG, eH, eI, cq, o, eJ, eK, aB, aC, cr, cs, ct, cu, aa, cv int32
	var V, cw, aD, s, cx, cy, cz, cA, aE, cB, cC, eL, aF, eM, ab, cD int32
	var cE, eN, eO, eP, cF, p, eQ, cG, eR, cH, eS, eT, A, cI, cJ, aj int32
	var eU, eV, eW, B, cK, eX, eY, ak, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, ac, cX, cY, cZ, aG, C, D, E, F, c0, aH, q int32
	var t, u, v, c1, c2, c3, c4, c5, c6, c7, c8, aI, aJ, aK, aL, aM int32
	var aN, c9, aO, aP, aQ, aR, aS, da, aT, db, G, H, I, J, K, dc int32
	var dd, de, df, dg, dh, di, f, g, h, dj, al, am, ad, eZ, an, ao int32
	var aU, aV, dk, L, N, dl, dm, w, ap, dn, do, dp, ae int32
	var e0 int64
	_, _ = dw, dB
	aW = 0
	dq = m.G0
	b = dq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	dr = m.G1
	e0 = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e0
	if l3 == aW {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 77316
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 106664
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ah+106044, b)
	a = m.M
b:
	dp = m.G1
	Fn7703(m, dp+77293, 158, dp+2629)
	a = m.M
	ae = 0
f:
	m.G0 = b + 96
	return ae
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		ae = w
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dn {
		ae = w
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = do
	if do != 0 {
		ae = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ae = w
	goto f
g:
	if N == 0 {
		w = L
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		w = L
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		w = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	w = L
	goto d
v:
	if 1073741823 < aV {
		L = an
		N = ao
		goto g
	}
	dk = aV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dk
	if dk != 0 {
		L = an
		N = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	L = an
	N = ao
	goto g
l:
	if ad == 0 {
		L = al
		N = am
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	an = al
	ao = am
	aU = ad
	aV = eZ
	goto v
a:
	dj = m.G1
	Fn7703(m, dj+77293, h, dj+2629)
	a = m.M
	al = 0
	am = f
	ad = g
	goto l
w:
	f = di
	g = 0
	h = 161
	goto a
x:
	di = 0
	goto w
m:
	dF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dG = m.G32
	if dF == dG {
		goto af
	}
	X = j
	a9 = b + 68
	O = 0
	ba = -2147483648
ag:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	c = Fn7697(m, X, a9, ba, av)
	a = m.M
	if O == av {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	P = 0
	if c == P {
		di = P
		goto w
	}
	dH = m.G5
	if c != dH {
		goto ah
	}
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		w = bf
		goto d
	}
	aw = m.G5
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bh
	an = aw
	ao = 0
	aU = aw
	aV = bh
	goto v
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aj
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, a3, dD)
	a = m.M
	if dE == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	a4 = Fn7705(m, as)
	a = m.M
	if a4 == 0 {
		goto x
	}
	j = a4
	goto m
ak:
	if x == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
o:
	aZ = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[97])))
	as = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[98])))
	dy = *(*int32)(unsafe.Add(a, uint32(as)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dx, as, dy)
	a = m.M
	if W == 0 {
		goto ai
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a0 {
		j = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a0 + 1
	j = W
	goto m
t:
	if l2 != 1 {
		goto ae
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aY {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	d = ag
	goto o
u:
	ds = m.G1
	dt = Fn7780(m, l3, l1+l2<<2, b+64, b+60, l2, aq, ds+77316)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dt < 0 {
		goto ak
	}
	if l2 != 0 {
		d = x
		goto o
	}
	if x != 0 {
		d = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 77316
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 106664
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, af+106044, b+32)
	a = m.M
	goto b
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto u
af:
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a5 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a5 + 1
an:
	a6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a6 + 1
ao:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	X = at
	a9 = b + 64
	O = au
	ba = 1
	goto ag
ah:
	dI = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[99])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bj == 0 {
		goto ap
	}
	dK = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	Q = dK
aq:
	if Q != 0 {
		goto ar
	}
	f = P
	g = c
	h = 164
	goto a
ap:
	dL = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	Q = dL
	goto aq
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto A
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	dM = m.G5
	if Q == dM {
		goto h
	}
	bm = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[97])))
	ax = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[100])))
	dO = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dN, ax, dO)
	a = m.M
	if Y == 0 {
		goto as
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		y = Y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn + 1
	y = Y
B:
	bq = m.Env.PyObject_IsInstance(m, d, y)
	a = m.M
	if bq != -1 {
		goto at
	}
	by = y
	bz = 165
au:
	bA = 0
	q = by
	t = bA
	u = bz
	v = bA
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto C
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if t != 0 {
		goto av
	}
	f = v
	g = c
	h = u
	goto a
i:
	if I == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto p
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dd
	if dd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if K == 0 {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < de {
		goto q
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = df
	if df != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if G == 0 {
		f = H
		g = c
		h = J
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		f = H
		g = c
		h = J
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		f = H
		g = c
		h = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f = H
	g = c
	h = J
	goto a
D:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = db
	if db != 0 {
		G = aO
		H = aP
		I = aQ
		J = aS
		K = aT
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	G = aO
	H = aP
	I = aQ
	J = aS
	K = aT
	goto i
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c9 {
		G = aI
		H = aJ
		I = aK
		J = aM
		K = aN
		goto i
	}
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
	aS = aM
	da = c9
	aT = aN
	goto D
F:
	aI = c4
	aJ = c5
	aK = 0
	aL = c6
	aM = c7
	aN = c8
	goto E
h:
	ee = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[101])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bY == 0 {
		goto aw
	}
	eg = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	R = eg
ax:
	if R != 0 {
		goto ay
	}
	f = P
	g = c
	h = 168
	goto a
as:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto G
	}
	dP = m.G20
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bo, dQ)
	a = m.M
	if dR != 0 {
		goto az
	}
	f = P
	g = c
	h = 165
	goto a
G:
	bp = Fn7705(m, ax)
	a = m.M
	if bp != 0 {
		y = bp
		goto B
	}
	f = P
	g = c
	h = 165
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aA:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	r = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483647), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if r != 0 {
		goto aB
	}
	f = 0
	g = c
	h = 167
	goto a
aC:
	d0 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[103])))
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if bC == 0 {
		goto aD
	}
	d2 = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, l, bB, k)
	a = m.M
	bD = d2
aE:
	bE = 0
	if bD < bE {
		q = k
		t = l
		u = bx
		v = bE
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto I
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto j
at:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if bq == 0 {
		goto j
	}
	dS = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[103])))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bu == 0 {
		goto aF
	}
	dU = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	k = dU
aG:
	if k != 0 {
		goto aH
	}
	f = 0
	g = c
	h = 166
	goto a
aF:
	dV = m.Env.PyObject_GetAttr(m, d, bt)
	a = m.M
	k = dV
	goto aG
aH:
	dW = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[99])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bw == 0 {
		goto aI
	}
	dY = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	l = dY
aJ:
	bx = 166
	if l != 0 {
		goto aC
	}
	by = k
	bz = bx
	goto au
aI:
	dZ = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	l = dZ
	goto aJ
aD:
	d3 = m.Env.PyObject_SetAttr(m, l, bB, k)
	a = m.M
	bD = d3
	goto aE
aB:
	d6 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[99])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bO == 0 {
		goto aK
	}
	d8 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	n = d8
aL:
	if n != 0 {
		goto aM
	}
	ay = 0
	c4 = ay
	c5 = ay
	c6 = r
	c7 = 167
	c8 = ay
	goto F
aK:
	d9 = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	n = d9
	goto aL
aM:
	ea = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[102])))
	eb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eb)+76))
	if bQ == 0 {
		goto aN
	}
	ec = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, n, bP, r)
	a = m.M
	bR = ec
aO:
	bS = 0
	if bS <= bR {
		goto aP
	}
	q = n
	t = r
	u = 167
	v = bS
	goto c
aN:
	ed = m.Env.PyObject_SetAttr(m, n, bP, r)
	a = m.M
	bR = ed
	goto aO
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto h
aw:
	eh = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	R = eh
	goto ax
ay:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto L
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	ei = m.G5
	if R != ei {
		goto aQ
	}
	ac = 0
r:
	cX = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < cY {
		al = cX
		am = ac
		ad = c
		goto l
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY + 1
	al = cZ
	am = ac
	ad = c
	goto l
M:
	q = e
	t = 0
	u = az
	v = ai
	goto c
e:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		G = C
		H = e
		I = D
		J = E
		K = F
		goto i
	}
	aH = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		aO = C
		aP = e
		aQ = D
		aR = i
		aS = E
		da = aH
		aT = F
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aI = C
	aJ = e
	aK = D
	aL = i
	aM = E
	aN = F
	goto E
N:
	aG = 0
	C = aG
	D = aG
	E = 176
	F = aG
	goto e
O:
	C = 0
	D = s
	E = 177
	F = aE
	goto e
aR:
	C = 0
	D = s
	E = 174
	F = A
	goto e
aQ:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		f = 0
		g = c
		h = 170
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 + 1
aS:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483647), ai)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	az = 170
	if S == 0 {
		goto M
	}
	b4 = m.Env.PyObject_Size(m, S)
	a = m.M
	if b4 == -1 {
		q = e
		t = S
		u = az
		v = ai
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	T = m.Env.PyLong_FromSsize_t(m, b4)
	a = m.M
	if T == 0 {
		goto M
	}
	b7 = 0
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[104])))
	en = m.Env.PyDict_SetItem(m, e, em, T)
	a = m.M
	if !(b7 <= en) {
		q = e
		t = T
		u = az
		v = b7
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	eo = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[105])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cb == 0 {
		goto aT
	}
	eq = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	U = eq
aU:
	if U != 0 {
		goto aV
	}
	f = e
	g = c
	h = 172
	goto a
aT:
	er = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	U = er
	goto aU
aV:
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto S
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	es = m.G5
	if U == es {
		goto k
	}
	et = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[105])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cf == 0 {
		goto aW
	}
	ev = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	z = ev
aX:
	if z != 0 {
		goto aY
	}
	f = e
	g = c
	h = 173
	goto a
k:
	eA = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[101])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if ck == 0 {
		goto aZ
	}
	eC = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, c, cj)
	a = m.M
	i = eC
a0:
	cl = 174
	if i == 0 {
		f = e
		g = c
		h = cl
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cm + 1
a1:
	cn = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[97])))
	aA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[106])))
	eF = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aA, eF)
	a = m.M
	if Z == 0 {
		goto a2
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		o = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = co + 1
	o = Z
T:
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eK = m.G32
	if eJ == eK {
		goto a3
	}
	aa = o
	cv = b + 68
	V = 0
	cw = -2147483648
a4:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	s = Fn7697(m, aa, cv, cw, aD)
	a = m.M
	if V == aD {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	aE = 0
	if s != 0 {
		goto a5
	}
	cB = 0
	C = cB
	D = cB
	E = 176
	F = aE
	goto e
aW:
	ew = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	z = ew
	goto aX
aY:
	cg = 0
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[107])))
	ez = m.Env.PyDict_SetItem(m, e, ey, z)
	a = m.M
	if !(cg <= ez) {
		q = z
		t = cg
		u = 173
		v = e
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto k
aZ:
	eD = m.Env.PyObject_GetAttr(m, c, cj)
	a = m.M
	i = eD
	goto a0
a2:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto a6
	}
	eG = m.G20
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, cp, eH)
	a = m.M
	if eI == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cq = Fn7705(m, aA)
	a = m.M
	if cq == 0 {
		goto N
	}
	o = cq
	goto T
a3:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cr + 1
a7:
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
a8:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	aa = aB
	cv = b + 64
	V = aC
	cw = 1
	goto a4
a5:
	cC = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[97])))
	aF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[108])))
	eM = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aF, eM)
	a = m.M
	if ab == 0 {
		goto a9
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		p = ab
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD + 1
	p = ab
W:
	eQ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[109])))
	eR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cH == 0 {
		goto ba
	}
	eS = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, p, cG)
	a = m.M
	A = eS
bb:
	if A != 0 {
		goto bc
	}
	C = p
	D = s
	E = 177
	F = aE
	goto e
a9:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bd
	}
	eN = m.G20
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, cE, eO)
	a = m.M
	if eP == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cF = Fn7705(m, aF)
	a = m.M
	if cF == 0 {
		goto O
	}
	p = cF
	goto W
ba:
	eT = m.Env.PyObject_GetAttr(m, p, cG)
	a = m.M
	A = eT
	goto bb
bc:
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	aj = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	B = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[112])))
	if B == 0 {
		goto aR
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cK + 1
be:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[113])))
	ak = m.Env.PyObject_VectorcallMethod(m, eY, b+64, int32(-2147483647), B)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	if ak == 0 {
		f = e
		g = c
		h = cl
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cV {
		ac = e
		goto r
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cW
	if cW != 0 {
		ac = e
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	ac = e
	goto r
av:
	c3 = 0
	c4 = c3
	c5 = v
	c6 = t
	c7 = u
	c8 = c3
	goto F
}
func Fn8664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, dF, dG, dH, dI, bg, aD, dJ, dK, bh, bi int64
	var dL, b, aE, dM, aF, aG, bj, aH, bk, aI, bl, aJ, bm, dN, dO, bn int32
	var dP, bo, dQ, bp, C, dR, aK, dS, aL, dT, ah, bq, aM, aN, br, aO int32
	var bs, aP, bt, dU, bu, dV, bv, D, dW, bw, bx, dX, dY, dZ, n, g int32
	var h, by, aQ, bz, bA, d0, d1, bB, d2, d3, d4, w, ai, bC, bD, bE int32
	var bF, x, d5, d6, d7, y, aR, bG, bH, aj, bI, bJ, bK, bL, bM, bN int32
	var bO, c, i, d8, d9, ea, bP, aS, bQ, bR, bS, eb, ec, ed, ee, ef int32
	var bT, aT, eg, eh, E, p, z, bU, bV, e, bW, bX, bY, ei, ej, bZ int32
	var b0, ak, b1, ek, b2, aU, b3, b4, F, el, em, en, eo, aV, b5, b6 int32
	var b7, ep, eq, er, al, b8, aW, b9, ca, cb, aX, G, H, cc, cd, k int32
	var ce, cf, es, aY, o, I, et, eu, cg, ch, ci, cj, ck, d, j, ev int32
	var cl, cm, ew, ex, ey, cn, ez, co, aZ, eA, eB, cp, cq, cr, cs, eC int32
	var eD, eE, eF, a0, ct, l, eG, cu, cv, eH, eI, eJ, cw, eK, cx, am int32
	var cy, cz, eL, eM, eN, cA, a1, cB, cC, cD, cE, eO, eP, eQ, eR, eS int32
	var eT, cF, cG, eU, J, eV, cH, a2, cI, f, eW, eX, eY, eZ, cJ, cK int32
	var cL, e0, cM, cN, cO, q, e1, e2, e3, cP, e4, e5, a3, an, ao, cQ int32
	var K, L, N, cR, cS, cT, cU, e6, cV, cW, e7, e8, e9, cX, cY, a4 int32
	var a5, a6, a7, cZ, A, O, P, ap, Q, R, S, c0, c1, c2, a8, T int32
	var U, V, W, X, Y, c3, c4, r, s, t, u, v, c5, c6, c7, c8 int32
	var Z, aa, ab, a9, ba, bb, bc, bd, aq, c9, da, db, ac, ad, dc, dd int32
	var de, df, dg, dh, di, ar, as, at, dj, ae, af, B, dk, dl, dm, dn int32
	var au, do, dp, av, dq, dr, aw, ds, dt, ax, du, dv, be, ay, fa, fb int32
	var fc, az, dw, dx, aA, dy, dz, aB, dA, dB, aC, dC, dD, dE, ag int32
	var fd, fe float64
	_, _, _, _, _, _ = dW, dZ, eo, er, e9, fc
	bf = 0
	dL = m.G0
	b = dL - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	aE = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dM
	dF = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dG
	if l3 == 0 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto l
	}
	if aF == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 10400
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29040
	dW = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto ar
	}
	bw = D + 7696
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 3 {
		goto at
	}
	bx = 4
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, D+106044, b)
	a = m.M
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aA == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dy {
		goto m
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz
	if dz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aB == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aC == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	dE = m.G1
	Fn8548(m, dE+10390, 73, dE+1614)
	a = m.M
	ag = 0
e:
	m.G0 = b + 160
	return ag
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if az == 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dw {
		goto d
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dx
	if dx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay + 10400
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay + 29040
	fa = m.G16
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, ay+106044, b+80)
	a = m.M
	goto l
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+148))
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 1
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bz + 1
aw:
	bA = 0
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[117])))
	bB = Fn8655(m, aQ, d1)
	a = m.M
	if bA <= bB {
		goto ax
	}
	ar = 87
	as = g
	at = h
q:
	dj = m.G1
	Fn8548(m, dj+10390, ar, dj+1614)
	a = m.M
	ae = as
	af = at
	B = bA
J:
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dk {
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dl
	if dl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto L
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	au = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if au == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < do {
		goto r
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dp
	if dp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if av == 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aw == 0 {
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ds {
		goto t
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	if dt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ax == 0 {
		ag = B
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		ag = B
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		ag = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ag = B
	goto e
E:
	switch l2 + -3 {
	case 0:
		aM = 0
		goto M
	case 1:
		goto ay
	default:
		goto aq
	}
F:
	dN = m.G1
	dO = Fn8649(m, l3, l1+l2<<2, b+112, b+144, l2, aF, dN+10400)
	a = m.M
	if dO < 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bn != 0 {
		C = bn
		goto az
	}
	dP = m.G14
	bo = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bo {
		goto aA
	}
	dQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bo + 1
aA:
	bp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	C = bp
az:
	if 2 < uint32(l2) {
		n = C
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if dR != 0 {
		goto aB
	}
	be = l2
	goto p
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bm {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bm + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	goto F
H:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bl + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	goto G
I:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH
	goto H
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bj {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bj + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	goto I
aB:
	aK = l2 + 1
	if aK == 3 {
		n = C
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b+144+aK<<2)))
	if dS == 0 {
		be = aK
		goto p
	}
	aL = l2 + 2
	if aL == 3 {
		n = C
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b+144+aL<<2)))
	if dT == 0 {
		be = aL
		goto p
	}
	n = C
	goto a
M:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < br {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = br + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bs {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bs + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	if aM != 0 {
		n = aM
		goto a
	}
	dU = m.G14
	bu = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < bu {
		goto aJ
	}
	dV = m.G14
	*(*int32)(unsafe.Add(a, uint32(dV))) = bu + 1
aJ:
	bv = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	n = bv
	goto a
ay:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bq {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bq + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ah
	aM = ah
	goto M
ar:
	bw = D + 8377
	goto as
at:
	bx = 3
	goto au
ax:
	if bB == 0 {
		goto aL
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[118])))
	d4 = m.G5
	w = m.Env.PyNumber_Power(m, d3, aQ, d4)
	a = m.M
	if w != 0 {
		goto aM
	}
	ar = 88
	as = g
	at = h
	goto q
N:
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto O
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	if ad == 0 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < de {
		goto u
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = df
	if df != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	if ac == 0 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dg {
		goto v
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dh
	if dh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	di = m.G1
	Fn8548(m, di+10390, da, di+1614)
	a = m.M
	ae = c9
	af = db
	B = 0
	goto J
w:
	aq = a9
	c9 = ba
	da = bb
	db = bc
	ac = bd
	ad = 0
	goto N
b:
	ae = Z
	af = aa
	B = ab
	goto J
f:
	if v == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if u == 0 {
		Z = r
		aa = s
		ab = t
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		Z = r
		aa = s
		ab = t
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		Z = r
		aa = s
		ab = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	Z = r
	aa = s
	ab = t
	goto b
y:
	c3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c3 {
		r = U
		s = V
		t = W
		u = X
		v = Y
		goto f
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c4
	if c4 != 0 {
		r = U
		s = V
		t = W
		u = X
		v = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	r = U
	s = V
	t = W
	u = X
	v = Y
	goto f
g:
	c0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c0 {
		goto P
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c1
	if c1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	c2 = m.G1
	Fn8548(m, c2+10390, ap, c2+1614)
	a = m.M
	a8 = 0
	if O == a8 {
		r = P
		s = Q
		t = a8
		u = R
		v = S
		goto f
	}
	T = O
	U = P
	V = Q
	W = a8
	X = R
	Y = S
	goto y
c:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = m.G27
	ea = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[119])))
	if d8 != d9 {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aS&1 == 0 {
		goto aN
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		p = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
	p = c
Q:
	z = Fn8666(m, i, p)
	a = m.M
	if z == 0 {
		a4 = p
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	e = m.Env.PyNumber_Divmod(m, z, c)
	a = m.M
	if e == 0 {
		cY = z
		goto S
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = m.G13
	if bY == ei {
		goto aO
	}
	ej = m.G11
	if bY != ej {
		goto aP
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bZ != 2 {
		F = bZ
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		b2 = b0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b1 + 1
	ek = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = ek
aQ:
	aU = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b3 <= 1073741823 {
		ca = ak
		cb = b3
		aX = aU
		goto V
	}
	G = ak
	H = aU
W:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		d = G
		j = H
		goto h
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd == 0 {
		ci = e
		cj = G
		ck = H
		goto X
	}
	d = G
	j = H
h:
	ev = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[117])))
	if j == cl {
		goto aR
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ew = m.G27
	if cm != ew {
		goto aS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = ex & 1
Y:
	if aZ == 0 {
		f = d
		goto B
	}
aR:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G27
	if eA != eB {
		goto aT
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cp&1 == 0 {
		goto aU
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		l = c
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cq + 1
	l = c
Z:
	eG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[117])))
	if l != cu {
		goto aV
	}
	am = 1
C:
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	if am == 0 {
		f = d
		goto B
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eM = m.G27
	eN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[120])))
	if eL != eM {
		goto aW
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a1&1 == 0 {
		goto aX
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		f = d
		goto B
	}
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	cH = d
	a2 = cC
aY:
	if 1073741823 < a2 {
		goto ab
	}
	cI = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	f = cH
B:
	eW = m.G26
	if n == eW {
		goto ac
	}
	eX = m.G14
	if n == eX {
		goto ac
	}
	eY = m.G5
	if n != eY {
		goto aZ
	}
ac:
	eZ = m.G26
	cL = base.B2i32(n == eZ)
a0:
	e0 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[117])))
	if cL == 0 {
		goto a1
	}
	cN = Fn8667(m, f, cM)
	a = m.M
	if cN != 0 {
		q = cN
		goto ad
	}
a2:
	K = 98
	L = f
	N = 0
i:
	cR = m.G1
	Fn8548(m, cR+10390, K, cR+1614)
	a = m.M
	T = L
	U = c
	V = i
	W = 0
	X = N
	Y = j
	goto y
ae:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	c = bN
	i = bO
	goto c
aL:
	x = m.Env.PyNumber_Negative(m, aQ)
	a = m.M
	if x != 0 {
		goto a3
	}
	ar = 90
	as = g
	at = h
	goto q
aM:
	ai = Fn8665(m, g, w, 1)
	a = m.M
	if ai == 0 {
		a9 = w
		ba = g
		bb = 88
		bc = h
		bd = 0
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto af
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		c = ai
		i = h
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF == 0 {
		bM = g
		bN = ai
		bO = h
		goto ae
	}
	c = ai
	i = h
	goto c
a3:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[118])))
	d7 = m.G5
	y = m.Env.PyNumber_Power(m, d6, x, d7)
	a = m.M
	if y == 0 {
		aR = 0
		A = x
		O = aR
		P = g
		ap = 90
		Q = h
		R = aR
		S = aR
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto ag
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	aj = Fn8665(m, h, y, 1)
	a = m.M
	if aj == 0 {
		a9 = y
		ba = g
		bb = 90
		bc = h
		bd = 0
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto ah
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bK <= 1073741823) {
		c = g
		i = aj
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		c = g
		i = aj
		goto c
	}
	bM = h
	bN = g
	bO = aj
	goto ae
j:
	if E != 0 {
		p = E
		goto Q
	}
	ar = 94
	as = c
	at = i
	goto q
a4:
	eh = m.Env.PyLong_FromLong(m, int32(uint32(aT)>>1))
	a = m.M
	E = eh
	goto j
z:
	eg = m.Env.PyNumber_Rshift(m, c, bP)
	a = m.M
	E = eg
	goto j
aN:
	bR = aS & 2
	bS = int32(uint32(aS) >> 3)
	if bS == 1 {
		goto a5
	}
	if bS != 2 {
		goto a6
	}
	dH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	dI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bg = dH<<30 | dI
	if bR != 0 {
		goto a7
	}
	aD = bg
a8:
	if aD < 0 {
		goto z
	}
	eb = m.Env.PyLong_FromLongLong(m, int64(uint64(aD)>>1))
	a = m.M
	E = eb
	goto j
a5:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bR != 0 {
		goto a9
	}
	aT = bT
ba:
	if 0 <= aT {
		goto a4
	}
	goto z
a6:
	ec = m.G27
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+48))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+48))
	ef = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	E = ef
	goto j
a7:
	aD = 0 - bg
	goto a8
a9:
	aT = 0 - bT
	goto ba
D:
	cZ = 0
	A = a5
	O = cZ
	P = c
	ap = a6
	Q = i
	R = a7
	S = cZ
	goto g
A:
	a5 = a4
	a6 = 94
	a7 = 0
	goto D
S:
	a9 = cY
	ba = c
	bb = 94
	bc = i
	bd = 0
	goto w
ai:
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto aj
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	e6 = Fn8547(m)
	a = m.M
	if e6 != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	cV = m.G1
	if o != 0 {
		goto bc
	}
	cW = 29040
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV + cW
	e7 = m.G34
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, cV+55209, b+64)
	a = m.M
bb:
	if o != 0 {
		cY = o
		goto S
	}
	cX = m.G1
	Fn8548(m, cX+10390, 94, cX+1614)
	a = m.M
	Z = c
	aa = i
	ab = 0
	goto b
X:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	d = cj
	j = ck
	goto h
aP:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k == 0 {
		a4 = e
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto ak
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	es = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(es)+112))
	o = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if o != 0 {
		goto be
	}
	cS = 0
	goto ai
V:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cb + 1
	G = ca
	H = aX
	goto W
bf:
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b8 + 1
bg:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= b9 {
		G = al
		H = aW
		goto W
	}
	ca = al
	cb = b9
	aX = aW
	goto V
U:
	if F < 3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	el = m.G1
	em = m.G34
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, el+106128, b+32)
	a = m.M
	a4 = e
	goto A
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b4 == 2 {
		goto bf
	}
	F = b4
	goto U
bh:
	aV = 0
	b5 = 94
	if F < aV {
		a5 = e
		a6 = b5
		a7 = aV
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	b6 = m.G1
	if F == 1 {
		goto bi
	}
	b7 = 29040
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6 + b7
	ep = m.G34
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, b6+55209, b+48)
	a = m.M
	a5 = e
	a6 = b5
	a7 = aV
	goto D
bi:
	b7 = 106664
	goto bj
be:
	I = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if I == 0 {
		cS = 1
		goto ai
	}
	et = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	eu = Fn8542(m, et, 2)
	a = m.M
	if !(0 <= eu) {
		aq = o
		c9 = c
		da = 94
		db = i
		ac = k
		ad = I
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		d = o
		j = I
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		d = o
		j = I
		goto h
	}
	ci = k
	cj = o
	ck = I
	goto X
al:
	K = 95
	L = d
	N = ct
	goto i
aS:
	ey = m.G25
	if cm == ey {
		fd = *(*float64)(unsafe.Add(a, uint32(j)+8))
		aZ = base.F64_eq(fd, float64(0))
		goto Y
	}
	cn = 0
	ez = m.Env.PyObject_RichCompare(m, j, cl, int32(2))
	a = m.M
	co = Fn8656(m, ez)
	a = m.M
	if co < cn {
		ct = cn
		goto al
	}
	aZ = co
	goto Y
am:
	if a0 != 0 {
		l = a0
		goto Z
	}
	ct = 0
	goto al
aT:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[119])))
	eF = m.Env.PyNumber_And(m, c, eE)
	a = m.M
	a0 = eF
	goto am
aU:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cp&2 == 0 {
		cs = cr
		goto bk
	}
	cs = 1073741824 - cr
bk:
	eC = m.Env.PyLong_FromLong(m, cs&1)
	a = m.M
	a0 = eC
	goto am
aV:
	cv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eH = m.G27
	if cv == eH {
		eI = *(*int32)(unsafe.Add(a, uint32(l)+8))
		am = eI & 1
		goto C
	}
	eJ = m.G25
	if cv == eJ {
		fe = *(*float64)(unsafe.Add(a, uint32(l)+8))
		am = base.F64_eq(fe, float64(0))
		goto C
	}
	cw = 0
	eK = m.Env.PyObject_RichCompare(m, l, cu, int32(2))
	a = m.M
	cx = Fn8656(m, eK)
	a = m.M
	if cw <= cx {
		am = cx
		goto C
	}
	A = l
	O = d
	P = c
	ap = 95
	Q = i
	R = cw
	S = j
	goto g
k:
	if J != 0 {
		goto bl
	}
	K = 96
	L = d
	N = 0
	goto i
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cD != 0 {
		goto bn
	}
	cG = cF
bo:
	eU = m.Env.PyLong_FromLong(m, cG&-2)
	a = m.M
	J = eU
	goto k
aW:
	eT = m.Env.PyNumber_InPlaceAnd(m, d, cA)
	a = m.M
	J = eT
	goto k
aX:
	cD = a1 & 2
	cE = int32(uint32(a1) >> 3)
	if cE == 1 {
		goto bm
	}
	if cE != 2 {
		goto bp
	}
	dJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bh = dJ<<30 | dK
	if cD != 0 {
		goto bq
	}
	bi = bh
br:
	eO = m.Env.PyLong_FromLongLong(m, bi&-2)
	a = m.M
	J = eO
	goto k
bp:
	eP = m.G27
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+48))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+52))
	eS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	J = eS
	goto k
bq:
	bi = 0 - bh
	goto br
bn:
	cG = 0 - cF
	goto bo
bl:
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = J
	a2 = eV
	goto aY
aZ:
	cJ = 0
	cK = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cJ <= cK {
		cL = cK
		goto a0
	}
	K = 98
	L = f
	N = cJ
	goto i
ad:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e2 = m.G27
	if e1 != e2 {
		goto bs
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e3&2 != 0 {
		goto bt
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		an = f
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cP + 1
	an = f
an:
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ao != 0 {
		goto bu
	}
	A = an
	O = f
	P = c
	ap = 99
	Q = i
	R = q
	S = j
	goto g
a1:
	cO = Fn8667(m, i, cM)
	a = m.M
	if cO == 0 {
		goto a2
	}
	q = cO
	goto ad
ao:
	if a3 != 0 {
		an = a3
		goto an
	}
	K = 99
	L = f
	N = q
	goto i
bs:
	e5 = m.Env.PyNumber_Absolute(m, f)
	a = m.M
	a3 = e5
	goto ao
bt:
	e4 = Fn8651(m, f)
	a = m.M
	a3 = e4
	goto ao
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = q
	T = f
	U = c
	V = i
	W = ao
	X = q
	Y = j
	goto y
bc:
	cW = 106664
	goto bd
}
func Fn9629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dc, b, aS, dd, an, aT, aE, aU, aF, aV, de, df, aG, aW, aH, aX int32
	var ao, dg, dh, di, dj, dk, aY, aI, aJ, aZ, dl, a0, a1, aK, x, y int32
	var dm, dn, do, dp, a2, f, c, a3, ap, aq, a4, a5, a6, a7, a8, dq int32
	var dr, ds, dt, o, aL, a9, du, dv, ba, ar, bb, dw, dx, bc, bd, dy int32
	var dz, dA, dB, dC, dD, dE, dF, i, be, bf, dG, dH, bg, dI, as, z int32
	var k, bh, bi, bj, dJ, dK, dL, dM, dN, dO, dP, dQ, bk, bl, dR, A int32
	var B, aM, at, S, bm, bn, bo, C, e, h, l, bp, bq, br, bs, dS int32
	var dT, D, aN, bt, bu, bv, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bw int32
	var d3, aO, d4, T, bx, by, d5, d6, d7, bz, p, d8, d9, aP, aQ, bA int32
	var bB, bC, bD, E, U, bE, bF, au, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, ea, bR, F, g, bS, bT, G, bU, bV, bW, bX, bY, bZ int32
	var b0, eb, ec, ed, ee, q, b1, b2, b3, b4, ef, eg, eh, ei, v, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, d, cd, ce, cf, cg, ej, ek, el, em int32
	var w, aR, en, ch, ci, cj, ck, cl, cm, eo, ep, cn, av, co, eq, er int32
	var cp, cq, es, et, eu, ev, ew, ex, ey, ez, j, cr, eA, eB, cs, eC int32
	var H, n, aw, ct, cu, cv, eD, eE, eF, eG, eH, eI, eJ, eK, cw, cx int32
	var eL, I, J, ax, V, cy, cz, cA, cB, cC, cD, cE, cF, W, X, K int32
	var Y, Z, aa, cG, cH, ab, ac, ad, ae, af, cI, cJ, r, s, t, u int32
	var L, N, O, P, Q, R, cK, ag, ah, ay, ai, aj, ak, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, az, cV, cW, aA, cX, cY, al, aB, eM int32
	var eN, eO, aC, cZ, c0, aD, c1, c2, c3, am int32
	var eP, eQ, eR, c4, c5, eS, eT, c6, c7, eU, eV, c8, c9 int64
	var da, eW, eX, db, eY float64
	_, _ = di, eO
	dc = m.G0
	b = dc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aS = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	eP = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	if l3 == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto y
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto z
	case 2:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 44815
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 29040
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ao+106044, b)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	c3 = m.G1
	Fn9508(m, c3+44809, 274, c3+2456)
	a = m.M
	am = 0
i:
	m.G0 = b + 80
	return am
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c0
	if c0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 44815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 29040
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aB+106044, b+32)
	a = m.M
	goto g
ai:
	al = x + 2
	goto b
aj:
	al = x + 3
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
ak:
	ap = m.Env.PyObject_Size(m, f)
	a = m.M
	if ap != -1 {
		goto al
	}
	aq = 0
	L = aq
	N = aq
	O = 275
	P = c
	Q = aq
	R = aq
c:
	cK = m.G1
	Fn9508(m, cK+44809, O, cK+2456)
	a = m.M
	ag = L
	ah = N
	ay = P
	ai = 0
	aj = Q
	ak = R
am:
	if ah == 0 {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cN {
		goto q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO
	if cO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ag == 0 {
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto r
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	cT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cT {
		goto A
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU
	if cU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 0 {
		am = ai
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		am = ai
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		am = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	am = ai
	goto i
B:
	aY = (2 - l2) & 3
	if aY == 0 {
		aK = l2
		goto an
	}
	aI = l2
	aJ = b + 56 + l2<<2
	aZ = aY
ao:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dl == 0 {
		al = aI
		goto b
	}
	a0 = aI + 1
	a1 = aZ + -1
	if a1 != 0 {
		aI = a0
		aJ = aJ + 4
		aZ = a1
		goto ao
	}
	aK = a0
an:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = aK
	y = b + 56 + aK<<2
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if dm == 0 {
		al = x
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dn != 0 {
		goto aq
	}
	al = x + 1
	goto b
af:
	dj = m.G1
	dk = Fn9587(m, l3, aT, b+64, b+56, l2, an, dj+44815)
	a = m.M
	if dk < 0 {
		goto g
	}
	goto B
y:
	if l2 != 2 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto j
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	de = m.G1
	df = Fn9587(m, l3, aT, b+64, b+56, l2, an, de+44815)
	a = m.M
	if df < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto B
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto z
aq:
	do = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if do == 0 {
		goto ai
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dp == 0 {
		goto aj
	}
	a2 = x + 4
	if a2 != 2 {
		x = a2
		y = y + 16
		goto ap
	}
	goto j
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto C
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	o = dq
D:
	if o != 0 {
		goto aw
	}
	aL = 0
	L = aL
	N = c
	O = 277
	P = c
	Q = aL
	R = aL
	goto c
C:
	if a6 == 0 {
		goto ax
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if dr != 0 {
		ds = Fn9621(m, f, c)
		a = m.M
		o = ds
		goto D
	}
ax:
	dt = Fn9622(m, f, c)
	a = m.M
	o = dt
	goto D
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G27
	dv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[123])))
	if a9 != du {
		goto ay
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&1 == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aA:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[124])))
	as = ar
	z = dx
	k = c
aB:
	if as&1 == 0 {
		goto aC
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		at = z
		S = k
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bh + 1
	at = z
	S = k
E:
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	bo = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if bo != 0 {
		goto aD
	}
	L = at
	N = c
	O = 280
	P = c
	Q = 0
	R = o
	goto c
a:
	L = r
	N = c
	O = t
	P = s
	Q = u
	R = o
	goto c
u:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	r = ac
	s = ad
	t = ae
	u = af
	goto a
k:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if W == 0 {
		r = X
		s = Y
		t = Z
		u = aa
		goto a
	}
	ab = W
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto u
d:
	if A != 0 {
		at = A
		S = B
		goto E
	}
	aM = 0
	W = aM
	X = aM
	K = B
	Y = c
	Z = 279
	aa = aM
	goto k
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bi != 0 {
		goto aF
	}
	bl = bk
aG:
	dR = m.Env.PyLong_FromLong(m, bl+1)
	a = m.M
	A = dR
	B = k
	goto d
aH:
	dO = m.G25
	if bf != dO {
		goto aI
	}
	eW = *(*float64)(unsafe.Add(a, uint32(i)+8))
	dP = m.Env.PyFloat_FromDouble(m, base.F64_add(eW, float64(1)))
	a = m.M
	A = dP
	B = i
	goto d
l:
	if i != 0 {
		goto aJ
	}
	be = 0
	L = be
	N = c
	O = 279
	P = c
	Q = be
	R = o
	goto c
ay:
	dD = m.G25
	if a9 != dD {
		goto aK
	}
	da = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dE = m.Env.PyFloat_FromDouble(m, base.F64_add(da, da))
	a = m.M
	i = dE
	goto l
az:
	if ar&-8 != 8 {
		goto aL
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar&2 != 0 {
		goto aM
	}
	bd = bc
aN:
	dy = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bd)<<1)
	a = m.M
	i = dy
	goto l
aL:
	dz = m.G27
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	dC = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, ba, c)
	a = m.M
	i = dC
	goto l
aM:
	bd = 0 - bc
	goto aN
aK:
	dF = m.Env.PyNumber_Multiply(m, ba, c)
	a = m.M
	i = dF
	goto l
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G27
	dH = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[124])))
	if bf != dG {
		goto aH
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = dI
	z = bg
	k = i
	goto aB
aC:
	bi = as & 2
	bj = int32(uint32(as) >> 3)
	if bj == 1 {
		goto aE
	}
	if bj != 2 {
		goto aO
	}
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	c4 = eQ<<30 | eR
	if bi != 0 {
		goto aP
	}
	c5 = c4
aQ:
	dJ = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	A = dJ
	B = k
	goto d
aO:
	dK = m.G27
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, k, z)
	a = m.M
	A = dN
	B = k
	goto d
aP:
	c5 = 0 - c4
	goto aQ
aI:
	dQ = m.Env.PyNumber_Add(m, i, bg)
	a = m.M
	A = dQ
	B = i
	goto d
aF:
	bl = 0 - bk
	goto aG
aD:
	C = bo
	e = at
	h = c
	l = 0
aR:
	bp = Fn9630(m, e, C)
	a = m.M
	if 0 <= bp {
		goto aS
	}
	ab = C
	ac = e
	ad = h
	ae = 280
	af = l
	goto u
H:
	r = e
	s = h
	t = 283
	u = g
	goto a
I:
	ab = cF
	ac = e
	ad = h
	ae = 283
	af = g
	goto u
J:
	L = cD
	N = c
	O = cE
	P = d
	Q = g
	R = o
	goto c
aT:
	cD = ax
	cE = 280
	goto J
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if bp == 0 {
		goto aU
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dS = m.G27
	dT = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[124])))
	if bs != dS {
		goto aV
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN&1 == 0 {
		goto aW
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		g = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	g = D
L:
	if l == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	G = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if G == 0 {
		goto H
	}
	bU = Fn9630(m, g, G)
	a = m.M
	if bU < 0 {
		cF = G
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if bU != 0 {
		goto aX
	}
	d = e
m:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+52))
	cf = *(*int32)(unsafe.Add(a, uint32(cd)+56))
	if cf == 0 {
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg == 0 {
		goto N
	}
	ej = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	w = ej
O:
	if w != 0 {
		goto aY
	}
	r = d
	s = h
	t = 286
	u = g
	goto a
e:
	if F != 0 {
		g = F
		goto L
	}
	r = e
	s = h
	t = 282
	u = l
	goto a
w:
	r = e
	s = h
	t = 292
	u = l
	goto a
P:
	ag = e
	ah = c
	ay = h
	ai = bR
	aj = l
	ak = o
	goto am
aZ:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bu != 0 {
		goto a0
	}
	bQ = bP
a1:
	ea = m.Env.PyLong_FromLong(m, bQ+1)
	a = m.M
	F = ea
	goto e
aU:
	d2 = m.Env.PyObject_SetItem(m, f, h, o)
	a = m.M
	if 0 <= d2 {
		goto a2
	}
	r = e
	s = h
	t = 291
	u = l
	goto a
aV:
	dZ = m.G25
	if bs != dZ {
		goto a3
	}
	eX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d0 = m.Env.PyFloat_FromDouble(m, base.F64_add(eX, float64(1)))
	a = m.M
	F = d0
	goto e
aW:
	bu = aN & 2
	bv = int32(uint32(aN) >> 3)
	if bv == 1 {
		goto aZ
	}
	if bv != 2 {
		goto a4
	}
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c6 = eS<<30 | eT
	if bu != 0 {
		goto a5
	}
	c7 = c6
a6:
	dU = m.Env.PyLong_FromLongLong(m, c7+1)
	a = m.M
	F = dU
	goto e
a4:
	dV = m.G27
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	F = dY
	goto e
a5:
	c7 = 0 - c6
	goto a6
a3:
	d1 = m.Env.PyNumber_Add(m, e, D)
	a = m.M
	F = d1
	goto e
a2:
	bw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[125])))
	aO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[126])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if T == 0 {
		goto a7
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		p = T
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bx + 1
	p = T
Q:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d9 = m.G32
	if d8 == d9 {
		goto a8
	}
	E = 0
	U = p
	bE = -2147483645
	bF = b + 64 | 4
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	au = Fn9507(m, U, bF, bE)
	a = m.M
	if E == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if au == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		bR = bM
		goto P
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	bR = bO
	goto P
a7:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ba
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, by, d6)
	a = m.M
	if d7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bz = Fn9517(m, aO)
	a = m.M
	if bz == 0 {
		goto w
	}
	p = bz
	goto Q
a8:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bA {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bA + 1
bb:
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bB + 1
bc:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	E = aQ
	U = aP
	bE = 4
	bF = b + 64
	goto a9
a0:
	bQ = 0 - bP
	goto a1
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if bZ == 0 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 == 0 {
		goto U
	}
	eb = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	q = eb
V:
	if q == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+56))
	if b3 == 0 {
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto W
	}
	ef = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	v = ef
X:
	if v == 0 {
		cF = q
		goto I
	}
	b5 = Fn9606(m, q, v)
	a = m.M
	if 0 <= b5 {
		goto bd
	}
	W = q
	X = e
	K = v
	Y = h
	Z = 283
	aa = g
	goto k
U:
	if bY == 0 {
		goto be
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if ec != 0 {
		ed = Fn9621(m, f, e)
		a = m.M
		q = ed
		goto V
	}
be:
	ee = Fn9622(m, f, e)
	a = m.M
	q = ee
	goto V
W:
	if b2 == 0 {
		goto bf
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if eg != 0 {
		eh = Fn9621(m, f, g)
		a = m.M
		v = eh
		goto X
	}
bf:
	ei = Fn9622(m, f, g)
	a = m.M
	v = ei
	goto X
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if b5 != 0 {
		d = e
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ca + 1
bg:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		d = g
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		d = g
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
	goto m
N:
	if ce == 0 {
		goto bh
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if ek != 0 {
		el = Fn9621(m, f, d)
		a = m.M
		w = el
		goto O
	}
bh:
	em = Fn9622(m, f, d)
	a = m.M
	w = em
	goto O
aY:
	aR = 0
	en = m.Env.PyObject_SetItem(m, f, h, w)
	a = m.M
	if !(aR <= en) {
		W = aR
		X = d
		K = w
		Y = h
		Z = 286
		aa = g
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		goto aa
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
bi:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = m.G27
	ep = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[123])))
	if cm != eo {
		goto bj
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av&1 == 0 {
		goto bk
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
bl:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[124])))
	H = er
	n = d
	aw = av
bm:
	if aw&1 == 0 {
		goto bn
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		ax = H
		V = n
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ct + 1
	ax = H
	V = n
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cC = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if cC != 0 {
		C = cC
		e = ax
		h = d
		l = g
		goto aR
	}
	goto aT
f:
	if I != 0 {
		ax = I
		V = J
		goto ac
	}
	W = aR
	X = d
	K = J
	Y = d
	Z = 288
	aa = g
	goto k
bo:
	cw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cu != 0 {
		goto bp
	}
	cx = cw
bq:
	eL = m.Env.PyLong_FromLong(m, cx+1)
	a = m.M
	I = eL
	J = n
	goto f
br:
	eI = m.G25
	if cr != eI {
		goto bs
	}
	eY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	eJ = m.Env.PyFloat_FromDouble(m, base.F64_add(eY, float64(1)))
	a = m.M
	I = eJ
	J = j
	goto f
n:
	if j != 0 {
		goto bt
	}
	cD = d
	cE = 288
	goto J
bj:
	ex = m.G25
	if cm != ex {
		goto bu
	}
	db = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ey = m.Env.PyFloat_FromDouble(m, base.F64_add(db, db))
	a = m.M
	j = ey
	goto n
bk:
	if av&-8 != 8 {
		goto bv
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av&2 != 0 {
		goto bw
	}
	cq = cp
bx:
	es = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cq)<<1)
	a = m.M
	j = es
	goto n
bv:
	et = m.G27
	eu = *(*int32)(unsafe.Add(a, uint32(et)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	ew = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, cn, d)
	a = m.M
	j = ew
	goto n
bw:
	cq = 0 - cp
	goto bx
bu:
	ez = m.Env.PyNumber_Multiply(m, cn, d)
	a = m.M
	j = ez
	goto n
bt:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eA = m.G27
	eB = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[124])))
	if cr != eA {
		goto br
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = cs
	n = j
	aw = eC
	goto bm
bn:
	cu = aw & 2
	cv = int32(uint32(aw) >> 3)
	if cv == 1 {
		goto bo
	}
	if cv != 2 {
		goto by
	}
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	c8 = eU<<30 | eV
	if cu != 0 {
		goto bz
	}
	c9 = c8
bA:
	eD = m.Env.PyLong_FromLongLong(m, c9+1)
	a = m.M
	I = eD
	J = n
	goto f
by:
	eE = m.G27
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, n, H)
	a = m.M
	I = eH
	J = n
	goto f
bz:
	c9 = 0 - c8
	goto bA
bs:
	eK = m.Env.PyNumber_Add(m, j, cs)
	a = m.M
	I = eK
	J = j
	goto f
bp:
	cx = 0 - cw
	goto bq
}
func Fn10252(m *base.Module) int32 {
	a := m.M
	var aL, b, T, c, F, aM, aN, aO, aP, aQ, U, w, aR, V, aS, aT int32
	var aU, aV, W, G, aW, aX, aY, aZ, a0, X, H, a1, a2, a3, a4, a5 int32
	var Y, I, a6, a7, a8, a9, ba, Z, d, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, aa, J, bu, bv int32
	var bw, bx, by, ab, K, bz, bA, bB, bC, bD, ac, L, bE, bF, bG, bH int32
	var bI, ad, N, bJ, bK, bL, bM, bN, ae, r, bO, bP, bQ, bR, bS, bT int32
	var bU, af, s, bV, bW, bX, bY, bZ, b0, b1, ag, x, b2, b3, b4, b5 int32
	var b6, b7, ah, y, b8, b9, ca, cb, cc, cd, ai, i, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, aj, z, cn, co, cp, cq, cr, cs, ak, A, ct int32
	var cu, cv, cw, cx, cy, al, o, cz, cA, cB, cC, cD, cE, cF, cG, am int32
	var O, cH, cI, cJ, cK, cL, an, j, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, ao, t, cV, cW, cX, cY, cZ, c0, c1, ap, P, c2, c3, c4, c5 int32
	var c6, aq, p, c7, c8, c9, da, db, dc, dd, ar, B, de, df, dg, dh int32
	var di, dj, as, g, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, at int32
	var C, dv, dw, dx, dy, dz, dA, au, u, dB, dC, dD, dE, dF, dG, dH int32
	var av, D, dI, dJ, dK, dL, dM, dN, aw, k, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, ax, l, dX, dY, dZ, d0, d1, d2, d3, d4, d5, ay, f int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, az, n, ej int32
	var ek, el, em, en, eo, ep, eq, er, aA, h, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, aB, q, eC, eD, eE, eF, eG, eH, eI, eJ, aC, e int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, aD, E, e2, e3, e4, e5, e6, e7, aE, v, e8, e9, fa, fb int32
	var fc, fd, fe, aF, aG, aH, R, aI, S, aJ, aK, Q int32
	var ff, fg int64
	aL = m.G0
	b = aL - 224
	m.G0 = b
	T = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		Q = T
		goto b
	}
	F = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	aP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[130])))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[131])))
	U = Fn10274(m, b+156, b+160, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[132]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	aS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[135])))
	aV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	W = Fn10274(m, b+152, b+160, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[137]))) = W
	if W == 0 {
		goto a
	}
	G = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[140])))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[141])))
	X = Fn10274(m, b+148, b+160, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[142]))) = X
	if X == 0 {
		goto a
	}
	H = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[129])))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	Y = Fn10274(m, b+144, b+160, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[147]))) = Y
	if Y == 0 {
		goto a
	}
	I = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[149])))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[150])))
	Z = Fn10274(m, b+140, b+160, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[151]))) = Z
	if Z == 0 {
		goto a
	}
	d = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	aa = Fn10274(m, b+136, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170]))) = aa
	if aa == 0 {
		goto a
	}
	J = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[173])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[174])))
	ab = Fn10274(m, b+132, b+160, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[175]))) = ab
	if ab == 0 {
		goto a
	}
	K = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[177])))
	bD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[178])))
	ac = Fn10274(m, b+128, b+160, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[179]))) = ac
	if ac == 0 {
		goto a
	}
	L = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[129])))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[181])))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[178])))
	ad = Fn10274(m, b+124, b+160, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[182]))) = ad
	if ad == 0 {
		goto a
	}
	N = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[129])))
	bM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[184])))
	bN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[178])))
	ae = Fn10274(m, b+120, b+160, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[185]))) = ae
	if ae == 0 {
		goto a
	}
	r = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[129])))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[190])))
	af = Fn10274(m, b+116, b+160, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[191]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	ag = Fn10274(m, b+112, b+160, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195]))) = ag
	if ag == 0 {
		goto a
	}
	x = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[129])))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[198])))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	ah = Fn10274(m, b+108, b+160, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[200]))) = ah
	if ah == 0 {
		goto a
	}
	y = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129])))
	cc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202])))
	cd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	ai = Fn10274(m, b+104, b+160, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204]))) = ai
	if ai == 0 {
		goto a
	}
	i = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	aj = Fn10274(m, b+100, b+160, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210]))) = aj
	if aj == 0 {
		goto a
	}
	z = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129])))
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[212])))
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[213])))
	ak = Fn10274(m, b+96, b+160, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[214]))) = ak
	if ak == 0 {
		goto a
	}
	A = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[129])))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[216])))
	cy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[217])))
	al = Fn10274(m, b+92, b+160, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218]))) = al
	if al == 0 {
		goto a
	}
	o = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[221])))
	cG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[222])))
	am = Fn10274(m, b+88, b+160, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[223]))) = am
	if am == 0 {
		goto a
	}
	O = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[129])))
	cK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[225])))
	cL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[226])))
	an = Fn10274(m, b+84, b+160, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[227]))) = an
	if an == 0 {
		goto a
	}
	j = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231])))
	ao = Fn10274(m, b+80, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232]))) = ao
	if ao == 0 {
		goto a
	}
	t = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[236])))
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[237])))
	ap = Fn10274(m, b+76, b+160, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[238]))) = ap
	if ap == 0 {
		goto a
	}
	P = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[129])))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[240])))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[241])))
	aq = Fn10274(m, b+72, b+160, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[242]))) = aq
	if aq == 0 {
		goto a
	}
	p = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	ff = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = base.I64_rotl(ff, int64(32))
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[246])))
	dd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[247])))
	ar = Fn10274(m, b+68, b+160, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[248]))) = ar
	if ar == 0 {
		goto a
	}
	B = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = de
	df = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[129])))
	di = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[250])))
	dj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[251])))
	as = Fn10274(m, b+64, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[252]))) = as
	if as == 0 {
		goto a
	}
	g = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[256])))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257])))
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = du
	at = Fn10274(m, b+60, b+160, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[259]))) = at
	if at == 0 {
		goto a
	}
	C = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	dz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[261])))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[262])))
	au = Fn10274(m, b+56, b+160, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[263]))) = au
	if au == 0 {
		goto a
	}
	u = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	dG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[266])))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[267])))
	av = Fn10274(m, b+52, b+160, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[268]))) = av
	if av == 0 {
		goto a
	}
	D = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[129])))
	dM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[173])))
	dN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[271])))
	aw = Fn10274(m, b+48, b+160, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[272]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	dV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[276])))
	dW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[277])))
	ax = Fn10274(m, b+44, b+160, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	d4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189])))
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[282])))
	ay = Fn10274(m, b+40, b+160, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[283]))) = ay
	if ay == 0 {
		goto a
	}
	f = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287])))
	az = Fn10274(m, b+36, b+160, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[288]))) = az
	if az == 0 {
		goto a
	}
	n = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = el
	em = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = em
	en = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	eq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	er = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	aA = Fn10274(m, b+32, b+160, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292]))) = aA
	if aA == 0 {
		goto a
	}
	h = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[294])))
	aB = Fn10274(m, b+28, b+160, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[295]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	eI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[298])))
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[299])))
	aC = Fn10274(m, b+24, b+160, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[300]))) = aC
	if aC == 0 {
		goto a
	}
	e = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eQ
	fg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fg
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	aD = Fn10274(m, b+20, b+160, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312]))) = aD
	if aD == 0 {
		goto a
	}
	E = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	e6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[261])))
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[314])))
	aE = Fn10274(m, b+16, b+160, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[315]))) = aE
	if aE == 0 {
		goto a
	}
	v = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	fd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[266])))
	fe = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[317])))
	aF = Fn10274(m, b+12, b+160, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[318]))) = aF
	if aF == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		Q = 0
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	R = 0
	if aH == R {
		aK = R
		goto c
	}
	Q = R
b:
	m.G0 = b + 224
	return Q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = aK
	goto b
a:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		Q = T
		goto b
	}
	S = -1
	aJ = aI + S
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		Q = S
		goto b
	}
	aK = S
	goto c
}
func Fn12418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, dl, b, a2, a3, au, av, a4, aw, a5, ax, a6, dm, dn, a7, X int32
	var a8, Y, do, ay, dp, Z, a9, az, aA, ba, aB, bb, aa, bc, E, dq int32
	var bd, be, dr, ds, dt, c, r, bf, F, bg, du, dv, G, H, bh, bi int32
	var aC, aD, bj, bk, ab, s, y, ac, dw, dx, j, bl, bm, bn, bo, bp int32
	var ad, dy, dz, A, bq, aE, br, bs, bt, dA, z, bu, dB, dC, e, bv int32
	var bw, bx, by, bz, bA, bB, dD, dE, bC, bD, ae, bE, dF, bF, aF, bG int32
	var bH, I, dG, dH, dI, dJ, bI, bJ, bK, dK, dL, dM, af, bL, aG, bM int32
	var bN, aH, bO, J, K, bP, bQ, h, bR, bS, bT, dN, aI, t, L, dO int32
	var dP, bU, bV, bW, bX, bY, k, i, bZ, dQ, dR, aJ, aK, b0, b1, b2 int32
	var b3, B, b4, N, b5, l, b6, b7, b8, b9, ca, cb, cc, dS, dT, d int32
	var cd, aL, ce, cf, cg, ch, ci, cj, ck, f, dU, dV, cl, dW, aM, cm int32
	var dX, aN, cn, aO, n, dY, dZ, d0, d1, d2, ag, co, cp, d3, ah, aP int32
	var cq, cr, cs, ct, cu, O, cv, cw, aQ, aR, aS, d4, d5, aT, cx, d6 int32
	var d7, P, d8, d9, aU, g, cy, cz, Q, ea, eb, u, ec, ed, aV, aW int32
	var cA, cB, cC, cD, cE, R, aX, cF, ee, ef, S, cG, cH, cI, cJ, o int32
	var p, cK, cL, cM, ai, T, aj, aY, cN, cO, cP, cQ, aZ, eg, ak, a0 int32
	var a1, al, cR, v, w, cS, cT, cU, cV, cW, eh, cX, cY, ei, ej, ek int32
	var cZ, U, C, D, c0, c1, c2, c3, q, c4, c5, c6, x, am, c7, c8 int32
	var an, c9, da, ao, db, dc, dd, ap, el, em, en, aq, de, df, ar, dg int32
	var dh, as, di, dj, dk, V int32
	var eo, ep int64
	var W float64
	_, _, _, _, _, _ = dq, dt, dJ, dM, ek, en
	at = 0
	dl = m.G0
	b = dl - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	a2 = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ep
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == at {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto l
	}
	if au == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 72909
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 29040
	dq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ad
	}
	bd = E + 7696
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	if l2 < 2 {
		goto af
	}
	be = 3
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, E+106044, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if as == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	dk = m.G1
	Fn12309(m, dk+72860, 353, dk+2383)
	a = m.M
	V = 0
f:
	m.G0 = b + 144
	return V
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq == 0 {
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		goto e
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap + 72909
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap + 29040
	el = m.G16
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ap+106044, b+80)
	a = m.M
	goto l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bf + 1
ah:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
ai:
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = m.G32
	if du == dv {
		goto aj
	}
	ab = b + 132
	s = 0
	y = c
	ac = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dx
	j = Fn12321(m, y, ab, ac)
	a = m.M
	if s == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if j != 0 {
		goto ak
	}
	cZ = 0
al:
	U = r
	C = 0
	D = cZ
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	if C == 0 {
		q = D
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		q = D
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		q = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = D
d:
	if q == 0 {
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto g
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	c6 = m.G1
	Fn12309(m, c6+72860, 358, c6+2383)
	a = m.M
	x = 0
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if an == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ao == 0 {
		V = x
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < db {
		V = x
		goto f
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dc
	if dc != 0 {
		V = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	V = x
	goto f
x:
	switch l2 + -2 {
	case 0:
		az = at
		goto F
	case 1:
		goto am
	default:
		goto ac
	}
y:
	dm = m.G1
	dn = Fn12387(m, l3, l1+l2<<2, b+128, b+112, l2, au, dm+72909)
	a = m.M
	if dn < 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 != 0 {
		Y = a7
		goto an
	}
	X = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	Y = X
an:
	if 1 < uint32(l2) {
		c = Y
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if do == 0 {
		dd = l2
		goto B
	}
	ay = l2 + 1
	if ay == 2 {
		c = Y
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b+112+ay<<2)))
	if dp == 0 {
		dd = ay
		goto B
	}
	c = Y
	goto c
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	goto y
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	goto z
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	goto A
F:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	if az != 0 {
		c = az
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	c = aa
	goto c
am:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	az = Z
	goto F
ad:
	bd = E + 8377
	goto ae
af:
	be = 2
	goto ag
aj:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bh + 1
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bi + 1
ax:
	aC = 3
	aD = b + 128
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		ab = aD
		s = H
		y = G
		ac = aC
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		ab = aD
		s = H
		y = G
		ac = aC
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = aD
	s = H
	y = G
	ac = aC
	goto o
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
ay:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	A = m.Env.PyObject_VectorcallMethod(m, dz, b+128, int32(-2147483647), ad)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto s
	}
	aE = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		bs = aE
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto s
	}
	bs = br
az:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if A == 0 {
		cZ = ad
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	dA = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[323])))
	if z == 0 {
		U = r
		C = A
		D = ad
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bu + 1
aA:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[324])))
	e = m.Env.PyObject_VectorcallMethod(m, dC, b+128, int32(-2147483646), z)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if e == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dD = m.G13
	if bB == dD {
		goto aB
	}
	dE = m.G11
	if bB != dE {
		goto aC
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bC != 2 {
		I = bC
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bE {
		bF = bD
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bE + 1
	dF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = dF
aD:
	aF = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bG <= 1073741823 {
		bN = bG
		aH = aF
		bO = ae
		goto K
	}
	J = aF
	K = ae
L:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		k = J
		i = K
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ == 0 {
		bW = e
		bX = J
		bY = K
		goto M
	}
	k = J
	i = K
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = m.G32
	if dQ == dR {
		goto aF
	}
	B = 0
	b4 = b + 132
	N = c
	b5 = -2147483646
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	l = Fn12321(m, N, b4, b5)
	a = m.M
	if B == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto N
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	ca = 359
	if l != 0 {
		goto aH
	}
	o = k
	p = ca
b:
	cK = m.G1
	Fn12309(m, cK+72860, p, cK+2383)
	a = m.M
	cQ = o
	aZ = i
aI:
	eg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ak = cQ
	a0 = eg
	a1 = aZ
	al = 0
aJ:
	if 1073741823 < a0 {
		v = ak
		w = al
		goto j
	}
	cR = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cR
	if cR != 0 {
		v = ak
		w = al
		goto j
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	v = ak
	w = al
j:
	if v == 0 {
		x = w
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		x = w
		goto h
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		x = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	x = w
	goto h
O:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto P
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	eh = Fn12399(m)
	a = m.M
	if eh != 0 {
		q = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cU
	cX = m.G1
	if t != 0 {
		goto aK
	}
	cY = 29040
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX + cY
	ei = m.G34
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, cX+55209, b+64)
	a = m.M
	q = t
	goto d
u:
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	cP = m.G1
	Fn12309(m, cP+72860, aY, cP+2383)
	a = m.M
	if aj != 0 {
		cQ = ai
		aZ = aj
		goto aI
	}
	v = ai
	w = 0
	goto j
M:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	k = bX
	i = bY
	goto i
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	dN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dN)+112))
	t = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if t != 0 {
		goto aN
	}
	cU = 0
	goto O
S:
	bR = 0
	ai = bR
	T = e
	aj = bR
	aY = 358
	goto u
aC:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aM
	}
	goto S
K:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bN + 1
	J = aH
	K = bO
	goto L
aO:
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bL + 1
aP:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741824 <= bM {
		J = aG
		K = af
		goto L
	}
	bN = bM
	aH = aG
	bO = af
	goto K
J:
	if I < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dG = m.G1
	dH = m.G34
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+106128, b+32)
	a = m.M
	goto S
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bH == 2 {
		goto aO
	}
	I = bH
	goto J
aQ:
	bI = 0
	if I < bI {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	bJ = m.G1
	if I != 0 {
		goto aS
	}
	bK = 29040
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ + bK
	dK = m.G34
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, bJ+55209, b+48)
	a = m.M
aR:
	ai = 0
	T = e
	aj = bI
	aY = 358
	goto u
aS:
	bK = 106664
	goto aT
aN:
	L = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if L == 0 {
		cU = 1
		goto O
	}
	dO = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dP = Fn12400(m, dO)
	a = m.M
	if dP < 0 {
		U = h
		C = L
		D = t
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		k = L
		i = t
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		k = L
		i = t
		goto i
	}
	bW = h
	bX = L
	bY = t
	goto M
aF:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0 + 1
aU:
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1 + 1
aV:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	B = aK
	b4 = b + 128
	N = aJ
	b5 = 3
	goto aG
U:
	ai = d
	T = f
	aj = i
	aY = 360
	goto u
aW:
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if cL <= 1073741823 {
		goto aX
	}
	v = d
	w = i
	goto j
aH:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cb + 1
aY:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	d = m.Env.PyObject_VectorcallMethod(m, dT, b+128, int32(-2147483647), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto v
	}
	aL = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		cf = aL
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto v
	}
	cf = ce
aZ:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if d == 0 {
		o = k
		p = ca
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	cj = 360
	ck = m.Env.PyObject_Size(m, F)
	a = m.M
	if ck == -1 {
		o = d
		p = cj
		goto b
	}
	f = m.Env.PyLong_FromSsize_t(m, ck)
	a = m.M
	if f == 0 {
		o = d
		p = cj
		goto b
	}
	dU = m.G5
	if f != dU {
		goto a0
	}
	dV = m.G5
	if d != dV {
		goto W
	}
	g = 0
a:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	if g == 0 {
		goto aW
	}
	Q = 361
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[325])))
	u = Fn12313(m, eb)
	a = m.M
	if u == 0 {
		o = d
		p = Q
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ed = m.G32
	if ec == ed {
		goto a1
	}
	cE = b + 128 | 4
	R = u
	aX = 0
	cF = -2147483645
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef
	S = Fn12321(m, R, cE, cF)
	a = m.M
	Fn12296(m, aX)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	if S == 0 {
		o = d
		p = Q
		goto b
	}
	Fn12396(m, S, 0)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		o = d
		p = Q
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	if cJ != 0 {
		o = d
		p = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	o = d
	p = Q
	goto b
w:
	g = base.B2i32(aU != 0)
	goto a
a3:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = d8 - d9
	goto w
k:
	if P < 0 {
		goto U
	}
	g = P
	goto a
W:
	d6 = m.Env.PyObject_RichCompare(m, d, f, int32(3))
	a = m.M
	d7 = Fn12401(m, d6)
	a = m.M
	P = d7
	goto k
a0:
	if d == f {
		g = 0
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = m.G25
	if cl != dW {
		goto a4
	}
	W = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(aM) {
		goto a5
	}
	cm = 1
	dX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(W, base.F64_convert_i32_s(dX*(cm-aM&3))) != 0 {
		g = cm
		goto a
	}
	g = 0
	goto a
a4:
	d3 = m.G27
	if cl != d3 {
		goto W
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ah != aP {
		goto a6
	}
	O = int32(uint32(ah) >> 3)
a7:
	cv = 0
	if O == cv {
		g = cv
		goto a
	}
	if O == 1 {
		goto a3
	}
	cw = O<<2 + 8
	aQ = d + cw
	aR = O
	aS = f + cw
a8:
	d4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = d4 - d5
	if uint32(aR) < 2 {
		aU = aT
		goto w
	}
	cx = -4
	if aT == 0 {
		aQ = aQ + cx
		aR = aR + -1
		aS = aS + cx
		goto a8
	}
	aU = aT
	goto w
a5:
	aN = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(W)<<1) {
		g = aN
		goto a
	}
	cn = aM & 3
	if base.F64_ge(W, float64(0)) == 0 {
		goto a9
	}
	aO = 1
	if uint32(aO) < uint32(cn) {
		g = aO
		goto a
	}
	if base.F64_lt(W, float64(1.073741824e+09)) != 0 {
		g = aO
		goto a
	}
ba:
	n = m.Env.PyObject_RichCompare(m, d, f, int32(3))
	a = m.M
	if n == 0 {
		goto U
	}
	dY = m.G26
	if n == dY {
		goto Z
	}
	dZ = m.G14
	if n == dZ {
		goto Z
	}
	d0 = m.G5
	if n != d0 {
		goto bb
	}
Z:
	d1 = m.G26
	ag = base.B2i32(n == d1)
bc:
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		P = ag
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		P = ag
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	P = ag
	goto k
a9:
	if cn == 0 {
		g = aN
		goto a
	}
	if base.F64_gt(W, float64(-1.073741824e+09)) != 0 {
		g = aN
		goto a
	}
	goto ba
bb:
	d2 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ag = d2
	goto bc
a6:
	cq = 3
	cr = ah & cq
	if cr != aP&cq {
		g = 1
		goto a
	}
	cs = 1
	ct = 3
	cu = int32(uint32(ah) >> (uint(ct) % 32))
	if base.B2i32(cu-int32(uint32(aP)>>(uint(ct)%32)) != 0)&base.B2i32(cr != cs) != 0 {
		g = cs
		goto a
	}
	O = cu
	goto a7
a1:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cA {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cA + 1
bd:
	cB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cB + 1
be:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	cE = b + 128
	R = aV
	aX = aW
	cF = 4
	goto a2
aX:
	cM = cL + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	ak = d
	a0 = cM
	a1 = i
	al = i
	goto aJ
aK:
	cY = 106664
	goto aL
}
