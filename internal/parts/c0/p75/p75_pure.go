//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p74"
	"unsafe"
)

func Fn1782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, b, Q, dj, ao, ap, aQ, aq, aR, ar, aS, as, dk, dl, aT, dm int32
	var aU, dn, aV, at, aW, do, aX, dp, aY, au, aZ, dq, a0, dr, a1, av int32
	var a2, ds, a3, dt, a4, aw, a5, du, a6, dv, a7, ax, dw, R, dx, dy int32
	var dz, S, a8, a9, ay, T, ba, bb, U, bc, az, aA, aB, bd, dA, be int32
	var dB, bf, bg, dC, bh, dD, bi, bj, dE, bk, dF, dG, dH, bl, dI, dJ int32
	var dK, bm, dL, aC, dM, C, D, E, h, F, bn, V, G, bo, dN, bp int32
	var bq, o, dO, x, dP, br, bs, bt, dQ, dR, dS, W, bu, bv, X, bw int32
	var bx, Y, by, bz, Z, bA, bB, aa, bC, bD, bE, dT, bF, bG, bH, bI int32
	var bJ, d, bK, bL, bM, bN, bO, dU, dV, y, aD, aE, bP, dW, dX, c int32
	var H, bQ, bR, bS, dY, dZ, d0, d1, bT, bU, bV, d2, d3, e, bW, d4 int32
	var d5, z, p, bX, bY, bZ, b0, d6, b1, aF, d7, b2, I, b3, q, J int32
	var b4, b5, j, b6, b7, b8, b9, ca, cb, cc, cd, d8, ce, d9, cf, ea int32
	var eb, aG, cg, ch, ci, K, ec, ed, ee, ef, aH, eg, aI, cj, ck, eh int32
	var aJ, ei, L, cl, cm, ej, ek, el, cn, aK, co, cp, r, cq, cr, cs int32
	var em, ct, en, cu, eo, ep, f, eq, cv, er, cw, es, et, i, ab, cx int32
	var eu, aL, ev, cy, ew, ex, ey, ez, A, cz, cA, cB, eA, eB, N, cC int32
	var cD, ac, cE, cF, cG, s, eC, O, eD, eE, eF, eG, eH, eI, eJ, cH int32
	var aM, cI, cJ, eK, aN, B, cK, ad, cL, cM, cN, cO, g, cP, cQ, t int32
	var k, u, cR, cS, ae, af, cT, cU, cV, cW, v, cX, cY, ag, cZ, c0 int32
	var c1, aO, l, c2, c3, w, n, c4, c5, ah, c6, c7, ai, c8, c9, aj int32
	var da, db, ak, dc, dd, al, de, df, am, dg, dh, P int32
	var aP, eL, eM, eN, an int64
	_, _, _, _ = dz, dO, dP, dS
	di = m.G0
	b = di - 128
	m.G0 = b
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Q = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	eL = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	if l3 == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto i
	}
	if ao == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 37960
	dP = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ad
	}
	br = x + 5792
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 1 {
		goto af
	}
	bs = 3
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	if l2 < 1 {
		goto ah
	}
	bt = x + 24710
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, x+98279, b)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aa == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	bE = m.G1
	Fn1639(m, bE+37956, 117, bE+787)
	a = m.M
	P = 0
h:
	m.G0 = b + 128
	return P
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c4 {
		goto C
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c5
	if c5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		goto p
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto q
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak == 0 {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dc {
		goto r
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd
	if dd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al == 0 {
		goto s
	}
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < de {
		goto s
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = df
	if df != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		P = n
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		P = n
		goto h
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		P = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	P = n
	goto h
aj:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[6])))
	c = Fn1783(m, y, dX)
	a = m.M
	if c != 0 {
		goto ak
	}
	cY = 144
	ag = y
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	c1 = m.G1
	Fn1639(m, c1+37956, cY, c1+787)
	a = m.M
	aO = 0
	if c == aO {
		w = d
		n = aO
		goto d
	}
	l = aO
e:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		w = d
		n = l
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		w = d
		n = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = d
	n = l
	goto d
t:
	bP = m.G1
	Fn1639(m, bP+37956, aE, bP+787)
	a = m.M
	w = aD
	n = 0
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bN + 1
ap:
	bO = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[7])))
	y = Fn1628(m, dV, b+64, 1)
	a = m.M
	if y != 0 {
		goto aj
	}
	aD = d
	aE = 144
	goto t
F:
	dT = *(*int32)(unsafe.Add(a, uint32(V)+152))
	bF = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, V, 0)
	a = m.M
	if bF != 0 {
		d = bF
		goto E
	}
	bG = 117
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		aD = bH
		aE = bG
		goto t
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	aD = bJ
	aE = bG
	goto t
u:
	bn = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[4])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	if bo < 1 {
		goto F
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dN != 32 {
		goto F
	}
	bp = m.G1
	bq = bo + -1
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[5]))) = bq
	o = *(*int32)(unsafe.Add(a, uint32(bp+785300+bq<<2)+1836))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(o))) = an
	dO = m.Env.PyObject_Init(m, o, V)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	d = o
	goto E
y:
	ay = 0
	switch l2 + -1 {
	case 0:
		az = ay
		aA = ay
		goto G
	case 1:
		bb = ay
		goto H
	case 2:
		goto aq
	default:
		goto ac
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto g
z:
	as = 0
	dk = m.G1
	dl = Fn1757(m, l3, l1+l2<<2, b+64, as, b+96, l2, ao, dk+37960, as)
	a = m.M
	if dl < as {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aT != 0 {
		at = aT
		goto ar
	}
	dm = m.G31
	aU = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aU {
		goto as
	}
	dn = m.G31
	*(*int32)(unsafe.Add(a, uint32(dn))) = aU + 1
as:
	aV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	at = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW != 0 {
		au = aW
		goto at
	}
	do = m.G30
	aX = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < aX {
		goto au
	}
	dp = m.G30
	*(*int32)(unsafe.Add(a, uint32(dp))) = aX + 1
au:
	aY = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	au = aY
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aZ != 0 {
		av = aZ
		goto av
	}
	dq = m.G30
	a0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < a0 {
		goto aw
	}
	dr = m.G30
	*(*int32)(unsafe.Add(a, uint32(dr))) = a0 + 1
aw:
	a1 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	av = a1
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a2 != 0 {
		aw = a2
		goto ax
	}
	ds = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < a3 {
		goto ay
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = a3 + 1
ay:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	aw = a4
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a5 != 0 {
		ax = a5
		goto az
	}
	du = m.G30
	a6 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < a6 {
		goto aA
	}
	dv = m.G30
	*(*int32)(unsafe.Add(a, uint32(dv))) = a6 + 1
aA:
	a7 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	ax = a7
az:
	if l2 != 0 {
		C = ax
		D = at
		E = au
		h = av
		F = aw
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dw != 0 {
		C = ax
		D = at
		E = au
		h = av
		F = aw
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 37960
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 98896
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, R+98279, b+32)
	a = m.M
	goto i
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	goto z
B:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aR + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	goto A
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	goto B
G:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bd + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	if az != 0 {
		bg = az
		goto aF
	}
	dA = m.G31
	be = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < be {
		goto aG
	}
	dB = m.G31
	*(*int32)(unsafe.Add(a, uint32(dB))) = be + 1
aG:
	bf = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = bf
aF:
	if aA != 0 {
		bj = aA
		goto aH
	}
	dC = m.G30
	bh = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bh {
		goto aI
	}
	dD = m.G30
	*(*int32)(unsafe.Add(a, uint32(dD))) = bh + 1
aI:
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = bi
aH:
	dE = m.G30
	bk = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < bk {
		goto aJ
	}
	dF = m.G30
	*(*int32)(unsafe.Add(a, uint32(dF))) = bk + 1
aJ:
	dG = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG
	dH = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bl {
		goto aK
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bl + 1
aK:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dJ
	dK = m.G30
	bm = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bm {
		goto aL
	}
	dL = m.G30
	*(*int32)(unsafe.Add(a, uint32(dL))) = bm + 1
aL:
	aC = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	dM = m.G5
	C = aC
	D = bg
	E = bj
	h = aC
	F = dM
	goto u
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bc {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bc + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	az = U
	aA = bb
	goto G
aq:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ba {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ba + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	bb = T
	goto H
ad:
	br = x + 6863
	goto ae
af:
	bs = 1
	goto ag
ah:
	bt = x + 98896
	goto ai
ak:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	if H == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto I
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aO:
	dY = m.G31
	if h == dY {
		goto J
	}
	dZ = m.G30
	if h == dZ {
		goto J
	}
	d0 = m.G5
	if h != d0 {
		goto aP
	}
J:
	d1 = m.G31
	bV = base.B2i32(h == d1)
aQ:
	d2 = m.G31
	d3 = m.G30
	if bV != 0 {
		goto aR
	}
	e = d2
aS:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bW + 1
aT:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = m.G43
	if d4 != d5 {
		goto aU
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bX + 1
aV:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bY + 1
aW:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	d6 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[8])))
	if b1 == 0 {
		goto aX
	}
	I = z
	b3 = b + 64
	q = b1
	J = p
	b4 = 1
aY:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b5 + 1
aZ:
	j = m.Env.PyObject_Vectorcall(m, I, b3, b4, q)
	a = m.M
	if J == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto L
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if j != 0 {
		goto a0
	}
	v = 146
b:
	cX = m.G1
	Fn1639(m, cX+37956, v, cX+787)
	a = m.M
	l = 0
	goto e
O:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	v = cW
	goto b
P:
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		v = af
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU
	if cU != 0 {
		v = af
		goto b
	}
	cV = ae
	cW = af
	goto O
c:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if t == 0 {
		v = u
		goto b
	}
	ae = t
	af = u
	goto P
R:
	t = cQ
	k = c
	u = 146
	goto c
aP:
	bT = 0
	bU = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bU < bT {
		cQ = bT
		goto R
	}
	bV = bU
	goto aQ
aR:
	e = d3
	goto aS
a:
	cP = m.G1
	Fn1639(m, cP+37956, g, cP+787)
	a = m.M
	l = ci
	goto e
x:
	cq = m.Env.PyObject_IsInstance(m, G, r)
	a = m.M
	if cq != -1 {
		goto a1
	}
	t = 0
	k = r
	u = 222
	goto c
aX:
	aK = 146
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		t = e
		k = z
		u = aK
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		t = e
		k = z
		u = aK
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	t = e
	k = z
	u = aK
	goto c
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	d7 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[8])))
	if b2 == aF {
		cQ = e
		goto R
	}
	I = c
	b3 = b + 68
	q = b2
	J = aF
	b4 = -2147483648
	goto aY
a0:
	d8 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[9])))
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cf == 0 {
		goto a2
	}
	ea = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, j, ce)
	a = m.M
	aG = ea
a3:
	if aG != 0 {
		goto a4
	}
	cY = 146
	ag = j
	goto al
a2:
	eb = m.Env.PyObject_GetAttr(m, j, ce)
	a = m.M
	aG = eb
	goto a3
a4:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	ci = 0
	K = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	ee = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	ef = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	aH = Fn1630(m, K+637596, ci, ec, d, ed, ee, ef)
	a = m.M
	if aH == 0 {
		g = 148
		goto a
	}
	eg = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(aH)+64)) = aI
	cj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cj {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cj + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	ck = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[11])))
	aJ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[14])))
	ei = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eh, aJ, ei)
	a = m.M
	if L == 0 {
		goto a6
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		r = L
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cl + 1
	r = L
	goto x
a6:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto T
	}
	ej = m.G11
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, cm, ek)
	a = m.M
	if el != 0 {
		goto a7
	}
	g = 222
	goto a
T:
	cn = Fn1646(m, aJ)
	a = m.M
	if cn != 0 {
		r = cn
		goto x
	}
	g = 222
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a1:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if cq != 0 {
		goto a8
	}
	em = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[15])))
	en = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cu == 0 {
		goto a9
	}
	eo = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, G, ct)
	a = m.M
	f = eo
ba:
	if f != 0 {
		goto bb
	}
	g = 223
	goto a
bc:
	if ab <= 1073741823 {
		goto bd
	}
	v = 223
	goto b
a8:
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eC = m.G5
	if s == eC {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if O < 1073741824 {
		goto be
	}
	eD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+87)))
	if eE&16 == 0 {
		goto V
	}
f:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	B = Fn1637(m, eK, b+68, -2147483647, aN)
	a = m.M
	if B != 0 {
		goto bf
	}
	g = 226
	goto a
a9:
	ep = m.Env.PyObject_GetAttr(m, G, ct)
	a = m.M
	f = ep
	goto ba
bb:
	eq = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[16])))
	er = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cw == 0 {
		goto bg
	}
	es = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, f, cv)
	a = m.M
	i = es
bh:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto bc
	}
	if 1073741823 < ab {
		goto W
	}
	cx = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	eu = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[17])))
	ev = m.G5
	if aL == ev {
		goto bi
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(cy)+84))
	ex = m.G17
	if cy == ex {
		goto X
	}
	if ew&268435456 == 0 {
		goto X
	}
bi:
	ey = m.Env.PyNumber_Remainder(m, aL, i)
	a = m.M
	A = ey
bj:
	if A != 0 {
		goto bk
	}
	ae = i
	af = 223
	goto P
bg:
	et = m.Env.PyObject_GetAttr(m, f, cv)
	a = m.M
	i = et
	goto bh
X:
	ez = m.Env.PyUnicode_Format(m, aL, i)
	a = m.M
	A = ez
	goto bj
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	eA = m.G10
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	N = Fn1637(m, eB, b+68, -2147483647, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	ac = 223
	if N == 0 {
		g = ac
		goto a
	}
	cE = 0
	Fn1672(m, N, cE, cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cF {
		g = ac
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cG
	if cG != 0 {
		g = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	g = ac
	goto a
V:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[18])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cH = m.Env.PyNumber_Multiply(m, eI, eJ)
	a = m.M
	if cH != 0 {
		goto bl
	}
	g = 225
	goto a
be:
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
	eF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+84))
	if O == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	if O != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if eG&268435456 != 0 {
		goto f
	}
	goto V
bl:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cI {
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cJ
	if cJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto f
bf:
	cK = 0
	ad = Fn1784(m, B, cK, cK)
	a = m.M
	if ad == 0 {
		t = aN
		k = B
		u = 226
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cL {
		l = ad
		goto e
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cM
	if cM != 0 {
		l = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = ad
	goto e
bd:
	cN = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	cO = 223
	if cN != 0 {
		v = cO
		goto b
	}
	cV = f
	cW = cO
	goto O
}
func Fn1811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var da, c, aJ, db, ap, aq, aK, ar, aL, as, dc, dd, aM, de, aN, df int32
	var aO, at, dg, Z, dh, di, dj, aa, aP, aQ, ab, aR, au, av, aS, dk int32
	var aT, dl, aU, r, b, aV, aW, dm, aw, dn, Q, aX, J, do, aY, aZ int32
	var a0, dp, dq, dr, ac, a1, a2, a3, a4, ds, dt, du, a5, e, a6, dv int32
	var ax, dw, R, a7, a8, dx, dy, dz, a9, f, ba, dA, ay, dB, S, bb int32
	var bc, dC, dD, dE, bd, i, be, dF, az, dG, T, bf, bg, dH, dI, dJ int32
	var bh, l, dK, dL, dM, dN, bi, bj, bk, bl, bm, bn, bo, bp, dO, bq int32
	var dP, br, dQ, dR, n, dS, bs, dT, bt, dU, dV, k, bu, bv, dW, aA int32
	var dX, bw, dY, dZ, d0, d1, K, ad, bx, by, d2, d3, U, bz, bA, ae int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, d4, bM, d5, bN, d6 int32
	var d7, j, bO, d8, d9, ea, eb, bP, bQ, bR, bS, bT, bU, bV, ec, bW int32
	var ed, bX, ee, ef, w, af, bY, s, bZ, b0, b1, eg, aB, eh, V, b2 int32
	var b3, ei, ej, ek, b4, x, b5, b6, b7, b8, b9, el, ca, em, cb, en int32
	var eo, y, ag, t, cc, cd, ep, ce, eq, cf, er, es, d, cg, ch, ci int32
	var cj, ck, et, aC, eu, W, cl, cm, ev, ew, ex, cn, z, co, cp, cq int32
	var ey, cr, ez, cs, eA, eB, L, eC, eD, ct, cu, eE, cv, eF, cw, eG int32
	var eH, o, eI, eJ, eK, eL, cx, cy, cz, cA, cB, cC, aD, eM, eN, p int32
	var cD, eO, eP, cE, cF, cG, cH, cI, aE, N, cJ, cK, aF, aG, cL, eQ int32
	var ah, aH, ai, aI, cM, A, B, cN, cO, X, cP, cQ, cR, g, h, cS int32
	var aj, ak, al, am, C, u, D, q, E, cT, cU, cV, cW, F, G, H int32
	var cX, cY, cZ, c0, c1, O, P, c2, c3, v, I, c4, c5, an, c6, c7 int32
	var ao, c8, c9, Y int32
	var eR int64
	_, _, _ = dj, do, dr
	da = m.G0
	c = da - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	aJ = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = db
	eR = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eR
	if l3 == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto m
	}
	if ap == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 52592
	do = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ar
	}
	aY = J + 5792
as:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	if l2 < 1 {
		goto at
	}
	aZ = 2
au:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	if l2 < 1 {
		goto av
	}
	a0 = J + 24710
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, J+98279, c)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ac == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	a3 = m.G1
	Fn1639(m, a3+52588, 330, a3+787)
	a = m.M
	Y = 0
h:
	m.G0 = c + 80
	return Y
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c5
	if c5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if an == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ao == 0 {
		Y = v
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		Y = v
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		Y = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Y = v
	goto h
y:
	v = 0
	I = c3
	goto d
b:
	c2 = m.G1
	Fn1639(m, c2+52588, P, c2+787)
	a = m.M
	c3 = O
	goto y
z:
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	O = c0
	P = c1
	goto b
e:
	cX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cX {
		O = G
		P = H
		goto b
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cY
	if cY != 0 {
		O = G
		P = H
		goto b
	}
	cZ = F
	c0 = G
	c1 = H
	goto z
c:
	cT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cT {
		goto A
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cU
	if cU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if q == 0 {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if C == 0 {
		O = D
		P = E
		goto b
	}
	F = C
	G = D
	H = E
	goto e
i:
	C = aj
	u = ak
	D = al
	q = 0
	E = am
	goto c
B:
	aj = 0
	ak = e
	al = b
	am = 339
	goto i
C:
	C = 0
	u = e
	D = b
	q = f
	E = 339
	goto c
a:
	cS = m.G1
	Fn1639(m, cS+52588, h, cS+787)
	a = m.M
	c3 = g
	goto y
q:
	a6 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[11])))
	ax = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[22])))
	dw = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dv, ax, dw)
	a = m.M
	if R == 0 {
		goto ax
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a7 {
		f = R
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a7 + 1
	f = R
D:
	ba = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[11])))
	ay = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[23])))
	dB = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dA, ay, dB)
	a = m.M
	if S == 0 {
		goto ay
	}
	bb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bb {
		i = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bb + 1
	i = S
E:
	be = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[11])))
	az = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[24])))
	dG = *(*int32)(unsafe.Add(a, uint32(az)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dF, az, dG)
	a = m.M
	if T == 0 {
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bf {
		l = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bf + 1
	l = T
F:
	dK = m.Env.PyObject_IsInstance(m, b, e)
	a = m.M
	if dK != 0 {
		goto r
	}
	dL = m.Env.PyObject_IsInstance(m, b, f)
	a = m.M
	if dL != 0 {
		goto r
	}
	dM = m.Env.PyObject_IsInstance(m, b, i)
	a = m.M
	if dM != 0 {
		goto r
	}
	dN = m.Env.PyObject_IsInstance(m, b, l)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if dN != 0 {
		goto j
	}
	dO = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[15])))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if br == 0 {
		goto aA
	}
	dQ = m.T0[br].(func(*base.Module, int32, int32) int32)(m, b, bq)
	a = m.M
	n = dQ
aB:
	if n != 0 {
		goto aC
	}
	g = b
	h = 340
	goto a
aD:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto K
	}
	ds = m.G11
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, a4, dt)
	a = m.M
	if du != 0 {
		goto aE
	}
	g = b
	h = 339
	goto a
k:
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 1
aF:
	aW = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[11])))
	aw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[21])))
	dn = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aw, dn)
	a = m.M
	if Q == 0 {
		goto aD
	}
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		e = Q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
	e = Q
	goto q
u:
	switch l2 + -1 {
	case 0:
		au = 0
		goto L
	case 1:
		goto aG
	default:
		goto aq
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aa == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
v:
	as = 0
	dc = m.G1
	dd = Fn1757(m, l3, l1+l2<<2, c+56, as, c+72, l2, ap, dc+52592, as)
	a = m.M
	if dd < as {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aM != 0 {
		at = aM
		goto aH
	}
	de = m.G31
	aN = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aN {
		goto aI
	}
	df = m.G31
	*(*int32)(unsafe.Add(a, uint32(df))) = aN + 1
aI:
	aO = m.G31
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aO
	at = aO
aH:
	if l2 != 0 {
		r = at
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if dg != 0 {
		r = at
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Z + 52592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Z + 6863
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z + 98896
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, Z+98279, c+32)
	a = m.M
	goto m
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aL + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ar
	goto v
ap:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aK {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aK + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq
	goto w
L:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aS + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = av
	if au != 0 {
		r = au
		goto k
	}
	dk = m.G31
	aT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < aT {
		goto aM
	}
	dl = m.G31
	*(*int32)(unsafe.Add(a, uint32(dl))) = aT + 1
aM:
	aU = m.G31
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aU
	r = aU
	goto k
aG:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aR {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ab
	au = ab
	goto L
ar:
	aY = J + 6863
	goto as
at:
	aZ = 1
	goto au
av:
	a0 = J + 98896
	goto aw
K:
	a5 = Fn1646(m, aw)
	a = m.M
	if a5 != 0 {
		e = a5
		goto q
	}
	g = b
	h = 339
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ax:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aO
	}
	dx = m.G11
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, a8, dy)
	a = m.M
	if dz == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	a9 = Fn1646(m, ax)
	a = m.M
	if a9 == 0 {
		goto B
	}
	f = a9
	goto D
ay:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aP
	}
	dC = m.G11
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bc, dD)
	a = m.M
	if dE == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bd = Fn1646(m, ay)
	a = m.M
	if bd == 0 {
		goto C
	}
	i = bd
	goto E
az:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto M
	}
	dH = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bg, dI)
	a = m.M
	if dJ != 0 {
		goto aQ
	}
	C = i
	u = e
	D = b
	q = f
	E = 339
	goto c
M:
	bh = Fn1646(m, az)
	a = m.M
	if bh != 0 {
		l = bh
		goto F
	}
	C = i
	u = e
	D = b
	q = f
	E = 339
	goto c
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if bT == 0 {
		goto P
	}
	ec = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[25])))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bX == 0 {
		goto aR
	}
	ee = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, b, bW)
	a = m.M
	w = ee
aS:
	if w == 0 {
		g = b
		h = bO
		goto a
	}
	af = 0
	bY = 341
	s = Fn1784(m, w, af, af)
	a = m.M
	if s != 0 {
		goto aT
	}
	C = 0
	u = w
	D = b
	q = af
	E = bY
	goto c
aU:
	if 1073741823 < ad {
		O = b
		P = 340
		goto b
	}
	bR = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	bS = 340
	if bR != 0 {
		O = b
		P = bS
		goto b
	}
	cZ = k
	c0 = b
	c1 = bS
	goto z
j:
	d4 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[25])))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bN == 0 {
		goto aV
	}
	d6 = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, b, bM)
	a = m.M
	j = d6
aW:
	bO = 341
	if j == 0 {
		g = b
		h = bO
		goto a
	}
	d8 = m.G31
	if j == d8 {
		goto Q
	}
	d9 = m.G30
	if j == d9 {
		goto Q
	}
	ea = m.G5
	if j != ea {
		goto aX
	}
Q:
	eb = m.G31
	bT = base.B2i32(j == eb)
	goto N
r:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto R
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto T
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto j
aA:
	dR = m.Env.PyObject_GetAttr(m, b, bq)
	a = m.M
	n = dR
	goto aB
aC:
	dS = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[16])))
	dT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bt == 0 {
		goto aY
	}
	dU = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, n, bs)
	a = m.M
	k = dU
aZ:
	if k != 0 {
		goto a0
	}
	F = n
	G = b
	H = 340
	goto e
aY:
	dV = m.Env.PyObject_GetAttr(m, n, bs)
	a = m.M
	k = dV
	goto aZ
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	dW = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[26])))
	dX = m.G5
	if aA == dX {
		goto a1
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	dZ = m.G17
	if bw == dZ {
		goto V
	}
	if dY&268435456 == 0 {
		goto V
	}
a1:
	d0 = m.Env.PyNumber_Remainder(m, aA, k)
	a = m.M
	K = d0
a2:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if K == 0 {
		goto aU
	}
	if 1073741823 < ad {
		goto W
	}
	bx = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	U = Fn1637(m, d3, c+60, -2147483647, by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto X
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	ae = 340
	if U == 0 {
		g = b
		h = ae
		goto a
	}
	bB = 0
	Fn1672(m, U, bB, bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		g = b
		h = ae
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		g = b
		h = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	g = b
	h = ae
	goto a
V:
	d1 = m.Env.PyUnicode_Format(m, aA, k)
	a = m.M
	K = d1
	goto a2
aV:
	d7 = m.Env.PyObject_GetAttr(m, b, bM)
	a = m.M
	j = d7
	goto aW
aX:
	bP = 0
	bQ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bP <= bQ {
		bT = bQ
		goto N
	}
	aj = bP
	ak = j
	al = b
	am = 341
	goto i
P:
	cP = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < cQ {
		v = cP
		I = b
		goto d
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ + 1
	v = cR
	I = b
	goto d
aR:
	ef = m.Env.PyObject_GetAttr(m, b, bW)
	a = m.M
	w = ef
	goto aS
aT:
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	b1 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[11])))
	aB = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[27])))
	eh = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aB, eh)
	a = m.M
	if V == 0 {
		goto a3
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		x = V
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b2 + 1
	x = V
Z:
	b5 = m.Env.PyObject_IsInstance(m, s, x)
	a = m.M
	if b5 == -1 {
		C = s
		u = x
		D = b
		q = af
		E = bY
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b6 {
		goto aa
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		goto ab
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b9
	if b9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	if b5 == 0 {
		goto P
	}
	el = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[25])))
	em = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cb == 0 {
		goto a4
	}
	en = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, b, ca)
	a = m.M
	y = en
