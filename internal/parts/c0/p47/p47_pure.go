//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p46"
	"unsafe"
)

func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gC, b, cB, gD, bU, bV, cC, bW, cD, bX, gE, gF, cE, gG, cF, gH int32
	var cG, bY, gI, bt, gJ, gK, gL, bu, cH, cI, bv, cJ, bZ, b0, cK, gM int32
	var cL, gN, cM, al, j, cN, gO, cO, gP, b1, gQ, a2, cP, ay, gR, cQ int32
	var cR, cS, gS, gT, gU, bw, cT, cU, cV, cW, gV, gW, gX, gY, gZ, cX int32
	var T, g0, g1, b2, b3, cY, cZ, c0, c1, az, c2, a3, c3, c4, bx, c5 int32
	var c6, c7, c8, g2, g3, c9, g4, da, g5, c, b4, db, dc, g6, am, dd int32
	var g7, g8, e, de, df, dg, dh, g9, ha, hb, hc, di, dj, an, dk, dl int32
	var hd, he, hf, hg, dm, dn, do, dp, hh, b5, hi, a4, dq, dr, ds, hj int32
	var hk, hl, dt, du, dv, a5, hm, hn, O, dw, dx, ho, dy, dz, hp, hq int32
	var hr, dA, hs, dB, ht, a6, dC, dD, dE, hu, b6, hv, a7, dF, dG, dH int32
	var hw, hx, hy, b7, dI, hz, hA, aA, dJ, dK, dL, dM, dN, hB, hC, dO int32
	var hD, dP, hE, dQ, hF, hG, ao, dR, hH, hI, dS, dT, dU, dV, hJ, hK int32
	var a8, aB, dW, hL, hM, dX, dY, dZ, d0, d1, d2, d3, hN, hO, W, hP int32
	var hQ, b8, b9, d4, d5, d6, d7, a9, d8, ca, d9, f, ea, eb, cb, hR int32
	var ec, hS, ed, hT, hU, g, ba, hV, ee, hW, ef, hX, hY, h, X, hZ int32
	var eg, h0, eh, h1, h2, i, by, ei, cc, h3, h4, aC, ej, ek, el, em int32
	var aD, en, eo, ep, h5, h6, cd, bz, eq, er, ce, h7, h8, es, et, eu int32
	var k, cf, Y, h9, ia, bb, bc, ev, ew, cg, ch, ex, ey, ap, bd, bA int32
	var bB, d, ez, eA, aE, ib, ic, id, eB, ie, ig, U, ih, ii, eC, eD int32
	var aF, eE, ij, ci, bC, cj, eF, Z, eG, eH, eI, aG, aH, eJ, eK, ik int32
	var il, aI, eL, eM, im, in, io, aJ, eN, eO, ip, iq, aK, eP, eQ, R int32
	var eR, eS, ir, is, it, iu, eT, be, iv, eU, eV, eW, iw, ix, ck, eX int32
	var eY, iy, iz, eZ, iA, iB, x, cl, bf, iC, iD, P, e0, iE, iF, e1 int32
	var e2, e3, e4, iG, bD, cm, e5, S, iH, iI, iJ, e6, iK, iL, V, iM int32
	var iN, e7, e8, bE, bF, bG, bH, bI, cn, bJ, bK, bL, co, e9, aL, fa int32
	var iO, bM, cp, cq, fb, aa, bg, iP, iQ, cr, cs, fc, fd, fe, ff, ct int32
	var fg, bh, fh, y, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, cu int32
	var iR, iS, w, ft, fu, fv, fw, fx, iT, iU, bi, cv, iV, iW, aM, fy int32
	var fz, fA, fB, fC, iX, iY, aN, fD, fE, fF, fG, fH, fI, iZ, fJ, i0 int32
	var fK, i1, i2, fL, fM, ab, ac, ad, ae, af, ag, ah, ai, cw, fN, fO int32
	var bN, bO, aO, fP, z, A, aP, l, n, o, p, q, r, s, t, u int32
	var v, fQ, bP, bQ, aQ, cx, cy, cz, aj, B, C, D, E, F, G, H int32
	var Q, I, J, K, L, N, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, aq, ar, aR, as, at, au, av, aw int32
	var ax, f9, bj, aS, ak, aT, aU, aV, aW, aX, aY, aZ, a0, a1, ga, gb int32
	var gc, gd, bk, bl, bm, bn, bo, bp, bq, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, gp, gq, gr, gs, cA, gt, gu, gv, br, bR, gw, gx, bS int32
	var gy, gz, bT, gA, gB, bs int32
	var i3 int64
	var i4 float64
	_, _, _ = gL, gR, gU
	gC = m.G0
	b = gC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cB = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gD
	i3 = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i3
	if l3 == 0 {
		goto J
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bU < 0 {
		goto q
	}
	if bU == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 51012
	gR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aV
	}
	cQ = ay + 6331
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	if l2 < 1 {
		goto aX
	}
	cR = 2
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cR
	if l2 < 1 {
		goto aZ
	}
	cS = ay + 30434
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, ay+123345, b)
	a = m.M
g:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bw == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	cV = m.G1
	Fn388(m, cV+50993, 3257, cV+2422)
	a = m.M
	bs = 0
h:
	m.G0 = b + 80
	return bs
M:
	gw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gw {
		goto N
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gx
	if gx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
N:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS == 0 {
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gy {
		goto s
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gz
	if gz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
s:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bT == 0 {
		bs = br
		goto h
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gA {
		bs = br
		goto h
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gB
	if gB != 0 {
		bs = br
		goto h
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	bs = br
	goto h
O:
	gv = m.G1
	Fn388(m, gv+50993, gt, gv+2422)
	a = m.M
	br = 0
	bR = gu
	goto M
t:
	gt = 3261
	gu = cA
	goto O
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		dc = b4
		goto a1
	}
	db = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	dc = db
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	g6 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[2])))
	if am == 0 {
		goto a2
	}
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dd {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dd + 1
a3:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[3])))
	e = m.Env.PyObject_VectorcallMethod(m, g8, b+64, int32(-2147483647), am)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto P
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = df
	if df != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto Q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	if e != 0 {
		goto a4
	}
	gt = 3264
	gu = c
	goto O
u:
	g0 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g1 = m.G43
	if g0 == g1 {
		goto a5
	}
	az = 0
	c2 = b + 68
	a3 = T
	c3 = -2147483648
a6:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	bx = Fn399(m, a3, c2, c3)
	a = m.M
	if az == c4 {
		goto v
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c5 {
		goto v
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c6
	if c6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	c7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c7 {
		goto R
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = c8
	if c8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
R:
	g2 = m.G5
	if bx == 0 {
		cA = g2
		goto t
	}
	g3 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < c9 {
		c = bx
		goto i
	}
	g4 = m.G5
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = da
	if da != 0 {
		c = bx
		goto i
	}
	g5 = m.G5
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	c = bx
	goto i
a7:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto a8
	}
	gV = m.G11
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.G5
	gY = m.Env.PyErr_GivenExceptionMatches(m, cW, gW)
	a = m.M
	if gY == 0 {
		cA = gX
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	gZ = m.G5
	cX = Fn410(m, b1)
	a = m.M
	if cX == 0 {
		cA = gZ
		goto t
	}
	T = cX
	goto u
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cN + 1
a9:
	gO = m.G5
	if al != gO {
		c = al
		goto i
	}
	cO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[4])))
	b1 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[5])))
	gQ = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, gP, b1, gQ)
	a = m.M
	if a2 == 0 {
		goto a7
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cP {
		T = a2
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cP + 1
	T = a2
	goto u
J:
	switch l2 + -1 {
	case 0:
		bZ = 0
		goto S
	case 1:
		goto ba
	default:
		goto aU
	}
q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bu == 0 {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cH {
		goto g
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = cI
	if cI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto g
K:
	bX = 0
	gE = m.G1
	gF = Fn524(m, l3, l1+l2<<2, b+64, bX, b+56, l2, bU, gE+51012, bX)
	a = m.M
	if gF < bX {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cE != 0 {
		bY = cE
		goto bb
	}
	gG = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < cF {
		goto bc
	}
	gH = m.G5
	*(*int32)(unsafe.Add(a, uint32(gH))) = cF + 1
bc:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	bY = cG
bb:
	if l2 != 0 {
		al = bY
		goto j
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gI != 0 {
		al = bY
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 51012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 123923
	gJ = m.G10
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, bt+123345, b+32)
	a = m.M
	goto q
L:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cD + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	goto K
aT:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cC {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cC + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV
	goto L
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cK {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cK + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	if bZ != 0 {
		al = bZ
		goto j
	}
	gM = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < cL {
		goto bg
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = cL + 1
bg:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	al = cM
	goto j
ba:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cJ + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	bZ = bv
	goto S
aV:
	cQ = ay + 7301
	goto aW
aX:
	cR = 1
	goto aY
aZ:
	cS = ay + 123923
	goto a0
a5:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cY {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cY + 1
bi:
	cZ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cZ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cZ + 1
bj:
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto T
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c1
	if c1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	az = b3
	c2 = b + 64
	a3 = b2
	c3 = 1
	goto a6
U:
	if bl == 0 {
		goto w
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ge {
		goto w
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gf
	if gf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	if bo == 0 {
		goto x
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gg {
		goto x
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gh
	if gh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
x:
	if bp == 0 {
		goto y
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gi {
		goto y
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gj
	if gj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
y:
	if bq == 0 {
		goto z
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gk {
		goto z
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gl
	if gl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
z:
	if bn == 0 {
		goto A
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gm {
		goto A
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gn
	if gn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
A:
	if bm == 0 {
		goto B
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gp {
		goto B
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gq
	if gq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
B:
	if bk == 0 {
		goto C
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gr {
		goto C
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gs
	if gs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
C:
	br = gc
	bR = gd
	goto M
d:
	ga = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ga {
		goto V
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gb
	if gb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
V:
	gc = aY
	gd = aT
	bk = aU
	bl = aV
	bm = aW
	bn = aX
	bo = aZ
	bp = a0
	bq = a1
	goto U
W:
	aS = 0
	ak = e
	aT = c
	aU = aS
	aV = 0
	aW = aS
	aX = aS
	aY = e
	aZ = aS
	a0 = aS
	a1 = aS
	goto d
e:
	f9 = m.G1
	Fn388(m, f9+50993, aR, f9+2422)
	a = m.M
	bj = 0
	if aq == bj {
		gc = bj
		gd = ar
		bk = bj
		bl = as
		bm = at
		bn = au
		bo = av
		bp = aw
		bq = ax
		goto U
	}
	ak = aq
	aT = ar
	aU = bj
	aV = as
	aW = at
	aX = au
	aY = bj
	aZ = av
	a0 = aw
	a1 = ax
	goto d
X:
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
	aq = fZ
	ar = f0
	aR = f1
	as = f2
	at = f3
	au = f4
	av = f5
	aw = f6
	ax = f7
	goto e
c:
	fR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fR {
		goto Y
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fS
	if fS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	if B == 0 {
		goto D
	}
	fT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fT {
		goto D
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fU
	if fU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if I == 0 {
		goto E
	}
	fV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fV {
		goto E
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fW
	if fW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if N == 0 {
		aq = C
		ar = D
		aR = E
		as = F
		at = G
		au = H
		av = J
		aw = K
		ax = L
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fX {
		aq = C
		ar = D
		aR = E
		as = F
		at = G
		au = H
		av = J
		aw = K
		ax = L
		goto e
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fY
	if fY != 0 {
		aq = C
		ar = D
		aR = E
		as = F
		at = G
		au = H
		av = J
		aw = K
		ax = L
		goto e
	}
	fZ = C
	f0 = D
	f1 = E
	f2 = F
	f3 = G
	f4 = H
	f5 = J
	f6 = K
	f7 = L
	f8 = N
	goto X
F:
	aj = 0
	B = aj
	C = e
	D = c
	E = cx
	F = aj
	G = aj
	H = aj
	Q = cy
	I = aj
	J = aj
	K = aj
	L = aj
	N = cz
	goto c
k:
	aQ = 0
	ak = e
	aT = c
	aU = aQ
	aV = bP
	aW = aQ
	aX = aQ
	aY = bQ
	aZ = aQ
	a0 = aQ
	a1 = aQ
	goto d
a:
	fQ = m.G1
	Fn388(m, fQ+50993, s, fQ+2422)
	a = m.M
	ak = l
	aT = n
	aU = o
	aV = p
	aW = q
	aX = r
	aY = 0
	aZ = t
	a0 = u
	a1 = v
	goto d
b:
	aP = 0
	l = e
	n = c
	o = z
	p = aP
	q = aP
	r = aP
	s = A
	t = aP
	u = aP
	v = aP
	goto a
Z:
	z = fP
	A = 3274
	goto b
l:
	aO = 0
	ak = e
	aT = c
	aU = bN
	aV = aO
	aW = aO
	aX = aO
	aY = bO
	aZ = aO
	a0 = aO
	a1 = aO
	goto d
f:
	cw = 0
	fN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fN {
		l = e
		n = c
		o = cw
		p = ab
		q = ac
		r = ad
		s = ae
		t = af
		u = ag
		v = ah
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fO
	if fO != 0 {
		l = e
		n = c
		o = cw
		p = ab
		q = ac
		r = ad
		s = ae
		t = af
		u = ag
		v = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	l = e
	n = c
	o = cw
	p = ab
	q = ac
	r = ad
	s = ae
	t = af
	u = ag
	v = ah
	goto a
m:
	bg = m.Env.PyNumber_Negative(m, k)
	a = m.M
	if bg == 0 {
		B = cl
		C = e
		D = c
		E = bf
		F = f
		G = d
		H = k
		Q = x
		I = S
		J = g
		K = h
		L = i
		N = aa
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iQ = m.G43
	if iP == iQ {
		goto bk
	}
	ct = 0
	fg = -2147483645
	bh = x
	fh = eu
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	y = Fn399(m, bh, fh, fg)
	a = m.M
	Fn368(m, ct)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fi {
		goto aa
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fj
	if fj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	fk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fk {
		goto ab
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fl
	if fl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ab:
	fm = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fm {
		goto ac
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fn
	if fn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ac:
	fo = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fo {
		goto ad
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fp
	if fp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ad:
	if y != 0 {
		goto bm
	}
	l = e
	n = c
	o = 0
	p = f
	q = d
	r = k
	s = 3299
	t = g
	u = h
	v = i
	goto a
ae:
	if 1073741823 < cq {
		aa = bM
		goto m
	}
	fb = cq + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = fb
	if fb != 0 {
		aa = bM
		goto m
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	aa = bM
	goto m
G:
	fa = m.Env.PyObject_Str(m, aL)
	a = m.M
	if fa != 0 {
		goto bn
	}
	B = aL
	C = e
	D = c
	E = bf
	F = f
	G = d
	H = k
	Q = x
	I = S
	J = g
	K = h
	L = i
	N = 0
	goto c
af:
	if 1073741823 < cn {
		aq = bE
		ar = c
		aR = bF
		as = bG
		at = bH
		au = bI
		av = bJ
		aw = bK
		ax = bL
		goto e
	}
	e9 = cn + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = e9
	if e9 != 0 {
		aq = bE
		ar = c
		aR = bF
		as = bG
		at = bH
		au = bI
		av = bJ
		aw = bK
		ax = bL
		goto e
	}
	fZ = bE
	f0 = c
	f1 = bF
	f2 = bG
	f3 = bH
	f4 = bI
	f5 = bJ
	f6 = bK
	f7 = bL
	f8 = co
	goto X
ag:
	if dk == 0 {
		goto bo
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dl + 1
	goto W
a2:
	an = 0
	bE = an
	bF = 3264
	bG = an
	bH = an
	bI = an
	cn = dc
	bJ = an
	bK = an
	bL = an
	co = j
	goto af
a4:
	g9 = m.G31
	if e == g9 {
		goto ah
	}
	ha = m.G30
	if e == ha {
		goto ah
	}
	hb = m.G5
	if e != hb {
		goto bp
	}
ah:
	hc = m.G31
	dk = base.B2i32(e == hc)
	goto ag
bp:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if di <= dj {
		dk = dj
		goto ag
	}
	z = di
	A = 3265
	goto b
bo:
	hd = m.G31
	if j == hd {
		goto ai
	}
	he = m.G30
	if j == he {
		goto ai
	}
	hf = m.G5
	if j != hf {
		goto bq
	}
ai:
	hg = m.G31
	do = base.B2i32(j == hg)
br:
	if do != 0 {
		goto bs
	}
	dp = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[4])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[6])))
	hi = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, hh, b5, hi)
	a = m.M
	if a4 == 0 {
		goto bt
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dr {
		bP = dq
		bQ = a4
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dr + 1
	bP = dq
	bQ = a4
	goto k
bq:
	dm = 0
	dn = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if dm <= dn {
		do = dn
		goto br
	}
	z = dm
	A = 3269
	goto b
bs:
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dv {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dv + 1
bu:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	O = m.Env.PyObject_VectorcallMethod(m, hn, b+64, int32(-2147483647), a5)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	if O != 0 {
		goto bv
	}
	z = a5
	A = 3273
	goto b
bt:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto ak
	}
	hj = m.G11
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, ds, hk)
	a = m.M
	if hl != 0 {
		goto bw
	}
	z = 0
	A = 3270
	goto b
ak:
	dt = 0
	du = Fn410(m, b5)
	a = m.M
	if du != 0 {
		bN = dt
		bO = du
		goto l
	}
	z = dt
	A = 3270
	goto b
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bv:
	ho = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[8])))
	if O != dy {
		goto bx
	}
	a6 = 1
n:
	dC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dC {
		goto al
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dD
	if dD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
al:
	if a6 == 0 {
		goto by
	}
	dE = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[4])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[9])))
	hv = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, hu, b6, hv)
	a = m.M
	if a7 == 0 {
		goto bz
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dG {
		bP = dF
		bQ = a7
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dG + 1
	bP = dF
	bQ = a7
	goto k
bx:
	dz = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hp = m.G36
	if dz != hp {
		goto bA
	}
	hq = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if hq&-6 != 8 {
		a6 = 0
		goto n
	}
	ht = *(*int32)(unsafe.Add(a, uint32(O)+12))
	a6 = base.B2i32(ht == 1)
	goto n
bA:
	hr = m.G35
	if dz == hr {
		i4 = *(*float64)(unsafe.Add(a, uint32(O)+8))
		a6 = base.F64_eq(i4, float64(1))
		goto n
	}
	dA = 0
	hs = m.Env.PyObject_RichCompare(m, O, dy, int32(2))
	a = m.M
	dB = Fn423(m, hs)
	a = m.M
	if dA <= dB {
		a6 = dB
		goto n
	}
	cx = 3273
	cy = O
	cz = dA
	goto F
by:
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[10])))
	aA = Fn382(m, hA)
	a = m.M
	if aA != 0 {
		goto bB
	}
	z = a5
	A = 3277
	goto b
bz:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bC
	}
	hw = m.G11
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, dH, hx)
	a = m.M
	if hy == 0 {
		fP = a5
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	b7 = 0
	dI = Fn410(m, b6)
	a = m.M
	if dI == b7 {
		fP = b7
		goto Z
	}
	bN = b7
	bO = dI
	goto l
bB:
	dJ = 0
	dK = Fn392(m, j, aA)
	a = m.M
	if !(dJ <= dK) {
		cx = 3277
		cy = aA
		cz = dJ
		goto F
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dL {
		goto am
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dM
	if dM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
am:
	if dK == 0 {
		goto bD
	}
	dN = 0
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[11])))
	dO = Fn382(m, hC)
	a = m.M
	if dO != 0 {
		bN = dN
		bO = dO
		goto l
	}
	z = dN
	A = 3278
	goto b
bD:
	hD = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[12])))
	hE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if dQ == 0 {
		goto bE
	}
	hF = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, j, dP)
	a = m.M
	ao = hF
bF:
	if ao != 0 {
		goto bG
	}
	z = 0
	A = 3281
	goto b
bE:
	hG = m.Env.PyObject_GetAttr(m, j, dP)
	a = m.M
	ao = hG
	goto bF
bG:
	dR = 0
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[8])))
	dS = Fn546(m, ao, hI, 1)
	a = m.M
	if !(dR <= dS) {
		cx = 3281
		cy = ao
		cz = dR
		goto F
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dT {
		goto an
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dU
	if dU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	if dS == 0 {
		goto bH
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dV + 1
bI:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[13])))
	a8 = Fn382(m, hK)
	a = m.M
	if a8 != 0 {
		goto bJ
	}
	aB = 0
	ab = aB
	ac = aB
	ad = aB
	ae = 3282
	af = aB
	ag = aB
	ah = aB
	ai = c
	goto f
bH:
	d3 = 3286
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[14])))
	W = Fn382(m, hO)
	a = m.M
	if W != 0 {
		goto bK
	}
	z = 0
	A = d3
	goto b
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	dW = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dX = m.Env.PyObject_VectorcallMethod(m, hM, b+64, int32(-2147483645), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto ao
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	d0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d0 {
		goto ap
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = d1
	if d1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ap:
	d2 = 0
	if dX != 0 {
		bN = d2
		bO = dX
		goto l
	}
	z = d2
	A = 3282
	goto b
bK:
	hP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hQ = m.G43
	if hP == hQ {
		goto bL
	}
	a9 = W
	d8 = b + 68
	ca = 0
	d9 = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	f = Fn399(m, a9, d8, d9)
	a = m.M
	Fn368(m, ca)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aq:
	cb = 0
	if f == cb {
		z = cb
		A = d3
		goto b
	}
	hR = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[17])))
	hS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if ed == 0 {
		goto bN
	}
	hT = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, f, ec)
	a = m.M
	g = hT
bO:
	if g != 0 {
		goto bP
	}
	ba = 0
	l = e
	n = c
	o = cb
	p = f
	q = ba
	r = ba
	s = 3287
	t = ba
	u = ba
	v = ba
	goto a
bL:
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < d4 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = d4 + 1
bQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < d5 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = d5 + 1
bR:
	d6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	a9 = b8
	d8 = b + 64
	ca = b9
	d9 = 2
	goto bM
bN:
	hU = m.Env.PyObject_GetAttr(m, f, ec)
	a = m.M
	g = hU
	goto bO
bP:
	hV = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[18])))
	hW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if ef == 0 {
		goto bS
	}
	hX = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, f, ee)
	a = m.M
	h = hX
bT:
	if h != 0 {
		goto bU
	}
	X = 0
	B = X
	C = e
	D = c
	E = 3287
	F = f
	G = X
	H = X
	Q = g
	I = X
	J = X
	K = X
	L = X
	N = X
	goto c
bS:
	hY = m.Env.PyObject_GetAttr(m, f, ee)
	a = m.M
	h = hY
	goto bT
bU:
	hZ = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[19])))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if eh == 0 {
		goto bV
	}
	h1 = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, c, eg)
	a = m.M
	i = h1
bW:
	if i != 0 {
		goto bX
	}
	by = 0
	l = e
	n = c
	o = by
	p = f
	q = by
	r = by
	s = 3288
	t = g
	u = h
	v = by
	goto a
bV:
	h2 = m.Env.PyObject_GetAttr(m, c, eg)
	a = m.M
	i = h2
	goto bW
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ei {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ei + 1
bY:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aC = m.Env.PyObject_VectorcallMethod(m, h4, b+64, int32(-2147483647), cc)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto as
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	if aC == 0 {
		el = 0
		l = e
		n = c
		o = cc
		p = f
		q = el
		r = el
		s = 3292
		t = g
		u = h
		v = i
		goto a
	}
	em = 0
	aD = Fn394(m, i, aC, em)
	a = m.M
	if aD == 0 {
		ab = f
		ac = 0
		ad = em
		ae = 3292
		af = g
		ag = h
		ah = i
		ai = aC
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < en {
		goto at
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eo
	if eo != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
at:
	ep = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[21])))
	cd = Fn547(m, aD, h6, 2, ep)
	a = m.M
	if cd == 0 {
		bz = 0
		B = bz
		C = e
		D = c
		E = 3292
		F = f
		G = bz
		H = bz
		Q = aD
		I = bz
		J = g
		K = h
		L = i
		N = ep
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eq {
		goto au
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = er
	if er != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
au:
	ce = 3294
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[22])))
	es = Fn382(m, h8)
	a = m.M
	if es == 0 {
		et = 0
		l = e
		n = c
		o = et
		p = f
		q = et
		r = cd
		s = ce
		t = g
		u = h
		v = i
		goto a
	}
	eu = b + 64 | 4
	k = cd
	cf = 0
	Y = es
bZ:
	h9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ia = m.G43
	if h9 == ia {
		goto b0
	}
	ap = Y
	bd = 0
	bA = -2147483645
	bB = eu
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	d = Fn399(m, ap, bB, bA)
	a = m.M
	Fn368(m, bd)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ez {
		goto av
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eA
	if eA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
av:
	aE = 0
	if d != 0 {
		goto b1
	}
	l = e
	n = c
	o = aE
	p = f
	q = cf
	r = k
	s = ce
	t = g
	u = h
	v = i
	goto a
b2:
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[23])))
	x = Fn382(m, iB)
	a = m.M
	if x != 0 {
		goto b3
	}
	l = e
	n = c
	o = aE
	p = f
	q = d
	r = k
	s = 3299
	t = g
	u = h
	v = i
	goto a
b4:
	l = e
	n = c
	o = aE
	p = f
	q = d
	r = ck
	s = ce
	t = g
	u = h
	v = i
	goto a
b0:
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ev {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ev + 1
b5:
	ew = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ew {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ew + 1
b6:
	cg = 4
	ch = b + 64
	ex = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ex {
		ap = bb
		bd = bc
		bA = cg
		bB = ch
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ey
	if ey != 0 {
		ap = bb
		bd = bc
		bA = cg
		bB = ch
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ap = bb
	bd = bc
	bA = cg
	bB = ch
	goto H
b1:
	Fn368(m, cf)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ic = m.G36
	if ib != ic {
		goto b7
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if id&2 != 0 {
		goto b8
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		aF = d
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eB + 1
	aF = d
aw:
	eE = m.Env.PyObject_Str(m, aF)
	a = m.M
	if eE != 0 {
		goto b9
	}
	ab = f
	ac = d
	ad = k
	ae = 3296
	af = g
	ag = h
	ah = i
	ai = aF
	goto f
o:
	eG = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if eG == -1 {
		be = Z
		goto p
	}
	eH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eH {
		goto ax
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eI
	if eI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	aG = m.Env.PyLong_FromSsize_t(m, eG)
	a = m.M
	if aG != 0 {
		goto ca
	}
	l = e
	n = c
	o = aE
	p = f
	q = d
	r = k
	s = 3296
	t = g
	u = h
	v = i
	goto a
ay:
	if 1073741823 < ci {
		Z = bC
		goto o
	}
	eF = ci + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = eF
	if eF != 0 {
		Z = bC
		goto o
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	Z = bC
	goto o
az:
	if U != 0 {
		goto cb
	}
	l = e
	n = c
	o = aE
	p = f
	q = d
	r = k
	s = 3296
	t = g
	u = h
	v = i
	goto a
b7:
	ig = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	U = ig
	goto az
b8:
	ie = Fn596(m, d)
	a = m.M
	U = ie
	goto az
cb:
	ih = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ii = m.G17
	if ih != ii {
		aF = U
		goto aw
	}
	eC = *(*int32)(unsafe.Add(a, uint32(U)))
	if !(eC <= 1073741823) {
		Z = U
		goto o
	}
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = eD
	ci = eD
	bC = U
	cj = U
	goto ay
b9:
	ij = *(*int32)(unsafe.Add(a, uint32(aF)))
	ci = ij
	bC = eE
	cj = aF
	goto ay
aA:
	eV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eV {
		goto aB
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eW
	if eW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aB:
	if eU != 0 {
		goto b2
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[24])))
	ck = Fn547(m, k, ix, 3, 1)
	a = m.M
	if ck != 0 {
		goto cc
	}
	l = e
	n = c
	o = aE
	p = f
	q = d
	r = k
	s = 3298
	t = g
	u = h
	v = i
	goto a
p:
	iv = *(*int32)(unsafe.Add(a, uint32(be)))
	bE = e
	bF = 3296
	bG = f
	bH = d
	bI = k
	cn = iv
	bJ = g
	bK = h
	bL = i
	co = be
	goto af
ca:
	aH = Fn676(m, aG, i)
	a = m.M
	if aH == 0 {
		be = aG
		goto p
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eJ {
		goto aC
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eK
	if eK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aC:
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[8])))
	aI = Fn393(m, aH, il, 1, 0)
	a = m.M
	if aI == 0 {
		ab = f
		ac = d
		ad = k
		ae = 3296
		af = g
		ag = h
		ah = i
		ai = aH
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eL {
		goto aD
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eM
	if eM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aD:
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[25])))
	io = m.G5
	aJ = m.Env.PyNumber_Power(m, in, aI, io)
	a = m.M
	if aJ == 0 {
		be = aI
		goto p
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eN {
		goto aE
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eO
	if eO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[26])))
	aK = Fn568(m, iq, aJ, 5)
	a = m.M
	if aK == 0 {
		ab = f
		ac = d
		ad = k
		ae = 3296
		af = g
		ag = h
		ah = i
		ai = aJ
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eP {
		goto aF
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eQ
	if eQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aF:
	R = m.Env.PyNumber_Remainder(m, d, aK)
	a = m.M
	if R == 0 {
		be = aK
		goto p
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eR {
		goto aG
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eS
	if eS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aG:
	ir = m.G31
	if R == ir {
		goto aH
	}
	is = m.G30
	if R == is {
		goto aH
	}
	it = m.G5
	if R != it {
		goto cd
	}
aH:
	iu = m.G31
	eU = base.B2i32(R == iu)
	goto aA
cd:
	eT = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if 0 <= eT {
		eU = eT
		goto aA
	}
	ab = f
	ac = d
	ad = k
	ae = 3296
	af = g
	ag = h
	ah = i
	ai = R
	goto f
cc:
	eX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eX {
		goto aI
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eY
	if eY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[22])))
	eZ = Fn382(m, iz)
	a = m.M
	if eZ != 0 {
		k = ck
		cf = d
		Y = eZ
		goto bZ
	}
	goto b4
b3:
	cl = 0
	bf = 3299
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[27])))
	P = Fn613(m, d, iD)
	a = m.M
	if P == 0 {
		e0 = 0
		B = cl
		C = e
		D = c
		E = bf
		F = f
		G = d
		H = k
		Q = x
		I = e0
		J = g
		K = h
		L = i
		N = e0
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iF = m.G36
	if iE != iF {
		goto ce
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if e1 <= 1073741823 {
		goto cf
	}
	S = P
I:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iI = m.G36
	if iH != iI {
		goto cg
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if iJ&2 != 0 {
		goto ch
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e6 {
		aL = d
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e6 + 1
	aL = d
	goto G
aJ:
	if 1073741823 < cm {
		S = bD
		goto I
	}
	e5 = cm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e5
	if e5 != 0 {
		S = bD
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	S = bD
	goto I
ce:
	e3 = m.Env.PyNumber_Long(m, P)
	a = m.M
	if e3 != 0 {
		goto ci
	}
	e4 = 0
	B = P
	C = e
	D = c
	E = bf
	F = f
	G = d
	H = k
	Q = x
	I = e4
	J = g
	K = h
	L = i
	N = e4
	goto c
cf:
	e2 = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	bD = P
	cm = e2
	goto aJ
ci:
	iG = *(*int32)(unsafe.Add(a, uint32(P)))
	bD = e3
	cm = iG
	goto aJ
aK:
	if V != 0 {
		goto cj
	}
	B = cl
	C = e
	D = c
	E = bf
	F = f
	G = d
	H = k
	Q = x
	I = S
	J = g
	K = h
	L = i
	N = 0
	goto c
cg:
	iL = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	V = iL
	goto aK
ch:
	iK = Fn596(m, d)
	a = m.M
	V = iK
	goto aK
cj:
	iM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	iN = m.G17
	if iM != iN {
		aL = V
		goto G
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if !(e7 <= 1073741823) {
		aa = V
		goto m
	}
	e8 = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = e8
	bM = V
	cp = V
	cq = e8
	goto ae
bn:
	iO = *(*int32)(unsafe.Add(a, uint32(aL)))
	bM = fa
	cp = aL
	cq = iO
	goto ae
bk:
	cr = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fc {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fc + 1
ck:
	fd = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fd {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fd + 1
cl:
	fe = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fe {
		goto aL
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ff
	if ff != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	ct = cs
	fg = 4
	bh = cr
	fh = b + 64
	goto bl
bm:
	fq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fq {
		goto aM
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fr
	if fr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fs {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fs + 1
cm:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, iS, b+64, int32(-2147483647), cu)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto aN
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fu
	if fu != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	if w == 0 {
		l = y
		n = c
		o = cu
		p = f
		q = d
		r = k
		s = 3301
		t = g
		u = h
		v = i
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fv {
		goto aO
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fw
	if fw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	fx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fx {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fx + 1
cn:
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[29])))
	bi = Fn382(m, iU)
	a = m.M
	if bi == 0 {
		cv = 0
		B = cv
		C = y
		D = w
		E = 3302
		F = f
		G = d
		H = k
		Q = w
		I = cv
		J = g
		K = h
		L = i
		N = cv
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	aM = m.Env.PyObject_VectorcallMethod(m, iW, b+64, int32(-2147483646), int32(0))
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fy {
		goto aP
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fz
	if fz != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aP:
	fA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fA {
		goto aQ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fB
	if fB != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aQ:
	if aM != 0 {
		goto co
	}
	fF = 0
	fG = 3302
cp:
	l = y
	n = w
	o = fF
	p = f
	q = d
	r = k
	s = fG
	t = g
	u = h
	v = i
	goto a
cq:
	fH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fH {
		goto aR
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fI
	if fI != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	iZ = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[31])))
	i0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(i0)+76))
	if fK == 0 {
		goto cr
	}
	i1 = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, w, fJ, aM)
	a = m.M
	fL = i1
cs:
	if 0 <= fL {
		goto ct
	}
	l = aN
	n = w
	o = aM
	p = f
	q = d
	r = k
	s = 3304
	t = g
	u = h
	v = i
	goto a
co:
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fC + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	aN = m.Env.PyObject_VectorcallMethod(m, iY, b+64, int32(-2147483646), int32(0))
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fD {
		goto aS
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fE
	if fE != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aS:
	if aN != 0 {
		goto cq
	}
	fF = aM
	fG = 3303
	goto cp
cr:
	i2 = m.Env.PyObject_SetAttr(m, w, fJ, aM)
	a = m.M
	fL = i2
	goto cs
ct:
	fM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fM {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fM + 1
cv:
	ak = aN
	aT = w
	aU = aM
	aV = f
	aW = d
	aX = k
	aY = aN
	aZ = g
	a0 = h
	a1 = i
	goto d
}
func Fn3687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cb, gN, b, c, gO, gP, cc, gQ, gR, gS, gT, cd, gU, gV, ar, gW int32
	var gX, gY, gZ, ce, cf, cg, ch, ci, cj, g0, bp, g1, as, ck, cl, g2 int32
	var g3, g4, cm, e, X, g5, g6, cn, co, f, cp, g7, bq, g8, at, cq int32
	var cr, g9, ha, hb, cs, v, hc, ct, hd, cu, he, hf, g, br, cv, cw int32
	var cx, cy, hg, bs, hh, au, cz, cA, hi, hj, hk, cB, w, hl, cC, hm int32
	var cD, hn, ho, x, ba, cE, cF, cG, hp, bt, hq, av, cH, cI, hr, hs int32
	var ht, cJ, y, hu, cK, hv, cL, hw, hx, J, cM, cN, z, cO, cP, cQ int32
	var cR, hy, hz, bu, bv, cS, cT, cU, cV, A, cW, cX, k, hA, hB, hC int32
	var K, cY, aw, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, hD, bb, df, dg, bw, dh, hE, bx, hF, ax, di, dj, hG int32
	var hH, hI, dk, bc, ay, dl, dm, h, dn, hJ, by, hK, az, do, dp, hL int32
	var hM, hN, dq, E, dr, bz, hO, Y, bA, aA, ds, dt, hP, hQ, bB, bC int32
	var du, dv, dw, dx, Z, dy, dz, aB, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, bD, dJ, dK, bE, hR, aa, dL, dM, dN, dO, bF, dP, dQ, dR, hS int32
	var bG, hT, aC, dS, dT, hU, hV, hW, dU, i, ab, hX, hY, dV, dW, bd int32
	var l, dX, hZ, bH, h0, aD, dY, dZ, h1, h2, h3, d0, B, h4, d1, h5 int32
	var d2, h6, h7, F, d3, d4, d5, h8, h9, bI, bJ, d6, d7, d8, d9, G int32
	var ea, L, eb, ia, ib, ic, N, ec, aE, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, id, be, er, es, bK, bf, et, eu, ev int32
	var ie, bL, ig, aF, ew, ex, ih, ii, ij, ey, ez, eA, j, eB, ik, bM int32
	var il, aG, eC, eD, im, in, io, eE, H, eF, bN, ip, ac, eG, bO, aH int32
	var eH, eI, iq, ir, bP, bQ, eJ, eK, eL, eM, aI, ad, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, bR, eY, eZ, is, e0, ae, e1, e2, e3 int32
	var it, iu, aJ, iv, iw, ix, iy, e4, e5, e6, iz, bS, iA, aK, e7, e8 int32
	var iB, iC, iD, e9, C, iE, fa, iF, fb, iG, iH, af, fc, fd, iI, fe int32
	var ff, I, iJ, bT, fg, iK, iL, fh, bU, fi, iM, fj, bV, fk, fl, iN int32
	var bW, fm, iO, iP, fn, bX, fo, iQ, fp, bY, fq, fr, fs, ft, iR, bZ int32
	var iS, aL, fu, fv, iT, iU, iV, fw, D, iW, iX, b0, b1, fx, fy, fz int32
	var fA, aM, fB, fC, ag, fD, n, fE, fF, fG, fH, b2, fI, iY, iZ, i0 int32
	var i1, i2, i3, aN, fJ, b3, fK, fL, fM, fN, fO, fP, i4, bg, fQ, fR int32
	var b4, fS, i5, b5, i6, aO, fT, fU, i7, i8, i9, fV, o, fW, ja, b6 int32
	var jb, aP, fX, fY, jc, jd, je, fZ, ah, jf, jg, b7, b8, f0, f1, f2 int32
	var f3, aQ, f4, ai, f5, jh, f6, f7, f8, f9, ga, gb, gc, bh, gd, ge int32
	var b9, bi, bj, bk, bl, bm, gf, gg, aR, gh, bn, bo, gi, gj, gk, ca int32
	var p, q, r, s, t, u, O, P, Q, R, S, T, U, gl, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, aS, aT, aU, aV int32
	var aW, aX, aj, ak, al, am, an, ao, gB, gC, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, gD, gE, a8, V, a9, W, gF, gG, gH, gI, ap, aq int32
	var gJ, gK, d, ji, gL, jj, gM int32
	cb = 0
	gN = m.G0
	b = gN - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cb
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gO {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2:
		goto a7
	case 3:
		goto a8
	default:
		gM = cb
	}
a9:
	m.G0 = b + 32
	return gM
f:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gM = jj
	goto a9
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3450(m, l0)
	a = m.M
	goto f
a:
	ji = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ji == 0 {
		goto d
	}
	gL = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, gL+15820, d, gL+1025)
	a = m.M
	goto d
g:
	gJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gJ {
		d = ap
		goto a
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gK
	if gK != 0 {
		d = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	d = ap
	goto a
h:
	if V == 0 {
		goto n
	}
	gF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gF {
		goto n
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gG
	if gG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	if W == 0 {
		goto o
	}
	gH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gH {
		goto o
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gI
	if gI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	if a9 == 0 {
		d = a8
		goto a
	}
	ap = a8
	aq = a9
	goto g
p:
	gD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gD {
		a8 = a4
		V = a5
		a9 = a6
		W = a7
		goto h
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gE
	if gE != 0 {
		a8 = a4
		V = a5
		a9 = a6
		W = a7
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	a8 = a4
	V = a5
	a9 = a6
	W = a7
	goto h
i:
	if aY == 0 {
		a8 = aZ
		V = a0
		a9 = a1
		W = a2
		goto h
	}
	a3 = aY
	a4 = aZ
	a5 = a0
	a6 = a1
	a7 = a2
	goto p
j:
	gB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gB {
		aY = aj
		aZ = ak
		a0 = am
		a1 = an
		a2 = ao
		goto i
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gC
	if gC != 0 {
		aY = aj
		aZ = ak
		a0 = am
		a1 = an
		a2 = ao
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aY = aj
	aZ = ak
	a0 = am
	a1 = an
	a2 = ao
	goto i
k:
	if aU == 0 {
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		a2 = aX
		goto i
	}
	aj = aS
	ak = aT
	al = aU
	am = aV
	an = aW
	ao = aX
	goto j
G:
	aS = gv
	aT = gw
	aU = gx
	aV = gy
	aW = gz
	aX = gA
	goto k
H:
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
	gv = gp
	gw = gq
	gx = gr
	gy = gs
	gz = gt
	gA = gu
	goto G
e:
	gl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gl {
		gv = P
		gw = Q
		gx = R
		gy = S
		gz = T
		gA = U
		goto G
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gm
	if gm != 0 {
		aS = P
		aT = Q
		aU = R
		aV = S
		aW = T
		aX = U
		goto k
	}
	gn = O
	gp = P
	gq = Q
	gr = R
	gs = S
	gt = T
	gu = U
	goto H
b:
	O = p
	P = q
	Q = r
	R = s
	S = t
	T = 0
	U = u
	goto e
I:
	ca = 0
	p = gi
	q = ca
	r = gj
	s = gk
	t = ca
	u = ca
	goto b
l:
	gi = bn
	gj = bo
	gk = 0
	goto I
J:
	gi = e
	gj = 562
	gk = f
	goto I
K:
	gh = 0
	p = e
	q = gh
	r = 563
	s = f
	t = g
	u = gh
	goto b
L:
	p = e
	q = 0
	r = ba
	s = f
	t = g
	u = x
	goto b
M:
	gf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gf <= 1073741823 {
		goto ba
	}
	aS = bj
	aT = bk
	aU = bl
	aV = bm
	aW = 0
	aX = 0
	goto k
N:
	b9 = 0
	aj = l
	ak = 569
	al = i
	am = b9
	an = b9
	ao = b9
	goto j
O:
	bn = j
	bo = 571
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b4
	fS = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[33])))
	b5 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[38])))
	i6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, i5, b5, i6)
	a = m.M
	if aO == 0 {
		goto bb
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fT {
		o = aO
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fT + 1
	o = aO
P:
	fW = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[33])))
	b6 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[39])))
	jb = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, ja, b6, jb)
	a = m.M
	if aP == 0 {
		goto bc
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fX {
		ah = aP
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fX + 1
	ah = aP
Q:
	jf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jg = m.G43
	if jf == jg {
		goto bd
	}
	aQ = o
	f4 = b + 4
	ai = 0
	f5 = -2147483646
be:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	jh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jh
	f6 = Fn3427(m, aQ, f4, f5)
	a = m.M
	if ai == 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f7 {
		goto r
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f8
	if f8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	f9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f9 {
		goto R
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ga
	if ga != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
R:
	gb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gb {
		goto S
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gc
	if gc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
S:
	if f6 != 0 {
		goto bf
	}
	d = 583
	goto a
s:
	eB = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[33])))
	bM = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[40])))
	il = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, ik, bM, il)
	a = m.M
	if aG == 0 {
		goto bg
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eC {
		H = aG
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC + 1
	H = aG
T:
	eF = 571
	bN = 0
	ip = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = Fn3627(m, ip, bN, bN)
	a = m.M
	if ac != 0 {
		goto bh
	}
	eG = 0
	p = j
	q = eG
	r = eF
	s = bN
	t = H
	u = eG
	goto b
bi:
	ez = 568
	if G != 0 {
		bi = G
		bj = l
		bk = ez
		bl = L
		bm = F
		goto M
	}
	eA = 0
	aj = l
	ak = ez
	al = L
	am = F
	an = eA
	ao = eA
	goto j
t:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bK
	if bf == 0 {
		goto u
	}
	et = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < et {
		goto u
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eu
	if eu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
u:
	ev = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[33])))
	bL = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[38])))
	ig = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, ie, bL, ig)
	a = m.M
	if aF == 0 {
		goto bj
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ew {
		j = aF
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ew + 1
	j = aF
	goto s
m:
	dR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[33])))
	bG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[34])))
	hT = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hS, bG, hT)
	a = m.M
	if aC == 0 {
		goto bk
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		i = aC
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dS + 1
	i = aC
U:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hY = m.G17
	if hX != hY {
		goto bl
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dV {
		l = ab
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dV + 1
	l = ab
V:
	dX = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[33])))
	bH = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[35])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hZ, bH, h0)
	a = m.M
	if aD == 0 {
		goto bm
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dY {
		B = aD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dY + 1
	B = aD
W:
	h4 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[36])))
	h5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if d2 == 0 {
		goto bn
	}
	h6 = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, B, d1)
	a = m.M
	F = h6
bo:
	if F != 0 {
		goto bp
	}
	d3 = 0
	p = B
	q = l
	r = 569
	s = i
	t = d3
	u = d3
	goto b
v:
	dn = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[33])))
	by = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[40])))
	hK = *(*int32)(unsafe.Add(a, uint32(by)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hJ, by, hK)
	a = m.M
	if az == 0 {
		goto bq
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		E = az
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = do + 1
	E = az
X:
	dr = 565
	bz = 0
	hO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = Fn3627(m, hO, bz, bz)
	a = m.M
	if Y != 0 {
		goto br
	}
	a3 = E
	a4 = dr
	a5 = bz
	a6 = h
	a7 = 0
	goto p
bs:
	bc = 558
	ay = 0
	if k == ay {
		p = A
		q = z
		r = bc
		s = f
		t = g
		u = ay
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dl {
		p = A
		q = z
		r = bc
		s = f
		t = g
		u = ay
		goto b
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		p = A
		q = z
		r = bc
		s = f
		t = g
		u = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = A
	q = z
	r = bc
	s = f
	t = g
	u = ay
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bw
	dh = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[33])))
	bx = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[38])))
	hF = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bx, hF)
	a = m.M
	if ax == 0 {
		goto bt
	}
	di = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < di {
		h = ax
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = di + 1
	h = ax
	goto v
Y:
	if ci == 0 {
		goto m
	}
	cj = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[33])))
	bp = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[34])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bp, g1)
	a = m.M
	if as == 0 {
		goto bu
	}
	ck = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ck {
		e = as
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ck + 1
	e = as
Z:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g6 = m.G17
	if g5 != g6 {
		goto bv
	}
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		f = X
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cn + 1
	f = X
aa:
	cp = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[33])))
	bq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[35])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g7, bq, g8)
	a = m.M
	if at == 0 {
		goto bw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cq {
		v = at
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cq + 1
	v = at
ab:
	hc = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[36])))
	hd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if cu == 0 {
		goto bx
	}
	he = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, v, ct)
	a = m.M
	g = he
by:
	br = 0
	if g != 0 {
		goto bz
	}
	cv = 0
	O = e
	P = v
	Q = 562
	R = f
	S = cv
	T = br
	U = cv
	goto e
a8:
	if l2 != 0 {
		goto bA
	}
	d = 580
	goto a
a7:
	if l2 != 0 {
		goto bB
	}
	d = 568
	goto a
a6:
	if l2 != 0 {
		goto bC
	}
	d = 558
	goto a
a5:
	gP = m.G5
	if l2 == gP {
		goto bD
	}
	cc = 530
	if l2 == 0 {
		d = cc
		goto a
	}
	gQ = m.G1
	gR = m.G10
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetString(m, gS, gQ+78268)
	a = m.M
	d = cc
	goto a
bD:
	gT = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < cd {
		goto bE
	}
	gU = m.G5
	*(*int32)(unsafe.Add(a, uint32(gU))) = cd + 1
bE:
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gV
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gW = m.G31
	if ar == gW {
		goto ac
	}
	gX = m.G30
	if ar == gX {
		goto ac
	}
	gY = m.G5
	if ar != gY {
		goto bF
	}
ac:
	gZ = m.G31
	ci = base.B2i32(ar == gZ)
	goto Y
bF:
	ce = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if 0 <= ce {
		ci = ce
		goto Y
	}
	d = 557
	goto a
bC:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cf {
		bw = l2
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cf + 1
	bw = l2
	goto w
bB:
	cg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cg {
		bK = l2
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cg + 1
	bK = l2
	goto t
bA:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ch {
		b4 = l2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ch + 1
	b4 = l2
	goto q
bu:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto ad
	}
	g2 = m.G11
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, cl, g3)
	a = m.M
	if g4 != 0 {
		goto bG
	}
	d = 558
	goto a
ad:
	cm = Fn3440(m, bp)
	a = m.M
	if cm != 0 {
		e = cm
		goto Z
	}
	d = 558
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bv:
	co = m.Env.PyObject_Str(m, X)
	a = m.M
	if co != 0 {
		f = co
		goto aa
	}
	bn = e
	bo = 559
	goto l
bw:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bH
	}
	g9 = m.G11
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, cr, ha)
	a = m.M
	if hb == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	cs = Fn3440(m, bq)
	a = m.M
	if cs == 0 {
		goto J
	}
	v = cs
	goto ab
bx:
	hf = m.Env.PyObject_GetAttr(m, v, ct)
	a = m.M
	g = hf
	goto by
bz:
	cw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	cy = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[33])))
	bs = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[35])))
	hh = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bs, hh)
	a = m.M
	if au == 0 {
		goto bI
	}
	cz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cz {
		w = au
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cz + 1
	w = au
af:
	hl = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[41])))
	hm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if cD == 0 {
		goto bJ
	}
	hn = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, w, cC)
	a = m.M
	x = hn
bK:
	ba = 563
	if x != 0 {
		goto bL
	}
	O = e
	P = w
	Q = ba
	R = f
	S = g
	T = br
	U = 0
	goto e
bI:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bM
	}
	hi = m.G11
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, cA, hj)
	a = m.M
	if hk == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	cB = Fn3440(m, bs)
	a = m.M
	if cB == 0 {
		goto K
	}
	w = cB
	goto af
bJ:
	ho = m.Env.PyObject_GetAttr(m, w, cC)
	a = m.M
	x = ho
	goto bK
bL:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto ag
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	cG = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[33])))
	bt = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[35])))
	hq = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bt, hq)
	a = m.M
	if av == 0 {
		goto bN
	}
	cH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cH {
		y = av
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cH + 1
	y = av
ah:
	hu = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[42])))
	hv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if cL == 0 {
		goto bO
	}
	hw = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, y, cK)
	a = m.M
	J = hw
bP:
	if J == 0 {
		O = e
		P = y
		Q = ba
		R = f
		S = g
		T = br
		U = x
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		goto ai
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	z = Fn3676(m, x, J)
	a = m.M
	if z != 0 {
		goto bQ
	}
	O = e
	P = 0
	Q = ba
	R = f
	S = g
	T = J
	U = x
	goto e
bN:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bR
	}
	hr = m.G11
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, cI, hs)
	a = m.M
	if ht == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	cJ = Fn3440(m, bt)
	a = m.M
	if cJ == 0 {
		goto L
	}
	y = cJ
	goto ah
bO:
	hx = m.Env.PyObject_GetAttr(m, y, cK)
	a = m.M
	J = hx
	goto bP
bQ:
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto aj
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cQ {
		goto ak
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cR
	if cR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	hy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hz = m.G43
	if hy == hz {
		goto bS
	}
	A = e
	cW = b | 4
	cX = -2147483646
	k = 0
bT:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	hB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	hC = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[43])))
	if K == 0 {
		goto bs
	}
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cY {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cY + 1
bU:
	aw = m.Env.PyObject_Vectorcall(m, A, cW, cX, K)
	a = m.M
	if k == 0 {
		goto x
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cZ {
		goto x
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c0
	if c0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		goto al
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	if c2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		goto am
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c5 {
		goto an
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c6
	if c6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	c7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c7 {
		goto ao
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c8
	if c8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto ap
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	db = 558
	if aw == 0 {
		d = db
		goto a
	}
	dc = Fn3655(m, l0, aw, b+28)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dd {
		goto aq
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = de
	if de != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	if dc == 1 {
		goto bV
	}
	if dc != 0 {
		d = db
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bw = hD
	goto w
bS:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cS + 1
bW:
	cT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cT {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cT + 1
bX:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto ar
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	if cV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	A = bu
	cW = b
	cX = 3
	k = bv
	goto bT
bV:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bb == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < df {
		goto y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dg
	if dg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
bt:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto as
	}
	hG = m.G11
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, dj, hH)
	a = m.M
	if hI != 0 {
		goto bY
	}
	d = 565
	goto a
as:
	dk = Fn3440(m, bx)
	a = m.M
	if dk != 0 {
		h = dk
		goto v
	}
	d = 565
	goto a
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bq:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto at
	}
	hL = m.G11
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_GivenExceptionMatches(m, dp, hM)
	a = m.M
	if hN != 0 {
		goto bZ
	}
	ap = 565
	aq = h
	goto g
at:
	dq = Fn3440(m, by)
	a = m.M
	if dq != 0 {
		E = dq
		goto X
	}
	ap = 565
	aq = h
	goto g
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
br:
	bA = 0
	aA = Fn3627(m, Y, bA, bA)
	a = m.M
	if aA == 0 {
		a3 = E
		a4 = dr
		a5 = Y
		a6 = h
		a7 = bA
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
au:
	hP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hQ = m.G43
	if hP == hQ {
		goto b0
	}
	Z = 0
	dy = -2147483646
	dz = b + 4
	aB = h
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	dA = Fn3427(m, aB, dz, dy)
	a = m.M
	if Z == 0 {
		goto z
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dB {
		goto z
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC
	if dC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	dF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dF {
		goto aw
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dG
	if dG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aw:
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dH {
		goto ax
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dI
	if dI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ax:
	if dA != 0 {
		goto b2
	}
	d = 565
	goto a
b0:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < du {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = du + 1
b3:
	dv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dv {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dv + 1
b4:
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dw {
		goto ay
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dx
	if dx != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	Z = bC
	dy = 3
	dz = b
	aB = bB
	goto b1
b2:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dA
	dJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dJ {
		goto az
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = dK
	if dK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
az:
	bE = 0
	hR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = Fn3627(m, hR, bE, bE)
	a = m.M
	if aa == 0 {
		d = 566
		goto a
	}
	dL = Fn3627(m, aa, -1, 1)
	a = m.M
	if dL == 0 {
		dM = 0
		bi = aa
		bj = dM
		bk = 566
		bl = bE
		bm = dM
		goto M
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto aA
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dL
	dP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dP {
		goto m
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dQ
	if dQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto m
bk:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aB
	}
	hU = m.G11
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, dT, hV)
	a = m.M
	if hW != 0 {
		goto b5
	}
	d = 568
	goto a
aB:
	dU = Fn3440(m, bG)
	a = m.M
	if dU != 0 {
		i = dU
		goto U
	}
	d = 568
	goto a
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bl:
	dW = m.Env.PyObject_Str(m, ab)
	a = m.M
	if dW != 0 {
		l = dW
		goto V
	}
	bd = 0
	aj = bd
	ak = 569
	al = i
	am = bd
	an = bd
	ao = bd
	goto j
bm:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto b6
	}
	h1 = m.G11
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_GivenExceptionMatches(m, dZ, h2)
	a = m.M
	if h3 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	d0 = Fn3440(m, bH)
	a = m.M
	if d0 == 0 {
		goto N
	}
	B = d0
	goto W
bn:
	h7 = m.Env.PyObject_GetAttr(m, B, d1)
	a = m.M
	F = h7
	goto bo
bp:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto aC
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d5
	if d5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aC:
	h8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h9 = m.G43
	if h8 == h9 {
		goto b7
	}
	G = 0
	ea = b | 4
	L = i
	eb = -2147483646
b8:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	ib = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	ic = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[37])))
	if N == 0 {
		goto bi
	}
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ec {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ec + 1
b9:
	aE = m.Env.PyObject_Vectorcall(m, L, ea, eb, N)
	a = m.M
	if G == 0 {
		goto A
	}
	ed = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ed {
		goto A
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ee
	if ee != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto aD
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aD:
	eh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eh {
		goto aE
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ei
	if ei != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ej {
		goto aF
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ek
	if ek != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	el = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < el {
		goto aG
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = em
	if em != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aG:
	en = 568
	if aE == 0 {
		d = en
		goto a
	}
	eo = Fn3655(m, l0, aE, b+28)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ep {
		goto aH
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eq
	if eq != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aH:
	if eo == 1 {
		goto ca
	}
	if eo != 0 {
		d = en
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bK = id
	goto t
b7:
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d6 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d6 + 1
cb:
	d7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d7 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = d7 + 1
cc:
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d8 {
		goto aI
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d9
	if d9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aI:
	G = bJ
	ea = b
	L = bI
	eb = 3
	goto b8
ca:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if be == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < er {
		goto B
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = es
	if es != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
bj:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto aJ
	}
	ih = m.G11
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_GivenExceptionMatches(m, ex, ii)
	a = m.M
	if ij != 0 {
		goto cd
	}
	d = 571
	goto a
aJ:
	ey = Fn3440(m, bL)
	a = m.M
	if ey != 0 {
		j = ey
		goto s
	}
	d = 571
	goto a
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bg:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto ce
	}
	im = m.G11
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, eD, in)
	a = m.M
	if io == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	eE = Fn3440(m, bM)
	a = m.M
	if eE == 0 {
		goto O
	}
	H = eE
	goto T
bh:
	bO = 0
	aH = Fn3627(m, ac, bO, bO)
	a = m.M
	if aH == 0 {
		p = j
		q = ac
		r = eF
		s = bO
		t = H
		u = 0
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eH {
		goto aK
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eI
	if eI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	iq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ir = m.G43
	if iq == ir {
		goto cf
	}
	aI = j
	ad = 0
	eN = -2147483646
	eO = b + 4
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	eP = Fn3427(m, aI, eO, eN)
	a = m.M
	if ad == 0 {
		goto C
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eQ {
		goto C
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eR
	if eR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	eS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eS {
		goto aL
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eT
	if eT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto aM
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aM:
	eW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eW {
		goto aN
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eX
	if eX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aN:
	if eP != 0 {
		goto ch
	}
	d = 571
	goto a
cf:
	bP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eJ + 1
ci:
	eK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eK {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eK + 1
cj:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aO
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	aI = bP
	ad = bQ
	eN = 3
	eO = b
	goto cg
ch:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eP
	eY = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eY {
		goto aP
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eZ
	if eZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aP:
	is = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e0 = 0
	ae = Fn3627(m, is, e0, e0)
	a = m.M
	if ae == 0 {
		d = 572
		goto a
	}
	e1 = Fn3627(m, ae, -1, 1)
	a = m.M
	if e1 == 0 {
		ap = 572
		aq = ae
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e2 {
		goto aQ
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e3
	if e3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e1
	it = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iu = m.G5
	if it != iu {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iv = m.G31
	if aJ == iv {
		goto aR
	}
	iw = m.G30
	if aJ == iw {
		goto aR
	}
	ix = m.G5
	if aJ != ix {
		goto ck
	}
aR:
	iy = m.G31
	e5 = base.B2i32(aJ == iy)
cl:
	if e5 == 0 {
		goto c
	}
	e6 = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[33])))
	bS = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[44])))
	iA = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iz, bS, iA)
	a = m.M
	if aK == 0 {
		goto cm
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e7 {
		C = aK
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = e7 + 1
	C = aK
aS:
	iE = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[45])))
	iF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if fb == 0 {
		goto cn
	}
	iG = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, C, fa)
	a = m.M
	af = iG
co:
	if af != 0 {
		goto cp
	}
	bn = C
	bo = 575
	goto l
c:
	ft = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[33])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[46])))
	iS = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iR, bZ, iS)
	a = m.M
	if aL == 0 {
		goto cq
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fu {
		D = aL
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fu + 1
	D = aL
aT:
	iW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iX = m.G43
	if iW == iX {
		goto cr
	}
	aM = D
	fB = b + 4
	fC = -2147483648
	ag = 0
cs:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	n = Fn3427(m, aM, fB, fC)
	a = m.M
	if ag == fD {
		goto D
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fE {
		goto D
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fF
	if fF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	fG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fG {
		goto aU
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fH
	if fH != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aU:
	b2 = 580
	if n == 0 {
		d = b2
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fI {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fI + 1
ct:
	iY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iY
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	aN = m.Env.PyObject_VectorcallMethod(m, i3, b, int32(-2147483643), int32(0))
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fJ {
		goto E
	}
	b3 = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		fL = b3
		goto cu
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fK {
		goto E
	}
	fL = fK
cu:
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if aN == 0 {
		d = b2
		goto a
	}
	fN = Fn3655(m, l0, aN, b+28)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fO {
		goto aV
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fP
	if fP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aV:
	if fN == 1 {
		goto cv
	}
	if fN != 0 {
		d = b2
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	b4 = i4
	goto q
ck:
	e4 = m.Env.PyObject_IsTrue(m, aJ)
	a = m.M
	if 0 <= e4 {
		e5 = e4
		goto cl
	}
	d = 574
	goto a
cm:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto aW
	}
	iB = m.G11
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, e8, iC)
	a = m.M
	if iD != 0 {
		goto cw
	}
	d = 575
	goto a
aW:
	e9 = Fn3440(m, bS)
	a = m.M
	if e9 != 0 {
		C = e9
		goto aS
	}
	d = 575
	goto a
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
cn:
	iH = m.Env.PyObject_GetAttr(m, C, fa)
	a = m.M
	af = iH
	goto co
cp:
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto aX
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aX:
	iI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fe {
		goto aY
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ff
	if ff != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	I = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if iI != af {
		goto cx
	}
	if I != 0 {
		goto cy
	}
	d = 576
	goto a
aZ:
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	goto c
cx:
	if I != 0 {
		goto cz
	}
	d = 578
	goto a
cy:
	iJ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[48])))
	fg = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fg {
		fh = bT
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fg + 1
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[48])))
	fh = iL
cA:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = fh
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fi {
		fj = bU
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fi + 1
	iM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fj = iM
cB:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = fj
	bV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	fk = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fk {
		goto c
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fl
	if fl == 0 {
		fs = bV
		goto aZ
	}
	goto c
cz:
	iN = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[49])))
	fm = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fm {
		fn = bW
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fm + 1
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[49])))
	fn = iP
cC:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = fn
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fo = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fo {
		fp = bX
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fo + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fp = iQ
cD:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = fp
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	fq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fq {
		goto c
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = fr
	if fr != 0 {
		goto c
	}
	fs = bY
	goto aZ
cq:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto a0
	}
	iT = m.G11
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_GivenExceptionMatches(m, fv, iU)
	a = m.M
	if iV != 0 {
		goto cE
	}
	d = 580
	goto a
a0:
	fw = Fn3440(m, bZ)
	a = m.M
	if fw != 0 {
		D = fw
		goto aT
	}
	d = 580
	goto a
cE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cr:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fx + 1
cF:
	fy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fy {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fy + 1
cG:
	fz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fz {
		goto a1
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fA
	if fA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	aM = b0
	fB = b
	fC = 1
	ag = b1
	goto cs
cv:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bg == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fQ {
		goto F
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fR
	if fR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto f
bb:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto a2
	}
	i7 = m.G11
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, fU, i8)
	a = m.M
	if i9 != 0 {
		goto cH
	}
	d = 583
	goto a
a2:
	fV = Fn3440(m, b5)
	a = m.M
	if fV != 0 {
		o = fV
		goto P
	}
	d = 583
	goto a
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
a3:
	bn = o
	bo = 583
	goto l
bc:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto cI
	}
	jc = m.G11
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, fY, jd)
	a = m.M
	if je == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	fZ = Fn3440(m, b6)
	a = m.M
	if fZ == 0 {
		goto a3
	}
	ah = fZ
	goto Q
bd:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < f0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = f0 + 1
cJ:
	f1 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < f1 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = f1 + 1
cK:
	f2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f2 {
		goto a4
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f3
	if f3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a4:
	aQ = b7
	f4 = b
	ai = b8
	f5 = 3
	goto be
bf:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f6
	if bh == 0 {
		goto d
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gd {
		goto d
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ge
	if ge != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto d
ba:
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gg
	aR = 0
	if gg == aR {
		gn = bi
		gp = bj
		gq = bk
		gr = bl
		gs = bm
		gt = aR
		gu = aR
		goto H
	}
	aS = bj
	aT = bk
	aU = bl
	aV = bm
	aW = aR
	aX = aR
	goto k
}
func Fn3790(m *base.Module, l0 int32) int32 {
	a := m.M
	var fn, d, fo, bp, fp, fq, fr, bq, br, aB, aN, bs, bt, bu, bv, bw int32
	var bx, aO, fs, ft, fu, fv, aP, by, aQ, bz, fw, bA, aR, fx, bB, fy int32
	var bC, bD, bE, bF, bG, bH, bI, aS, w, al, bJ, bK, aT, fz, fA, L int32
	var aC, F, fB, fC, bL, bM, fD, bN, bO, aU, am, fE, fF, aV, aD, aW int32
	var aX, aE, aF, aY, aG, aZ, a0, fG, fH, bP, bQ, aH, fI, aI, bR, bS int32
	var fJ, bT, bU, fK, a1, bV, fL, bW, fM, bX, bY, bZ, a2, a3, fN, fO int32
	var fP, b0, an, fQ, b1, fR, b2, b3, fS, b4, fT, fU, b5, ao, b6, b7 int32
	var b8, b9, fV, fW, a4, fX, fY, fZ, ca, cb, cc, cd, ce, cf, cg, f0 int32
	var f1, f2, f3, f4, a5, f5, f6, f7, f8, a6, f9, ga, ch, gb, gc, A int32
	var a7, gd, ge, gf, gg, gh, gi, gj, gk, aJ, gl, gm, a8, ap, gn, t int32
	var aK, ci, cj, ck, B, cl, N, cm, gp, gq, gr, cn, co, O, cp, gs int32
	var gt, gu, cq, cr, P, cs, gv, gw, gx, ct, cu, Q, cv, gy, gz, gA int32
	var cw, cx, cy, cz, cA, gB, a9, gC, G, cB, gD, cC, R, cD, gE, gF int32
	var gG, cE, cF, cG, cH, cI, gH, ba, gI, H, cJ, gJ, cK, S, cL, gK int32
	var gL, gM, cM, cN, cO, cP, bb, gN, bc, gO, x, bd, cQ, cR, T, cS int32
	var U, cT, gP, gQ, gR, cU, cV, V, cW, gS, gT, gU, cX, cY, W, cZ int32
	var gV, gW, gX, c0, c1, c2, c3, aq, gY, gZ, g0, g1, be, g2, u, aL int32
	var c4, c5, c6, C, c7, X, c8, g3, g4, g5, c9, da, Y, db, g6, g7 int32
	var g8, dc, dd, Z, de, g9, ha, hb, df, dg, aa, dh, hc, hd, he, di int32
	var dj, dk, dl, bf, hf, hg, hh, I, dm, hi, dn, ab, do, hj, hk, hl int32
	var dp, dq, dr, ds, bg, hm, hn, dt, ho, J, du, hp, dv, ac, dw, hq int32
	var hr, hs, dx, dy, dz, dA, bh, ht, hu, dB, hv, K, dC, hw, dD, ad int32
	var dE, hx, hy, hz, dF, dG, dH, dI, hA, hB, D, bi, hC, hD, ae, hE int32
	var af, dJ, dK, E, dL, dM, dN, dO, dP, hF, hG, ag, hH, ah, dQ, dR int32
	var ai, dS, dT, dU, dV, dW, hI, hJ, hK, dX, dY, b, q, dZ, hL, hM int32
	var hN, d0, hO, hP, hQ, d1, hR, hS, hT, d2, hU, hV, hW, d3, hX, hY int32
	var hZ, d4, h0, h1, h2, d5, h3, h4, h5, d6, h6, h7, h8, d7, h9, ia int32
	var ib, d8, ic, id, ie, d9, ig, ih, ii, ea, ij, ik, il, eb, im, in int32
	var io, ec, ip, iq, ir, ed, is, it, iu, ee, iv, iw, ix, ef, iy, iz int32
	var iA, ar, iB, eg, iC, iD, iE, v, iF, as, iG, iH, eh, ei, iI, iJ int32
	var ej, iK, iL, iM, ek, iN, iO, at, el, em, iP, iQ, iR, en, eo, c int32
	var ep, r, eq, iS, iT, iU, er, es, iV, iW, iX, et, eu, iY, iZ, i0 int32
	var ev, ew, i1, i2, i3, ex, ey, i4, i5, i6, ez, eA, i7, i8, i9, eB int32
	var eC, ja, jb, jc, eD, eE, jd, je, jf, eF, eG, jg, jh, ji, eH, eI int32
	var jj, jk, jl, eJ, eK, jm, jn, jo, eL, eM, jp, jq, jr, eN, eO, js int32
	var jt, ju, eP, eQ, jv, jw, jx, eR, eS, jy, jz, jA, eT, au, jB, jC int32
	var jD, jE, s, jF, aj, jG, jH, eU, jI, jJ, eV, jK, jL, jM, eW, jN int32
	var jO, jP, eX, jQ, jR, av, eY, jS, jT, jU, eZ, e0, ak, e1, jV, jW int32
	var jX, e2, e3, y, z, n, o, p, h, i, j, g, e4, e5, aw, ax int32
	var ay, e6, e7, az, aA, k, l, e8, e9, fa, bj, bk, fb, fc, jY, jZ int32
	var j0, bl, bm, fd, fe, ff, fg, fh, e, f, j1, fi, j2, j3, bn, fj int32
	var aM, j4, fk, fl, j5, j6, j7, j8, j9, ka, fm, bo int32
	var kb, kc int64
	_, _, _ = fw, iF, jF
	fn = m.G0
	d = fn - 256
	m.G0 = d
	fo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[50])))
	if bp == 0 {
		goto ab
	}
	if bp != l0 {
		goto ac
	}
	bo = 0
m:
	m.G0 = d + 256
	return bo
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bq + 1
ad:
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[50]))) = l0
	aB = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[51]))) = aB
	aN = 0
	if aB != 0 {
		goto ae
	}
	e = aN
	f = 1
a:
	j1 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[50])))
	if fi == 0 {
		goto af
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[51])))
	if e^1|base.B2i32(j3 == 0) != 0 {
		aM = fi
		goto ag
	}
	bn = m.G1
	Fn3808(m, bn+27525, f, bn+1829)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[50])))
	if fj == 0 {
		goto g
	}
	aM = fj