a5:
	if y != 0 {
		goto a6
	}
	g = b
	h = 343
	goto a
a3:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto ac
	}
	ei = m.G11
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, b3, ej)
	a = m.M
	if ek != 0 {
		goto a7
	}
	F = s
	G = b
	H = 341
	goto e
ac:
	b4 = Fn1646(m, aB)
	a = m.M
	if b4 != 0 {
		x = b4
		goto Z
	}
	F = s
	G = b
	H = 341
	goto e
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
a4:
	eo = m.Env.PyObject_GetAttr(m, b, ca)
	a = m.M
	y = eo
	goto a5
a6:
	ag = 0
	t = Fn1784(m, y, ag, ag)
	a = m.M
	if t == 0 {
		aj = ag
		ak = y
		al = b
		am = 343
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto ad
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	ep = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[28])))
	eq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if cf == 0 {
		goto a8
	}
	er = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, t, ce)
	a = m.M
	d = er
a9:
	if d != 0 {
		goto ba
	}
	F = t
	G = b
	H = 343
	goto e
a8:
	es = m.Env.PyObject_GetAttr(m, t, ce)
	a = m.M
	d = es
	goto a9
ba:
	cg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cg {
		goto ae
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ch
	if ch != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ci {
		goto af
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	if cj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
af:
	ck = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[11])))
	aC = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[29])))
	eu = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, et, aC, eu)
	a = m.M
	if W == 0 {
		goto bb
	}
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		z = W
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cl + 1
	z = W
ag:
	co = m.Env.PyObject_IsInstance(m, d, z)
	a = m.M
	if co != -1 {
		goto bc
	}
	aj = ag
	ak = z
	al = d
	am = 344
	goto i
s:
	g = d
	h = 344
	goto a
bb:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bd
	}
	ev = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, cm, ew)
	a = m.M
	if ex == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cn = Fn1646(m, aC)
	a = m.M
	if cn == 0 {
		goto s
	}
	z = cn
	goto ag
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cp {
		goto ah
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cq
	if cq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	if co == 0 {
		goto ai
	}
	ey = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[28])))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cs == 0 {
		goto be
	}
	eA = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, d, cr)
	a = m.M
	L = eA
bf:
	if L == 0 {
		goto s
	}
	eC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+84))
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto aj
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	if cu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	if eD&268435456 == 0 {
		goto ai
	}
	eE = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[28])))
	eF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cw == 0 {
		goto bg
	}
	eG = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, d, cv)
	a = m.M
	o = eG
bh:
	if o != 0 {
		goto bi
	}
	g = d
	h = 345
	goto a
f:
	v = X
	I = d
	goto d
l:
	if B == 0 {
		X = A
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cN {
		X = A
		goto f
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cO
	if cO != 0 {
		X = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	X = A
	goto f
ak:
	if 1073741823 < aI {
		A = ah
		B = ai
		goto l
	}
	cM = aI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cM
	if cM != 0 {
		A = ah
		B = ai
		goto l
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	A = ah
	B = ai
	goto l
t:
	cL = m.G1
	Fn1639(m, cL+52588, aF, cL+787)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = 0
	aH = o
	ai = aG
	aI = eQ
	goto ak
al:
	if cC != 0 {
		goto bj
	}
	aE = 0
	N = o
bk:
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if cJ <= 1073741823 {
		goto bl
	}
	A = N
	B = aE
	goto l
ai:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		X = cz
		goto f
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	v = cB
	I = d
	goto d
be:
	eB = m.Env.PyObject_GetAttr(m, d, cr)
	a = m.M
	L = eB
	goto bf
bg:
	eH = m.Env.PyObject_GetAttr(m, d, cv)
	a = m.M
	o = eH
	goto bh
bi:
	eI = m.G31
	if r == eI {
		goto am
	}
	eJ = m.G30
	if r == eJ {
		goto am
	}
	eK = m.G5
	if r != eK {
		goto bm
	}
am:
	eL = m.G31
	cC = base.B2i32(r == eL)
	goto al
bm:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cx <= cy {
		cC = cy
		goto al
	}
	aF = 348
	aG = cx
	goto t
bj:
	aD = 0
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[30])))
	p = Fn1628(m, eN, aD, aD)
	a = m.M
	if p == 0 {
		aF = 349
		aG = aD
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cD + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	cE = m.Env.PyObject_VectorcallMethod(m, eP, c+56, int32(-2147483646), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto an
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	if cE == 0 {
		aF = 350
		aG = p
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto ao
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	aE = p
	N = cE
	goto bk
bl:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = cK
	ah = N
	aH = N
	ai = aE
	aI = cK
	goto ak
}
func Fn2433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, dg, b, c, dh, di, aW, dj, dk, dl, aX, dm, ar, r, dn, aY int32
	var as, aZ, at, a0, do, y, i, j, s, a1, dp, dq, dr, a2, F, a3 int32
	var a4, a5, a6, Q, ds, a7, dt, R, a8, du, au, dv, G, a9, ba, dw int32
	var dx, dy, bb, k, dz, bc, dA, bd, dB, dC, g, be, bf, bg, dD, dE int32
	var z, H, bh, bi, av, bj, bk, n, S, t, T, aw, U, bl, bm, bn int32
	var bo, ax, dF, V, bp, bq, br, ay, az, bs, dG, l, dH, dI, A, B int32
	var bt, bu, aA, bv, bw, o, u, W, X, aB, aC, bx, by, bz, bA, v int32
	var bB, aD, dJ, dK, aE, bC, bD, I, dL, dM, dN, dO, bE, bF, bG, bH int32
	var bI, bJ, Y, dP, dQ, bK, bL, bM, bN, dR, J, h, bO, dS, bP, dT int32
	var dU, dV, dW, dX, dY, dZ, p, bQ, d0, d1, aF, bR, bS, bT, bU, bV int32
	var w, bW, d2, d3, d4, d5, q, d6, bX, d7, d8, aG, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, d9, aH, x, ea, ca, aI, cb, aJ int32
	var cc, eb, Z, aa, ab, ec, cd, aK, ce, cf, K, L, N, cg, ch, ci int32
	var cj, ck, cl, ac, aL, aM, cm, cn, ad, co, cp, aN, aO, aP, aQ, cq int32
	var ae, cr, cs, ed, ee, af, ct, cu, ef, cv, eg, aR, eh, cw, cx, ei int32
	var ej, ek, el, aS, aT, cy, em, cz, aU, cA, en, cB, ag, cC, cD, d int32
	var e, cE, ah, cF, cG, cH, ai, cI, cJ, cK, cL, cM, cN, C, cO, cP int32
	var eo, ep, aj, cQ, cR, cS, cT, cU, D, ak, al, eq, er, am, cV, cW int32
	var cX, cY, cZ, c0, aV, O, c1, an, c2, c3, c4, c5, c6, c7, f, ao int32
	var c8, c9, P, ap, da, db, aq, dc, dd, es, de, et, df int32
	var eu int64
	_ = er
	E = 0
	dg = m.G0
	b = dg - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dh {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		df = E
	}
ab:
	m.G0 = b + 64
	return df
A:
	et = *(*int32)(unsafe.Add(a, uint32(b)+60))
	df = et
	goto ab
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	goto A
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < da {
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = db
	if db != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq == 0 {
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto f
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
f:
	es = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if es == 0 {
		goto c
	}
	de = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, de+7656, P, de+1003)
	a = m.M
	goto c
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		P = f
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		P = f
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		P = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	P = f
	goto d
a:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah == cE {
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		goto g
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cG
	if cG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
g:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai == cH {
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	if d == cK {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cL {
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	if cM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	cN = m.G1
	Fn1958(m, cN+7622, e, cN+1003)
	a = m.M
	Fn1959(m, l1, b+56, b+48, b+52)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cO + 1
ac:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	aj = m.Env.PyObject_VectorcallMethod(m, ep, b, int32(-2147483647), cP)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	if aj != 0 {
		goto ad
	}
	O = 1239
ae:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = y
	if an == 0 {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c2 {
		goto j
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c3
	if c3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if j == 0 {
		f = O
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c6 {
		f = O
		goto b
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	if c7 != 0 {
		f = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = O
	goto b
C:
	d = 0
	e = 1223
	goto a
af:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cy {
		cz = aT
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cy + 1
	em = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cz = em
ag:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cz
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cA {
		cB = aU
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cA + 1
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = en
ah:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = cB
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	if ag == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD
	if cD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto c
D:
	aQ = 0
	Fn1910(m, aQ)
	a = m.M
	Fn1910(m, aQ)
	a = m.M
	Fn1910(m, aQ)
	a = m.M
	cq = m.G1
	Fn1958(m, cq+7622, 1243, cq+1003)
	a = m.M
	Fn1959(m, l1, b+52, b+48, b+56)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr + 1
ai:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[32])))
	af = m.Env.PyObject_VectorcallMethod(m, ee, b, int32(-2147483647), cs)
	a = m.M
	Fn1910(m, ae)
	a = m.M
	if af != 0 {
		goto aj
	}
	Fn1960(m, l1, aN, aO, aP)
	a = m.M
	f = 1245
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
al:
	aL = 1229
	aM = 0
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		d = aM
		e = aL
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		d = aM
		e = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = aM
	e = aL
	goto a
E:
	if K == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	if L == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if N == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	ac = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ac != 0 {
		goto af
	}
	P = 1249
	goto d
F:
	if bJ == 0 {
		goto am
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dQ = m.G59
	if dP != dQ {
		goto an
	}
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		J = bK
		goto p
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	J = bM
p:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		bP = J
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bO + 1
	dS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bP = dS
ao:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eu = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	dY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dY
	dZ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	if p == 0 {
		goto al
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ + 1
ap:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[34])))
	aF = m.Env.PyObject_VectorcallMethod(m, d1, b, int32(-2147483643), p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto G
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if aF != 0 {
		b2 = aF
		goto I
	}
	d = bT
	e = 1229
	goto a
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	if l2 != 0 {
		K = bI
		L = bG
		N = bH
		goto E
	}
	aN = bI
	aO = bG
	aP = bH
	goto D
Z:
	di = m.G5
	if l2 == di {
		goto aq
	}
	aW = 1215
	if l2 == 0 {
		f = aW
		goto b
	}
	dj = m.G1
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetString(m, dl, dj+64609)
	a = m.M
	f = aW
	goto b
aq:
	aX = b + 4
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ar = dm
ar:
	r = *(*int32)(unsafe.Add(a, uint32(ar)))
	if r == 0 {
		goto as
	}
	dn = m.G5
	if r != dn {
		goto at
	}
as:
	aY = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aY != 0 {
		ar = aY
		goto ar
	}
	as = 0
	y = as
	i = as
	j = as
au:
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a1 + 1
av:
	dp = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	a2 = 0
	F = m.Env.PyObject_VectorcallMethod(m, dr, b, int32(-2147483646), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if F != 0 {
		goto aw
	}
	d = a2
	e = 1222
	goto a
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ + 1
ax:
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
ay:
	do = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	y = r
	i = at
	j = do
	goto au
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ds = m.G5
	if Q == ds {
		goto az
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a7 {
		R = Q
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7 + 1
	dt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = dt
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	V = R
	bp = R
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bs {
		l = az
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bs + 1
	dG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = dG
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	dH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dI = m.G43
	if dH == dI {
		goto aD
	}
	o = ay
	u = l
	W = aX
	X = -2147483648
q:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aC = Fn1968(m, u, W, X, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	if o == aB {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if aC != 0 {
		goto aE
	}
	d = 0
	e = 1225
	goto a
az:
	a8 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[36])))
	au = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[37])))
	dv = *(*int32)(unsafe.Add(a, uint32(au)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, du, au, dv)
	a = m.M
	if G == 0 {
		goto aF
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		k = G
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9 + 1
	k = G
N:
	dz = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[38])))
	dA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bd == 0 {
		goto aG
	}
	dB = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, k, bc)
	a = m.M
	g = dB
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	be = 1223
	if g == 0 {
		d = k
		e = be
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	dD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dE = m.G43
	if dD == dE {
		goto aI
	}
	n = 0
	S = aX
	t = g
	T = -2147483648
s:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	U = Fn1968(m, t, S, T, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	if n == aw {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto t
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto P
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	if U == ax {
		d = ax
		e = be
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = dF
	bp = U
	goto aB
aF:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aJ
	}
	dw = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, ba, dx)
	a = m.M
	if dy == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bb = Fn1978(m, au)
	a = m.M
	if bb == 0 {
		goto C
	}
	k = bb
	goto N
aG:
	dC = m.Env.PyObject_GetAttr(m, k, bc)
	a = m.M
	g = dC
	goto aH
aI:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bh + 1
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bi + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	av = 1
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		n = H
		S = b
		t = z
		T = av
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		n = H
		S = b
		t = z
		T = av
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = H
	S = b
	t = z
	T = av
	goto s
aD:
	A = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bu + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	aA = 1
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		o = A
		u = B
		W = b
		X = aA
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		o = A
		u = B
		W = b
		X = aA
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = A
	u = B
	W = b
	X = aA
	goto q
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bB + 1
aO:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	aE = m.Env.PyObject_VectorcallMethod(m, dK, b, int32(-2147483647), aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if aE == 0 {
		d = aD
		e = 1226
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dL = m.G31
	if I == dL {
		goto R
	}
	dM = m.G30
	if I == dM {
		goto R
	}
	dN = m.G5
	if I != dN {
		goto aP
	}
R:
	dO = m.G31
	bJ = base.B2i32(I == dO)
	goto F
aP:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if bE <= bF {
		bJ = bF
		goto F
	}
	d = bE
	e = 1227
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b2
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	if i == b3 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto u
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aH = d9
aQ:
	x = *(*int32)(unsafe.Add(a, uint32(aH)))
	if x == 0 {
		goto aR
	}
	ea = m.G5
	if x != ea {
		goto aS
	}
aR:
	ca = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if ca != 0 {
		aH = ca
		goto aQ
	}
	aI = 0
	Z = aI
	aa = aI
	ab = aI
aT:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cd = Fn2298(m, l0, ec, b+60)
	a = m.M
	if cd == 1 {
		goto ak
	}
	if cd != 0 {
		aN = Z
		aO = aa
		aP = ab
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ce {
		goto S
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cf
	if cf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	K = Z
	L = aa
	N = ab
	goto E
am:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bW + 1
aU:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	d5 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d6
	if q == 0 {
		goto aV
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bX + 1
aW:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[41])))
	aG = m.Env.PyObject_VectorcallMethod(m, d8, b, int32(-2147483644), q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if aG != 0 {
		b2 = aG
		goto I
	}
aV:
	d = 0
	e = 1236
	goto a
an:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		J = Y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	J = dR
	goto p
aS:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cb + 1
aX:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cc {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cc + 1
aY:
	eb = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	Z = aJ
	aa = x
	ab = eb
	goto aT
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	ef = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < cv {
		goto aZ
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = cv + 1
aZ:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eh
	cw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
W:
	ei = m.Env.PyThreadState_Get(m)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+48))
	el = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2003(m, ei, ej, ek, el)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	Fn1960(m, l1, aN, aO, aP)
	a = m.M
	f = 1247
	goto b
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
X:
	cU = m.Env.PyThreadState_Get(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if al == 0 {
		goto Y
	}
	eq = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if eq == D {
		goto Y
	}
	er = m.Env.PyException_SetTraceback(m, al, D)
	a = m.M
Y:
	am = *(*int32)(unsafe.Add(a, uint32(cU)+88))
	*(*int32)(unsafe.Add(a, uint32(cU)+88)) = al
	if am == 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		goto x
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cW
	if cW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if D == 0 {
		goto z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	O = 1240
	goto ae
}
func Fn3004(m *base.Module) int32 {
	a := m.M
	var a8, b, ad, c, B, a9, ba, bb, bc, bd, ae, d, be, bf, bg, bh int32
	var bi, bj, bk, bl, af, C, bm, bn, bo, bp, bq, ag, g, br, bs, ah int32
	var bt, bu, bv, bw, ai, o, bx, by, bz, bA, bB, bC, aj, e, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, ak, h, bL, bM, bN, bO, bP, bQ, bR, al int32
	var D, bS, bT, bU, bV, bW, am, p, bX, bY, bZ, b0, b1, b2, an, E int32
	var b3, b4, b5, b6, b7, ao, q, b8, b9, ca, cb, cc, cd, ap, r, ce int32
	var cf, cg, ch, ci, cj, aq, F, ck, cl, cm, cn, co, ar, as, Z, cp int32
	var cq, cr, cs, at, G, ct, cu, cv, cw, cx, au, H, cy, cz, cA, cB int32
	var cC, av, aw, aa, cD, cE, cF, cG, ax, I, cH, cI, cJ, cK, cL, ay int32
	var J, cM, cN, cO, cP, cQ, az, K, cR, cS, cT, cU, cV, aA, i, cW int32
	var cX, cY, cZ, c0, c1, c2, aB, L, c3, c4, c5, c6, c7, aC, N, c8 int32
	var c9, da, db, dc, aD, s, dd, de, df, dg, dh, di, aE, O, dj, dk int32
	var dl, dm, dn, aF, j, do, dp, dq, dr, ds, dt, du, aG, P, dv, dw int32
	var dx, dy, dz, aH, t, dA, dB, dC, dD, dE, dF, aI, Q, dG, dH, dI int32
	var dJ, dK, aJ, u, dL, dM, dN, dO, dP, dQ, aK, k, dR, dS, dT, dU int32
	var dV, dW, dX, aL, v, dY, dZ, d0, d1, d2, d3, aM, f, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, aN, R, ec, ed, ee, ef, eg, aO, w, eh, ei int32
	var ej, ek, el, em, aP, l, en, eo, ep, eq, er, es, et, aQ, x, eu int32
	var aR, ev, ew, ex, ey, aS, S, ez, eA, eB, eC, eD, aT, y, eE, eF int32
	var eG, eH, eI, eJ, aU, z, eK, eL, eM, eN, eO, eP, aV, T, eQ, eR int32
	var eS, eT, eU, aW, A, eV, eW, eX, eY, eZ, e0, aX, n, e1, e2, e3 int32
	var e4, e5, e6, e7, aY, U, e8, e9, fa, fb, fc, aZ, V, fd, fe, ff int32
	var fg, fh, a0, W, fi, fj, fk, fl, fm, a1, X, fn, fo, fp, fq, fr int32
	var a2, a3, a4, ab, a5, ac, a6, a7, Y int32
	a8 = m.G0
	b = a8 - 208
	m.G0 = b
	ad = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		Y = ad
		goto b
	}
	B = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	bc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	ae = Fn3034(m, b+188, b+192, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47]))) = ae
	if ae == 0 {
		goto a
	}
	d = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	af = Fn3034(m, b+184, b+192, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = af
	if af == 0 {
		goto a
	}
	C = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	bp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	bq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[57])))
	ag = Fn3034(m, b+180, b+192, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[58]))) = ag
	if ag == 0 {
		goto a
	}
	g = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bs
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ah
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	ai = Fn3034(m, b+176, b+192, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))) = ai
	if ai == 0 {
		goto a
	}
	o = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	bC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	aj = Fn3034(m, b+172, b+192, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65]))) = aj
	if aj == 0 {
		goto a
	}
	e = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	ak = Fn3034(m, b+168, b+192, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = ak
	if ak == 0 {
		goto a
	}
	h = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	al = Fn3034(m, b+164, b+192, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74]))) = al
	if al == 0 {
		goto a
	}
	D = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	bV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[56])))
	bW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	am = Fn3034(m, b+160, b+192, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[77]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	an = Fn3034(m, b+156, b+192, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79]))) = an
	if an == 0 {
		goto a
	}
	E = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	ao = Fn3034(m, b+152, b+192, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[81]))) = ao
	if ao == 0 {
		goto a
	}
	q = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	ap = Fn3034(m, b+148, b+192, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	aq = Fn3034(m, b+144, b+192, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87]))) = aq
	if aq == 0 {
		goto a
	}
	F = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	ar = Fn3034(m, b+140, b+192, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[90]))) = ar
	if ar == 0 {
		goto a
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = as
	Z = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[44])))
	cr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[92])))
	cs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[93])))
	at = Fn3034(m, b+136, b+192, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[94]))) = at
	if at == as {
		goto a
	}
	G = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[44])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[96])))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[46])))
	au = Fn3034(m, b+132, b+192, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[97]))) = au
	if au == 0 {
		goto a
	}
	H = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	cC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	av = Fn3034(m, b+128, b+192, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[100]))) = av
	if av == 0 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aw
	aa = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[44])))
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[102])))
	ax = Fn3034(m, b+124, b+192, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[103]))) = ax
	if ax == aw {
		goto a
	}
	I = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	cK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	cL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[46])))
	ay = Fn3034(m, b+120, b+192, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106]))) = ay
	if ay == 0 {
		goto a
	}
	J = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	cP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[108])))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[46])))
	az = Fn3034(m, b+116, b+192, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[109]))) = az
	if az == 0 {
		goto a
	}
	K = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	cU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
	cV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	aA = Fn3034(m, b+112, b+192, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[113]))) = aA
	if aA == 0 {
		goto a
	}
	i = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	aB = Fn3034(m, b+108, b+192, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119]))) = aB
	if aB == 0 {
		goto a
	}
	L = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[121])))
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[122])))
	aC = Fn3034(m, b+104, b+192, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[123]))) = aC
	if aC == 0 {
		goto a
	}
	N = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	db = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[125])))
	dc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[126])))
	aD = Fn3034(m, b+100, b+192, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[127]))) = aD
	if aD == 0 {
		goto a
	}
	s = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = de
	df = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	dh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	di = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	aE = Fn3034(m, b+96, b+192, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131]))) = aE
	if aE == 0 {
		goto a
	}
	O = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	dm = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[111])))
	dn = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[133])))
	aF = Fn3034(m, b+92, b+192, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[134]))) = aF
	if aF == 0 {
		goto a
	}
	j = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	dt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	du = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	aG = Fn3034(m, b+88, b+192, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137]))) = aG
	if aG == 0 {
		goto a
	}
	P = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	dy = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[139])))
	dz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[122])))
	aH = Fn3034(m, b+84, b+192, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140]))) = aH
	if aH == 0 {
		goto a
	}
	t = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	dE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[142])))
	dF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[143])))
	aI = Fn3034(m, b+80, b+192, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[144]))) = aI
	if aI == 0 {
		goto a
	}
	Q = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[44])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[146])))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[147])))
	aJ = Fn3034(m, b+76, b+192, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	dP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	dQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[151])))
	aK = Fn3034(m, b+72, b+192, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[152]))) = aK
	if aK == 0 {
		goto a
	}
	k = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	dW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	aL = Fn3034(m, b+68, b+192, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155]))) = aL
	if aL == 0 {
		goto a
	}
	v = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	aM = Fn3034(m, b+64, b+192, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160]))) = aM
	if aM == 0 {
		goto a
	}
	f = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	ea = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	eb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	aN = Fn3034(m, b+60, b+192, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165]))) = aN
	if aN == 0 {
		goto a
	}
	R = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44])))
	ef = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
	eg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[168])))
	aO = Fn3034(m, b+56, b+192, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[169]))) = aO
	if aO == 0 {
		goto a
	}
	w = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	el = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111])))
	em = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[172])))
	aP = Fn3034(m, b+52, b+192, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173]))) = aP
	if aP == 0 {
		goto a
	}
	l = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	aQ = Fn3034(m, b+48, b+192, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176]))) = aQ
	if aQ == 0 {
		goto a
	}
	x = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eu
	aR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aR
	ev = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	ex = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	ey = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[178])))
	aS = Fn3034(m, b+44, b+192, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[179]))) = aS
	if aS == 0 {
		goto a
	}
	S = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	eC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[125])))
	eD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[181])))
	aT = Fn3034(m, b+40, b+192, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[182]))) = aT
	if aT == 0 {
		goto a
	}
	y = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	eI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[184])))
	eJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	aU = Fn3034(m, b+36, b+192, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[186]))) = aU
	if aU == 0 {
		goto a
	}
	z = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[111])))
	eP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	aV = Fn3034(m, b+32, b+192, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189]))) = aV
	if aV == 0 {
		goto a
	}
	T = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	eT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[125])))
	eU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[191])))
	aW = Fn3034(m, b+28, b+192, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[192]))) = aW
	if aW == 0 {
		goto a
	}
	A = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	eZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[111])))
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[195])))
	aX = Fn3034(m, b+24, b+192, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[196]))) = aX
	if aX == 0 {
		goto a
	}
	n = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[198])))
	aY = Fn3034(m, b+20, b+192, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199]))) = aY
	if aY == 0 {
		goto a
	}
	U = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
	fb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[201])))
	fc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[202])))
	aZ = Fn3034(m, b+16, b+192, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[203]))) = aZ
	if aZ == 0 {
		goto a
	}
	V = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[44])))
	fg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[193])))
	fh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[205])))
	a0 = Fn3034(m, b+12, b+192, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[206]))) = a0
	if a0 == 0 {
		goto a
	}
	W = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	fl = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[208])))
	fm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[209])))
	a1 = Fn3034(m, b+8, b+192, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[210]))) = a1
	if a1 == 0 {
		goto a
	}
	X = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[44])))
	fq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[212])))
	fr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[213])))
	a2 = Fn3034(m, b+4, b+192, fp, fq, fr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[214]))) = a2
	if a2 == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		Y = 0
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	ab = 0
	if a4 == ab {
		a7 = ab
		goto c
	}
	Y = ab