ag:
	j4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[50]))) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fk {
		goto g
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fl
	if fl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
g:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[50])))
	if ka != 0 {
		goto ah
	}
	fm = -1
ai:
	bo = fm
	goto m
ac:
	fp = m.G1
	fq = m.G6
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.Env.PyErr_SetString(m, fr, fp+120249)
	a = m.M
	bo = -1
	goto m
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bs {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bs + 1
aj:
	bt = m.G1
	bu = m.Env.PyImport_AddModuleRef(m, bt+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[52]))) = bu
	if bu == 0 {
		e = aN
		f = 1
		goto a
	}
	bv = m.G1
	bw = m.Env.PyImport_AddModuleRef(m, bv+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[53]))) = bw
	if bw == 0 {
		e = aN
		f = 1
		goto a
	}
	bx = 0
	aO = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[50])))
	ft = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[52])))
	fu = m.Env.PyObject_SetAttrString(m, fs, aO+104650, ft)
	a = m.M
	if !(bx <= fu) {
		e = bx
		f = 1
		goto a
	}
	fv = m.G7
	aP = *(*int32)(unsafe.Add(a, uint32(fv)))
	if aP&-65536 == 51314688 {
		goto ak
	}
	by = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aP) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aP)>>(uint(by)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aQ + 27530
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aQ + 61061
	bz = d + 48
	fw = m.Env.PyOS_snprintf(m, bz, int32(200), aQ+91543, d+by)
	a = m.M
	bA = 1
	aR = 0
	fx = m.Env.PyErr_WarnEx(m, aR, bz, bA)
	a = m.M
	if fx < aR {
		e = aR
		f = bA
		goto a
	}
ak:
	bB = 0
	fy = m.G1
	bC = m.Env.PyTuple_New(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[54]))) = bC
	if bC == 0 {
		e = bB
		f = 1
		goto a
	}
	bD = 0
	bE = m.G1
	bF = m.Env.PyBytes_FromStringAndSize(m, bE+123923, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[55]))) = bF
	if bF == 0 {
		e = bD
		f = 1
		goto a
	}
	bG = 0
	bH = m.G1
	bI = m.Env.PyUnicode_FromStringAndSize(m, bH+123923, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[56]))) = bI
	if bI == 0 {
		e = bG
		f = 1
		goto a
	}
	aS = 0
	w = m.Env.PyBytes_FromStringAndSize(m, aS, int32(1305))
	a = m.M
	if w == aS {
		e = aS
		f = 1
		goto a
	}
	al = w + 16
	bJ = 0
	bK = bJ
	aT = bJ
al:
	fz = m.G1
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz+326336+aT))))
	L = bK
	aC = fA | 65280
	F = aT + 1
am:
	if aC&1 == 0 {
		goto an
	}
	fB = m.G1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB+326336+F))))
	*(*uint8)(unsafe.Add(a, uint32(al+L))) = uint8(fC)
	bL = 1
	aE = L + bL
	aF = F + bL
ao:
	if 1305 <= uint32(aE) {
		goto ap
	}
	if aC&512 == 0 {
		bK = aE
		aT = aF
		goto al
	}
	L = aE
	aC = int32(uint32(aC) >> 1)
	F = aF
	goto am
ap:
	if aF != 904 {
		goto aq
	}
	aY = 0
	aG = aY
	aZ = aY
	a0 = aY
ar:
	fG = m.G1
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG+325888+aG))))
	bP = fH & 63
	bQ = 0
	aH = m.Env.PyUnicode_DecodeUTF8(m, al+aZ, bP, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aH
	if aH == bQ {
		aI = aH
		goto n
	}
	if uint32(a0) < 21 {
		aI = aH
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aI = fI
n:
	if aI != 0 {
		goto as
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	fh = 1
at:
	e = 0
	f = fh
	goto a
an:
	bM = F + 2
	fD = m.G1
	bN = fD + 326336 + F
	bO = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	aU = bO & 255
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bN+1))))
	if bO <= -1 {
		goto au
	}
	aV = bM
	aD = am
	aW = aU
p:
	aX = aD + 3
	if aX == 0 {
		goto av
	}
	base.MemoryCopy(m, al+L, al+(L-(aW+aD))+-3, aX)
av:
	aE = aX + L
	aF = aV
	goto ao
au:
	if !(base.I32_extend8_s(am) < 0) {
		aV = bM
		aD = am & 31
		aW = am<<2&384 + aU
		goto p
	}
	fE = m.G1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE+326336+F+2))))
	aV = F + 3
	aD = fF
	aW = am<<7&16256 + aU
	goto p
q:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = ff
	f = fg
	goto a
aq:
	jY = m.G1
	jZ = m.G6
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+89834)
	a = m.M
	bl = 1
	bm = 0
	fd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fd {
		e = bm
		f = bl
		goto a
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fe
	if fe != 0 {
		e = bm
		f = bl
		goto a
	}
	ff = bm
	fg = bl
	goto q
aw:
	fK = m.G1
	a1 = al + bT
	bV = m.Env.PyBytes_FromStringAndSize(m, a1, int32(83))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[57]))) = bV
	if bV == 0 {
		goto i
	}
	fL = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, a1+83, int32(73))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[58]))) = bW
	if bW == 0 {
		goto i
	}
	fM = m.G1
	bX = m.Env.PyBytes_FromStringAndSize(m, a1+156, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[59]))) = bX
	if bX == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto r
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	a2 = 144
ax:
	a3 = 1
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN+928996+a2)))
	fP = m.Env.PyObject_Hash(m, fO)
	a = m.M
	if fP == -1 {
		fh = a3
		goto at
	}
	b0 = a2 + 4
	if b0 != 600 {
		a2 = b0
		goto ax
	}
	an = 0
	fQ = m.G1
	b1 = m.Env.PyLong_FromLong(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[60]))) = b1
	if b1 == an {
		e = an
		f = a3
		goto a
	}
	fR = m.G1
	b2 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[61]))) = b2
	if b2 == 0 {
		e = an
		f = a3
		goto a
	}
	b3 = 1
	fS = m.G1
	b4 = m.Env.PyLong_FromLong(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[62]))) = b4
	if b4 == 0 {
		e = an
		f = b3
		goto a
	}
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT != 0 {
		goto e
	}
	fU = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	b5 = 1
	ao = m.Env.PyTuple_Pack(m, b5, d)
	a = m.M
	if ao == 0 {
		goto ay
	}
	b6 = m.G1
	b7 = Fn3791(m, 0, b6+710416, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[63]))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b8 {
		a4 = b7
		goto az
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b9
	if b9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aA:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[63])))
	a4 = fW
az:
	if a4 != 0 {
		ca = a4
		goto s
	}
ay:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto aB
	}
	e = b5
	f = 1
	goto a
as:
	fJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fJ+928996+aG+144))) = aI
	bT = aZ + bP
	bU = a0 + 1
	if bU != 111 {
		aG = aG + 4
		aZ = bT
		a0 = bU
		goto ar
	}
	goto aw
i:
	bj = 1
	bk = 0
	fb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fb {
		e = bk
		f = bj
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fc
	if fc == 0 {
		ff = bk
		fg = bj
		goto q
	}
	e = bk
	f = bj
	goto a
e:
	fa = 1
	e = fa
	f = fa
	goto a
s:
	cb = m.G1
	cc = 0
	cd = Fn3791(m, ca, cb+710504, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[64]))) = cd
	if cd == cc {
		goto aC
	}
	ce = m.G1
	cf = 0
	cg = Fn3791(m, cf, ce+710524, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[65]))) = cg
	if cg != 0 {
		goto aD
	}
aC:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 != 0 {
		goto e
	}
aD:
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 != 0 {
		goto e
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 != 0 {
		goto e
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[66])))
	if f4 == 0 {
		goto aE
	}
	a5 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[50])))
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[67])))
	f7 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[68])))
	f8 = m.Env.PyObject_SetAttr(m, f5, f6, f7)
	a = m.M
	if f8 < 0 {
		goto e
	}
aE:
	a6 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a6 == 0 {
		goto e
	}
	f9 = m.G1
	ga = m.Env.PyDict_GetItemString(m, a6, f9+27530)
	a = m.M
	if ga != 0 {
		goto aF
	}
	ch = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[50])))
	gc = m.Env.PyDict_SetItemString(m, a6, ch+27530, gb)
	a = m.M
	if gc < 0 {
		goto e
	}
aF:
	A = m.G1
	a7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69]))) = a7
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70]))) = a7
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71]))) = a7
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[72]))) = A + 929572
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[73]))) = A + 929480
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[74]))) = A + 929452
	gd = Fn3792(m)
	a = m.M
	if gd < 0 {
		goto e
	}
	ge = Fn3793(m)
	a = m.M
	if ge < 0 {
		goto e
	}
	gf = Fn3794(m)
	a = m.M
	if gf < 0 {
		goto e
	}
	gg = Fn3795(m)
	a = m.M
	if gg < 0 {
		goto e
	}
	gh = Fn3796(m)
	a = m.M
	if gh < 0 {
		goto e
	}
	gi = Fn3797(m)
	a = m.M
	if gi < 0 {
		goto e
	}
	gj = Fn3798(m)
	a = m.M
	if gj < 0 {
		goto e
	}
	gk = Fn3799(m)
	a = m.M
	if gk < 0 {
		goto e
	}
	aJ = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gl
	kb = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = kb
	gm = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = gm
	a8 = 0
	ap = 1
	gn = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[78])))
	t = Fn3800(m, gn, d+48, 4, a8, a8)
	a = m.M
	if t != 0 {
		goto aG
	}
	e = ap
	f = 3
	goto a
aB:
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[63])))
	ca = fZ
	goto s
aG:
	aK = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[77])))
	cj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[79])))
	ck = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[76])))
	B = 3
	cl = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[75])))
	N = Fn3801(m, t, cl)
	a = m.M
	if N == 0 {
		n = B
		o = a8
		p = t
		goto c
	}
	cm = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[51])))
	gr = m.Env.PyDict_SetItem(m, gq, cl, N)
	a = m.M
	if gr < cm {
		h = B
		i = N
		j = cm
		g = t
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	O = Fn3801(m, t, ck)
	a = m.M
	if O == 0 {
		y = B
		z = t
		goto f
	}
	cp = 0
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[51])))
	gu = m.Env.PyDict_SetItem(m, gt, ck, O)
	a = m.M
	if gu < cp {
		h = B
		i = O
		j = cp
		g = t
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cq {
		goto u
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
u:
	P = Fn3801(m, t, cj)
	a = m.M
	if P == 0 {
		y = B
		z = t
		goto f
	}
	cs = 0
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[51])))
	gx = m.Env.PyDict_SetItem(m, gw, cj, P)
	a = m.M
	if gx < cs {
		h = B
		i = P
		j = cs
		g = t
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	Q = Fn3801(m, t, ci)
	a = m.M
	if Q == 0 {
		y = B
		z = t
		goto f
	}
	cv = 0
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[51])))
	gA = m.Env.PyDict_SetItem(m, gz, ci, Q)
	a = m.M
	if gA < cv {
		h = B
		i = Q
		j = cv
		g = t
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	cy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	cA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gB
	a9 = 0
	gC = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[81])))
	G = Fn3800(m, gC, d+48, 1, a9, a9)
	a = m.M
	if G != 0 {
		goto aH
	}
	e = 1
	f = 4
	goto a