b:
	m.G0 = b + 208
	return Y
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = a7
	goto b
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		Y = ad
		goto b
	}
	ac = -1
	a6 = a5 + ac
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		Y = ac
		goto b
	}
	a7 = ac
	goto c
}
func Fn3360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, dl, b, dm, aa, am, aU, dn, do, an, aV, ao, ap, aq, ar, aW int32
	var as, aX, at, dp, aY, aZ, a0, au, a1, av, a2, a3, dq, N, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, ab, bc, ac, dr, ds, dt, c, bd, be, du int32
	var aw, dv, O, bf, bg, dw, dx, dy, bh, j, dz, bi, dA, bj, dB, dC int32
	var k, bk, bl, dD, dE, ax, ay, bm, bn, bo, bp, F, P, bq, br, bs int32
	var dF, bt, bu, bv, bw, d, bx, dG, by, dH, bz, dI, dJ, v, bA, bB int32
	var dK, bC, dL, az, dM, Q, bD, bE, dN, dO, dP, aA, R, dQ, bF, bG int32
	var w, dR, bH, bI, dS, dT, bJ, e, dU, bK, bL, x, aB, bM, bN, aC int32
	var dV, t, aD, dW, aE, aF, bO, bP, bQ, bR, S, bS, G, bT, bU, ad int32
	var bV, bW, bX, bY, bZ, b0, aG, b1, b2, y, dX, aH, z, dY, b3, aI int32
	var b4, aJ, b5, dZ, A, B, C, d0, b6, d1, b7, d2, d3, H, b8, b9 int32
	var d4, d5, ca, d6, cb, d7, d8, cc, cd, ce, cf, cg, ch, ci, d9, cj int32
	var ea, ck, eb, ec, ed, cl, ee, ef, eg, eh, I, cm, cn, co, cp, ei int32
	var ej, aK, aL, cq, cr, cs, ct, g, cu, aM, cv, ek, f, cw, h, cx int32
	var cy, cz, cA, T, cB, cC, cD, cE, i, u, l, cF, cG, U, n, cH int32
	var cI, cJ, cK, el, em, en, eo, ep, aN, cL, cM, eq, aO, ae, af, er int32
	var cN, es, cO, et, eu, J, cP, cQ, cR, ev, ag, ew, ex, ey, cS, cT int32
	var cU, V, ez, eA, W, aP, cV, cW, K, eB, eC, X, cX, cY, cZ, c0 int32
	var D, E, c1, c2, c3, c4, c5, c6, o, p, q, r, ah, c7, c8, c9 int32
	var da, db, dc, Y, L, dd, aQ, eD, aR, ai, aS, de, s, aj, df, dg int32
	var ak, eE, eF, eG, dh, eH, eI, eJ, al, di, dj, dk, Z int32
	var eK int64
	_, _, _ = dt, eG, eJ
	aT = 0
	dl = m.G0
	b = dl - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	dm = m.G1
	eK = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	if l3 == aT {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 37406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 98896
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ac+98279, b)
	a = m.M
g:
	dk = m.G1
	Fn3321(m, dk+37375, 12, dk+1304)
	a = m.M
	Z = 0
h:
	m.G0 = b + 96
	return Z
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == 0 {
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < di {
		goto g
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	if dj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	dh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dh + 37406
	eH = m.G10
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, dh+98852, b+64)
	a = m.M
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 37406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 98896
	eE = m.G10
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, ak+98279, b+32)
	a = m.M
	goto b
i:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[216])))
	aw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[217])))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, du, aw, dv)
	a = m.M
	if O == bd {
		goto af
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		j = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bf + 1
	j = O
y:
	dz = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[218])))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bj == 0 {
		goto ag
	}
	dB = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, j, bi)
	a = m.M
	k = dB
ah:
	if k != 0 {
		goto ai
	}
	c4 = j
	c5 = 13
aj:
	c6 = 0
	o = c4
	p = c5
	q = c6
	r = c6
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if r == 0 {
		Y = p
		L = q
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		Y = p
		L = q
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		Y = p
		L = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	Y = p
	L = q
j:
	dd = m.G1
	Fn3321(m, dd+37375, Y, dd+1304)
	a = m.M
	if L != 0 {
		aQ = L
		goto z
	}
	s = 0
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		Z = s
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < df {
		Z = s
		goto h
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dg
	if dg != 0 {
		Z = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Z = s
	goto h
v:
	if l2 != 1 {
		goto ad
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bc {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	c = ab
	goto i
w:
	dn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+87)))
	if do&4 == 0 {
		goto al
	}
	an = l2 << 2
	aV = l1 + an
	ao = b + 80 + an
	ap = 0
am:
	aq = ap << 2
	ar = *(*int32)(unsafe.Add(a, uint32(l3+16+aq)))
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aW == 0 {
		goto an
	}
	as = ao + 4
	aX = aW
	at = b + 76 + an
ao:
	dp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dp == ar {
		goto ap
	}
	aY = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if aZ != 0 {
		as = as + aY
		aX = aZ
		at = at + aY
		goto ao
	}
an:
	a0 = Fn3361(m, ar, b+80, ao, b+92)
	a = m.M
	if a0 != 1 {
		goto aq
	}
	au = *(*int32)(unsafe.Add(a, uint32(aV+aq)))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
as:
	a3 = ap + 1
	if a3 != aa {
		ap = a3
		goto am
	}
at:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < l2 {
		c = N
		goto i
	}
	a4 = (1 - l2) & 7
	if a4 == 0 {
		a9 = l2
		goto au
	}
	a5 = l2
	a6 = a4
av:
	if N == 0 {
		goto x
	}
	a7 = a5 + 1
	a8 = a6 + -1
	if a8 != 0 {
		a5 = a7
		a6 = a8
		goto av
	}
	a9 = a7
au:
	if uint32(l2+6) < 7 {
		c = N
		goto i
	}
	ba = a9 + -1
aw:
	if N == 0 {
		goto x
	}
	bb = ba + 8
	if bb != 0 {
		ba = bb
		goto aw
	}
	c = N
	goto i
ac:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	goto w
aq:
	if a0 != -1 {
		goto ae
	}
	goto b
al:
	dq = Fn3362(m, l3, b+80, b+76, l2, aa)
	a = m.M
	if dq < 0 {
		goto b
	}
	goto at
ap:
	av = *(*int32)(unsafe.Add(a, uint32(aV+aq)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(at))) = av
	goto as
A:
	if 1073741823 < aR {
		s = ai
		goto d
	}
	de = aR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = de
	if de != 0 {
		s = ai
		goto d
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	s = ai
	goto d
z:
	eD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = eD
	ai = 0
	aS = aQ
	goto A
B:
	c4 = 0
	c5 = 13
	goto aj
af:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto az
	}
	dw = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bh = Fn3322(m, aw)
	a = m.M
	if bh == 0 {
		goto B
	}
	j = bh
	goto y
ag:
	dC = m.Env.PyObject_GetAttr(m, j, bi)
	a = m.M
	k = dC
	goto ah
ai:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	dD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dE = m.G43
	if dD == dE {
		goto aA
	}
	F = 0
	P = k
	bq = b + 84
	br = -2147483648
aB:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	dF = Fn3317(m, P, bq, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dF
	if F == bs {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d != 0 {
		goto aC
	}
	bx = m.G1
	Fn3321(m, bx+37375, 13, bx+1304)
	a = m.M
	s = 0
	goto d
aA:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bm + 1
aD:
	bn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bn + 1
aE:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	F = ay
	P = ax
	bq = b + 80
	br = 1
	goto aB
aC:
	dG = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[219])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bz == 0 {
		goto aF
	}
	dI = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	v = dI
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	if v != 0 {
		goto aH
	}
	c2 = 15
aI:
	c3 = m.G1
	Fn3321(m, c3+37375, c2, c3+1304)
	a = m.M
	aQ = d
	goto z
aF:
	dJ = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	v = dJ
	goto aG
aH:
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dK = m.G5
	if v != dK {
		goto e
	}
	bC = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[216])))
	az = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[220])))
	dM = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dL, az, dM)
	a = m.M
	if Q == 0 {
		goto aJ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	R = Q
aL:
	dQ = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[221])))
	w = m.Env.X_PyType_Lookup(m, bF, bG)
	a = m.M
	if w == 0 {
		goto aM
	}
	dR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dR)+136))
	if bH != 0 {
		goto aN
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		e = w
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bI + 1
	e = w
G:
	dU = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[222])))
	x = m.Env.X_PyType_Lookup(m, bK, bL)
	a = m.M
	if x == 0 {
		goto aO
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)+136))
	if bM != 0 {
		goto aP
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		t = x
		aD = aB
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bN + 1
	t = x
	aD = aB
H:
	dW = m.G43
	if aD == dW {
		goto aQ
	}
	S = t
	bS = -2147483648
	G = 0
	bT = b + 84
aR:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	ad = Fn3317(m, S, bT, bS)
	a = m.M
	if G == bU {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto I
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	if ad == 0 {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		goto J
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b0
	if b0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b1 {
		goto K
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = b2
	if b2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aH = dX
aS:
	z = *(*int32)(unsafe.Add(a, uint32(aH)))
	if z == 0 {
		goto aT
	}
	dY = m.G5
	if z != dY {
		goto aU
	}
aT:
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if b3 != 0 {
		aH = b3
		goto aS
	}
	aI = 0
	A = aI
	B = aI
	C = aI
aV:
	d0 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[219])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b7 == 0 {
		goto aW
	}
	d2 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, c, b6)
	a = m.M
	H = d2
aX:
	if H != 0 {
		goto aY
	}
	cs = 17
aZ:
	ct = m.G1
	Fn3321(m, ct+37375, cs, ct+1304)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(y)+88))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = cu
	if g != 0 {
		goto a0
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	cv = *(*int32)(unsafe.Add(a, uint32(y)+92))
	ek = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aM
	i = aM
	u = cu
	l = ek
f:
	if l == 0 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto p
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	U = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if U == 0 {
		ae = i
		af = g
		goto q
	}
	n = Fn3359(m, e, U)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto M
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	if n == 0 {
		ae = i
		af = g
		goto q
	}
	el = m.G31
	if n == el {
		goto N
	}
	em = m.G30
	if n == em {
		goto N
	}
	en = m.G5
	if n != en {
		goto a1
	}
N:
	eo = m.G31
	aN = base.B2i32(n == eo)
a2:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto O
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	if aN < 0 {
		ae = i
		af = g
		goto q
	}
	if aN != 0 {
		goto a3
	}
	eq = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3363(m, eq, u, g, i)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	ae = aO
	af = aO
q:
	Fn3364(m, y, C, B, A)
	a = m.M
	o = ae
	p = 16
	q = d
	r = af
	goto c
P:
	c2 = 16
	goto aI
r:
	c1 = 0
	o = c1
	p = 16
	q = d
	r = c1
	goto c
a:
	o = D
	p = E
	q = d
	r = 0
	goto c
e:
	er = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[219])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if cO == 0 {
		goto a4
	}
	et = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	J = et
a5:
	cP = 0
	if J != 0 {
		goto a6
	}
	o = cP
	p = 19
	q = d
	r = 0
	goto c
aJ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto Q
	}
	dN = m.G11
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bE, dO)
	a = m.M
	if dP != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto P
Q:
	aA = Fn3322(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	if aA == 0 {
		goto P
	}
	R = aA
	goto aL
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aN:
	bJ = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, w, R, bF)
	a = m.M
	if bJ == 0 {
		goto r
	}
	e = bJ
	goto G
aM:
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetObject(m, dT, bG)
	a = m.M
	goto r
o:
	aK = 16
	aL = 0
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		D = aL
		E = aK
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		D = aL
		E = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	D = aL
	E = aK
	goto a
aO:
	ei = m.G4
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	m.Env.PyErr_SetObject(m, ej, bL)
	a = m.M
	goto o
aP:
	aC = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, x, R, bK)
	a = m.M
	if aC == 0 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	t = aC
	aD = dV
	goto H
aQ:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bO {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bO + 1
a8:
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
a9:
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bQ {
		goto R
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	S = aE
	bS = 1
	G = aF
	bT = b + 80
	goto aR
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b4 + 1
ba:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b5 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b5 + 1
bb:
	dZ = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = dZ
	B = z
	C = aJ
	goto aV
aW:
	d3 = m.Env.PyObject_GetAttr(m, c, b6)
	a = m.M
	H = d3
	goto aX
aY:
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b8 {
		goto S
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b9
	if b9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d4 = m.G5
	if H != d4 {
		goto bc
	}
	d5 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[219])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d6)+76))
	if cb == 0 {
		goto bd
	}
	d7 = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, c, ca, d)
	a = m.M
	cc = d7
be:
	if !(0 <= cc) {
		cs = 18
		goto aZ
	}
bc:
	if C == 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cd {
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ce
	if ce != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ch {
		goto u
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ci
	if ci != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	d9 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[223])))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ea)+64))
	if ck != 0 {
		goto bf
	}
	eb = m.Env.PyObject_Call(m, e, cj, int32(0))
	a = m.M
	I = eb
T:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto U
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if I == 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < co {
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cp
	if cp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
bd:
	d8 = m.Env.PyObject_SetAttr(m, c, ca, d)
	a = m.M
	cc = d8
	goto be
bf:
	ec = m.G1
	ed = m.Env.Py_EnterRecursiveCall(m, ec+15237)
	a = m.M
	if ed != 0 {
		goto V
	}
	cl = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, e, cj, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cl != 0 {
		I = cl
		goto T
	}
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		goto V
	}
	ef = m.G1
	eg = m.G12
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+46857)
	a = m.M
V:
	I = 0
	goto T
a0:
	f = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cw + 1