d:
	e8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e8 {
		e = ap
		f = k
		goto a
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e9
	if e9 != 0 {
		e = ap
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = ap
	f = k
	goto a
h:
	if aA == 0 {
		e = ap
		f = az
		goto a
	}
	k = az
	l = aA
	goto d
j:
	e6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e6 {
		az = aw
		aA = ay
		goto h
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e7
	if e7 != 0 {
		az = aw
		aA = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	az = aw
	aA = ay
	goto h
b:
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e4 {
		goto y
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e5
	if e5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if i == 0 {
		az = h
		aA = j
		goto h
	}
	aw = h
	ax = i
	ay = j
	goto j
c:
	h = n
	i = 0
	j = o
	g = p
	goto b
f:
	n = y
	o = 0
	p = z
	goto c
aH:
	cB = 4
	gD = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[80])))
	R = Fn3801(m, G, cC)
	a = m.M
	if R == 0 {
		n = cB
		o = a9
		p = G
		goto c
	}
	cD = 0
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[51])))
	gG = m.Env.PyDict_SetItem(m, gF, cC, R)
	a = m.M
	if gG < cD {
		h = cB
		i = R
		j = cD
		g = G
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	cG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cG {
		goto A
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cH
	if cH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	cI = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gH
	ba = 0
	gI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[83])))
	H = Fn3800(m, gI, d+48, 1, ba, ba)
	a = m.M
	if H == 0 {
		e = 1
		f = 5
		goto a
	}
	cJ = 5
	gJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[82])))
	S = Fn3801(m, H, cK)
	a = m.M
	if S == 0 {
		n = cJ
		o = ba
		p = H
		goto c
	}
	cL = 0
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[51])))
	gM = m.Env.PyDict_SetItem(m, gL, cK, S)
	a = m.M
	if gM < cL {
		h = cJ
		i = S
		j = cL
		g = H
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	cO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cO {
		goto C
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cP
	if cP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	bb = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gN
	kc = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = kc
	bc = 0
	gO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[86])))
	x = Fn3800(m, gO, d+48, 3, bc, bc)
	a = m.M
	if x == 0 {
		e = 1
		f = 6
		goto a
	}
	bd = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[87])))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[85])))
	T = 6
	cS = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[84])))
	U = Fn3801(m, x, cS)
	a = m.M
	if U == 0 {
		n = T
		o = bc
		p = x
		goto c
	}
	cT = 0
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[51])))
	gR = m.Env.PyDict_SetItem(m, gQ, cS, U)
	a = m.M
	if gR < cT {
		h = T
		i = U
		j = cT
		g = x
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cU {
		goto D
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cV
	if cV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	V = Fn3801(m, x, cR)
	a = m.M
	if V == 0 {
		y = T
		z = x
		goto f
	}
	cW = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[51])))
	gU = m.Env.PyDict_SetItem(m, gT, cR, V)
	a = m.M
	if gU < cW {
		h = T
		i = V
		j = cW
		g = x
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cX {
		goto E
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cY
	if cY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	W = Fn3801(m, x, cQ)
	a = m.M
	if W == 0 {
		y = T
		z = x
		goto f
	}
	cZ = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[51])))
	gX = m.Env.PyDict_SetItem(m, gW, cQ, W)
	a = m.M
	if gX < cZ {
		h = T
		i = W
		j = cZ
		g = x
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c0 {
		goto F
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c2 {
		goto G
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c3
	if c3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	aq = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = g1
	be = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[92])))
	u = Fn3800(m, g2, d+48, 4, be, be)
	a = m.M
	if u == 0 {
		e = 1
		f = 7
		goto a
	}
	aL = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[91])))
	c5 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[90])))
	c6 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[89])))
	C = 7
	c7 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[88])))
	X = Fn3801(m, u, c7)
	a = m.M
	if X == 0 {
		n = C
		o = be
		p = u
		goto c
	}
	c8 = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[51])))
	g5 = m.Env.PyDict_SetItem(m, g4, c7, X)
	a = m.M
	if g5 < c8 {
		h = C
		i = X
		j = c8
		g = u
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c9 {
		goto H
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = da
	if da != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	Y = Fn3801(m, u, c6)
	a = m.M
	if Y == 0 {
		y = C
		z = u
		goto f
	}
	db = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[51])))
	g8 = m.Env.PyDict_SetItem(m, g7, c6, Y)
	a = m.M
	if g8 < db {
		h = C
		i = Y
		j = db
		g = u
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dc {
		goto I
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dd
	if dd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	Z = Fn3801(m, u, c5)
	a = m.M
	if Z == 0 {
		y = C
		z = u
		goto f
	}
	de = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[51])))
	hb = m.Env.PyDict_SetItem(m, ha, c5, Z)
	a = m.M
	if hb < de {
		h = C
		i = Z
		j = de
		g = u
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < df {
		goto J
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dg
	if dg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	aa = Fn3801(m, u, c4)
	a = m.M
	if aa == 0 {
		y = C
		z = u
		goto f
	}
	dh = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[51])))
	he = m.Env.PyDict_SetItem(m, hd, c4, aa)
	a = m.M
	if he < dh {
		h = C
		i = aa
		j = dh
		g = u
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < di {
		goto K
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dj
	if dj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto L
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	bf = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[94])))
	hh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[95])))
	I = Fn3800(m, hg, d+48, 1, hh, 2)
	a = m.M
	if I == 0 {
		e = 1
		f = 9
		goto a
	}
	dm = 9
	hi = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[93])))
	ab = Fn3801(m, I, dn)
	a = m.M
	if ab == 0 {
		y = dm
		z = I
		goto f
	}
	do = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[51])))
	hl = m.Env.PyDict_SetItem(m, hk, dn, ab)
	a = m.M
	if hl < do {
		h = dm
		i = ab
		j = do
		g = I
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dp {
		goto M
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dq
	if dq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
M:
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dr {
		goto N
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ds
	if ds != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bg = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[97])))
	dt = 1
	ho = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[98])))
	J = Fn3800(m, hn, d+48, dt, ho, dt)
	a = m.M
	if J == 0 {
		e = 1
		f = 10
		goto a
	}
	du = 10
	hp = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[96])))
	ac = Fn3801(m, J, dv)
	a = m.M
	if ac == 0 {
		y = du
		z = J
		goto f
	}
	dw = 0
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[51])))
	hs = m.Env.PyDict_SetItem(m, hr, dv, ac)
	a = m.M
	if hs < dw {
		h = du
		i = ac
		j = dw
		g = J
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dx {
		goto O
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dy
	if dy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	dz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dz {
		goto P
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dA
	if dA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	bh = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[100])))
	dB = 1
	hv = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[101])))
	K = Fn3800(m, hu, d+48, dB, hv, dB)
	a = m.M
	if K == 0 {
		e = 1
		f = 11
		goto a
	}
	dC = 11
	hw = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[99])))
	ad = Fn3801(m, K, dD)
	a = m.M
	if ad == 0 {
		y = dC
		z = K
		goto f
	}
	dE = 0
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[51])))
	hz = m.Env.PyDict_SetItem(m, hy, dD, ad)
	a = m.M
	if hz < dE {
		h = dC
		i = ad
		j = dE
		g = K
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	dH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dH {
		goto R
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dI
	if dI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	hA = m.G37
	hB = m.G17
	D = m.Env.PyNumber_Or(m, hB, hA)
	a = m.M
	if D == 0 {
		e = 1
		f = 13
		goto a
	}
	bi = 13
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[82])))
	ae = Fn3802(m, hD)
	a = m.M
	if ae == 0 {
		y = bi
		z = D
		goto f
	}
	hE = m.G17
	af = Fn3803(m, ae, hE)
	a = m.M
	if af == 0 {
		h = bi
		i = ae
		j = 0
		g = D
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dJ {
		goto S
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dK
	if dK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	E = Fn3804(m, D, af)
	a = m.M
	if E == 0 {
		n = bi
		o = af
		p = D
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dL {
		goto T
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dM
	if dM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	dN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dN {
		goto U
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dO
	if dO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	dP = 13
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[82])))
	ag = Fn3802(m, hG)
	a = m.M
	if ag == 0 {
		aw = dP
		ax = E
		ay = 0
		goto j
	}
	hH = m.G37
	ah = Fn3803(m, ag, hH)
	a = m.M
	if ah == 0 {
		aw = dP
		ax = E
		ay = ag
		goto j
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dQ {
		goto V
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dR
	if dR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
V:
	ai = Fn3804(m, E, ah)
	a = m.M
	if ai == 0 {
		h = 13
		i = E
		j = 0
		g = ah
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dS {
		goto W
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dT
	if dT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto X
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	dW = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[51])))
	hJ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[102])))
	hK = m.Env.PyDict_SetItem(m, hI, hJ, ai)
	a = m.M
	if !(0 <= hK) {
		k = 13
		l = ai
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dX {
		goto Y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dY
	if dY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	b = m.Env.X_PyDict_NewPresized(m, int32(17))
	a = m.M
	if b == 0 {
		e = 1
		f = 16
		goto a
	}
	q = 16
	dZ = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[103])))
	hM = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[104])))
	hN = m.Env.PyDict_SetItem(m, b, hL, hM)
	a = m.M
	if hN < 0 {
		k = q
		l = b
		goto d
	}
	d0 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[105])))
	hP = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[106])))
	hQ = m.Env.PyDict_SetItem(m, b, hO, hP)
	a = m.M
	if hQ < 0 {
		k = q
		l = b
		goto d
	}
	d1 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[107])))
	hS = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[108])))
	hT = m.Env.PyDict_SetItem(m, b, hR, hS)
	a = m.M
	if hT < 0 {
		k = q
		l = b
		goto d
	}
	d2 = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[109])))
	hV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[108])))
	hW = m.Env.PyDict_SetItem(m, b, hU, hV)
	a = m.M
	if hW < 0 {
		k = q
		l = b
		goto d
	}
	d3 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[110])))
	hY = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[108])))
	hZ = m.Env.PyDict_SetItem(m, b, hX, hY)
	a = m.M
	if hZ < 0 {
		k = q
		l = b
		goto d
	}
	d4 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[111])))
	h1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[112])))
	h2 = m.Env.PyDict_SetItem(m, b, h0, h1)
	a = m.M
	if h2 < 0 {
		k = q
		l = b
		goto d
	}
	d5 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[113])))
	h4 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[114])))
	h5 = m.Env.PyDict_SetItem(m, b, h3, h4)
	a = m.M
	if h5 < 0 {
		k = q
		l = b
		goto d
	}
	d6 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[115])))
	h7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[116])))
	h8 = m.Env.PyDict_SetItem(m, b, h6, h7)
	a = m.M
	if h8 < 0 {
		k = q
		l = b
		goto d
	}
	d7 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[117])))
	ia = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[89])))
	ib = m.Env.PyDict_SetItem(m, b, h9, ia)
	a = m.M
	if ib < 0 {
		k = q
		l = b
		goto d
	}
	d8 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[118])))
	id = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[119])))
	ie = m.Env.PyDict_SetItem(m, b, ic, id)
	a = m.M
	if ie < 0 {
		k = q
		l = b
		goto d
	}
	d9 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[120])))
	ih = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[112])))
	ii = m.Env.PyDict_SetItem(m, b, ig, ih)
	a = m.M
	if ii < 0 {
		k = q
		l = b
		goto d
	}
	ea = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[121])))
	ik = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[122])))
	il = m.Env.PyDict_SetItem(m, b, ij, ik)
	a = m.M
	if il < 0 {
		k = q
		l = b
		goto d
	}
	eb = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[123])))
	in = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[124])))
	io = m.Env.PyDict_SetItem(m, b, im, in)
	a = m.M
	if io < 0 {
		k = q
		l = b
		goto d
	}
	ec = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[125])))
	iq = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[124])))
	ir = m.Env.PyDict_SetItem(m, b, ip, iq)
	a = m.M
	if ir < 0 {
		k = q
		l = b
		goto d
	}
	ed = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[126])))
	it = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[127])))
	iu = m.Env.PyDict_SetItem(m, b, is, it)
	a = m.M
	if iu < 0 {
		k = q
		l = b
		goto d
	}
	ee = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[128])))
	iw = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[119])))
	ix = m.Env.PyDict_SetItem(m, b, iv, iw)
	a = m.M
	if ix < 0 {
		k = q
		l = b
		goto d
	}
	ef = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[129])))
	iz = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[130])))
	iA = m.Env.PyDict_SetItem(m, b, iy, iz)
	a = m.M
	if iA < 0 {
		k = q
		l = b
		goto d
	}
	ar = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[131])))
	eg = 0
	iC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[132])))
	iD = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[51])))
	iE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[133])))
	v = Fn3805(m, ar+710384, iB, eg, iC, iD, iE)
	a = m.M
	if v == eg {
		k = q
		l = b
		goto d
	}
	iF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	as = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[134])))
	eh = m.Env.PyObject_CallObject(m, iH, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = eh
	ei = 16
	if eh == as {
		h = ei
		i = as
		j = b
		g = v
		goto b
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[84])))
	ej = Fn3802(m, iJ)
	a = m.M
	if ej == 0 {
		h = 21
		i = as
		j = b
		g = v
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(iK)+8)) = ej
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[84])))
	ek = Fn3802(m, iM)
	a = m.M
	if ek == 0 {
		h = 22
		i = as
		j = b
		g = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = b
	iN = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(iN)+12)) = ek
	iO = m.G2
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = iO + 2291
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 1
	if at == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	el = 0
	em = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[51])))
	iQ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[131])))
	iR = m.Env.PyDict_SetItem(m, iP, iQ, v)
	a = m.M
	if iR < el {
		n = ei
		o = el
		p = v
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < en {
		goto Z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eo
	if eo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	c = m.Env.X_PyDict_NewPresized(m, int32(15))
	a = m.M
	if c == 0 {
		e = 1
		f = 122
		goto a
	}
	ep = 0
	r = 122
	eq = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[103])))
	iT = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[104])))
	iU = m.Env.PyDict_SetItem(m, c, iS, iT)
	a = m.M
	if iU < ep {
		n = r
		o = ep
		p = c
		goto c
	}
	er = 0
	es = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[107])))
	iW = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[108])))
	iX = m.Env.PyDict_SetItem(m, c, iV, iW)
	a = m.M
	if iX < er {
		n = r
		o = er
		p = c
		goto c
	}
	et = 0
	eu = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[109])))
	iZ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[108])))
	i0 = m.Env.PyDict_SetItem(m, c, iY, iZ)
	a = m.M
	if i0 < et {
		n = r
		o = et
		p = c
		goto c
	}
	ev = 0
	ew = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[110])))
	i2 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[108])))
	i3 = m.Env.PyDict_SetItem(m, c, i1, i2)
	a = m.M
	if i3 < ev {
		n = r
		o = ev
		p = c
		goto c
	}
	ex = 0
	ey = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[113])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[114])))
	i6 = m.Env.PyDict_SetItem(m, c, i4, i5)
	a = m.M
	if i6 < ex {
		n = r
		o = ex
		p = c
		goto c
	}
	ez = 0
	eA = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[115])))
	i8 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[116])))
	i9 = m.Env.PyDict_SetItem(m, c, i7, i8)
	a = m.M
	if i9 < ez {
		n = r
		o = ez
		p = c
		goto c
	}
	eB = 0
	eC = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[117])))
	jb = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[89])))
	jc = m.Env.PyDict_SetItem(m, c, ja, jb)
	a = m.M
	if jc < eB {
		n = r
		o = eB
		p = c
		goto c
	}
	eD = 0
	eE = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[118])))
	je = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[119])))
	jf = m.Env.PyDict_SetItem(m, c, jd, je)
	a = m.M
	if jf < eD {
		n = r
		o = eD
		p = c
		goto c
	}
	eF = 0
	eG = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[120])))
	jh = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[112])))
	ji = m.Env.PyDict_SetItem(m, c, jg, jh)
	a = m.M
	if ji < eF {
		n = r
		o = eF
		p = c
		goto c
	}
	eH = 0
	eI = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[121])))
	jk = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[122])))
	jl = m.Env.PyDict_SetItem(m, c, jj, jk)
	a = m.M
	if jl < eH {
		n = r
		o = eH
		p = c
		goto c
	}
	eJ = 0
	eK = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[123])))
	jn = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[124])))
	jo = m.Env.PyDict_SetItem(m, c, jm, jn)
	a = m.M
	if jo < eJ {
		n = r
		o = eJ
		p = c
		goto c
	}
	eL = 0
	eM = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[125])))
	jq = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[124])))
	jr = m.Env.PyDict_SetItem(m, c, jp, jq)
	a = m.M
	if jr < eL {
		n = r
		o = eL
		p = c
		goto c
	}
	eN = 0
	eO = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[126])))
	jt = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[127])))
	ju = m.Env.PyDict_SetItem(m, c, js, jt)
	a = m.M
	if ju < eN {
		n = r
		o = eN
		p = c
		goto c
	}
	eP = 0
	eQ = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[128])))
	jw = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[119])))
	jx = m.Env.PyDict_SetItem(m, c, jv, jw)
	a = m.M
	if jx < eP {
		n = r
		o = eP
		p = c
		goto c
	}
	eR = 0
	eS = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[129])))
	jz = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[93])))
	jA = m.Env.PyDict_SetItem(m, c, jy, jz)
	a = m.M
	if jA < eR {
		n = r
		o = eR
		p = c
		goto c
	}
	eT = 0
	au = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[135])))
	jC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[132])))
	jD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[51])))
	jE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[136])))
	s = Fn3805(m, au+710400, jB, eT, jC, jD, jE)
	a = m.M
	if s == 0 {
		h = r
		i = eT
		j = 0
		g = c
		goto b
	}
	jF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	aj = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[137])))
	eU = m.Env.PyObject_CallObject(m, jH, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = eU
	if eU == aj {
		h = r
		i = aj
		j = s
		g = c
		goto b
	}
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[84])))
	eV = Fn3802(m, jJ)
	a = m.M
	if eV == 0 {
		h = 125
		i = aj
		j = s
		g = c
		goto b
	}
	jK = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(jK)+8)) = eV
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[84])))
	eW = Fn3802(m, jM)
	a = m.M
	if eW == 0 {
		h = 126
		i = aj
		j = s
		g = c
		goto b
	}
	jN = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(jN)+12)) = eW
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[84])))
	eX = Fn3802(m, jP)
	a = m.M
	if eX == 0 {
		h = 127
		i = aj
		j = s
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = c
	jQ = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(jQ)+16)) = eX
	jR = m.G2
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = jR + 2292
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
	if av == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	eY = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[51])))
	jT = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[135])))
	jU = m.Env.PyDict_SetItem(m, jS, jT, s)
	a = m.M
	if !(0 <= jU) {
		k = 122
		l = s
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eZ {
		goto aa
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e0
	if e0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		goto e
	}
	e1 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[51])))
	jW = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[138])))
	jX = m.Env.PyDict_SetItem(m, jV, jW, ak)
	a = m.M
	if !(0 <= jX) {
		k = 1
		l = ak
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e2 {
		goto g
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e3
	if e3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto g
af:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 != 0 {
		goto g
	}
	j6 = m.G1
	j7 = m.G3
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	m.Env.PyErr_SetString(m, j8, j6+27525)
	a = m.M
	goto g
ah:
	fm = 0
	goto ai
}
func Fn7151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, fE, b, c, fF, fG, a5, b9, fH, fI, fJ, a6, a7, a8, fK, fL int32
	var fM, fN, aj, a9, ca, cb, cc, ba, bb, Z, fO, fP, aa, cd, ce, aL int32
	var fQ, fR, ab, cf, cg, ch, aM, ci, cj, fS, fT, ck, fU, fV, fW, cl int32
	var bc, fX, fY, fZ, f0, cm, cn, f1, bd, co, cp, cq, cr, cs, f2, f3 int32
	var ct, f4, cu, cv, cw, f5, be, cx, f6, f7, cy, f8, bf, cz, f9, ga int32
	var cA, gb, bg, cB, gc, gd, cC, t, cD, aN, cE, ge, gf, gg, cF, cG int32
	var gh, gi, gj, cH, cI, gk, gl, gm, bh, ak, gn, gp, gq, gr, aO, al int32
	var gs, z, am, gt, gu, gv, gw, bi, cJ, gx, gy, gz, L, cK, gA, bj int32
	var cL, cM, bk, gB, N, an, gC, gD, gE, cN, cO, cP, gF, O, cQ, gG int32
	var bl, cR, cS, bm, gH, P, ao, gI, gJ, gK, gL, bn, cT, gM, gN, gO int32
	var Q, cU, gP, bo, cV, cW, cX, aP, bp, gQ, gR, cY, ap, gS, gT, gU int32
	var ac, cZ, aQ, c0, c1, aR, gV, c2, gW, A, bq, c3, gX, B, c4, c5 int32
	var c6, gY, c7, c8, c9, da, br, aS, db, C, dc, dd, aq, bs, de, df int32
	var dg, dh, gZ, bt, g0, ar, di, dj, g1, g2, g3, dk, bu, D, g4, g5 int32
	var aT, aU, dl, dm, dn, do, as, dp, ad, dq, g6, bv, dr, ds, dt, du int32
	var dv, g7, bw, dw, g8, g9, dx, dy, dz, dA, dB, dC, bx, dD, dE, dF int32
	var E, ha, R, hb, dG, hc, at, by, dH, bz, dI, dJ, dK, dL, au, dM int32
	var bA, bB, bC, hd, he, bD, dN, hf, hg, hh, hi, bE, dO, hj, aV, bF int32
	var hk, hl, dP, o, hm, v, bG, hn, dQ, dR, ho, dS, dT, hp, hq, hr int32
	var dU, hs, dV, dW, ht, hu, dX, hv, hw, hx, dY, dZ, hy, d0, hz, d1 int32
	var hA, d2, hB, hC, hD, hE, hF, hG, hH, hI, hJ, d3, hK, hL, av, d4 int32
	var aW, d5, hM, bH, S, hN, d6, bI, d7, bJ, d8, hO, T, U, V, d9 int32
	var hP, bK, hQ, aw, ea, eb, hR, hS, hT, ec, ax, ed, hU, ae, ee, ef int32
	var eg, eh, ei, ej, hV, aX, ek, el, hW, bL, hX, hY, w, em, hZ, h0 int32
	var af, ay, en, eo, bM, bN, ep, eq, az, aY, W, aZ, er, ag, es, et int32
	var bO, eu, ev, ew, ex, bP, ey, ez, h1, h2, s, h3, u, eA, eB, h4 int32
	var eC, eD, h5, h6, h7, eE, h8, eF, a0, eG, eH, h9, ia, ib, bQ, bR int32
	var eI, eJ, bS, eK, ic, eL, id, F, eM, ie, ig, ah, bT, eN, eO, eP int32
	var ih, ii, ij, ik, il, im, in, io, eQ, eR, ip, X, bU, bV, eS, eT int32
	var eU, eV, iq, p, q, r, aA, ir, is, it, iu, eW, iv, iw, bW, ix int32
	var iy, G, iz, iA, bX, bY, eX, eY, eZ, e0, e1, aB, e2, bZ, aC, e3 int32
	var e4, e5, e6, e7, b0, b1, e8, e9, iB, iC, iD, aD, aE, aF, aG, H int32
	var aH, I, J, fa, fb, iE, fc, fd, b2, fe, ff, b3, fg, fh, b4, fi int32
	var fj, fk, a1, fl, fm, fn, fo, fp, fq, fr, e, f, d, g, h, a2 int32
	var fs, ft, j, k, i, l, n, a3, fu, fv, fw, fx, ai, aI, Y, aJ int32
	var a4, fy, fz, iF, fA, x, K, aK, iG, b5, b6 int32
	var b7, iH, iI, fB, fC int64
	var fD, b8, iJ, iK, iL float64
	_ = hJ
	y = 0
	fE = m.G0
	b = fE - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fF {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	default:
		b5 = b
		b6 = y
	}
J:
	m.G0 = b5 + 48
	return b6
k:
	iG = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	b5 = aK
	b6 = iG
	goto J
c:
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = -1
	Fn6845(m, x)
	a = m.M
	aK = K
	goto k
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	if a4 == 0 {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fy {
		goto o
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fz
	if fz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
o:
	iF = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	if iF == 0 {
		x = ai
		K = Y
		goto c
	}
	Fn7095(m, 1)
	a = m.M
	fA = m.G1
	Fn6832(m, fA+84099, aJ, fA+1506)
	a = m.M
	x = ai
	K = Y
	goto c
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if a3 == 0 {
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fu {
		goto p
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fv
	if fv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
p:
	if l == 0 {
		ai = j
		aI = k
		Y = i
		aJ = n
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fw {
		ai = j
		aI = k
		Y = i
		aJ = n
		goto e
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fx
	if fx != 0 {
		ai = j
		aI = k
		Y = i
		aJ = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ai = j
	aI = k
	Y = i
	aJ = n
	goto e
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if a2 == 0 {
		j = e
		k = f
		i = d
		l = g
		n = h
		goto b
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fs {
		j = e
		k = f
		i = d
		l = g
		n = h
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ft
	if ft != 0 {
		j = e
		k = f
		i = d
		l = g
		n = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	j = e
	k = f
	i = d
	l = g
	n = h
	goto b
f:
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		goto aL
	}
	iE = m.G5
	*(*int32)(unsafe.Add(a, uint32(iE))) = fb + 1
aL:
	if H == 0 {
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		goto q
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fe = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fe {
		goto K
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ff
	if ff != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fg = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fg {
		goto L
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fh
	if fh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fi = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fi {
		goto M
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = fj
	if fj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
M:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = aH
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fl
	if a1 == fl {
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fm {
		goto r
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fn
	if fn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	if I == 0 {
		goto s
	}
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto s
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if J == 0 {
		x = l0
		K = b
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fq {
		x = l0
		K = b
		goto c
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fr
	if fr != 0 {
		x = l0
		K = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	x = l0
	K = b
	goto c
g:
	Fn7099(m, l1, aF, aE, aG)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = aD
	goto a
h:
	aA = 0
	Fn6787(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	Fn6787(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	ir = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn6787(m, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	is = m.G63
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = Fn7093(m, l1, it)
	a = m.M
	if iu != 0 {
		goto aM
	}
	aD = 451
	aE = p
	aF = q
	aG = r
	goto g
i:
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < eV {
		x = l0
		K = b
		goto c
	}
	iq = m.G5
	*(*int32)(unsafe.Add(a, uint32(iq))) = eV + 1
	x = l0
	K = b
	goto c
N:
	dC = l2
	bx = dy
	dD = dz
	dE = dA
	dF = dB
O:
	switch bx {
	case 0:
		goto aN
	default:
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dC
	Fn6787(m, hj)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	Fn6787(m, dE)
	a = m.M
	Fn6787(m, dD)
	a = m.M
	Fn6787(m, dF)
	a = m.M
	bF = 458
	hk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dP = Fn7157(m, hk, hl)
	a = m.M
	if dP < aV {
		e = l0
		f = l1
		d = b
		g = aV
		h = bF
		goto a
	}
	if dP == 0 {
		goto P
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hm = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if o == hm {
		goto aO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hn = m.G36
	if bG != hn {
		goto aP
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(dQ) {
		goto aQ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 15 < uint32(dR) {
		goto Q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dS = ho * (1 - dR&3)
	if dS != 0 {
		goto aR
	}
	dT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dT {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dT + 1
R:
	s = o
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if s == 0 {
		e = l0
		f = l1
		d = b
		g = aV
		h = bF
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	u = m.Env.PyNumber_Remainder(m, s, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	if u != 0 {
		goto aS
	}
	j = l0
	k = l1
	i = b
	l = 0
	n = 458
	goto b
S:
	dy = 0
	dz = y
	dA = y
	dB = y
	goto N
T:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cw
	f5 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[139])))
	cx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cx {
		cy = be
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cx + 1
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[139])))
	cy = f7
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cy
	f8 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[140])))
	cz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cz {
		cA = bf
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cz + 1
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[140])))
	cA = ga
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cA
	gb = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[141])))
	cB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cB {
		cC = bg
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cB + 1
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[141])))
	cC = gd
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cC
	t = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t != 0 {
		goto aW
	}
	j = l0
	k = l1
	i = b
	l = 0
	n = 413
	goto b
aK:
	if l2 != 0 {
		goto i
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 466
	goto a
aJ:
	if l2 != 0 {
		goto S
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 461
	goto a
aI:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b7
	ct = *(*int32)(unsafe.Add(a, uint32(c)+76))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = b7
	cu = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f4
	if l2 != 0 {
		H = 0
		aH = cv
		I = ct
		J = cu
		goto f
	}
	aD = 454
	aE = cv
	aF = ct
	aG = cu
	goto g
aH:
	co = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cr
	if l2 == cr {
		p = co
		q = cp
		r = cq
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cs {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cs + 1
aX:
	dy = 1
	dz = co
	dA = cp
	dB = cq
	goto N
aG:
	fG = m.G5
	if l2 == fG {
		goto aY
	}
	a5 = 0
	b9 = 394
	if l2 == a5 {
		e = l0
		f = l1
		d = b
		g = a5
		h = b9
		goto a
	}
	fH = m.G1
	fI = m.G10
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+34428)
	a = m.M
	e = l0
	f = l1
	d = b
	g = a5
	h = b9
	goto a
aY:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	switch a7 + 1 {
	case 0:
		e = l0
		f = l1
		d = b
		g = 0
		h = 400
		goto a
	case 1:
		goto aZ
	default:
	}
	if a7 < 4 {
		goto a0
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = 401
	Z = Fn7152(m, a7+1)
	a = m.M
	if Z == ba {
		e = l0
		f = l1
		d = b
		g = ba
		h = bb
		goto a
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[142])))
	aa = m.Env.PyUnicode_Concat(m, fP, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	if aa != 0 {
		goto a1
	}
	e = l0
	f = l1
	d = b
	g = Z
	h = bb
	goto a
aZ:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fL
	fM = m.G10
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	aj = Fn6824(m, fN, b+28, -2147483647)
	a = m.M
	Fn6787(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	if aj == 0 {
		ai = l0
		aI = l1
		Y = b
		aJ = 399
		goto e
	}
	a9 = 0
	Fn6868(m, aj, a9, a9, a9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
U:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cc
	j = l0
	k = l1
	i = b
	l = cc
	n = 399
	goto b
a0:
	fS = m.G60
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fT)+64))
	if ck == 0 {
		goto a2
	}
	fU = m.G1
	fV = m.Env.Py_EnterRecursiveCall(m, fU+19374)
	a = m.M
	if fV != 0 {
		goto t
	}
	fW = m.G60
	cl = 0
	bc = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, fW, a6, cl)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bc == cl {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	cw = bc
	goto T
a1:
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	fQ = m.G10
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	ab = Fn6824(m, fR, b+28, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn6787(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	if ab == ch {
		e = l0
		f = l1
		d = b
		g = aL
		h = bb
		goto a
	}
	aM = 0
	Fn6868(m, ab, aM, aM, aM)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	j = l0
	k = l1
	i = b
	l = aM
	n = 401
	goto b
a2:
	cn = 0
	f1 = m.G60
	bd = m.Env.PyObject_Call(m, f1, a6, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	if bd != 0 {
		cw = bd
		goto T
	}
	j = l0
	k = l1
	i = b
	l = cn
	n = 403
	goto b
t:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cm
	j = l0
	k = l1
	i = b
	l = cm
	n = 403
	goto b
a3:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX != 0 {
		goto t
	}
	fY = m.G1
	fZ = m.G12
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	m.Env.PyErr_SetString(m, f0, fY+55649)
	a = m.M
	goto t
aW:
	cD = 0
	aN = 413
	cE = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[144])))
	gf = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[145])))
	gg = m.Env.PyDict_SetItem(m, t, ge, gf)
	a = m.M
	if gg < cD {
		e = l0
		f = l1
		d = b
		g = cD
		h = aN
		goto a
	}
	cF = 0
	cG = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[146])))
	gi = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[147])))
	gj = m.Env.PyDict_SetItem(m, t, gh, gi)
	a = m.M
	if gj < cF {
		e = l0
		f = l1
		d = b
		g = cF
		h = aN
		goto a
	}
	cH = 0
	cI = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[148])))
	gl = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[149])))
	gm = m.Env.PyDict_SetItem(m, t, gk, gl)
	a = m.M
	if gm < cH {
		e = l0
		f = l1
		d = b
		g = cH
		h = aN
		goto a
	}
	bh = 0
	ak = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[150])))
	gp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[151])))
	gq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[152])))
	gr = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153])))
	aO = Fn6829(m, ak+777016, bh, gn, gp, gq, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	if aO == bh {
		e = l0
		f = l1
		d = b
		g = bh
		h = aN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = t
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al + 1
	if al == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if am < 1073741824 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gt = m.G5
	if z == gt {
		goto v
	}
Y:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	L = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cK + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	gA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bj = Fn7153(m, L, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	if bj != 0 {
		goto a6
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 427
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	N = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if an < 1073741824 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gC = m.G5
	if N == gC {
		goto x
	}
Z:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	O = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cQ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	gG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bl = Fn7153(m, O, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	if bl != 0 {
		goto a9
	}
	j = l0
	k = l1
	i = b
	l = 0
	n = 432
	goto b
v:
	gw = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[154])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cJ {
		bk = bi
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cJ + 1
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[154])))
	bk = gy
	goto w
a4:
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if am == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	if am != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	gu = m.G5
	if z != gu {
		goto Y
	}
	goto v
aa:
	gv = m.G5
	if z != gv {
		goto Y
	}
	goto v
a6:
	cL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bk = bj
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	P = *(*int32)(unsafe.Add(a, uint32(gH)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if ao < 1073741824 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gI = m.G5
	if P == gI {
		goto z
	}
ac:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(gO)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cU {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cU + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	gP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bo = Fn7153(m, Q, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo
	if bo != 0 {
		goto bc
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 435
	goto a
x:
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		bm = cN
		goto y
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO + 1
	bm = cP
	goto y
a7:
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
	if an == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	if an != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gD = m.G5
	if N != gD {
		goto Z
	}
	goto x
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gE = m.G5
	if N != gE {
		goto Z
	}
	goto x
a9:
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cR {
		goto ae
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cS
	if cS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bm = bl
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aP
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[154])))
	cY = Fn7154(m, aP, gR)
	a = m.M
	if bp <= cY {
		goto bd
	}
	e = l0
	f = l1
	d = b
	g = bp
	h = 438
	goto a
z:
	gL = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[155])))
	cT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cT {
		aP = bn
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cT + 1
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[155])))
	aP = gN
	goto A
ba:
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
	if ao == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao
	if ao != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gJ = m.G5
	if P != gJ {
		goto ac
	}
	goto z
af:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gK = m.G5
	if P != gK {
		goto ac
	}
	goto z
bc:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ag:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cX
	aP = bo
	goto A
bd:
	if cY == 0 {
		goto be
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	gS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gS
	gT = m.G25
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	ac = Fn6824(m, gU, b+28, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn6787(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	cZ = 439
	if ac == ap {
		e = l0
		f = l1
		d = b
		g = ap
		h = cZ
		goto a
	}
	aQ = 0
	Fn6868(m, ac, aQ, aQ, aQ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c0 {
		goto ah
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c1
	if c1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = l0
	f = l1
	d = b
	g = aQ
	h = cZ
	goto a
be:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gV = m.G5
	if aR == gV {
		goto ai
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c2 {
		A = aR
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c2 + 1
	gW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	A = gW
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c3 {
		B = bq
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c3 + 1
	gX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	B = gX
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	c4 = 0
	c5 = Fn7155(m, A, B)
	a = m.M
	if c4 <= c5 {
		goto bh
	}
	e = l0
	f = l1
	d = b
	g = c4
	h = 443
	goto a
ai:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dg
	dh = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[152])))
	bt = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[156])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bt, g0)
	a = m.M
	if ar == dg {
		goto bi
	}
	di = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < di {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = di + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	D = ar
bk:
	g4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g5 = m.G43
	if g4 == g5 {
		goto bl
	}
	as = D
	dp = b + 28
	ad = 0
	dq = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g6
	bv = Fn6824(m, as, dp, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	if ad == 0 {
		goto B
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if bv != 0 {
		goto bn
	}
	e = l0
	f = l1
	d = b
	g = dt
	h = 445
	goto a
bh:
	if c5 == 0 {
		goto bo
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c6 + 1
bp:
	gY = *(*int32)(unsafe.Add(a, uint32(B)))
	da = b + 32
	br = gY
bq:
	aS = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	if 1073741823 < br {
		C = aS
		goto C
	}
	db = br + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = db
	if db != 0 {
		C = aS
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	C = aS
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dc {
		goto ak
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dd
	if dd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aq + 1
	if aq == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aq
	if aq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	de = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < de {
		goto al
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = df
	if df != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto ai
bo:
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(c7 < 1073741824) {
		c8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = c8
		C = c8
		goto C
	}
	c9 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	da = b + 36
	br = c9
	goto bq
bi:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto am
	}
	g1 = m.G11
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, dj, g2)
	a = m.M
	if g3 != 0 {
		goto br
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk
	e = l0
	f = l1
	d = b
	g = dk
	h = 445
	goto a
am:
	bu = Fn6835(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	if bu != 0 {
		D = bu
		goto bk
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 445
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bl:
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dl + 1
bs:
	dm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dm {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dm + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	as = aU
	dp = b + 24
	ad = aT
	dq = 2
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	g7 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[154])))
	dw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dw {
		dx = bw
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dw + 1
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[154])))
	dx = g9
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dx
	goto S
bv:
	dC = hV
	bx = 1
	dD = T
	dE = U
	dF = V
	goto O
P:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ie = m.G36
	ig = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[155])))
	if eM != ie {
		goto bw
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bT&1 == 0 {
		goto bx
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eN {
		bU = ah
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eN + 1
	bU = ah
ao:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bU
	eS = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eS {
		goto ap
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eT
	if eT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bx = 0
	goto O
aO:
	h1 = m.G5
	h2 = m.Env.PyNumber_Subtract(m, h1, v)
	a = m.M
	s = h2
	goto d
l:
	hW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if hW != 0 {
		goto i
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[157])))
	w = Fn6822(m, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	em = 466
	if w == bL {
		e = l0
		f = l1
		d = b
		g = bL
		h = em
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h0 = m.G43
	if hZ == h0 {
		goto by
	}
	az = 0
	aY = b + 28
	W = w
	aZ = -2147483648
E:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	ag = Fn6824(m, W, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn6787(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = er
	es = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < es {
		goto aq
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = et
	if et != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	if ag == bO {
		e = l0
		f = l1
		d = b
		g = bO
		h = em
		goto a
	}
	eu = Fn7091(m, l0, ag, b+44)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		goto ar
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ar:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ex
	if eu == 1 {
		goto bz
	}
	if eu == 0 {
		goto bA
	}
	j = l0
	k = l1
	i = b
	l = ex
	n = 466
	goto b
as:
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bH = hM
bB:
	S = *(*int32)(unsafe.Add(a, uint32(bH)))
	if S == 0 {
		goto bC
	}
	hN = m.G5
	if S != hN {
		goto bD
	}
bC:
	d6 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if d6 != 0 {
		bH = d6
		goto bB
	}
	bI = 0
	T = bI
	U = bI
	V = bI
bE:
	d9 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[152])))
	bK = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[158])))
	hQ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hP, bK, hQ)
	a = m.M
	if aw == 0 {
		goto bF
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ea {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ea + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = aw
bH:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ed
	hU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hU
	ae = Fn6824(m, ax, b+28, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	if ae == eg {
		p = T
		q = U
		r = V
		goto h
	}
	eh = Fn7091(m, l0, ae, b+44)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ei {
		goto au
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ej
	if ej != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if eh == 1 {
		goto bI
	}
	if eh != 0 {
		p = T
		q = U
		r = V
		goto h
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto bv
av:
	if d5 == 0 {
		goto l
	}
	goto as
m:
	d5 = int32(uint32(aW) >> 31)
	goto av
F:
	if av == 0 {
		goto l
	}
	if at&2 != 0 {
		goto bJ
	}
	d4 = av
bK:
	aW = d4
	goto m
bL:
	hK = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	av = hK - hL
	goto F
aN:
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ha = m.G5
	if E == ha {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hb = m.G5
	if R == hb {
		goto aw
	}
	if R == E {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hc = m.G36
	if dG != hc {
		goto bM
	}
	at = *(*int32)(unsafe.Add(a, uint32(R)+8))
	by = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if at != by {
		goto bN
	}
	au = int32(uint32(at) >> 3)
bO:
	if au == 0 {
		goto l
	}
	if au == 1 {
		goto bL
	}
	dM = au<<2 + 8
	bA = au
	bB = R + dM
	bC = E + dM
bP:
	hd = *(*int32)(unsafe.Add(a, uint32(bB)))
	he = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = hd - he
	if uint32(bA) < 2 {
		av = bD
		goto F
	}
	dN = -4
	if bD == 0 {
		bA = bA + -1
		bB = bB + dN
		bC = bC + dN
		goto bP
	}
	av = bD
	goto F
ax:
	dO = 0
	if dO <= bE {
		d5 = bE
		goto av
	}
	e = l0
	f = l1
	d = b
	g = dO
	h = 449
	goto a
aw:
	hh = m.Env.PyObject_RichCompare(m, R, E, int32(0))
	a = m.M
	hi = Fn6823(m, hh)
	a = m.M
	bE = hi
	goto ax
bM:
	hf = m.G35
	if dG != hf {
		goto aw
	}
	hg = Fn7156(m, R, E)
	a = m.M
	bE = hg
	goto ax
bN:
	dH = 3
	bz = at & dH
	dI = by & dH
	if uint32(dI) < uint32(bz) {
		aW = -1
		goto m
	}
	if uint32(bz) < uint32(dI) {
		aW = 1
		goto m
	}
	dJ = 3
	dK = int32(uint32(at) >> (uint(dJ) % 32))
	dL = (dK - int32(uint32(by)>>(uint(dJ)%32))) * (1 - bz)
	if dL != 0 {
		aW = dL
		goto m
	}
	au = dK
	goto bO
ay:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d3
	e = l0
	f = l1
	d = b
	g = d3
	h = bF
	goto a
G:
	dY = *(*int32)(unsafe.Add(a, uint32(bG)+48))
	if dY == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if dZ == 0 {
		goto n
	}
	hy = m.G41
	d0 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, o, v)
	a = m.M
	if hy != d0 {
		s = d0
		goto d
	}
	hz = m.G41
	d1 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < d1 {
		goto n
	}
	hA = m.G41
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = d2
	if d2 != 0 {
		goto n
	}
	hB = m.G41
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45
	hC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hD
	hG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	hH = m.G10
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, hG+123706, b)
	a = m.M
	goto ay
aP:
	hu = m.G35
	if bG != hu {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(dX) {
		goto bQ
	}
	hv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b8 = base.F64_convert_i32_s(hv * (1 - dX&3))
az:
	iJ = *(*float64)(unsafe.Add(a, uint32(v)+8))
	hx = m.Env.PyFloat_FromDouble(m, base.F64_sub(b8, iJ))
	a = m.M
	s = hx
	goto d
Q:
	hs = m.G36
	dV = *(*int32)(unsafe.Add(a, uint32(hs)+48))
	if dV == 0 {
		goto G
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if dW == 0 {
		goto G
	}
	ht = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, o, v)
	a = m.M
	s = ht
	goto d
bR:
	*(*int32)(unsafe.Add(a, uint32(o))) = dU + 1
	s = o
	goto d
aQ:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if hr&1 == 0 {
		goto Q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	if dU <= 1073741823 {
		goto bR
	}
	goto R
aR:
	hp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hq = m.Env.PyLong_FromSsize_t(m, hp*(1-dQ&3)-dS)
	a = m.M
	s = hq
	goto d
bQ:
	fD = m.Env.PyLong_AsDouble(m, o)
	a = m.M
	if base.F64_ne(fD, float64(-1)) != 0 {
		b8 = fD
		goto az
	}
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw != 0 {
		goto ay
	}
	b8 = float64(-1)
	goto az
bJ:
	d4 = 0 - av
	goto bK
bD:
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d7 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = d7 + 1
bS:
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d8 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d8 + 1
bT:
	hO = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	U = bJ
	V = hO
	goto bE
bF:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto bU
	}
	hR = m.G11
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_GivenExceptionMatches(m, eb, hS)
	a = m.M
	if hT == 0 {
		p = T
		q = U
		r = V
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	ec = Fn6835(m, bK)
	a = m.M
	if ec == 0 {
		p = T
		q = U
		r = V
		goto h
	}
	ax = ec
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aX == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ek = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ek {
		goto H
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aK = b
	goto k
by:
	af = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+12))
	en = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < en {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = en + 1
bV:
	eo = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eo {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eo + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	bM = 1
	bN = b + 24
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		az = ay
		aY = bN
		W = af
		aZ = bM
		goto E
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		az = ay
		aY = bN
		W = af
		aZ = bM
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	az = ay
	aY = bN
	W = af
	aZ = bM
	goto E
bA:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ey {
		goto i
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ez
	if ez != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto i
bz:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aK = b
	goto k
aS:
	eA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eA {
		goto aA
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eB
	if eB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	h4 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[154])))
	if u == eC {
		a0 = 1
		goto I
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h5 = m.G36
	if eD != h5 {
		goto bX
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a0 = h6 & 1
I:
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eG {
		goto aB
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eH
	if eH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aB:
	if a0 == 0 {
		goto P
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[155])))
	bQ = Fn7158(m, ia, ib, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	if bQ == 0 {
		j = l0
		k = l1
		i = b
		l = 0
		n = 459
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bQ
	eI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eI {
		goto aC
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eJ
	if eJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eK {
		eL = bS
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eK + 1
	ic = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eL = ic
bY:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	id = Fn7113(m, eL)
	a = m.M
	b5 = b
	b6 = id
	goto J
bZ:
	e = l0
	f = l1
	d = b
	g = eE
	h = 458
	goto a
bX:
	h7 = m.G35
	if eD == h7 {
		iK = *(*float64)(unsafe.Add(a, uint32(u)+8))
		a0 = base.F64_eq(iK, float64(0))
		goto I
	}
	eE = 0
	h8 = m.Env.PyObject_RichCompare(m, u, eC, int32(2))
	a = m.M
	eF = Fn6823(m, h8)
	a = m.M
	if eF < eE {
		goto bZ
	}
	a0 = eF
	goto I
b0:
	j = l0
	k = l1
	i = b
	l = 0
	n = 463
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	if X == 0 {
		goto b0
	}
	bU = X
	goto ao
b1:
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if eO != 0 {
		goto b2
	}
	eR = eQ
b3:
	ip = m.Env.PyLong_FromLong(m, eR+1)
	a = m.M
	X = ip
	goto j
bw:
	im = m.G35
	if eM != im {
		goto b4
	}
	iL = *(*float64)(unsafe.Add(a, uint32(F)+8))
	in = m.Env.PyFloat_FromDouble(m, base.F64_add(iL, float64(1)))
	a = m.M
	X = in
	goto j
bx:
	eO = bT & 2
	eP = int32(uint32(bT) >> 3)
	if eP == 1 {
		goto b1
	}
	if eP != 2 {
		goto b5
	}
	iH = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	fB = iH<<30 | iI
	if eO != 0 {
		goto b6
	}
	fC = fB
b7:
	ih = m.Env.PyLong_FromLongLong(m, fC+1)
	a = m.M
	X = ih
	goto j
b5:
	ii = m.G36
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+48))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, F, ah)
	a = m.M
	X = il
	goto j
b6:
	fC = 0 - fB
	goto b7
b4:
	io = m.Env.PyNumber_InPlaceAdd(m, F, ah)
	a = m.M
	X = io
	goto j
b2:
	eR = 0 - eQ
	goto b3
aM:
	eW = m.G1
	Fn6832(m, eW+84083, 451, eW+1506)
	a = m.M
	Fn7094(m, l1, b+32, b+40, b+36)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if iv != 0 {
		iw = *(*int32)(unsafe.Add(a, uint32(b)+44))
		H = iw
		aH = p
		I = q
		J = r
		goto f
	}
	bW = 454
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[157])))
	G = Fn6822(m, iy)
	a = m.M
	if G == 0 {
		aD = bW
		aE = p
		aF = q
		aG = r
		goto g
	}
	iz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iA = m.G43
	if iz == iA {
		goto b8
	}
	e1 = b + 28
	aB = G
	e2 = -2147483648
	bZ = 0
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bZ
	aC = Fn6824(m, aB, e1, e2)
	a = m.M
	Fn6787(m, bZ)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e3 {
		goto aD
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e4
	if e4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aD:
	if aC == 0 {
		aD = bW
		aE = p
		aF = q
		aG = r
		goto g
	}
	e5 = Fn7091(m, l0, aC, b+44)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		goto aE
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e7
	if e7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	if e5 == 1 {
		goto ca
	}
	if e5 != 0 {
		aD = bW
		aE = p
		aF = q
		aG = r
		goto g
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < e8 {
		H = b0
		aH = p
		I = q
		J = r
		goto f
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = e9
	if e9 != 0 {
		H = b0
		aH = p
		I = q
		J = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	H = b0
	aH = p
	I = q
	J = r
	goto f
b8:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eX {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eX + 1
cb:
	eY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eY {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eY + 1
cc:
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto aF
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aF:
	e1 = b + 24
	aB = bX
	e2 = 1
	bZ = bY
	goto b9
ca:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iC
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	iD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = iD
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aK = b
	goto k
}
func Fn11929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, gn, b, cu, aW, cv, bH, cw, bI, cx, bJ, cy, bK, gp, gq, bL int32
	var cz, bM, cA, bN, cB, aX, gr, gs, gt, bO, gu, gv, cC, cD, bP, bQ int32
	var gw, bR, bS, J, K, gx, gy, gz, gA, cE, cF, cG, gB, d, gC, bT int32
	var gD, ak, cH, cI, gE, gF, gG, cJ, j, gH, cK, gI, cL, gJ, gK, k int32
	var L, cM, cN, gL, gM, bU, bV, cO, cP, cQ, cR, al, cS, N, cT, bW int32
	var y, cU, cV, cW, cX, gN, cY, gO, cZ, gP, gQ, c0, c1, c2, c3, gR int32
	var c4, gS, c5, gT, gU, gV, gW, c6, aY, c7, gX, bX, gY, am, c8, c9 int32
	var gZ, g0, g1, da, l, g2, db, g3, dc, g4, g5, n, z, dd, de, g6 int32
	var g7, bY, bZ, df, dg, dh, di, an, dj, O, dk, b0, c, dl, dm, dn int32
	var do, aZ, dp, g8, b1, g9, ao, dq, dr, ha, hb, hc, ds, o, hd, he int32
	var b2, b3, dt, du, dv, dw, ap, dx, P, dy, b4, A, dz, dA, dB, dC int32
	var hf, dD, hg, dE, hh, hi, dF, dG, dH, dI, dJ, e, a0, dK, Q, b5 int32
	var b6, b7, b8, dL, s, dM, dN, dO, B, b9, aq, ca, dP, dQ, dR, hj int32
	var cb, hk, ar, dS, dT, hl, hm, hn, dU, p, ho, hp, cc, cd, dV, dW int32
	var dX, dY, R, dZ, C, d0, hq, D, d1, S, d2, d3, d4, d5, d6, d7 int32
	var d8, hr, d9, ea, eb, ec, ce, hs, as, ht, ed, cf, cg, ee, ef, eg int32
	var eh, ei, ej, ek, g, ch, el, f, ci, at, cj, em, en, eo, hu, ep int32
	var hv, eq, hw, hx, T, er, a1, hy, hz, a2, es, et, eu, ev, a3, ew int32
	var ex, ey, hA, ck, hB, au, ez, eA, hC, hD, hE, eB, q, hF, eC, hG int32
	var eD, hH, hI, i, cl, cm, eE, eF, hJ, eG, hK, eH, hL, hM, U, hN int32
	var hO, cn, co, eI, eJ, eK, eL, V, av, eM, eN, eO, a4, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, h, hP, eZ, e0, e1, e2, e3, hQ, hR int32
	var e4, hS, e5, hT, e6, hU, hV, W, e7, hW, hX, E, e8, e9, fa, fb int32
	var hY, fc, hZ, fd, h0, h1, fe, ff, fg, fh, h2, fi, h3, fj, h4, h5 int32
	var fk, fl, fm, F, h6, fn, h7, fo, h8, h9, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, aw, ax, ay, az, aA, aB, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, G, fO, fP, a5, a6, a7, a8, a9, ba, bb, bc, bd, fQ, fR int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, fS, fT, aL, aM, aN, aO, aP, aQ, aR, aS, bn, bo, bp, bq int32
	var br, bs, bt, bu, fU, fV, H, I, bv, bw, bx, by, bz, fW, fX, fY int32
	var fZ, cp, f0, f1, cq, cr, cs, f2, t, u, v, w, x, f3, ag, r int32
	var ah, ai, aj, f4, f5, f6, f7, f8, f9, bA, ga, gb, bB, gc, gd, bC int32
	var ge, gf, aT, bD, ia, ib, ic, bE, gg, gh, bF, gi, gj, bG, gk, gl int32
	var gm, aU, aV int32
	var id, ie int64
	_, _ = gt, ic
	ct = 0
	gn = m.G0
	b = gn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cu = m.G1
	id = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ie
	if l3 == ct {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto d
	}
	if aW == 0 {
		goto H
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto aD
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 30434
	gr = m.G10
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, aX+123345, b)
	a = m.M
e:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bF == 0 {
		goto j
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gi {
		goto j
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gj
	if gj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
j:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG == 0 {
		goto k
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gk {
		goto k
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gl
	if gl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
k:
	gm = m.G1
	Fn11698(m, gm+99867, 574, gm+1714)
	a = m.M
	aU = 0
	aV = b
f:
	m.G0 = aV + 96
	return aU
d:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bE == 0 {
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gg {
		goto e
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gh
	if gh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD + 30434
	ia = m.G10
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, bD+123345, b+32)
	a = m.M
	goto d
aG:
	aT = K + 2
	goto b
aH:
	aT = K + 3
	goto b
aI:
	aT = l2 + bQ
	goto b
g:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gC = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[161])))
	bT = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[162])))
	gD = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bT, gD)
	a = m.M
	if ak == 0 {
		goto aJ
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		j = ak
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cH + 1
	j = ak
K:
	gH = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[163])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cL == 0 {
		goto aK
	}
	gJ = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, j, cK)
	a = m.M
	k = gJ
aL:
	if k != 0 {
		goto aM
	}
	L = 0
	be = L
	bf = L
	bg = b
	bh = j
	bi = L
	bj = L
	bk = 575
	bl = L
	bm = L
aN:
	fS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fS {
		aL = be
		aM = bf
		aN = bg
		aO = bi
		aP = bj
		aQ = bk
		aR = bl
		aS = bm
		goto l
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fT
	if fT != 0 {
		aL = be
		aM = bf
		aN = bg
		aO = bi
		aP = bj
		aQ = bk
		aR = bl
		aS = bm
		goto l
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aL = be
	aM = bf
	aN = bg
	aO = bi
	aP = bj
	aQ = bk
	aR = bl
	aS = bm
l:
	if aS == 0 {
		H = aL
		I = aM
		bv = aN
		bw = aO
		bx = aP
		by = aQ
		bz = aR
		goto m
	}
	bn = aL
	bo = aM
	bp = aN
	bq = aO
	br = aP
	bs = aQ
	bt = aR
	bu = aS
aO:
	fU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fU {
		H = bn
		I = bo
		bv = bp
		bw = bq
		bx = br
		by = bs
		bz = bt
		goto m
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fV
	if fV != 0 {
		H = bn
		I = bo
		bv = bp
		bw = bq
		bx = br
		by = bs
		bz = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	H = bn
	I = bo
	bv = bp
	bw = bq
	bx = br
	by = bs
	bz = bt
m:
	if H == 0 {
		goto n
	}
	fW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fW {
		goto n
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fX
	if fX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if I == 0 {
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fY {
		goto o
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fZ
	if fZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	t = bv
	u = bw
	v = by
	w = bz
	x = bx
a:
	f3 = m.G1
	Fn11698(m, f3+99867, v, f3+1714)
	a = m.M
	ag = 0
	r = t
	ah = u
	ai = w
	aj = x
L:
	if ai == 0 {
		goto p
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f4 {
		goto p
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f5
	if f5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f6 {
		goto q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f7
	if f7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ah == 0 {
		goto r
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f8 {
		goto r
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f9
	if f9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if bA == 0 {
		goto s
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ga {
		goto s
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gb
	if gb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
s:
	bB = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if bB == 0 {
		goto t
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gc {
		goto t
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gd
	if gd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
t:
	bC = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if bC == 0 {
		aU = ag
		aV = r
		goto f
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ge {
		aU = ag
		aV = r
		goto f
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gf
	if gf != 0 {
		aU = ag
		aV = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	aU = ag
	aV = r
	goto f
M:
	cC = 3
	cD = l2 & cC
	if cD == cC {
		bS = l2
		goto aP
	}
	bP = b + 80 + l2<<2
	bQ = 0
aQ:
	gw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if gw == 0 {
		goto aI
	}
	bR = bQ + 1
	if cD^bR != 3 {
		bP = bP + 4
		bQ = bR
		goto aQ
	}
	bS = l2 + bR
aP:
	if uint32(l2) < 3 {
		goto g
	}
	J = b + 80 + bS<<2
	K = bS
aR:
	gx = *(*int32)(unsafe.Add(a, uint32(J)))
	if gx == 0 {
		aT = K
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if gy != 0 {
		goto aS
	}
	aT = K + 1
	goto b
aD:
	bO = 0
	gu = m.G1
	gv = Fn11866(m, l3, cv, b+64, bO, b+80, l2, aW, gu+103078, bO)
	a = m.M
	if gv < bO {
		goto d
	}
	goto M
H:
	if l2 != 3 {
		goto aF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cz {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cz + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cA {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cA + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cB + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	goto g
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cy {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cy + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = 0
	gp = m.G1
	gq = Fn11866(m, l3, cv, b+64, bK, b+80, l2, aW, gp+103078, bK)
	a = m.M
	if gq < bK {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto M
J:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cx {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cx + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	goto I
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	goto J
aS:
	gz = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if gz == 0 {
		goto aG
	}
	gA = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if gA == 0 {
		goto aH
	}
	cE = K + 4
	if cE != 3 {
		J = J + 16
		K = cE
		goto aR
	}
	goto g
u:
	f2 = 0
	t = b
	u = cr
	v = cs
	w = f2
	x = f2
	goto a
v:
	cr = 0
	cs = 575
	goto u
aJ:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto aZ
	}
	gE = m.G11
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cI, gF)
	a = m.M
	if gG == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cJ = Fn11701(m, bT)
	a = m.M
	if cJ == 0 {
		goto v
	}
	j = cJ
	goto K
aK:
	gK = m.Env.PyObject_GetAttr(m, j, cK)
	a = m.M
	k = gK
	goto aL
w:
	cr = cq
	cs = 578
	goto u
N:
	t = b
	u = f0
	v = f1
	w = c
	x = 0
	goto a
x:
	f0 = cp
	f1 = 579
	goto N
aM:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	gL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gM = m.G43
	if gL == gM {
		goto a0
	}
	al = k
	cS = b + 68
	N = 0
	cT = -2147483648
a1:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	y = Fn11686(m, al, cS, cT, bW)
	a = m.M
	if N == bW {
		goto y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cU {
		goto y
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cV
	if cV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	cW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cW {
		goto P
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cX
	if cX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	if y == 0 {
		goto v
	}
	gN = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[164])))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gO)+76))
	if cZ == 0 {
		goto a2
	}
	gP = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, d, cY, y)
	a = m.M
	c0 = gP
a3:
	c1 = 0
	if c1 <= c0 {
		goto a4
	}
	b5 = 0
	b6 = 575
	b7 = c1
	b8 = y
Q:
	dL = 0
	aw = dL
	ax = dL
	ay = b5
	az = b6
	aA = b7
	aB = b8
h:
	fy = 0
	fz = aw
	fA = ax
	fB = ay
	fC = az
	fD = aA
	fE = aB
a5:
	fF = fy
	fG = 0
	fH = fz
	fI = fA
	fJ = fB
	fK = fC
	fL = fD
	fM = fE
a6:
	fN = 0
	X = fF
	Y = fN
	Z = fG
	aa = fH
	ab = fI
	ac = fJ
	ad = fK
	ae = fL
	af = fN
	G = fM
i:
	fO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fO {
		goto R
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fP
	if fP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	if Y == 0 {
		aC = X
		aD = Z
		aE = b
		aF = aa
		aG = ab
		aH = ac
		aI = ad
		aJ = ae
		aK = af
		goto z
	}
	a5 = X
	a6 = Y
	a7 = Z
	a8 = aa
	a9 = ab
	ba = ac
	bb = ad
	bc = ae
	bd = af
a7:
	fQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fQ {
		aC = a5
		aD = a7
		aE = b
		aF = a8
		aG = a9
		aH = ba
		aI = bb
		aJ = bc
		aK = bd
		goto z
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fR
	if fR != 0 {
		aC = a5
		aD = a7
		aE = b
		aF = a8
		aG = a9
		aH = ba
		aI = bb
		aJ = bc
		aK = bd
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aC = a5
	aD = a7
	aE = b
	aF = a8
	aG = a9
	aH = ba
	aI = bb
	aJ = bc
	aK = bd
z:
	if aF == 0 {
		aL = aC
		aM = aD
		aN = aE
		aO = aG
		aP = aH
		aQ = aI
		aR = aJ
		aS = aK
		goto l
	}
	be = aC
	bf = aD
	bg = aE
	bh = aF
	bi = aG
	bj = aH
	bk = aI
	bl = aJ
	bm = aK
	goto aN
a0:
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cO {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cO + 1
a8:
	cP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cP {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cP + 1
a9:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		goto S
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	al = bU
	cS = b + 64
	N = bV
	cT = 1
	goto a1
a2:
	gQ = m.Env.PyObject_SetAttr(m, d, cY, y)
	a = m.M
	c0 = gQ
	goto a3
ba:
	s = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if s != 0 {
		goto bb
	}
	aw = Q
	ax = 0
	ay = dK
	az = a0
	aA = c
	aB = e
	goto h
a4:
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto T
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	gR = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[165])))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if c5 == 0 {
		goto bc
	}
	gT = m.G5
	gU = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, d, c4, gT)
	a = m.M
	c6 = gU
bd:
	aY = 0
	if aY <= c6 {
		goto be
	}
	cr = aY
	cs = 576
	goto u
bc:
	gV = m.G5
	gW = m.Env.PyObject_SetAttr(m, d, c4, gV)
	a = m.M
	c6 = gW
	goto bd
be:
	c7 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[161])))
	bX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[166])))
	gY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bX, gY)
	a = m.M
	if am == 0 {
		goto bf
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		l = am
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c8 + 1
	l = am
U:
	g2 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[167])))
	g3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dc == 0 {
		goto bg
	}
	g4 = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, l, db)
	a = m.M
	n = g4
bh:
	if n != 0 {
		goto bi
	}
	z = 0
	a5 = z
	a6 = l
	a7 = z
	a8 = z
	a9 = z
	ba = z
	bb = 578
	bc = z
	bd = z
	goto a7
bf:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bj
	}
	gZ = m.G11
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, c9, g0)
	a = m.M
	if g1 == 0 {
		cq = aY
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	da = Fn11701(m, bX)
	a = m.M
	if da == 0 {
		cq = aY
		goto w
	}
	l = da
	goto U
bg:
	g5 = m.Env.PyObject_GetAttr(m, l, db)
	a = m.M
	n = g5
	goto bh
bi:
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dd {
		goto V
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = de
	if de != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g7 = m.G43
	if g6 == g7 {
		goto bk
	}
	an = n
	dj = b + 68
	O = 0
	dk = -2147483648
bl:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	c = Fn11686(m, an, dj, dk, b0)
	a = m.M
	if O == b0 {
		goto A
	}
	dl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	dn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dn {
		goto W
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = do
	if do != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	aZ = 0
	if c == aZ {
		cq = aZ
		goto w
	}
	dp = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[161])))
	b1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[168])))
	g9 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, g8, b1, g9)
	a = m.M
	if ao == 0 {
		goto bm
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dq {
		o = ao
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dq + 1
	o = ao
X:
	hd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	he = m.G43
	if hd == he {
		goto bn
	}
	ap = o
	dx = b + 68
	P = 0
	dy = -2147483648
bo:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	A = Fn11686(m, ap, dx, dy, b4)
	a = m.M
	if P == b4 {
		goto B
	}
	dz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dz {
		goto B
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dA
	if dA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	dB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dB {
		goto Y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dC
	if dC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Y:
	if A != 0 {
		goto bp
	}
	cp = 0
	goto x
bk:
	bY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < df {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = df + 1
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dg + 1
br:
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dh {
		goto Z
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = di
	if di != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	an = bY
	dj = b + 64
	O = bZ
	dk = 1
	goto bl
bm:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bs
	}
	ha = m.G11
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, dr, hb)
	a = m.M
	if hc == 0 {
		cp = aZ
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	ds = Fn11701(m, b1)
	a = m.M
	if ds == 0 {
		cp = aZ
		goto x
	}
	o = ds
	goto X
bn:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dt {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dt + 1
bt:
	du = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < du {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = du + 1
bu:
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto aa
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	ap = b2
	dx = b + 64
	P = b3
	dy = 1
	goto bo
bp:
	hf = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[169])))
	hg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hg)+76))
	if dE == 0 {
		goto bv
	}
	hh = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, d, dD, A)
	a = m.M
	dF = hh
bw:
	dG = 0
	if dG <= dF {
		goto bx
	}
	b5 = dG
	b6 = 579
	b7 = c
	b8 = A
	goto Q
bv:
	hi = m.Env.PyObject_SetAttr(m, d, dD, A)
	a = m.M
	dF = hi
	goto bw
bx:
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		goto ab
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dI
	if dI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	dJ = 0
	e = m.Env.PySet_New(m, dJ)
	a = m.M
	if e == 0 {
		f0 = dJ
		f1 = 580
		goto N
	}
	a0 = 580
	dK = 0
	Q = m.Env.PySet_New(m, gB)
	a = m.M
	if Q != 0 {
		goto ba
	}
	b5 = dK
	b6 = a0
	b7 = c
	b8 = e
	goto Q
bb:
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto ac
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	dO = m.Env.PyIter_Next(m, s)
	a = m.M
	if dO == 0 {
		goto by
	}
	b9 = dO
	ca = 0
	B = b9
	aq = ca
bz:
	if aq == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	dR = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[161])))
	cb = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[170])))
	hk = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hj, cb, hk)
	a = m.M
	if ar == 0 {
		goto bA
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dS {
		p = ar
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dS + 1
	p = ar
ad:
	ho = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hp = m.G43
	if ho == hp {
		goto bB
	}
	R = p
	dZ = -2147483647
	C = 0
	d0 = b + 68
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	hq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[171])))
	if D == 0 {
		cf = R
		cg = C
		goto ae
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d1 + 1
bD:
	S = m.Env.PyObject_Vectorcall(m, R, d0, dZ, D)
	a = m.M
	if C == 0 {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d2 {
		goto D
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d3
	if d3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	d4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d4 {
		goto af
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d5
	if d5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	d6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d6 {
		goto ag
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d7
	if d7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	if S != 0 {
		goto bE
	}
	d8 = 0
	cf = d8
	cg = d8
ae:
	ee = cf
	ef = 0
	eg = cg
bF:
	eh = *(*int32)(unsafe.Add(a, uint32(B)))
	if eh <= 1073741823 {
		goto bG
	}
ah:
	fx = 0
	X = ee
	Y = ef
	Z = fx
	aa = eg
	ab = fx
	ac = 0
	ad = a0
	ae = c
	af = s
	G = e
	goto i
bG:
	fw = eh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fw
	if fw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto ah
ai:
	ej = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ej {
		goto aj
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ek
	if ek != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	Fn11661(m, ei)
	a = m.M
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto bH
	}
	t = b
	u = 0
	v = 581
	w = c
	x = e
	goto a
E:
	ed = 0
	cf = ed
	cg = ed
	goto ae
bI:
	ht = Fn11930(m)
	a = m.M
	if ht == 0 {
		ei = B
		goto ai
	}
	goto E
by:
	ce = 0
	hs = Fn11930(m)
	a = m.M
	if hs == ce {
		ei = ce
		goto ai
	}
	as = 0
	X = as
	Y = as
	Z = as
	aa = as
	ab = ce
	ac = as
	ad = a0
	ae = c
	af = s
	G = e
	goto i
bA:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto bJ
	}
	hl = m.G11
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, dT, hm)
	a = m.M
	if hn == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dU = Fn11701(m, cb)
	a = m.M
	if dU == 0 {
		goto E
	}
	p = dU
	goto ad
bB:
	cc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dV {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dV + 1
bK:
	dW = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dW {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dW + 1
bL:
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dX {
		goto ak
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dY
	if dY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	R = cc
	dZ = 2
	C = cd
	d0 = b + 64
	goto bC
bE:
	hr = m.Env.PySet_Add(m, e, S)
	a = m.M
	if hr != 0 {
		d9 = 0
		ee = d9
		ef = S
		eg = d9
		goto bF
	}
	ea = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ea {
		goto al
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eb
	if eb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	ec = m.Env.PyIter_Next(m, s)
	a = m.M
	if ec == 0 {
		goto bI
	}
	b9 = ec
	ca = B
	B = b9
	aq = ca
	goto bz
bH:
	ch = 0
	el = m.Env.PyIter_Next(m, g)
	a = m.M
	if el == ch {
		h = ch
		goto am
	}
	ci = el
	cj = 0
	f = ci
	at = cj
bM:
	if at == 0 {
		goto F
	}
	em = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < em {
		goto F
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = en
	if en != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eo + 1
bN:
	hu = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[172])))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if eq == 0 {
		goto bO
	}
	hw = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, d, ep)
	a = m.M
	T = hw
bP:
	er = 582
	if T != 0 {
		goto bQ
	}
	a1 = 0
	X = a1
	Y = f
	Z = a1
	aa = a1
	ab = f
	ac = e
	ad = er
	ae = c
	af = a1
	G = g
	goto i
bR:
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e2 {
		goto an
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e3
	if e3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	hQ = m.G5
	if cG == hQ {
		goto c
	}
	hR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if hR == 0 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e4 + 1
bS:
	hS = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[173])))
	hT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if e6 == 0 {
		goto bT
	}
	hU = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, d, e5)
	a = m.M
	W = hU
bU:
	if W != 0 {
		goto bV
	}
	e7 = 0
	bn = e7
	bo = e7
	bp = b
	bq = h
	br = e
	bs = 586
	bt = c
	bu = c
	goto aO
ao:
	aw = eZ
	ax = e0
	ay = e
	az = e1
	aA = c
	aB = g
	goto h
am:
	hP = Fn11930(m)
	a = m.M
	if hP == 0 {
		goto bR
	}
	eZ = ch
	e0 = h
	e1 = 581
	goto ao
ap:
	fy = a3
	fz = 0
	fA = f
	fB = e
	fC = eY
	fD = c
	fE = g
	goto a5
bW:
	eY = 583
	goto ap
bO:
	hx = m.Env.PyObject_GetAttr(m, d, ep)
	a = m.M
	T = hx
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	a2 = m.Env.PyObject_VectorcallMethod(m, hz, b+64, int32(-2147483646), int32(0))
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < es {
		goto aq
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = et
	if et != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	eu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eu {
		goto ar
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ev
	if ev != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	a3 = 0
	if a2 == a3 {
		eY = er
		goto ap
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ew {
		goto as
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ex
	if ex != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
as:
	ey = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[161])))
	ck = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[175])))
	hB = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hA, ck, hB)
	a = m.M
	if au == 0 {
		goto bX
	}
	ez = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ez {
		q = au
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ez + 1
	q = au
at:
	hF = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[176])))
	hG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if eD == 0 {
		goto bY
	}
	hH = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, q, eC)
	a = m.M
	i = hH
bZ:
	cl = 583
	if i != 0 {
		goto b0
	}
	cm = 0
	X = a3
	Y = q
	Z = cm
	aa = cm
	ab = f
	ac = e
	ad = cl
	ae = c
	af = cm
	G = g
	goto i
au:
	goto bW
bX:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto b1
	}
	hC = m.G11
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, eA, hD)
	a = m.M
	if hE == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eB = Fn11701(m, ck)
	a = m.M
	if eB == 0 {
		goto au
	}
	q = eB
	goto at
bY:
	hI = m.Env.PyObject_GetAttr(m, q, eC)
	a = m.M
	i = hI
	goto bZ
b0:
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto av
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eF
	if eF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	hJ = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[169])))
	hK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if eH == 0 {
		goto b2
	}
	hL = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, d, eG)
	a = m.M
	U = hL