bg:
	h = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	if h == 0 {
		goto W
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cx + 1
W:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cy + 1
bh:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cz + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	cA = *(*int32)(unsafe.Add(a, uint32(y)+92))
	T = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = g
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	if h == 0 {
		i = 0
		u = f
		l = T
		goto f
	}
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		i = h
		u = f
		l = T
		goto f
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		i = h
		u = f
		l = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = h
	u = f
	l = T
	goto f
X:
	if h != 0 {
		goto bj
	}
	i = 0
	u = f
	l = T
	goto f
a3:
	Fn3309(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Fn3309(m, g)
	a = m.M
	Fn3309(m, i)
	a = m.M
	Fn3364(m, y, C, B, A)
	a = m.M
	goto e
a1:
	ep = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aN = ep
	goto a2
a4:
	eu = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	J = eu
	goto a5
a6:
	cQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cQ {
		goto Y
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cR
	if cR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if d == J {
		goto bk
	}
	ev = m.G1
	ag = m.Env.PyObject_Repr(m, c)
	a = m.M
	if ag != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
bm:
	Y = 20
	L = d
	goto j
Z:
	V = 20
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[224])))
	W = Fn3366(m, b+92, eA)
	a = m.M
	if W == 0 {
		D = cP
		E = V
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cV {
		goto aa
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cW
	if cW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	eB = m.G6
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	X = Fn3317(m, eC, b+84, -2147483647)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cX {
		goto ab
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cY
	if cY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	if X == 0 {
		D = K
		E = V
		goto a
	}
	Fn3367(m, X)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cZ {
		D = K
		E = V
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c0
	if c0 != 0 {
		D = K
		E = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	o = K
	p = V
	q = d
	r = 0
	goto c
bk:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if cT <= 1073741823 {
		goto bn
	}
	s = d
	goto d
bl:
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[225])))
	ex = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ey = m.G17
	if ex == ey {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
		goto Z
	}
	cS = Fn3365(m, ag, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	if cS == 0 {
		goto bm
	}
	goto Z
bn:
	cU = cT + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	aR = cU
	ai = d
	aS = d
	goto A
}
func Fn4000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d1, b, bo, d2, aj, bp, aQ, bq, aR, br, d3, d4, aS, bs, aT, bt int32
	var ak, d5, d6, d7, d8, d9, bu, aU, aV, bv, ea, bw, bx, aW, B, C int32
	var eb, ec, ed, ee, by, f, bz, aX, al, ef, eg, o, bA, bB, eh, ei int32
	var ej, ek, bC, bD, bE, bF, bG, bH, bI, bJ, el, bK, em, bL, en, eo int32
	var k, aY, bM, aZ, ep, eq, p, bN, a0, bO, bP, bQ, bR, er, es, a1 int32
	var c, bS, a2, bT, bU, bV, et, bW, bX, eu, bY, ev, ew, bZ, ex, b0 int32
	var ey, ez, h, b1, eA, b2, eB, b3, eC, eD, d, D, b4, eE, eF, b5 int32
	var b6, am, b7, eG, b8, a3, b9, ca, L, eH, eI, eJ, eK, a4, cb, cc int32
	var cd, eL, eM, eN, an, ce, a5, cf, cg, ch, a6, N, O, ci, cj, j int32
	var ck, cl, eO, a7, t, P, cm, eP, eQ, cn, co, cp, cq, cr, cs, e int32
	var g, ct, eR, a8, eS, Q, cu, cv, eT, eU, eV, cw, q, eW, cx, eX int32
	var cy, eY, eZ, u, cz, cA, E, cB, cC, cD, l, cE, cF, cG, cH, e0 int32
	var e1, e2, e3, cI, cJ, e4, ao, e5, ap, e6, e7, n, cK, cL, e8, e9 int32
	var aq, cM, a9, cN, cO, cP, cQ, cR, fa, fb, i, cS, v, cT, fc, cU int32
	var fd, fe, cV, ff, fg, ar, cW, cX, cY, cZ, c0, c1, c2, c3, c4, fh int32
	var c5, c6, fi, fj, as, c7, c8, c9, da, db, dc, dd, de, df, fk, dg int32
	var fl, dh, di, dj, R, dk, dl, dm, dn, fm, do, dp, fn, fo, fp, ba int32
	var bb, dq, dr, ds, dt, at, au, bc, bd, be, bf, bg, s, S, T, F int32
	var U, V, W, X, Y, Z, du, dv, dw, dx, dy, dz, dA, dB, av, dC int32
	var dD, dE, bh, bi, bj, bk, bl, bm, bn, aa, ab, ac, ad, ae, af, ag int32
	var dF, dG, aw, ax, ay, az, aA, w, dH, dI, G, H, I, J, K, dJ int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, dK, dL, x, y, z, A int32
	var dM, dN, dO, dP, dQ, dR, r, aL, dS, dT, aM, dU, dV, ah, aN, fq int32
	var fr, fs, aO, dW, dX, aP, dY, dZ, d0, ai int32
	var ft int64
	_, _, _, _, _ = d7, eK, eN, fp, fs
	d1 = m.G0
	b = d1 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bo = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d2
	ft = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ft
	if l3 == 0 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto y
	}
	bp = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto z
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 35245
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 24710
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, ak+98279, b+48)
	a = m.M
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP == 0 {
		goto m
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dY {
		goto m
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dZ
	if dZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	d0 = m.G1
	Fn3792(m, d0+35199, 296, d0+969)
	a = m.M
	ai = 0
f:
	m.G0 = b + 128
	return ai
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aO == 0 {
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dW {
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dX
	if dX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN + 35245
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN + 24710
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+98279, b+80)
	a = m.M
	goto d
al:
	ah = B + 2
	goto a
am:
	ah = B + 3
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bz + 1
an:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	o = m.Env.PyObject_VectorcallMethod(m, eg, b+112, int32(-2147483647), al)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if o != 0 {
		goto ao
	}
	at = al
	au = 297
n:
	bc = 0
	G = bc
	H = at
	I = bc
	J = bc
	K = au
b:
	dJ = m.G1
	Fn3792(m, dJ+35199, K, dJ+969)
	a = m.M
	aB = 0
	aC = G
	aD = H
	aE = I
	aF = J
B:
	if aC == 0 {
		x = aB
		y = aD
		z = aE
		A = aF
		goto o
	}
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
ap:
	dK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dK {
		x = aG
		y = aI
		z = aJ
		A = aK
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dL
	if dL != 0 {
		x = aG
		y = aI
		z = aJ
		A = aK
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	x = aG
	y = aI
	z = aJ
	A = aK
o:
	if z == 0 {
		goto p
	}
	dM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dM {
		goto p
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	if dN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dO {
		goto q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dP
	if dP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if y == 0 {
		r = x
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dQ {
		r = x
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dR
	if dR != 0 {
		r = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = x
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto r
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dS {
		goto r
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dT
	if dT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 0 {
		ai = r
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dU {
		ai = r
		goto f
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dV
	if dV != 0 {
		ai = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ai = r
	goto f
C:
	bu = (2 - l2) & 3
	if bu == 0 {
		aW = l2
		goto aq
	}
	aU = l2
	aV = b + 104 + l2<<2
	bv = bu
ar:
	ea = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ea == 0 {
		ah = aU
		goto a
	}
	bw = aU + 1
	bx = bv + -1
	if bx != 0 {
		aU = bw
		aV = aV + 4
		bv = bx
		goto ar
	}
	aW = bw
aq:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = aW
	C = b + 104 + aW<<2
as:
	eb = *(*int32)(unsafe.Add(a, uint32(C)))
	if eb == 0 {
		ah = B
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if ec != 0 {
		goto at
	}
	ah = B + 1
	goto a
ai:
	d8 = m.G1
	d9 = Fn3958(m, l3, bp, b+112, b+104, l2, aj, d8+35245)
	a = m.M
	if d9 < 0 {
		goto d
	}
	goto C
y:
	if l2 != 2 {
		goto ak
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bs {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bs + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bt {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bt + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	goto g
z:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < br {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = br + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	d3 = m.G1
	d4 = Fn3958(m, l3, bp, b+112, b+104, l2, aj, d3+35245)
	a = m.M
	if d4 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bq {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bq + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	goto z
at:
	ed = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ed == 0 {
		goto al
	}
	ee = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if ee == 0 {
		goto am
	}
	by = B + 4
	if by != 2 {
		B = by
		C = C + 16
		goto as
	}
	goto g
h:
	if w == 0 {
		goto s
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		goto s
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	G = ax
	H = aw
	I = az
	J = ay
	K = aA
	goto b
t:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		aw = aa
		ax = ab
		ay = ac
		az = ad
		aA = af
		w = ag
		goto h
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dG
	if dG != 0 {
		aw = aa
		ax = ab
		ay = ac
		az = ad
		aA = af
		w = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aw = aa
	ax = ab
	ay = ac
	az = ad
	aA = af
	w = ag
	goto h
D:
	if bl == 0 {
		aw = bh
		ax = bi
		ay = bj
		az = bk
		aA = bm
		w = bn
		goto h
	}
	aa = bh
	ab = bi
	ac = bj
	ad = bk
	ae = bl
	af = bm
	ag = bn
	goto t
E:
	dD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	bh = dw
	bi = dx
	bj = dy
	bk = dz
	bl = dA
	bm = dB
	bn = dC
	goto D
i:
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto G
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if Y == 0 {
		bh = S
		bi = T
		bj = U
		bk = V
		bl = W
		bm = X
		bn = Z
		goto D
	}
	dw = S
	dx = T
	dy = U
	dz = V
	dA = W
	dB = X
	av = Y
	dC = Z
	goto E
H:
	s = 0
	if be == s {
		G = bd
		H = s
		I = bf
		J = s
		K = bg
		goto b
	}
	S = s
	T = bd
	F = be
	U = s
	V = bf
	W = s
	X = bg
	Y = s
	Z = s
	goto i
ao:
	eh = m.G31
	if o == eh {
		goto I
	}
	ei = m.G30
	if o == ei {
		goto I
	}
	ej = m.G5
	if o != ej {
		goto ay
	}
I:
	ek = m.G31
	bE = base.B2i32(o == ek)
az:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if bE == 0 {
		goto aA
	}
	bH = m.G30
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		r = bH
		goto c
	}
	bJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	r = bJ
	goto c
ay:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bC <= bD {
		bE = bD
		goto az
	}
	bd = 0
	be = o
	bf = bC
	bg = 297
	goto H
aA:
	el = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[229])))
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bL == 0 {
		goto aB
	}
	en = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, f, bK)
	a = m.M
	k = en
aC:
	aY = 299
	if k == 0 {
		at = al
		au = aY
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bM + 1
aD:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	p = m.Env.PyObject_VectorcallMethod(m, eq, b+112, int32(-2147483647), aZ)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto u
	}
	a0 = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		bP = a0
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO
aE:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if p == 0 {
		at = aZ
		au = aY
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	a1 = 0
	c = m.Env.PyObject_VectorcallMethod(m, es, b+112, int32(-2147483646), a1)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto v
	}
	a2 = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		bU = a2
		goto aG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT
aG:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if c == 0 {
		at = a1
		au = aY
		goto n
	}
	et = m.G5
	if c != et {
		goto aH
	}
	bW = m.G30
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	eu = m.G5
	if 1073741823 < bX {
		dr = bW
		ds = eu
		goto aI
	}
	bY = m.G30
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	ev = m.G5
	dr = bY
	ds = ev
aI:
	dt = 0
	aG = dr
	aH = ds
	aI = dt
	aJ = 0
	aK = dt
	goto ap
aB:
	eo = m.Env.PyObject_GetAttr(m, f, bK)
	a = m.M
	k = eo
	goto aC
aH:
	ew = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[232])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if b0 == 0 {
		goto aJ
	}
	ey = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	h = ey
aK:
	if h != 0 {
		goto aL
	}
	b1 = 0
	G = c
	H = a1
	I = b1
	J = b1
	K = 302
	goto b
aJ:
	ez = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	h = ez
	goto aK
aL:
	eA = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[233])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if b3 == 0 {
		goto aM
	}
	eC = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, b2)
	a = m.M
	d = eC
aN:
	if d != 0 {
		goto aO
	}
	D = 0
	S = D
	T = c
	F = h
	U = D
	V = D
	W = D
	X = 302
	Y = D
	Z = D
	goto i
aM:
	eD = m.Env.PyObject_GetAttr(m, c, b2)
	a = m.M
	d = eD
	goto aN
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eE = m.G21
	if b4 == eE {
		goto aP
	}
	eF = m.G20
	if b4 != eF {
		goto aQ
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b5 != 2 {
		L = b5
		goto K
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b7 {
		b8 = b6
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b7 + 1
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = eG
aR:
	a3 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if b9 <= 1073741823 {
		cg = am
		ch = b9
		a6 = a3
		goto L
	}
	N = am
	O = a3
M:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		e = N
		g = O
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj == 0 {
		cq = N
		cr = d
		cs = O
		goto N
	}
	e = N
	g = O
j:
	ct = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[234])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[235])))
	eS = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a8, eS)
	a = m.M
	if Q == 0 {
		goto aS
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cu {
		q = Q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cu + 1
	q = Q
O:
	eW = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[236])))
	eX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cy == 0 {
		goto aT
	}
	eY = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, q, cx)
	a = m.M
	u = eY
aU:
	if u == 0 {
		dk = q
		goto P
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto Q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	E = m.Env.PyNumber_Invert(m, u)
	a = m.M
	if E != 0 {
		goto aV
	}
	cB = 0
	dw = g
	dx = c
	dy = e
	dz = h
	dA = cB
	dB = 303
	av = u
	dC = cB
	goto E
w:
	dq = 0
	aa = dq
	ab = c
	ac = ba
	ad = h
	ae = d
	af = bb
	ag = dq
	goto t
R:
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto S
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	if dn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	fm = Fn3973(m)
	a = m.M
	if fm != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dl
	do = m.G1
	if t != 0 {
		goto aX
	}
	dp = 24710
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do + dp
	fn = m.G25
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, do+49421, b+32)
	a = m.M
aW:
	bd = c
	be = t
	bf = h
	bg = 302
	goto H
N:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	e = cq
	g = cs
	goto j
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	eO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(eO)+112))
	t = m.T0[a7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if t != 0 {
		goto a0
	}
	dl = 0
	goto R
U:
	ba = 0
	bb = 302
	goto w
aQ:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aZ
	}
	goto U
L:
	*(*int32)(unsafe.Add(a, uint32(a6))) = ch + 1
	N = cg
	O = a6
	goto M
a1:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ce + 1
a2:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741824 <= cf {
		N = an
		O = a5
		goto M
	}
	cg = an
	ch = cf
	a6 = a5
	goto L
K:
	if L < 3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eH = m.G1
	eI = m.G25
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, eH+98363, b)
	a = m.M
	goto U
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 2 {
		goto a1
	}
	L = ca
	goto K
a3:
	a4 = 0
	cb = 302
	if L < a4 {
		ba = a4
		bb = cb
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	cc = m.G1
	if L == 1 {
		goto a4
	}
	cd = 24710
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc + cd
	eL = m.G25
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cc+49421, b+16)
	a = m.M
	ba = a4
	bb = cb
	goto w
a4:
	cd = 98896
	goto a5
a0:
	P = m.T0[a7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if P == 0 {
		dl = 1
		goto R
	}
	cm = 0
	eP = m.T0[a7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eQ = Fn3972(m, eP, 2)
	a = m.M
	if !(cm <= eQ) {
		cn = 0
		S = cn
		T = c
		F = t
		U = cm
		V = h
		W = cn
		X = 302
		Y = P
		Z = j
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		e = t
		g = P
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		e = t
		g = P
		goto j
	}
	cq = t
	cr = j
	cs = P
	goto N
V:
	G = c
	H = g
	I = h
	J = e
	K = 303
	goto b
aS:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto a6
	}
	eT = m.G11
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cv, eU)
	a = m.M
	if eV == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cw = Fn3813(m, a8)
	a = m.M
	if cw == 0 {
		goto V
	}
	q = cw
	goto O
aT:
	eZ = m.Env.PyObject_GetAttr(m, q, cx)
	a = m.M
	u = eZ
	goto aU
P:
	aa = g
	ab = c
	ac = e
	ad = h
	ae = dk
	af = 303
	ag = 0
	goto t
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	l = Fn3959(m, h, E, 1)
	a = m.M
	if l == 0 {
		dk = E
		goto P
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto X
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	e0 = m.G31
	if l == e0 {
		goto Z
	}
	e1 = m.G30
	if l == e1 {
		goto Z
	}
	e2 = m.G5
	if l != e2 {
		goto a7
	}
Z:
	e3 = m.G31
	cJ = base.B2i32(l == e3)
a8:
	e4 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[229])))
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if cJ != 0 {
		goto a9
	}
	if ap == 0 {
		goto ba
	}
	e6 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	n = e6
bb:
	cK = 305
	if n == 0 {
		R = cK
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cL + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	aq = m.Env.PyObject_VectorcallMethod(m, e9, b+112, int32(-2147483646), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto x
	}
	a9 = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		cO = a9
		goto bd
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto x
	}
	cO = cN
bd:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cP
	if cP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if aq == 0 {
		R = cK
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cQ {
		goto l
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cR
	if cR == 0 {
		c4 = aq
		goto aa
	}
l:
	fh = m.G5
	if e == fh {
		goto be
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c5 + 1
bf:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c6
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	as = m.Env.PyObject_VectorcallMethod(m, fj, b+112, int32(-2147483647), c6)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		goto ab
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	if as != 0 {
		goto bg
	}
	R = 310
k:
	G = c
	H = g
	I = l
	J = e
	K = R
	goto b
a7:
	cI = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cI {
		cJ = cI
		goto a8
	}
	R = 304
	goto k
ac:
	R = 307
	goto k
aa:
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	goto l
a9:
	if ap == 0 {
		goto bh
	}
	fa = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	i = fa
bi:
	if i == 0 {
		goto ac
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cS + 1
bj:
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v != 0 {
		goto bk
	}
	cT = 0
	S = g
	T = c
	F = i
	U = e
	V = l
	W = i
	X = 307
	Y = cT
	Z = cT
	goto i
ba:
	e7 = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	n = e7
	goto bb
bh:
	fb = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	i = fb
	goto bi
bk:
	fc = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < cU {
		goto bl
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = cU + 1
bl:
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = fe
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ar = m.Env.PyObject_VectorcallMethod(m, fg, b+112, int32(-2147483644), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto ae
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	if ar == 0 {
		goto ac
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c2 {
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c3
	if c3 != 0 {
		goto l
	}
	c4 = ar
	goto aa
ag:
	aB = dj
	aC = c
	aD = g
	aE = l
	aF = e
	goto B
be:
	de = m.G30
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	fk = m.G5
	if 1073741823 < df {
		dh = de
		di = fk
		goto bn
	}
	dg = m.G30
	*(*int32)(unsafe.Add(a, uint32(dg))) = df + 1
	fl = m.G5
	dh = dg
	di = fl
bn:
	aB = dh
	aC = c
	aD = g
	aE = l
	aF = di
	goto B
bg:
	c9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c9 {
		goto ah
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = da
	if da != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ah:
	db = m.G31
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < dc {
		dj = db
		goto ag
	}
	dd = m.G31
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 1
	dj = dd
	goto ag
aX:
	dp = 98896
	goto aY
}
func Fn4002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d0, b, bq, d1, aj, br, aN, bs, aO, bt, d2, d3, aP, bu, aQ, bv int32
	var ak, d4, d5, d6, d7, d8, bw, aR, aS, bx, d9, by, bz, aT, B, C int32
	var ea, eb, ec, ed, bA, f, bB, aU, al, ee, ef, n, bC, bD, eg, eh int32
	var ei, ej, bE, bF, bG, bH, bI, bJ, bK, bL, ek, bM, el, bN, em, en int32
	var k, aV, bO, aW, eo, ep, o, bP, aX, bQ, bR, bS, bT, eq, er, aY int32
	var c, bU, aZ, bV, bW, bX, es, bY, bZ, et, b0, eu, ev, b1, ew, b2 int32
	var ex, ey, g, b3, ez, b4, eA, b5, eB, eC, e, D, b6, eD, eE, b7 int32
	var b8, am, b9, eF, ca, a0, cb, cc, L, eG, eH, eI, eJ, a1, cd, ce int32
	var cf, eK, eL, eM, an, cg, a2, ch, ci, cj, a3, N, O, ck, cl, j int32
	var cm, cn, eN, a4, t, P, co, eO, eP, cp, cq, cr, cs, ct, cu, h int32
	var d, cv, eQ, a5, eR, Q, cw, cx, eS, eT, eU, cy, q, eV, cz, eW int32
	var cA, eX, eY, u, cB, cC, E, cD, cE, cF, p, cG, cH, cI, cJ, eZ int32
	var e0, e1, e2, cK, cL, e3, ao, e4, ap, e5, e6, l, cM, cN, e7, e8 int32
	var aq, cO, a6, cP, cQ, cR, cS, cT, e9, fa, i, cU, v, cV, cW, fb int32
	var cX, fc, fd, fe, ff, ar, cY, cZ, c0, c1, c2, c3, c4, c5, c6, fg int32
	var c7, c8, fh, fi, as, c9, da, db, dc, dd, de, df, dg, dh, fj, di int32
	var fk, at, au, R, dj, dk, dl, dm, fl, dn, do, fm, fn, fo, a7, a8 int32
	var dp, dq, dr, ds, av, aw, a9, ba, bb, bc, bd, s, S, T, F, U int32
	var V, W, X, Y, Z, dt, du, dv, dw, dx, dy, dz, dA, ax, dB, dC int32
	var dD, be, bf, bg, bh, bi, bj, bk, aa, ab, ac, ad, ae, af, ag, dE int32
	var dF, ay, az, aA, aB, aC, w, dG, dH, G, H, I, J, K, dI, bl int32
	var bm, bn, bo, bp, aD, aE, aF, aG, aH, dJ, dK, x, y, z, A, dL int32
	var dM, dN, dO, dP, dQ, r, aI, dR, dS, aJ, dT, dU, ah, aK, fp, fq int32
	var fr, aL, dV, dW, aM, dX, dY, dZ, ai int32
	var fs int64
	_, _, _, _, _ = d6, eJ, eM, fo, fr
	d0 = m.G0
	b = d0 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bq = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d1
	fs = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fs
	if l3 == 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto z
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto A
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 31747
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 24710
	d4 = m.G10
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ak+98279, b+48)
	a = m.M
e:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 0 {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dX {
		goto n
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dY
	if dY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	dZ = m.G1
	Fn3792(m, dZ+31701, 330, dZ+969)
	a = m.M
	ai = 0
f:
	m.G0 = b + 128
	return ai
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dV {
		goto e
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dW
	if dW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 31747
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 24710
	fp = m.G10
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, aK+98279, b+80)
	a = m.M
	goto d
ak:
	ah = B + 2
	goto a
al:
	ah = B + 3
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
am:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	n = m.Env.PyObject_VectorcallMethod(m, ef, b+112, int32(-2147483647), al)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if n != 0 {
		goto an
	}
	av = al
	aw = 332
o:
	a9 = 0
	G = a9
	H = av
	I = a9
	J = a9
	K = aw
b:
	dI = m.G1
	Fn3792(m, dI+31701, K, dI+969)
	a = m.M
	bl = 0
	bm = G
	bn = H
	bo = I
	bp = J
ao:
	if bm == 0 {
		x = bl
		y = bn
		z = bo
		A = bp
		goto p
	}
	aD = bl
	aE = bm
	aF = bn
	aG = bo
	aH = bp
ap:
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dJ {
		x = aD
		y = aF
		z = aG
		A = aH
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK
	if dK != 0 {
		x = aD
		y = aF
		z = aG
		A = aH
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	x = aD
	y = aF
	z = aG
	A = aH
p:
	if z == 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if A == 0 {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dN {
		goto r
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dO
	if dO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if y == 0 {
		r = x
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dP {
		r = x
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dQ
	if dQ != 0 {
		r = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = x
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dR {
		goto s
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dS
	if dS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ == 0 {
		ai = r
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dT {
		ai = r
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dU
	if dU != 0 {
		ai = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ai = r
	goto f
C:
	bw = (2 - l2) & 3
	if bw == 0 {
		aT = l2
		goto aq
	}
	aR = l2
	aS = b + 104 + l2<<2
	bx = bw
ar:
	d9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if d9 == 0 {
		ah = aR
		goto a
	}
	by = aR + 1
	bz = bx + -1
	if bz != 0 {
		aR = by
		aS = aS + 4
		bx = bz
		goto ar
	}
	aT = by
aq:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = aT
	C = b + 104 + aT<<2
as:
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	if ea == 0 {
		ah = B
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if eb != 0 {
		goto at
	}
	ah = B + 1
	goto a
ah:
	d7 = m.G1
	d8 = Fn3958(m, l3, br, b+112, b+104, l2, aj, d7+31747)
	a = m.M
	if d8 < 0 {
		goto d
	}
	goto C
z:
	if l2 != 2 {
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	goto g
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bt {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bt + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	d2 = m.G1
	d3 = Fn3958(m, l3, br, b+112, b+104, l2, aj, d2+31747)
	a = m.M
	if d3 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	goto A
at:
	ec = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ec == 0 {
		goto ak
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if ed == 0 {
		goto al
	}
	bA = B + 4
	if bA != 2 {
		B = bA
		C = C + 16
		goto as
	}
	goto g
h:
	if w == 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		goto t
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dH
	if dH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	G = az
	H = ay
	I = aB
	J = aA
	K = aC
	goto b
u:
	dE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dE {
		ay = aa
		az = ab
		aA = ac
		aB = ad
		aC = af
		w = ag
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dF
	if dF != 0 {
		ay = aa
		az = ab
		aA = ac
		aB = ad
		aC = af
		w = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ay = aa
	az = ab
	aA = ac
	aB = ad
	aC = af
	w = ag
	goto h
D:
	if bi == 0 {
		ay = be
		az = bf
		aA = bg
		aB = bh
		aC = bj
		w = bk
		goto h
	}
	aa = be
	ab = bf
	ac = bg
	ad = bh
	ae = bi
	af = bj
	ag = bk
	goto u
E:
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dC {
		goto F
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dD
	if dD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	be = dv
	bf = dw
	bg = dx
	bh = dy
	bi = dz
	bj = dA
	bk = dB
	goto D
i:
	dt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dt {
		goto G
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = du
	if du != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if Y == 0 {
		be = S
		bf = T
		bg = U
		bh = V
		bi = W
		bj = X
		bk = Z
		goto D
	}
	dv = S
	dw = T
	dx = U
	dy = V
	dz = W
	dA = X
	ax = Y
	dB = Z
	goto E
H:
	s = 0
	if bb == s {
		G = ba
		H = s
		I = bc
		J = s
		K = bd
		goto b
	}
	S = s
	T = ba
	F = bb
	U = s
	V = bc
	W = s
	X = bd
	Y = s
	Z = s
	goto i
an:
	eg = m.G31
	if n == eg {
		goto I
	}
	eh = m.G30
	if n == eh {
		goto I
	}
	ei = m.G5
	if n != ei {
		goto ay
	}
I:
	ej = m.G31
	bG = base.B2i32(n == ej)
az:
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if bG == 0 {
		goto aA
	}
	bJ = m.G30
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		r = bJ
		goto c
	}
	bL = m.G30
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	r = bL
	goto c
ay:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bE <= bF {
		bG = bF
		goto az
	}
	ba = 0
	bb = n
	bc = bE
	bd = 332
	goto H
aA:
	ek = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[229])))
	el = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bN == 0 {
		goto aB
	}
	em = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, f, bM)
	a = m.M
	k = em
aC:
	aV = 334
	if k == 0 {
		av = al
		aw = aV
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
aD:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	o = m.Env.PyObject_VectorcallMethod(m, ep, b+112, int32(-2147483647), aW)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto v
	}
	aX = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		bR = aX
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ
aE:
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if o == 0 {
		av = aW
		aw = aV
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bT + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	aY = 0
	c = m.Env.PyObject_VectorcallMethod(m, er, b+112, int32(-2147483646), aY)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto w
	}
	aZ = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		bW = aZ
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto w
	}
	bW = bV
aG:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if c == 0 {
		av = aY
		aw = aV
		goto o
	}
	es = m.G5
	if c != es {
		goto aH
	}
	bY = m.G30
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	et = m.G5
	if 1073741823 < bZ {
		dq = bY
		dr = et
		goto aI
	}
	b0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ + 1
	eu = m.G5
	dq = b0
	dr = eu
aI:
	ds = 0
	aD = dq
	aE = dr
	aF = ds
	aG = 0
	aH = ds
	goto ap
aB:
	en = m.Env.PyObject_GetAttr(m, f, bM)
	a = m.M
	k = en
	goto aC
aH:
	ev = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[232])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if b2 == 0 {
		goto aJ
	}
	ex = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	g = ex
aK:
	if g != 0 {
		goto aL
	}
	b3 = 0
	G = c
	H = aY
	I = b3
	J = b3
	K = 337
	goto b
aJ:
	ey = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	g = ey
	goto aK
aL:
	ez = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[233])))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if b5 == 0 {
		goto aM
	}
	eB = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, c, b4)
	a = m.M
	e = eB
aN:
	if e != 0 {
		goto aO
	}
	D = 0
	S = D
	T = c
	F = g
	U = D
	V = D
	W = D
	X = 337
	Y = D
	Z = D
	goto i
aM:
	eC = m.Env.PyObject_GetAttr(m, c, b4)
	a = m.M
	e = eC
	goto aN
aO:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eD = m.G21
	if b6 == eD {
		goto aP
	}
	eE = m.G20
	if b6 != eE {
		goto aQ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b7 != 2 {
		L = b7
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b9 {
		ca = b8
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b9 + 1
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ca = eF
aR:
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cb <= 1073741823 {
		ci = am
		cj = cb
		a3 = a0
		goto L
	}
	N = am
	O = a0
M:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		h = N
		d = O
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl == 0 {
		cs = N
		ct = e
		cu = O
		goto N
	}
	h = N
	d = O
j:
	cv = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[234])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[235])))
	eR = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, a5, eR)
	a = m.M
	if Q == 0 {
		goto aS
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		q = Q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw + 1
	q = Q
O:
	eV = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[240])))
	eW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cA == 0 {
		goto aT
	}
	eX = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, q, cz)
	a = m.M
	u = eX
aU:
	if u == 0 {
		dj = q
		goto P
	}
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	E = m.Env.PyNumber_Invert(m, u)
	a = m.M
	if E != 0 {
		goto aV
	}
	cD = 0
	dv = d
	dw = c
	dx = h
	dy = g
	dz = cD
	dA = 339
	ax = u
	dB = cD
	goto E
x:
	dp = 0
	aa = dp
	ab = c
	ac = a7
	ad = g
	ae = e
	af = a8
	ag = dp
	goto u
R:
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		goto S
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	if dm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	fl = Fn3973(m)
	a = m.M
	if fl != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dk
	dn = m.G1
	if t != 0 {
		goto aX
	}
	do = 24710
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn + do
	fm = m.G25
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, dn+49421, b+32)
	a = m.M
aW:
	ba = c
	bb = t
	bc = g
	bd = 337
	goto H
N:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	h = cs
	d = cu
	goto j
aZ:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	eN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	t = m.T0[a4].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if t != 0 {
		goto a0
	}
	dk = 0
	goto R
U:
	a7 = 0
	a8 = 337
	goto x
aQ:
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j != 0 {
		goto aZ
	}
	goto U
L:
	*(*int32)(unsafe.Add(a, uint32(a3))) = cj + 1
	N = ci
	O = a3
	goto M
a1:
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cg {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cg + 1
a2:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741824 <= ch {
		N = an
		O = a2
		goto M
	}
	ci = an
	cj = ch
	a3 = a2
	goto L
K:
	if L < 3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eG = m.G1
	eH = m.G25
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, eG+98363, b)
	a = m.M
	goto U
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cc == 2 {
		goto a1
	}
	L = cc
	goto K
a3:
	a1 = 0
	cd = 337
	if L < a1 {
		a7 = a1
		a8 = cd
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	ce = m.G1
	if L == 1 {
		goto a4
	}
	cf = 24710
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce + cf
	eK = m.G25
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, ce+49421, b+16)
	a = m.M
	a7 = a1
	a8 = cd
	goto x
a4:
	cf = 98896
	goto a5
a0:
	P = m.T0[a4].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if P == 0 {
		dk = 1
		goto R
	}
	co = 0
	eO = m.T0[a4].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eP = Fn3972(m, eO, 2)
	a = m.M
	if !(co <= eP) {
		cp = 0
		S = cp
		T = c
		F = t
		U = co
		V = g
		W = cp
		X = 337
		Y = P
		Z = j
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		h = t
		d = P
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		h = t
		d = P
		goto j
	}
	cs = t
	ct = j
	cu = P
	goto N
V:
	G = c
	H = d
	I = g
	J = h
	K = 339
	goto b
aS:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto a6
	}
	eS = m.G11
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, cx, eT)
	a = m.M
	if eU == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cy = Fn3813(m, a5)
	a = m.M
	if cy == 0 {
		goto V
	}
	q = cy
	goto O
aT:
	eY = m.Env.PyObject_GetAttr(m, q, cz)
	a = m.M
	u = eY
	goto aU
P:
	aa = d
	ab = c
	ac = h
	ad = g
	ae = dj
	af = 339
	ag = 0
	goto u
aV:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	p = Fn3959(m, g, E, 1)
	a = m.M
	if p == 0 {
		dj = E
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto Y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	eZ = m.G31
	if p == eZ {
		goto Z
	}
	e0 = m.G30
	if p == e0 {
		goto Z
	}
	e1 = m.G5
	if p != e1 {
		goto a7
	}
Z:
	e2 = m.G31
	cL = base.B2i32(p == e2)
a8:
	e3 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[229])))
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cL != 0 {
		goto a9
	}
	if ap == 0 {
		goto ba
	}
	e5 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	l = e5
bb:
	cM = 341
	if l == 0 {
		R = cM
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cN + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	aq = m.Env.PyObject_VectorcallMethod(m, e8, b+112, int32(-2147483646), int32(0))
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cO {
		goto y
	}
	a6 = cO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		cQ = a6
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto y
	}
	cQ = cP
bd:
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cR
	if cR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if aq == 0 {
		R = cM
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cS {
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cT
	if cT == 0 {
		c6 = aq
		goto aa
	}
l:
	fg = m.G5
	if d == fg {
		goto be
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c7 + 1
bf:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c8
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	as = m.Env.PyObject_VectorcallMethod(m, fi, b+112, int32(-2147483647), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	if as != 0 {
		goto bg
	}
	R = 346
k:
	G = c
	H = d
	I = p
	J = h
	K = R
	goto b
a7:
	cK = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cK {
		cL = cK
		goto a8
	}
	R = 340
	goto k
ac:
	R = 343
	goto k
aa:
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	goto l
a9:
	if ap == 0 {
		goto bh
	}
	e9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	i = e9
bi:
	if i == 0 {
		goto ac
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cU + 1
bj:
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v != 0 {
		goto bk
	}
	cV = 0
	S = d
	T = c
	F = i
	U = h
	V = p
	W = i
	X = 343
	Y = cV
	Z = cV
	goto i
ba:
	e6 = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	l = e6
	goto bb
bh:
	fa = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	i = fa
	goto bi
bk:
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cW + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = h
	fb = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < cX {
		goto bm
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = cX + 1
bm:
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ar = m.Env.PyObject_VectorcallMethod(m, ff, b+112, int32(-2147483644), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	if ar == 0 {
		goto ac
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c5
	if c5 != 0 {
		goto l
	}
	c6 = ar
	goto aa
m:
	bl = at
	bm = c
	bn = au
	bo = p
	bp = h
	goto ao
be:
	dg = m.G30
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	fj = m.G5
	if 1073741823 < dh {
		at = dg
		au = fj
		goto m
	}
	di = m.G30
	*(*int32)(unsafe.Add(a, uint32(di))) = dh + 1
	fk = m.G5
	at = di
	au = fk
	goto m
bg:
	db = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < db {
		goto ag
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	if dc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ag:
	dd = m.G31
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if !(de <= 1073741823) {
		at = dd
		au = d
		goto m
	}
	df = m.G31
	*(*int32)(unsafe.Add(a, uint32(df))) = de + 1
	at = df
	au = d
	goto m
aX:
	do = 98896
	goto aY
}
func Fn4269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, dT, b, dU, ax, ay, a7, dV, dW, u, U, dX, dY, dZ, V, a8 int32
	var c, y, h, d0, az, v, d1, a9, aA, W, d2, d3, d4, ba, bb, bc int32
	var aB, bd, d5, w, i, j, d6, be, d7, bf, d8, d9, l, bg, bh, ea int32
	var eb, X, bi, aC, bj, bk, bl, bm, bn, bo, ec, ed, ee, bp, H, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, s, aD, bA, z, bB, A, bC int32
	var o, d, bD, ef, aE, eg, I, bE, bF, eh, ei, ej, bG, f, ek, el int32
	var em, en, bH, eo, bI, aF, bJ, aG, aH, bK, bL, aI, bM, ep, J, bN int32
	var aJ, aK, bO, eq, bP, aL, B, er, es, et, Y, aM, bQ, aN, bR, eu int32
	var bS, aO, bT, ev, bU, K, aP, ew, Z, bV, bW, ex, ey, aa, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, aQ, ez, eA, ab, b6, b7, b8, b9, ac int32
	var ca, cb, ad, cc, cd, ae, ce, cf, t, cg, ch, C, ci, D, cj, p int32
	var e, ck, eB, aR, eC, L, cl, cm, eD, eE, eF, cn, q, eG, co, eH int32
	var cp, eI, eJ, g, cq, cr, eK, eL, eM, eN, cs, eO, ct, aS, cu, aT int32
	var aU, cv, cw, aV, cx, eP, N, cy, aW, aX, cz, eQ, cA, aY, E, eR int32
	var eS, eT, af, aZ, cB, a0, cC, eU, cD, a1, cE, eV, cF, O, a2, eW int32
	var ag, cG, cH, eX, eY, ah, cI, cJ, cK, cL, cM, cN, ai, cO, k, cP int32
	var cQ, eZ, e0, aj, cR, cS, cT, cU, cV, cW, ak, cX, cY, cZ, c0, al int32
	var c1, c2, P, c3, r, a3, e1, c4, c5, a4, c6, Q, c7, a5, c8, R int32
	var S, c9, da, db, dc, am, dd, de, df, dg, dh, di, F, an, ao, e2 int32
	var e3, ap, dj, dk, dl, dm, dn, do, aq, dp, dq, ar, dr, ds, dt, du int32
	var dv, dw, n, x, dx, as, dy, dz, dA, dB, dC, dD, at, dE, dF, au int32
	var dG, dH, av, dI, dJ, dK, dL, dM, dN, dO, dP, G, aw, dQ, dR, dS int32
	var T int32
	var e4 int64
	_, _, _, _, _ = dZ, d4, ey, eY, e3
	a6 = 0
	dT = m.G0
	b = dT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	dU = m.G1
	e4 = *(*int64)(unsafe.Add(a, uint32(dU)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e4
	if l3 == a6 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto c
	}
	if ax == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 67614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 98896
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, W+98279, b)
	a = m.M
c:
	dS = m.G1
	Fn4117(m, dS+67585, 561, dS+1880)
	a = m.M
	T = 0
k:
	m.G0 = b + 96
	return T
W:
	d6 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[242])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bf == 0 {
		goto aC
	}
	d8 = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	l = d8
aD:
	if l == 0 {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bg + 1
aE:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	X = m.Env.PyObject_VectorcallMethod(m, eb, b+64, int32(-2147483647), bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if bi < 1073741824 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
l:
	if X == 0 {
		goto X
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto Y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	if bn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
aG:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ec
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = 0
	H = m.Env.PyObject_VectorcallMethod(m, ee, b+64, int32(-2147483646), bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto Z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if H != 0 {
		goto aH
	}
	n = bp
	x = 569
d:
	dx = *(*int32)(unsafe.Add(a, uint32(h)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = w
	if as == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		goto m
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	if i == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == 0 {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto r
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dK {
		goto s
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dL
	if dL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	dM = m.G1
	Fn4117(m, dM+67585, x, dM+1880)
	a = m.M
	G = 0
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		T = G
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dQ {
		T = G
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dR
	if dR != 0 {
		T = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	T = G
	goto k
aI:
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bc + 1
aJ:
	aB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bd + 1
aK:
	d5 = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	i = aB
	j = d5
	goto W
aL:
	if u == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
t:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	az = d0
aM:
	v = *(*int32)(unsafe.Add(a, uint32(az)))
	if v == 0 {
		goto aN
	}
	d1 = m.G5
	if v != d1 {
		goto aI
	}
aN:
	a9 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if a9 != 0 {
		az = a9
		goto aM
	}
	aA = 0
	w = aA
	i = aA
	j = aA
	goto W
U:
	if l2 != 1 {
		goto aB
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	c = V
	goto t
V:
	dV = m.G1
	dW = Fn4188(m, l3, l1+l2<<2, b+64, b+60, l2, ax, dV+67614)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dW < 0 {
		goto aL
	}
	if l2 != 0 {
		c = u
		goto t
	}
	if u != 0 {
		c = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 67614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 98896
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, U+98279, b+32)
	a = m.M
	goto c
aA:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	goto V
aC:
	d9 = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	l = d9
	goto aD
a:
	dN = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < dO {
		G = dN
		goto aa
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = dO + 1
	G = dP
	goto aa
ab:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
X:
	s = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	if s != 0 {
		goto aQ
	}
	bA = 0
	o = bA
	d = bA
u:
	bD = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[245])))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[246])))
	eg = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aE, eg)
	a = m.M
	if I == 0 {
		goto aR
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		f = I
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bE + 1
	f = I
ac:
	if d == f {
		Z = 1
		goto v
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+84))
	if -1 < el {
		goto w
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if em&64 == 0 {
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < bH {
		goto ad
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eo&64 == 0 {
		goto ad
	}
	bI = 1
	if d == f {
		J = bI
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aF == 0 {
		goto aS
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if 1 <= bJ {
		goto aT
	}
	bN = 0
aU:
	Z = bN
v:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto ae
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	if s == 0 {
		goto af
	}
	ex = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ex == o {
		goto af
	}
	ey = m.Env.PyException_SetTraceback(m, s, o)
	a = m.M
af:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = s
	if aa == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	if d == 0 {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if o == 0 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3
	if Z == b3 {
		goto aV
	}
	b4 = m.G1
	Fn4117(m, b4+67585, 563, b4+1880)
	a = m.M
	Fn4118(m, h, b+88, b+84, b+92)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
aW:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, eA, b+64, int32(-2147483647), aQ)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto ag
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if ab != 0 {
		goto aX
	}
	n = aQ
	x = 565
	goto d
aF:
	aC = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bk = aC
aZ:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto l
aY:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj
	goto aZ
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto ah
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	if i == 0 {
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto A
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if w == 0 {
		goto B
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	if j == 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto a
	}
	goto ab
aQ:
	z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bB + 1
a0:
	A = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	if A == 0 {
		o = 0
		d = z
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		o = A
		d = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bC + 1
	o = A
	d = z
	goto u
ai:
	n = 0
	x = 564
	goto d
aR:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto a1
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bF, ei)
	a = m.M
	if ej == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bG = Fn4133(m, aE)
	a = m.M
	if bG == 0 {
		goto ai
	}
	f = bG
	goto ac
w:
	ew = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	Z = ew
	goto v
ad:
	if bH&67108864 == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= aJ {
		goto a2
	}
	aP = 0
aj:
	Z = aP
	goto v
e:
	bN = J
	goto aU
aS:
	aI = d
a3:
	if aI == 0 {
		goto a4
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	if bM != f {
		aI = bM
		goto a3
	}
	J = bI
	goto e
aT:
	aG = aF + 16
	aH = bJ + -1
a5:
	bK = *(*int32)(unsafe.Add(a, uint32(aG)))
	bL = base.B2i32(bK == f)
	if bK == f {
		J = bL
		goto e
	}
	if aH != 0 {
		aG = aG + 4
		aH = aH + -1
		goto a5
	}
	J = bL
	goto e
a4:
	ep = m.G14
	J = base.B2i32(f == ep)
	goto e
a2:
	aK = f + 16
	bO = aJ
a6:
	eq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if d == eq {
		goto a7
	}
	bP = bO + -1
	if bP != 0 {
		aK = aK + 4
		bO = bP
		goto a6
	}
	aL = 0
a8:
	B = *(*int32)(unsafe.Add(a, uint32(f+16+aL<<2)))
	er = *(*int32)(unsafe.Add(a, uint32(B)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto f
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if et&64 == 0 {
		goto f
	}
	Y = 1
	if d == B {
		K = Y
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aM == 0 {
		goto a9
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if bQ < 1 {
		goto f
	}
	aN = aM + 16
	bR = bQ
ba:
	eu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eu == B {
		K = Y
		goto g
	}
	bS = bR + -1
	if bS == 0 {
		goto f
	}
	aN = aN + 4
	bR = bS
	goto ba
a7:
	aP = 1
	goto aj
g:
	aP = K
	goto aj
bb:
	K = 0
	goto g
f:
	bU = aL + 1
	if bU != aJ {
		aL = bU
		goto a8
	}
	goto bb
a9:
	aO = d
bc:
	if aO == 0 {
		goto bd
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if bT != B {
		aO = bT
		goto bc
	}
	K = Y
	goto g
bd:
	ev = m.G14
	if B == ev {
		K = Y
		goto g
	}
	goto f
b:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = w
	if ar == 0 {
		goto C
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		goto C
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ds
	if ds != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		goto D
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = du
	if du != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if j == 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dv {
		goto a
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dw
	if dw == 0 {
		goto ab
	}
	goto a
ak:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto b
aV:
	t = *(*int32)(unsafe.Add(a, uint32(h)+88))
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	if t != 0 {
		goto be
	}
	ch = 0
	p = ch
	e = ch
E:
	ck = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[245])))
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[248])))
	eC = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aR, eC)
	a = m.M
	if L == 0 {
		goto bf
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		q = L
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cl + 1
	q = L
al:
	eG = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[249])))
	eH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cp == 0 {
		goto bg
	}
	eI = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, q, co)
	a = m.M
	g = eI
bh:
	if g != 0 {
		goto bi
	}
	n = q
	x = 566
	goto d
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto am
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		goto F
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ca {
		goto F
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cb
	if cb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto G
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		goto G
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto b
	}
	dp = ae
	goto ak
be:
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ci + 1
bj:
	D = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	if D == 0 {
		p = 0
		e = C
		goto E
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		p = D
		e = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cj + 1
	p = D
	e = C
	goto E
an:
	n = 0
	x = 566
	goto d
bf:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bk
	}
	eD = m.G11
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cm, eE)
	a = m.M
	if eF == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cn = Fn4133(m, aR)
	a = m.M
	if cn == 0 {
		goto an
	}
	q = cn
	goto al
bg:
	eJ = m.Env.PyObject_GetAttr(m, q, co)
	a = m.M
	g = eJ
	goto bh
bi:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto ao
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cr
	if cr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	if e == g {
		ag = 1
		goto H
	}
	eK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+84))
	if -1 < eL {
		goto I
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if eM&64 == 0 {
		goto I
	}
	eN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eN)+84))
	if -1 < cs {
		goto ap
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if eO&64 == 0 {
		goto ap
	}
	ct = 1
	if e == g {
		N = ct
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aS == 0 {
		goto bl
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if 1 <= cu {
		goto bm
	}
	cy = 0
bn:
	ag = cy
H:
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto aq
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	if t == 0 {
		goto ar
	}
	eX = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if eX == p {
		goto ar
	}
	eY = m.Env.PyException_SetTraceback(m, t, p)
	a = m.M
ar:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = t
	if ah == 0 {
		goto J
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cI {
		goto J
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cJ
	if cJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
J:
	if e == 0 {
		goto K
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto K
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if p == 0 {
		goto L
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto L
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	if ag != 0 {
		goto bo
	}
	n = ai
	x = 563
	goto d
I:
	eW = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	ag = eW
	goto H
ap:
	if cs&67108864 == 0 {
		goto I
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aW {
		goto bp
	}
	a2 = 0
as:
	ag = a2
	goto H
h:
	cy = N
	goto bn
bl:
	aV = e
bq:
	if aV == 0 {
		goto br
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aV)+128))
	if cx != g {
		aV = cx
		goto bq
	}
	N = ct
	goto h
bm:
	aT = aS + 16
	aU = cu + -1
bs:
	cv = *(*int32)(unsafe.Add(a, uint32(aT)))
	cw = base.B2i32(cv == g)
	if cv == g {
		N = cw
		goto h
	}
	if aU != 0 {
		aT = aT + 4
		aU = aU + -1
		goto bs
	}
	N = cw
	goto h
br:
	eP = m.G14
	N = base.B2i32(g == eP)
	goto h
bp:
	aX = g + 16
	cz = aW
bt:
	eQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if e == eQ {
		goto bu
	}
	cA = cz + -1
	if cA != 0 {
		aX = aX + 4
		cz = cA
		goto bt
	}
	aY = 0
bv:
	E = *(*int32)(unsafe.Add(a, uint32(g+16+aY<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+84))
	if -1 < eS {
		goto i
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if eT&64 == 0 {
		goto i
	}
	af = 1
	if e == E {
		O = af
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aZ == 0 {
		goto bw
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if cB < 1 {
		goto i
	}
	a0 = aZ + 16
	cC = cB
bx:
	eU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eU == E {
		O = af
		goto j
	}
	cD = cC + -1
	if cD == 0 {
		goto i
	}
	a0 = a0 + 4
	cC = cD
	goto bx
bu:
	a2 = 1
	goto as
j:
	a2 = O
	goto as
by:
	O = 0
	goto j
i:
	cF = aY + 1
	if cF != aW {
		aY = cF
		goto bv
	}
	goto by
bw:
	a1 = e
bz:
	if a1 == 0 {
		goto bA
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cE != E {
		a1 = cE
		goto bz
	}
	O = af
	goto j
bA:
	eV = m.G14
	if E == eV {
		O = af
		goto j
	}
	goto i
bo:
	cO = m.G1
	Fn4117(m, cO+67585, 563, cO+1880)
	a = m.M
	Fn4118(m, h, b+88, b+84, b+92)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cP {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cP + 1
bB:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, e0, b+64, int32(-2147483646), int32(0))
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto at
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	if aj == 0 {
		goto bD
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cT {
		goto au
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cU
	if cU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
au:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto av
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto M
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto M
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cZ {
		goto aw
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c0
	if c0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c1 {
		goto b
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c2
	if c2 == 0 {
		dp = al
		goto ak
	}
	goto b
bD:
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	r = *(*int32)(unsafe.Add(a, uint32(c3)))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c3))) = a3
	if r == a3 {
		goto bE
	}
	e1 = m.G5
	if r != e1 {
		goto bF
	}
bE:
	if r == 0 {
		goto N
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c4 {
		goto N
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	if c5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	c8 = 0
	R = c8
	S = c8
	c9 = a3
bG:
	Fn4118(m, P, b+80, b+76, b+72)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		goto ax
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	if db != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	dc = *(*int32)(unsafe.Add(a, uint32(P)+92))
	am = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = c9
	if am == 0 {
		goto O
	}
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dd {
		goto O
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	if de != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	if S == 0 {
		goto P
	}
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if R == 0 {
		goto Q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dh {
		goto Q
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = di
	if di != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao == 0 {
		goto ay
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if e2 == F {
		goto ay
	}
	e3 = m.Env.PyException_SetTraceback(m, ao, F)
	a = m.M
ay:
	ap = *(*int32)(unsafe.Add(a, uint32(P)+88))
	*(*int32)(unsafe.Add(a, uint32(P)+88)) = ao
	if ap == 0 {
		goto R
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dj {
		goto R
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dk
	if dk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
R:
	if an == 0 {
		goto S
	}
	dl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dl {
		goto S
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dm
	if dm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	if F == 0 {
		goto T
	}
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dn {
		goto T
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = do
	if do != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	n = aq
	x = 567
	goto d
bF:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c6 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = c6 + 1
bH:
	Q = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if Q != 0 {
		goto bI
	}
	a5 = 0
az:
	R = a5
	S = a4
	c9 = r
	goto bG
bI:
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c7 {
		a5 = Q
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7 + 1
	a5 = Q
	goto az
}
func Fn8273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, dX, b, dY, aF, aG, a9, aH, dZ, d0, v, aj, d1, d2, d3, ak int32
	var ba, J, bb, bc, d4, aI, d5, R, bd, al, d6, d7, d8, be, bf, bg int32
	var d9, ea, eb, bh, r, ec, ed, aJ, aK, bi, bj, bk, bl, K, S, bm int32
	var bn, bo, j, bp, bq, br, bs, bt, c, d, ee, ef, eg, eh, bu, bv int32
	var bw, w, bx, ei, aL, ej, T, by, bz, ek, el, em, bA, x, bB, bC int32
	var bD, bE, bF, bG, y, bH, en, aM, eo, U, bI, bJ, ep, eq, er, bK int32
	var z, bL, bM, bN, bO, bP, es, bQ, et, aN, eu, V, bR, bS, ev, ew int32
	var ex, bT, ey, aO, ez, W, bU, bV, eA, eB, eC, bW, am, bX, bY, s int32
	var eD, eE, aP, aQ, bZ, b0, b1, b2, X, b3, L, b4, e, b5, b6, b7 int32
	var b8, b9, eF, eG, ca, cb, an, cc, eH, cd, aR, ce, cf, Y, eI, eJ int32
	var eK, eL, aS, cg, ch, ci, eM, eN, eO, ao, cj, aT, ck, aU, cl, cm int32
	var Z, aa, cn, co, l, cp, cq, eP, aV, A, ab, eQ, eR, cr, cs, ct int32
	var cu, cv, B, C, cw, cx, cy, cz, cA, cB, cC, cD, eS, t, eT, eU int32
	var aW, aX, cE, cF, cG, cH, ac, cI, N, cJ, f, cK, cL, cM, cN, cO int32
	var eV, eW, cP, cQ, ap, cR, eX, cS, aY, cT, cU, ad, eY, eZ, e0, e1 int32
	var aZ, cV, cW, cX, e2, e3, e4, aq, cY, a0, cZ, a1, c0, c1, ae, af int32
	var c2, c3, n, c4, c5, e5, a2, D, ag, e6, e7, c6, c7, c8, c9, da int32
	var db, dc, dd, de, E, F, df, dg, dh, di, dj, dk, a3, a4, u, k int32
	var e8, e9, dl, ar, dm, fa, fb, fc, fd, dn, as, do, dp, dq, dr, ds int32
	var dt, du, fe, dv, a5, dw, dx, dy, ff, fg, fh, at, au, dz, av, aw int32
	var ax, ay, dA, dB, o, p, q, dC, dD, dE, dF, dG, dH, dI, O, P int32
	var Q, az, aA, aB, dJ, dK, G, H, dL, dM, g, h, i, dN, a6, a7 int32
	var ah, dO, dP, dQ, dR, aC, aD, dS, dT, I, aE, dU, dV, dW, ai int32
	var fi int64
	_, _, _, _, _, _, _ = d3, d8, eL, eO, e1, e4, fh
	a8 = 0
	dX = m.G0
	b = dX - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	dY = m.G1
	fi = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fi
	if l3 == a8 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto c
	}
	if aF == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al + 16079
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al + 98896
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, al+98279, b+80)
	a = m.M
c:
	dW = m.G1
	Fn7966(m, dW+16052, 1311, dW+1698)
	a = m.M
	ai = 0
g:
	m.G0 = b + 144
	return ai
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aE == 0 {
		ai = I
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dU {
		ai = I
		goto g
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV
	if dV != 0 {
		ai = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ai = I
	goto g
A:
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		I = aD
		goto h
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT != 0 {
		I = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	I = aD
	goto h
B:
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dO {
		goto C
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dP
	if dP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if ah == 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	if a6 == 0 {
		I = a7
		goto h
	}
	aC = a6
	aD = a7
	goto A
a:
	dN = m.G1
	Fn7966(m, dN+16052, i, dN+1698)
	a = m.M
	a6 = g
	a7 = 0
	ah = h
	goto B
i:
	if H == 0 {
		g = c
		h = d
		i = G
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dL {
		g = c
		h = d
		i = G
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dM
	if dM != 0 {
		g = c
		h = d
		i = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	g = c
	h = d
	i = G
	goto a
D:
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		G = aA
		H = aB
		goto i
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dK
	if dK != 0 {
		G = aA
		H = aB
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	G = aA
	H = aB
	goto i
d:
	if O == 0 {
		G = P
		H = Q
		goto i
	}
	az = O
	aA = P
	aB = Q
	goto D
E:
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	O = dF
	P = dH
	Q = dI
	goto d
b:
	dC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dC {
		O = o
		P = q
		Q = 0
		goto d
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dD
	dE = 0
	if dD != 0 {
		O = o
		P = q
		Q = dE
		goto d
	}
	dF = o
	dG = p
	dH = q
	dI = dE
	goto E
F:
	o = 0
	p = w
	q = 1316
	goto b
G:
	az = y
	aA = 1317
	aB = 0
	goto D
H:
	dA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dA {
		O = av
		P = ax
		Q = ay
		goto d
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	if dB != 0 {
		O = av
		P = ax
		Q = ay
		goto d
	}
	dF = av
	dG = aw
	dH = ax
	dI = ay
	goto E
l:
	if at == 0 {
		g = c
		h = d
		i = au
		goto a
	}
	dz = 0
	av = dz
	aw = at
	ax = au
	ay = dz
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dv
	dx = m.G1
	if a5 == 0 {
		goto av
	}
	dy = 98896
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dx + dy
	ff = m.G25
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, dx+49421, b+32)
	a = m.M
	at = a5
	au = dw
	goto l
J:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto K
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	du = 1318
	fe = Fn8220(m)
	a = m.M
	if fe != 0 {
		at = D
		au = du
		goto l
	}
	dv = dr
	a5 = D
	dw = du
	goto I
L:
	g = u
	h = k
	i = 1321
	goto a
m:
	dq = m.G1
	Fn7966(m, dq+16052, 1315, dq+1698)
	a = m.M
	aC = J
	aD = 0
	goto A
n:
	ec = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ed = m.G43
	if ec == ed {
		goto ax
	}
	K = 0
	S = r
	bm = b + 140
	bn = -2147483648
ay:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	j = Fn7958(m, S, bm, bn)
	a = m.M
	if K == bo {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	if j == 0 {
		goto m
	}
	bt = b + 140
	c = J
	d = 0
e:
	ee = m.G31
	if c == ee {
		goto N
	}
	ef = m.G30
	if c == ef {
		goto N
	}
	eg = m.G5
	if c != eg {
		goto az
	}
N:
	eh = m.G31
	bv = base.B2i32(c == eh)
aA:
	if bv == 0 {
		goto O
	}
	bw = 0
	w = Fn8133(m, c, bw, bw)
	a = m.M
	if w != 0 {
		goto aB
	}
	g = c
	h = d
	i = 1316
	goto a
aC:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aD
	}
	d9 = m.G11
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bg, ea)
	a = m.M
	if eb == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bh = Fn7969(m, aI)
	a = m.M
	if bh == 0 {
		goto m
	}
	r = bh
	goto n
aE:
	if v == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
p:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
aF:
	bc = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[251])))
	aI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[252])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aI, d5)
	a = m.M
	if R == 0 {
		goto aC
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bd {
		r = R
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bd + 1
	r = R
	goto n
y:
	if l2 != 1 {
		goto au
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ba {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	J = ak
	goto p
z:
	aH = 0
	dZ = m.G1
	d0 = Fn8112(m, l3, l1+l2<<2, b+136, aH, b+132, l2, aF, dZ+16079, aH)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d0 < aH {
		goto aE
	}
	if l2 != 0 {
		J = v
		goto p
	}
	if v != 0 {
		J = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj + 16079
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj + 98896
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, aj+98279, b+112)
	a = m.M
	goto c
at:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	goto z
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bi + 1
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bj + 1
aJ:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto P
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	K = aK
	S = aJ
	bm = b + 136
	bn = 1
	goto ay
az:
	bu = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto aA
	}
	g = c
	h = d
	i = 1316
	goto a
q:
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e9 = m.G20
	if e8 != e9 {
		goto aK
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dl <= ar {
		goto Q
	}
	if ar <= dl>>1 {
		goto Q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dm {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dm + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar + 1
	fa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(fa+ar<<2))) = k
	c = u
	d = k
	goto e
r:
	u = a3
	k = a4
	goto q
R:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a3 = dj
	a4 = dk
	goto r
f:
	if d == 0 {
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto s
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		a3 = E
		a4 = F
		goto r
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		u = E
		k = F
		goto q
	}
	dj = E
	dk = F
	goto R
S:
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	E = dc
	F = de
	goto f
aM:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		E = ag
		F = D
		goto f
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		E = ag
		F = D
		goto f
	}
	dc = ag
	dd = n
	de = D
	goto S
T:
	av = c6
	aw = c7
	ax = c8
	ay = c9
	goto H
t:
	eT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eU = m.G43
	if eT == eU {
		goto aN
	}
	ac = t
	cI = -2147483647
	N = 0
	cJ = bt
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	f = Fn7958(m, ac, cJ, cI)
	a = m.M
	if N == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	if f != 0 {
		goto aP
	}
	g = c
	h = d
	i = 1318
	goto a
v:
	eD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eE = m.G43
	if eD == eE {
		goto aQ
	}
	X = s
	b3 = -2147483647
	L = 0
	b4 = bt
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	e = Fn7958(m, X, b4, b3)
	a = m.M
	if L == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		goto V
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	if e != 0 {
		goto aS
	}
	g = c
	h = d
	i = 1320
	goto a
O:
	am = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if am != 0 {
		goto aT
	}
	g = c
	h = d
	i = 1322
	goto a
aB:
	bx = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[251])))
	aL = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[253])))
	ej = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aL, ej)
	a = m.M
	if T == 0 {
		goto aU
	}
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		x = T
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = by + 1
	x = T
W:
	bB = m.Env.PySequence_Contains(m, x, w)
	a = m.M
	if 0 <= bB {
		goto aV
	}
	o = x
	p = w
	q = 1316
	goto b
aU:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aW
	}
	ek = m.G11
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bz, el)
	a = m.M
	if em == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bA = Fn7969(m, aL)
	a = m.M
	if bA == 0 {
		goto F
	}
	x = bA
	goto W
aV:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto X
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto Y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	if bB != 1 {
		goto O
	}
	bG = 0
	y = Fn8133(m, c, bG, bG)
	a = m.M
	if y == 0 {
		g = c
		h = d
		i = 1317
		goto a
	}
	bH = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[251])))
	aM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[254])))
	eo = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, en, aM, eo)
	a = m.M
	if U == 0 {
		goto aX
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		z = U
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bI + 1
	z = U
Z:
	bL = m.Env.PySequence_Contains(m, z, y)
	a = m.M
	if 0 <= bL {
		goto aY
	}
	o = y
	p = z
	q = 1317
	goto b
aX:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aZ
	}
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bJ, eq)
	a = m.M
	if er == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bK = Fn7969(m, aM)
	a = m.M
	if bK == 0 {
		goto G
	}
	z = bK
	goto Z
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto aa
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		goto ab
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bP
	if bP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	es = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[251])))
	if bL != 1 {
		goto a0
	}
	et = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[255])))
	eu = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, aN, eu)
	a = m.M
	if V == 0 {
		goto a1
	}
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bR {
		t = V
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bR + 1
	t = V
	goto t
a0:
	ey = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[256])))
	ez = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, aO, ez)
	a = m.M
	if W == 0 {
		goto a2
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		s = W
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bU + 1
	s = W
	goto v
a1:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto ac
	}
	ev = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bS, ew)
	a = m.M
	if ex != 0 {
		goto a3
	}
	g = c
	h = d
	i = 1318
	goto a
ac:
	bT = Fn7969(m, aN)
	a = m.M
	if bT != 0 {
		t = bT
		goto t
	}
	g = c
	h = d
	i = 1318
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
a2:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto ad
	}
	eA = m.G11
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bV, eB)
	a = m.M
	if eC != 0 {
		goto a4
	}
	g = c
	h = d
	i = 1320
	goto a
ad:
	bW = Fn7969(m, aO)
	a = m.M
	if bW != 0 {
		s = bW
		goto v
	}
	g = c
	h = d
	i = 1320
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aT:
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bX + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = j
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = c
	a6 = c
	a7 = am
	ah = d
	goto B
aQ:
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bZ + 1
a7:
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b0 + 1
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto ae
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	X = aP
	b3 = 2
	L = aQ
	b4 = b + 136
	goto aR
aS:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eF = m.G21
	if b9 == eF {
		goto a9
	}
	eG = m.G20
	if b9 != eG {
		goto ba
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ca != 2 {
		Y = ca
		goto af
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cc {
		cd = cb
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cc + 1
	eH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cd = eH
bb:
	aR = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ce <= 1073741823 {
		aU = aR
		cl = an
		cm = ce
		goto ag
	}
	Z = aR
	aa = an
ah:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		B = Z
		C = aa
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co == 0 {
		ct = Z
		cu = e
		cv = aa
		goto ai
	}
	B = Z
	C = aa
j:
	if d == 0 {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cw {
		goto x
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		a3 = B
		a4 = C
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		u = B
		k = C
		goto q
	}
	dj = B
	dk = C
	goto R
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto ak
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	cD = 1320
	eS = Fn8220(m)
	a = m.M
	if eS == 0 {
		dv = cA
		a5 = A
		dw = cD
		goto I
	}
	at = A
	au = cD
	goto l
ai:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	B = ct
	C = cv
	goto j
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto al
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	eP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	A = m.T0[aV].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if A != 0 {
		goto bd
	}
	cA = 0
	goto aj
am:
	o = 0
	p = e
	q = 1320
	goto b
ba:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto bc
	}
	goto am
ag:
	*(*int32)(unsafe.Add(a, uint32(aU))) = cm + 1
	Z = aU
	aa = cl
	goto ah
be:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cj + 1
bf:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= ck {
		Z = aT
		aa = ao
		goto ah
	}
	aU = aT
	cl = ao
	cm = ck
	goto ag
af:
	if Y < 3 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	eI = m.G1
	eJ = m.G25
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, eI+98363, b+48)
	a = m.M
	goto am
a9:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cf == 2 {
		goto be
	}
	Y = cf
	goto af
bg:
	aS = 0
	cg = 1320
	if Y < aS {
		o = aS
		p = e
		q = cg
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	ch = m.G1
	if Y == 1 {
		goto bh
	}
	ci = 24710
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch + ci
	eM = m.G25
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, ch+49421, b+64)
	a = m.M
	o = aS
	p = e
	q = cg
	goto b
bh:
	ci = 98896
	goto bi
bd:
	ab = m.T0[aV].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ab == 0 {
		cA = 1
		goto aj
	}
	eQ = m.T0[aV].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	eR = Fn8223(m, eQ, 2)
	a = m.M
	if !(0 <= eR) {
		c6 = ab
		c7 = A
		c8 = 1320
		c9 = l
		goto T
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cr {
		B = ab
		C = A
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cs
	if cs != 0 {
		B = ab
		C = A
		goto j
	}
	ct = ab
	cu = l
	cv = A
	goto ai
aN:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cE {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cE + 1
bj:
	cF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cF {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cF + 1
bk:
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cG {
		goto an
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cH
	if cH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	ac = aW
	cI = 2
	N = aX
	cJ = b + 136
	goto aO
aP:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eV = m.G21
	if cO == eV {
		goto bl
	}
	eW = m.G20
	if cO != eW {
		goto bm
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cP != 2 {
		ad = cP
		goto ao
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cR {
		cS = cQ
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cR + 1
	eX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cS = eX
bn:
	aY = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cT <= 1073741823 {
		a1 = aY
		c0 = ap
		c1 = cT
		goto ap
	}
	ae = aY
	af = ap
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		E = ae
		F = af
		goto f
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 == 0 {
		dc = ae
		dd = f
		de = af
		goto S
	}
	E = ae
	F = af
	goto f
bo:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto ar
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(e5)+112))
	D = m.T0[a2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if D != 0 {
		goto bp
	}
	dr = 0
	goto J
as:
	o = 0
	p = f
	q = 1318
	goto b
bm:
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto bo
	}
	goto as
ap:
	*(*int32)(unsafe.Add(a, uint32(a1))) = c1 + 1
	ae = a1
	af = c0
	goto aq
bq:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY + 1
br:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741824 <= cZ {
		ae = a0
		af = aq
		goto aq
	}
	a1 = a0
	c0 = aq
	c1 = cZ
	goto ap
ao:
	if ad < 3 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eY = m.G1
	eZ = m.G25
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, eY+98363, b)
	a = m.M
	goto as
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cU == 2 {
		goto bq
	}
	ad = cU
	goto ao
bs:
	aZ = 0
	cV = 1318
	if ad < aZ {
		o = aZ
		p = f
		q = cV
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	cW = m.G1
	if ad == 1 {
		goto bt
	}
	cX = 24710
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW + cX
	e2 = m.G25
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, cW+49421, b+16)
	a = m.M
	o = aZ
	p = f
	q = cV
	goto b
bt:
	cX = 98896
	goto bu
bp:
	ag = m.T0[a2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ag == 0 {
		dr = 1
		goto J
	}
	e6 = m.T0[a2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	e7 = Fn8223(m, e6, 2)
	a = m.M
	if 0 <= e7 {
		goto aM
	}
	c6 = ag
	c7 = D
	c8 = 1318
	c9 = n
	goto T
aK:
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	dn = 0
	as = m.Env.PyObject_VectorcallMethod(m, fd, b+136, int32(-2147483646), dn)
	a = m.M
	if as == dn {
		goto L
	}
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < do {
		c = u
		d = k
		goto e
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dp
	if dp != 0 {
		c = u
		d = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	c = u
	d = k
	goto e
Q:
	fb = m.Env.PyList_Append(m, j, k)
	a = m.M
	if 0 <= fb {
		c = u
		d = k
		goto e
	}
	goto L
av:
	dy = 24710
	goto aw
}
func Fn9377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, aL, eb, aM, aN, bl, aO, bm, aP, bn, aQ, bo, ec, ed, bp int32
	var ee, bq, ef, br, aR, bs, eg, bt, eh, bu, aS, bv, ei, ak, bw, aT int32
	var ej, al, ek, el, em, am, bx, by, I, an, bz, bA, ao, bB, bC, bD int32
	var ap, bE, aU, aV, aW, aX, bF, en, bG, eo, bH, aY, ep, bI, eq, bJ int32
	var aZ, er, aq, bK, ar, as, at, bL, N, es, a0, et, O, bM, J, eu int32
	var bN, bO, bP, ev, ew, ex, au, bQ, bR, av, bS, bT, aw, bU, bV, bW int32
	var bX, ey, ez, eA, bY, l, eB, eC, a1, a2, bZ, b0, b1, b2, K, b3 int32
	var A, b4, eD, B, b5, e, b6, b7, b8, b9, ca, cb, cc, cd, ce, P int32
	var cf, eE, eF, cg, ch, ax, ci, cj, eG, ck, cl, cm, cn, c, a3, co int32
	var f, n, g, eH, eI, cp, eJ, a4, cq, a5, cr, a6, cs, a7, ct, cu int32
	var eK, eL, eM, cv, cw, cx, cy, d, ay, cz, eN, eO, cA, cB, az, cC int32
	var eP, cD, a8, cE, cF, Q, eQ, eR, eS, eT, a9, cG, cH, cI, eU, eV int32
	var eW, aA, cJ, ba, cK, cL, bb, cM, R, S, cN, cO, bc, i, cP, cQ int32
	var eX, bd, C, T, cR, eY, eZ, cS, cT, cU, cV, cW, k, h, cX, cY int32
	var cZ, c0, c1, c2, e0, be, e1, U, c3, c4, e2, e3, e4, c5, D, c6 int32
	var c7, c8, c9, e5, bf, e6, V, da, db, e7, e8, e9, dc, o, fa, fb int32
	var bg, bh, dd, de, df, dg, W, dh, L, di, aB, dj, dk, dl, dm, dn int32
	var do, p, dp, fc, fd, aC, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var fe, dA, dB, ff, fg, fh, dC, dD, dE, dF, dG, dH, q, r, s, t int32
	var u, v, dI, X, Y, Z, aa, ab, ac, ad, ae, dJ, dK, E, af, F int32
	var ag, G, ah, H, aD, dL, dM, dN, dO, dP, dQ, dR, dS, dT, bi, dU int32
	var dV, fi, aE, bj, bk, aF, aG, dW, w, x, y, dX, dY, dZ, d0, z int32
	var j, aH, d1, d2, aI, d3, d4, aJ, d5, d6, aK, d7, d8, ai, aj int32
	var d9, fj, fk int64
	_, _, _, _, _, _ = em, eu, ex, eT, eW, fh
	ea = m.G0
	b = ea - 160
	m.G0 = b
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d9
	aL = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eb
	fj = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fk
	if l3 == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto k
	}
	if aM == 0 {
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
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 35822
	eu = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ao
	}
	bN = J + 5792
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	if l2 < 1 {
		goto aq
	}
	bO = 4
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	if l2 < 1 {
		goto as
	}
	bP = J + 24710
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	ev = m.G10
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, J+98279, b)
	a = m.M
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if au == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if av == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aw == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	bW = m.G1
	Fn9254(m, bW+35809, 159, bW+1766)
	a = m.M
	ai = 0
	aj = b
f:
	m.G0 = aj + 160
	return ai
b:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+144))
	if aH == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if aI == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+152))
	if aJ == 0 {
		goto q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d5 {
		goto q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d6
	if d6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if aK == 0 {
		ai = z
		aj = j
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d7 {
		ai = z
		aj = j
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8
	if d8 != 0 {
		ai = z
		aj = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ai = z
	aj = j
	goto f
c:
	if y == 0 {
		goto r
	}
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dX {
		goto r
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dY
	if dY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if x == 0 {
		z = w
		j = b
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dZ {
		z = w
		j = b
		goto b
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d0
	if d0 != 0 {
		z = w
		j = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	z = w
	j = b
	goto b
J:
	if 1073741823 < bk {
		w = aE
		x = aF
		y = aG
		goto c
	}
	dW = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dW
	if dW != 0 {
		w = aE
		x = aF
		y = aG
		goto c
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	w = aE
	x = aF
	y = aG
	goto c
K:
	fi = *(*int32)(unsafe.Add(a, uint32(bi)))
	aE = 0
	bj = bi
	bk = fi
	aF = dU
	aG = dV
	goto J
g:
	if G == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto s
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if E == 0 {
		goto t
	}
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto t
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if F == 0 {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if H == 0 {
		goto v
	}
	dR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dR {
		goto v
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dS
	if dS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	dT = m.G1
	Fn9254(m, dT+35809, aD, dT+1766)
	a = m.M
	if af != 0 {
		bi = af
		dU = ag
		dV = ah
		goto K
	}
	w = 0
	x = ag
	y = ah
	goto c
w:
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dJ {
		E = X
		af = e
		F = Y
		ag = Z
		G = aa
		ah = ac
		H = ad
		aD = ae
		goto g
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dK
	if dK != 0 {
		E = X
		af = e
		F = Y
		ag = Z
		G = aa
		ah = ac
		H = ad
		aD = ae
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	E = X
	af = e
	F = Y
	ag = Z
	G = aa
	ah = ac
	H = ad
	aD = ae
	goto g
a:
	dI = 0
	X = q
	Y = dI
	Z = r
	aa = s
	ab = t
	ac = u
	ad = dI
	ae = v
	goto w
L:
	dH = 0
	q = dH
	r = dD
	s = dH
	t = dE
	u = dF
	v = dG
	goto a
M:
	co = 0
	f = co
	n = cn
	g = co
x:
	if a3 != 0 {
		goto au
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = m.G20
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eH != eI {
		goto av
	}
	if cp <= n {
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(eJ+n<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cq < 1073741824 {
		a6 = a4
		cs = cq
		goto N
	}
	a7 = a4
O:
	d = a7
	ay = n + 1
aw:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = m.G21
	if cz == eN {
		goto ax
	}
	eO = m.G20
	if cz != eO {
		goto ay
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cA != 2 {
		Q = cA
		goto P
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cC {
		cD = cB
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cC + 1
	eP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cD = eP
az:
	a8 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cE <= 1073741823 {
		cL = az
		bb = a8
		cM = cE
		goto Q
	}
	R = az
	S = a8
R:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		k = R
		h = S
		goto i
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO == 0 {
		cU = d
		cV = R
		cW = S
		goto S
	}
	k = R
	h = S
i:
	if g == 0 {
		goto y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	if cY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	c1 = m.G5
	if h == c1 {
		p = c1
		goto d
	}
	c2 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[261])))
	be = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[262])))
	e1 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, e0, be, e1)
	a = m.M
	if U == 0 {
		goto aA
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		D = U
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c3 + 1
	D = U
T:
	c6 = m.Env.PyObject_IsInstance(m, h, D)
	a = m.M
	if c6 != -1 {
		goto aB
	}
	q = D
	r = h
	s = 0
	t = c
	u = k
	v = 178
	goto a
U:
	cm = m.G1
	Fn9254(m, cm+35809, 174, cm+1766)
	a = m.M
	z = 0
	j = b
	goto b
A:
	eB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eC = m.G43
	if eB == eC {
		goto aC
	}
	K = l
	b3 = b + 112 | 4
	A = 0
	b4 = -2147483648
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	eD = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[263])))
	if B == 0 {
		cd = K
		ce = A
		goto aE
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b5 + 1
aF:
	e = m.Env.PyObject_Vectorcall(m, K, b3, b4, B)
	a = m.M
	if A == 0 {
		goto B
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	if e != 0 {
		goto aG
	}
	cc = 0
	cd = cc
	ce = cc
aE:
	P = 0
	E = cd
	af = P
	F = P
	ag = P
	G = ce
	ah = P
	H = P
	aD = 174
	goto g
aH:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aI
	}
	ey = m.G11
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bX, ez)
	a = m.M
	if eA == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bY = Fn9257(m, a0)
	a = m.M
	if bY == 0 {
		goto U
	}
	l = bY
	goto A
j:
	bL = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+144))
	es = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[261])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[264])))
	et = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, es, a0, et)
	a = m.M
	if O == 0 {
		goto aH
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		l = O
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bM + 1
	l = O
	goto A
E:
	I = 0
	switch l2 + -1 {
	case 0:
		aU = I
		aV = I
		aW = I
		goto X
	case 1:
		bC = I
		bD = I
		goto Y
	case 2:
		bA = I
		goto Z
	case 3:
		goto aJ
	default:
		goto an
	}
k:
	am = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if am == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto e
F:
	ec = m.G1
	ed = Fn9343(m, l3, l1+l2<<2, b+112, b+144, l2, aM, ec+35822)
	a = m.M
	if ed < 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bp != 0 {
		aR = bp
		goto aK
	}
	ee = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bq {
		goto aL
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = bq + 1
aL:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	aR = br
aK:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bs != 0 {
		aS = bs
		goto aM
	}
	eg = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bt {
		goto aN
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bt + 1
aN:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	aS = bu
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bv != 0 {
		aT = bv
		goto aO
	}
	ei = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[265])))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	aT = ak
aO:
	if l2 != 0 {
		ar = aT
		as = aR
		at = aS
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ej != 0 {
		ar = aT
		as = aR
		at = aS
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al + 35822
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al + 98896
	ek = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, al+98279, b+80)
	a = m.M
	goto k
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bo {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bo + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	goto F
H:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bn + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aP
	goto G
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bm {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bm + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	goto H
am:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bl {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bl + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	goto I
X:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bF + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aX
	if aV != 0 {
		aY = aV
		goto aV
	}
	en = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < bG {
		goto aW
	}
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(eo))) = bG + 1
aW:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bH
	aY = bH
aV:
	if aW != 0 {
		aZ = aW
		goto aX
	}
	ep = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bI {
		goto aY
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = bI + 1
aY:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bJ
	aZ = bJ
aX:
	if aU != 0 {
		ar = aU
		as = aY
		at = aZ
		goto j
	}
	er = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[265])))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	ar = aq
	as = aY
	at = aZ
	goto j
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bE {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bE + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	aU = bC
	aV = ap
	aW = bD
	goto X
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	bC = bA
	bD = ao
	goto Y
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bz + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = an
	bA = an
	goto Z
ao:
	bN = J + 6863
	goto ap
aq:
	bO = 1
	goto ar
as:
	bP = J + 98896
	goto at
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bZ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bZ + 1
a3:
	b0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b0 + 1
a4:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto aa
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	K = a1
	b3 = b + 112
	A = a2
	b4 = 1
	goto aD
aG:
	cf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eE = m.G20
	if cf == eE {
		goto a5
	}
	eF = m.G21
	if cf != eF {
		goto a6
	}
a5:
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		ch = 0
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cg + 1
	ch = 0
a7:
	cn = 0
	c = N
	a3 = ch
	goto M
a6:
	ax = m.Env.PyObject_GetIter(m, N)
	a = m.M
	if ax == 0 {
		ci = m.G1
		Fn9254(m, ci+35809, 176, ci+1766)
		a = m.M
		cj = 0
		bi = e
		dU = cj
		dV = cj
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	if ck != 0 {
		cn = -1
		c = ax
		a3 = ck
		goto M
	}
	cl = 0
	dD = cl
	dE = ax
	dF = cl
	dG = 176
	goto L
ab:
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto ac
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dz
	if dz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	fe = Fn9347(m)
	a = m.M
	if fe != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dx
	dA = m.G1
	if C != 0 {
		goto a9
	}
	dB = 24710
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA + dB
	ff = m.G25
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, dA+49421, b+64)
	a = m.M
a8:
	dC = 0
	X = dC
	Y = C
	Z = f
	aa = 0
	ab = c
	ac = g
	ad = dC
	ae = bc
	goto w
ad:
	dw = 0
	q = dw
	r = h
	s = dw
	t = c
	u = k
	v = dv
	goto a
ae:
	dv = 178
	goto ad
bb:
	dv = 179
	goto ad
h:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto af
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if cx <= 1073741823 {
		goto bc
	}
	w = e
	x = f
	y = g
	goto c
au:
	ct = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ct != 0 {
		d = ct
		ay = n
		goto aw
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto h
	}
	eK = m.G22
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = Fn9276(m, cu, eL)
	a = m.M
	if eM != 0 {
		goto bd
	}
	dD = f
	dE = c
	dF = g
	dG = 176
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(a6))) = cs + 1
	a7 = a6
	goto O
av:
	if cp <= n {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cr {
		a7 = a5
		goto O
	}
	a6 = a5
	cs = cr
	goto N
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bc:
	cy = cx + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	aE = e
	bj = e
	bk = cy
	aF = f
	aG = g
	goto J
S:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	k = cV
	h = cW
	goto i
ay:
	bc = 176
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto be
	}
	q = d
	r = f
	s = 0
	t = c
	u = g
	v = bc
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(bb))) = cM + 1
	R = cL
	S = bb
	goto R
bf:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cJ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cJ + 1
bg:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741824 <= cK {
		R = aA
		S = ba
		goto R
	}
	cL = aA
	bb = ba
	cM = cK
	goto Q
P:
	if Q < 3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eQ = m.G1
	eR = m.G25
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, eQ+98363, b+32)
	a = m.M
	q = d
	r = f
	s = 0
	t = c
	u = g
	v = 176
	goto a
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cF == 2 {
		goto bf
	}
	Q = cF
	goto P
bh:
	a9 = 0
	cG = 176
	if Q < a9 {
		q = d
		r = f
		s = a9
		t = c
		u = g
		v = cG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	cH = m.G1
	if Q == 1 {
		goto bi
	}
	cI = 24710
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH + cI
	eU = m.G25
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cH+49421, b+48)
	a = m.M
	q = d
	r = f
	s = a9
	t = c
	u = g
	v = cG
	goto a
bi:
	cI = 98896
	goto bj
be:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto ag
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	eX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(eX)+112))
	C = m.T0[bd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if C == 0 {
		dx = 0
		goto ab
	}
	T = m.T0[bd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if T == 0 {
		dx = 1
		goto ab
	}
	cR = 0
	eY = m.T0[bd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	eZ = Fn9348(m, eY, 2)
	a = m.M
	if !(cR <= eZ) {
		X = cR
		Y = C
		Z = f
		aa = T
		ab = c
		ac = g
		ad = i
		ae = bc
		goto w
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cS {
		k = C
		h = T
		goto i
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cT
	if cT != 0 {
		k = C
		h = T
		goto i
	}
	cU = i
	cV = C
	cW = T
	goto S
C:
	goto bb
d:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dp + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	aC = m.Env.PyObject_VectorcallMethod(m, fd, b+112, int32(-2147483645), int32(0))
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if aC != 0 {
		goto bl
	}
	ds = 0
	q = ds
	r = p
	s = ds
	t = c
	u = k
	v = 180
	goto a
aA:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bm
	}
	e2 = m.G11
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, c4, e3)
	a = m.M
	if e4 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	c5 = Fn9257(m, be)
	a = m.M
	if c5 == 0 {
		goto ae
	}
	D = c5
	goto T
aB:
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	if c6 != 0 {
		p = h
		goto d
	}
	c9 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[261])))
	bf = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[262])))
	e6 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, e5, bf, e6)
	a = m.M
	if V == 0 {
		goto bn
	}
	da = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < da {
		o = V
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = da + 1
	o = V
aj:
	fa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fb = m.G43
	if fa == fb {
		goto bo
	}
	W = o
	dh = -2147483647
	L = 0
	di = b + 116
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	aB = Fn9246(m, W, di, dh)
	a = m.M
	if L == 0 {
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	if dk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	dl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dl {
		goto ak
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dm
	if dm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	if aB == 0 {
		goto C
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		p = aB
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		p = aB
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = aB
	goto d
bn:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bq
	}
	e7 = m.G11
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, db, e8)
	a = m.M
	if e9 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dc = Fn9257(m, bf)
	a = m.M
	if dc == 0 {
		goto C
	}
	o = dc
	goto aj
bo:
	bg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dd {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dd + 1
br:
	de = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < de {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = de + 1
bs:
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto al
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg
	if dg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	W = bg
	dh = 2
	L = bh
	di = b + 112
	goto bp
bl:
	dt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dt {
		f = p
		n = ay
		g = k
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = du
	if du != 0 {
		f = p
		n = ay
		g = k
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	f = p
	n = ay
	g = k
	goto x
a9:
	dB = 98896
	goto ba
}
func Fn9378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, cZ, b, D, ad, ae, aC, af, aD, ag, aE, ah, aF, ai, aG, aj int32
	var aH, ak, aI, c0, c1, c2, c3, aJ, c4, c5, c6, c7, aK, c8, c9, da int32
	var db, aL, dc, dd, de, df, aM, dg, dh, di, dj, al, aN, aO, dk, E int32
	var aP, am, dl, F, dm, dn, do, G, aQ, aR, an, aS, ao, aT, ap, aU int32
	var aq, aV, ar, aW, H, aX, aY, as, aZ, dp, a0, dq, a1, dr, ds, dt int32
	var du, a2, dv, dw, dx, dy, a3, dz, dA, dB, dC, a4, dD, dE, dF, dG int32
	var at, a5, a6, dH, I, a7, J, a8, a9, h, ba, c, i, bb, bc, dI int32
	var dJ, bd, dK, au, dL, r, be, p, dM, bf, bg, bh, dN, dO, dP, K int32
	var bi, bj, L, bk, bl, N, bm, bn, O, bo, bp, P, bq, br, Q, bs int32
	var bt, bu, bv, dQ, dR, dS, dT, dU, bw, dV, av, dW, s, bx, by, dX int32
	var dY, dZ, bz, l, bA, bB, bC, bD, d0, aw, d1, t, bE, bF, d2, d3 int32
	var d4, bG, j, d5, d6, ax, ay, bH, bI, bJ, bK, u, bL, q, bM, R int32
	var bN, bO, bP, bQ, bR, bS, v, d7, bT, bU, bV, bW, bX, d, d8, bY int32
	var d9, bZ, ea, eb, b0, ec, b1, ed, b2, ee, ef, b3, n, eg, b4, eh int32
	var b5, ei, ej, b6, b7, b8, ek, b9, el, em, S, ca, cb, cc, cd, en int32
	var ce, eo, az, ep, w, cf, cg, eq, er, es, et, eu, ch, aA, ev, ci int32
	var ew, cj, ex, k, ey, ck, ez, cl, eA, eB, cm, eC, cn, co, cp, eD int32
	var cq, eE, eF, cr, cs, ct, o, eG, cu, eH, cv, eI, eJ, cw, cx, cy int32
	var cz, cA, cB, cC, cD, x, y, z, A, cE, cF, e, f, g, cG, T int32
	var U, B, cH, cI, cJ, cK, V, cL, cM, W, cN, cO, X, cP, cQ, Y int32
	var cR, cS, Z, cT, cU, aa, cV, cW, ab, cX, cY, C int32
	var aB, eK, eL, eM, eN int64
	_, _, _ = do, dM, dP
	ac = 0
	cZ = m.G0
	b = cZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	D = m.G1
	eK = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	if l3 == ac {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto g
	}
	if ad == 0 {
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
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 81865
	dM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ae
	}
	bf = p + 5792
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if l2 < 1 {
		goto ag
	}
	bg = 7
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	if l2 < 1 {
		goto ai
	}
	bh = p + 24710
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, p+98279, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	bu = m.G1
	Fn9254(m, bu+80556, 185, bu+1766)
	a = m.M
	C = 0
d:
	m.G0 = b + 128
	return C
F:
	cH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto H
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if V == 0 {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cM
	if cM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cN {
		goto o
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cO
	if cO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == 0 {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cP {
		goto p
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cQ
	if cQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cR {
		goto q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS
	if cS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aa == 0 {
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		goto s
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ab == 0 {
		C = B
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		C = B
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY != 0 {
		C = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	C = B
	goto d
a:
	cG = m.G1
	Fn9254(m, cG+80556, g, cG+1766)
	a = m.M
	T = e
	U = f
	B = 0
	goto F
t:
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		e = x
		f = z
		g = A
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		e = x
		f = z
		g = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = x
	f = z
	g = A
	goto a
b:
	d8 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[272])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d9)+76))
	if bZ == 0 {
		goto ak
	}
	ea = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, c, bY, d)
	a = m.M
	b0 = ea
al:
	if 0 <= b0 {
		goto am
	}
	e = d
	f = h
	g = 218
	goto a
I:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	d = bX
	goto b
u:
	d7 = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bT {
		d = v
		goto b
	}
	bU = m.G5
	bV = bT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	if bV != 0 {
		d = v
		goto b
	}
	bW = bU
	bX = v
	goto I
an:
	dV = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[262])))
	dW = *(*int32)(unsafe.Add(a, uint32(av)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bd, av, dW)
	a = m.M
	if s == 0 {
		goto ao
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		l = s
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bx + 1
	l = s
J:
	bA = m.Env.PyObject_IsInstance(m, i, l)
	a = m.M
	if bA != -1 {
		goto ap
	}
	x = i
	y = l
	z = h
	A = 216
	goto t
aq:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto K
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.G5
	dT = m.Env.PyErr_GivenExceptionMatches(m, bv, dR)
	a = m.M
	if dT != 0 {
		goto ar
	}
	e = dS
	f = h
	g = 215
	goto a
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bb + 1
as:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bc + 1
at:
	dI = m.G5
	dJ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[261])))
	if i != dI {
		goto an
	}
	dK = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[277])))
	dL = *(*int32)(unsafe.Add(a, uint32(au)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bd, au, dL)
	a = m.M
	if r == 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		v = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = be + 1
	v = r
	goto u
x:
	switch l2 + -1 {
	case 0:
		aY = ac
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto au
	default:
		goto ad
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
y:
	c0 = m.G1
	c1 = Fn9343(m, l3, l1+l2<<2, b+64, b+96, l2, ad, c0+81865)
	a = m.M
	if c1 < 0 {
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c2 != 0 {
		goto av
	}
	c3 = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aJ {
		goto aw
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aJ + 1
aw:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c6 != 0 {
		goto ax
	}
	c7 = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aK {
		goto ay
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aK + 1
ay:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
ax:
	da = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if da != 0 {
		goto az
	}
	db = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aL {
		goto aA
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aL + 1
aA:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
az:
	de = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if de != 0 {
		goto aB
	}
	df = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aM {
		goto aC
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aM + 1
aC:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dh
aB:
	di = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if di != 0 {
		goto aD
	}
	dj = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[265])))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
aD:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO != 0 {
		am = aO
		goto aF
	}
	dk = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[271])))
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aP + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	am = E
aF:
	if l2 != 0 {
		J = am
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dl != 0 {
		J = am
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 98896
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, F+98279, b+32)
	a = m.M
	goto g
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	goto y
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aH {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aH + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto z
B:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	goto A
C:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aF + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	goto B
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	goto C
E:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	goto D
ac:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	goto E
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aZ {
		a0 = aY
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aZ + 1
	dp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a0 = dp
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	if a0 != 0 {
		goto aP
	}
	dq = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < a1 {
		goto aQ
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = a1 + 1
aQ:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
aP:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dt != 0 {
		goto aR
	}
	du = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < a2 {
		goto aS
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = a2 + 1
aS:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dw
aR:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dx != 0 {
		goto aT
	}
	dy = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < a3 {
		goto aU
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = a3 + 1
aU:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
aT:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dB != 0 {
		goto aV
	}
	dC = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < a4 {
		goto aW
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = a4 + 1
aW:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dE
aV:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dF != 0 {
		goto aX
	}
	dG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[265])))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a5 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
aX:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a6 != 0 {
		J = a6
		goto e
	}
	dH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[271])))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a7 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = I
	goto e
M:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aX + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	aY = H
	goto L
N:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aW {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	goto M
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	goto N
P:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aU {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	goto O
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aT {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	goto P
au:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aS {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	goto Q
ae:
	bf = p + 6863
	goto af
ag:
	bg = 1
	goto ah
ai:
	bh = p + 98896
	goto aj
K:
	dU = m.G5
	bw = Fn9257(m, au)
	a = m.M
	if bw != 0 {
		v = bw
		goto u
	}
	e = dU
	f = h
	g = 215
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ao:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto R
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, by, dY)
	a = m.M
	if dZ != 0 {
		goto a6
	}
	e = i
	f = h
	g = 216
	goto a
R:
	bz = Fn9257(m, av)
	a = m.M
	if bz != 0 {
		l = bz
		goto J
	}
	e = i
	f = h
	g = 216
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if bA != 0 {
		d = i
		goto b
	}
	bD = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[261])))
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[262])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aw, d1)
	a = m.M
	if t == 0 {
		goto a7
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		j = t
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bE + 1
	j = t
T:
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d6 = m.G43
	if d5 == d6 {
		goto a8
	}
	u = j
	bL = b + 68
	q = 0
	bM = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	R = Fn9246(m, u, bL, bM)
	a = m.M
	if q == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if R != 0 {
		goto ba
	}
	e = i
	f = h
	g = 217
	goto a
a7:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto V
	}
	d2 = m.G11
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bF, d3)
	a = m.M
	if d4 != 0 {
		goto bb
	}
	e = i
	f = h
	g = 217
	goto a
V:
	bG = Fn9257(m, aw)
	a = m.M
	if bG != 0 {
		j = bG
		goto T
	}
	e = i
	f = h
	g = 217
	goto a
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a8:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bH {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bH + 1
bc:
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bI {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI + 1
bd:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto W
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	u = ax
	bL = b + 64
	q = ay
	bM = 2
	goto a9
ba:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		d = R
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		d = R
		goto b
	}
	bW = i
	bX = R
	goto I
ak:
	eb = m.Env.PyObject_SetAttr(m, c, bY, d)
	a = m.M
	b0 = eb
	goto al
am:
	ec = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[273])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if b2 == 0 {
		goto be
	}
	ee = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, c, b1, a8)
	a = m.M
	b3 = ee
bf:
	if 0 <= b3 {
		goto bg
	}
	e = d
	f = h
	g = 219
	goto a
be:
	ef = m.Env.PyObject_SetAttr(m, c, b1, a8)
	a = m.M
	b3 = ef
	goto bf
bg:
	n = m.Env.PyList_New(m, int32(0))
	a = m.M
	if n == 0 {
		e = d
		f = h
		g = 220
		goto a
	}
	eg = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[274])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eh)+76))
	if b5 == 0 {
		goto bh
	}
	ei = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, c, b4, n)
	a = m.M
	b6 = ei
bi:
	if 0 <= b6 {
		goto bj
	}
	x = d
	y = n
	z = h
	A = 220
	goto t
bh:
	ej = m.Env.PyObject_SetAttr(m, c, b4, n)
	a = m.M
	b6 = ej
	goto bi
bj:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	ek = m.G5
	if ba == ek {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, em, b+64, int32(-2147483644), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if S != 0 {
		goto bl
	}
	e = d
	f = h
	g = 222
	goto a
f:
	en = m.G5
	if h != en {
		k = h
		goto bm
	}
	ce = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[261])))
	az = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[278])))
	ep = *(*int32)(unsafe.Add(a, uint32(az)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, eo, az, ep)
	a = m.M
	if w == 0 {
		goto bn
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		aA = w
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cf + 1
	aA = w
Z:
	ev = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ci {
		goto aa
	}
	ew = m.G5
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = cj
	if cj != 0 {
		goto aa
	}
	ex = m.G5
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aa:
	k = aA
bm:
	ey = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[275])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if cl == 0 {
		goto bo
	}
	eA = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, c, ck, k)
	a = m.M
	cm = eA
bp:
	if 0 <= cm {
		goto bq
	}
	e = d
	f = k
	g = 225
	goto a
bl:
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
ab:
	e = d
	f = cD
	g = 224
	goto a
bn:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto br
	}
	eq = m.G11
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.G5
	et = m.Env.PyErr_GivenExceptionMatches(m, cg, er)
	a = m.M
	if et == 0 {
		cD = es
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	eu = m.G5
	ch = Fn9257(m, az)
	a = m.M
	if ch == 0 {
		cD = eu
		goto ab
	}
	aA = ch
	goto Z
bo:
	eB = m.Env.PyObject_SetAttr(m, c, ck, k)
	a = m.M
	cm = eB
	goto bp
bq:
	eC = m.G5
	if a9 != eC {
		goto bs
	}
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[279])))
	cp = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[276])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eD)+76))
	if cq == 0 {
		goto bt
	}
	eE = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, c, cp, co)
	a = m.M
	cr = eE