b3:
	if U != 0 {
		goto b4
	}
	fF = a3
	fG = i
	fH = 0
	fI = f
	fJ = e
	fK = cl
	fL = c
	fM = g
	goto a6
b2:
	hM = m.Env.PyObject_GetAttr(m, d, eG)
	a = m.M
	U = hM
	goto b3
b4:
	hN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hO = m.G43
	if hN == hO {
		goto b5
	}
	V = 0
	av = i
	eM = -2147483646
	eN = b + 68
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	eO = 0
	a4 = Fn11686(m, av, eN, eM, eO)
	a = m.M
	if V == eO {
		goto G
	}
	eP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eP {
		goto G
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eQ
	if eQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	eR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eR {
		goto aw
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eS
	if eS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	eT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eT {
		goto ax
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eU
	if eU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	if a4 != 0 {
		goto b7
	}
	eZ = 0
	e0 = f
	e1 = cl
	goto ao
b5:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	co = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eI {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = eI + 1
b8:
	eJ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eJ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eJ + 1
b9:
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		goto ay
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eL
	if eL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	V = co
	av = cn
	eM = 3
	eN = b + 64
	goto b6
b7:
	eV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eV {
		goto az
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eW
	if eW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
az:
	eX = m.Env.PyIter_Next(m, g)
	a = m.M
	if eX != 0 {
		ci = eX
		cj = f
		f = ci
		at = cj
		goto bM
	}
	h = f
	goto am
c:
	h2 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[177])))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(h3)+76))
	if fj == 0 {
		goto ca
	}
	h4 = m.T0[fj].(func(*base.Module, int32, int32, int32) int32)(m, d, fi, e)
	a = m.M
	fk = h4
cb:
	if 0 <= fk {
		goto cc
	}
	t = b
	u = h
	v = 588
	w = c
	x = e
	goto a
bT:
	hV = m.Env.PyObject_GetAttr(m, d, e5)
	a = m.M
	W = hV
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, hX, b+64, int32(-2147483645), int32(0))
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		goto aA
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	if e9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	fa = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fa {
		goto aB
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fb
	if fb != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aB:
	if E == 0 {
		t = b
		u = h
		v = 586
		w = c
		x = e
		goto a
	}
	hY = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[165])))
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(hZ)+76))
	if fd == 0 {
		goto cd
	}
	h0 = m.T0[fd].(func(*base.Module, int32, int32, int32) int32)(m, d, fc, E)
	a = m.M
	fe = h0
ce:
	ff = 0
	if ff <= fe {
		goto cf
	}
	aw = ff
	ax = h
	ay = e
	az = 585
	aA = c
	aB = E
	goto h
cd:
	h1 = m.Env.PyObject_SetAttr(m, d, fc, E)
	a = m.M
	fe = h1
	goto ce
cf:
	fg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fg {
		goto c
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fh
	if fh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
ca:
	h5 = m.Env.PyObject_SetAttr(m, d, fi, e)
	a = m.M
	fk = h5
	goto cb
cc:
	fl = 589
	fm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fm == -1 {
		t = b
		u = h
		v = fl
		w = c
		x = e
		goto a
	}
	F = m.Env.PyLong_FromSsize_t(m, fm)
	a = m.M
	if F == 0 {
		t = b
		u = h
		v = fl
		w = c
		x = e
		goto a
	}
	h6 = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[179])))
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(h7)+76))
	if fo == 0 {
		goto cg
	}
	h8 = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, d, fn, F)
	a = m.M
	fp = h8
ch:
	fq = 0
	if fq <= fp {
		goto ci
	}
	aw = fq
	ax = h
	ay = e
	az = 589
	aA = c
	aB = F
	goto h
cg:
	h9 = m.Env.PyObject_SetAttr(m, d, fn, F)
	a = m.M
	fp = h9
	goto ch
ci:
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fr {
		goto aC
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	if fs != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aC:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		ag = ft
		r = b
		ah = h
		ai = c
		aj = e
		goto L
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	ag = fv
	r = b
	ah = h
	ai = c
	aj = e
	goto L
}
func Fn12422(m *base.Module) int32 {
	a := m.M
	var bB, b, at, c, e, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, au, h, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, av, f, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, aw, i, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, ax, L, cy, cz, cA, cB, cC, cD, ay, N, cE int32
	var cF, cG, cH, cI, cJ, az, Z, cK, cL, cM, cN, cO, aA, O, cP, cQ int32
	var cR, cS, cT, cU, aB, P, cV, cW, cX, cY, cZ, c0, aC, D, c1, c2 int32
	var c3, c4, c5, c6, c7, aD, n, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, aE, E, dj, dk, dl, dm, dn, do, dp, aF, x, dq, dr, ds int32
	var dt, du, dv, dw, dx, aG, Q, dy, dz, dA, dB, dC, dD, aH, t, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, aI, u, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, aJ, y, dW, dX, dY, dZ, d0, d1, d2, d3, aK, d, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, aL, F, em, en, eo, ep, eq, er, es, aM, z, et, eu, ev, aN int32
	var ew, ex, ey, ez, aO, v, eA, eB, eC, eD, eE, eF, eG, eH, eI, aP int32
	var o, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, aQ, G, eU, eV int32
	var eW, eX, eY, eZ, e0, aR, aa, e1, e2, e3, e4, e5, aS, A, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, aT, H, fe, ff, fg, fh, fi, fj, fk, aU int32
	var ab, fl, fm, fn, fo, fp, aV, ac, fq, fr, fs, ft, fu, aW, R, fv int32
	var fw, fx, fy, fz, fA, aX, ad, fB, fC, fD, fE, fF, aY, ae, fG, fH int32
	var fI, fJ, fK, aZ, af, fL, fM, fN, fO, fP, a0, S, fQ, fR, fS, fT int32
	var fU, fV, a1, I, fW, fX, fY, fZ, f0, f1, f2, a2, T, f3, f4, f5 int32
	var f6, f7, f8, a3, U, f9, ga, gb, gc, gd, ge, a4, g, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, a5, w, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, a6, ag, gF, gG, gH, gI, gJ, a7 int32
	var ah, gK, gL, gM, gN, gO, a8, B, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var a9, J, gX, gY, gZ, g0, g1, g2, g3, ba, ai, g4, g5, g6, g7, g8 int32
	var bb, aj, g9, ha, hb, hc, hd, bc, V, he, hf, hg, hh, hi, hj, bd int32
	var ak, hk, hl, hm, hn, ho, be, al, hp, hq, hr, hs, ht, bf, am, hu int32
	var hv, hw, hx, hy, bg, W, hz, hA, hB, hC, hD, hE, bh, an, hF, hG int32
	var hH, hI, hJ, bi, K, hK, hL, hM, hN, hO, hP, hQ, bj, X, hR, hS int32
	var hT, hU, hV, hW, bk, Y, hX, hY, hZ, h0, h1, h2, bl, j, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, bm, q, ih, ii, ij int32
	var ik, il, im, in, io, ip, iq, bn, l, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, bo, ao, iC, iD, iE, iF, iG, bp, C, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, bq, r, iP, iQ, iR, iS, iT, iU, iV, iW, iX int32
	var iY, br, k, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var bs, p, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, bt, s, jn int32
	var jo, jp, jq, jr, js, jt, ju, jv, jw, bu, ap, jx, jy, jz, jA, jB int32
	var bv, bw, bx, ar, by, as, bz, bA, aq int32
	var jC, jD, jE int64
	bB = m.G0
	b = bB - 320
	m.G0 = b
	at = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aq = at
		goto b
	}
	e = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	au = Fn12446(m, b+252, b+256, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197]))) = au
	if au == 0 {
		goto a
	}
	h = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bY
	jC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jC
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	av = Fn12446(m, b+248, b+256, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208]))) = av
	if av == 0 {
		goto a
	}
	f = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ca
	jD = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jD
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	aw = Fn12446(m, b+244, b+256, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219]))) = aw
	if aw == 0 {
		goto a
	}
	i = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229])))
	ax = Fn12446(m, b+240, b+256, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230]))) = ax
	if ax == 0 {
		goto a
	}
	L = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[194])))
	cC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[233])))
	cD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[234])))
	ay = Fn12446(m, b+236, b+256, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[235]))) = ay
	if ay == 0 {
		goto a
	}
	N = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[194])))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[239])))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[240])))
	az = Fn12446(m, b+232, b+256, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[241]))) = az
	if az == 0 {
		goto a
	}
	Z = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[194])))
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[244])))
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[245])))
	aA = Fn12446(m, b+228, b+256, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[246]))) = aA
	if aA == 0 {
		goto a
	}
	O = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[194])))
	cT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[249])))
	cU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[250])))
	aB = Fn12446(m, b+224, b+256, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[251]))) = aB
	if aB == 0 {
		goto a
	}
	P = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[194])))
	cZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[254])))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[255])))
	aC = Fn12446(m, b+220, b+256, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[256]))) = aC
	if aC == 0 {
		goto a
	}
	D = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[194])))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[259])))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[260])))
	aD = Fn12446(m, b+216, b+256, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[261]))) = aD
	if aD == 0 {
		goto a
	}
	n = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = da
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = de
	df = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[194])))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[265])))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266])))
	di = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = di
	aE = Fn12446(m, b+212, b+256, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[268]))) = aE
	if aE == 0 {
		goto a
	}
	E = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[194])))
	do = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[270])))
	dp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[271])))
	aF = Fn12446(m, b+208, b+256, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[272]))) = aF
	if aF == 0 {
		goto a
	}
	x = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	dw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[275])))
	dx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[276])))
	aG = Fn12446(m, b+204, b+256, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[277]))) = aG
	if aG == 0 {
		goto a
	}
	Q = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[194])))
	dC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[279])))
	dD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[280])))
	aH = Fn12446(m, b+200, b+256, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[281]))) = aH
	if aH == 0 {
		goto a
	}
	t = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194])))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[284])))
	dM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[285])))
	aI = Fn12446(m, b+196, b+256, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[286]))) = aI
	if aI == 0 {
		goto a
	}
	u = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[194])))
	dU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[288])))
	dV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[289])))
	aJ = Fn12446(m, b+192, b+256, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[290]))) = aJ
	if aJ == 0 {
		goto a
	}
	y = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[194])))
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[294])))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[295])))
	aK = Fn12446(m, b+188, b+256, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[296]))) = aK
	if aK == 0 {
		goto a
	}
	d = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	el = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	aL = Fn12446(m, b+184, b+256, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304]))) = aL
	if aL == 0 {
		goto a
	}
	F = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = em
	en = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[194])))
	er = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[306])))
	es = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[307])))
	aM = Fn12446(m, b+180, b+256, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[308]))) = aM
	if aM == 0 {
		goto a
	}
	z = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ev
	aN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aN
	ew = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[194])))
	ey = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[310])))
	ez = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[311])))
	aO = Fn12446(m, b+176, b+256, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[312]))) = aO
	if aO == 0 {
		goto a
	}
	v = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[194])))
	eH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[315])))
	eI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[316])))
	aP = Fn12446(m, b+172, b+256, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[317]))) = aP
	if aP == 0 {
		goto a
	}
	o = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	eR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[249])))
	eS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[320])))
	eT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eT
	aQ = Fn12446(m, b+168, b+256, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[322]))) = aQ
	if aQ == 0 {
		goto a
	}
	G = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[194])))
	eZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[324])))
	e0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[325])))
	aR = Fn12446(m, b+164, b+256, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[326]))) = aR
	if aR == 0 {
		goto a
	}
	aa = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[194])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[328])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[329])))
	aS = Fn12446(m, b+160, b+256, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[330]))) = aS
	if aS == 0 {
		goto a
	}
	A = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[194])))
	fc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[334])))
	fd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[335])))
	aT = Fn12446(m, b+156, b+256, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[336]))) = aT
	if aT == 0 {
		goto a
	}
	H = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[194])))
	fj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[338])))
	fk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[339])))
	aU = Fn12446(m, b+152, b+256, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[340]))) = aU
	if aU == 0 {
		goto a
	}
	ab = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[194])))
	fo = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[342])))
	fp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[343])))
	aV = Fn12446(m, b+148, b+256, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[344]))) = aV
	if aV == 0 {
		goto a
	}
	ac = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[194])))
	ft = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[346])))
	fu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[347])))
	aW = Fn12446(m, b+144, b+256, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[348]))) = aW
	if aW == 0 {
		goto a
	}
	R = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[194])))
	fz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[350])))
	fA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[351])))
	aX = Fn12446(m, b+140, b+256, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[352]))) = aX
	if aX == 0 {
		goto a
	}
	ad = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[194])))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[354])))
	fF = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[355])))
	aY = Fn12446(m, b+136, b+256, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[356]))) = aY
	if aY == 0 {
		goto a
	}
	ae = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[194])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[358])))
	fK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[355])))
	aZ = Fn12446(m, b+132, b+256, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[359]))) = aZ
	if aZ == 0 {
		goto a
	}
	af = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[194])))
	fO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[254])))
	fP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[361])))
	a0 = Fn12446(m, b+128, b+256, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[362]))) = a0
	if a0 == 0 {
		goto a
	}
	S = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[194])))
	fU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[365])))
	fV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[366])))
	a1 = Fn12446(m, b+124, b+256, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[367]))) = a1
	if a1 == 0 {
		goto a
	}
	I = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[194])))
	f1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[370])))
	f2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[371])))
	a2 = Fn12446(m, b+120, b+256, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[372]))) = a2
	if a2 == 0 {
		goto a
	}
	T = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[194])))
	f7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[374])))
	f8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[375])))
	a3 = Fn12446(m, b+116, b+256, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[376]))) = a3
	if a3 == 0 {
		goto a
	}
	U = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[194])))
	gd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[378])))
	ge = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[379])))
	a4 = Fn12446(m, b+112, b+256, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[380]))) = a4
	if a4 == 0 {
		goto a
	}
	g = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	gu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	gv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[387])))
	a5 = Fn12446(m, b+108, b+256, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[388]))) = a5
	if a5 == 0 {
		goto a
	}
	w = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[194])))
	gD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[334])))
	gE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[390])))
	a6 = Fn12446(m, b+104, b+256, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[391]))) = a6
	if a6 == 0 {
		goto a
	}
	ag = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[194])))
	gI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[393])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[394])))
	a7 = Fn12446(m, b+100, b+256, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[395]))) = a7
	if a7 == 0 {
		goto a
	}
	ah = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[194])))
	gN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[338])))
	gO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[397])))
	a8 = Fn12446(m, b+96, b+256, gM, gN, gO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[398]))) = a8
	if a8 == 0 {
		goto a
	}
	B = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[194])))
	gV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[401])))
	gW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[402])))
	a9 = Fn12446(m, b+92, b+256, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[403]))) = a9
	if a9 == 0 {
		goto a
	}
	J = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[194])))
	g2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[405])))
	g3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[406])))
	ba = Fn12446(m, b+88, b+256, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[407]))) = ba
	if ba == 0 {
		goto a
	}
	ai = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[194])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[409])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[410])))
	bb = Fn12446(m, b+84, b+256, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[411]))) = bb
	if bb == 0 {
		goto a
	}
	aj = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[194])))
	hc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[413])))
	hd = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[414])))
	bc = Fn12446(m, b+80, b+256, hb, hc, hd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[415]))) = bc
	if bc == 0 {
		goto a
	}
	V = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[194])))
	hi = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[350])))
	hj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[351])))
	bd = Fn12446(m, b+76, b+256, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[417]))) = bd
	if bd == 0 {
		goto a
	}
	ak = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[194])))
	hn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[354])))
	ho = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[355])))
	be = Fn12446(m, b+72, b+256, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[419]))) = be
	if be == 0 {
		goto a
	}
	al = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[194])))
	hs = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[358])))
	ht = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[355])))
	bf = Fn12446(m, b+68, b+256, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[421]))) = bf
	if bf == 0 {
		goto a
	}
	am = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[194])))
	hx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[254])))
	hy = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[423])))
	bg = Fn12446(m, b+64, b+256, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[424]))) = bg
	if bg == 0 {
		goto a
	}
	W = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[194])))
	hD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[365])))
	hE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[366])))
	bh = Fn12446(m, b+60, b+256, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[426]))) = bh
	if bh == 0 {
		goto a
	}
	an = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[194])))
	hI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[428])))
	hJ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[429])))
	bi = Fn12446(m, b+56, b+256, hH, hI, hJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[430]))) = bi
	if bi == 0 {
		goto a
	}
	K = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[194])))
	hP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[370])))
	hQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[432])))
	bj = Fn12446(m, b+52, b+256, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[433]))) = bj
	if bj == 0 {
		goto a
	}
	X = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[194])))
	hV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[374])))
	hW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[435])))
	bk = Fn12446(m, b+48, b+256, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[436]))) = bk
	if bk == 0 {
		goto a
	}
	Y = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[194])))
	h1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[378])))
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[379])))
	bl = Fn12446(m, b+44, b+256, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[438]))) = bl
	if bl == 0 {
		goto a
	}
	j = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	ie = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[441])))
	ig = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[442])))
	bm = Fn12446(m, b+40, b+256, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[443]))) = bm
	if bm == 0 {
		goto a
	}
	q = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = il
	im = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = im
	in = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = in
	io = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	ip = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[446])))
	iq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[447])))
	bn = Fn12446(m, b+36, b+256, io, ip, iq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[448]))) = bn
	if bn == 0 {
		goto a
	}
	l = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ir
	jE = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = jE
	is = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = is
	it = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[450])))
	iz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[451])))
	iA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[194])))
	iB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iB
	bo = Fn12446(m, b+32, b+256, iA, iz, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[453]))) = bo
	if bo == 0 {
		goto a
	}
	ao = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[194])))
	iF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[249])))
	iG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[455])))
	bp = Fn12446(m, b+28, b+256, iE, iF, iG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[456]))) = bp
	if bp == 0 {
		goto a
	}
	C = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[194])))
	iN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[365])))
	iO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[460])))
	bq = Fn12446(m, b+24, b+256, iM, iN, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[461]))) = bq
	if bq == 0 {
		goto a
	}
	r = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194])))
	iX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[446])))
	iY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[463])))
	br = Fn12446(m, b+20, b+256, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[464]))) = br
	if br == 0 {
		goto a
	}
	k = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	ja = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[468])))
	jb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[469])))
	bs = Fn12446(m, b+16, b+256, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[470]))) = bs
	if bs == 0 {
		goto a
	}
	p = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	jk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[471])))
	jl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[472])))
	jm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jm
	bt = Fn12446(m, b+12, b+256, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[474]))) = bt
	if bt == 0 {
		goto a
	}
	s = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	jv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[476])))
	jw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[477])))
	bu = Fn12446(m, b+8, b+256, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[478]))) = bu
	if bu == 0 {
		goto a
	}
	ap = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[194])))
	jA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[480])))
	jB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[481])))
	bv = Fn12446(m, b+4, b+256, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[482]))) = bv
	if bv == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		aq = 0
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	ar = 0
	if bx == ar {
		bA = ar
		goto c
	}
	aq = ar
b:
	m.G0 = b + 320
	return aq
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = bA
	goto b
a:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		aq = at
		goto b
	}
	as = -1
	bz = by + as
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		aq = as
		goto b
	}
	bA = as
	goto c
}
func Fn13070(m *base.Module, l0 int32) int32 {
	a := m.M
	var fT, q, fU, bN, fV, fW, fX, bO, bP, aO, bd, bQ, bR, bS, bT, bU int32
	var bV, be, fY, fZ, f0, f1, bf, bW, bg, bX, f2, bY, bh, f3, bZ, f4 int32
	var b0, b1, b2, b3, b4, b5, b6, bi, u, ai, b7, b8, bj, f5, f6, ae int32
	var aP, R, f7, f8, b9, ca, f9, cb, cc, bk, aj, ga, gb, bl, aQ, bm int32
	var bn, aR, aS, bo, bp, aT, bq, gc, gd, cd, ce, aU, ge, aV, cf, cg int32
	var gf, ch, ci, br, aW, cj, ck, cl, bs, bt, cm, cn, co, cp, cq, bu int32
	var bv, gg, gh, gi, cr, aX, gj, cs, gk, ct, gl, gm, cu, ak, cv, cw int32
	var cx, cy, gn, gp, cz, gq, gr, gs, gt, bw, gu, gv, gw, gx, bx, gy int32
	var gz, cA, gA, gB, gC, gD, gE, gF, x, gG, gH, gI, af, cB, cC, gJ int32
	var gK, gL, cD, cE, gM, gN, ag, by, cF, gO, gP, gQ, cG, cH, gR, gS int32
	var B, gT, cI, gU, cJ, gV, gW, S, cK, cL, bz, cM, gX, gY, gZ, cN int32
	var cO, g0, g1, C, g2, cP, g3, cQ, g4, g5, T, cR, cS, cT, cU, r int32
	var cV, cW, cX, cY, s, cZ, c0, v, aY, bA, c1, g6, g7, p, c2, g8 int32
	var g9, c3, c4, al, ha, hb, hc, hd, D, c5, he, hf, hg, hh, c6, hi int32
	var hj, c7, c8, c9, da, db, dc, am, hk, hl, hm, hn, E, dd, ho, hp int32
	var hq, hr, de, hs, ht, df, dg, dh, di, dj, dk, an, hu, hv, hw, hx int32
	var F, dl, hy, hz, hA, hB, dm, hC, hD, dn, do, dp, dq, dr, ds, ao int32
	var hE, hF, hG, hH, G, dt, hI, hJ, hK, hL, du, hM, hN, dv, dw, dx int32
	var dy, dz, dA, hO, hP, U, hQ, dB, dC, hR, hS, hT, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, hU, hV, H, hW, dL, hX, dM, hY, hZ, V, bB, dN int32
	var dO, dP, dQ, t, aZ, a0, a1, dR, dS, dT, dU, c, dV, dW, e, dX int32
	var ap, bC, dY, h0, h1, b, dZ, h2, h3, d0, d1, bD, o, d2, aq, h4 int32
	var h5, h6, h7, I, h8, h9, ia, ib, d3, ic, id, d4, d5, d6, d7, ar int32
	var ie, ig, ih, ii, y, d8, ij, ik, bE, d9, il, im, in, ea, io, ip int32
	var eb, ec, ed, ee, as, iq, ir, is, it, z, ef, iu, iv, iw, ix, iy int32
	var eg, iz, iA, eh, ei, ej, ek, at, iB, iC, iD, iE, J, el, iF, iG int32
	var iH, iI, em, iJ, iK, en, eo, ep, eq, au, iL, iM, iN, iO, K, er int32
	var iP, iQ, iR, iS, es, iT, iU, et, eu, ev, ew, av, iV, iW, iX, iY int32
	var A, ex, iZ, i0, bF, ey, i1, i2, i3, ez, i4, i5, eA, eB, eC, eD int32
	var aw, i6, i7, i8, i9, L, eE, ja, jb, jc, jd, eF, je, jf, eG, eH int32
	var eI, eJ, ax, jg, jh, ji, jj, N, eK, jk, jl, jm, jn, eL, jo, jp int32
	var eM, eN, eO, eP, ay, jq, jr, js, jt, w, eQ, ju, bG, jv, jw, eR int32
	var jx, jy, O, jz, eS, jA, eT, jB, jC, bH, eU, eV, jD, jE, jF, jG int32
	var jH, eW, jI, jJ, eX, eY, eZ, e0, az, jK, jL, jM, jN, P, e1, jO int32
	var jP, jQ, jR, e2, jS, jT, e3, e4, e5, e6, jU, jV, Q, jW, e7, e8 int32
	var e9, fa, jX, jY, jZ, fb, fc, fd, fe, ff, fg, fh, fi, ah, fj, fk int32
	var j0, j1, j2, fl, fm, fn, fo, fp, fq, fr, fs, W, X, Y, Z, aa int32
	var ft, f, d, g, h, i, j, k, fu, fv, fw, fx, fy, fz, fA, bI int32
	var a2, a3, a4, a5, a6, a7, fB, fC, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, fD, fE, aK, aL, aM, aN, a8, a9, ba, bb, fF, fG, ab, ac int32
	var ad, fH, fI, fJ, fK, fL, j3, j4, j5, bJ, bK, fM, fN, l, n, j6 int32
	var fO, j7, j8, bL, fP, bc, j9, fQ, fR, ka, kb, kc, kd, ke, kf, fS int32
	var bM int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f2, he, ho, hy, hI, hQ, h8, ij, iu, iv, iF, iP, iZ, ja, jk, ju
	_, _ = jO, jW
	fT = m.G0
	q = fT - 256
	m.G0 = q
	fU = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[483])))
	if bN == 0 {
		goto ai
	}
	if bN != l0 {
		goto aj
	}
	bM = 0
l:
	m.G0 = q + 256
	return bM
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO + 1
ak:
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[483]))) = l0
	aO = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[484]))) = aO
	bd = 0
	if aO != 0 {
		goto al
	}
	l = bd
	n = 1
b:
	j6 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[483])))
	if fO == 0 {
		goto am
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[484])))
	if l^1|base.B2i32(j8 == 0) != 0 {
		bc = fO
		goto an
	}
	bL = m.G1
	Fn13086(m, bL+25398, n, bL+1379)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[483])))
	if fP == 0 {
		goto d
	}
	bc = fP
an:
	j9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[483]))) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fQ {
		goto d
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fR
	if fR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
d:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[483])))
	if kf != 0 {
		goto ao
	}
	fS = -1
ap:
	bM = fS
	goto l
aj:
	fV = m.G1
	fW = m.G6
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+119197)
	a = m.M
	bM = -1
	goto l
al:
	bQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bQ + 1
aq:
	bR = m.G1
	bS = m.Env.PyImport_AddModuleRef(m, bR+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[485]))) = bS
	if bS == 0 {
		l = bd
		n = 1
		goto b
	}
	bT = m.G1
	bU = m.Env.PyImport_AddModuleRef(m, bT+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[486]))) = bU
	if bU == 0 {
		l = bd
		n = 1
		goto b
	}
	bV = 0
	be = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[483])))
	fZ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[485])))
	f0 = m.Env.PyObject_SetAttrString(m, fY, be+104650, fZ)
	a = m.M
	if !(bV <= f0) {
		l = bV
		n = 1
		goto b
	}
	f1 = m.G7
	bf = *(*int32)(unsafe.Add(a, uint32(f1)))
	if bf&-65536 == 51314688 {
		goto ar
	}
	bW = 16
	*(*int32)(unsafe.Add(a, uint32(q+32))) = int32(uint32(bf) >> 24)
	*(*int32)(unsafe.Add(a, uint32(q+36))) = int32(uint32(bf)>>(uint(bW)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 64424509443
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bg + 25403
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = bg + 61061
	bX = q + 48
	f2 = m.Env.PyOS_snprintf(m, bX, int32(200), bg+91543, q+bW)
	a = m.M
	bY = 1
	bh = 0
	f3 = m.Env.PyErr_WarnEx(m, bh, bX, bY)
	a = m.M
	if f3 < bh {
		l = bh
		n = bY
		goto b
	}
ar:
	bZ = 0
	f4 = m.G1
	b0 = m.Env.PyTuple_New(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[487]))) = b0
	if b0 == 0 {
		l = bZ
		n = 1
		goto b
	}
	b1 = 0
	b2 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, b2+123923, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[488]))) = b3
	if b3 == 0 {
		l = b1
		n = 1
		goto b
	}
	b4 = 0
	b5 = m.G1
	b6 = m.Env.PyUnicode_FromStringAndSize(m, b5+123923, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[489]))) = b6
	if b6 == 0 {
		l = b4
		n = 1
		goto b
	}
	bi = 0
	u = m.Env.PyBytes_FromStringAndSize(m, bi, int32(2298))
	a = m.M
	if u == bi {
		l = bi
		n = 1
		goto b
	}
	ai = u + 16
	b7 = 0
	b8 = b7
	bj = b7
as:
	f5 = m.G1
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5+598544+bj))))
	ae = b8
	aP = f6 | 65280
	R = bj + 1
at:
	if aP&1 == 0 {
		goto au
	}
	f7 = m.G1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7+598544+R))))
	*(*uint8)(unsafe.Add(a, uint32(ai+ae))) = uint8(f8)
	b9 = 1
	aR = ae + b9
	aS = R + b9
av:
	if 2298 <= uint32(aR) {
		goto aw
	}
	if aP&512 == 0 {
		b8 = aR
		bj = aS
		goto as
	}
	ae = aR
	aP = int32(uint32(aP) >> 1)
	R = aS
	goto at
aw:
	if aS != 1577 {
		goto ax
	}
	bo = 0
	bp = bo
	aT = bo
	bq = bo
ay:
	gc = m.G1
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc+598032+aT))))
	cd = gd & 127
	ce = 0
	aU = m.Env.PyUnicode_DecodeUTF8(m, ai+bp, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = aU
	if aU == ce {
		aV = aU
		goto m
	}
	if uint32(bq) < 15 {
		aV = aU
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, q+48)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(q)+48))
	aV = ge
m:
	if aV != 0 {
		goto az
	}
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	l = 0
	n = 1
	goto b
au:
	ca = R + 2
	f9 = m.G1
	cb = f9 + 598544 + R
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	bk = cc & 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(cb+1))))
	if cc <= -1 {
		goto aA
	}
	bl = ca
	aQ = aj
	bm = bk
o:
	bn = aQ + 3
	if bn == 0 {
		goto aB
	}
	base.MemoryCopy(m, ai+ae, ai+(ae-(bm+aQ))+-3, bn)
aB:
	aR = bn + ae
	aS = bl
	goto av
aA:
	if !(base.I32_extend8_s(aj) < 0) {
		bl = ca
		aQ = aj & 31
		bm = aj<<2&384 + bk
		goto o
	}
	ga = m.G1
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga+598544+R+2))))
	bl = R + 3
	aQ = gb
	bm = aj<<7&16256 + bk
	goto o
ax:
	j3 = m.G1
	j4 = m.G6
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	m.Env.PyErr_SetString(m, j5, j3+89834)
	a = m.M
	bJ = 0
	bK = 1
	fM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fM {
		l = bJ
		n = bK
		goto b
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fN
	if fN != 0 {
		l = bJ
		n = bK
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = bJ
	n = bK
	goto b
aC:
	br = ch
	aW = -56
aD:
	cj = m.G1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+598480+aW+56))))
	cl = m.Env.PyBytes_FromStringAndSize(m, ai+br, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj+996804+aW+660))) = cl
	if cl != 0 {
		goto aE
	}
	bs = 0
	bt = 1
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cm {
		l = bs
		n = bt
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cn
	if cn != 0 {
		l = bs
		n = bt
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = bs
	n = bt
	goto b
az:
	gf = m.G1
	*(*int32)(unsafe.Add(a, uint32(gf+996804+aT+160))) = aV
	ch = bp + cd
	ci = bq + 1
	if ci != 111 {
		bp = ch
		aT = aT + 4
		bq = ci
		goto ay
	}
	goto aC
aF:
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bu = 160
aG:
	bv = 1
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg+996804+bu)))
	gi = m.Env.PyObject_Hash(m, gh)
	a = m.M
	if gi == -1 {
		goto aH
	}
	cr = bu + 4
	if cr != 660 {
		bu = cr
		goto aG
	}
	aX = 0
	gj = m.G1
	cs = m.Env.PyLong_FromLong(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[490]))) = cs
	if cs == aX {
		l = aX
		n = bv
		goto b
	}
	gk = m.G1
	ct = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[491]))) = ct
	if ct == 0 {
		l = aX
		n = bv
		goto b
	}
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl != 0 {
		goto c
	}
	gm = m.G8
	*(*int32)(unsafe.Add(a, uint32(q))) = gm
	cu = 1
	ak = m.Env.PyTuple_Pack(m, cu, q)
	a = m.M
	if ak == 0 {
		goto aI
	}
	cv = m.G1
	cw = Fn13071(m, 0, cv+874688, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[492]))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cx {
		cz = cw
		goto aJ
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cy
	if cy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[492])))
	cz = gp
aJ:
	if cz != 0 {
		goto q
	}
aI:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto q
	}
	l = 1
	n = cu
	goto b
aE:
	co = aW + 4
	if co != 0 {
		br = br + ck
		aW = co
		goto aD
	}
	goto aF
c:
	fL = 1
	l = fL
	n = fL
	goto b
f:
	if ad == 0 {
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fH {
		goto i
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fI
	if fI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	if ac == 0 {
		l = x
		n = ab
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fJ {
		l = x
		n = ab
		goto b
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fK
	if fK != 0 {
		l = x
		n = ab
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	l = x
	n = ab
	goto b
r:
	fF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fF {
		ab = a8
		ac = a9
		ad = bb
		goto f
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fG
	if fG != 0 {
		ab = a8
		ac = a9
		ad = bb
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	ab = a8
	ac = a9
	ad = bb
	goto f
g:
	if aM == 0 {
		ab = aK
		ac = aL
		ad = aN
		goto f
	}
	a8 = aK
	a9 = aL
	ba = aM
	bb = aN
	goto r
j:
	fD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fD {
		aK = aF
		aL = aG
		aM = aH
		aN = aJ
		goto g
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fE
	if fE != 0 {
		aK = aF
		aL = aG
		aM = aH
		aN = aJ
		goto g
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aK = aF
	aL = aG
	aM = aH
	aN = aJ
	goto g
h:
	if aD == 0 {
		aK = aA
		aL = aB
		aM = aC
		aN = aE
		goto g
	}
	aF = aA
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
	goto j
s:
	fB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fB {
		aA = a2
		aB = a4
		aC = a5
		aD = a6
		aE = a7
		goto h
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fC
	if fC != 0 {
		aA = a2
		aB = a4
		aC = a5
		aD = a6
		aE = a7
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aA = a2
	aB = a4
	aC = a5
	aD = a6
	aE = a7
	goto h
t:
	bI = 0
	a2 = fy
	a3 = fz
	a4 = bI
	a5 = bI
	a6 = fA
	a7 = bI
	goto s
u:
	fy = 9
	fz = fw
	fA = fx
	goto t
a:
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto v
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fv
	if fv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if g == 0 {
		aA = f
		aB = h
		aC = i
		aD = j
		aE = k
		goto h
	}
	a2 = f
	a3 = g
	a4 = h
	a5 = i
	a6 = j
	a7 = k
	goto s
e:
	ft = 0
	f = W
	d = X
	g = Y
	h = ft
	i = Z
	j = aa
	k = ft
	goto a
w:
	W = fp
	X = fq
	Y = 0
	Z = fr
	aa = fs
	goto e
x:
	f = 39
	d = e
	g = b
	h = fn
	i = c
	j = o
	k = fo
	goto a
aH:
	l = 0
	n = bv
	goto b
q:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr != 0 {
		goto c
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[493])))
	if gt == 0 {
		goto aL
	}
	bw = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[483])))
	gv = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[494])))
	gw = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[495])))
	gx = m.Env.PyObject_SetAttr(m, gu, gv, gw)
	a = m.M
	if gx < 0 {
		goto c
	}
aL:
	bx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bx == 0 {
		goto c
	}
	gy = m.G1
	gz = m.Env.PyDict_GetItemString(m, bx, gy+25403)
	a = m.M
	if gz != 0 {
		goto aM
	}
	cA = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[483])))
	gB = m.Env.PyDict_SetItemString(m, bx, cA+25403, gA)
	a = m.M
	if gB < 0 {
		goto c
	}
aM:
	gC = Fn13072(m)
	a = m.M
	if gC < 0 {
		goto c
	}
	gD = Fn13073(m)
	a = m.M
	if gD < 0 {
		goto c
	}
	gE = Fn13074(m)
	a = m.M
	if gE < 0 {
		goto c
	}
	gF = Fn13075(m)
	a = m.M
	if gF < 0 {
		goto c
	}
	x = 1
	gG = Fn13076(m)
	a = m.M
	if !(0 <= gG) {
		l = x
		n = 1
		goto b
	}
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[496])))
	af = Fn13077(m, gI)
	a = m.M
	if af == 0 {
		l = x
		n = 3
		goto b
	}
	cB = 0
	cC = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[484])))
	gK = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[496])))
	gL = m.Env.PyDict_SetItem(m, gJ, gK, af)
	a = m.M
	if cB <= gL {
		goto aN
	}
	aZ = 3
	a0 = af
	a1 = cB
k:
	dR = 0
	W = aZ
	X = a0
	Y = a1
	Z = dR
	aa = dR
	goto e
aO:
	dS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dS {
		goto y
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dT
	if dT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	dU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dU + 1
aP:
	c = Fn13079(m, t)
	a = m.M
	if c != 0 {
		goto aQ
	}
	W = dP
	X = t
	Y = dQ
	Z = 0
	aa = t
	goto e
aN:
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cD {
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cE
	if cE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[497])))
	ag = Fn13077(m, gN)
	a = m.M
	if ag == 0 {
		l = x
		n = 4
		goto b
	}
	by = 0
	cF = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[484])))
	gP = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[497])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, ag)
	a = m.M
	if !(by <= gQ) {
		aZ = 4
		a0 = ag
		a1 = by
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cG {
		goto A
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH
	if cH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[496])))
	B = Fn13078(m, gS)
	a = m.M
	if B == 0 {
		l = x
		n = 6
		goto b
	}
	gT = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[498])))
	gU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if cJ == 0 {
		goto aR
	}
	gV = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, B, cI)
	a = m.M
	S = gV
aS:
	if S != 0 {
		goto aT
	}
	aZ = 6
	a0 = B
	a1 = by
	goto k
aR:
	gW = m.Env.PyObject_GetAttr(m, B, cI)
	a = m.M
	S = gW
	goto aS
aT:
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	bz = 0
	cM = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[484])))
	gY = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[499])))
	gZ = m.Env.PyDict_SetItem(m, gX, gY, S)
	a = m.M
	if !(bz <= gZ) {
		fy = 6
		fz = S
		fA = bz
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cN {
		goto C
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cO
	if cO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[496])))
	C = Fn13078(m, g1)
	a = m.M
	if C == 0 {
		l = x
		n = 9
		goto b
	}
	g2 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[500])))
	g3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if cQ == 0 {
		goto aU
	}
	g4 = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, C, cP)
	a = m.M
	T = g4
aV:
	if T == 0 {
		fw = C
		fx = bz
		goto u
	}
	cR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = T
	cT = 9
	cU = 0
	r = m.Env.PyTuple_FromArray(m, q+48, int32(1))
	a = m.M
	if r != 0 {
		goto aW
	}
	cV = 0
	W = cT
	X = T
	Y = cV
	Z = cU
	aa = cV
	goto e
aU:
	g5 = m.Env.PyObject_GetAttr(m, C, cP)
	a = m.M
	T = g5
	goto aV
aW:
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		goto E
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cX
	if cX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cY {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cY + 1
aX:
	s = Fn13079(m, r)
	a = m.M
	if s == 0 {
		W = cT
		X = r
		Y = r
		Z = cU
		aa = 0
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		goto F
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	v = Fn13080(m, s)
	a = m.M
	if v == 0 {
		fw = r
		fx = s
		goto u
	}
	aY = 9
	bA = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[501])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[502])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[503])))
	p = Fn13081(m, v, s, c1, c1, g6, g7)
	a = m.M
	if p == 0 {
		W = aY
		X = v
		Y = r
		Z = 0
		aa = s
		goto e
	}
	if s == r {
		goto aY
	}
	c2 = 0
	g8 = m.G1
	g9 = m.Env.PyDict_SetItemString(m, p, g8+104743, r)
	a = m.M
	if !(c2 <= g9) {
		f = aY
		d = v
		g = r
		h = 0
		i = p
		j = s
		k = c2
		goto a
	}
aY:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto G
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	al = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[504])))
	hb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[502])))
	hc = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[484])))
	hd = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[505])))
	D = Fn13082(m, al+874464, ha, hb, hc, hd)
	a = m.M
	if D != 0 {
		goto aZ
	}
	c5 = 0
	c9 = c5
	da = c5
a0:
	f = 12
	d = v
	g = c9
	h = 0
	i = p
	j = s
	k = da
	goto a
a1:
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	am = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[506])))
	hl = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[502])))
	hm = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[484])))
	hn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[507])))
	E = Fn13082(m, am+874480, hk, hl, hm, hn)
	a = m.M
	if E != 0 {
		goto a2
	}
	dd = 0
	dh = dd
	di = dd
a3:
	f = 16
	d = v
	g = dh
	h = 0
	i = p
	j = s
	k = di
	goto a
aZ:
	he = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hg = m.G9
	hh = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[508])))
	if hf != hg {
		goto a4
	}
	hi = m.Env.PyDict_SetItem(m, p, c6, D)
	a = m.M
	c7 = hi
a5:
	c8 = 0
	if c8 <= c7 {
		goto a1
	}
	c9 = D
	da = c8
	goto a0
a4:
	hj = m.Env.PyObject_SetItem(m, p, c6, D)
	a = m.M
	c7 = hj
	goto a5
a6:
	dj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dj {
		goto I
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dk
	if dk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	an = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[509])))
	hv = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[502])))
	hw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[484])))
	hx = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[510])))
	F = Fn13082(m, an+874496, hu, hv, hw, hx)
	a = m.M
	if F != 0 {
		goto a7
	}
	dl = 0
	dp = dl
	dq = dl
a8:
	f = 20
	d = v
	g = dp
	h = 0
	i = p
	j = s
	k = dq
	goto a
a2:
	ho = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hq = m.G9
	hr = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[511])))
	if hp != hq {
		goto a9
	}
	hs = m.Env.PyDict_SetItem(m, p, de, E)
	a = m.M
	df = hs
ba:
	dg = 0
	if dg <= df {
		goto a6
	}
	dh = E
	di = dg
	goto a3
a9:
	ht = m.Env.PyObject_SetItem(m, p, de, E)
	a = m.M
	df = ht
	goto ba
bb:
	dr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dr {
		goto J
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ds
	if ds != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	ao = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[512])))
	hF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[502])))
	hG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[484])))
	hH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[513])))
	G = Fn13082(m, ao+874512, hE, hF, hG, hH)
	a = m.M
	if G != 0 {
		goto bc
	}
	dt = 0
	dx = dt
	dy = dt
bd:
	f = 24
	d = v
	g = dx
	h = 0
	i = p
	j = s
	k = dy
	goto a
a7:
	hy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hA = m.G9
	hB = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[514])))
	if hz != hA {
		goto be
	}
	hC = m.Env.PyDict_SetItem(m, p, dm, F)
	a = m.M
	dn = hC
bf:
	do = 0
	if do <= dn {
		goto bb
	}
	dp = F
	dq = do
	goto a8
be:
	hD = m.Env.PyObject_SetItem(m, p, dm, F)
	a = m.M
	dn = hD
	goto bf
bg:
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[501])))
	U = Fn13083(m, v, hP, s, p)
	a = m.M
	if U == 0 {
		fp = aY
		fq = v
		fr = p
		fs = s
		goto w
	}
	hQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	dB = 0
	dC = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[484])))
	hS = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[501])))
	hT = m.Env.PyDict_SetItem(m, hR, hS, U)
	a = m.M
	if dB <= hT {
		goto bh
	}
	f = aY
	d = v
	g = U
	h = 0
	i = p
	j = s
	k = dB
	goto a
bc:
	hI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hK = m.G9
	hL = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[515])))
	if hJ != hK {
		goto bi
	}
	hM = m.Env.PyDict_SetItem(m, p, du, G)
	a = m.M
	dv = hM
bj:
	dw = 0
	if dw <= dv {
		goto bg
	}
	dx = G
	dy = dw
	goto bd
bi:
	hN = m.Env.PyObject_SetItem(m, p, du, G)
	a = m.M
	dv = hN
	goto bj
bh:
	dD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dD {
		goto L
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dE
	if dE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		goto M
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dH {
		goto N
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dI
	if dI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto O
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[496])))
	H = Fn13078(m, hV)
	a = m.M
	if H == 0 {
		l = 1
		n = 33
		goto b
	}
	hW = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[516])))
	hX = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if dM == 0 {
		goto bk
	}
	hY = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, H, dL)
	a = m.M
	V = hY
bl:
	if V != 0 {
		goto bm
	}
	bB = 0
	aF = 33
	aG = bB
	aH = bB
	aI = H
	aJ = bB
	goto j
bk:
	hZ = m.Env.PyObject_GetAttr(m, H, dL)
	a = m.M
	V = hZ
	goto bl
bm:
	dN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dN {
		goto P
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dO
	if dO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = V
	dP = 33
	dQ = 0
	t = m.Env.PyTuple_FromArray(m, q+48, int32(1))
	a = m.M
	if t != 0 {
		goto aO
	}
	aZ = dP
	a0 = V
	a1 = dQ
	goto k
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dV {
		goto Q
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dW
	if dW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	e = Fn13080(m, c)
	a = m.M
	if e == 0 {
		dX = 0
		aF = 33
		aG = dX
		aH = c
		aI = t
		aJ = dX
		goto j
	}
	ap = 33
	bC = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[517])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[502])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[518])))
	b = Fn13081(m, e, c, dY, dY, h0, h1)
	a = m.M
	if b == 0 {
		fp = ap
		fq = e
		fr = c
		fs = t
		goto w
	}
	if c == t {
		goto bn
	}
	dZ = 0
	h2 = m.G1
	h3 = m.Env.PyDict_SetItemString(m, b, h2+104743, t)
	a = m.M
	if !(dZ <= h3) {
		f = ap
		d = e
		g = b
		h = 0
		i = c
		j = t
		k = dZ
		goto a
	}
bn:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		goto R
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d1
	if d1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	bD = 0
	o = m.Env.PyList_New(m, bD)
	a = m.M
	if o == 0 {
		d2 = 0
		f = ap
		d = e
		g = b
		h = d2
		i = c
		j = d2
		k = bD
		goto a
	}
	aq = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[519])))
	h5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[502])))
	h6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[484])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[520])))
	I = Fn13082(m, aq+874528, h4, h5, h6, h7)
	a = m.M
	if I == 0 {
		f = 36
		d = e
		g = b
		h = 0
		i = c
		j = o
		k = bD
		goto a
	}
	h8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ia = m.G9
	ib = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[521])))
	if h9 != ia {
		goto bo
	}
	ic = m.Env.PyDict_SetItem(m, b, d3, I)
	a = m.M
	d4 = ic
bp:
	d5 = 0
	if d5 <= d4 {
		goto bq
	}
	f = 36
	d = e
	g = b
	h = d5
	i = c
	j = o
	k = I
	goto a
bo:
	id = m.Env.PyObject_SetItem(m, b, d3, I)
	a = m.M
	d4 = id
	goto bp
bq:
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto S
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	ar = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[522])))
	ig = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[502])))
	ih = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[484])))
	ii = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[523])))
	y = Fn13082(m, ar+874544, ie, ig, ih, ii)
	a = m.M
	if y == 0 {
		d8 = 0
		fn = d8
		fo = d8
		goto x
	}
	ij = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	ik = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = bE
	d9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d9 + 1
br:
	il = *(*int32)(unsafe.Add(a, uint32(b)+4))
	im = m.G9
	in = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[525])))
	if il != im {
		goto bs
	}
	io = m.Env.PyDict_SetItem(m, b, ea, y)
	a = m.M
	eb = io
bt:
	ec = 0
	if eb < ec {
		fn = ec
		fo = y
		goto x
	}
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ed {
		goto T
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ee
	if ee != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	as = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[526])))
	ir = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[502])))
	is = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[484])))
	it = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[527])))
	z = Fn13082(m, as+874560, iq, ir, is, it)
	a = m.M
	if z != 0 {
		goto bu
	}
	ef = 0
	f = 59
	d = e
	g = b
	h = ef
	i = c
	j = o
	k = ef
	goto a
bs:
	ip = m.Env.PyObject_SetItem(m, b, ea, y)
	a = m.M
	eb = ip
	goto bt
bu:
	iu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	iv = m.Env.PyList_Append(m, o, z)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ix = m.G9
	iy = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[528])))
	if iw != ix {
		goto bv
	}
	iz = m.Env.PyDict_SetItem(m, b, eg, z)
	a = m.M
	eh = iz
bw:
	ei = 0
	if ei <= eh {
		goto bx
	}
	f = 59
	d = e
	g = b
	h = ei
	i = c
	j = o
	k = z
	goto a
bv:
	iA = m.Env.PyObject_SetItem(m, b, eg, z)
	a = m.M
	eh = iA
	goto bw
bx:
	ej = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ej {
		goto U
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	at = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[529])))
	iC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[502])))
	iD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[484])))
	iE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[530])))
	J = Fn13082(m, at+874576, iB, iC, iD, iE)
	a = m.M
	if J == 0 {
		el = 0
		f = 63
		d = e
		g = b
		h = el
		i = c
		j = o
		k = el
		goto a
	}
	iF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iH = m.G9
	iI = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[531])))
	if iG != iH {
		goto by
	}
	iJ = m.Env.PyDict_SetItem(m, b, em, J)
	a = m.M
	en = iJ
bz:
	eo = 0
	if eo <= en {
		goto bA
	}
	f = 63
	d = e
	g = b
	h = eo
	i = c
	j = o
	k = J
	goto a
by:
	iK = m.Env.PyObject_SetItem(m, b, em, J)
	a = m.M
	en = iK
	goto bz
bA:
	ep = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ep {
		goto V
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eq
	if eq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	au = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[532])))
	iM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[502])))
	iN = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[484])))
	iO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[533])))
	K = Fn13082(m, au+874592, iL, iM, iN, iO)
	a = m.M
	if K == 0 {
		er = 0
		f = 66
		d = e
		g = b
		h = er
		i = c
		j = o
		k = er
		goto a
	}
	iP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iR = m.G9
	iS = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[534])))
	if iQ != iR {
		goto bB
	}
	iT = m.Env.PyDict_SetItem(m, b, es, K)
	a = m.M
	et = iT
bC:
	eu = 0
	if eu <= et {
		goto bD
	}
	f = 66
	d = e
	g = b
	h = eu
	i = c
	j = o
	k = K
	goto a
bB:
	iU = m.Env.PyObject_SetItem(m, b, es, K)
	a = m.M
	et = iU
	goto bC
bD:
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto W
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	av = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[535])))
	iW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[502])))
	iX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[484])))
	iY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[536])))
	A = Fn13082(m, av+874608, iV, iW, iX, iY)
	a = m.M
	if A == 0 {
		ex = 0
		f = 72
		d = e
		g = b
		h = ex
		i = c
		j = o
		k = ex
		goto a
	}
	iZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	i0 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bF
	ey = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ey {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ey + 1
bE:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i2 = m.G9
	i3 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[538])))
	if i1 != i2 {
		goto bF
	}
	i4 = m.Env.PyDict_SetItem(m, b, ez, A)
	a = m.M
	eA = i4
bG:
	eB = 0
	if eB <= eA {
		goto bH
	}
	f = 72
	d = e
	g = b
	h = eB
	i = c
	j = o
	k = A
	goto a
bF:
	i5 = m.Env.PyObject_SetItem(m, b, ez, A)
	a = m.M
	eA = i5
	goto bG
bH:
	eC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	aw = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[539])))
	i7 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[502])))
	i8 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[484])))
	i9 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[540])))
	L = Fn13082(m, aw+874624, i6, i7, i8, i9)
	a = m.M
	if L == 0 {
		eE = 0
		f = 113
		d = e
		g = b
		h = eE
		i = c
		j = o
		k = eE
		goto a
	}
	ja = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jc = m.G9
	jd = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[541])))
	if jb != jc {
		goto bI
	}
	je = m.Env.PyDict_SetItem(m, b, eF, L)
	a = m.M
	eG = je
bJ:
	eH = 0
	if eH <= eG {
		goto bK
	}
	f = 113
	d = e
	g = b
	h = eH
	i = c
	j = o
	k = L
	goto a
bI:
	jf = m.Env.PyObject_SetItem(m, b, eF, L)
	a = m.M
	eG = jf
	goto bJ
bK:
	eI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	ax = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[542])))
	jh = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[502])))
	ji = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[484])))
	jj = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[543])))
	N = Fn13082(m, ax+874640, jg, jh, ji, jj)
	a = m.M
	if N == 0 {
		eK = 0
		f = 124
		d = e
		g = b
		h = eK
		i = c
		j = o
		k = eK
		goto a
	}
	jk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jm = m.G9
	jn = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[544])))
	if jl != jm {
		goto bL
	}
	jo = m.Env.PyDict_SetItem(m, b, eL, N)
	a = m.M
	eM = jo
bM:
	eN = 0
	if eN <= eM {
		goto bN
	}
	f = 124
	d = e
	g = b
	h = eN
	i = c
	j = o
	k = N
	goto a
bL:
	jp = m.Env.PyObject_SetItem(m, b, eL, N)
	a = m.M
	eM = jp
	goto bM
bN:
	eO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eO {
		goto Z
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eP
	if eP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	ay = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[545])))
	jr = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[502])))
	js = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[484])))
	jt = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[546])))
	w = Fn13082(m, ay+874656, jq, jr, js, jt)
	a = m.M
	if w == 0 {
		eQ = 0
		f = 130
		d = e
		g = b
		h = eQ
		i = c
		j = o
		k = eQ
		goto a
	}
	ju = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	bG = 0
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[547])))
	eR = m.Env.PyObject_CallObject(m, jw, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = eR
	if eR == 0 {
		f = 130
		d = e
		g = b
		h = bG
		i = c
		j = o
		k = w
		goto a
	}
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[496])))
	O = Fn13078(m, jy)
	a = m.M
	if O == 0 {
		f = 130
		d = e
		g = b
		h = bG
		i = c
		j = o
		k = w
		goto a
	}
	jz = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[548])))
	jA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if eT == 0 {
		goto bO
	}
	jB = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, O, eS)
	a = m.M
	bH = jB
bP:
	if bH != 0 {
		goto bQ
	}
	f = 130
	d = e
	g = b
	h = O
	i = c
	j = o
	k = w
	goto a
bO:
	jC = m.Env.PyObject_GetAttr(m, O, eS)
	a = m.M
	bH = jC
	goto bP
bQ:
	eU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eU {
		goto aa
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eV
	if eV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	jD = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(jD)+8)) = bH
	jE = m.G2
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = jE + 8009
	jF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jG = m.G9
	jH = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[549])))
	if jF != jG {
		goto bR
	}
	jI = m.Env.PyDict_SetItem(m, b, eW, w)
	a = m.M
	eX = jI
bS:
	eY = 0
	if eY <= eX {
		goto bT
	}
	f = 130
	d = e
	g = b
	h = eY
	i = c
	j = o
	k = w
	goto a
bR:
	jJ = m.Env.PyObject_SetItem(m, b, eW, w)
	a = m.M
	eX = jJ
	goto bS
bT:
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto ab
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	az = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[550])))
	jL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[502])))
	jM = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[484])))
	jN = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[551])))
	P = Fn13082(m, az+874672, jK, jL, jM, jN)
	a = m.M
	if P == 0 {
		e1 = 0
		f = 160
		d = e
		g = b
		h = e1
		i = c
		j = o
		k = e1
		goto a
	}
	jO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jQ = m.G9
	jR = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[552])))
	if jP != jQ {
		goto bU
	}
	jS = m.Env.PyDict_SetItem(m, b, e2, P)
	a = m.M
	e3 = jS
bV:
	e4 = 0
	if e4 <= e3 {
		goto bW
	}
	f = 160
	d = e
	g = b
	h = e4
	i = c
	j = o
	k = P
	goto a
bU:
	jT = m.Env.PyObject_SetItem(m, b, e2, P)
	a = m.M
	e3 = jT
	goto bV
bW:
	e5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e5 {
		goto ac
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e6
	if e6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ac:
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[517])))
	Q = Fn13083(m, e, jV, c, b)
	a = m.M
	if Q == 0 {
		W = ap
		X = e
		Y = b
		Z = c
		aa = o
		goto e
	}
	jW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	Fn13085(m, o, Q)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e7 {
		goto ad
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e8
	if e8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	e9 = 0
	fa = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[484])))
	jY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[517])))
	jZ = m.Env.PyDict_SetItem(m, jX, jY, Q)
	a = m.M
	if !(e9 <= jZ) {
		f = ap
		d = e
		g = b
		h = 0
		i = c
		j = e9
		k = Q
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fb {
		goto ae
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fc
	if fc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fd {
		goto af
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	if fe != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
af:
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ff {
		goto ag
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fg
	if fg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto ah
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fi
	if fi != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto c
	}
	fj = 0
	fk = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[484])))
	j1 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[553])))
	j2 = m.Env.PyDict_SetItem(m, j0, j1, ah)
	a = m.M
	if !(fj <= j2) {
		a8 = 1
		a9 = 0
		ba = ah
		bb = fj
		goto r
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fl {
		goto d
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fm
	if fm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto d
am:
	ka = m.Env.PyErr_Occurred(m)
	a = m.M
	if ka != 0 {
		goto d
	}
	kb = m.G1
	kc = m.G3
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	m.Env.PyErr_SetString(m, kd, kb+25398)
	a = m.M
	goto d
ao:
	fS = 0
	goto ap
}
func Fn13159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, f9, b, bQ, bR, ba, bb, bS, bc, bT, bd, bU, be, ga, gb, bV int32
	var aI, bW, aJ, gc, bf, gd, aK, bX, bg, bh, bY, bi, bZ, aL, b0, ad int32
	var ge, b1, b2, gf, gg, gh, z, f, b3, d, b4, gi, bj, gj, ae, b5 int32
	var b6, gk, gl, gm, b7, s, gn, b8, gp, b9, gq, gr, D, ca, cb, cc int32
	var cd, ce, cf, gs, bk, gt, af, cg, ch, gu, gv, gw, ci, t, gx, cj int32
	var gy, ck, gz, gA, E, cl, cm, cn, co, cp, cq, gB, cr, gC, cs, gD int32
	var gE, F, aM, ct, cu, cv, cw, cx, gF, bl, gG, ag, cy, cz, gH, gI int32
	var gJ, cA, u, gK, cB, gL, cC, gM, gN, G, cD, cE, cF, cG, cH, cI int32
	var gO, cJ, gP, cK, gQ, gR, H, cL, gS, gT, cM, cN, cO, cP, cQ, gU int32
	var bm, gV, ah, cR, cS, gW, gX, gY, cT, v, gZ, cU, g0, cV, g1, g2 int32
	var U, cW, cX, g3, g4, q, cY, cZ, c0, c1, g5, g6, g7, g8, c2, c3 int32
	var c4, c5, c6, g9, c7, ha, c8, hb, hc, I, aN, c9, da, db, dc, hd int32
	var V, dd, he, hf, de, A, df, dg, bn, dh, hg, hh, di, hi, hj, hk int32
	var hl, bo, hm, hn, ai, dj, dk, dl, dm, dn, bp, do, e, ho, dp, hp int32
	var dq, hq, hr, J, dr, ds, dt, du, dv, bq, hs, ht, aO, dw, dx, dy int32
	var dz, hu, dA, hv, dB, hw, hx, g, dC, hy, aP, hz, hA, hB, dD, hC int32
	var dE, dF, hD, hE, hF, hG, dG, dH, hH, dI, dJ, hI, dK, hJ, dL, hK int32
	var dM, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, br, hV, dN, dO, hW int32
	var dP, dQ, hX, hY, hZ, dR, h0, dS, dT, h1, h2, dU, h3, h4, h5, dV int32
	var dW, h6, dX, h7, dY, h8, dZ, h9, ia, ib, ic, id, ie, ig, ih, ii int32
	var ij, r, bs, K, d0, d1, d2, d3, d4, d5, aj, o, c, ik, w, il int32
	var d6, im, bt, in, d7, x, io, ip, iq, ir, is, aQ, d8, d9, it, ak int32
	var bu, ea, bv, eb, ec, ed, ee, al, ef, eg, bw, bx, by, iu, iv, bz int32
	var eh, iw, ix, am, iy, iz, an, ei, ej, aR, ek, el, em, iA, bA, iB int32
	var ao, en, eo, iC, iD, iE, ep, y, iF, eq, iG, er, iH, iI, p, es int32
	var et, eu, ev, ew, ex, ey, iJ, ez, eA, aS, bB, eB, L, eC, eD, iK int32
	var iL, n, eE, eF, eG, eH, eI, eJ, iM, iN, iO, iP, eK, eL, eM, eN int32
	var l, eO, iQ, iR, eP, iS, eQ, eR, iT, iU, iV, iW, eS, eT, iX, iY int32
	var eU, iZ, eV, i0, eW, i1, i2, eX, i3, i4, eY, eZ, i5, e0, e1, i6 int32
	var i7, i8, e2, i9, e3, e4, ja, jb, e5, e6, jc, e7, jd, e8, je, e9 int32
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, N, bC, O, fa, fb, fc int32
	var fd, aT, bD, jp, fe, jq, ff, jr, js, bE, fg, fh, ap, aq, ar, as int32
	var at, au, av, aw, fi, fj, fk, aU, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var fl, fm, fn, fo, fp, fq, fr, aV, aW, aX, aY, aZ, a0, a1, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, W, X, Y, B, Z, aa, ab, fC int32
	var fD, ax, ay, az, aA, aB, aC, fE, fF, P, Q, R, S, T, fG, fH int32
	var fI, fJ, fK, fL, fM, h, i, j, k, fN, aD, aE, aF, C, fO, fP int32
	var fQ, fR, a2, fS, fT, a3, fU, fV, a4, fW, fX, fY, a5, jt, ju, jv int32
	var a6, fZ, f0, a7, f1, f2, a8, f3, f4, f5, aG, aH int32
	var jw, jx int64
	var jy, jz, f6, bN, jA, f7, bO, jB, ac, f8, bP, jC float64
	_, _, _, _, _, _, _ = ge, gh, hl, hT, ii, jn, jv
	a9 = 0
	f9 = m.G0
	b = f9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	bQ = m.G1
	jw = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jx
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == a9 {
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto w
	}
	if ba == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 58930
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 30434
	ge = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aZ
	}
	b1 = ad + 6331
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	if l2 < 2 {
		goto a1
	}
	b2 = 3
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	gf = m.G10
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ad+123345, b)
	a = m.M
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a7 == 0 {
		goto x
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f1 {
		goto x
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f2
	if f2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a8 == 0 {
		goto y
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f3 {
		goto y
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f4
	if f4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
y:
	f5 = m.G1
	Fn13086(m, f5+58801, 130, f5+1379)
	a = m.M
	aG = 0
	aH = b
j:
	m.G0 = aH + 160
	return aG
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a6 == 0 {
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fZ {
		goto i
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f0
	if f0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5 + 58930
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5 + 30434
	jt = m.G10
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_Format(m, ju, a5+123345, b+96)
	a = m.M
	goto w
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+148))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b3 + 1
a3:
	d = *(*int32)(unsafe.Add(a, uint32(b)+144))
	b4 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[484])))
	bj = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[496])))
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bj, gj)
	a = m.M
	if ae == 0 {
		goto a4
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b5 {
		s = ae
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b5 + 1
	s = ae
V:
	gn = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[548])))
	gp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if b9 == 0 {
		goto a5
	}
	gq = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, s, b8)
	a = m.M
	D = gq