bu:
	if !(0 <= cr) {
		e = d
		f = k
		g = 227
		goto a
	}
w:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		cC = cz
		goto bv
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	cC = cB
bv:
	T = d
	U = k
	B = cC
	goto F
bs:
	cs = 230
	ct = m.Env.PyObject_Size(m, a9)
	a = m.M
	if ct != -1 {
		goto bw
	}
	e = d
	f = k
	g = cs
	goto a
bt:
	eF = m.Env.PyObject_SetAttr(m, c, cp, co)
	a = m.M
	cr = eF
	goto bu
bw:
	o = m.Env.PyLong_FromSsize_t(m, ct+2)
	a = m.M
	if o == 0 {
		e = d
		f = k
		g = cs
		goto a
	}
	eG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[276])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eH)+76))
	if cv == 0 {
		goto bx
	}
	eI = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, o)
	a = m.M
	cw = eI
by:
	if 0 <= cw {
		goto bz
	}
	x = d
	y = o
	z = k
	A = 230
	goto t
bx:
	eJ = m.Env.PyObject_SetAttr(m, c, cu, o)
	a = m.M
	cw = eJ
	goto by
bz:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cy
	if cy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto w
}
func Fn9960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, el, b, aS, aT, aU, bs, aV, bt, aW, bu, aX, bv, aY, bw, aZ int32
	var em, en, bx, eo, by, ep, bz, af, bA, eq, ag, bB, ah, bC, er, bD int32
	var es, bE, ai, et, a0, eu, a1, aj, bF, bG, ak, bH, bI, bJ, al, bK int32
	var a2, a3, a4, a5, bL, a6, bM, ev, bN, ew, bO, a7, ex, am, bP, a8 int32
	var ey, bQ, ez, bR, O, eA, bS, bT, eB, eC, eD, n, x, i, y, bU int32
	var r, bV, bW, bX, eE, eF, bY, j, bZ, b0, b1, eG, eH, b2, b3, b4 int32
	var b5, b6, an, a9, eI, b7, b8, eJ, ba, ao, ap, aq, b9, ar, c, P int32
	var ca, g, s, h, eK, eL, cb, eM, bb, cc, bc, cd, bd, ce, be, cf int32
	var cg, eN, eO, eP, bf, ch, ci, cj, d, ck, cl, eQ, eR, cm, cn, as int32
	var co, eS, cp, bg, cq, cr, Q, eT, eU, eV, eW, bh, cs, ct, cu, eX int32
	var eY, eZ, at, cv, bi, cw, cx, cy, bj, R, S, cz, cA, k, cB, cC int32
	var e0, bk, p, T, e1, e2, cD, cE, cF, cG, cH, e, f, cI, cJ, cK int32
	var cL, cM, cN, e3, e4, z, cO, cP, cQ, cR, e5, e6, A, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, e7, e8, e9, fa, c0, c1, c2, c3, fb, bl, fc int32
	var U, c4, c5, fd, fe, ff, c6, o, fg, fh, bm, bn, c7, c8, c9, da int32
	var V, db, B, dc, au, dd, de, df, dg, dh, di, dj, dk, dl, dm, bo int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, fi, dw, dx, fj, fk, fl, q int32
	var C, D, E, F, G, dy, dz, dA, dB, dC, dD, dE, dF, W, X, Y int32
	var Z, aa, ab, ac, av, aw, ax, ay, az, aA, aB, dG, dH, t, u, v int32
	var aC, aD, aE, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, bp int32
	var bq, br, H, I, J, K, dU, dV, aF, w, aG, dW, dX, l, L, aH int32
	var dY, dZ, aI, d0, d1, aJ, d2, d3, aK, d4, d5, aL, d6, d7, d8, aM int32
	var fm, fn, fo, aN, d9, ea, aO, eb, ec, aP, ed, ee, aQ, ef, eg, aR int32
	var eh, ei, ej, ad, ae int32
	var ek, fp, fq, fr int64
	_, _, _, _, _, _ = eA, eD, eW, eZ, fl, fo
	N = 0
	el = m.G0
	b = el - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	ek = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ek
	aS = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fr
	if l3 == N {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto g
	}
	if aT == 0 {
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
		goto G
	case 4:
		goto H
	case 5:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 44726
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 24710
	eA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bS = O + 5792
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	if l2 < 2 {
		goto ap
	}
	bT = 5
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	eB = m.G10
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, O+98279, b)
	a = m.M
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aO == 0 {
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		goto h
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ec
	if ec != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
h:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ed {
		goto i
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ee
	if ee != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aQ == 0 {
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ef {
		goto j
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eg
	if eg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aR == 0 {
		goto k
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eh {
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ei
	if ei != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	ej = m.G1
	Fn9771(m, ej+44704, 711, ej+2156)
	a = m.M
	ad = b
	ae = 0
d:
	m.G0 = ad + 176
	return ae
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aN == 0 {
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		goto c
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM + 44726
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM + 24710
	fm = m.G10
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, aM+98279, b+80)
	a = m.M
	goto g
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bU = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bV = m.Env.PySequence_Contains(m, r, x)
	a = m.M
	if bU <= bV {
		goto ar
	}
	dO = 0
	dP = 735
as:
	dQ = dO
	dR = 0
	dS = dP
at:
	dT = m.G1
	Fn9771(m, dT+44704, dS, dT+2156)
	a = m.M
	bp = dQ
	bq = dR
	br = bU
au:
	if bp == 0 {
		aF = b
		w = bq
		aG = br
		goto l
	}
	H = bp
	I = b
	J = bq
	K = br
m:
	dU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dU {
		aF = I
		w = J
		aG = K
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dV
	if dV != 0 {
		aF = I
		w = J
		aG = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aF = I
	w = J
	aG = K
l:
	if w == 0 {
		goto n
	}
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dW {
		goto n
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	l = aF
	L = aG
J:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+144))
	if aH == 0 {
		goto o
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dY {
		goto o
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dZ
	if dZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if aI == 0 {
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d0 {
		goto p
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d1
	if d1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+152))
	if aJ == 0 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d3
	if d3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if aK == 0 {
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d4 {
		goto r
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d5
	if d5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if aL == 0 {
		ad = l
		ae = L
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d6 {
		ad = l
		ae = L
		goto d
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d7
	if d7 != 0 {
		ad = l
		ae = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	ad = l
	ae = L
	goto d
C:
	a1 = 0
	switch l2 + -2 {
	case 0:
		a2 = N
		a3 = a1
		a4 = a1
		goto K
	case 1:
		bI = a1
		bJ = N
		goto L
	case 2:
		bG = N
		goto M
	case 3:
		goto av
	default:
		goto am
	}
D:
	aZ = 0
	em = m.G1
	en = Fn9873(m, l3, l1+l2<<2, b+112, aZ, b+144, l2, aT, em+44726, aZ)
	a = m.M
	if en < aZ {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx != 0 {
		af = bx
		goto aw
	}
	eo = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < by {
		goto ax
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = by + 1
ax:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bz
	af = bz
aw:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bA != 0 {
		ah = bA
		goto ay
	}
	eq = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[283])))
	bB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bB {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	ah = ag
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bC != 0 {
		ai = bC
		goto aA
	}
	er = m.G31
	bD = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < bD {
		goto aB
	}
	es = m.G31
	*(*int32)(unsafe.Add(a, uint32(es))) = bD + 1
aB:
	bE = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bE
	ai = bE
aA:
	if 1 < uint32(l2) {
		n = ai
		x = ah
		i = af
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if et == 0 {
		d8 = l2
		goto I
	}
	a0 = l2 + 1
	if a0 == 2 {
		n = ai
		x = ah
		i = af
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b+144+a0<<2)))
	if eu == 0 {
		d8 = a0
		goto I
	}
	n = ai
	x = ah
	i = af
	goto b
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bw {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bw + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	goto D
F:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bv + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	goto E
G:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bu {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bu + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	goto F
H:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bt + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	goto G
al:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aU
	goto H
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bL {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bL + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bM {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bM + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a6
	if a4 != 0 {
		a7 = a4
		goto aJ
	}
	ev = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < bN {
		goto aK
	}
	ew = m.G5
	*(*int32)(unsafe.Add(a, uint32(ew))) = bN + 1
aK:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	a7 = bO
aJ:
	if a3 != 0 {
		a8 = a3
		goto aL
	}
	ex = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[283])))
	bP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bP {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bP + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	a8 = am
aL:
	if a2 != 0 {
		n = a2
		x = a8
		i = a7
		goto b
	}
	ey = m.G31
	bQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bQ {
		goto aN
	}
	ez = m.G31
	*(*int32)(unsafe.Add(a, uint32(ez))) = bQ + 1
aN:
	bR = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bR
	n = bR
	x = a8
	i = a7
	goto b
L:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bK {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bK + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	a2 = bJ
	a3 = bI
	a4 = al
	goto K
M:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bH + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	bI = ak
	bJ = bG
	goto L
av:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	bG = aj
	goto M
an:
	bS = O + 6863
	goto ao
ap:
	bT = 2
	goto aq
ar:
	if bV != 0 {
		goto aR
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		l = b
		L = i
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bW + 1
	l = b
	L = i
	goto J
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bX + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	bY = 0
	j = m.Env.PyObject_VectorcallMethod(m, eF, b+112, int32(-2147483645), bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto N
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if j == 0 {
		dO = bY
		dP = 737
		goto as
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eG = m.G20
	if b1 == eG {
		goto aT
	}
	eH = m.G21
	if b1 != eH {
		goto aU
	}
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b2 <= 1073741823 {
		goto aV
	}
	ar = 0
	c = j
	P = 0
s:
	ca = 0
	g = ca
	s = ar
	h = ca
aW:
	if P != 0 {
		goto aX
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = m.G20
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eK != eL {
		goto aY
	}
	if cb <= s {
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eM+s<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cc < 1073741824 {
		bd = bb
		ce = cc
		goto O
	}
	be = bb
P:
	d = be
	ck = s + 1
aZ:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = m.G21
	if cl == eQ {
		goto a0
	}
	eR = m.G20
	if cl != eR {
		goto a1
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != 2 {
		Q = cm
		goto Q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < co {
		cp = cn
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = co + 1
	eS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cp = eS
a2:
	bg = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cq <= 1073741823 {
		cx = as
		cy = cq
		bj = bg
		goto R
	}
	R = as
	S = bg
S:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		e = R
		f = S
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA == 0 {
		cF = d
		cG = R
		cH = S
		goto T
	}
	e = R
	f = S
f:
	if g == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cM + 1
a3:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	z = m.Env.PyObject_VectorcallMethod(m, e4, b+112, int32(-2147483647), cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto U
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if z != 0 {
		goto a4
	}
	dn = 738
a5:
	do = 0
	dp = dn
a6:
	dq = 0
	W = dq
	X = do
	Y = dq
	Z = dp
	aa = c
	ab = e
	ac = f
v:
	if aa == 0 {
		t = W
		u = X
		v = Y
		aC = Z
		aD = ab
		aE = ac
		goto w
	}
	av = W
	aw = X
	ax = Y
	ay = Z
	az = aa
	aA = ab
	aB = ac
a7:
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dG {
		t = av
		u = aw
		v = ax
		aC = ay
		aD = aA
		aE = aB
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dH
	if dH != 0 {
		t = av
		u = aw
		v = ax
		aC = ay
		aD = aA
		aE = aB
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	t = av
	u = aw
	v = ax
	aC = ay
	aD = aA
	aE = aB
w:
	if t == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if v == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if u == 0 {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	dQ = aD
	dR = aE
	dS = aC
	goto at
V:
	W = dA
	X = 0
	Y = dB
	Z = dC
	aa = dD
	ab = dE
	ac = dF
	goto v
a:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	dA = 0
	dB = C
	dC = D
	dD = E
	dE = F
	dF = G
	goto V
X:
	if 1073741823 < ba {
		ar = ao
		c = ap
		P = aq
		goto s
	}
	b9 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		ar = ao
		c = ap
		P = aq
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ar = ao
	c = ap
	P = aq
	goto s
aU:
	b5 = 737
	b6 = 0
	an = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if an != 0 {
		goto a8
	}
	a9 = 0
	q = j
	C = a9
	D = b5
	E = a9
	F = b6
	G = a9
	goto a
aV:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	b4 = 0
	ba = b3
	ao = b4
	ap = j
	aq = b4
	goto X
a8:
	eI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eI)+112))
	if b7 == 0 {
		b8 = 0
		q = j
		C = b8
		D = b5
		E = an
		F = b6
		G = b8
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = eJ
	ao = -1
	ap = an
	aq = b7
	goto X
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	du = 737
	dv = 0
	fi = Fn9908(m)
	a = m.M
	if fi != 0 {
		dA = p
		dB = dv
		dC = du
		dD = c
		dE = g
		dF = h
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr
	dw = m.G1
	if p != 0 {
		goto a9
	}
	dx = 24710
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw + dx
	fj = m.G25
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, dw+49421, b+64)
	a = m.M
	W = p
	X = 0
	Y = dv
	Z = du
	aa = c
	ab = g
	ac = h
	goto v
bb:
	e7 = m.G31
	if n == e7 {
		goto aa
	}
	e8 = m.G30
	if n == e8 {
		goto aa
	}
	e9 = m.G5
	if n != e9 {
		goto bc
	}
aa:
	fa = m.G31
	c2 = base.B2i32(n == fa)
bd:
	if c2 == 0 {
		goto be
	}
	c3 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[286])))
	bl = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[287])))
	fc = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bl, fc)
	a = m.M
	if U == 0 {
		goto bf
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c4 {
		o = U
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c4 + 1
	o = U
ab:
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fh = m.G43
	if fg == fh {
		goto bg
	}
	V = o
	db = -2147483647
	B = 0
	dc = b + 116
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	au = Fn9763(m, V, dc, db)
	a = m.M
	if B == 0 {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto A
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ac:
	if au == 0 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		bo = au
		goto ad
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		bo = au
		goto ad
	}
	dm = au
bi:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bo = dm
ad:
	H = e
	I = b
	J = f
	K = bo
	goto m
e:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto ae
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cj + 1
bj:
	bp = g
	bq = h
	br = i
	goto au
aX:
	cf = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cf != 0 {
		d = cf
		ck = s
		goto aZ
	}
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto e
	}
	eN = m.G22
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = Fn9795(m, cg, eO)
	a = m.M
	if eP != 0 {
		goto bk
	}
	bf = 0
	av = bf
	aw = bf
	ax = bf
	ay = 737
	az = c
	aA = g
	aB = h
	goto a7
O:
	*(*int32)(unsafe.Add(a, uint32(bd))) = ce + 1
	be = bd
	goto P
aY:
	if cb <= s {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16+s<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cd {
		be = bc
		goto P
	}
	bd = bc
	ce = cd
	goto O
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
T:
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	e = cG
	f = cH
	goto f
bl:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(e0)+112))
	p = m.T0[bk].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if p != 0 {
		goto bm
	}
	dr = 0
	goto Y
ag:
	q = d
	C = 0
	D = 737
	E = c
	F = g
	G = h
	goto a
a1:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto bl
	}
	goto ag
R:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cy + 1
	R = cx
	S = bj
	goto S
bn:
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cv {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cv + 1
bo:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= cw {
		R = at
		S = bi
		goto S
	}
	cx = at
	cy = cw
	bj = bi
	goto R
Q:
	if Q < 3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eT = m.G1
	eU = m.G25
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+98363, b+32)
	a = m.M
	goto ag
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cr == 2 {
		goto bn
	}
	Q = cr
	goto Q
bp:
	bh = 0
	cs = 737
	if Q < bh {
		q = d
		C = bh
		D = cs
		E = c
		F = g
		G = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	ct = m.G1
	if Q == 1 {
		goto bq
	}
	cu = 24710
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct + cu
	eX = m.G25
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, ct+49421, b+48)
	a = m.M
	q = d
	C = bh
	D = cs
	E = c
	F = g
	G = h
	goto a
bq:
	cu = 98896
	goto br
bm:
	T = m.T0[bk].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if T == 0 {
		dr = 1
		goto Y
	}
	e1 = m.T0[bk].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	e2 = Fn9907(m, e1, 2)
	a = m.M
	if !(0 <= e2) {
		W = p
		X = k
		Y = T
		Z = 737
		aa = c
		ab = g
		ac = h
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cD {
		e = p
		f = T
		goto f
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cE
	if cE != 0 {
		e = p
		f = T
		goto f
	}
	cF = k
	cG = p
	cH = T
	goto T
a4:
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cQ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ + 1
bs:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cR
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	A = m.Env.PyObject_VectorcallMethod(m, e6, b+112, int32(-2147483647), cR)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		goto ah
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	if A != 0 {
		goto bt
	}
	cV = 0
bu:
	q = z
	C = cV
	D = 738
	E = c
	F = e
	G = f
	goto a
bv:
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto aj
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	if cU == 0 {
		g = e
		s = ck
		h = f
		goto aW
	}
	goto bb
bt:
	cU = Fn9895(m, z, A)
	a = m.M
	if 0 <= cU {
		goto bv
	}
	cV = A
	goto bu
bc:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if c0 <= c1 {
		c2 = c1
		goto bd
	}
	do = c0
	dp = 739
	goto a6
B:
	dn = 740
	goto a5
be:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dj + 1
bw:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if dk <= 1073741823 {
		goto bx
	}
	H = e
	I = b
	J = f
	K = f
	goto m
bf:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto by
	}
	fd = m.G11
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, c5, fe)
	a = m.M
	if ff == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	c6 = Fn9774(m, bl)
	a = m.M
	if c6 == 0 {
		goto B
	}
	o = c6
	goto ab
bg:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c7 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c7 + 1
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c8 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c8 + 1
bA:
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto ak
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	V = bm
	db = 2
	B = bn
	dc = b + 112
	goto bh
bx:
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl == 0 {
		dm = f
		goto bi
	}
	H = e
	I = b
	J = f
	K = f
	goto m
a9:
	dx = 98896
	goto ba
}
func Fn9979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eu, c, bY, ev, bc, bd, bZ, be, b0, bf, ew, ex, b1, ey, ar, b2 int32
	var bg, ez, as, eA, eB, eC, at, b3, b4, au, b5, bh, bi, b6, eD, av int32
	var b7, I, v, b8, w, b9, bj, B, eE, ca, cb, cc, eF, eG, eH, aw int32
	var cd, ce, cf, J, K, eI, cg, eJ, ch, ci, eK, eL, n, cj, ck, eM int32
	var cl, cm, cn, co, cp, eN, eO, cq, cr, cs, ct, eP, ax, cu, eQ, cv int32
	var eR, eS, bk, ay, az, aA, cw, aB, i, L, eT, cx, e, f, h, l int32
	var d, eU, eV, cy, eW, bl, cz, bm, cA, cB, bn, bo, cC, cD, eX, eY int32
	var eZ, bp, cE, cF, k, j, cG, e0, e1, cH, cI, aC, cJ, e2, cK, bq int32
	var cL, cM, N, e3, e4, e5, e6, cN, cO, e7, e8, e9, aD, cP, br, cQ int32
	var bs, cR, cS, O, P, cT, cU, o, cV, cW, fa, bt, r, Q, fb, fc int32
	var cX, cY, cZ, c0, c1, g, b, c2, c3, c4, c5, R, fd, c6, fe, ff int32
	var fg, fh, c7, fi, S, bu, c8, bv, c9, da, db, dc, T, dd, de, bw int32
	var bx, by, fj, fk, bz, df, fl, bA, fm, dg, bB, p, fn, fo, fp, fq int32
	var fr, aE, dh, di, fs, ft, fu, dj, fv, fw, dk, fx, aF, bC, aG, fy int32
	var fz, bD, dl, fA, aH, dm, fB, aI, bE, aJ, fC, dn, fD, bF, fE, aK int32
	var do, fF, dp, fG, aL, bG, aM, dq, fH, dr, fI, bH, fJ, aN, ds, fK int32
	var aO, bI, aP, dt, fL, fM, bJ, fN, aQ, du, bK, q, fO, fP, fQ, fR int32
	var fS, aR, dv, dw, s, dx, fT, fU, bL, U, dy, dz, V, dA, dB, dC int32
	var dD, dE, dF, fV, dG, dH, fW, fX, fY, dI, fZ, dJ, bM, dK, dL, dM int32
	var dN, dO, dP, W, X, t, Y, dQ, bN, bO, bP, bQ, dR, dS, dT, dU int32
	var dV, dW, f0, dX, dY, f1, f2, f3, u, C, D, E, F, G, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, d9, ea int32
	var x, y, a3, a4, a5, a6, a7, a8, a9, z, eb, ec, ed, ee, ef, eg int32
	var bR, bS, bT, bU, bV, bW, bX, eh, ak, A, al, am, an, ao, ei, ej int32
	var ek, el, em, en, eo, ep, ba, eq, er, bb, es, et, ap, aq int32
	var f4 int64
	var f5, f6, H, f7 float64
	_, _, _, _, _, _ = eC, eE, eH, e6, e9, f3
	eu = m.G0
	c = eu - 128
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	bY = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ev
	f4 = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = f4
	if l3 == 0 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto o
	}
	if bc == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 2812
	eE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto an
	}
	ca = B + 5792
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ca
	if l2 < 1 {
		goto ap
	}
	cb = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cb
	if l2 < 1 {
		goto ar
	}
	cc = B + 24710
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cc
	eF = m.G10
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, B+98279, c)
	a = m.M
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aw == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	cf = m.G1
	Fn9771(m, cf+2789, 1050, cf+2156)
	a = m.M
	ap = c
	aq = 0
h:
	m.G0 = ap + 128
	return aq
I:
	if ak == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ao == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if al == 0 {
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < em {
		goto s
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = en
	if en != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	ba = *(*int32)(unsafe.Add(a, uint32(A)+104))
	if ba == 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eq {
		goto u
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = er
	if er != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
u:
	bb = *(*int32)(unsafe.Add(a, uint32(A)+108))
	if bb == 0 {
		ap = A
		aq = an
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < es {
		ap = A
		aq = an
		goto h
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = et
	if et != 0 {
		ap = A
		aq = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	ap = A
	aq = an
	goto h
v:
	eh = m.G1
	Fn9771(m, eh+2789, bV, eh+2156)
	a = m.M
	ak = bR
	A = bS
	al = bT
	am = bU
	an = bW
	ao = bX
	goto I
at:
	cp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eN = m.G20
	if cp == eN {
		goto au
	}
	eO = m.G21
	if cp != eO {
		goto av
	}
au:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if cq <= 1073741823 {
		goto aw
	}
	aB = 0
	i = n
	L = 0
w:
	eT = m.G5
	cx = 0
	e = cx
	f = cx
	h = aB
	l = eT
	d = K
a:
	if L != 0 {
		goto ax
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eV = m.G20
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eU != eV {
		goto ay
	}
	if cy <= h {
		goto i
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(eW+h<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cz < 1073741824 {
		cB = cz
		bn = bl
		goto J
	}
	bo = bl
K:
	k = bo
	j = h + 1
az:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e0 = m.G21
	if cG == e0 {
		goto aA
	}
	e1 = m.G20
	if cG != e1 {
		goto aB
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cH != 2 {
		N = cH
		goto L
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cJ {
		cK = cI
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cJ + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cK = e2
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cL <= 1073741823 {
		bs = bq
		cR = aC
		cS = cL
		goto M
	}
	O = bq
	P = aC
N:
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		g = O
		b = P
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU == 0 {
		cZ = O
		c0 = P
		c1 = k
		goto O
	}
	g = O
	b = P
j:
	if e == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fd = m.G35
	if R != fd {
		goto aD
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fe = m.G35
	if c6 != fe {
		goto aE
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	f6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_lt(f5, f6) == 0 {
		e = b
		f = g
		h = j
		goto a
	}
b:
	dA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dA + 1
aF:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dD + 1
aG:
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dE {
		goto Q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dF
	if dF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	fV = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[290])))
	if b == dG {
		goto aH
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fW = m.G36
	if dH != fW {
		goto aI
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bM = fX & 1
R:
	if bM == 0 {
		e = b
		f = g
		h = j
		l = g
		d = b
		goto a
	}
aH:
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if dK <= 1073741823 {
		goto aJ
	}
	W = b
	X = g
	t = g
	Y = b
k:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dQ + 1
aK:
	ak = Y
	A = c
	al = W
	am = X
	an = t
	ao = t
	goto I
S:
	bR = cl
	bS = c
	bT = cm
	bU = 0
	bV = cn
	bW = w
	bX = co
	goto v
aL:
	J = 0
	K = m.Env.PyLong_FromSsize_t(m, b9)
	a = m.M
	if K == J {
		bR = J
		bS = c
		bT = J
		bU = J
		bV = b8
		bW = w
		bX = J
		goto v
	}
	eI = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < cg {
		goto aM
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cg + 1
aM:
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ch {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ch + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = v
	ci = 0
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[291])))
	n = m.Env.PyObject_VectorcallMethod(m, eL, c+112, int32(-2147483645), ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	eM = m.G5
	if n != 0 {
		goto at
	}
	cl = K
	cm = ci
	cn = 1062
	co = eM
	goto S
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b8 = 1060
	w = 0
	b9 = m.Env.PyObject_Size(m, I)
	a = m.M
	if b9 != -1 {
		goto aL
	}
	bj = 0
	cl = bj
	cm = bj
	cn = b8
	co = bj
	goto S
F:
	switch l2 + -1 {
	case 0:
		bh = 0
		goto U
	case 1:
		goto aO
	default:
		goto am
	}
o:
	at = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if at == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b3 {
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b4
	if b4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto g
G:
	bf = 0
	ew = m.G1
	ex = Fn9873(m, l3, l1+l2<<2, c+112, bf, c+104, l2, bc, ew+2812, bf)
	a = m.M
	if ex < bf {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if b1 != 0 {
		bg = b1
		goto aP
	}
	ey = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[292])))
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b2 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ar
	bg = ar
aP:
	if l2 != 0 {
		I = bg
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ez != 0 {
		I = bg
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = as + 2812
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = as + 6863
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = as + 98896
	eA = m.G10
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, as+98279, c+80)
	a = m.M
	goto o
H:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b0 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = be
	goto G
al:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bZ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bd
	goto H
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b6 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b6 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bi
	if bh != 0 {
		I = bh
		goto l
	}
	eD = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[292])))
	b7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b7 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b7 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = av
	I = av
	goto l
aO:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = au
	bh = au
	goto U
an:
	ca = B + 6863
	goto ao
ap:
	cb = 1
	goto aq
ar:
	cc = B + 98896
	goto as
m:
	if y == 0 {
		goto z
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eb {
		goto z
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ec
	if ec != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	ed = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ed {
		goto A
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ee
	if ee != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if z == 0 {
		goto B
	}
	ef = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ef {
		goto B
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eg
	if eg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	bR = a9
	bS = a3
	bT = a4
	bU = a5
	bV = a6
	bW = a7
	bX = a8
	goto v
V:
	d9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d9 {
		x = aS
		y = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		a9 = a0
		z = a2
		goto m
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ea
	if ea != 0 {
		x = aS
		y = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		a9 = a0
		z = a2
		goto m
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	x = aS
	y = aT
	a3 = aU
	a4 = aV
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
	a9 = a0
	z = a2
	goto m
n:
	if ai == 0 {
		x = Z
		y = aa
		a3 = ab
		a4 = ac
		a5 = ad
		a6 = ae
		a7 = af
		a8 = ag
		a9 = ah
		z = aj
		goto m
	}
	aS = Z
	aT = aa
	aU = ab
	aV = ac
	aW = ad
	aX = ae
	aY = af
	aZ = ag
	a0 = ah
	a1 = ai
	a2 = aj
	goto V
W:
	Z = 0
	aa = d1
	ab = c
	ac = d2
	ad = d3
	ae = d4
	af = w
	ag = d5
	ah = d6
	ai = d7
	aj = d8
	goto n
d:
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dZ {
		goto X
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d0
	if d0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	d1 = 0
	d2 = C
	d3 = D
	d4 = 1062
	d5 = E
	d6 = F
	d7 = G
	d8 = 0
	goto W
Y:
	if 1073741823 < bk {
		aB = ay
		i = az
		L = aA
		goto w
	}
	cw = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		aB = ay
		i = az
		L = aA
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aB = ay
	i = az
	L = aA
	goto w
av:
	ct = 0
	eP = m.G5
	ax = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if ax != 0 {
		goto aW
	}
	cu = 0
	u = n
	C = ct
	D = cu
	E = eP
	F = K
	G = cu
	goto d
aw:
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	cs = 0
	bk = cr
	ay = cs
	az = n
	aA = cs
	goto Y
aW:
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eQ)+112))
	eR = m.G5
	if cv == 0 {
		u = n
		C = ct
		D = 0
		E = eR
		F = K
		G = ax
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	bk = eS
	ay = -1
	az = ax
	aA = cv
	goto Y
Z:
	dT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dT {
		goto aa
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dU
	if dU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	dV = 0
	dW = 1062
	f0 = Fn9908(m)
	a = m.M
	if f0 != 0 {
		d1 = r
		d2 = e
		d3 = f
		d4 = dW
		d5 = l
		d6 = d
		d7 = i
		d8 = dV
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dS
	dX = m.G1
	if r != 0 {
		goto aX
	}
	dY = 24710
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dX + dY
	f1 = m.G25
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, dX+49421, c+64)
	a = m.M
	Z = 0
	aa = r
	ab = c
	ac = e
	ad = f
	ae = dW
	af = w
	ag = l
	ah = d
	ai = i
	aj = dV
	goto n
C:
	dR = 0
	Z = dR
	aa = dR
	ab = c
	ac = b
	ad = g
	ae = bN
	af = w
	ag = bO
	ah = bP
	ai = i
	aj = bQ
	goto n
ab:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	W = dM
	X = dN
	t = dO
	Y = dP
	goto k
i:
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		W = e
		X = f
		t = l
		Y = d
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF == 0 {
		dM = e
		dN = f
		dO = l
		dP = d
		goto ab
	}
	W = e
	X = f
	t = l
	Y = d
	goto k
ax:
	cC = m.T0[L].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cC != 0 {
		k = cC
		j = h
		goto az
	}
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto i
	}
	eX = m.G22
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = Fn9795(m, cD, eY)
	a = m.M
	if eZ != 0 {
		goto aZ
	}
	bp = 0
	aS = bp
	aT = bp
	aU = c
	aV = e
	aW = f
	aX = 1062
	aY = w
	aZ = l
	a0 = d
	a1 = i
	a2 = bp
	goto V
J:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cB + 1
	bo = bn
	goto K
ay:
	if cy <= h {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i+16+h<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cA {
		bo = bm
		goto K
	}
	cB = cA
	bn = bm
	goto J
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
O:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	g = cZ
	b = c0
	goto j
aB:
	o = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if o == 0 {
		u = k
		C = e
		D = f
		E = l
		F = d
		G = i
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	fa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(fa)+112))
	r = m.T0[bt].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if r != 0 {
		goto a0
	}
	dS = 0
	goto Z
M:
	*(*int32)(unsafe.Add(a, uint32(bs))) = cS + 1
	O = bs
	P = cR
	goto N
a1:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cP {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cP + 1
a2:
	br = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= cQ {
		O = br
		P = aD
		goto N
	}
	bs = br
	cR = aD
	cS = cQ
	goto M
L:
	if N < 3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	e3 = m.G1
	e4 = m.G25
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, e3+98363, c+32)
	a = m.M
	u = k
	C = e
	D = f
	E = l
	F = d
	G = i
	goto d
aA:
	cM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cM == 2 {
		goto a1
	}
	N = cM
	goto L
a3:
	if N < 0 {
		u = k
		C = e
		D = f
		E = l
		F = d
		G = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = N
	cN = m.G1
	if N == 1 {
		goto a4
	}
	cO = 24710
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cN + cO
	e7 = m.G25
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, cN+49421, c+48)
	a = m.M
	u = k
	C = e
	D = f
	E = l
	F = d
	G = i
	goto d
a4:
	cO = 98896
	goto a5
a0:
	Q = m.T0[bt].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Q == 0 {
		dS = 1
		goto Z
	}
	fb = m.T0[bt].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	fc = Fn9907(m, fb, 2)
	a = m.M
	if !(0 <= fc) {
		Z = Q
		aa = r
		ab = c
		ac = e
		ad = f
		ae = 1062
		af = w
		ag = l
		ah = d
		ai = i
		aj = o
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cX {
		g = Q
		b = r
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cY
	if cY != 0 {
		g = Q
		b = r
		goto j
	}
	cZ = Q
	c0 = r
	c1 = o
	goto O
f:
	if V == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
ad:
	V = int32(uint32(dz) >> 31)
	goto f
D:
	if U == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	if S&2 != 0 {
		goto a6
	}
	dy = U
a7:
	dz = dy
	goto ad
E:
	bN = 1063
	bO = l
	bP = d
	bQ = bL
	goto C
a8:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = fT - fU
	goto D
ae:
	V = int32(uint32(dj) >> 31)
	goto f
c:
	dx = 0
	if s < dx {
		bL = dx
		goto E
	}
	V = s
	goto f
e:
	bK = 0
	q = m.Env.PyObject_RichCompare(m, b, d, bK)
	a = m.M
	if q == bK {
		bL = bK
		goto E
	}
	fO = m.G31
	if q == fO {
		goto af
	}
	fP = m.G30
	if q == fP {
		goto af
	}
	fQ = m.G5
	if q != fQ {
		goto a9
	}
af:
	fR = m.G31
	aR = base.B2i32(q == fR)
ba:
	dv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dv {
		s = aR
		goto c
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dw
	if dw != 0 {
		s = aR
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = aR
	goto c
aD:
	fh = m.G36
	if R != fh {
		goto bb
	}
	if b == d {
		e = b
		f = g
		h = j
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fi = m.G36
	if c7 != fi {
		goto bc
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S != bu {
		goto bd
	}
	T = int32(uint32(S) >> 3)
be:
	if T == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	if T == 1 {
		goto a8
	}
	dd = T << 2
	de = 8
	bw = T
	bx = b + dd + de
	by = d + dd + de
bf:
	fj = *(*int32)(unsafe.Add(a, uint32(bx)))
	fk = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = fj - fk
	if uint32(bw) < 2 {
		U = bz
		goto D
	}
	df = -4
	if bz == 0 {
		bw = bw + -1
		bx = bx + df
		by = by + df
		goto bf
	}
	U = bz
	goto D
aE:
	ff = m.G36
	if c6 != ff {
		goto e
	}
	fg = Fn9898(m, b, d)
	a = m.M
	s = fg
	goto c
bb:
	fs = m.G17
	if R != fs {
		goto bg
	}
	if b == d {
		e = b
		f = g
		h = j
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fu = m.G17
	if ft != fu {
		goto e
	}
	dj = m.Env.PyUnicode_Compare(m, b, d)
	a = m.M
	if dj != -1 {
		goto ae
	}
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto ae
	}
	bN = 1063
	bO = l
	bP = d
	bQ = 0
	goto C
bc:
	fl = m.G35
	if c7 != fl {
		goto e
	}
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bA) {
		goto bh
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_gt(H, base.F64_convert_i32_s(fm*(1-bA&3))) == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bd:
	c8 = 3
	bv = S & c8
	c9 = bu & c8
	if !(uint32(bv) <= uint32(c9)) {
		V = 1
		goto f
	}
	if !(uint32(c9) <= uint32(bv)) {
		V = 0
		goto f
	}
	da = 3
	db = int32(uint32(S) >> (uint(da) % 32))
	dc = (db - int32(uint32(bu)>>(uint(da)%32))) * (1 - bv)
	if dc != 0 {
		dz = dc
		goto ad
	}
	T = db
	goto be
bh:
	if uint64(base.I64_reinterpret_f64(H)<<1) < 18437736874454810624 {
		goto bi
	}
	if base.F64_gt(H, float64(0)) == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bi:
	dg = bA & 3
	if base.F64_ge(H, float64(0)) == 0 {
		goto bj
	}
	if 1 < uint32(dg) {
		goto b
	}
	if base.F64_lt(H, float64(1.073741824e+09)) != 0 {
		e = b
		f = g
		h = j
		goto a
	}
bk:
	bB = 0
	p = m.Env.PyObject_RichCompare(m, b, d, bB)
	a = m.M
	if p == bB {
		bL = bB
		goto E
	}
	fn = m.G31
	if p == fn {
		goto ag
	}
	fo = m.G30
	if p == fo {
		goto ag
	}
	fp = m.G5
	if p != fp {
		goto bl
	}
ag:
	fq = m.G31
	aE = base.B2i32(p == fq)
bm:
	dh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dh {
		s = aE
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = di
	if di != 0 {
		s = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = aE
	goto c
bj:
	if dg == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	if base.F64_gt(H, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bk
bl:
	fr = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aE = fr
	goto bm
bg:
	fw = m.G37
	if R != fw {
		goto bn
	}
	if b == d {
		e = b
		f = g
		h = j
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fx = m.G37
	if dk != fx {
		goto bo
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF < bC {
		goto bp
	}
	aG = bC
bq:
	if aG != 0 {
		goto br
	}
	if aF != 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bn:
	fF = m.G38
	if R != fF {
		goto e
	}
	if b == d {
		e = b
		f = g
		h = j
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fG = m.G38
	if dp != fG {
		goto bs
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL < bG {
		goto bt
	}
	aM = bG
bu:
	if aM != 0 {
		goto bv
	}
	if aL != 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bo:
	fB = m.G38
	if dk != fB {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI < bE {
		goto bw
	}
	aJ = bE
bx:
	if aJ != 0 {
		goto by
	}
	if aI != 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
br:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bD = fy - fz
	if aG < 2 {
		aH = bD
		goto ah
	}
	if bD != 0 {
		aH = bD
		goto ah
	}
	dl = 16
	fA = m.Env.Memcmp(m, b+dl, d+dl, aG)
	a = m.M
	aH = fA
ah:
	if aH != 0 {
		goto bz
	}
	dm = aF - bC
bA:
	if 0 <= dm {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bp:
	aG = aF
	goto bq
bz:
	dm = aH
	goto bA
by:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	bF = fC - fD
	if aJ < 2 {
		aK = bF
		goto ai
	}
	if bF != 0 {
		aK = bF
		goto ai
	}
	fE = m.Env.Memcmp(m, b+16, dn, aJ)
	a = m.M
	aK = fE
ai:
	if aK != 0 {
		goto bB
	}
	do = aI - bE
bC:
	if 0 <= do {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bw:
	aJ = aI
	goto bx
bB:
	do = aK
	goto bC
bs:
	fK = m.G37
	if dp != fK {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aO < bI {
		goto bD
	}
	aP = bI
bE:
	if aP != 0 {
		goto bF
	}
	if aO != 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bv:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	bH = fH - fI
	if aM < 2 {
		aN = bH
		goto aj
	}
	if bH != 0 {
		aN = bH
		goto aj
	}
	fJ = m.Env.Memcmp(m, dq, dr, aM)
	a = m.M
	aN = fJ
aj:
	if aN != 0 {
		goto bG
	}
	ds = aL - bG
bH:
	if 0 <= ds {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bt:
	aM = aL
	goto bu
bG:
	ds = aN
	goto bH
bF:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bJ = fL - fM
	if aP < 2 {
		aQ = bJ
		goto ak
	}
	if bJ != 0 {
		aQ = bJ
		goto ak
	}
	fN = m.Env.Memcmp(m, dt, d+16, aP)
	a = m.M
	aQ = fN
ak:
	if aQ != 0 {
		goto bI
	}
	du = aO - bI
bJ:
	if 0 <= du {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bD:
	aP = aO
	goto bE
bI:
	du = aQ
	goto bJ
a9:
	fS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aR = fS
	goto ba
a6:
	dy = 0 - U
	goto a7
aI:
	fY = m.G35
	if dH == fY {
		f7 = *(*float64)(unsafe.Add(a, uint32(b)+8))
		bM = base.F64_eq(f7, float64(0))
		goto R
	}
	dI = 0
	fZ = m.Env.PyObject_RichCompare(m, b, dG, int32(2))
	a = m.M
	dJ = Fn9896(m, fZ)
	a = m.M
	if dI <= dJ {
		bM = dJ
		goto R
	}
	bN = 1066
	bO = g
	bP = b
	bQ = dI
	goto C
aJ:
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		W = b
		X = g
		t = g
		Y = b
		goto k
	}
	dM = b
	dN = g
	dO = g
	dP = b
	goto ab
aX:
	dY = 98896
	goto aY
}