a6:
	if D != 0 {
		goto a7
	}
	bF = s
	bG = 132
W:
	bH = 0
	bI = bF
	bJ = bG
X:
	bK = bH
	bL = bI
	bM = bJ
Y:
	fl = 0
	fm = bK
	fn = bL
	fo = fl
	fp = fl
	fq = bM
	fr = f
a8:
	aV = 0
	aW = fm
	aX = fn
	aY = fo
	aZ = fp
	a0 = fq
	a1 = fr
a9:
	fs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fs {
		W = aV
		X = aW
		Y = b
		B = aY
		Z = aZ
		aa = a0
		ab = a1
		goto k
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ft
	if ft != 0 {
		W = aV
		X = aW
		Y = b
		B = aY
		Z = aZ
		aa = a0
		ab = a1
		goto k
	}
	fu = aV
	fv = aW
	fw = aX
	fx = b
	fy = aY
	fz = aZ
	fA = a0
	fB = a1
ba:
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
	W = fu
	X = fv
	Y = fx
	B = fy
	Z = fz
	aa = fA
	ab = fB
k:
	if B == 0 {
		goto z
	}
	fC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fC {
		goto z
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fD
	if fD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if Z == 0 {
		P = W
		Q = X
		R = Y
		S = aa
		T = ab
		goto A
	}
	ax = W
	ay = X
	az = Y
	aA = Z
	aB = aa
	aC = ab
Z:
	fE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fE {
		P = ax
		Q = ay
		R = az
		S = aB
		T = aC
		goto A
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fF
	if fF != 0 {
		P = ax
		Q = ay
		R = az
		S = aB
		T = aC
		goto A
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	P = ax
	Q = ay
	R = az
	S = aB
	T = aC
A:
	if P != 0 {
		goto bb
	}
	h = Q
	i = T
	j = R
	k = S
a:
	fN = m.G1
	Fn13086(m, fN+58801, k, fN+1379)
	a = m.M
	aD = h
	aE = 0
	aF = i
	C = j
bc:
	if aD == 0 {
		goto B
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fO {
		goto B
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fP
	if fP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	if aF == 0 {
		goto C
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fQ {
		goto C
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fR
	if fR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+144))
	if a2 == 0 {
		goto D
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fS {
		goto D
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fT
	if fT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+148))
	if a3 == 0 {
		goto E
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fU {
		goto E
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fV
	if fV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+152))
	if a4 == 0 {
		aG = aE
		aH = C
		goto j
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fW {
		aG = aE
		aH = C
		goto j
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fX
	if fX != 0 {
		aG = aE
		aH = C
		goto j
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	aG = aE
	aH = C
	goto j
Q:
	switch l2 + -2 {
	case 0:
		bg = a9
		goto aa
	case 1:
		goto bd
	default:
		goto aY
	}
R:
	be = 0
	ga = m.G1
	gb = Fn13133(m, l3, l1+l2<<2, b+128, be, b+144, l2, ba, ga+58930, be)
	a = m.M
	if gb < be {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bV != 0 {
		aJ = bV
		goto be
	}
	aI = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bW {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bW + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = aI
be:
	if 1 < uint32(l2) {
		z = aJ
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if gc == 0 {
		fY = l2
		goto U
	}
	bf = l2 + 1
	if bf == 2 {
		z = aJ
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b+144+bf<<2)))
	if gd == 0 {
		fY = bf
		goto U
	}
	z = aJ
	goto e
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bU {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bU + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	goto R
T:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bT {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bT + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bc
	goto S
aX:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bS {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bS + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bb
	goto T
aa:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bY {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bY + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bZ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bZ + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	if bg != 0 {
		z = bg
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b0 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	z = aL
	goto e
bd:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bX {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bX + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	bg = aK
	goto aa
aZ:
	b1 = ad + 7301
	goto a0
a1:
	b2 = 2
	goto a2
ab:
	h = 0
	i = f
	j = b
	k = 132
	goto a
a4:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bn
	}
	gk = m.G11
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, b6, gl)
	a = m.M
	if gm == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	b7 = Fn13088(m, bj)
	a = m.M
	if b7 == 0 {
		goto ab
	}
	s = b7
	goto V
a5:
	gr = m.Env.PyObject_GetAttr(m, s, b8)
	a = m.M
	D = gr
	goto a6
ac:
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	h = fJ
	i = fK
	j = fL
	k = fM
	goto a
a7:
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto ad
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	cc = Fn13160(m, z, D)
	a = m.M
	if 0 <= cc {
		goto bo
	}
	ap = 0
	aq = D
	ar = 132
l:
	as = ap
	at = aq
	au = f
	av = 0
	aw = ar
ae:
	fi = *(*int32)(unsafe.Add(a, uint32(at)))
	if fi <= 1073741823 {
		goto bp
	}
	fj = 0
	W = fj
	X = as
	Y = b
	B = av
	Z = fj
	aa = aw
	ab = au
	goto k
bo:
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cd {
		goto af
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	if ce != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	if cc == 0 {
		goto bq
	}
	e = f
f:
	ho = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[556])))
	hp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if dq == 0 {
		goto br
	}
	hq = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, d, dp)
	a = m.M
	J = hq
bs:
	if J != 0 {
		goto bt
	}
	fh = 146
bu:
	h = 0
	i = e
	j = b
	k = fh
	goto a
ag:
	h = 0
	i = f
	j = b
	k = 134
	goto a
bq:
	cf = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[484])))
	bk = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[496])))
	gt = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gs, bk, gt)
	a = m.M
	if af == 0 {
		goto bv
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		t = af
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cg + 1
	t = af
ah:
	gx = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[557])))
	gy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if ck == 0 {
		goto bw
	}
	gz = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, t, cj)
	a = m.M
	E = gz
bx:
	if E != 0 {
		goto by
	}
	ap = 0
	aq = t
	ar = 134
	goto l
bv:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bz
	}
	gu = m.G11
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, ch, gv)
	a = m.M
	if gw == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	ci = Fn13088(m, bk)
	a = m.M
	if ci == 0 {
		goto ag
	}
	t = ci
	goto ah
bw:
	gA = m.Env.PyObject_GetAttr(m, t, cj)
	a = m.M
	E = gA
	goto bx
by:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto ai
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	cn = 0
	co = Fn13160(m, z, E)
	a = m.M
	if !(cn <= co) {
		bK = cn
		bL = E
		bM = 134
		goto Y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto aj
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	if co == 0 {
		goto bA
	}
	gB = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[556])))
	gC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if cs == 0 {
		goto bB
	}
	gD = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, d, cr)
	a = m.M
	F = gD
bC:
	if F != 0 {
		goto bD
	}
	h = 0
	i = f
	j = b
	k = 135
	goto a
ak:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = do
	goto f
bA:
	cx = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[484])))
	bl = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[496])))
	gG = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bl, gG)
	a = m.M
	if ag == 0 {
		goto bE
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		u = ag
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy + 1
	u = ag
al:
	gK = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[558])))
	gL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if cC == 0 {
		goto bF
	}
	gM = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, u, cB)
	a = m.M
	G = gM
bG:
	if G != 0 {
		goto bH
	}
	ap = 0
	aq = u
	ar = 136
	goto l
bB:
	gE = m.Env.PyObject_GetAttr(m, d, cr)
	a = m.M
	F = gE
	goto bC
bD:
	aM = Fn13161(m, F, f)
	a = m.M
	if aM == 0 {
		bF = F
		bG = 135
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ct {
		goto am
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cu
	if cu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		e = aM
		goto f
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		e = aM
		goto f
	}
	do = aM
	goto ak
an:
	h = 0
	i = f
	j = b
	k = 136
	goto a
bE:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bI
	}
	gH = m.G11
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_GivenExceptionMatches(m, cz, gI)
	a = m.M
	if gJ == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cA = Fn13088(m, bl)
	a = m.M
	if cA == 0 {
		goto an
	}
	u = cA
	goto al
bF:
	gN = m.Env.PyObject_GetAttr(m, u, cB)
	a = m.M
	G = gN
	goto bG
bH:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		goto ao
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	cF = 0
	cG = Fn13160(m, z, G)
	a = m.M
	if !(cF <= cG) {
		bK = cF
		bL = G
		bM = 136
		goto Y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cH {
		goto ap
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cI
	if cI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	if cG == 0 {
		goto bJ
	}
	gO = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[559])))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if cK == 0 {
		goto bK
	}
	gQ = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, d, cJ)
	a = m.M
	H = gQ
bL:
	if H != 0 {
		goto bM
	}
	h = 0
	i = f
	j = b
	k = 138
	goto a
aq:
	ap = 0
	aq = d
	ar = 139
	goto l
bJ:
	hd = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[560])))
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dd + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	de = 0
	A = m.Env.PyObject_VectorcallMethod(m, hf, b+128, int32(-2147483646), de)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		goto ar
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	bn = 143
	if A == 0 {
		h = de
		i = f
		j = b
		k = bn
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hg = m.G17
	if dh == hg {
		goto as
	}
	hh = m.G5
	if A == hh {
		goto as
	}
	di = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = di + 30500
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hi
	hj = m.G10
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, di+30205, b+32)
	a = m.M
	ap = 0
	aq = A
	ar = 143
	goto l
bK:
	gR = m.Env.PyObject_GetAttr(m, d, cJ)
	a = m.M
	H = gR
	goto bL
bM:
	cL = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[490])))
	cM = Fn13151(m, H, gT)
	a = m.M
	if !(cL <= cM) {
		bH = cL
		bI = H
		bJ = 138
		goto X
	}
	cN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cN {
		goto at
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cO
	if cO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	if cM == 0 {
		goto au
	}
bO:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cP + 1
bP:
	cQ = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[484])))
	bm = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[496])))
	gV = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bm, gV)
	a = m.M
	if ah == 0 {
		goto bQ
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cR {
		v = ah
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR + 1
	v = ah
av:
	gZ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[498])))
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if cV == 0 {
		goto bR
	}
	g1 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, v, cU)
	a = m.M
	U = g1
bS:
	if U != 0 {
		goto bT
	}
	as = 0
	at = d
	au = f
	av = v
	aw = 139
	goto ae
au:
	g9 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[559])))
	ha = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if c8 == 0 {
		goto bU
	}
	hb = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, d, c7)
	a = m.M
	I = hb
bV:
	if I != 0 {
		goto bW
	}
	h = 0
	i = f
	j = b
	k = 141
	goto a
bQ:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto bX
	}
	gW = m.G11
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, cS, gX)
	a = m.M
	if gY == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	cT = Fn13088(m, bm)
	a = m.M
	if cT == 0 {
		goto aq
	}
	v = cT
	goto av
bR:
	g2 = m.Env.PyObject_GetAttr(m, v, cU)
	a = m.M
	U = g2
	goto bS
bT:
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cW {
		goto aw
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	if cX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	q = m.Env.PyObject_VectorcallMethod(m, g4, b+128, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto ax
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		goto ay
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c1
	if c1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ay:
	if q == 0 {
		h = 0
		i = f
		j = b
		k = 139
		goto a
	}
	g5 = m.G31
	if q == g5 {
		goto az
	}
	g6 = m.G30
	if q == g6 {
		goto az
	}
	g7 = m.G5
	if q != g7 {
		goto bY
	}
az:
	g8 = m.G31
	c4 = base.B2i32(q == g8)
bZ:
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c5 {
		goto aA
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c6
	if c6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	if c4 != 0 {
		goto bO
	}
	goto au
bY:
	c2 = 0
	c3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if c2 <= c3 {
		c4 = c3
		goto bZ
	}
	bH = c2
	bI = q
	bJ = 139
	goto X
bU:
	hc = m.Env.PyObject_GetAttr(m, d, c7)
	a = m.M
	I = hc
	goto bV
bW:
	aN = Fn13161(m, I, f)
	a = m.M
	if aN == 0 {
		bF = I
		bG = 141
		goto W
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c9 {
		goto aB
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = da
	if da != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aB:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < db {
		e = aN
		goto f
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc == 0 {
		do = aN
		goto ak
	}
	e = aN
	goto f
as:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	hm = m.G25
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ai = Fn13089(m, hn, b+132, -2147483647)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dj {
		goto aC
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dk
	if dk != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	if ai == 0 {
		h = bo
		i = f
		j = b
		k = bn
		goto a
	}
	Fn13134(m, ai)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dl {
		h = bo
		i = f
		j = b
		k = bn
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dm
	dn = 143
	bp = 0
	if dm == bp {
		fI = ai
		fJ = bp
		fK = f
		fL = b
		fM = dn
		goto ac
	}
	h = bp
	i = f
	j = b
	k = dn
	goto a
br:
	hr = m.Env.PyObject_GetAttr(m, d, dp)
	a = m.M
	J = hr
	goto bs
bt:
	dr = 0
	ds = Fn13162(m, e, J)
	a = m.M
	if !(dr <= ds) {
		ax = dr
		ay = 0
		az = b
		aA = J
		aB = 146
		aC = e
		goto Z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dt {
		goto aD
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = du
	if du != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aD:
	if ds == 0 {
		goto b0
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dv + 1
b1:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	aO = m.Env.PyObject_VectorcallMethod(m, ht, b+128, int32(-2147483647), bq)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto aE
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dx
	if dx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	if aO != 0 {
		goto b2
	}
	h = bq
	i = e
	j = b
	k = 147
	goto a
g:
	fg = 0
	ax = fg
	ay = fg
	az = b
	aA = g
	aB = 149
	aC = e
	goto Z
h:
	o = 0
	c = aj
F:
	ik = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[490])))
	il = m.G5
	if w == il {
		goto aF
	}
	if c == w {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	im = m.G35
	if d6 != im {
		goto b3
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 15 < uint32(bt) {
		goto b4
	}
	in = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if base.F64_gt(ac, base.F64_convert_i32_s(in*(1-bt&3))) == 0 {
		goto b
	}
m:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ek + 1
b5:
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
b6:
	em = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[484])))
	bA = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[496])))
	iB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, iA, bA, iB)
	a = m.M
	if ao == 0 {
		goto b7
	}
	en = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < en {
		y = ao
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = en + 1
	y = ao
aG:
	iF = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[498])))
	iG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if er == 0 {
		goto b8
	}
	iH = m.T0[er].(func(*base.Module, int32, int32) int32)(m, y, eq)
	a = m.M
	p = iH
b9:
	if p != 0 {
		goto ca
	}
	ew = 0
	ex = y
cb:
	aV = ew
	aW = o
	aX = c
	aY = ex
	aZ = d
	a0 = 153
	a1 = c
	goto a9
aH:
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	aj = d5
	goto h
b0:
	hu = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[556])))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dB == 0 {
		goto cc
	}
	hw = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, d, dA)
	a = m.M
	g = hw
cd:
	if g != 0 {
		goto ce
	}
	fh = 149
	goto bu
b2:
	dy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dy {
		aj = e
		goto h
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dz
	if dz == 0 {
		d4 = aO
		d5 = e
		goto aH
	}
	aj = e
	goto h
cc:
	hx = m.Env.PyObject_GetAttr(m, d, dA)
	a = m.M
	g = hx
	goto cd
ce:
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hy = m.G35
	if dC != hy {
		goto cf
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hz = m.G35
	if aP != hz {
		goto cg
	}
	jy = *(*float64)(unsafe.Add(a, uint32(e)+8))
	jz = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hA = m.Env.PyFloat_FromDouble(m, base.F64_sub(jy, jz))
	a = m.M
	r = hA
c:
	if r == 0 {
		goto g
	}
	K = r
n:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		goto aI
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aI:
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d2 <= 1073741823 {
		goto ch
	}
	aj = K
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = bs + 1
	K = e
	goto n
cf:
	hU = m.G36
	if dC != hU {
		goto ci
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hV = m.G36
	if br != hV {
		goto cj
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dN) {
		goto ck
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dO) {
		goto aJ
	}
	hW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dP = hW * (1 - dO&3)
	if dP != 0 {
		goto cl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= dQ {
		K = e
		goto n
	}
	bs = dQ
	goto G
cg:
	hB = m.G36
	if aP != hB {
		goto cm
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dD) {
		goto cn
	}
	hC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dE = hC * (1 - dD&3)
	if dE != 0 {
		goto co
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if dF < 1073741824 {
		bs = dF
		goto G
	}
	K = e
	goto n
cm:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if hF&1 == 0 {
		goto H
	}
	hG = m.G35
	dG = *(*int32)(unsafe.Add(a, uint32(hG)+48))
	if dG == 0 {
		goto H
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if dH == 0 {
		goto H
	}
	hH = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	r = hH
	goto c
I:
	jA = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hE = m.Env.PyFloat_FromDouble(m, base.F64_sub(jA, bN))
	a = m.M
	r = hE
	goto c
co:
	bN = base.F64_convert_i32_s(dE)
	goto I
cn:
	f6 = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(f6, float64(-1)) != 0 {
		bN = f6
		goto I
	}
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		bN = float64(-1)
		goto I
	}
	goto g
H:
	dI = *(*int32)(unsafe.Add(a, uint32(aP)+48))
	if dI == 0 {
		goto o
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto o
	}
	hI = m.G41
	dK = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	if hI != dK {
		r = dK
		goto c
	}
	hJ = m.G41
	dL = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < dL {
		goto o
	}
	hK = m.G41
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = dM
	if dM != 0 {
		goto o
	}
	hL = m.G41
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15661
	hM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hN
	hQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	hR = m.G10
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_Format(m, hS, hQ+123706, b+64)
	a = m.M
	goto g
ci:
	ij = m.Env.PyNumber_InPlaceSubtract(m, e, g)
	a = m.M
	r = ij
	goto c
J:
	dV = *(*int32)(unsafe.Add(a, uint32(br)+48))
	if dV == 0 {
		goto p
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if dW == 0 {
		goto p
	}
	h6 = m.G41
	dX = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	if h6 != dX {
		r = dX
		goto c
	}
	h7 = m.G41
	dY = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < dY {
		goto p
	}
	h8 = m.G41
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = dZ
	if dZ != 0 {
		goto p
	}
	h9 = m.G41
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15661
	ia = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(e)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ib
	ie = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 128
	ig = m.G10
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, ie+123706, b+80)
	a = m.M
	goto g
cj:
	h2 = m.G35
	if br != h2 {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dU) {
		goto cp
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bO = base.F64_convert_i32_s(h3 * (1 - dU&3))
aK:
	jB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	h5 = m.Env.PyFloat_FromDouble(m, base.F64_sub(bO, jB))
	a = m.M
	r = h5
	goto c
aJ:
	h0 = m.G36
	dS = *(*int32)(unsafe.Add(a, uint32(h0)+48))
	if dS == 0 {
		goto J
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT == 0 {
		goto J
	}
	h1 = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	r = h1
	goto c
ck:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if hZ&1 == 0 {
		goto aJ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	if dR < 1073741824 {
		bs = dR
		goto G
	}
	K = e
	goto n
cl:
	hX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hY = m.Env.PyLong_FromSsize_t(m, hX*(1-dN&3)-dP)
	a = m.M
	r = hY
	goto c
cp:
	f7 = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(f7, float64(-1)) != 0 {
		bO = f7
		goto aK
	}
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 != 0 {
		goto g
	}
	bO = float64(-1)
	goto aK
ch:
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d3
	if d3 != 0 {
		aj = K
		goto h
	}
	d4 = e
	d5 = K
	goto aH
aL:
	jp = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[556])))
	jq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if ff == 0 {
		goto cq
	}
	jr = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, d, fe)
	a = m.M
	bE = jr
cr:
	if bE != 0 {
		aD = bD
		aE = bE
		aF = c
		C = b
		goto bc
	}
	h = bD
	i = c
	j = b
	k = 158
	goto a
b:
	bD = o
	goto aL
aM:
	h = o
	i = c
	j = b
	k = 152
	goto a
aN:
	fm = o
	fn = c
	fo = 0
	fp = d
	fq = 153
	fr = c
	goto a8
cs:
	as = n
	at = aT
	au = c
	av = 0
	aw = 156
	goto ae
q:
	if aR == 0 {
		goto b
	}
	goto m
aO:
	aR = base.B2i32(0 < ej)
	goto q
K:
	if an == 0 {
		goto b
	}
	if ak&2 != 0 {
		goto ct
	}
	ei = an
cu:
	ej = ei
	goto aO
cv:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	an = iy - iz
	goto K
r:
	if am < 0 {
		goto aM
	}
	aR = am
	goto q
aF:
	iw = m.Env.PyObject_RichCompare(m, c, w, int32(4))
	a = m.M
	ix = Fn13156(m, iw)
	a = m.M
	am = ix
	goto r
b3:
	it = m.G36
	if d6 != it {
		goto aF
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ak != bu {
		goto cw
	}
	al = int32(uint32(ak) >> 3)
cx:
	if al == 0 {
		goto b
	}
	if al == 1 {
		goto cv
	}
	ef = al << 2
	eg = 8
	bw = w + ef + eg
	bx = al
	by = c + ef + eg
cy:
	iu = *(*int32)(unsafe.Add(a, uint32(by)))
	iv = *(*int32)(unsafe.Add(a, uint32(bw)))
	bz = iu - iv
	if uint32(bx) < 2 {
		an = bz
		goto K
	}
	eh = -4
	if bz == 0 {
		bw = bw + eh
		bx = bx + -1
		by = by + eh
		goto cy
	}
	an = bz
	goto K
b4:
	if uint64(base.I64_reinterpret_f64(ac)<<1) < 18437736874454810624 {
		goto cz
	}
	if base.F64_gt(ac, float64(0)) == 0 {
		goto b
	}
	goto m
cz:
	d7 = bt & 3
	if base.F64_ge(ac, float64(0)) == 0 {
		goto cA
	}
	if 1 < uint32(d7) {
		goto m
	}
	if base.F64_lt(ac, float64(1.073741824e+09)) != 0 {
		goto b
	}
cB:
	x = m.Env.PyObject_RichCompare(m, c, w, int32(4))
	a = m.M
	if x == 0 {
		goto aM
	}
	io = m.G31
	if x == io {
		goto aP
	}
	ip = m.G30
	if x == ip {
		goto aP
	}
	iq = m.G5
	if x != iq {
		goto cC
	}
aP:
	ir = m.G31
	aQ = base.B2i32(x == ir)
cD:
	d8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d8 {
		am = aQ
		goto r
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d9
	if d9 != 0 {
		am = aQ
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	am = aQ
	goto r
cA:
	if d7 == 0 {
		goto b
	}
	if base.F64_gt(ac, float64(-1.073741824e+09)) != 0 {
		goto m
	}
	goto cB
cC:
	is = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aQ = is
	goto cD
cw:
	ea = 3
	bv = ak & ea
	eb = bu & ea
	if !(uint32(bv) <= uint32(eb)) {
		aR = 0
		goto q
	}
	if !(uint32(eb) <= uint32(bv)) {
		aR = 1
		goto q
	}
	ec = 3
	ed = int32(uint32(ak) >> (uint(ec) % 32))
	ee = (ed - int32(uint32(bu)>>(uint(ec)%32))) * (1 - bv)
	if ee != 0 {
		ej = ee
		goto aO
	}
	al = ed
	goto cx
ct:
	ei = 0 - an
	goto cu
b7:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto cE
	}
	iC = m.G11
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, eo, iD)
	a = m.M
	if iE == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	ep = Fn13088(m, bA)
	a = m.M
	if ep == 0 {
		goto aN
	}
	y = ep
	goto aG
b8:
	iI = m.Env.PyObject_GetAttr(m, y, eq)
	a = m.M
	p = iI
	goto b9
cF:
	if ev == 0 {
		goto cG
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ey + 1
cH:
	iJ = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = c
	bB = iJ
cI:
	if 1073741823 < bB {
		L = aS
		goto L
	}
	eB = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eB
	if eB != 0 {
		L = aS
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	L = aS
L:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto aQ
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eD
	if eD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	n = m.Env.PyObject_VectorcallMethod(m, iL, b+128, int32(-2147483646), int32(0))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		goto aR
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aR:
	eG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eG {
		goto aS
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eH
	if eH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aS:
	if n != 0 {
		goto cJ
	}
	h = o
	i = c
	j = b
	k = 153
	goto a
ca:
	es = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < es {
		goto aT
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = et
	if et != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aT:
	eu = 0
	ev = Fn13162(m, c, p)
	a = m.M
	if eu <= ev {
		goto cF
	}
	ew = p
	ex = eu
	goto cb
cG:
	ez = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ez <= 1073741823) {
		L = p
		goto L
	}
	eA = ez + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eA
	aS = p
	bB = eA
	goto cI
cJ:
	if o == 0 {
		goto M
	}
	eI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eI {
		goto M
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eJ
	if eJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	iM = m.G31
	if n == iM {
		goto aU
	}
	iN = m.G30
	if n == iN {
		goto aU
	}
	iO = m.G5
	if n != iO {
		goto cK
	}
aU:
	iP = m.G31
	eL = base.B2i32(n == iP)
cL:
	if eL == 0 {
		bD = n
		goto aL
	}
	eM = 156
	eN = m.Env.PyObject_Size(m, n)
	a = m.M
	if eN == -1 {
		h = n
		i = c
		j = b
		k = eM
		goto a
	}
	l = m.Env.PyLong_FromSsize_t(m, eN)
	a = m.M
	if l == 0 {
		h = n
		i = c
		j = b
		k = eM
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iQ = m.G35
	if eO != iQ {
		goto cM
	}
	iR = m.G5
	if l == iR {
		goto cN
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 15 < uint32(eP) {
		goto cO
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eQ = iS * (1 - eP&3)
	if eQ != 0 {
		goto cP
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if eR < 1073741824 {
		bC = eR
		goto N
	}
	O = c
s:
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		goto aV
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fb
	if fb != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aV:
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		o = n
		c = O
		goto F
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		o = n
		c = O
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = n
	c = O
	goto F
cK:
	eK = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= eK {
		eL = eK
		goto cL
	}
	h = n
	i = c
	j = b
	k = 154
	goto a
t:
	goto cs
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
	O = c
	goto s
d:
	if N == 0 {
		aT = l
		goto t
	}
	O = N
	goto s
cM:
	i3 = m.G36
	if eO != i3 {
		goto cQ
	}
	i4 = m.G5
	if l == i4 {
		goto O
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eY) {
		goto cR
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 15 < uint32(eZ) {
		goto aW
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e0 = i5 * (1 - eZ&3)
	if e0 != 0 {
		goto cS
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= e1 {
		O = c
		goto s
	}
	bC = e1
	goto N
cN:
	iV = m.G5
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(iW)+48))
	if eS == 0 {
		goto u
	}
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if eT == 0 {
		goto u
	}
	iX = m.G41
	iY = m.G5
	eU = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, c, iY)
	a = m.M
	if iX != eU {
		N = eU
		goto d
	}
	iZ = m.G41
	eV = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < eV {
		goto u
	}
	i0 = m.G41
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = eW
	if eW != 0 {
		goto u
	}
	i1 = m.G41
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
u:
	i2 = m.G1
	eX = m.G5
	Fn13154(m, c, eX, i2+123300, 1)
	a = m.M
	aT = eX
	goto t
P:
	jC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	iU = m.Env.PyFloat_FromDouble(m, base.F64_sub(jC, bP))
	a = m.M
	N = iU
	goto d
cP:
	bP = base.F64_convert_i32_s(eQ)
	goto P
cO:
	f8 = m.Env.PyLong_AsDouble(m, l)
	a = m.M
	if base.F64_ne(f8, float64(-1)) != 0 {
		bP = f8
		goto P
	}
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		bP = float64(-1)
		goto P
	}
	aT = l
	goto t
cQ:
	jo = m.Env.PyNumber_InPlaceSubtract(m, c, l)
	a = m.M
	N = jo
	goto d
O:
	jb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jb)+48))
	if e5 == 0 {
		goto v
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if e6 == 0 {
		goto v
	}
	jc = m.G41
	e7 = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	if jc != e7 {
		N = e7
		goto d
	}
	jd = m.G41
	e8 = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < e8 {
		goto v
	}
	je = m.G41
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = e9
	if e9 != 0 {
		goto v
	}
	jf = m.G41
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15661
	jg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jh
	jk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	jl = m.G10
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, jk+123706, b+48)
	a = m.M
	aT = l
	goto t
aW:
	i9 = m.G36
	e3 = *(*int32)(unsafe.Add(a, uint32(i9)+48))
	if e3 == 0 {
		goto O
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	if e4 == 0 {
		goto O
	}
	ja = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	N = ja
	goto d
cR:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if i8&1 == 0 {
		goto aW
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e2 < 1073741824 {
		bC = e2
		goto N
	}
	O = c
	goto s
cS:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i7 = m.Env.PyLong_FromSsize_t(m, i6*(1-eY&3)-e0)
	a = m.M
	N = i7
	goto d
cq:
	js = m.Env.PyObject_GetAttr(m, d, fe)
	a = m.M
	bE = js
	goto cr
bp:
	fk = fi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fk
	aU = 0
	if fk != 0 {
		W = aU
		X = as
		Y = b
		B = av
		Z = aU
		aa = aw
		ab = au
		goto k
	}
	fu = aU
	fv = as
	fw = at
	fx = b
	fy = av
	fz = aU
	fA = aw
	fB = au
	goto ba
bb:
	fG = *(*int32)(unsafe.Add(a, uint32(P)))
	if !(fG <= 1073741823) {
		h = Q
		i = T
		j = R
		k = S
		goto a
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fH
	if fH != 0 {
		h = Q
		i = T
		j = R
		k = S
		goto a
	}
	fI = P
	fJ = Q
	fK = T
	fL = R
	fM = S
	goto ac
}
