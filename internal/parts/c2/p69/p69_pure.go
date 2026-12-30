//go:build !arm64 && !amd64

package p69

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p68"
	"unsafe"
)

func Fn375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gq, b, cL, gr, bP, bQ, cM, bR, cN, gs, gt, cO, gu, cP, gv, cQ int32
	var bS, gw, bk, gx, gy, gz, bl, cR, cS, bm, cT, bT, bU, cU, gA, cV int32
	var gB, cW, W, l, cX, cY, gC, bV, gD, aP, cZ, aJ, gE, c0, c1, c2 int32
	var gF, gG, gH, bn, c3, c4, c5, c6, gI, gJ, gK, c7, af, gL, gM, bW int32
	var bX, c8, c9, da, db, aK, aQ, dc, dd, de, i, df, dg, dh, di, aR int32
	var gN, gO, gP, dj, gQ, dk, dl, dm, gR, aS, gS, gT, gU, gV, dn, do int32
	var dp, dq, bY, dr, ds, bZ, dt, du, dv, dw, gW, ag, dx, dy, dz, dA int32
	var gX, gY, gZ, g0, j, dB, dC, g1, dD, dE, dF, g2, aT, g3, g4, g5 int32
	var g6, dG, dH, dI, dJ, b0, dK, dL, b1, dM, dN, dO, dP, g7, ah, dQ int32
	var dR, dS, dT, g8, g9, ha, hb, c, aL, dU, dV, hc, hd, he, hf, dW int32
	var dX, dY, bo, dZ, d0, hg, b2, d1, hh, hi, d2, aU, d3, p, d4, hj int32
	var d5, hk, hl, hm, hn, aV, b3, d6, d7, ho, d8, hp, hq, hr, hs, ht int32
	var d9, hu, ea, hv, aW, hw, eb, aX, ec, ed, ee, an, hx, hy, q, ef int32
	var eg, aY, eh, ei, b4, hz, aZ, ej, a0, ek, el, hA, bp, em, en, eo int32
	var ep, eq, hB, b5, er, hC, hD, es, ai, g, f, hE, b6, et, hF, hG int32
	var k, b7, d, eu, hH, b8, hI, a1, ev, ew, hJ, hK, hL, ex, aj, hM int32
	var hN, b9, ca, ey, ez, eA, eB, eC, a2, eD, aM, J, eE, eF, eG, eH int32
	var eI, hO, hP, eJ, eK, eL, eM, eN, bq, hQ, eO, hR, cb, br, bs, bt int32
	var eP, bu, h, a3, K, e, ak, hS, hT, eQ, hU, cc, eR, cd, eS, ce int32
	var eT, cf, eU, eV, hV, hW, hX, eW, eX, o, bv, eY, eZ, hY, hZ, h0 int32
	var h1, e0, e1, e2, az, h2, e3, e4, e5, e6, e7, e8, e9, fa, h3, cg int32
	var fb, h4, h5, bw, fc, fd, fe, ff, ao, fg, ch, h6, fh, fi, a4, h7 int32
	var al, fj, fk, fl, fm, fn, bx, fo, h8, h9, fp, fq, fr, y, r, n int32
	var ia, ib, ic, id, fs, ie, ig, ih, ii, ij, ft, fu, by, fv, ik, il int32
	var im, fw, in, io, aN, fx, fy, fz, aO, fA, fB, fC, fD, bz, fE, fF int32
	var fG, fH, ci, bA, fI, fJ, cj, ap, fK, ck, ip, fL, a5, iq, bB, fM int32
	var fN, fO, fP, fQ, fR, ir, is, it, iu, iv, iw, ix, iy, iz, iA, fS int32
	var fT, cl, cm, cn, a6, fU, L, N, O, P, Q, R, S, T, U, V int32
	var co, fV, fW, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, z, A, B int32
	var C, D, E, F, G, H, I, fX, fY, aq, ar, as, at, au, av, aw int32
	var ax, ay, fZ, f0, X, Y, Z, aa, ab, ac, ad, ae, f1, cp, bh, s int32
	var t, u, v, w, x, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var f2, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, f3, f4, aA, aB, aC, am, aD, aE, aF, aG int32
	var aH, aI, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, bN, gl, gm, bO, gn, gp, bi, bj int32
	var iB int64
	_, _, _, _, _, _ = gz, gE, gH, ij, iv, iA
	gq = m.G0
	b = gq - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	cL = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gr
	iB = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iB
	if l3 == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bP < 0 {
		goto p
	}
	if bP == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 45017
	gE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aQ
	}
	c0 = aJ + 6745
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c0
	if l2 < 1 {
		goto aS
	}
	c1 = 2
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	if l2 < 1 {
		goto aU
	}
	c2 = aJ + 27635
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c2
	gF = m.G15
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, aJ+124861, b)
	a = m.M
g:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bn == 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c3 {
		goto q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = c4
	if c4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
q:
	c5 = m.G1
	Fn249(m, c5+45010, 137, c5+3523)
	a = m.M
	bi = b
	bj = 0
h:
	m.G0 = bi + 128
	return bj
i:
	if aH == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aG == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if aE == 0 {
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f9 {
		goto t
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ga
	if ga != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
t:
	if aC == 0 {
		goto u
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gb {
		goto u
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gc
	if gc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
u:
	if aI == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gd {
		goto v
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ge
	if ge != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if aF == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gf {
		goto w
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gg
	if gg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gh {
		goto x
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gi
	if gi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if aB == 0 {
		goto y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gj {
		goto y
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gk
	if gk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(am)+120))
	if bN == 0 {
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gl {
		goto z
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gm
	if gm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	bO = *(*int32)(unsafe.Add(a, uint32(am)+124))
	if bO == 0 {
		bi = am
		bj = aD
		goto h
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gn {
		bi = am
		bj = aD
		goto h
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gp
	if gp != 0 {
		bi = am
		bj = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bi = am
	bj = aD
	goto h
L:
	f3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f3 {
		aA = bC
		aB = bD
		aC = bE
		am = bF
		aD = bG
		aE = bH
		aF = bJ
		aG = bK
		aH = bL
		aI = bM
		goto i
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = f4
	if f4 != 0 {
		aA = bC
		aB = bD
		aC = bE
		am = bF
		aD = bG
		aE = bH
		aF = bJ
		aG = bK
		aH = bL
		aI = bM
		goto i
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	aA = bC
	aB = bD
	aC = bE
	am = bF
	aD = bG
	aE = bH
	aF = bJ
	aG = bK
	aH = bL
	aI = bM
	goto i
M:
	if cG == 0 {
		aA = cB
		aB = cC
		aC = cD
		am = b
		aD = cE
		aE = cF
		aF = cH
		aG = cI
		aH = cJ
		aI = cK
		goto i
	}
	bC = cB
	bD = cC
	bE = cD
	bF = b
	bG = cE
	bH = cF
	bI = cG
	bJ = cH
	bK = cI
	bL = cJ
	bM = cK
	goto L
A:
	f2 = m.G1
	Fn249(m, f2+45010, cy, f2+3523)
	a = m.M
	cB = cr
	cC = cs
	cD = ct
	cE = 0
	cF = cu
	cG = cv
	cH = cw
	cI = cx
	cJ = cz
	cK = cA
	goto M
a:
	cq = 0
	cr = cq
	cs = l
	ct = s
	cu = t
	cv = u
	cw = cq
	cx = v
	cy = w
	cz = x
	cA = cq
	goto A
N:
	bh = 0
	s = bh
	t = bh
	u = bh
	v = bh
	w = 138
	x = bh
	goto a
B:
	gL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gM = m.G12
	if gL == gM {
		goto aW
	}
	aK = 0
	aQ = af
	dc = b + 108
	dd = -2147483648
aX:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	i = Fn253(m, aQ, dc, dd)
	a = m.M
	if aK == de {
		goto C
	}
	df = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < df {
		goto C
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dg
	if dg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
C:
	dh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dh {
		goto O
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = di
	if di != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
O:
	if i != 0 {
		goto aY
	}
	aR = 0
	s = aR
	t = aR
	u = aR
	v = aR
	w = 138
	x = aR
	goto a
aZ:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto a0
	}
	gI = m.G22
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, c6, gJ)
	a = m.M
	if gK == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	c7 = Fn269(m, bV)
	a = m.M
	if c7 == 0 {
		goto N
	}
	af = c7
	goto B
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cX + 1
a1:
	cY = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[2])))
	bV = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[3])))
	gD = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bV, gD)
	a = m.M
	if aP == 0 {
		goto aZ
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cZ {
		af = aP
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cZ + 1
	af = aP
	goto B
I:
	switch l2 + -1 {
	case 0:
		bT = 0
		goto P
	case 1:
		goto a2
	default:
		goto aP
	}
p:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bl == 0 {
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cR {
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = cS
	if cS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto g
J:
	gs = m.G1
	gt = Fn346(m, l3, l1+l2<<2, b+104, b+120, l2, bP, gs+45017)
	a = m.M
	if gt < 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cO != 0 {
		bS = cO
		goto a3
	}
	gu = m.G17
	cP = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < cP {
		goto a4
	}
	gv = m.G17
	*(*int32)(unsafe.Add(a, uint32(gv))) = cP + 1
a4:
	cQ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	bS = cQ
a3:
	if l2 != 0 {
		W = bS
		goto j
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gw != 0 {
		W = bS
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk + 45017
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk + 125320
	gx = m.G15
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, bk+124861, b+80)
	a = m.M
	goto p
K:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cN {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cN + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	goto J
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cM + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	goto K
P:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cU {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cU + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	if bT != 0 {
		W = bT
		goto j
	}
	gA = m.G17
	cV = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < cV {
		goto a8
	}
	gB = m.G17
	*(*int32)(unsafe.Add(a, uint32(gB))) = cV + 1
a8:
	cW = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	W = cW
	goto j
a2:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cT + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	bT = bm
	goto P
aQ:
	c0 = aJ + 7219
	goto aR
aS:
	c1 = 1
	goto aT
aU:
	c2 = aJ + 125320
	goto aV
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c8 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c8 + 1
ba:
	c9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < c9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c9 + 1
bb:
	da = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = db
	if db != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Q:
	aK = bX
	aQ = bW
	dc = b + 104
	dd = 1
	goto aX
aY:
	gN = m.G5
	gO = m.G17
	gP = m.G18
	dj = base.B2i32(W == gP) | (base.B2i32(W == gO) | base.B2i32(W == gN))
	if dj != 1 {
		goto bc
	}
	gQ = m.G18
	dm = base.B2i32(W == gQ)
bd:
	if dm == 0 {
		goto R
	}
	gR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[4])))
	gS = m.G18
	if aS == gS {
		goto S
	}
	gT = m.G17
	if aS == gT {
		goto S
	}
	gU = m.G5
	if aS != gU {
		goto be
	}
S:
	gV = m.G18
	dp = base.B2i32(aS == gV)
bf:
	if dp == 0 {
		goto R
	}
	dq = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[4])))
	dr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741824 <= dr {
		ag = bY
		goto T
	}
	du = bY
	dv = dr
	dw = dq + 949760
bg:
	*(*int32)(unsafe.Add(a, uint32(du))) = dv + 1
	gW = *(*int32)(unsafe.Add(a, uint32(dw)))
	ag = gW
T:
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+52))
	dz = *(*int32)(unsafe.Add(a, uint32(dx)+56))
	if dz == 0 {
		goto U
	}
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if dA == 0 {
		goto U
	}
	gX = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, i, ag)
	a = m.M
	j = gX
V:
	if j != 0 {
		goto bh
	}
	cl = ag
	cm = 0
	cn = 139
bi:
	a6 = 0
	if cl != 0 {
		L = a6
		N = l
		O = cl
		P = a6
		Q = cm
		R = cn
		S = 0
		T = a6
		U = a6
		V = a6
		goto d
	}
	fU = 0
	s = fU
	t = fU
	u = i
	v = cm
	w = cn
	x = j
	goto a
W:
	cp = 0
	s = cp
	t = cp
	u = i
	v = cp
	w = 139
	x = f1
	goto a
bc:
	dk = 0
	dl = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if dl < dk {
		f1 = dk
		goto W
	}
	dm = dl
	goto bd
R:
	ds = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[5])))
	dt = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dt {
		ag = bZ
		goto T
	}
	du = bZ
	dv = dt
	dw = ds + 950876
	goto bg
be:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if do < dn {
		f1 = dn
		goto W
	}
	dp = do
	goto bf
U:
	if dy == 0 {
		goto bj
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	if gY != 0 {
		gZ = Fn376(m, i, ag)
		a = m.M
		j = gZ
		goto V
	}
bj:
	g0 = Fn377(m, i, ag)
	a = m.M
	j = g0
	goto V
c:
	cr = X
	cs = Y
	ct = ae
	cu = ac
	cv = i
	cw = Z
	cx = aa
	cy = ab
	cz = j
	cA = ad
	goto A
e:
	if as == 0 {
		X = aq
		Y = ar
		Z = at
		aa = au
		ab = av
		ac = aw
		ad = ax
		ae = ay
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fZ {
		X = aq
		Y = ar
		Z = at
		aa = au
		ab = av
		ac = aw
		ad = ax
		ae = ay
		goto c
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f0
	if f0 != 0 {
		X = aq
		Y = ar
		Z = at
		aa = au
		ab = av
		ac = aw
		ad = ax
		ae = ay
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	X = aq
	Y = ar
	Z = at
	aa = au
	ab = av
	ac = aw
	ad = ax
	ae = ay
	goto c
b:
	fX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fX {
		aq = z
		ar = A
		as = B
		at = C
		au = D
		av = E
		aw = F
		ax = G
		ay = H
		goto e
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fY
	if fY != 0 {
		aq = z
		ar = A
		as = B
		at = C
		au = D
		av = E
		aw = F
		ax = G
		ay = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aq = z
	ar = A
	as = B
	at = C
	au = D
	av = E
	aw = F
	ax = G
	ay = H
	goto e
k:
	if bg == 0 {
		aq = a7
		ar = a8
		as = a9
		at = ba
		au = bb
		av = bc
		aw = bd
		ax = be
		ay = bf
		goto e
	}
	z = a7
	A = a8
	B = a9
	C = ba
	D = bb
	E = bc
	F = bd
	G = be
	H = bf
	I = bg
	goto b
d:
	co = 0
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		a7 = L
		a8 = N
		a9 = co
		ba = P
		bb = Q
		bc = R
		bd = S
		be = T
		bf = U
		bg = V
		goto k
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		a7 = L
		a8 = N
		a9 = co
		ba = P
		bb = Q
		bc = R
		bd = S
		be = T
		bf = U
		bg = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	a7 = L
	a8 = N
	a9 = co
	ba = P
	bb = Q
	bc = R
	bd = S
	be = T
	bf = U
	bg = V
	goto k
bh:
	dB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dB {
		goto X
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dC
	if dC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	if dj == 0 {
		goto bk
	}
	g1 = m.G18
	dF = base.B2i32(W == g1)
bl:
	if dF == 0 {
		goto Y
	}
	g2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[6])))
	g3 = m.G18
	if aT == g3 {
		goto Z
	}
	g4 = m.G17
	if aT == g4 {
		goto Z
	}
	g5 = m.G5
	if aT != g5 {
		goto bm
	}
Z:
	g6 = m.G18
	dI = base.B2i32(aT == g6)
bn:
	if dI == 0 {
		goto Y
	}
	dJ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[6])))
	dK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= dK {
		ah = b0
		goto aa
	}
	dN = dJ + 949756
	dO = dK
	dP = b0
bo:
	*(*int32)(unsafe.Add(a, uint32(dP))) = dO + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(dN)))
	ah = g7
aa:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+52))
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+56))
	if dS == 0 {
		goto ab
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT == 0 {
		goto ab
	}
	g8 = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	c = g8
ac:
	if c != 0 {
		goto bp
	}
	aL = 0
	aq = aL
	ar = l
	as = ah
	at = aL
	au = aL
	av = 140
	aw = aL
	ax = aL
	ay = aL
	goto e
ad:
	fT = 0
	s = fT
	t = fT
	u = i
	v = fS
	w = 140
	x = j
	goto a
bk:
	dD = 0
	dE = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if dE < dD {
		fS = dD
		goto ad
	}
	dF = dE
	goto bl
Y:
	dL = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[7])))
	dM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dM {
		ah = b1
		goto aa
	}
	dN = dL + 948892
	dO = dM
	dP = b1
	goto bo
bm:
	dG = 0
	dH = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if dH < dG {
		fS = dG
		goto ad
	}
	dI = dH
	goto bn
ab:
	if dR == 0 {
		goto bq
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	if g9 != 0 {
		ha = Fn376(m, i, ah)
		a = m.M
		c = ha
		goto ac
	}
bq:
	hb = Fn377(m, i, ah)
	a = m.M
	c = hb
	goto ac
bp:
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto ae
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ae:
	hc = m.G18
	if c == hc {
		goto af
	}
	hd = m.G17
	if c == hd {
		goto af
	}
	he = m.G5
	if c != he {
		goto br
	}
af:
	hf = m.G18
	dY = base.B2i32(c == hf)
bs:
	if dY != 0 {
		goto bt
	}
	bo = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bo != 0 {
		goto bu
	}
	dZ = 0
	s = dZ
	t = dZ
	u = i
	v = c
	w = 142
	x = j
	goto a
br:
	dW = 0
	dX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dW <= dX {
		dY = dX
		goto bs
	}
	s = 0
	t = dW
	u = i
	v = c
	w = 141
	x = j
	goto a
bt:
	d3 = 1
	p = Fn378(m, l, -1, d3)
	a = m.M
	if p != 0 {
		goto bv
	}
	d4 = 0
	s = d4
	t = d4
	u = i
	v = c
	w = 143
	x = j
	goto a
bu:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d0 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = l
	hg = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[8])))
	d1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < d1 {
		d2 = b2
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = d1 + 1
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[8])))
	d2 = hi
bx:
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = d2
	aU = 0
	bC = aU
	bD = l
	bE = aU
	bF = b
	bG = bo
	bH = aU
	bI = i
	bJ = aU
	bK = c
	bL = j
	bM = aU
	goto L
bv:
	hj = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[9])))
	if p == d5 {
		aX = d3
		goto l
	}
	hk = m.G5
	if p == hk {
		aX = 0
		goto l
	}
	hl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hm = m.G27
	if hl != hm {
		goto by
	}
	hn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if hn != 1 {
		goto bz
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b3 = aV & 32
	d6 = int32(uint32(aV)>>2) & 7
	if d6 == 1 {
		goto bA
	}
	if d6 != 2 {
		goto bB
	}
	if b3 == 0 {
		goto bC
	}
	if aV&64 != 0 {
		goto bD
	}
	d7 = 28
bE:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(p+d7))))
	aW = ho
m:
	if aW == 32 {
		aX = 1
		goto l
	}
bz:
	aX = 0
l:
	ec = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ec {
		goto ag
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ed
	if ed != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	if aX == 0 {
		goto bF
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ee + 1
bG:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	q = m.Env.PyObject_VectorcallMethod(m, hy, b+104, int32(-2147483647), an)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto ah
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	if q != 0 {
		goto bH
	}
	s = an
	t = 0
	u = i
	v = c
	w = 144
	x = j
	goto a
by:
	hw = m.Env.PyObject_RichCompare(m, p, d5, int32(2))
	a = m.M
	eb = Fn363(m, hw)
	a = m.M
	if 0 <= eb {
		aX = eb
		goto l
	}
	cl = p
	cm = c
	cn = 143
	goto bi
bB:
	if b3 == 0 {
		goto bI
	}
	if aV&64 != 0 {
		goto bJ
	}
	d9 = 28
bK:
	ea = p + d9
bL:
	hv = *(*int32)(unsafe.Add(a, uint32(ea)))
	aW = hv
	goto m
bC:
	hs = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(hs))))
	aW = ht
	goto m
bA:
	if b3 == 0 {
		goto bM
	}
	if aV&64 != 0 {
		goto bN
	}
	d8 = 28
bO:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(p+d8))))
	aW = hp
	goto m
bD:
	d7 = 20
	goto bE
bM:
	hq = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	aW = hr
	goto m
bN:
	d8 = 20
	goto bO
bI:
	hu = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ea = hu
	goto bL
bJ:
	d9 = 20
	goto bK
ai:
	X = b7
	Y = ai
	Z = d
	aa = c
	ab = 151
	ac = g
	ad = k
	ae = f
	goto c
aj:
	iw = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iw
	ix = m.G1
	iy = m.G15
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, ix+65850, b+64)
	a = m.M
	s = an
	t = q
	u = i
	v = c
	w = aY
	x = j
	goto a
n:
	hE = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[11])))
	et = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < et {
		k = b6
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = et + 1
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[11])))
	k = hG
bP:
	b7 = 0
	d = m.Env.PyList_New(m, b7)
	a = m.M
	if d != 0 {
		goto bQ
	}
	cr = b7
	cs = ai
	ct = f
	cu = g
	cv = i
	cw = 0
	cx = c
	cy = 150
	cz = j
	cA = k
	goto A
bF:
	hB = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[11])))
	er = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < er {
		es = b5
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = er + 1
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[11])))
	es = hD
bR:
	ai = l
	g = 0
	f = es
	goto n
bH:
	aY = 145
	eh = m.Env.PyObject_Size(m, q)
	a = m.M
	if eh == -1 {
		s = an
		t = q
		u = i
		v = c
		w = aY
		x = j
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ei)+56))
	if b4 == 0 {
		goto aj
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if hz == 0 {
		goto aj
	}
	aZ = m.Env.PyLong_FromSsize_t(m, eh)
	a = m.M
	if aZ == 0 {
		s = an
		t = q
		u = i
		v = c
		w = aY
		x = j
		goto a
	}
	ej = m.G5
	a0 = m.Env.PySlice_New(m, aZ, ej, ej)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ek {
		goto ak
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = el
	if el != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ak:
	if a0 == 0 {
		s = an
		t = q
		u = i
		v = c
		w = aY
		x = j
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	bp = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, l, a0)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < em {
		goto al
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = en
	if en != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
al:
	if bp == 0 {
		s = an
		t = q
		u = i
		v = c
		w = aY
		x = j
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eo {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eo + 1
bS:
	ep = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(ep <= 1073741823) {
		ai = q
		g = q
		f = bp
		goto n
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eq
	if eq != 0 {
		ai = q
		g = q
		f = bp
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ai = q
	g = q
	f = bp
	goto n
bQ:
	eu = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[2])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[12])))
	hI = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, hH, b8, hI)
	a = m.M
	if a1 == 0 {
		goto bT
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ev {
		aj = a1
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ev + 1
	aj = a1
am:
	hM = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hN = m.G12
	if hM == hN {
		goto bU
	}
	eC = -2147483647
	a2 = aj
	eD = b + 108
	aM = 0
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	J = Fn253(m, a2, eD, eC)
	a = m.M
	if aM == 0 {
		goto D
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		goto D
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	eG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eG {
		goto an
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eH
	if eH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	if J != 0 {
		goto bW
	}
	X = 0
	Y = ai
	Z = d
	aa = c
	ab = 151
	ac = g
	ad = k
	ae = f
	goto c
bT:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto bX
	}
	hJ = m.G22
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, ew, hK)
	a = m.M
	if hL == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	ex = Fn269(m, b8)
	a = m.M
	if ex == 0 {
		goto ai
	}
	aj = ex
	goto am
bU:
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ey {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ey + 1
bY:
	ez = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ez {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ez + 1
bZ:
	eA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eA {
		goto ao
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	eC = 2
	a2 = b9
	eD = b + 104
	aM = ca
	goto bV
bW:
	eI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hO = m.G14
	if eI == hO {
		goto b0
	}
	hP = m.G13
	if eI != hP {
		goto b1
	}
b0:
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if eJ <= 1073741823 {
		goto b2
	}
	bu = 0
	h = J
	a3 = 0
E:
	K = 0
	e = ai
	ak = bu
F:
	if a3 != 0 {
		goto b3
	}
	hS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hT = m.G14
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hS != hT {
		goto b4
	}
	if eQ <= ak {
		goto o
	}
	hU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(hU+ak<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(cc)))
	if eR < 1073741824 {
		ce = cc
		eT = eR
		goto ap
	}
	cf = cc
aq:
	o = cf
	bv = ak + 1
b5:
	if K == 0 {
		goto G
	}
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eY {
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eZ
	if eZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	hY = m.G18
	if e == hY {
		goto ar
	}
	hZ = m.G17
	if e == hZ {
		goto ar
	}
	h0 = m.G5
	if e != h0 {
		goto b6
	}
ar:
	h1 = m.G18
	e2 = base.B2i32(e == h1)
b7:
	if e2 == 0 {
		goto as
	}
	az = Fn378(m, e, -1, 1)
	a = m.M
	if az != 0 {
		goto b8
	}
	z = o
	A = e
	B = 0
	C = d
	D = c
	E = 152
	F = g
	G = k
	H = f
	I = h
	goto b
at:
	if 1073741823 < cb {
		bu = br
		h = bs
		a3 = bt
		goto E
	}
	eP = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eP
	if eP != 0 {
		bu = br
		h = bs
		a3 = bt
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bu = br
	h = bs
	a3 = bt
	goto E
b1:
	eM = 151
	eN = 0
	bq = m.Env.PyObject_GetIter(m, J)
	a = m.M
	if bq != 0 {
		goto b9
	}
	L = eN
	N = ai
	O = J
	P = d
	Q = c
	R = eM
	S = g
	T = k
	U = f
	V = 0
	goto d
b2:
	eK = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = eK
	eL = 0
	cb = eK
	br = eL
	bs = J
	bt = eL
	goto at
b9:
	hQ = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	if eO == 0 {
		L = eN
		N = ai
		O = J
		P = d
		Q = c
		R = eM
		S = g
		T = k
		U = f
		V = bq
		goto d
	}
	hR = *(*int32)(unsafe.Add(a, uint32(J)))
	cb = hR
	br = -1
	bs = bq
	bt = eO
	goto at
ca:
	ir = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ir
	is = m.G1
	it = m.G15
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, is+65850, b+48)
	a = m.M
	z = o
	A = e
	B = ap
	C = d
	D = c
	E = cj
	F = g
	G = k
	H = f
	I = h
	goto b
au:
	fI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fI {
		goto av
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fJ
	if fJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	cj = 158
	ap = m.Env.PyNumber_Negative(m, o)
	a = m.M
	if ap != 0 {
		goto cb
	}
	z = o
	A = e
	B = 0
	C = d
	D = c
	E = cj
	F = g
	G = k
	H = f
	I = h
	goto b
aw:
	if ft == 0 {
		goto ax
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fu <= by {
		goto ay
	}
	if by <= fu>>1 {
		goto ay
	}
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fv + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by + 1
	ik = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ik+by<<2))) = n
ax:
	im = m.Env.PyList_Reverse(m, d)
	a = m.M
	if im != -1 {
		goto cd
	}
	X = y
	Y = n
	Z = d
	aa = c
	ab = 161
	ac = g
	ad = r
	ae = f
	goto c
az:
	ie = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ie
	ig = m.G1
	ih = m.G15
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, ig+65850, b+32)
	a = m.M
	L = o
	N = e
	O = ao
	P = d
	Q = c
	R = 157
	S = g
	T = k
	U = f
	V = h
	goto d
ce:
	L = o
	N = e
	O = az
	P = d
	Q = c
	R = 152
	S = g
	T = k
	U = f
	V = h
	goto d
f:
	ia = m.G18
	if n == ia {
		goto aA
	}
	ib = m.G17
	if n == ib {
		goto aA
	}
	ic = m.G5
	if n != ic {
		goto cf
	}
aA:
	id = m.G18
	ft = base.B2i32(n == id)
	goto aw
aB:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = fp
	r = fq
	n = fr
	goto f
o:
	eW = *(*int32)(unsafe.Add(a, uint32(h)))
	if eW <= 1073741823 {
		goto cg
	}
	y = K
	r = k
	n = e
	goto f
b3:
	eU = m.T0[a3].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if eU != 0 {
		o = eU
		bv = ak
		goto b5
	}
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto o
	}
	hV = m.G25
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = Fn270(m, eV, hW)
	a = m.M
	if hX != 0 {
		goto ch
	}
	z = K
	A = e
	B = 0
	C = d
	D = c
	E = 151
	F = g
	G = k
	H = f
	I = h
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(ce))) = eT + 1
	cf = ce
	goto aq
b4:
	if eQ <= ak {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h+16+ak<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eS {
		cf = cd
		goto aq
	}
	ce = cd
	eT = eS
	goto ap
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cg:
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eX
	if eX != 0 {
		y = K
		r = k
		n = e
		goto f
	}
	fp = K
	fq = k
	fr = e
	goto aB
b6:
	e0 = 0
	e1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if e0 <= e1 {
		e2 = e1
		goto b7
	}
	z = o
	A = e
	B = e0
	C = d
	D = c
	E = 152
	F = g
	G = k
	H = f
	I = h
	goto b
ci:
	ao = m.Env.PyNumber_Negative(m, o)
	a = m.M
	if ao != 0 {
		goto cj
	}
	z = o
	A = e
	B = 0
	C = d
	D = c
	E = 157
	F = g
	G = k
	H = f
	I = h
	goto b
as:
	e8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e8 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e8 + 1
ck:
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e9 {
		goto aC
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fa
	if fa != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	h3 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[11])))
	fb = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fb {
		bw = cg
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fb + 1
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[11])))
	bw = h5
cl:
	fc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fc {
		goto aD
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fd
	if fd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if fe <= 1073741823 {
		goto cm
	}
	y = o
	r = e
	n = bw
	goto f
b8:
	h2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[13])))
	if az != e3 {
		goto cn
	}
	e5 = 1
co:
	e6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e6 {
		goto aE
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e7
	if e7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	if e5 != 0 {
		goto ci
	}
	goto as
cn:
	e4 = m.Env.PyUnicode_Contains(m, e3, az)
	a = m.M
	if e4 < 0 {
		goto ce
	}
	e5 = base.B2i32(e4 != 0)
	goto co
cm:
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff == 0 {
		fp = o
		fq = e
		fr = bw
		goto aB
	}
	y = o
	r = e
	n = bw
	goto f
cj:
	fg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fg)+56))
	if ch == 0 {
		goto az
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if h6 == 0 {
		goto az
	}
	fh = 157
	fi = m.G5
	a4 = m.Env.PySlice_New(m, ao, fi, fi)
	a = m.M
	if a4 == 0 {
		L = o
		N = e
		O = ao
		P = d
		Q = c
		R = fh
		S = g
		T = k
		U = f
		V = h
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	al = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, e, a4)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fj {
		goto aF
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fk
	if fk != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aF:
	if al == 0 {
		L = o
		N = e
		O = ao
		P = d
		Q = c
		R = fh
		S = g
		T = k
		U = f
		V = h
		goto d
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fl {
		goto aG
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fm
	if fm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aG:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fn <= bx {
		goto aH
	}
	if bx <= fn>>1 {
		goto aH
	}
	fo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fo {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fo + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx + 1
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(h8+bx<<2))) = al
	goto au
aH:
	h9 = m.Env.PyList_Append(m, d, al)
	a = m.M
	if h9 != -1 {
		goto au
	}
	z = o
	A = e
	B = al
	C = d
	D = c
	E = 157
	F = g
	G = k
	H = f
	I = h
	goto b
cf:
	fs = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= fs {
		ft = fs
		goto aw
	}
	X = y
	Y = n
	Z = d
	aa = c
	ab = 159
	ac = g
	ad = r
	ae = f
	goto c
ay:
	il = m.Env.PyList_Append(m, d, n)
	a = m.M
	if il != -1 {
		goto ax
	}
	X = y
	Y = n
	Z = d
	aa = c
	ab = 160
	ac = g
	ad = r
	ae = f
	goto c
cd:
	fw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fw {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fw + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	aN = m.Env.PyObject_VectorcallMethod(m, io, b+104, int32(-2147483646), int32(0))
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto aI
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	if aN == 0 {
		X = y
		Y = n
		Z = d
		aa = c
		ab = 163
		ac = g
		ad = r
		ae = f
		goto c
	}
	fz = 0
	aO = Fn379(m, r, aN, fz)
	a = m.M
	if aO == 0 {
		z = y
		A = n
		B = fz
		C = d
		D = c
		E = 163
		F = g
		G = r
		H = f
		I = aN
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fA {
		goto aJ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fB
	if fB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aJ:
	fC = 163
	fD = 0
	bz = Fn379(m, aO, f, fD)
	a = m.M
	if bz == 0 {
		L = y
		N = n
		O = aO
		P = d
		Q = c
		R = fC
		S = g
		T = r
		U = f
		V = fD
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fE {
		goto aK
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fF
	if fF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aK:
	fG = m.Env.PyObject_Size(m, j)
	a = m.M
	if fG == -1 {
		goto H
	}
	fH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fH == -1 {
		goto H
	}
	ci = m.Env.PyLong_FromSsize_t(m, (fH+-1)*fG)
	a = m.M
	if ci == 0 {
		goto H
	}
	bA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bA != 0 {
		goto cr
	}
	L = y
	N = n
	O = ci
	P = d
	Q = c
	R = fC
	S = g
	T = r
	U = f
	V = bz
	goto d
H:
	z = y
	A = n
	B = 0
	C = d
	D = c
	E = 164
	F = g
	G = r
	H = f
	I = bz
	goto b
cr:
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = ci
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = bz
	cB = y
	cC = n
	cD = f
	cE = bA
	cF = g
	cG = i
	cH = d
	cI = c
	cJ = j
	cK = r
	goto M
cb:
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fK)+56))
	if ck == 0 {
		goto aL
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if ip == 0 {
		goto aL
	}
	fL = m.G5
	a5 = m.Env.PySlice_New(m, fL, ap, fL)
	a = m.M
	if a5 == 0 {
		z = o
		A = e
		B = ap
		C = d
		D = c
		E = cj
		F = g
		G = k
		H = f
		I = h
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	bB = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, e, a5)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aM:
	if bB != 0 {
		goto cs
	}
	a7 = o
	a8 = e
	a9 = ap
	ba = d
	bb = c
	bc = 158
	bd = g
	be = k
	bf = f
	bg = h
	goto k
aL:
	goto ca
cs:
	fO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fO {
		goto aN
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fP
	if fP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aN:
	fQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fQ {
		K = o
		e = bB
		ak = bv
		goto F
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fR
	if fR != 0 {
		K = o
		e = bB
		ak = bv
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = o
	e = bB
	ak = bv
	goto F
}
func Fn2630(m *base.Module, l0 int32) int32 {
	a := m.M
	var eD, c, eE, bs, eF, eG, eH, bt, bu, aB, aU, bv, bw, bx, by, bz int32
	var bA, aV, eI, eJ, eK, eL, aW, bB, aX, bC, eM, bD, aY, eN, bE, eO int32
	var bF, bG, bH, bI, bJ, bK, bL, aZ, t, ad, bM, bN, a0, eP, eQ, Y int32
	var aC, I, eR, eS, bO, bP, eT, bQ, bR, a1, ae, eU, eV, a2, aD, a3 int32
	var a4, aE, aF, a5, aG, a6, a7, eW, bS, bT, aH, eX, aI, bU, bV, eY int32
	var bW, bX, eZ, aJ, bY, e0, bZ, e1, b0, e2, b1, b2, b3, a8, b4, e3 int32
	var e4, e5, b5, af, e6, b6, a9, e7, b7, e8, b8, e9, b9, ag, ca, cb int32
	var cc, cd, fa, fb, ce, fc, fd, fe, ff, ba, fg, fh, fi, fj, bb, fk int32
	var fl, cf, fm, fn, fo, fp, fq, fr, A, fs, ft, Z, cg, ch, fu, fv int32
	var fw, ci, cj, fx, fy, aa, ck, cl, fz, fA, fB, cm, cn, fC, fD, F int32
	var fE, co, fF, cp, fG, fH, J, cq, cr, cs, fI, fJ, ah, ab, ct, cu int32
	var cv, cw, bc, cx, fK, fL, fM, cy, cz, fN, fO, G, fP, cA, fQ, cB int32
	var fR, fS, K, cC, cD, k, cE, cF, cG, aK, l, cH, cI, cJ, u, cK int32
	var bd, cL, fT, fU, f, fV, fW, cM, cN, fX, fY, cO, cP, cQ, fZ, f0 int32
	var cR, f1, f2, cS, cT, cU, f3, f4, cV, f5, f6, cW, cX, cY, f7, f8 int32
	var cZ, f9, ga, L, gb, c0, gc, gd, ge, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, aL, gf, da, gg, gh, b, aM, s, db, dc, gi, gj, gk, be int32
	var dd, gl, gm, gn, ai, gp, gq, gr, gs, n, gt, gu, gv, de, df, dg int32
	var gw, gx, H, gy, dh, gz, di, gA, gB, bf, dj, dk, gC, gD, aj, gE int32
	var gF, gG, dl, gH, gI, dm, dn, do, dp, aN, B, bg, dq, gJ, gK, gL int32
	var ak, gM, gN, gO, gP, N, gQ, al, dr, gR, gS, O, ds, dt, gT, gU int32
	var gV, du, gW, gX, dv, dw, dx, dy, aO, C, bh, dz, gY, gZ, g0, am int32
	var g1, g2, g3, g4, P, g5, an, dA, g6, g7, Q, dB, dC, g8, g9, ha int32
	var dD, hb, hc, dE, dF, dG, dH, D, bi, dI, dJ, hd, he, hf, ao, hg int32
	var hh, hi, hj, R, hk, ap, dK, hl, hm, S, dL, dM, dN, hn, ho, hp int32
	var dO, hq, hr, dP, dQ, dR, dS, aP, E, bj, dT, hs, ht, hu, aq, hv int32
	var hw, hx, hy, T, hz, ar, dU, hA, hB, U, dV, dW, hC, hD, hE, dX int32
	var hF, hG, dY, dZ, d0, d1, d2, hH, hI, hJ, V, d3, hK, d4, d5, hL int32
	var hM, hN, d6, d7, d8, d9, ac, ea, eb, hO, hP, hQ, ec, ed, bk, ee int32
	var aQ, aR, aS, ef, w, v, x, y, z, eg, eh, o, p, q, r, ei int32
	var ej, as, at, au, bl, g, h, i, j, ek, el, av, aw, ax, ay, az int32
	var aA, em, en, W, X, eo, ep, eq, bm, bn, er, es, hR, hS, hT, bo int32
	var bp, et, eu, ev, ew, ex, d, e, hU, ey, hV, hW, bq, ez, aT, hX int32
	var eA, eB, hY, hZ, h0, h1, h2, h3, eC, br int32
	_, _, _, _, _, _, _, _ = eM, gb, gt, gQ, g5, hk, hz, hK
	eD = m.G0
	c = eD - 256
	m.G0 = c
	eE = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[15])))
	if bs == 0 {
		goto aa
	}
	if bs != l0 {
		goto ab
	}
	br = 0
r:
	m.G0 = c + 256
	return br
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bt {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bt + 1
ac:
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[15]))) = l0
	aB = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[16]))) = aB
	aU = 0
	if aB != 0 {
		goto ad
	}
	d = aU
	e = 1
a:
	hU = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[15])))
	if ey == 0 {
		goto ae
	}
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[16])))
	if d^1|base.B2i32(hW == 0) != 0 {
		aT = ey
		goto af
	}
	bq = m.G1
	Fn2645(m, bq+14172, e, bq+1518)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[15])))
	if ez == 0 {
		goto e
	}
	aT = ez
af:
	hX = m.G1
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[15]))) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eA {
		goto e
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eB
	if eB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
e:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[15])))
	if h3 != 0 {
		goto ag
	}
	eC = -1
ah:
	br = eC
	goto r
ab:
	eF = m.G1
	eG = m.G6
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetString(m, eH, eF+118737)
	a = m.M
	br = -1
	goto r
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bv {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bv + 1
ai:
	bw = m.G1
	bx = m.Env.PyImport_AddModuleRef(m, bw+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[17]))) = bx
	if bx == 0 {
		d = aU
		e = 1
		goto a
	}
	by = m.G1
	bz = m.Env.PyImport_AddModuleRef(m, by+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[18]))) = bz
	if bz == 0 {
		d = aU
		e = 1
		goto a
	}
	bA = 0
	aV = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[17])))
	eK = m.Env.PyObject_SetAttrString(m, eI, aV+95811, eJ)
	a = m.M
	if !(bA <= eK) {
		d = bA
		e = 1
		goto a
	}
	eL = m.G7
	aW = *(*int32)(unsafe.Add(a, uint32(eL)))
	if aW&-65536 == 51314688 {
		goto aj
	}
	bB = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(aW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(aW)>>(uint(bB)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX + 14177
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aX + 54375
	bC = c + 48
	eM = m.Env.PyOS_snprintf(m, bC, int32(200), aX+72655, c+bB)
	a = m.M
	bD = 1
	aY = 0
	eN = m.Env.PyErr_WarnEx(m, aY, bC, bD)
	a = m.M
	if eN < aY {
		d = aY
		e = bD
		goto a
	}
aj:
	bE = 0
	eO = m.G1
	bF = m.Env.PyTuple_New(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[19]))) = bF
	if bF == 0 {
		d = bE
		e = 1
		goto a
	}
	bG = 0
	bH = m.G1
	bI = m.Env.PyBytes_FromStringAndSize(m, bH+125320, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[20]))) = bI
	if bI == 0 {
		d = bG
		e = 1
		goto a
	}
	bJ = 0
	bK = m.G1
	bL = m.Env.PyUnicode_FromStringAndSize(m, bK+125320, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[21]))) = bL
	if bL == 0 {
		d = bJ
		e = 1
		goto a
	}
	aZ = 0
	t = m.Env.PyBytes_FromStringAndSize(m, aZ, int32(1089))
	a = m.M
	if t == aZ {
		d = aZ
		e = 1
		goto a
	}
	ad = t + 16
	bM = 0
	bN = bM
	a0 = bM
ak:
	eP = m.G1
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP+262464+a0))))
	Y = bN
	aC = eQ | 65280
	I = a0 + 1
al:
	if aC&1 == 0 {
		goto am
	}
	eR = m.G1
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR+262464+I))))
	*(*uint8)(unsafe.Add(a, uint32(ad+Y))) = uint8(eS)
	bO = 1
	aE = Y + bO
	aF = I + bO
an:
	if 1089 <= uint32(aE) {
		goto ao
	}
	if aC&512 == 0 {
		bN = aE
		a0 = aF
		goto ak
	}
	Y = aE
	aC = int32(uint32(aC) >> 1)
	I = aF
	goto al
ao:
	if aF != 754 {
		goto ap
	}
	a5 = 0
	aG = a5
	a6 = a5
	a7 = a5
aq:
	eW = m.G1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(eW+262224+aG))))
	bT = 0
	aH = m.Env.PyUnicode_DecodeUTF8(m, ad+a6, bS, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aH
	if aH == bT {
		aI = aH
		goto s
	}
	if uint32(a7) < 11 {
		aI = aH
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aI = eX
s:
	if aI != 0 {
		goto ar
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	ex = 1
as:
	d = 0
	e = ex
	goto a
am:
	bP = I + 2
	eT = m.G1
	bQ = eT + 262464 + I
	bR = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	a1 = bR & 255
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+1))))
	if bR <= -1 {
		goto at
	}
	a2 = bP
	aD = ae
	a3 = a1
u:
	a4 = aD + 3
	if a4 == 0 {
		goto au
	}
	base.MemoryCopy(m, ad+Y, ad+(Y-(a3+aD))+-3, a4)
au:
	aE = a4 + Y
	aF = a2
	goto an
at:
	if !(base.I32_extend8_s(ae) < 0) {
		a2 = bP
		aD = ae & 31
		a3 = ae<<2&384 + a1
		goto u
	}
	eU = m.G1
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU+262464+I+2))))
	a2 = I + 3
	aD = eV
	a3 = ae<<7&16256 + a1
	goto u
v:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = ev
	e = ew
	goto a
ap:
	hR = m.G1
	hS = m.G6
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.Env.PyErr_SetString(m, hT, hR+71636)
	a = m.M
	bo = 1
	bp = 0
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < et {
		d = bp
		e = bo
		goto a
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	if eu != 0 {
		d = bp
		e = bo
		goto a
	}
	ev = bp
	ew = bo
	goto v
av:
	eZ = m.G1
	aJ = ad + bW
	bY = m.Env.PyBytes_FromStringAndSize(m, aJ, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[22]))) = bY
	if bY == 0 {
		goto g
	}
	e0 = m.G1
	bZ = m.Env.PyBytes_FromStringAndSize(m, aJ+24, int32(18))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[23]))) = bZ
	if bZ == 0 {
		goto g
	}
	e1 = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, aJ+42, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[24]))) = b0
	if b0 == 0 {
		goto g
	}
	e2 = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, aJ+54, int32(91))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[25]))) = b1
	if b1 == 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto w
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	a8 = 112
aw:
	b4 = 1
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+972564+a8)))
	e5 = m.Env.PyObject_Hash(m, e4)
	a = m.M
	if e5 == -1 {
		ex = b4
		goto as
	}
	b5 = a8 + 4
	if b5 != 360 {
		a8 = b5
		goto aw
	}
	af = 0
	e6 = m.G1
	b6 = m.Env.PyLong_FromLong(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[26]))) = b6
	if b6 == af {
		d = af
		e = b4
		goto a
	}
	a9 = 1
	e7 = m.G1
	b7 = m.Env.PyLong_FromLong(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[27]))) = b7
	if b7 == 0 {
		d = af
		e = a9
		goto a
	}
	e8 = m.G1
	b8 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[28]))) = b8
	if b8 == 0 {
		d = af
		e = a9
		goto a
	}
	e9 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	b9 = 1
	ag = m.Env.PyTuple_Pack(m, b9, c)
	a = m.M
	if ag == 0 {
		goto ax
	}
	ca = m.G1
	cb = Fn2631(m, 0, ca+806832, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[29]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cc {
		ce = cb
		goto ay
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cd
	if cd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[29])))
	ce = fb
ay:
	if ce != 0 {
		goto x
	}
ax:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto x
	}
	d = b9
	e = 1
	goto a
ar:
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(eY+972564+aG+112))) = aI
	bW = a6 + bS
	bX = a7 + 1
	if bX != 58 {
		aG = aG + 4
		a6 = bW
		a7 = bX
		goto aq
	}
	goto av
g:
	bm = 1
	bn = 0
	er = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < er {
		d = bn
		e = bm
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = es
	if es == 0 {
		ev = bn
		ew = bm
		goto v
	}
	d = bn
	e = bm
	goto a
x:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd != 0 {
		goto d
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[30])))
	if ff == 0 {
		goto aA
	}
	ba = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[15])))
	fh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[31])))
	fi = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[32])))
	fj = m.Env.PyObject_SetAttr(m, fg, fh, fi)
	a = m.M
	if fj < 0 {
		goto d
	}
aA:
	bb = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bb == 0 {
		goto d
	}
	fk = m.G1
	fl = m.Env.PyDict_GetItemString(m, bb, fk+14177)
	a = m.M
	if fl != 0 {
		goto aB
	}
	cf = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[15])))
	fn = m.Env.PyDict_SetItemString(m, bb, cf+14177, fm)
	a = m.M
	if fn < 0 {
		goto d
	}
aB:
	fo = Fn2632(m)
	a = m.M
	if fo < 0 {
		goto d
	}
	fp = Fn2633(m)
	a = m.M
	if fp < 0 {
		goto d
	}
	fq = Fn2634(m)
	a = m.M
	if fq < 0 {
		goto d
	}
	fr = Fn2635(m)
	a = m.M
	if fr < 0 {
		goto d
	}
	A = 1
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[33])))
	Z = Fn2636(m, ft)
	a = m.M
	if Z != 0 {
		goto aC
	}
	d = A
	e = 4
	goto a
d:
	eq = 1
	d = eq
	e = eq
	goto a
aC:
	cg = 0
	ch = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[16])))
	fv = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[33])))
	fw = m.Env.PyDict_SetItem(m, fu, fv, Z)
	a = m.M
	if cg <= fw {
		goto aD
	}
	aQ = 4
	aR = Z
	aS = cg
h:
	ef = 0
	w = aQ
	v = aR
	x = ef
	y = ef
	z = aS
f:
	eg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if z == 0 {
		as = w
		at = x
		au = y
		goto i
	}
	o = w
	p = x
	q = y
	r = z
c:
	ei = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ei {
		as = o
		at = p
		au = q
		goto i
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ej
	if ej != 0 {
		as = o
		at = p
		au = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	as = o
	at = p
	au = q
i:
	bl = 0
	if at == bl {
		av = as
		aw = bl
		ax = au
		goto j
	}
	g = as
	h = bl
	i = at
	j = au
b:
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ek {
		av = g
		aw = h
		ax = j
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = el
	if el != 0 {
		av = g
		aw = h
		ax = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	av = g
	aw = h
	ax = j
j:
	if ax == 0 {
		W = av
		X = aw
		goto k
	}
	ay = av
	az = aw
	aA = ax
z:
	em = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < em {
		W = ay
		X = az
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = en
	if en != 0 {
		W = ay
		X = az
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	W = ay
	X = az
k:
	if X == 0 {
		d = A
		e = W
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eo {
		d = A
		e = W
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ep
	if ep != 0 {
		d = A
		e = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = A
	e = W
	goto a
aD:
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[34])))
	aa = Fn2636(m, fy)
	a = m.M
	if aa == 0 {
		d = A
		e = 5
		goto a
	}
	ck = 0
	cl = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[16])))
	fA = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[34])))
	fB = m.Env.PyDict_SetItem(m, fz, fA, aa)
	a = m.M
	if !(ck <= fB) {
		aQ = 5
		aR = aa
		aS = ck
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[34])))
	F = Fn2637(m, fD)
	a = m.M
	if F == 0 {
		d = A
		e = 7
		goto a
	}
	fE = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[35])))
	fF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cp == 0 {
		goto aE
	}
	fG = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, F, co)
	a = m.M
	J = fG
aF:
	if J != 0 {
		goto aG
	}
	cq = 0
	g = 7
	h = cq
	i = F
	j = cq
	goto b
aE:
	fH = m.Env.PyObject_GetAttr(m, F, co)
	a = m.M
	J = fH
	goto aF
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto C
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	if cs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[31])))
	ah = Fn2637(m, fJ)
	a = m.M
	if ah == 0 {
		ay = 7
		az = 0
		aA = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	ab = Fn2638(m, J, c+52, -2147483647)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cv {
		goto E
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cw
	if cw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	if ab == 0 {
		d = A
		e = 7
		goto a
	}
	bc = 0
	cx = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[16])))
	fL = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[36])))
	fM = m.Env.PyDict_SetItem(m, fK, fL, ab)
	a = m.M
	if !(bc <= fM) {
		aQ = 7
		aR = ab
		aS = bc
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
F:
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[33])))
	G = Fn2637(m, fO)
	a = m.M
	if G == 0 {
		d = A
		e = 10
		goto a
	}
	fP = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[37])))
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cB == 0 {
		goto aH
	}
	fR = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, G, cA)
	a = m.M
	K = fR
aI:
	if K != 0 {
		goto aJ
	}
	aQ = 10
	aR = G
	aS = bc
	goto h
aH:
	fS = m.Env.PyObject_GetAttr(m, G, cA)
	a = m.M
	K = fS
	goto aI
aJ:
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cC {
		goto G
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD
	if cD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	k = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if k == 0 {
		ay = 10
		az = 0
		aA = K
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cE {
		goto H
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cF
	if cF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cG + 1
aK:
	aK = 10
	l = Fn2639(m, k)
	a = m.M
	if l == 0 {
		cH = 0
		w = aK
		v = k
		x = cH
		y = k
		z = cH
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		goto I
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	u = Fn2640(m, l)
	a = m.M
	if u == 0 {
		cK = 0
		w = aK
		v = k
		x = l
		y = cK
		z = cK
		goto f
	}
	bd = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[38])))
	fT = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[39])))
	fU = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40])))
	f = Fn2641(m, u, l, cL, cL, fT, fU)
	a = m.M
	if f == 0 {
		w = aK
		v = k
		x = l
		y = u
		z = 0
		goto f
	}
	if l == k {
		goto aL
	}
	fV = m.G1
	fW = m.Env.PyDict_SetItemString(m, f, fV+96764, k)
	a = m.M
	if fW < 0 {
		w = aK
		v = k
		x = l
		y = u
		z = f
		goto f
	}
aL:
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto J
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cN
	if cN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	fX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fY = m.G16
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[26])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[41])))
	if fX != fY {
		goto aM
	}
	fZ = m.Env.PyDict_SetItem(m, f, cQ, cP)
	a = m.M
	cR = fZ
aN:
	if 0 <= cR {
		goto aO
	}
	o = 13
	p = l
	q = u
	r = f
	goto c
aM:
	f0 = m.Env.PyObject_SetItem(m, f, cQ, cP)
	a = m.M
	cR = f0
	goto aN
aO:
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f2 = m.G16
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[27])))
	cU = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[42])))
	if f1 != f2 {
		goto aP
	}
	f3 = m.Env.PyDict_SetItem(m, f, cU, cT)
	a = m.M
	cV = f3
aQ:
	if 0 <= cV {
		goto aR
	}
	o = 16
	p = l
	q = u
	r = f
	goto c
aP:
	f4 = m.Env.PyObject_SetItem(m, f, cU, cT)
	a = m.M
	cV = f4
	goto aQ
aR:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f6 = m.G16
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[28])))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[43])))
	if f5 != f6 {
		goto aS
	}
	f7 = m.Env.PyDict_SetItem(m, f, cY, cX)
	a = m.M
	cZ = f7
aT:
	if 0 <= cZ {
		goto aU
	}
	o = 19
	p = l
	q = u
	r = f
	goto c
aS:
	f8 = m.Env.PyObject_SetItem(m, f, cY, cX)
	a = m.M
	cZ = f8
	goto aT
aU:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[38])))
	L = Fn2642(m, u, ga, l, f)
	a = m.M
	if L == 0 {
		o = 10
		p = l
		q = u
		r = f
		goto c
	}
	gb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	c0 = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[16])))
	gd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[38])))
	ge = m.Env.PyDict_SetItem(m, gc, gd, L)
	a = m.M
	if !(0 <= ge) {
		w = 10
		v = L
		x = l
		y = u
		z = f
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c1 {
		goto K
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	if c2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c3 {
		goto L
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c4
	if c4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto M
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	c9 = 0
	aL = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[19])))
	da = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[44])))
	gg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[39])))
	gh = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[45])))
	b = Fn2641(m, c9, gf, da, da, gg, gh)
	a = m.M
	if b == 0 {
		d = 1
		e = 23
		goto a
	}
	aM = 32
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		g = aM
		h = c9
		i = b
		j = 0
		goto b
	}
	db = 0
	dc = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[46])))
	gj = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[38])))
	gk = m.Env.PyDict_SetItem(m, s, gi, gj)
	a = m.M
	if gk < db {
		g = aM
		h = db
		i = b
		j = s
		goto b
	}
	be = 0
	dd = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[47])))
	gm = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[48])))
	gn = m.Env.PyDict_SetItem(m, s, gl, gm)
	a = m.M
	if gn < be {
		g = aM
		h = be
		i = b
		j = s
		goto b
	}
	ai = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[49])))
	gq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[39])))
	gr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[16])))
	gs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[50])))
	n = Fn2643(m, ai+806752, gp, gq, gr, gs)
	a = m.M
	if n == 0 {
		g = aM
		h = be
		i = b
		j = s
		goto b
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[51])))
	de = 0
	df = m.Env.PyObject_CallObject(m, gv, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = df
	dg = 32
	if df == de {
		o = dg
		p = b
		q = s
		r = n
		goto c
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[38])))
	H = Fn2637(m, gx)
	a = m.M
	if H == 0 {
		o = 34
		p = b
		q = s
		r = n
		goto c
	}
	gy = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[41])))
	gz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if di == 0 {
		goto aV
	}
	gA = m.T0[di].(func(*base.Module, int32, int32) int32)(m, H, dh)
	a = m.M
	bf = gA
aW:
	if bf != 0 {
		goto aX
	}
	w = 34
	v = H
	x = b
	y = s
	z = n
	goto f
aV:
	gB = m.Env.PyObject_GetAttr(m, H, dh)
	a = m.M
	bf = gB
	goto aW
aX:
	dj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dj {
		goto O
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dk
	if dk != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = s
	gC = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*int32)(unsafe.Add(a, uint32(gC)+8)) = bf
	gD = m.G2
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = gD + 1341
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	if aj == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gF = m.G16
	gG = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[52])))
	if gE != gF {
		goto aY
	}
	gH = m.Env.PyDict_SetItem(m, b, dl, n)
	a = m.M
	dm = gH
aZ:
	dn = 0
	if dm < dn {
		o = dg
		p = b
		q = dn
		r = n
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto P
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	aN = 50
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		bk = aN
		goto m
	}
	bg = 0
	dq = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[53])))
	gK = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[38])))
	gL = m.Env.PyDict_SetItem(m, B, gJ, gK)
	a = m.M
	if gL < bg {
		g = aN
		h = B
		i = b
		j = bg
		goto b
	}
	ak = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[54])))
	gN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[39])))
	gO = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[16])))
	gP = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[55])))
	N = Fn2643(m, ak+806768, gM, gN, gO, gP)
	a = m.M
	if N == 0 {
		g = aN
		h = B
		i = b
		j = bg
		goto b
	}
	gQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = B
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < al {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = al + 1
	if al == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dr
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	O = Fn2638(m, gS, c+52, -2147483647)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ds {
		goto Q
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dt
	if dt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	if O != 0 {
		goto a0
	}
	g = aN
	h = dr
	i = b
	j = 0
	goto b
aY:
	gI = m.Env.PyObject_SetItem(m, b, dl, n)
	a = m.M
	dm = gI
	goto aZ
m:
	ee = 0
	g = bk
	h = ee
	i = b
	j = ee
	goto b
a0:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gU = m.G16
	gV = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[46])))
	if gT != gU {
		goto a1
	}
	gW = m.Env.PyDict_SetItem(m, b, du, O)
	a = m.M
	dv = gW
a2:
	dw = 0
	if dw <= dv {
		goto a3
	}
	o = 50
	p = b
	q = dw
	r = O
	goto c
a1:
	gX = m.Env.PyObject_SetItem(m, b, du, O)
	a = m.M
	dv = gX
	goto a2
a3:
	dx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dx {
		goto R
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dy
	if dy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	aO = 55
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		bk = aO
		goto m
	}
	bh = 0
	dz = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[53])))
	gZ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[48])))
	g0 = m.Env.PyDict_SetItem(m, C, gY, gZ)
	a = m.M
	if g0 < bh {
		g = aO
		h = bh
		i = b
		j = C
		goto b
	}
	am = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[57])))
	g2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[39])))
	g3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[16])))
	g4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[58])))
	P = Fn2643(m, am+806784, g1, g2, g3, g4)
	a = m.M
	if P == 0 {
		g = aO
		h = bh
		i = b
		j = C
		goto b
	}
	g5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = C
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
	if an == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dA
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	Q = Fn2638(m, g7, c+52, -2147483647)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dB {
		goto S
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dC
	if dC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	if Q == 0 {
		g = aO
		h = dA
		i = b
		j = 0
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g9 = m.G16
	ha = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[47])))
	if g8 != g9 {
		goto a4
	}
	hb = m.Env.PyDict_SetItem(m, b, dD, Q)
	a = m.M
	dE = hb
a5:
	dF = 0
	if dF <= dE {
		goto a6
	}
	o = 55
	p = b
	q = dF
	r = Q
	goto c
a4:
	hc = m.Env.PyObject_SetItem(m, b, dD, Q)
	a = m.M
	dE = hc
	goto a5
a6:
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dG {
		goto T
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dH
	if dH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto a7
	}
	dN = 0
a8:
	g = 60
	h = dN
	i = b
	j = 0
	goto b
a9:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = m.G16
	hp = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[59])))
	if hn != ho {
		goto ba
	}
	hq = m.Env.PyDict_SetItem(m, b, dO, S)
	a = m.M
	dP = hq
bb:
	dQ = 0
	if dQ <= dP {
		goto bc
	}
	o = 60
	p = b
	q = dQ
	r = S
	goto c
a7:
	bi = 0
	dI = 60
	dJ = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[53])))
	he = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[60])))
	hf = m.Env.PyDict_SetItem(m, D, hd, he)
	a = m.M
	if !(bi <= hf) {
		w = dI
		v = D
		x = b
		y = 0
		z = bi
		goto f
	}
	ao = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[61])))
	hh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[39])))
	hi = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[16])))
	hj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[62])))
	R = Fn2643(m, ao+806800, hg, hh, hi, hj)
	a = m.M
	if R == 0 {
		w = dI
		v = D
		x = b
		y = 0
		z = bi
		goto f
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = D
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
	if ap == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dK
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	S = Fn2638(m, hm, c+52, -2147483647)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dL {
		goto U
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dM
	if dM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	if S != 0 {
		goto a9
	}
	dN = dK
	goto a8
ba:
	hr = m.Env.PyObject_SetItem(m, b, dO, S)
	a = m.M
	dP = hr
	goto bb
bc:
	dR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dR {
		goto V
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dS
	if dS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	aP = 65
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		bk = aP
		goto m
	}
	bj = 0
	dT = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[53])))
	ht = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[60])))
	hu = m.Env.PyDict_SetItem(m, E, hs, ht)
	a = m.M
	if hu < bj {
		g = aP
		h = E
		i = b
		j = bj
		goto b
	}
	aq = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[63])))
	hw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[39])))
	hx = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[16])))
	hy = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[64])))
	T = Fn2643(m, aq+806816, hv, hw, hx, hy)
	a = m.M
	if T == 0 {
		g = aP
		h = E
		i = b
		j = bj
		goto b
	}
	hz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = E
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ar {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ar + 1
	if ar == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dU
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = T
	U = Fn2638(m, hB, c+52, -2147483647)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dV {
		goto W
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dW
	if dW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	if U == 0 {
		g = aP
		h = 0
		i = b
		j = dU
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hD = m.G16
	hE = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[65])))
	if hC != hD {
		goto bd
	}
	hF = m.Env.PyDict_SetItem(m, b, dX, U)
	a = m.M
	dY = hF
be:
	dZ = 0
	if dZ <= dY {
		goto bf
	}
	o = 65
	p = b
	q = dZ
	r = U
	goto c
bd:
	hG = m.Env.PyObject_SetItem(m, b, dX, U)
	a = m.M
	dY = hG
	goto be
bf:
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto X
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	d2 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[19])))
	hI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[44])))
	hJ = m.G8
	V = Fn2642(m, hJ, hI, hH, b)
	a = m.M
	if V == 0 {
		d3 = 0
		g = 23
		h = d3
		i = b
		j = d3
		goto b
	}
	hK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	d4 = 0
	d5 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[16])))
	hM = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[44])))
	hN = m.Env.PyDict_SetItem(m, hL, hM, V)
	a = m.M
	if !(d4 <= hN) {
		o = 23
		p = b
		q = d4
		r = V
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d6 {
		goto Y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d7
	if d7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d8 {
		goto Z
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d9
	if d9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Z:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		goto d
	}
	ea = 0
	eb = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[16])))
	hP = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[66])))
	hQ = m.Env.PyDict_SetItem(m, hO, hP, ac)
	a = m.M
	if !(ea <= hQ) {
		g = 1
		h = ea
		i = ac
		j = 0
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ec {
		goto e
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ed
	if ed != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto e
ae:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY != 0 {
		goto e
	}
	hZ = m.G1
	h0 = m.G3
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	m.Env.PyErr_SetString(m, h1, hZ+14172)
	a = m.M
	goto e
ag:
	eC = 0
	goto ah
}
func Fn4308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fB, b, bP, fC, ax, bQ, aP, bR, aQ, bS, fD, fE, aR, bT, aS, bU int32
	var ay, fF, fG, fH, fI, fJ, bV, aT, aU, bW, fK, bX, bY, aV, D, E int32
	var fL, fM, fN, fO, bZ, U, c, aW, fP, fQ, fR, b0, fS, b1, fT, fU int32
	var w, b2, fV, fW, b3, b4, b5, b6, fX, fY, aX, aY, b7, b8, az, fZ int32
	var f0, x, f1, f2, d, b9, f3, f4, F, f5, V, aZ, ca, a0, cb, cc int32
	var cd, ce, W, cf, a1, a2, a3, f6, f7, a4, cg, f8, ch, ci, f9, ga int32
	var X, cj, aA, ck, cl, cm, gb, a5, gc, Y, cn, co, gd, ge, gf, cp int32
	var u, cq, gg, a6, gh, Z, cr, cs, gi, gj, gk, ct, o, gl, gm, a7 int32
	var a8, cu, cv, cw, cx, aa, cy, G, cz, gn, gp, H, cA, cB, cC, cD int32
	var aB, a9, I, cE, cF, cG, cH, cI, ab, cJ, cK, gq, gr, ac, cL, cM int32
	var cN, cO, cP, cQ, gs, gt, J, gu, ad, ba, cR, bb, cS, cT, cU, cV int32
	var ae, cW, bc, bd, be, gv, gw, bf, cX, cY, gx, cZ, c0, gy, gz, af int32
	var c1, aC, c2, gA, c3, gB, c4, gC, gD, y, c5, c6, gE, gF, c7, c8 int32
	var c9, da, db, dc, gG, bg, gH, ag, dd, de, gI, gJ, gK, df, z, dg int32
	var gL, bh, gM, ah, dh, di, gN, gO, gP, dj, p, gQ, gR, bi, bj, dk int32
	var dl, dm, dn, do, ai, K, dp, gS, gT, L, dq, dr, ds, dt, bk, du int32
	var bl, aj, dv, dw, dx, dy, gU, gV, ak, dz, dA, dB, dC, dD, dE, gW int32
	var dF, gX, dG, gY, gZ, q, bm, bn, g0, dH, g1, dI, g2, g3, A, dJ int32
	var dK, bo, dL, dM, dN, dO, dP, g4, bp, g5, al, dQ, dR, g6, g7, g8 int32
	var dS, r, dT, g9, bq, ha, am, dU, dV, hb, hc, hd, dW, s, he, hf int32
	var br, bs, dX, dY, dZ, d0, d1, an, N, d2, hg, hh, O, d3, d4, d5 int32
	var d6, bt, d7, bu, ao, d8, d9, ea, eb, ap, hi, hj, ec, aD, ed, ee int32
	var ef, eg, eh, ei, ej, ek, hk, bv, hl, aE, el, em, hm, hn, ho, en int32
	var eo, ep, hp, bw, hq, aq, eq, er, hr, hs, ht, es, t, hu, hv, bx int32
	var by, et, eu, ev, ew, ex, ar, P, ey, hw, hx, Q, ez, eA, eB, eC int32
	var aF, eD, bz, aG, R, eE, eF, eG, eH, eI, as, eJ, eK, eL, hy, hz int32
	var aH, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bA, bB, bC, eW, eX int32
	var bD, bE, bF, eY, eZ, bG, bH, bI, e0, at, bJ, e, f, g, h, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, bK, bL, bM, bN, bO, fa, fb, fc int32
	var aI, i, B, j, k, l, C, n, aJ, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, S, T, v, fq, fr, aK, fs, ft, aL, fu int32
	var fv, au, aM, hA, hB, hC, aN, fw, fx, aO, fy, fz, fA, av, aw int32
	var hD int64
	_, _ = fH, hC
	fB = m.G0
	b = fB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bP = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fC
	hD = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hD
	if l3 == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto g
	}
	if ax == 0 {
		goto F
	}
	bQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto aN
	case 1:
		goto G
	case 2:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 46257
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 27635
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, ay+124861, b)
	a = m.M
h:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO == 0 {
		goto k
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fy {
		goto k
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fz
	if fz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
k:
	fA = m.G1
	Fn4121(m, fA+46241, 860, fA+3506)
	a = m.M
	av = 0
	aw = b
i:
	m.G0 = aw + 80
	return av
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN == 0 {
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fw {
		goto h
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fx
	if fx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 46257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM + 27635
	hA = m.G15
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, aM+124861, b+32)
	a = m.M
	goto g
aQ:
	au = D + 2
	goto d
aR:
	au = D + 3
	goto d
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[69])))
	if fQ == aW {
		goto H
	}
	fR = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[70])))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if b1 == 0 {
		goto aS
	}
	fT = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	w = fT
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	if w != 0 {
		goto aU
	}
	aY = 0
I:
	fa = aY
	fb = 0
	fc = 863
aV:
	aI = 0
	i = fa
	B = aI
	j = aI
	k = aI
	l = fb
	C = fc
	n = aI
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ == 0 {
		goto l
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fd {
		goto l
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fe
	if fe != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	ff = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ff {
		goto m
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fg
	if fg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fh {
		goto n
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fi
	if fi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	fj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fj {
		goto o
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fk
	if fk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fl {
		goto p
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fm
	if fm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fn {
		goto q
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fo
	if fo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	fp = m.G1
	Fn4121(m, fp+46241, C, fp+3506)
	a = m.M
	S = B
	T = 0
	v = b
J:
	if S == 0 {
		goto r
	}
	fq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fq {
		goto r
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fr
	if fr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	aK = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if aK == 0 {
		goto s
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fs {
		goto s
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ft
	if ft != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	aL = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if aL == 0 {
		av = T
		aw = v
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fu {
		av = T
		aw = v
		goto i
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fv
	if fv != 0 {
		av = T
		aw = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	av = T
	aw = v
	goto i
K:
	bV = (2 - l2) & 3
	if bV == 0 {
		aV = l2
		goto aW
	}
	aT = l2
	aU = b + 56 + l2<<2
	bW = bV
aX:
	fK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if fK == 0 {
		au = aT
		goto d
	}
	bX = aT + 1
	bY = bW + -1
	if bY != 0 {
		aT = bX
		aU = aU + 4
		bW = bY
		goto aX
	}
	aV = bX
aW:
	if uint32(l2+1) < 3 {
		goto j
	}
	D = aV
	E = b + 56 + aV<<2
aY:
	fL = *(*int32)(unsafe.Add(a, uint32(E)))
	if fL == 0 {
		au = D
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if fM != 0 {
		goto aZ
	}
	au = D + 1
	goto d
aN:
	fI = m.G1
	fJ = Fn4214(m, l3, bQ, b+64, b+56, l2, ax, fI+46257)
	a = m.M
	if fJ < 0 {
		goto g
	}
	goto K
F:
	if l2 != 2 {
		goto aP
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bT {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bT + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bU {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bU + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	goto j
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bS + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	fD = m.G1
	fE = Fn4214(m, l3, bQ, b+64, b+56, l2, ax, fD+46257)
	a = m.M
	if fE < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto K
aO:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bR {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bR + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	goto G
aZ:
	fN = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if fN == 0 {
		goto aQ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if fO == 0 {
		goto aR
	}
	bZ = D + 4
	if bZ != 2 {
		D = bZ
		E = E + 16
		goto aY
	}
	goto j
H:
	b7 = 864
	b8 = m.Env.PyObject_Size(m, U)
	a = m.M
	if b8 == -1 {
		goto L
	}
	az = m.Env.PyLong_FromSsize_t(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if az == 0 {
		goto L
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	f0 = m.G26
	if fZ == f0 {
		d = az
		goto a4
	}
	x = 0
	f1 = Fn4306(m, b+76)
	a = m.M
	if f1 < x {
		i = x
		B = x
		j = x
		k = x
		l = x
		C = b7
		n = x
		goto c
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = f2
a4:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b9
	f3 = m.G5
	f4 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[71])))
	if d == f3 {
		goto M
	}
	f5 = m.G5
	if F == f5 {
		goto M
	}
	if d == F {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if V != aZ {
		goto a5
	}
	W = int32(uint32(V) >> 3)
a6:
	if W == 0 {
		goto t
	}
	if W == 1 {
		goto a7
	}
	cf = W<<2 + 8
	a1 = d + cf
	a2 = W
	a3 = F + cf
a8:
	f6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	f7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = f6 - f7
	if uint32(a2) < 2 {
		X = a4
		goto N
	}
	cg = -4
	if a4 == 0 {
		a1 = a1 + cg
		a2 = a2 + -1
		a3 = a3 + cg
		goto a8
	}
	X = a4
N:
	if X == 0 {
		goto t
	}
	if V&2 != 0 {
		goto a9
	}
	cj = X
ba:
	aA = cj
u:
	ck = base.B2i32(aA < 1)
bb:
	if ck == 0 {
		goto bc
	}
t:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
bd:
	cm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[72])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[73])))
	gc = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gb, a5, gc)
	a = m.M
	if Y == 0 {
		goto be
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cn {
		u = Y
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn + 1
	u = Y
O:
	cq = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[72])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[74])))
	gh = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gg, a6, gh)
	a = m.M
	if Z == 0 {
		goto bf
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		o = Z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr + 1
	o = Z
P:
	gl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gm = m.G12
	if gl == gm {
		goto bg
	}
	aa = o
	cy = b + 68
	G = 0
	cz = -2147483646
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gp
	H = Fn4130(m, aa, cy, cz)
	a = m.M
	if G == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto Q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	aB = 866
	a9 = 0
	if H == a9 {
		e2 = a9
		e3 = aB
		goto R
	}
	I = Fn4233(m, u, H, 0)
	a = m.M
	if I != 0 {
		goto bi
	}
	bK = a9
	bL = H
	bM = u
	bN = 0
	bO = aB
S:
	i = bK
	B = d
	j = bL
	k = bM
	l = bN
	C = bO
	n = c
	goto c
aS:
	fU = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	w = fU
	goto aT
aU:
	b2 = 0
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[76])))
	b3 = Fn4293(m, w, fW)
	a = m.M
	if b3 < b2 {
		aY = b2
		goto I
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b6
	if b3 != 0 {
		goto H
	}
	fX = m.G57
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	aX = 0
	Fn4169(m, fY, aX, aX, aX)
	a = m.M
	aY = b6
	goto I
L:
	fa = 0
	fb = aW
	fc = b7
	goto aV
U:
	e9 = 0
	bK = e6
	bL = e9
	bM = e9
	bN = e7
	bO = e8
	goto S
V:
	e5 = 0
	e6 = e5
	e7 = e5
	e8 = 866
	goto U
R:
	e4 = 0
	bK = e2
	bL = e4
	bM = u
	bN = e4
	bO = e3
	goto S
W:
	e2 = 0
	e3 = 866
	goto R
a:
	e1 = 0
	i = e
	B = d
	j = f
	k = e1
	l = g
	C = h
	n = e1
	goto c
e:
	bJ = 0
	e = bJ
	f = bJ
	g = bJ
	h = at
	goto a
X:
	e0 = 0
	e = e0
	f = c
	g = e0
	h = 868
	goto a
w:
	i = bG
	B = d
	j = c
	k = 0
	l = bH
	C = bI
	n = z
	goto c
Y:
	eZ = 0
	bG = eZ
	bH = eZ
	bI = 868
	goto w
x:
	eY = 0
	e = bE
	f = eY
	g = eY
	h = bF
	goto a
Z:
	bD = 0
	e = bD
	f = bD
	g = bD
	h = 870
	goto a
aa:
	eX = 0
	e = eX
	f = r
	g = eX
	h = 870
	goto a
y:
	eW = 0
	i = bA
	B = d
	j = eW
	k = c
	l = bB
	C = bC
	n = eW
	goto c
ab:
	bA = eV
	bB = 0
	bC = 872
	goto y
z:
	eV = 0
	goto ab
b:
	eS = m.G5
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < eT {
		S = d
		T = eS
		v = b
		goto J
	}
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(eU))) = eT + 1
	S = d
	T = eU
	v = b
	goto J
bc:
	gs = m.G5
	gt = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[77])))
	if d == gs {
		goto ac
	}
	gu = m.G5
	if J == gu {
		goto ac
	}
	if d == J {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if ad != ba {
		goto bj
	}
	ae = int32(uint32(ad) >> 3)
bk:
	if ae == 0 {
		goto f
	}
	if ae == 1 {
		goto bl
	}
	cW = ae<<2 + 8
	bc = d + cW
	bd = ae
	be = J + cW
bm:
	gv = *(*int32)(unsafe.Add(a, uint32(bc)))
	gw = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = gv - gw
	if uint32(bd) < 2 {
		af = bf
		goto ad
	}
	cX = -4
	if bf == 0 {
		bc = bc + cX
		bd = bd + -1
		be = be + cX
		goto bm
	}
	af = bf
ad:
	if af == 0 {
		goto f
	}
	if ad&2 != 0 {
		goto bn
	}
	c1 = af
bo:
	aC = c1
A:
	c2 = base.B2i32(0 < aC)
bp:
	if c2 == 0 {
		goto f
	}
	gA = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[70])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if c4 == 0 {
		goto bq
	}
	gC = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	y = gC
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	c5 = 867
	if y == 0 {
		at = c5
		goto e
	}
	c6 = 0
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[78])))
	c7 = Fn4293(m, y, gF)
	a = m.M
	if c7 < c6 {
		bE = c6
		bF = c5
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c8 {
		goto ae
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c9
	if c9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
	if c7 == da {
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
bs:
	dc = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[72])))
	bg = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[79])))
	gH = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gG, bg, gH)
	a = m.M
	if ag == 0 {
		goto bt
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dd {
		z = ag
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dd + 1
	z = ag
af:
	dg = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[72])))
	bh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[74])))
	gM = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gL, bh, gM)
	a = m.M
	if ah == 0 {
		goto bu
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dh {
		p = ah
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dh + 1
	p = ah
ag:
	gQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gR = m.G12
	if gQ == gR {
		goto bv
	}
	do = b + 68
	ai = p
	K = 0
	dp = -2147483646
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gT
	L = Fn4130(m, ai, do, dp)
	a = m.M
	if K == 0 {
		goto B
	}
	dq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dq {
		goto B
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dr
	if dr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	ds = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ds {
		goto ah
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dt
	if dt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ah:
	bk = 868
	if L != 0 {
		goto bx
	}
	du = 0
	bG = du
	bH = du
	bI = bk
	goto w
a7:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(F)+12))
	X = f9 - ga
	goto N
M:
	f8 = m.Env.PyObject_RichCompare(m, d, F, int32(1))
	a = m.M
	ch = Fn4224(m, f8)
	a = m.M
	if 0 <= ch {
		ck = ch
		goto bb
	}
	ci = 0
	e = b9
	f = ci
	g = ci
	h = 865
	goto a
a5:
	ca = 3
	a0 = V & ca
	cb = aZ & ca
	if !(uint32(a0) <= uint32(cb)) {
		aA = -1
		goto u
	}
	if !(uint32(cb) <= uint32(a0)) {
		aA = 1
		goto u
	}
	cc = 3
	cd = int32(uint32(V) >> (uint(cc) % 32))
	ce = (cd - int32(uint32(aZ)>>(uint(cc)%32))) * (1 - a0)
	if ce != 0 {
		aA = ce
		goto u
	}
	W = cd
	goto a6
a9:
	cj = 0 - X
	goto ba
be:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto by
	}
	gd = m.G22
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_GivenExceptionMatches(m, co, ge)
	a = m.M
	if gf == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cp = Fn4134(m, a5)
	a = m.M
	if cp == 0 {
		goto V
	}
	u = cp
	goto O
bf:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto bz
	}
	gi = m.G22
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, cs, gj)
	a = m.M
	if gk == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	ct = Fn4134(m, a6)
	a = m.M
	if ct == 0 {
		goto W
	}
	o = ct
	goto P
bg:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cu {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cu + 1
bA:
	cv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cv {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cv + 1
bB:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto ai
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	aa = a7
	cy = b + 64
	G = a8
	cz = 3
	goto bh
bi:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto aj
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto ak
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	if cH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	cI = 0
	ab = Fn4233(m, I, U, cI)
	a = m.M
	if ab == 0 {
		e6 = I
		e7 = cI
		e8 = aB
		goto U
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, gr, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto am
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		goto an
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	if ac == 0 {
		at = aB
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cP {
		goto ao
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cQ
	if cQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto b
f:
	gW = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[82])))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dG == 0 {
		goto bC
	}
	gY = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, c, dF)
	a = m.M
	q = gY
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	bm = 0
	bn = 869
	if q == bm {
		bE = bm
		bF = bn
		goto x
	}
	g0 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[83])))
	g1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dI == 0 {
		goto bE
	}
	g2 = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, q, dH)
	a = m.M
	A = g2
bF:
	if A == 0 {
		bE = bm
		bF = bn
		goto x
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dJ {
		goto ap
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dK
	if dK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	dL = Fn4232(m, d, A)
	a = m.M
	if bo <= dL {
		goto bG
	}
	e = bo
	f = 0
	g = A
	h = bn
	goto a
bl:
	gy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(J)+12))
	af = gy - gz
	goto ad
ac:
	cY = 0
	gx = m.Env.PyObject_RichCompare(m, d, J, int32(4))
	a = m.M
	cZ = Fn4224(m, gx)
	a = m.M
	if cY <= cZ {
		c2 = cZ
		goto bp
	}
	c0 = 0
	e = cY
	f = c0
	g = c0
	h = 867
	goto a
bj:
	cR = 3
	bb = ad & cR
	cS = ba & cR
	if !(uint32(bb) <= uint32(cS)) {
		aC = -1
		goto A
	}
	if !(uint32(cS) <= uint32(bb)) {
		aC = 1
		goto A
	}
	cT = 3
	cU = int32(uint32(ad) >> (uint(cT) % 32))
	cV = (cU - int32(uint32(ba)>>(uint(cT)%32))) * (1 - bb)
	if cV != 0 {
		aC = cV
		goto A
	}
	ae = cU
	goto bk
bn:
	c1 = 0 - af
	goto bo
bq:
	gD = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	y = gD
	goto br
bt:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bH
	}
	gI = m.G22
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, de, gJ)
	a = m.M
	if gK == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	df = Fn4134(m, bg)
	a = m.M
	if df == 0 {
		goto X
	}
	z = df
	goto af
bu:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bI
	}
	gN = m.G22
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, di, gO)
	a = m.M
	if gP == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dj = Fn4134(m, bh)
	a = m.M
	if dj == 0 {
		goto Y
	}
	p = dj
	goto ag
bv:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dk {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dk + 1
bJ:
	dl = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dl {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dl + 1
bK:
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	do = b + 64
	ai = bi
	K = bj
	dp = 3
	goto bw
bx:
	bl = 0
	aj = Fn4233(m, z, L, bl)
	a = m.M
	if aj == bl {
		bG = L
		bH = bl
		bI = bk
		goto w
	}
	dv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dv {
		goto ar
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dw
	if dw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	dx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dx {
		goto as
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dy
	if dy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, gV, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto at
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	dB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dB {
		goto au
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dC
	if dC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
au:
	if ak == 0 {
		at = bk
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto b
bC:
	gZ = m.Env.PyObject_GetAttr(m, c, dF)
	a = m.M
	q = gZ
	goto bD
bE:
	g3 = m.Env.PyObject_GetAttr(m, q, dH)
	a = m.M
	A = g3
	goto bF
bG:
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto aw
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	if dL == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dO + 1
bM:
	dP = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[72])))
	bp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[85])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bp, g5)
	a = m.M
	if al == 0 {
		goto bN
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		r = al
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dQ + 1
	r = al
ax:
	dT = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[72])))
	bq = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[74])))
	ha = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bq, ha)
	a = m.M
	if am == 0 {
		goto bO
	}
	dU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dU {
		s = am
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dU + 1
	s = am
ay:
	he = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hf = m.G12
	if he == hf {
		goto bP
	}
	d1 = b + 68
	an = s
	N = 0
	d2 = -2147483646
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hh
	O = Fn4130(m, an, d1, d2)
	a = m.M
	if N == 0 {
		goto C
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d3 {
		goto C
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d4
	if d4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	d5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d5 {
		goto az
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d6
	if d6 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
az:
	bt = 870
	if O != 0 {
		goto bR
	}
	d7 = 0
	e = d7
	f = r
	g = d7
	h = bt
	goto a
bL:
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ej + 1
bS:
	ek = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[72])))
	bv = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[85])))
	hl = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bv, hl)
	a = m.M
	if aE == 0 {
		goto bT
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = el + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
bV:
	ep = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[72])))
	bw = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[74])))
	hq = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bw, hq)
	a = m.M
	if aq == 0 {
		goto bW
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eq {
		t = aq
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eq + 1
	t = aq
aA:
	hu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hv = m.G12
	if hu == hv {
		goto bX
	}
	ex = b + 68
	ar = t
	P = 0
	ey = -2147483646
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hx
	Q = Fn4130(m, ar, ex, ey)
	a = m.M
	if P == 0 {
		goto D
	}
	ez = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ez {
		goto D
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eA
	if eA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	eB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eB {
		goto aB
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC
	if eC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	aF = 872
	if Q != 0 {
		goto bZ
	}
	eD = 0
	bA = eD
	bB = eD
	bC = aF
	goto y
bN:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto b0
	}
	g6 = m.G22
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, dR, g7)
	a = m.M
	if g8 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	dS = Fn4134(m, bp)
	a = m.M
	if dS == 0 {
		goto Z
	}
	r = dS
	goto ax
bO:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto b1
	}
	hb = m.G22
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, dV, hc)
	a = m.M
	if hd == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	dW = Fn4134(m, bq)
	a = m.M
	if dW == 0 {
		goto aa
	}
	s = dW
	goto ay
bP:
	br = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dX {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dX + 1
b2:
	dY = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dY + 1
b3:
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto aC
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d0
	if d0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aC:
	d1 = b + 64
	an = br
	N = bs
	d2 = 3
	goto bQ
bR:
	bu = 0
	ao = Fn4233(m, r, O, bu)
	a = m.M
	if ao == bu {
		e = O
		f = r
		g = bu
		h = bt
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d8 {
		goto aD
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d9
	if d9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	ea = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ea {
		goto aE
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eb
	if eb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[84])))
	ec = 0
	aD = m.Env.PyObject_VectorcallMethod(m, hj, b+64, int32(-2147483645), ec)
	a = m.M
	if ap == ec {
		goto E
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ed {
		goto E
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ee
	if ee != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ef {
		goto aF
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eg
	if eg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aF:
	if aD == 0 {
		at = bt
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto b
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto b
bT:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto aG
	}
	hm = m.G22
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, em, hn)
	a = m.M
	if ho != 0 {
		goto b4
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	eV = en
	goto ab
aG:
	eo = Fn4134(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eo
	if eo == 0 {
		goto z
	}
	goto bV
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bW:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto b5
	}
	hr = m.G22
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, er, hs)
	a = m.M
	if ht == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	es = Fn4134(m, bw)
	a = m.M
	if es == 0 {
		goto z
	}
	t = es
	goto aA
bX:
	bx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	by = *(*int32)(unsafe.Add(a, uint32(t)+12))
	et = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < et {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = et + 1
b6:
	eu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eu {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eu + 1
b7:
	ev = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ev {
		goto aH
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ew
	if ew != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	ex = b + 64
	ar = bx
	P = by
	ey = 3
	goto bY
bZ:
	bz = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = Fn4233(m, aG, Q, bz)
	a = m.M
	if R == bz {
		bA = Q
		bB = bz
		bC = aF
		goto y
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eE {
		goto aI
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eF
	if eF != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eH {
		goto aJ
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eI
	if eI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	as = Fn4233(m, R, U, 0)
	a = m.M
	if as == 0 {
		eJ = 0
		i = eJ
		B = d
		j = eJ
		k = c
		l = eG
		C = aF
		n = R
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eK {
		goto aK
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eL
	if eL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.Env.PyObject_VectorcallMethod(m, hz, b+64, int32(-2147483646), int32(0))
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto aL
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eN
	if eN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	eO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eO {
		goto aM
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eP
	if eP != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	if aH == 0 {
		at = aF
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eQ {
		goto b
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eR
	if eR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto b
}
func Fn4327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, f, i, j, p, g, d, q, r, h, k, l, s int32
	var t, u, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= o>>1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = e<<2 + -4
	if j == 0 {
		c = i
		goto a
	}
	base.MemoryCopy(m, f, f+4, j)
	c = i
a:
	m.G0 = b + 16
	return c
b:
	p = m.G5
	if l1 != p {
		goto c
	}
	g = 0
	d = m.Env.PyLong_FromSsize_t(m, g)
	a = m.M
	if d == g {
		c = g
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = m.Env.PyObject_VectorcallMethod(m, r, b+8, int32(-2147483646), int32(0))
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		c = h
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = h
	goto a
c:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	u = m.Env.PyObject_VectorcallMethod(m, t, b+8, int32(-2147483646), int32(0))
	a = m.M
	c = u
	goto a
}
func Fn8703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, fg, c, bS, bT, i, bU, bV, a9, ba, bW, bX, fh, fi, bY, fj int32
	var aD, bZ, bb, b0, fk, b1, fl, b2, bc, b3, aE, b4, bd, b5, fm, aF int32
	var b6, fn, b7, fo, fp, aG, b8, fq, aH, fr, fs, ft, aI, b9, ca, aJ int32
	var cb, cc, aK, cd, ce, aL, cf, cg, ch, ci, cj, Z, aa, ab, ck, aM int32
	var ac, cl, fu, cm, cn, L, fv, fw, co, cp, cq, cr, cs, b, ct, cu int32
	var cv, cw, fx, fy, fz, fA, cx, cy, fB, be, fC, ad, cz, cA, fD, fE int32
	var fF, cB, bf, cC, fG, f, fH, ae, fI, fJ, bg, fK, fL, fM, fN, cD int32
	var n, fO, fP, fQ, fR, fS, bh, cE, cF, cG, cH, fT, af, fU, fV, bi int32
	var fW, fX, fY, fZ, cI, o, f0, f1, f2, f3, f4, bj, cJ, cK, cL, cM int32
	var f5, ag, f6, f7, bk, f8, f9, ga, cN, p, gb, gc, gd, ge, gf, bl int32
	var cO, cP, cQ, gg, ah, cR, cS, cT, gh, bm, gi, ai, cU, gj, cV, cW int32
	var gk, gl, gm, bn, gn, aj, bo, cX, cY, aN, gp, gq, j, gr, cZ, gs int32
	var aO, gt, gu, gv, c0, N, gw, gx, O, c1, c2, gy, gz, ak, al, c3 int32
	var c4, bp, bq, c5, c6, t, aP, P, aQ, c7, gA, A, c8, am, c9, da int32
	var db, dc, dd, de, br, df, dg, dh, di, dj, dk, dl, dm, dn, gB, bs int32
	var gC, an, do, gD, dp, dq, gE, gF, gG, bt, gH, ao, bu, dr, ds, gI int32
	var ap, gJ, Q, gK, bv, gL, gM, gN, gO, dt, q, gP, gQ, gR, gS, gT int32
	var bw, du, dv, dw, dx, gU, bx, gV, aq, dy, dz, gW, gX, gY, dA, by int32
	var bz, dB, dC, u, dD, gZ, dE, g0, g1, dF, dG, dH, bA, dI, dJ, dK int32
	var aR, bB, dL, g2, dM, dN, ar, g3, g4, dO, dP, dQ, dR, r, dS, as int32
	var aS, aT, aU, aV, g5, g, g6, dT, aW, dU, dV, dW, dX, dY, dZ, g7 int32
	var g8, d0, g9, ha, hb, at, aX, d1, d2, d3, hc, hd, d4, k, d5, d6 int32
	var he, hf, hg, hh, d7, d8, d9, ea, eb, aY, hi, hj, v, hk, hl, bC int32
	var bD, ec, ed, ee, ef, eg, aZ, R, eh, bE, hm, hn, B, ei, au, ej int32
	var ek, el, em, en, eo, ep, w, x, y, eq, er, es, h, et, bF, eu int32
	var ho, hp, hq, ev, ew, hr, hs, ht, bG, av, hu, hv, hw, hx, l, aw int32
	var ax, S, T, U, bH, ex, ey, s, hy, hz, bI, bJ, ez, eA, eB, eC int32
	var eD, C, V, eE, bK, hA, hB, D, eF, ay, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, bL, eQ, eR, W, X, Y, a0, a1, a2, a3, a4, bM int32
	var eS, eT, az, z, aA, aB, eU, eV, bN, bO, bP, E, F, G, eW, eX int32
	var H, I, eY, eZ, d, e, e0, J, K, e1, e2, a5, e3, e4, a6, e5 int32
	var e6, a7, e7, e8, a8, e9, fa, fb, fc, aC int32
	var fd, hC, hD, bQ, fe, ff int64
	_, _, _, _ = ft, fv, g3, hd
	bR = 0
	fg = m.G0
	c = fg - 64
	m.G0 = c
	fd = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fd
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fd
	bS = 1
	if bS < l2 {
		goto aI
	}
	bT = bS
aJ:
	i = m.Env.PyTuple_FromArray(m, l1+4, bT+-1)
	a = m.M
	if i == 0 {
		aC = bR
		goto j
	}
	bU = m.G1
	hC = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hD
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto I
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 <= -1 {
		goto d
	}
	if a9 == 0 {
		goto I
	}
	if l2 == 0 {
		goto J
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ba
	bX = 0
	fh = m.G1
	fi = Fn8678(m, l3, l1+l2<<2, c+32, c+48|4, bX, a9, fh+38722)
	a = m.M
	if fi < bX {
		goto aL
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bY != 0 {
		bb = bY
		goto aM
	}
	fj = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[90])))
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bZ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bZ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aD
	bb = aD
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b0 != 0 {
		bc = b0
		goto aO
	}
	fk = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < b1 {
		goto aP
	}
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(fl))) = b1 + 1
aP:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b2
	bc = b2
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b3 != 0 {
		Z = bb
		aa = bc
		ab = b3
		goto K
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b4 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b4 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aE
	Z = bb
	aa = bc
	ab = aE
K:
	ck = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[91])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[92])))
	if cl < 1 {
		goto L
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if fu != 24 {
		goto L
	}
	cm = m.G1
	cn = cl + -1
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[92]))) = cn
	L = *(*int32)(unsafe.Add(a, uint32(cm+1031220+cn<<2)+1700))
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = bQ
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(L))) = bQ
	fv = m.Env.PyObject_Init(m, L, aM)
	a = m.M
	m.Env.PyObject_GC_Track(m, L)
	a = m.M
	b = L
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ct {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ct + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cu + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cw + 1
aV:
	fx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+64))
	if fy != 0 {
		goto M
	}
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[98])))
	cx = m.Env.PyObject_IsInstance(m, ac, fA)
	a = m.M
	if cx == 0 {
		goto aW
	}
	if cx != -1 {
		goto M
	}
	d = b
	e = 479
a:
	e0 = m.G1
	Fn8573(m, e0+38691, e, e0+1635)
	a = m.M
	J = d
	K = 0
k:
	e1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e1 {
		goto N
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e2
	if e2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if a5 == 0 {
		goto r
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e3 {
		goto r
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e4
	if e4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if a6 == 0 {
		goto s
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e5 {
		goto s
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e6
	if e6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a7 == 0 {
		goto t
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e7 {
		goto t
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e8
	if e8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if a8 == 0 {
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e9 {
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fa
	if fa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
u:
	fb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= fb {
		aC = K
		goto j
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fc
	if fc != 0 {
		aC = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aC = K
j:
	m.G0 = c + 64
	return aC
aI:
	bT = l2
	goto aJ
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aJ == 0 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cb {
		goto v
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cc
	if cc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
v:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aK == 0 {
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cd {
		goto w
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ce
	if ce != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aL == 0 {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cf {
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
x:
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= ch {
		goto O
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	cj = m.G1
	Fn8573(m, cj+38691, 410, cj+1635)
	a = m.M
	aC = bR
	goto j
aL:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aI == 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b9 {
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ca
	if ca != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 38722
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH + 7219
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH + 125320
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, aH+124861, c)
	a = m.M
	goto d
I:
	if l2 < 1 {
		goto J
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b5 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bd
	fm = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[90])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b6 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	fn = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < b7 {
		goto aZ
	}
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(fo))) = b7 + 1
aZ:
	fp = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fp
	aG = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b8 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aG
	fq = m.G5
	Z = aF
	aa = fq
	ab = aG
	goto K
L:
	fw = *(*int32)(unsafe.Add(a, uint32(aM)+152))
	co = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, aM, 0)
	a = m.M
	if co != 0 {
		b = co
		goto aR
	}
	cp = 410
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		d = cq
		e = cp
		goto a
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	d = cs
	e = cp
	goto a
l:
	if H == 0 {
		d = b
		e = I
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eY {
		d = b
		e = I
		goto a
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	if eZ != 0 {
		d = b
		e = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = b
	e = I
	goto a
g:
	eW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eW {
		H = F
		I = G
		goto l
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eX
	if eX != 0 {
		H = F
		I = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	H = F
	I = G
	goto l
P:
	if bN == 0 {
		H = bO
		I = bP
		goto l
	}
	E = bN
	F = bO
	G = bP
	goto g
h:
	if z == 0 {
		goto y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eU {
		goto y
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	bN = az
	bO = aB
	bP = aA
	goto P
Q:
	bM = 0
	eS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eS {
		az = a4
		z = a2
		aA = a3
		aB = bM
		goto h
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eT
	if eT != 0 {
		az = a4
		z = a2
		aA = a3
		aB = bM
		goto h
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	az = a4
	z = a2
	aA = a3
	aB = bM
	goto h
i:
	a0 = 0
	if W == a0 {
		az = a0
		z = X
		aA = Y
		aB = a0
		goto h
	}
	a1 = W
	a2 = X
	a3 = Y
	a4 = a0
	goto Q
z:
	hy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hz = m.G12
	if hy == hz {
		goto a1
	}
	eD = c + 36
	C = 0
	V = s
	eE = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	bK = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hB
	D = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[97])))
	if D == 0 {
		eN = C
		eO = V
		goto a3
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eF + 1
a4:
	ay = m.Env.PyObject_Vectorcall(m, V, eD, eE, D)
	a = m.M
	if C == 0 {
		goto A
	}
	eG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eG {
		goto A
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eH
	if eH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		goto R
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	eK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eK {
		goto S
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eL
	if eL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	if ay != 0 {
		goto a5
	}
	eM = 0
	eN = eM
	eO = eM
a3:
	W = eN
	X = eO
	Y = 480
	goto i
aW:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cC {
		f = bf
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cC + 1
	fG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = fG
a6:
	fH = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[99])))
	fI = m.G5
	if ae != fI {
		goto a7
	}
	fJ = m.G5
	if f != fJ {
		goto m
	}
b:
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dl {
		goto e
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dm
	if dm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	dn = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[93])))
	bs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[100])))
	gC = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bs, gC)
	a = m.M
	if an == 0 {
		goto a8
	}
	do = *(*int32)(unsafe.Add(a, uint32(an)))
	if do < 1073741824 {
		goto a9
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gD == an {
		goto B
	}
f:
	u = m.Env.PyList_New(m, int32(1))
	a = m.M
	if u != 0 {
		goto ba
	}
	d = b
	e = 495
	goto a
M:
	cy = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[93])))
	be = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[94])))
	fC = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fB, be, fC)
	a = m.M
	if ad == 0 {
		goto bb
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cz {
		s = ad
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cz + 1
	s = ad
	goto z
bb:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto T
	}
	fD = m.G22
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_GivenExceptionMatches(m, cA, fE)
	a = m.M
	if fF != 0 {
		goto bc
	}
	d = b
	e = 480
	goto a
T:
	cB = Fn8576(m, be)
	a = m.M
	if cB != 0 {
		s = cB
		goto z
	}
	d = b
	e = 480
	goto a
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
n:
	bH = 0
	ex = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ex {
		W = T
		X = bH
		Y = U
		goto i
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ey
	if ey != 0 {
		W = T
		X = bH
		Y = U
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	W = T
	X = bH
	Y = U
	goto i
bd:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto be
	}
	d = b
	e = 503
	goto a
bf:
	eq = 0
	Fn8608(m, au, eq, eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < er {
		d = b
		e = aY
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = es
	if es != 0 {
		d = b
		e = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	d = b
	e = aY
	goto a
c:
	if w != 0 {
		S = w
		T = x
		U = y
		goto n
	}
	W = x
	X = 0
	Y = y
	goto i
U:
	if cH == 0 {
		goto b
	}
	fT = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[101])))
	fU = m.G5
	if af != fU {
		goto bg
	}
	fV = m.G5
	if f == fV {
		goto b
	}
C:
	cI = 486
	o = m.Env.PyObject_RichCompare(m, f, af, int32(3))
	a = m.M
	if o != 0 {
		goto bh
	}
	w = f
	x = 0
	y = cI
	goto c
m:
	cD = 486
	n = m.Env.PyObject_RichCompare(m, f, ae, int32(3))
	a = m.M
	if n != 0 {
		goto bi
	}
	w = f
	x = 0
	y = cD
	goto c
a7:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fK = m.G10
	if bg == fK {
		goto m
	}
	fL = m.G26
	if bg != fL {
		goto bj
	}
	if f == ae {
		goto b
	}
	goto m
bj:
	fM = m.G27
	if bg != fM {
		goto m
	}
	if f == ae {
		goto b
	}
	fN = m.Env.PyUnicode_Equal(m, f, ae)
	a = m.M
	cH = base.B2i32(fN == 0)
	goto U
bi:
	fO = m.G18
	if n == fO {
		goto V
	}
	fP = m.G17
	if n == fP {
		goto V
	}
	fQ = m.G5
	if n != fQ {
		goto bk
	}
V:
	fR = m.G18
	bh = base.B2i32(n == fR)
bl:
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cF
	if cF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	cG = 0
	if bh < cG {
		w = f
		x = cG
		y = cD
		goto c
	}
	cH = bh
	goto U
bk:
	fS = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bh = fS
	goto bl
X:
	if cM == 0 {
		goto b
	}
	f5 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[102])))
	f6 = m.G5
	if ag != f6 {
		goto bm
	}
	f7 = m.G5
	if f != f7 {
		goto o
	}
	ah = 0
p:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto Y
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if ah == 0 {
		goto e
	}
	cT = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[93])))
	bm = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[100])))
	gi = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bm, gi)
	a = m.M
	if ai == 0 {
		goto bn
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cU < 1073741824 {
		goto bo
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gj != ai {
		goto D
	}
	goto e
bg:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fW = m.G10
	if bi == fW {
		goto C
	}
	fX = m.G26
	if bi != fX {
		goto bp
	}
	if f == af {
		goto b
	}
	goto C
bp:
	fY = m.G27
	if bi != fY {
		goto C
	}
	if f == af {
		goto b
	}
	fZ = m.Env.PyUnicode_Equal(m, f, af)
	a = m.M
	cM = base.B2i32(fZ == 0)
	goto X
bh:
	f0 = m.G18
	if o == f0 {
		goto Z
	}
	f1 = m.G17
	if o == f1 {
		goto Z
	}
	f2 = m.G5
	if o != f2 {
		goto bq
	}
Z:
	f3 = m.G18
	bj = base.B2i32(o == f3)
br:
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	cL = 0
	if bj < cL {
		w = f
		x = cL
		y = cI
		goto c
	}
	cM = bj
	goto X
bq:
	f4 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bj = f4
	goto br
bs:
	gg = m.Env.PyUnicode_Equal(m, f, ag)
	a = m.M
	ah = base.B2i32(gg == 0)
	goto p
o:
	cN = 486
	p = m.Env.PyObject_RichCompare(m, f, ag, int32(3))
	a = m.M
	if p != 0 {
		goto bt
	}
	w = f
	x = 0
	y = cN
	goto c
bm:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f8 = m.G10
	if bk == f8 {
		goto o
	}
	f9 = m.G26
	if bk != f9 {
		goto bu
	}
	if f != ag {
		goto o
	}
	ah = 0
	goto p
bu:
	ga = m.G27
	if bk != ga {
		goto o
	}
	if f != ag {
		goto bs
	}
	ah = 0
	goto p
bt:
	gb = m.G18
	if p == gb {
		goto ab
	}
	gc = m.G17
	if p == gc {
		goto ab
	}
	gd = m.G5
	if p != gd {
		goto bv
	}
ab:
	ge = m.G18
	bl = base.B2i32(p == ge)
bw:
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto ac
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cP
	if cP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	cQ = 0
	if cQ <= bl {
		ah = bl
		goto p
	}
	w = f
	x = cQ
	y = cN
	goto c
bv:
	gf = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bl = gf
	goto bw
D:
	aN = 487
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[94])))
	j = Fn8560(m, gq)
	a = m.M
	if j == 0 {
		d = b
		e = aN
		goto a
	}
	gr = m.G1
	cZ = 0
	gs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = m.Env.PyObject_Repr(m, gs)
	a = m.M
	if aO == cZ {
		goto ad
	}
	gt = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[103])))
	gu = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	gv = m.G27
	if gu == gv {
		N = aO
		goto bx
	}
	c0 = Fn8704(m, aO, gt)
	a = m.M
	if c0 == 0 {
		goto ad
	}
	N = c0
bx:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[104])))
	O = m.Env.PyUnicode_Concat(m, gx, N)
	a = m.M
	if O != 0 {
		goto by
	}
	a1 = N
	a2 = 0
	a3 = 488
	a4 = j
	goto Q
ae:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 1073741823 < bo {
		goto af
	}
	cY = bo + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	if cX == aj {
		goto e
	}
	goto D
bn:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ag
	}
	gk = m.G22
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, cW, gl)
	a = m.M
	if gm != 0 {
		goto bz
	}
	d = b
	e = 486
	goto a
bo:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cV
	aj = ai
	bo = cV
	goto ae
ag:
	bn = Fn8576(m, bm)
	a = m.M
	if bn != 0 {
		goto bA
	}
	d = b
	e = 486
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bA:
	gn = *(*int32)(unsafe.Add(a, uint32(bn)))
	aj = bn
	bo = gn
	goto ae
af:
	if cX == aj {
		goto e
	}
	goto D
ad:
	E = j
	F = cZ
	G = 488
	goto g
by:
	c1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c1 {
		goto ah
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c2
	if c2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	gy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gz = m.G12
	if gy == gz {
		goto bB
	}
	t = j
	aP = c + 36
	P = 0
	aQ = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	c7 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gA
	A = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[97])))
	if A != 0 {
		goto bC
	}
	df = t
	dg = P
	dh = O
bD:
	az = df
	z = dg
	aA = 487
	aB = dh
	goto h
bB:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c3 + 1
bE:
	c4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c4 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c4 + 1
bF:
	bp = 2
	bq = c + 32
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		t = ak
		aP = bq
		P = al
		aQ = bp
		goto E
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		t = ak
		aP = bq
		P = al
		aQ = bp
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = ak
	aP = bq
	P = al
	aQ = bp
	goto E
bG:
	di = 0
	Fn8608(m, am, di, di)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dj {
		d = b
		e = aN
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dk
	if dk != 0 {
		d = b
		e = aN
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	d = b
	e = aN
	goto a
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c8 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c8 + 1
bH:
	am = m.Env.PyObject_Vectorcall(m, t, aP, aQ, A)
	a = m.M
	Fn8546(m, P)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c9 {
		goto ai
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = da
	if da != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto ak
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	if am != 0 {
		goto bG
	}
	br = 0
	df = br
	dg = br
	dh = br
	goto bD
B:
	gI = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[101])))
	gJ = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap != gJ {
		goto bI
	}
	gK = m.G5
	if Q != gK {
		goto q
	}
F:
	dx = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[93])))
	bx = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[106])))
	gV = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bx, gV)
	a = m.M
	if aq == 0 {
		goto bJ
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		by = aq
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dy + 1
	by = aq
al:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	dB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dB {
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dC
	if dC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto f
am:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 1073741823 < bu {
		goto an
	}
	ds = bu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds
	if ds != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	if dr != ao {
		goto f
	}
	goto B
a8:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto ao
	}
	gE = m.G22
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dq, gF)
	a = m.M
	if gG != 0 {
		goto bK
	}
	d = b
	e = 492
	goto a
a9:
	dp = do + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = dp
	ao = an
	bu = dp
	goto am
ao:
	bt = Fn8576(m, bs)
	a = m.M
	if bt != 0 {
		goto bL
	}
	d = b
	e = 492
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bL:
	gH = *(*int32)(unsafe.Add(a, uint32(bt)))
	ao = bt
	bu = gH
	goto am
an:
	if dr != ao {
		goto f
	}
	goto B
ap:
	if dw == 0 {
		goto f
	}
	goto F
q:
	dt = 492
	q = m.Env.PyObject_RichCompare(m, Q, ap, int32(2))
	a = m.M
	if q == 0 {
		d = b
		e = dt
		goto a
	}
	gP = m.G18
	if q == gP {
		goto aq
	}
	gQ = m.G17
	if q == gQ {
		goto aq
	}
	gR = m.G5
	if q != gR {
		goto bM
	}
aq:
	gS = m.G18
	bw = base.B2i32(q == gS)
bN:
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto ar
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	if bw < 0 {
		d = b
		e = dt
		goto a
	}
	dw = bw
	goto ap
bI:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gL = m.G10
	if bv == gL {
		goto q
	}
	gM = m.G26
	if bv != gM {
		goto bO
	}
	if Q == ap {
		goto F
	}
	goto q
bO:
	gN = m.G27
	if bv != gN {
		goto q
	}
	if Q == ap {
		goto F
	}
	gO = m.Env.PyUnicode_Equal(m, Q, ap)
	a = m.M
	dw = base.B2i32(gO != 0)
	goto ap
bM:
	gT = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bw = gT
	goto bN
bJ:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto as
	}
	gW = m.G22
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dz, gX)
	a = m.M
	if gY != 0 {
		goto bP
	}
	d = b
	e = 493
	goto a
as:
	dA = Fn8576(m, bx)
	a = m.M
	if dA != 0 {
		by = dA
		goto al
	}
	d = b
	e = 493
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
ba:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dD {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD + 1
bQ:
	gZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = ac
	dE = 0
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g1 = m.Env.PyList_Extend(m, u, g0)
	a = m.M
	if !(dE <= g1) {
		S = u
		T = dE
		U = 495
		goto n
	}
	dF = m.Env.PyList_AsTuple(m, u)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dG {
		goto at
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dH
	if dH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	if dF == 0 {
		d = b
		e = 495
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dF
	dI = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dI {
		goto au
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dJ
	if dJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
au:
	dK = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[107])))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[108])))
	if dL < 1 {
		goto av
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if g2 != 16 {
		goto av
	}
	dM = m.G1
	dN = dL + -1
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[108]))) = dN
	ar = *(*int32)(unsafe.Add(a, uint32(dM+1031220+dN<<2)+1736))
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = fe
	*(*int64)(unsafe.Add(a, uint32(ar))) = fe
	g3 = m.Env.PyObject_Init(m, ar, aR)
	a = m.M
	m.Env.PyObject_GC_Track(m, ar)
	a = m.M
	r = ar
bR:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bB
	dS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dS {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dS + 1
bS:
	as = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[109])))
	aT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[110])))
	aU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[111])))
	aV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[112])))
	g5 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[113])))
	g = m.Env.X_PyObject_GC_New(m, g5)
	a = m.M
	if g == 0 {
		at = r
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	g6 = m.G2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g6 + 4653
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dT {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dT + 1
bT:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aW
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(aW)
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ff
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ff
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aW
	if aT == aW {
		goto aw
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dU + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aT
	if aU == 0 {
		goto ax
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dV {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dV + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aU
	if aS == 0 {
		goto ay
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aS
	if aV == 0 {
		goto az
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dX + 1
az:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aV
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dY {
		goto aA
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dZ
	if dZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+60)))
	g8 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(g8)
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d0
	if g7 != d0 {
		g9 = m.G1
		ha = m.G9
		hb = *(*int32)(unsafe.Add(a, uint32(ha)))
		m.Env.PyErr_SetString(m, hb, g9+54900)
		a = m.M
		S = g
		T = 0
		U = 496
		goto n
	}
	hc = m.G5
	hd = Fn8591(m, g, hc, c+32)
	a = m.M
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(d4)
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k != 0 {
		goto bU
	}
	S = g
	T = d4
	U = 496
	goto n
G:
	aX = 496
	d1 = m.G1
	Fn8573(m, d1+33793, aX, d1+1635)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		d = b
		e = aX
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d3
	if d3 != 0 {
		d = b
		e = aX
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = b
	e = aX
	goto a
av:
	g4 = *(*int32)(unsafe.Add(a, uint32(aR)+152))
	dO = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, aR, 0)
	a = m.M
	if dO != 0 {
		r = dO
		goto bR
	}
	dP = m.G5
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < dQ {
		at = dP
		goto G
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ + 1
	at = dR
	goto G
bU:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d5 {
		goto aB
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d6
	if d6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	he = m.G18
	if k == he {
		goto aC
	}
	hf = m.G17
	if k == hf {
		goto aC
	}
	hg = m.G5
	if k != hg {
		goto bV
	}
aC:
	hh = m.G18
	d9 = base.B2i32(k == hh)
bW:
	ea = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ea {
		goto aD
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eb
	if eb != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aD:
	if d9 != 0 {
		goto bd
	}
	aY = 497
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[94])))
	v = Fn8560(m, hj)
	a = m.M
	if v == 0 {
		d = b
		e = aY
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hl = m.G12
	if hk == hl {
		goto bX
	}
	eg = c + 36
	aZ = 0
	R = v
	eh = -2147483647
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aZ
	bE = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hn
	B = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[97])))
	if B == 0 {
		eo = aZ
		ep = R
		goto bZ
	}
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ei {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ei + 1
b0:
	au = m.Env.PyObject_Vectorcall(m, R, eg, eh, B)
	a = m.M
	Fn8546(m, aZ)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto aE
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		goto aF
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aF:
	if au != 0 {
		goto bf
	}
	en = 0
	eo = en
	ep = en
bZ:
	w = eo
	x = ep
	y = 497
	goto c
bV:
	d7 = 0
	d8 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if d7 <= d8 {
		d9 = d8
		goto bW
	}
	bN = k
	bO = d7
	bP = 496
	goto P
bX:
	bC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ec {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ec + 1
b1:
	ed = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ed {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ed + 1
b2:
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto aG
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	if ef != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	eg = c + 32
	aZ = bD
	R = bC
	eh = 2
	goto bY
be:
	et = 0
	bF = 503
	eu = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[116])))
	hp = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[117])))
	hq = m.Env.PyDict_SetItem(m, h, ho, hp)
	a = m.M
	if hq < et {
		E = h
		F = et
		G = bF
		goto g
	}
	ev = 0
	ew = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[118])))
	hs = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[119])))
	ht = m.Env.PyDict_SetItem(m, h, hr, hs)
	a = m.M
	if ht < ev {
		E = h
		F = ev
		G = bF
		goto g
	}
	bG = 0
	av = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[120])))
	hv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[109])))
	hw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[93])))
	hx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[121])))
	l = Fn8563(m, av+897072, bG, hu, b, hv, hw, hx)
	a = m.M
	if l == bG {
		E = h
		F = bG
		G = bF
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = h
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aw + 1
	if aw == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= ax {
		J = b
		K = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
	if ax == 1073741823 {
		J = b
		K = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		J = b
		K = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	J = b
	K = l
	goto k
a1:
	bI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ez {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ez + 1
b3:
	eA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eA {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eA + 1
b4:
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto aH
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aH:
	eD = c + 32
	C = bJ
	V = bI
	eE = 2
	goto a2
a5:
	eP = 0
	Fn8608(m, ay, eP, eP)
	a = m.M
	bL = 480
	eQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eQ {
		d = b
		e = bL
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eR
	if eR != 0 {
		d = b
		e = bL
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = b
	e = bL
	goto a
}
func Fn8979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fV, b, ca, fW, a1, cb, bE, cc, bF, cd, fX, fY, bG, ce, bH, cf int32
	var a2, fZ, f0, f1, f2, f3, cg, bI, bJ, ch, f4, ci, cj, bK, av, aw int32
	var f5, f6, f7, f8, ck, c, d, ax, cl, f9, bL, ga, aG, cm, cn, gb int32
	var gc, gd, co, R, ge, cp, gf, cq, gg, gh, S, n, cr, cs, gi, gj int32
	var bM, bN, ct, cu, cv, cw, cx, ay, aH, cy, cz, l, cA, cB, cC, cD int32
	var cE, gk, gl, cF, o, cG, cH, az, gm, cI, gn, gp, gq, cJ, gr, gs int32
	var bO, j, cK, cL, gt, cM, gu, cN, gv, gw, p, gx, aI, gy, gz, bP int32
	var gA, gB, gC, T, gD, gE, gF, gG, gH, bQ, cO, cP, cQ, cR, r, gI int32
	var aJ, cS, cT, aK, cU, cV, gJ, gK, cW, e, cX, cY, cZ, c0, gL, gM int32
	var c1, f, c2, c3, bR, c4, c5, gN, gO, c6, g, c7, c8, c9, da, db int32
	var gP, gQ, dc, h, dd, de, df, dg, gR, gS, dh, i, di, dj, s, dk int32
	var bS, bT, gT, gU, V, gV, dl, gW, dm, gX, gY, k, dn, do, dp, dq int32
	var dr, gZ, g0, Y, t, ds, dt, a3, g1, du, dv, dw, g2, g3, dx, g4 int32
	var aA, g5, g6, dy, g7, g8, dz, u, g9, ha, dA, hb, hc, hd, he, dB int32
	var hf, aB, hg, hh, dC, hi, hj, dD, bU, hk, hl, dE, hm, hn, ho, hp int32
	var dF, hq, aC, hr, hs, dG, ht, hu, dH, bV, hv, hw, dI, hx, hy, hz int32
	var hA, dJ, hB, aD, hC, hD, dK, hE, hF, dL, bW, hG, dM, dN, dO, hH int32
	var hI, dP, hJ, aE, hK, hL, dQ, hM, hN, aL, hO, hP, bX, bY, dR, dS int32
	var dT, dU, aF, a4, dV, dW, hQ, aM, dX, aN, dY, dZ, d0, d1, bZ, d2 int32
	var d3, b0, d4, d5, b1, d6, d7, b2, d8, d9, b3, ea, eb, ec, ed, ee int32
	var b4, ef, eg, eh, ei, ej, hR, hS, b5, ek, el, em, en, eo, ep, W int32
	var eq, er, hT, es, et, hU, hV, hW, eu, ev, ew, ex, aO, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, b6, b7 int32
	var b8, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, q, w, x int32
	var y, z, A, B, C, D, E, F, G, H, v, e1, e2, e3, e4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, e5, e6 int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, fh, fi, bk, fj, fk, aY, X, I, J, K, L, N, U, O, P int32
	var Q, bl, fl, fm, bm, fn, fo, bn, fp, fq, bo, fr, fs, bp, ft, fu int32
	var fv, b9, bq, br, bs, bt, bu, bv, bw, bx, by, fw, fx, an, ao, ap int32
	var aq, ar, as, at, au, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, bz, fM, fN, bA, fO, fP, aZ, bB, hX, hY, hZ, bC, fQ int32
	var fR, bD, fS, fT, fU, a0 int32
	var h0 int64
	_, _ = f1, hZ
	fV = m.G0
	b = fV - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ca = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fW
	h0 = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h0
	if l3 == 0 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 < 0 {
		goto d
	}
	if a1 == 0 {
		goto J
	}
	cb = l1 + l2<<2
	switch l2 {
	case 0:
		goto aJ
	case 1:
		goto K
	case 2:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 81436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 27635
	fZ = m.G15
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, a2+124861, b)
	a = m.M
e:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bD == 0 {
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fS {
		goto k
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fT
	if fT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
k:
	fU = m.G1
	Fn8765(m, fU+81396, 722, fU+3787)
	a = m.M
	a0 = 0
f:
	m.G0 = b + 112
	return a0
d:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bC == 0 {
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fQ {
		goto e
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fR
	if fR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bB + 81436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bB + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bB + 27635
	hX = m.G15
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_Format(m, hY, bB+124861, b+32)
	a = m.M
	goto d
aM:
	aZ = av + 2
	goto c
aN:
	aZ = av + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	cl = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[124])))
	bL = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[125])))
	ga = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, f9, bL, ga)
	a = m.M
	if aG == ax {
		goto aO
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cm {
		R = aG
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cm + 1
	R = aG
L:
	ge = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[126])))
	gf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if cq == 0 {
		goto aP
	}
	gg = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, R, cp)
	a = m.M
	S = gg
aQ:
	if S != 0 {
		goto aR
	}
	n = 0
	a5 = n
	a6 = R
	a7 = n
	a8 = n
	a9 = n
	ba = n
	bb = 731
	bc = n
	bd = n
	be = n
	bf = n
	bg = n
	bh = n
	bi = n
	bj = n
aS:
	e5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e5 {
		Z = a5
		aa = a7
		ab = a8
		ac = a9
		ad = ba
		ae = bb
		af = bc
		ag = bd
		ah = be
		ai = bf
		aj = bg
		ak = bh
		al = bi
		am = bj
		goto l
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e6
	if e6 != 0 {
		Z = a5
		aa = a7
		ab = a8
		ac = a9
		ad = ba
		ae = bb
		af = bc
		ag = bd
		ah = be
		ai = bf
		aj = bg
		ak = bh
		al = bi
		am = bj
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	Z = a5
	aa = a7
	ab = a8
	ac = a9
	ad = ba
	ae = bb
	af = bc
	ag = bd
	ah = be
	ai = bf
	aj = bg
	ak = bh
	al = bi
	am = bj
l:
	if ak == 0 {
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e7 {
		goto m
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e8
	if e8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	if aj == 0 {
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e9 {
		goto n
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fa
	if fa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	if ai == 0 {
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fb {
		goto o
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fc
	if fc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if ah == 0 {
		goto p
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fd {
		goto p
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fe
	if fe != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if ad == 0 {
		aP = Z
		aQ = aa
		aR = ab
		aS = ac
		aT = ae
		aU = af
		aV = ag
		aW = al
		aX = am
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ff {
		aP = Z
		aQ = aa
		aR = ab
		aS = ac
		aT = ae
		aU = af
		aV = ag
		aW = al
		aX = am
		goto h
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fg
	if fg != 0 {
		aP = Z
		aQ = aa
		aR = ab
		aS = ac
		aT = ae
		aU = af
		aV = ag
		aW = al
		aX = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aP = Z
	aQ = aa
	aR = ab
	aS = ac
	aT = ae
	aU = af
	aV = ag
	aW = al
	aX = am
h:
	I = aP
	J = aX
	K = aQ
	L = aR
	N = aS
	U = aT
	O = aU
	P = aV
	Q = aW
b:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bl == 0 {
		goto q
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fl {
		goto q
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fm
	if fm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bm == 0 {
		goto r
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fn {
		goto r
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fo
	if fo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
r:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bn == 0 {
		goto s
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fp {
		goto s
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fq
	if fq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bo == 0 {
		goto t
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fr {
		goto t
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fs
	if fs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
t:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bp == 0 {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ft {
		goto u
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fu
	if fu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
u:
	fv = m.G1
	Fn8765(m, fv+81396, U, fv+3787)
	a = m.M
	b9 = 0
	if I == b9 {
		an = b9
		ao = J
		ap = K
		aq = L
		ar = N
		as = O
		at = P
		au = Q
		goto v
	}
	bq = b9
	br = I
	bs = J
	bt = K
	bu = L
	bv = N
	bw = O
	bx = P
	by = Q
aT:
	fw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fw {
		an = bq
		ao = bs
		ap = bt
		aq = bu
		ar = bv
		as = bw
		at = bx
		au = by
		goto v
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fx
	if fx != 0 {
		an = bq
		ao = bs
		ap = bt
		aq = bu
		ar = bv
		as = bw
		at = bx
		au = by
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	an = bq
	ao = bs
	ap = bt
	aq = bu
	ar = bv
	as = bw
	at = bx
	au = by
v:
	if ap == 0 {
		goto w
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fy {
		goto w
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fz
	if fz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	if aq == 0 {
		goto x
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fA {
		goto x
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fB
	if fB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
x:
	if ar == 0 {
		goto y
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fC {
		goto y
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fD
	if fD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
y:
	if as == 0 {
		goto z
	}
	fE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fE {
		goto z
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fF
	if fF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	if at == 0 {
		goto A
	}
	fG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fG {
		goto A
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fH
	if fH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	if ao == 0 {
		goto B
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fI {
		goto B
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fJ
	if fJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	if au == 0 {
		goto C
	}
	fK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fK {
		goto C
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fL
	if fL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bz == 0 {
		goto D
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fM {
		goto D
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fN
	if fN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
D:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bA == 0 {
		a0 = an
		goto f
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fO {
		a0 = an
		goto f
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fP
	if fP != 0 {
		a0 = an
		goto f
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	a0 = an
	goto f
M:
	cg = (2 - l2) & 3
	if cg == 0 {
		bK = l2
		goto aU
	}
	bI = l2
	bJ = b + 56 + l2<<2
	ch = cg
aV:
	f4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if f4 == 0 {
		aZ = bI
		goto c
	}
	ci = bI + 1
	cj = ch + -1
	if cj != 0 {
		bI = ci
		bJ = bJ + 4
		ch = cj
		goto aV
	}
	bK = ci
aU:
	if uint32(l2+1) < 3 {
		goto g
	}
	av = bK
	aw = b + 56 + bK<<2
aW:
	f5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if f5 == 0 {
		aZ = av
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if f6 != 0 {
		goto aX
	}
	aZ = av + 1
	goto c
aJ:
	f2 = m.G1
	f3 = Fn8903(m, l3, cb, b+64, b+56, l2, a1, f2+81436)
	a = m.M
	if f3 < 0 {
		goto d
	}
	goto M
J:
	if l2 != 2 {
		goto aL
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ce + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cf {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cf + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	goto g
K:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cd + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF
	fX = m.G1
	fY = Fn8903(m, l3, cb, b+64, b+56, l2, a1, fX+81436)
	a = m.M
	if fY < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto M
aK:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cc + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	goto K
aX:
	f7 = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if f7 == 0 {
		goto aM
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if f8 == 0 {
		goto aN
	}
	ck = av + 4
	if ck != 2 {
		av = ck
		aw = aw + 16
		goto aW
	}
	goto g
E:
	X = 0
	I = X
	J = X
	K = X
	L = X
	N = X
	U = 731
	O = X
	P = X
	Q = X
	goto b
aO:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto a2
	}
	gb = m.G22
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, cn, gc)
	a = m.M
	if gd == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	co = Fn8768(m, bL)
	a = m.M
	if co == 0 {
		goto E
	}
	R = co
	goto L
aP:
	gh = m.Env.PyObject_GetAttr(m, R, cp)
	a = m.M
	S = gh
	goto aQ
N:
	aY = 0
	I = l
	J = fj
	K = o
	L = aY
	N = aY
	U = fk
	O = aY
	P = aY
	Q = aY
	goto b
O:
	bk = 0
	I = l
	J = fh
	K = o
	L = j
	N = bk
	U = fi
	O = bk
	P = bk
	Q = bk
	goto b
aR:
	cr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cr {
		goto P
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	gi = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gj = m.G12
	if gi == gj {
		goto a3
	}
	cx = b + 68
	ay = 0
	aH = S
	cy = -2147483648
a4:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	l = Fn8758(m, aH, cx, cy)
	a = m.M
	if ay == cz {
		goto F
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cA {
		goto F
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cB
	if cB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
F:
	cC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cC {
		goto Q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cD
	if cD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	if l == 0 {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cF = 0
	o = m.Env.PyObject_VectorcallMethod(m, gl, b+64, int32(-2147483646), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto R
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if o != 0 {
		goto a6
	}
	az = 0
	I = l
	J = cF
	K = az
	L = az
	N = az
	U = 732
	O = az
	P = az
	Q = az
	goto b
a3:
	bM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ct {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = ct + 1
a7:
	cu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cu {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cu + 1
a8:
	cv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cv {
		goto S
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cw
	if cw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	cx = b + 64
	ay = bN
	aH = bM
	cy = 1
	goto a4
a6:
	gm = m.G5
	if o == gm {
		goto a9
	}
	cI = 0
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[128])))
	gq = m.Env.PyObject_SetItem(m, l, gp, o)
	a = m.M
	if !(cI <= gq) {
		fj = cI
		fk = 734
		goto N
	}
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bO = 0
	j = m.Env.PyObject_VectorcallMethod(m, gs, b+64, int32(-2147483646), bO)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	if j == 0 {
		fj = bO
		fk = 735
		goto N
	}
	gt = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[129])))
	gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cN == 0 {
		goto bb
	}
	gv = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, d, cM)
	a = m.M
	p = gv
bc:
	if p != 0 {
		goto bd
	}
	fh = bO
	fi = 736
	goto O
bb:
	gw = m.Env.PyObject_GetAttr(m, d, cM)
	a = m.M
	p = gw
	goto bc
bd:
	gx = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[130])))
	gy = m.G5
	if aI != gy {
		goto be
	}
	gz = m.G5
	if p != gz {
		goto i
	}
	aJ = 1
j:
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto U
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	if aJ != 0 {
		goto bf
	}
	aK = 0
	aO = j
	ey = aK
	ez = aK
	eA = aK
	eB = aK
	eC = aK
bg:
	eD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eD {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eD + 1
bh:
	bq = aO
	br = l
	bs = eC
	bt = o
	bu = aO
	bv = ey
	bw = ez
	bx = eA
	by = eB
	goto aT
a:
	e1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e1 {
		goto V
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e2
	if e2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if q == 0 {
		goto G
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		goto G
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	if w == 0 {
		Z = l
		aa = o
		ab = j
		ac = x
		ad = y
		ae = z
		af = A
		ag = B
		ah = C
		ai = D
		aj = E
		ak = F
		al = G
		am = H
		goto l
	}
	a5 = l
	a6 = w
	a7 = o
	a8 = j
	a9 = x
	ba = y
	bb = z
	bc = A
	bd = B
	be = C
	bf = D
	bg = E
	bh = F
	bi = G
	bj = H
	goto aS
bi:
	gI = m.Env.PyUnicode_Equal(m, p, aI)
	a = m.M
	aJ = base.B2i32(gI != 0)
	goto j
i:
	T = m.Env.PyObject_RichCompare(m, p, aI, int32(2))
	a = m.M
	if T != 0 {
		goto bj
	}
	cR = 0
bk:
	r = 0
	q = r
	w = r
	x = r
	y = r
	z = 736
	A = r
	B = r
	C = r
	D = r
	E = r
	F = r
	G = r
	H = cR
	v = p
	goto a
be:
	bP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gA = m.G10
	if bP == gA {
		goto i
	}
	gB = m.G26
	if bP != gB {
		goto bl
	}
	if p != aI {
		goto i
	}
	aJ = 1
	goto j
bl:
	gC = m.G27
	if bP != gC {
		goto i
	}
	if p != aI {
		goto bi
	}
	aJ = 1
	goto j
bj:
	gD = m.G18
	if T == gD {
		goto W
	}
	gE = m.G17
	if T == gE {
		goto W
	}
	gF = m.G5
	if T != gF {
		goto bm
	}
W:
	gG = m.G18
	bQ = base.B2i32(T == gG)
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cO {
		goto X
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cP
	if cP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	cQ = 0
	if cQ <= bQ {
		aJ = bQ
		goto j
	}
	cR = cQ
	goto bk
bm:
	gH = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	bQ = gH
	goto bn
Y:
	e0 = 0
	q = eU
	w = eV
	x = e
	y = e0
	z = eW
	A = f
	B = g
	C = e0
	D = eX
	E = eY
	F = eZ
	G = i
	H = h
	v = s
	goto a
Z:
	eT = 0
	eU = eP
	eV = eQ
	eW = eR
	eX = eT
	eY = eT
	eZ = eS
	goto Y
H:
	eP = b6
	eQ = b7
	eR = b8
	eS = 0
	goto Z
aa:
	eO = 0
	q = d
	w = eM
	x = e
	y = eO
	z = 747
	A = f
	B = g
	C = k
	D = t
	E = eO
	F = eN
	G = i
	H = h
	v = s
	goto a
ab:
	q = d
	w = eK
	x = e
	y = u
	z = 748
	A = f
	B = g
	C = k
	D = t
	E = 0
	F = eL
	G = i
	H = h
	v = s
	goto a
ac:
	q = d
	w = eI
	x = e
	y = u
	z = 749
	A = f
	B = g
	C = k
	D = t
	E = 0
	F = eJ
	G = i
	H = h
	v = s
	goto a
ad:
	q = d
	w = eG
	x = e
	y = u
	z = 750
	A = f
	B = g
	C = k
	D = t
	E = 0
	F = eH
	G = i
	H = h
	v = s
	goto a
ae:
	eF = 0
	q = d
	w = eE
	x = e
	y = u
	z = 751
	A = f
	B = g
	C = k
	D = t
	E = eF
	F = eF
	G = i
	H = h
	v = s
	goto a
bf:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cU + 1
bo:
	cV = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cW = 0
	e = m.Env.PyObject_VectorcallMethod(m, gK, b+64, int32(-2147483646), cW)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto af
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if e == 0 {
		fh = cW
		fi = 737
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ + 1
bp:
	c0 = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	c1 = 0
	f = m.Env.PyObject_VectorcallMethod(m, gM, b+64, int32(-2147483646), c1)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if f == 0 {
		bR = 0
		I = l
		J = c1
		K = o
		L = j
		N = e
		U = 738
		O = bR
		P = bR
		Q = bR
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
bq:
	c5 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	c6 = 0
	g = m.Env.PyObject_VectorcallMethod(m, gO, b+64, int32(-2147483646), c6)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		goto ah
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if c8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if g == 0 {
		c9 = 0
		I = l
		J = c6
		K = o
		L = j
		N = e
		U = 739
		O = f
		P = c9
		Q = c9
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = da + 1
br:
	db = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dc = 0
	h = m.Env.PyObject_VectorcallMethod(m, gQ, b+64, int32(-2147483646), dc)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ai
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	if h == 0 {
		I = l
		J = dc
		K = o
		L = j
		N = e
		U = 740
		O = f
		P = g
		Q = 0
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = df + 1
bs:
	dg = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dh = 0
	i = m.Env.PyObject_VectorcallMethod(m, gS, b+64, int32(-2147483646), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if i == 0 {
		I = l
		J = h
		K = o
		L = j
		N = e
		U = 741
		O = f
		P = g
		Q = dh
		goto b
	}
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		aP = l
		aQ = o
		aR = j
		aS = e
		aT = 743
		aU = f
		aV = g
		aW = i
		aX = h
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dk + 1
bt:
	bS = 745
	bT = 0
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[125])))
	V = Fn8752(m, gU)
	a = m.M
	if V == bT {
		b6 = d
		b7 = bT
		b8 = bS
		goto H
	}
	gV = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[137])))
	gW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dm == 0 {
		goto bu
	}
	gX = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, V, dl)
	a = m.M
	k = gX
bv:
	if k != 0 {
		goto bw
	}
	dn = 0
	eU = d
	eV = bT
	eW = bS
	eX = V
	eY = dn
	eZ = dn
	goto Y
bu:
	gY = m.Env.PyObject_GetAttr(m, V, dl)
	a = m.M
	k = gY
	goto bv
bw:
	do = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < do {
		goto ak
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dp
	if dp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
bx:
	dr = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Y = 0
	t = m.Env.PyObject_VectorcallMethod(m, g0, b+64, int32(-2147483646), Y)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		goto al
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dt
	if dt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if t == 0 {
		a3 = 0
		q = d
		w = Y
		x = e
		y = a3
		z = 746
		A = f
		B = g
		C = k
		D = a3
		E = a3
		F = a3
		G = i
		H = h
		v = s
		goto a
	}
	g1 = m.G5
	if e != g1 {
		goto by
	}
	du = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < dv {
		u = du
		goto am
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = dv + 1
	u = dw
am:
	g9 = m.G5
	if f != g9 {
		goto bz
	}
	ha = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < dA {
		goto bA
	}
	hb = m.G5
	*(*int32)(unsafe.Add(a, uint32(hb))) = dA + 1
bA:
	hc = m.G5
	bU = hc
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bU
	hk = m.G5
	if g != hk {
		goto bC
	}
	hl = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < dE {
		goto bD
	}
	hm = m.G5
	*(*int32)(unsafe.Add(a, uint32(hm))) = dE + 1
bD:
	hn = m.G5
	bV = hn
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	hv = m.G5
	if h != hv {
		goto bF
	}
	hw = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < dI {
		goto bG
	}
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(hx))) = dI + 1
bG:
	hy = m.G5
	bW = hy
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	hG = m.G5
	if i != hG {
		goto bI
	}
	dM = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < dN {
		aL = dM
		goto I
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = dN + 1
	aL = dO
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	hO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hP = m.G12
	if hO == hP {
		goto bJ
	}
	aF = k
	a4 = 0
	dV = b + 64 | 4
	dW = -2147483648
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	hQ = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	if aM == 0 {
		ef = u
		eg = aF
		eh = t
		ei = a4
		goto bL
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dX + 1
bM:
	aN = m.Env.PyObject_Vectorcall(m, aF, dV, dW, aM)
	a = m.M
	Fn8733(m, a4)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto an
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	d0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d0 {
		goto ao
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d1
	if d1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d2 {
		goto ap
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d3
	if d3 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ea = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
at:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ed {
		goto au
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee
	if ee != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
au:
	b4 = 0
	if aN != 0 {
		goto bN
	}
	ef = b4
	eg = b4
	eh = b4
	ei = ec
bL:
	ej = 0
	q = d
	w = ej
	x = e
	y = ef
	z = bS
	A = f
	B = g
	C = eg
	D = eh
	E = ei
	F = ej
	G = i
	H = h
	v = s
	goto a
by:
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g3 = m.G10
	if g2 != g3 {
		goto bO
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		aA = e
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dx + 1
	aA = e
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	if aA != 0 {
		goto bP
	}
	eM = Y
	eN = 0
	goto aa
bO:
	g4 = Fn8973(m, e)
	a = m.M
	aA = g4
	goto av
bP:
	g5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	g6 = m.G10
	if g5 == g6 {
		dz = aA
		goto aw
	}
	dy = 0
	g7 = Fn8974(m, b+108)
	a = m.M
	if dy <= g7 {
		goto bQ
	}
	eM = 0
	eN = dy
	goto aa
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	u = dz
	goto am
bQ:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dz = g8
	goto aw
bz:
	hd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	he = m.G10
	if hd != he {
		goto bR
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		aB = f
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dB + 1
	aB = f
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	if aB != 0 {
		goto bS
	}
	eK = Y
	eL = 0
	goto ab
bR:
	hf = Fn8973(m, f)
	a = m.M
	aB = hf
	goto ax
bS:
	hg = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hh = m.G10
	if hg == hh {
		dD = aB
		goto ay
	}
	dC = 0
	hi = Fn8974(m, b+104)
	a = m.M
	if dC <= hi {
		goto bT
	}
	eK = 0
	eL = dC
	goto ab
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bU = dD
	goto bB
bT:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dD = hj
	goto ay
bC:
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hp = m.G10
	if ho != hp {
		goto bU
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		aC = g
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dF + 1
	aC = g
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	if aC != 0 {
		goto bV
	}
	eI = Y
	eJ = 0
	goto ac
bU:
	hq = Fn8973(m, g)
	a = m.M
	aC = hq
	goto az
bV:
	hr = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hs = m.G10
	if hr == hs {
		dH = aC
		goto aA
	}
	dG = 0
	ht = Fn8974(m, b+100)
	a = m.M
	if dG <= ht {
		goto bW
	}
	eI = 0
	eJ = dG
	goto ac
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bV = dH
	goto bE
bW:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dH = hu
	goto aA
bF:
	hz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hA = m.G10
	if hz != hA {
		goto bX
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dJ {
		aD = h
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dJ + 1
	aD = h
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	if aD != 0 {
		goto bY
	}
	eG = Y
	eH = 0
	goto ad
bX:
	hB = Fn8973(m, h)
	a = m.M
	aD = hB
	goto aB
bY:
	hC = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hD = m.G10
	if hC == hD {
		dL = aD
		goto aC
	}
	dK = 0
	hE = Fn8974(m, b+96)
	a = m.M
	if dK <= hE {
		goto bZ
	}
	eG = 0
	eH = dK
	goto ad
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	bW = dL
	goto bH
bZ:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dL = hF
	goto aC
bI:
	hH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hI = m.G10
	if hH != hI {
		goto b0
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dP {
		aE = i
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dP + 1
	aE = i
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	if aE == 0 {
		eE = Y
		goto ae
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hL = m.G10
	if hK == hL {
		aL = aE
		goto I
	}
	dQ = 0
	hM = Fn8974(m, b+92)
	a = m.M
	if hM < dQ {
		eE = dQ
		goto ae
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aL = hN
	goto I
b0:
	hJ = Fn8973(m, i)
	a = m.M
	aE = hJ
	goto aD
bJ:
	bX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dR {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dR + 1
b1:
	dS = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dS {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dS + 1
b2:
	dT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dT {
		goto aE
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dU
	if dU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aE:
	aF = bX
	a4 = bY
	dV = b + 64
	dW = 1
	goto bK
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	b5 = m.Env.PyObject_VectorcallMethod(m, hS, b+64, int32(-2147483646), int32(0))
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto aF
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	em = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < em {
		goto aG
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = en
	if en != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aG:
	eo = 0
	if b5 == 0 {
		b6 = eo
		b7 = 0
		b8 = 744
		goto H
	}
	ep = 743
	W = m.Env.PyList_New(m, int32(2))
	a = m.M
	if W == 0 {
		eP = eo
		eQ = 0
		eR = ep
		eS = b5
		goto Z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(eq))) = b5
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		es = eq
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = er + 1
	hT = *(*int32)(unsafe.Add(a, uint32(W)+12))
	es = hT
b3:
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = j
	et = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[140])))
	hW = m.Env.PyDict_SetItem(m, s, hV, W)
	a = m.M
	if hW < et {
		b6 = et
		b7 = W
		b8 = ep
		goto H
	}
	eu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eu {
		goto aH
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ev
	if ev != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aH:
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ew {
		goto aI
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	if ex != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	aO = s
	ey = e
	ez = f
	eA = g
	eB = i
	eC = h
	goto bg
}
func Fn8992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fJ, b, bV, fK, aK, bW, bk, bX, bl, bY, fL, fM, bm, bZ, bn, b0 int32
	var aL, fN, fO, fP, fQ, fR, b1, bo, bp, b2, fS, b3, b4, bq, Y, Z int32
	var fT, fU, fV, fW, b5, aa, b6, fX, fY, b7, fZ, f0, f1, e, b8, f2 int32
	var b9, f3, ca, f4, f5, n, cb, cc, f6, f7, f8, f9, cd, ce, ar, cf int32
	var cg, ch, ci, cj, ck, cl, ga, br, gb, as, cm, cn, gc, gd, ge, at int32
	var co, s, gf, cp, gg, cq, gh, gi, k, aM, cr, cs, gj, ct, gk, cu int32
	var gl, gm, ab, gn, gp, bs, bt, cv, cw, cx, cy, ac, cz, au, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, aN, cK, cL, F, h, gq, av, gr int32
	var gs, bu, gt, gu, gv, gw, cM, t, gx, gy, gz, gA, gB, bv, cN, cO int32
	var cP, cQ, gC, cR, gD, cS, gE, cT, gF, gG, l, f, gH, cU, gI, cV int32
	var gJ, gK, P, cW, cX, gL, gM, gN, bw, cY, cZ, c0, gO, gP, gQ, c1 int32
	var aO, d, c2, c3, c4, gR, c5, u, v, gS, bx, c6, gT, aw, by, c7 int32
	var gU, ad, c8, c9, da, db, gV, gW, gX, dc, dd, gY, gZ, g0, ax, ay int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, c, dp, dq, dr, g1 int32
	var g2, ds, g3, g4, g5, i, dt, bz, bA, du, g6, g7, dv, dw, dx, aP int32
	var g8, dy, g9, bB, aQ, aR, aS, dz, j, aT, az, o, Q, ha, hb, dA int32
	var hc, bC, dB, bD, dC, dD, bE, bF, dE, dF, hd, he, hf, dG, dH, dI int32
	var dJ, dK, hg, hh, hi, bG, aA, g, dL, dM, w, bH, dN, dO, hj, hk int32
	var aB, dP, dQ, dR, hl, hm, dS, dT, dU, dV, dW, dX, hn, ho, dY, R int32
	var hp, hq, dZ, hr, d0, d1, d2, d3, hs, ht, hu, hv, hw, d4, S, hx int32
	var hy, d5, hz, d6, d7, d8, d9, hA, hB, hC, ea, hD, hE, hF, eb, T int32
	var hG, hH, ec, hI, ed, ee, ef, eg, hJ, hK, hL, eh, U, hM, hN, ei int32
	var hO, ej, ek, el, em, hP, hQ, hR, en, V, hS, hT, eo, hU, ep, eq int32
	var er, es, hV, hW, hX, et, eu, ev, ew, ex, ey, p, x, ez, eA, eB int32
	var eC, hY, bI, hZ, aC, eD, eE, h0, h1, h2, eF, q, h3, eG, h4, eH int32
	var h5, h6, ae, h7, h8, bJ, bK, eI, eJ, eK, eL, aD, eM, af, eN, W int32
	var eO, eP, eQ, eR, eS, eT, eU, h9, bL, ia, bM, eV, eW, aU, eX, aE int32
	var aF, X, eY, eZ, bN, bO, bP, y, z, A, B, C, D, E, e0, aV int32
	var aW, aX, aY, aZ, a0, a1, e1, e2, e3, a2, e4, e5, e6, e7, e8, e9 int32
	var ag, ah, a3, a4, a5, a6, a7, a8, fa, fb, fc, fd, a9, ba, bb, bc int32
	var bd, be, fe, ff, fg, fh, fi, fj, fk, fl, G, H, I, J, K, L int32
	var N, fm, fn, ai, aj, ak, fo, bQ, bR, bS, bT, bU, fp, al, am, an int32
	var ao, aG, ap, aq, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, r, O int32
	var bf, fA, fB, bg, fC, fD, aH, bh, ib, ic, id, bi, fE, fF, bj, fG int32
	var fH, fI, aI, aJ int32
	var ie int64
	_, _ = fP, id
	fJ = m.G0
	b = fJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bV = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fK
	ie = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ie
	if l3 == 0 {
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto g
	}
	if aK == 0 {
		goto P
	}
	bW = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto Q
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL + 80611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL + 27635
	fN = m.G15
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, aL+124861, b)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bj == 0 {
		goto p
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fG {
		goto p
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fH
	if fH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
p:
	fI = m.G1
	Fn8765(m, fI+80571, 966, fI+3787)
	a = m.M
	aI = b
	aJ = 0
i:
	m.G0 = aI + 96
	return aJ
g:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bi == 0 {
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fE {
		goto h
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fF
	if fF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 80611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh + 27635
	ib = m.G15
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, bh+124861, b+32)
	a = m.M
	goto g
aN:
	aH = Y + 2
	goto e
aO:
	aH = Y + 3
	goto e
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fX = m.G16
	fY = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[141])))
	if b6 == fX {
		goto aP
	}
	fZ = m.G35
	if b6 != fZ {
		goto aQ
	}
aP:
	f0 = Fn8924(m, aa, b7)
	a = m.M
	e = f0
aR:
	if e != 0 {
		goto aS
	}
	b8 = m.G1
	Fn8765(m, b8+80571, 975, b8+3787)
	a = m.M
	r = b
	O = 0
k:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if bf == 0 {
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fA {
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fB
	if fB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
q:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if bg == 0 {
		aI = r
		aJ = O
		goto i
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fC {
		aI = r
		aJ = O
		goto i
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fD
	if fD != 0 {
		aI = r
		aJ = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aI = r
	aJ = O
	goto i
R:
	b1 = (2 - l2) & 3
	if b1 == 0 {
		bq = l2
		goto aT
	}
	bo = l2
	bp = b + 80 + l2<<2
	b2 = b1
aU:
	fS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if fS == 0 {
		aH = bo
		goto e
	}
	b3 = bo + 1
	b4 = b2 + -1
	if b4 != 0 {
		bo = b3
		bp = bp + 4
		b2 = b4
		goto aU
	}
	bq = b3
aT:
	if uint32(l2+1) < 3 {
		goto j
	}
	Y = bq
	Z = b + 80 + bq<<2
aV:
	fT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fT == 0 {
		aH = Y
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if fU != 0 {
		goto aW
	}
	aH = Y + 1
	goto e
aK:
	fQ = m.G1
	fR = Fn8903(m, l3, bW, b+64, b+80, l2, aK, fQ+80611)
	a = m.M
	if fR < 0 {
		goto g
	}
	goto R
P:
	if l2 != 2 {
		goto aM
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bZ + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b0 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	goto j
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bY {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bY + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	fL = m.G1
	fM = Fn8903(m, l3, bW, b+64, b+80, l2, aK, fL+80611)
	a = m.M
	if fM < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto R
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bX + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	goto Q
aW:
	fV = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if fV == 0 {
		goto aN
	}
	fW = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if fW == 0 {
		goto aO
	}
	b5 = Y + 4
	if b5 != 2 {
		Y = b5
		Z = Z + 16
		goto aV
	}
	goto j
aQ:
	f1 = m.Env.PyObject_GetItem(m, aa, b7)
	a = m.M
	e = f1
	goto aR
aS:
	f2 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[142])))
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if ca == 0 {
		goto a1
	}
	f4 = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, e, b9)
	a = m.M
	n = f4
a2:
	cb = 976
	cc = 0
	if n == cc {
		goto S
	}
	f6 = m.G18
	if n == f6 {
		goto T
	}
	f7 = m.G17
	if n == f7 {
		goto T
	}
	f8 = m.G5
	if n != f8 {
		goto a3
	}
T:
	f9 = m.G18
	cf = base.B2i32(n == f9)
a4:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	if cf != 0 {
		goto a5
	}
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
		h = ci
		goto V
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj + 1
	h = ck
V:
	gq = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[143])))
	gr = m.G5
	if av != gr {
		goto a6
	}
	gs = m.G5
	if h != gs {
		goto l
	}
r:
	gC = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < cR {
		goto a7
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = cR + 1
a7:
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	gE = m.G5
	if 1073741823 < cS {
		l = gE
		goto s
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cT
	gF = m.G5
	if cT != 0 {
		l = gF
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	gG = m.G5
	l = gG
s:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto a8
	}
	ai = 0
	aj = 981
	ak = l
f:
	fo = 0
	bQ = ai
	bR = fo
	bS = fo
	bT = aj
	bU = ak
W:
	fp = m.G1
	Fn8765(m, fp+80571, bT, fp+3787)
	a = m.M
	al = b
	am = bQ
	an = bR
	ao = bS
	aG = e
	ap = cc
	aq = bU
X:
	fq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fq {
		goto Y
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fr
	if fr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Y:
	if aq == 0 {
		goto t
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fs {
		goto t
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ft
	if ft != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	if am == 0 {
		goto u
	}
	fu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fu {
		goto u
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fv
	if fv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	if ao == 0 {
		goto v
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fw {
		goto v
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fx
	if fx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	if an == 0 {
		r = al
		O = ap
		goto k
	}
	fy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fy {
		r = al
		O = ap
		goto k
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fz
	if fz != 0 {
		r = al
		O = ap
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	r = al
	O = ap
	goto k
a1:
	f5 = m.Env.PyObject_GetAttr(m, e, b9)
	a = m.M
	n = f5
	goto a2
S:
	fn = 0
	ai = fn
	aj = cb
	ak = fn
	goto f
b:
	fm = m.G1
	Fn8765(m, fm+80571, L, fm+3787)
	a = m.M
	al = G
	am = H
	an = I
	ao = J
	aG = K
	ap = 0
	aq = N
	goto X
Z:
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
	G = b
	H = fh
	I = fi
	J = fj
	K = e
	L = fk
	N = fl
	goto b
aa:
	fe = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fe {
		G = b
		H = ba
		I = bb
		J = bc
		K = e
		L = bd
		N = be
		goto b
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ff
	if ff != 0 {
		G = b
		H = ba
		I = bb
		J = bc
		K = e
		L = bd
		N = be
		goto b
	}
	fg = a9
	fh = ba
	fi = bb
	fj = bc
	fk = bd
	fl = be
	goto Z
w:
	if ah == 0 {
		goto x
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fa {
		goto x
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fb
	if fb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	if ag == 0 {
		goto y
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fc {
		goto y
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fd
	if fd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	if a3 == 0 {
		G = b
		H = a4
		I = a5
		J = a6
		K = e
		L = a7
		N = a8
		goto b
	}
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
	bd = a7
	be = a8
	goto aa
a3:
	cd = 0
	ce = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cd <= ce {
		cf = ce
		goto a4
	}
	ar = 0
	ag = ar
	ah = n
	a3 = cd
	a4 = ar
	a5 = ar
	a6 = ar
	a7 = 976
	a8 = ar
	goto w
a5:
	cl = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[124])))
	br = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[144])))
	gb = *(*int32)(unsafe.Add(a, uint32(br)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, ga, br, gb)
	a = m.M
	if as == 0 {
		goto a9
	}
	cm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cm {
		s = as
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cm + 1
	s = as
ab:
	gf = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[145])))
	gg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if cq == 0 {
		goto ba
	}
	gh = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, s, cp)
	a = m.M
	k = gh
bb:
	if k != 0 {
		goto bc
	}
	aM = 0
	a9 = s
	ba = aM
	bb = aM
	bc = aM
	bd = 976
	be = aM
	goto aa
a9:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto bd
	}
	gc = m.G22
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cn, gd)
	a = m.M
	if ge == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	at = 0
	co = Fn8768(m, br)
	a = m.M
	if co == at {
		bQ = at
		bR = at
		bS = at
		bT = cb
		bU = at
		goto W
	}
	s = co
	goto ab
ba:
	gi = m.Env.PyObject_GetAttr(m, s, cp)
	a = m.M
	k = gi
	goto bb
bc:
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto ac
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	gj = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[142])))
	gk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cu == 0 {
		goto be
	}
	gl = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, e, ct)
	a = m.M
	ab = gl
bf:
	if ab == 0 {
		goto bg
	}
	gn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gp = m.G12
	if gn == gp {
		goto bh
	}
	ac = 0
	cz = b + 68
	au = k
	cA = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	cB = Fn8758(m, au, cz, cA)
	a = m.M
	if ac == 0 {
		goto z
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	cE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cE {
		goto ad
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cF
	if cF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	cG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ae:
	if cB != 0 {
		h = cB
		goto V
	}
	cI = 0
	ai = cI
	aj = 976
	ak = cI
	goto f
be:
	gm = m.Env.PyObject_GetAttr(m, e, ct)
	a = m.M
	ab = gm
	goto bf
bg:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if cJ <= 1073741823 {
		goto bj
	}
	aN = 0
	G = b
	H = aN
	I = aN
	J = aN
	K = e
	L = 976
	N = aN
	goto b
bh:
	bs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cv + 1
bk:
	cw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cw {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cw + 1
bl:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	ac = bt
	cz = b + 64
	au = bs
	cA = 2
	goto bi
bj:
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cK
	cL = 976
	F = 0
	if cK != 0 {
		G = b
		H = F
		I = F
		J = F
		K = e
		L = cL
		N = F
		goto b
	}
	fg = k
	fh = F
	fi = F
	fj = F
	fk = cL
	fl = F
	goto Z
ag:
	if cQ != 0 {
		goto r
	}
	l = h
	goto s
l:
	cM = 978
	t = m.Env.PyObject_RichCompare(m, h, av, int32(2))
	a = m.M
	if t != 0 {
		goto bm
	}
	ai = 0
	aj = cM
	ak = h
	goto f
a6:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gt = m.G10
	if bu == gt {
		goto l
	}
	gu = m.G26
	if bu != gu {
		goto bn
	}
	if h == av {
		goto r
	}
	goto l
bn:
	gv = m.G27
	if bu != gv {
		goto l
	}
	if h == av {
		goto r
	}
	gw = m.Env.PyUnicode_Equal(m, h, av)
	a = m.M
	cQ = base.B2i32(gw != 0)
	goto ag
bm:
	gx = m.G18
	if t == gx {
		goto ah
	}
	gy = m.G17
	if t == gy {
		goto ah
	}
	gz = m.G5
	if t != gz {
		goto bo
	}
ah:
	gA = m.G18
	bv = base.B2i32(t == gA)
bp:
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto ai
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	if cO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	cP = 0
	if cP <= bv {
		cQ = bv
		goto ag
	}
	ai = cP
	aj = cM
	ak = h
	goto f
bo:
	gB = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bv = gB
	goto bp
a8:
	gH = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[146])))
	gI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cV == 0 {
		goto bq
	}
	gJ = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, e, cU)
	a = m.M
	P = gJ
br:
	cW = 981
	if P != 0 {
		goto bs
	}
	c1 = 0
bt:
	aO = 0
	y = aO
	z = c1
	A = f
	B = aO
	C = aO
	D = cW
	E = aO
c:
	e1 = 0
	e2 = y
	e3 = z
	a2 = A
	e4 = B
	e5 = C
	e6 = D
	e7 = E
bu:
	e8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e8 {
		goto aj
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e9
	if e9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aj:
	ag = e1
	ah = e2
	a3 = e3
	a4 = e7
	a5 = e5
	a6 = e4
	a7 = e6
	a8 = l
	goto w
bq:
	gK = m.Env.PyObject_GetAttr(m, e, cU)
	a = m.M
	P = gK
	goto br
A:
	if aY != 0 {
		e1 = aV
		e2 = aW
		e3 = aX
		a2 = aY
		e4 = aZ
		e5 = 0
		e6 = a0
		e7 = a1
		goto bu
	}
	ag = aV
	ah = aW
	a3 = aX
	a4 = a1
	a5 = 0
	a6 = aZ
	a7 = a0
	a8 = l
	goto w
m:
	e0 = 0
	aV = e0
	aW = f
	aX = 0
	aY = d
	aZ = e0
	a0 = 982
	a1 = f
	goto A
bv:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto bw
	}
	ai = f
	aj = 982
	ak = l
	goto f
bs:
	cX = 0
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[147])))
	gN = m.Env.PyDict_SetItem(m, f, gM, P)
	a = m.M
	if !(cX <= gN) {
		bw = 0
		y = P
		z = cX
		A = f
		B = bw
		C = bw
		D = cW
		E = bw
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cY {
		goto ak
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ
	if cZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	c0 = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[148])))
	gQ = m.Env.PyDict_SetItem(m, f, gP, l)
	a = m.M
	if c0 <= gQ {
		goto bv
	}
	c1 = c0
	goto bt
bw:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c2
	c3 = m.Env.PyDict_Size(m, f)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c4 + 1
bx:
	gR = m.Env.PyDict_Size(m, f)
	a = m.M
	if c3 != gR {
		dc = 0
		dd = c2
		goto by
	}
	c5 = 0
	u = c5
	v = c5
bz:
	gS = m.Env.PyDict_Next(m, f, b+88, b+64, b+92)
	a = m.M
	if gS == 0 {
		goto bA
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < c6 {
		aw = bx
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = c6 + 1
	gT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aw = gT
bB:
	by = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < c7 {
		ad = by
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = c7 + 1
	gU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ad = gU
bC:
	if v == 0 {
		goto B
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c8 {
		goto B
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	if c9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	if u == 0 {
		goto C
	}
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < da {
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	gV = m.G5
	if ad == gV {
		goto bD
	}
	gW = m.Env.PyDict_SetItem(m, d, aw, ad)
	a = m.M
	if gW != 0 {
		ax = aw
		ay = ad
		goto bE
	}
bD:
	gX = m.Env.PyDict_Size(m, f)
	a = m.M
	if c3 == gX {
		u = ad
		v = aw
		goto bz
	}
	dc = aw
	dd = ad
by:
	gY = m.G1
	gZ = m.G6
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	m.Env.PyErr_SetString(m, g0, gY+48711)
	a = m.M
	ax = dc
	ay = dd
bE:
	if ax == 0 {
		goto D
	}
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < de {
		goto D
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = df
	if df != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	if ay != 0 {
		goto bF
	}
	goto m
bG:
	dr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	g1 = m.G16
	g2 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[149])))
	if dr == g1 {
		goto bH
	}
	g3 = m.G35
	if dr != g3 {
		goto bI
	}
bH:
	g4 = Fn8924(m, aa, ds)
	a = m.M
	i = g4
bJ:
	dt = 984
	bz = 0
	if i != 0 {
		goto bK
	}
	bA = 0
	y = bA
	z = bA
	A = c
	B = bz
	C = bA
	D = dt
	E = d
	goto c
bF:
	dp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dp {
		goto m
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dq
	if dq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto m
bA:
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	if v == 0 {
		goto E
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto E
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if u == 0 {
		goto F
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dm {
		goto am
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dn
	if dn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	do = 0
	c = m.Env.PyList_New(m, do)
	a = m.M
	if c != 0 {
		goto bG
	}
	G = b
	H = d
	I = 0
	J = do
	K = e
	L = 984
	N = l
	goto b
bI:
	g5 = m.Env.PyObject_GetItem(m, aa, ds)
	a = m.M
	i = g5
	goto bJ
bK:
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g6 = m.G14
	if du == g6 {
		goto bL
	}
	g7 = m.G13
	if du != g7 {
		goto bM
	}
bL:
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if dv <= 1073741823 {
		goto bN
	}
	j = i
	aT = 0
	az = 0
G:
	o = 0
	Q = aT
bO:
	if az != 0 {
		goto bP
	}
	ha = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hb = m.G14
	dA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ha != hb {
		goto bQ
	}
	if dA <= Q {
		goto n
	}
	hc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(hc+Q<<2)))
	dB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dB < 1073741824 {
		dD = dB
		bE = bC
		goto an
	}
	bF = bC
ao:
	x = bF
	ez = Q + 1
bR:
	if o == 0 {
		goto H
	}
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto H
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eB
	if eB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	eC = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[124])))
	bI = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[150])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hY, bI, hZ)
	a = m.M
	if aC == 0 {
		goto bS
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eD {
		q = aC
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eD + 1
	q = aC
ap:
	h3 = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[151])))
	h4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if eH == 0 {
		goto bT
	}
	h5 = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, x, eG)
	a = m.M
	ae = h5
bU:
	if ae != 0 {
		goto bV
	}
	aE = q
	aF = 0
	X = x
o:
	eY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eY {
		goto aq
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eZ
	if eZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aq:
	aV = aE
	aW = aF
	aX = j
	aY = c
	aZ = 0
	a0 = 984
	a1 = d
	goto A
I:
	y = bN
	z = bO
	A = c
	B = bP
	C = 0
	D = dt
	E = d
	goto c
ar:
	if 1073741823 < bB {
		j = aQ
		aT = aR
		az = aS
		goto G
	}
	dz = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dz
	if dz != 0 {
		j = aQ
		aT = aR
		az = aS
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = aQ
	aT = aR
	az = aS
	goto G
bM:
	aP = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if aP != 0 {
		goto bW
	}
	bN = i
	bO = 0
	bP = bz
	goto I
bN:
	dw = dv + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	dx = 0
	bB = dw
	aQ = i
	aR = dx
	aS = dx
	goto ar
bW:
	g8 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(g8)+112))
	if dy == 0 {
		bN = i
		bO = aP
		bP = bz
		goto I
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = g9
	aQ = aP
	aR = -1
	aS = dy
	goto ar
bX:
	eX = 0
	aE = eX
	aF = eX
	X = x
	goto o
bY:
	aA = 0
	g = m.Env.PySet_New(m, aA)
	a = m.M
	if g == aA {
		dS = aA
		dT = aA
		goto bZ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 1
b0:
	dM = 0
	w = dM
	bH = dM
	dN = -1
b1:
	dO = dN + 1
	hj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hj <= dO {
		goto b2
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(hk+bH)))
	dP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dP {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dP + 1
b3:
	if w == 0 {
		goto J
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dQ {
		goto J
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	hl = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hm = m.Env.PySet_Add(m, g, hl)
	a = m.M
	if hm == 0 {
		w = aB
		bH = bH + 4
		dN = dO
		goto b1
	}
	dS = aB
	dT = c
bZ:
	Fn8733(m, dS)
	a = m.M
	aV = aA
	aW = 0
	aX = dT
	aY = g
	aZ = c
	a0 = 988
	a1 = d
	goto A
b4:
	bG = 0
	if o != 0 {
		aE = bG
		aF = bG
		X = o
		goto o
	}
	bN = bG
	bO = j
	bP = 0
	goto I
n:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto as
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	if o == 0 {
		goto K
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dI {
		goto K
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dJ
	if dJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	dK = 0
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[152])))
	hi = m.Env.PyDict_SetItem(m, d, hh, c)
	a = m.M
	if dK <= hi {
		goto bY
	}
	G = b
	H = d
	I = dK
	J = c
	K = e
	L = 986
	N = l
	goto b
bP:
	dE = m.T0[az].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if dE != 0 {
		x = dE
		ez = Q
		goto bR
	}
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto n
	}
	hd = m.G25
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = Fn8789(m, dF, he)
	a = m.M
	if hf == 0 {
		goto b4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
an:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dD + 1
	bF = bE
	goto ao
bQ:
	if dA <= Q {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j+16+Q<<2)))
	dC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dC {
		bF = bD
		goto ao
	}
	dD = dC
	bE = bD
	goto an
b2:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto at
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	if w == 0 {
		goto L
	}
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dW {
		goto L
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	hn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+87)))
	if ho&16 != 0 {
		goto au
	}
	dY = 0
	R = m.Env.PySet_New(m, dY)
	a = m.M
	if R != 0 {
		goto b5
	}
	p = 989
a:
	bQ = d
	bR = g
	bS = c
	bT = p
	bU = l
	goto W
av:
	y = 0
	z = ey
	A = R
	B = c
	C = g
	D = 989
	E = d
	goto c
aw:
	y = 0
	z = ex
	A = S
	B = c
	C = g
	D = 991
	E = d
	goto c
ax:
	y = 0
	z = ew
	A = T
	B = c
	C = g
	D = 993
	E = d
	goto c
ay:
	y = 0
	z = ev
	A = U
	B = c
	C = g
	D = 995
	E = d
	goto c
az:
	y = 0
	z = eu
	A = V
	B = c
	C = g
	D = 997
	E = d
	goto c
d:
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < et {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = et + 1
b6:
	al = b
	am = d
	an = g
	ao = c
	aG = e
	ap = d
	aq = l
	goto X
b7:
	hv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+87)))
	if hw&1 != 0 {
		goto aA
	}
	d4 = 0
	S = m.Env.PySet_New(m, d4)
	a = m.M
	if S != 0 {
		goto b8
	}
	p = 991
	goto a
au:
	d3 = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[153])))
	ht = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[154])))
	hu = m.Env.PyDict_SetItem(m, d, hs, ht)
	a = m.M
	if 0 <= hu {
		goto d
	}
	p = 990
	goto a
b5:
	hp = m.G27
	hq = m.Env.PySet_Add(m, R, hp)
	a = m.M
	if hq < 0 {
		ey = dY
		goto av
	}
	dZ = 0
	hr = m.Env.PyObject_RichCompare(m, g, R, int32(2))
	a = m.M
	d0 = Fn8919(m, hr)
	a = m.M
	if d0 < dZ {
		ey = dZ
		goto av
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d1 {
		goto aB
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d2
	if d2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aB:
	if d0 == 0 {
		goto b7
	}
	goto au
b9:
	ea = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hD = m.G10
	if ea == hD {
		goto M
	}
	hE = m.G10
	hF = m.Env.PyType_IsSubtype(m, ea, hE)
	a = m.M
	if hF != 0 {
		goto M
	}
	eb = 0
	T = m.Env.PySet_New(m, eb)
	a = m.M
	if T != 0 {
		goto ca
	}
	p = 993
	goto a
aA:
	d9 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[153])))
	hB = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[155])))
	hC = m.Env.PyDict_SetItem(m, d, hA, hB)
	a = m.M
	if 0 <= hC {
		goto d
	}
	p = 992
	goto a
b8:
	hx = m.G26
	hy = m.Env.PySet_Add(m, S, hx)
	a = m.M
	if hy < 0 {
		ex = d4
		goto aw
	}
	d5 = 0
	hz = m.Env.PyObject_RichCompare(m, g, S, int32(2))
	a = m.M
	d6 = Fn8919(m, hz)
	a = m.M
	if d6 < d5 {
		ex = d5
		goto aw
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d7 {
		goto aC
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d8
	if d8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	if d6 == 0 {
		goto b9
	}
	goto aA
cb:
	eh = 0
	U = m.Env.PySet_New(m, eh)
	a = m.M
	if U != 0 {
		goto cc
	}
	p = 995
	goto a
M:
	eg = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[153])))
	hK = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[156])))
	hL = m.Env.PyDict_SetItem(m, d, hJ, hK)
	a = m.M
	if 0 <= hL {
		goto d
	}
	p = 994
	goto a
ca:
	hG = m.G10
	hH = m.Env.PySet_Add(m, T, hG)
	a = m.M
	if hH < 0 {
		ew = eb
		goto ax
	}
	ec = 0
	hI = m.Env.PyObject_RichCompare(m, g, T, int32(2))
	a = m.M
	ed = Fn8919(m, hI)
	a = m.M
	if ed < ec {
		ew = ec
		goto ax
	}
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto aD
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ef
	if ef != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aD:
	if ed == 0 {
		goto cb
	}
	goto M
cc:
	hM = m.G47
	hN = m.Env.PySet_Add(m, U, hM)
	a = m.M
	if hN < 0 {
		ev = eh
		goto ay
	}
	ei = 0
	hO = m.Env.PyObject_RichCompare(m, g, U, int32(2))
	a = m.M
	ej = Fn8919(m, hO)
	a = m.M
	if ej < ei {
		ev = ei
		goto ay
	}
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto aE
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aE:
	if ej == 0 {
		goto cd
	}
	em = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[153])))
	hQ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[157])))
	hR = m.Env.PyDict_SetItem(m, d, hP, hQ)
	a = m.M
	if 0 <= hR {
		goto d
	}
	p = 996
	goto a
cd:
	en = 0
	V = m.Env.PySet_New(m, en)
	a = m.M
	if V == 0 {
		p = 997
		goto a
	}
	hS = m.G14
	hT = m.Env.PySet_Add(m, V, hS)
	a = m.M
	if hT < 0 {
		eu = en
		goto az
	}
	eo = 0
	hU = m.Env.PyObject_RichCompare(m, g, V, int32(2))
	a = m.M
	ep = Fn8919(m, hU)
	a = m.M
	if ep < eo {
		eu = eo
		goto az
	}
	eq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eq {
		goto aF
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = er
	if er != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aF:
	if ep == 0 {
		goto d
	}
	es = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[153])))
	hW = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[158])))
	hX = m.Env.PyDict_SetItem(m, d, hV, hW)
	a = m.M
	if 0 <= hX {
		goto d
	}
	p = 998
	goto a
aG:
	goto bX
bS:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto ce
	}
	h0 = m.G22
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_GivenExceptionMatches(m, eE, h1)
	a = m.M
	if h2 == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	eF = Fn8768(m, bI)
	a = m.M
	if eF == 0 {
		goto aG
	}
	q = eF
	goto ap
bT:
	h6 = m.Env.PyObject_GetAttr(m, x, eG)
	a = m.M
	ae = h6
	goto bU
bV:
	h7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h8 = m.G12
	if h7 == h8 {
		goto cf
	}
	aD = q
	eM = -2147483647
	af = 0
	eN = b + 68
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	W = Fn8758(m, aD, eN, eM)
	a = m.M
	if af == 0 {
		goto N
	}
	eO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eO {
		goto N
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eP
	if eP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	eQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eQ {
		goto aH
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eR
	if eR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aH:
	eS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eS {
		goto aI
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eT
	if eT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aI:
	eU = 0
	if W != 0 {
		goto ch
	}
	aE = eU
	aF = 0
	X = x
	goto o
cf:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eI {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eI + 1
ci:
	eJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eJ {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eJ + 1
cj:
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eK {
		goto aJ
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	if eL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	aD = bJ
	eM = 2
	af = bK
	eN = b + 64
	goto cg
ch:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h9 <= bL {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bL + 1
	ia = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ia+bL<<2))) = W
	aU = 0
O:
	if aU == 0 {
		o = x
		Q = ez
		goto bO
	}
	aE = eU
	aF = W
	X = x
	goto o
ck:
	bM = m.Env.PyList_Append(m, c, W)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eV {
		aU = bM
		goto O
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eW
	if eW != 0 {
		aU = bM
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aU = bM
	goto O
}
func Fn9056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fm, c, bU, fn, as, bV, a1, bW, a2, bX, fo, fp, a3, bY, a4, bZ int32
	var at, fq, fr, fs, ft, fu, b0, a5, a6, b1, fv, b2, b3, a7, S, T int32
	var fw, fx, fy, fz, b4, j, a8, b5, fA, fB, b6, fC, fD, fE, p, I int32
	var a9, n, b7, fF, fG, b8, b9, ca, au, cb, cc, av, fH, cd, W, aw int32
	var ba, h, ax, g, q, l, k, i, fI, fJ, ce, fK, bb, cf, bc, cg int32
	var ch, bd, be, ci, cj, fL, fM, fN, ck, cl, s, cm, cn, co, fO, fP int32
	var fQ, cp, fR, fS, fT, fU, fV, fW, fX, cq, e, R, cr, cs, fY, ct int32
	var fZ, cu, f0, f1, x, ay, bf, f2, cv, f3, cw, f4, f5, cx, f6, f7 int32
	var f8, f9, cy, cz, b, cA, cB, cC, cD, cE, ga, gb, f, cF, cG, cH int32
	var cI, cJ, cK, gc, gd, cL, ge, gf, gg, U, bg, gh, gi, y, cM, cN int32
	var cO, cP, cQ, cR, gj, gk, r, cS, bh, cT, cU, cV, cW, cX, gl, X int32
	var gm, gn, bi, gp, gq, gr, gs, cY, A, gt, gu, gv, gw, gx, bj, cZ int32
	var c0, c1, c2, gy, Y, gz, gA, bk, gB, gC, gD, gE, c3, B, gF, gG int32
	var gH, gI, gJ, bl, c4, c5, c6, c7, c8, c9, bm, J, da, db, gK, gL int32
	var gM, dc, gN, gO, gP, dd, de, bn, K, df, dg, gQ, gR, gS, dh, gT int32
	var gU, gV, di, dj, az, aA, aB, aC, dk, dl, d, dm, dn, gW, gX, Z int32
	var do, dp, dq, dr, ds, gY, gZ, aD, dt, du, dv, dw, dx, dy, aa, g0 int32
	var g1, ab, g2, g3, bo, g4, g5, g6, g7, dz, C, g8, g9, ha, hb, hc int32
	var bp, dA, dB, dC, dD, dE, hd, he, dF, dG, dH, dI, hf, ac, hg, hh int32
	var bq, hi, hj, hk, hl, dJ, D, hm, hn, ho, hp, hq, br, dK, dL, dM int32
	var dN, hr, ad, hs, ht, bs, hu, hv, hw, hx, dO, E, hy, hz, hA, hB int32
	var hC, bt, dP, dQ, dR, dS, hD, ae, hE, hF, bu, hG, hH, hI, dT, F int32
	var hJ, hK, hL, hM, hN, bv, dU, dV, dW, hO, af, dX, dY, dZ, hP, hQ int32
	var d0, hR, hS, hT, G, aE, d1, hU, hV, d2, hW, hX, hY, o, d3, d4 int32
	var hZ, ag, h0, h1, bw, h2, h3, h4, H, h5, h6, h7, h8, h9, bx, d5 int32
	var d6, d7, d8, ia, ah, d9, ea, eb, aF, ec, ib, ic, by, bz, bA, ed int32
	var ee, ef, eg, eh, aG, aH, aI, aJ, aK, aL, aM, aN, bB, bC, bD, bE int32
	var bF, bG, bH, ei, ej, ek, el, em, en, eo, ep, eq, bI, bJ, er, es int32
	var et, eu, ev, ew, ex, ey, bK, bL, bM, bN, ez, eA, eB, eC, bO, bP int32
	var bQ, bR, bS, bT, eD, t, L, z, N, O, P, Q, u, v, w, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, V, eP, eQ, eR, eS, eT int32
	var eU, eV, aO, aP, aQ, aR, aS, aT, aU, aV, eW, ai, aj, ak, al, am int32
	var an, ao, ap, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, aW, fd, fe, aX, ff, fg, aq, aY, id, ie, ig, aZ, fh int32
	var fi, a0, fj, fk, fl, ar int32
	var ih int64
	_, _ = fs, ig
	fm = m.G0
	c = fm - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	bU = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fn
	ih = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ih
	if l3 == 0 {
		goto ac
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto f
	}
	if as == 0 {
		goto ac
	}
	bV = l1 + l2<<2
	switch l2 {
	case 0:
		goto aX
	case 1:
		goto ad
	case 2:
		goto aY
	default:
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 85504
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at + 27635
	fq = m.G15
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, at+124861, c)
	a = m.M
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if a0 == 0 {
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fj {
		goto w
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fk
	if fk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
w:
	fl = m.G1
	Fn8765(m, fl+85464, 2177, fl+3787)
	a = m.M
	ar = 0
h:
	m.G0 = c + 80
	return ar
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aZ == 0 {
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fh {
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fi
	if fi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY + 85504
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aY + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aY + 27635
	id = m.G15
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_Format(m, ie, aY+124861, c+32)
	a = m.M
	goto f
a0:
	aq = S + 2
	goto d
a1:
	aq = S + 3
	goto d
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fA = m.G16
	fB = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[159])))
	if b5 == fA {
		goto a2
	}
	fC = m.G35
	if b5 != fC {
		goto a3
	}
a2:
	fD = Fn8924(m, a8, b6)
	a = m.M
	p = fD
a4:
	if p != 0 {
		goto a5
	}
	eO = 2186
a6:
	V = 0
	eP = V
	eQ = eO
	eR = V
	eS = V
	eT = V
	eU = V
	eV = V
a7:
	aO = eP
	aP = eQ
	aQ = eR
	aR = 0
	aS = eS
	aT = eT
	aU = eU
	aV = eV
x:
	eW = m.G1
	Fn8765(m, eW+85464, aP, eW+3787)
	a = m.M
	ai = aO
	aj = 0
	ak = aQ
	al = aR
	am = aS
	an = aT
	ao = aU
	ap = aV
a8:
	if p == 0 {
		goto y
	}
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eX {
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eY
	if eY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if ak == 0 {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
z:
	if am == 0 {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	if an == 0 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e3 {
		goto B
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e4
	if e4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	if ao == 0 {
		goto C
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e5 {
		goto C
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e6
	if e6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	if ap == 0 {
		goto D
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e7 {
		goto D
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e8
	if e8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if ai == 0 {
		goto E
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e9 {
		goto E
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fa
	if fa != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	if al == 0 {
		goto F
	}
	fb = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fb {
		goto F
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fc
	if fc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aW == 0 {
		goto G
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fd {
		goto G
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fe
	if fe != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
G:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aX == 0 {
		ar = aj
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ff {
		ar = aj
		goto h
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fg
	if fg != 0 {
		ar = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ar = aj
	goto h
ae:
	b0 = (2 - l2) & 3
	if b0 == 0 {
		a7 = l2
		goto a9
	}
	a5 = l2
	a6 = c + 56 + l2<<2
	b1 = b0
ba:
	fv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if fv == 0 {
		aq = a5
		goto d
	}
	b2 = a5 + 1
	b3 = b1 + -1
	if b3 != 0 {
		a5 = b2
		a6 = a6 + 4
		b1 = b3
		goto ba
	}
	a7 = b2
a9:
	if uint32(l2+1) < 3 {
		goto i
	}
	S = a7
	T = c + 56 + a7<<2
bb:
	fw = *(*int32)(unsafe.Add(a, uint32(T)))
	if fw == 0 {
		aq = S
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fx != 0 {
		goto bc
	}
	aq = S + 1
	goto d
aX:
	ft = m.G1
	fu = Fn8903(m, l3, bV, c+64, c+56, l2, as, ft+85504)
	a = m.M
	if fu < 0 {
		goto f
	}
	goto ae
ac:
	if l2 != 2 {
		goto aZ
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bY + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bZ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bZ + 1
be:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a4
	goto i
ad:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bX + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a2
	fo = m.G1
	fp = Fn8903(m, l3, bV, c+64, c+56, l2, as, fo+85504)
	a = m.M
	if fp < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto ae
aY:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bW + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a1
	goto ad
bc:
	fy = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fy == 0 {
		goto a0
	}
	fz = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fz == 0 {
		goto a1
	}
	b4 = S + 4
	if b4 != 2 {
		S = b4
		T = T + 16
		goto bb
	}
	goto i
a3:
	fE = m.Env.PyObject_GetItem(m, a8, b6)
	a = m.M
	p = fE
	goto a4
a5:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		eO = 2187
		goto a6
	}
	a9 = 0
	n = m.Env.PyList_New(m, a9)
	a = m.M
	if n != 0 {
		goto bh
	}
	cb = 2188
	cc = 0
bi:
	av = 0
	aO = av
	aP = cb
	aQ = I
	aR = a9
	aS = cc
	aT = av
	aU = av
	aV = av
	goto x
a:
	eE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eE {
		goto af
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eF
	if eF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	if t == 0 {
		goto H
	}
	eG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eG {
		goto H
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eH
	if eH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if v == 0 {
		goto I
	}
	eI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eI {
		goto I
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eJ
	if eJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if w == 0 {
		goto J
	}
	eK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eK {
		goto J
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eL
	if eL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	if u == 0 {
		goto K
	}
	eM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eM {
		goto K
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eN
	if eN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	aO = Q
	aP = L
	aQ = I
	aR = a9
	aS = n
	aT = N
	aU = O
	aV = P
	goto x
L:
	eD = 0
	t = eD
	L = bO
	z = h
	N = e
	O = bP
	P = bQ
	Q = bR
	u = bS
	v = bT
	w = eD
	goto a
ag:
	bO = ez
	bP = eA
	bQ = eB
	bR = eC
	bS = 0
	bT = ay
	goto L
M:
	ez = bL
	eA = bM
	eB = bN
	eC = bK
	goto ag
N:
	ey = 0
	t = x
	L = bf
	z = h
	N = e
	O = k
	P = i
	Q = g
	u = ey
	v = ay
	w = ey
	goto a
ah:
	ex = 0
	t = es
	L = et
	z = h
	N = e
	O = eu
	P = ev
	Q = er
	u = ew
	v = ex
	w = ex
	goto a
O:
	bK = bI
	bL = bJ
	bM = b
	bN = f
	goto M
ai:
	eq = 0
	t = eq
	L = ei
	z = ej
	N = ek
	O = el
	P = em
	Q = en
	u = eo
	v = eq
	w = ep
	goto a
P:
	ei = bB
	ej = bC
	ek = bD
	el = bE
	em = bF
	en = bG
	eo = bH
	ep = 0
	goto ai
Q:
	ax = 0
	g = ax
	q = ba
	l = ax
	k = ax
	i = ax
c:
	if aw != 0 {
		goto bj
	}
	fI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fJ = m.G14
	ce = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fI != fJ {
		goto bk
	}
	if ce <= q {
		goto j
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(fK+q<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cf < 1073741824 {
		ch = cf
		bd = bb
		goto aj
	}
	be = bb
ak:
	e = be
	R = q + 1
bl:
	if l == 0 {
		goto R
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cr {
		goto R
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cs
	if cs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	fY = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[132])))
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cu == 0 {
		goto bm
	}
	f0 = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, e, ct)
	a = m.M
	x = f0
bn:
	ay = 0
	bf = 2190
	if x != 0 {
		goto bo
	}
	bK = g
	bL = bf
	bM = k
	bN = i
	goto M
bp:
	fH = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fH)+112))
	if cd != 0 {
		aw = cd
		ba = -1
		h = au
		goto Q
	}
	W = 0
	bB = 2189
	bC = au
	bD = W
	bE = W
	bF = W
	bG = W
	bH = W
	goto P
bh:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fF = m.G14
	if b7 == fF {
		goto bq
	}
	fG = m.G13
	if b7 != fG {
		goto br
	}
bq:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		aw = b8
		ba = b8
		h = p
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = b9 + 1
	ca = 0
	aw = ca
	ba = ca
	h = p
	goto Q
br:
	au = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if au != 0 {
		goto bp
	}
	cb = 2189
	cc = n
	goto bi
k:
	bB = aI
	bC = aJ
	bD = aK
	bE = aL
	bF = aM
	bG = aH
	bH = aN
	goto P
bs:
	aH = d
	aI = aG
	aJ = h
	aK = e
	aL = b
	aM = f
	aN = aa
	goto k
j:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto al
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto bt
	}
	eP = g
	eQ = 2211
	eR = I
	eS = n
	eT = l
	eU = k
	eV = i
	goto a7
bj:
	ci = m.T0[aw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ci != 0 {
		e = ci
		R = q
		goto bl
	}
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto j
	}
	fL = m.G25
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = Fn8789(m, cj, fM)
	a = m.M
	if fN != 0 {
		goto bu
	}
	aH = g
	aI = 2189
	aJ = h
	aK = l
	aL = k
	aM = i
	aN = 0
	goto k
aj:
	*(*int32)(unsafe.Add(a, uint32(bd))) = ch + 1
	be = bd
	goto ak
bk:
	if ce <= q {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h+16+q<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cg {
		be = bc
		goto ak
	}
	ch = cg
	bd = bc
	goto aj
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bt:
	cm = 0
	cn = 2211
	co = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[153])))
	fP = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[160])))
	fQ = m.Env.PyDict_SetItem(m, s, fO, fP)
	a = m.M
	if fQ < cm {
		aH = g
		aI = cn
		aJ = s
		aK = l
		aL = k
		aM = i
		aN = cm
		goto k
	}
	cp = 0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[161])))
	fT = m.Env.PyDict_SetItem(m, s, fS, I)
	a = m.M
	if fT < cp {
		aH = g
		aI = cn
		aJ = s
		aK = l
		aL = k
		aM = i
		aN = cp
		goto k
	}
	fU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fU == 0 {
		goto bv
	}
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[162])))
	fX = m.Env.PyDict_SetItem(m, s, fW, n)
	a = m.M
	if !(0 <= fX) {
		aO = g
		aP = 2213
		aQ = I
		aR = s
		aS = n
		aT = l
		aU = k
		aV = i
		goto x
	}
bv:
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cq + 1
bw:
	ai = g
	aj = s
	ak = I
	al = s
	am = n
	an = l
	ao = k
	ap = i
	goto a8
bm:
	f1 = m.Env.PyObject_GetAttr(m, e, ct)
	a = m.M
	x = f1
	goto bn
bo:
	f2 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[163])))
	f3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(f3)+64))
	if cw == 0 {
		goto bx
	}
	f4 = m.G1
	f5 = m.Env.Py_EnterRecursiveCall(m, f4+12782)
	a = m.M
	if f5 != 0 {
		goto N
	}
	cx = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, x, cv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cx != 0 {
		b = cx
		goto am
	}
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 != 0 {
		goto N
	}
	f7 = m.G1
	f8 = m.G20
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetString(m, f9, f7+51519)
	a = m.M
	goto N
am:
	cA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cA {
		goto an
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	if cB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	if k == 0 {
		goto S
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto S
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cE + 1
by:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	f = m.Env.PyObject_VectorcallMethod(m, gb, c+64, int32(-2147483646), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto ao
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	if f != 0 {
		goto bz
	}
	bK = g
	bL = 2191
	bM = b
	bN = i
	goto M
bx:
	cy = 0
	cz = m.Env.PyObject_Call(m, x, cv, cy)
	a = m.M
	if cz != 0 {
		b = cz
		goto am
	}
	er = g
	es = x
	et = bf
	eu = k
	ev = i
	ew = cy
	goto ah
bz:
	if i == 0 {
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto T
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cJ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ + 1
bA:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gc = m.G16
	gd = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[165])))
	if cK == gc {
		goto bB
	}
	ge = m.G35
	if cK != ge {
		goto bC
	}
bB:
	gf = Fn8924(m, e, cL)
	a = m.M
	U = gf
bD:
	bg = 2192
	if U != 0 {
		goto bE
	}
	bO = bg
	bP = b
	bQ = f
	bR = g
	bS = j
	bT = ay
	goto L
bC:
	gg = m.Env.PyObject_GetItem(m, e, cL)
	a = m.M
	U = gg
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	y = m.Env.PyObject_VectorcallMethod(m, gi, c+64, int32(-2147483646), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto ap
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	cO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cO {
		goto aq
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cP
	if cP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	if y == 0 {
		bI = g
		bJ = bg
		goto O
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cQ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ + 1
bF:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cR
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = y
	r = m.Env.PyObject_VectorcallMethod(m, gk, c+64, int32(-2147483647), cR)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		goto U
	}
	bh = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		cU = bh
		goto bG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT
bG:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cV
	if cV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if r == 0 {
		bI = g
		bJ = bg
		goto O
	}
	if g == 0 {
		goto V
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto V
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	gl = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[168])))
	gm = m.G5
	if X != gm {
		goto bH
	}
	gn = m.G5
	if b != gn {
		goto l
	}
W:
	bn = 2194
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		az = bn
		goto m
	}
	df = 0
	dg = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[153])))
	gR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[158])))
	gS = m.Env.PyDict_SetItem(m, K, gQ, gR)
	a = m.M
	if gS < df {
		aA = K
		aB = bn
		aC = df
		goto n
	}
	dh = 0
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[169])))
	gV = m.Env.PyDict_SetItem(m, K, gU, r)
	a = m.M
	if gV < dh {
		aA = K
		aB = bn
		aC = dh
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		d = K
		goto e
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj == 0 {
		dl = K
		goto ar
	}
	d = K
e:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bI:
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dn + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	Z = m.Env.PyObject_VectorcallMethod(m, gX, c+64, int32(-2147483646), int32(0))
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < do {
		goto as
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	dq = 2198
	if Z != 0 {
		goto bK
	}
	dr = 0
	t = dr
	L = dq
	z = h
	N = e
	O = b
	P = f
	Q = d
	u = dr
	v = ay
	w = d
	goto a
ar:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = dl
	goto e
n:
	dk = 0
	t = dk
	L = aB
	z = h
	N = e
	O = b
	P = f
	Q = r
	u = aC
	v = aA
	w = dk
	goto a
m:
	ez = az
	eA = b
	eB = f
	eC = r
	goto ag
o:
	bm = 2196
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		az = bm
		goto m
	}
	da = 0
	db = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[153])))
	gL = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[160])))
	gM = m.Env.PyDict_SetItem(m, J, gK, gL)
	a = m.M
	if gM < da {
		aA = J
		aB = bm
		aC = da
		goto n
	}
	dc = 0
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[171])))
	gP = m.Env.PyDict_SetItem(m, J, gO, r)
	a = m.M
	if gP < dc {
		aA = J
		aB = bm
		aC = dc
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dd {
		d = J
		goto e
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	if de != 0 {
		d = J
		goto e
	}
	dl = J
	goto ar
at:
	bB = c8
	bC = h
	bD = e
	bE = b
	bF = f
	bG = r
	bH = c9
	goto P
au:
	if c2 != 0 {
		goto W
	}
	gy = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[172])))
	gz = m.G5
	if Y != gz {
		goto bL
	}
	gA = m.G5
	if b != gA {
		goto p
	}
	goto o
l:
	cY = 2193
	A = m.Env.PyObject_RichCompare(m, b, X, int32(2))
	a = m.M
	if A == 0 {
		az = cY
		goto m
	}
	gt = m.G18
	if A == gt {
		goto av
	}
	gu = m.G17
	if A == gu {
		goto av
	}
	gv = m.G5
	if A != gv {
		goto bM
	}
av:
	gw = m.G18
	bj = base.B2i32(A == gw)
bN:
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		goto aw
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	c1 = 0
	if bj < c1 {
		c8 = cY
		c9 = c1
		goto at
	}
	c2 = bj
	goto au
bH:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gp = m.G10
	if bi == gp {
		goto l
	}
	gq = m.G26
	if bi != gq {
		goto bO
	}
	if b == X {
		goto W
	}
	goto l
bO:
	gr = m.G27
	if bi != gr {
		goto l
	}
	if b == X {
		goto W
	}
	gs = m.Env.PyUnicode_Equal(m, b, X)
	a = m.M
	c2 = base.B2i32(gs != 0)
	goto au
bM:
	gx = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bj = gx
	goto bN
ax:
	if c7 != 0 {
		goto o
	}
	d = r
	goto e
p:
	c3 = 2195
	B = m.Env.PyObject_RichCompare(m, b, Y, int32(2))
	a = m.M
	if B == 0 {
		az = c3
		goto m
	}
	gF = m.G18
	if B == gF {
		goto ay
	}
	gG = m.G17
	if B == gG {
		goto ay
	}
	gH = m.G5
	if B != gH {
		goto bP
	}
ay:
	gI = m.G18
	bl = base.B2i32(B == gI)
bQ:
	c4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c4 {
		goto az
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c5
	if c5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	c6 = 0
	if bl < c6 {
		c8 = c3
		c9 = c6
		goto at
	}
	c7 = bl
	goto ax
bL:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gB = m.G10
	if bk == gB {
		goto p
	}
	gC = m.G26
	if bk != gC {
		goto bR
	}
	if b == Y {
		goto o
	}
	goto p
bR:
	gD = m.G27
	if bk != gD {
		goto p
	}
	if b == Y {
		goto o
	}
	gE = m.Env.PyUnicode_Equal(m, b, Y)
	a = m.M
	c7 = base.B2i32(gE != 0)
	goto ax
bP:
	gJ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bl = gJ
	goto bQ
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Z
	ds = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	aD = m.Env.PyObject_VectorcallMethod(m, gZ, c+64, int32(-2147483645), int32(0))
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto aA
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dv {
		goto aB
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dw
	if dw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	if aD == 0 {
		bI = d
		bJ = dq
		goto O
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dx {
		goto aC
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dy
	if dy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	aa = 0
	g0 = m.Env.PyDict_SetItem(m, I, f, d)
	a = m.M
	if aa <= g0 {
		goto bS
	}
	aG = 2199
X:
	goto bs
bS:
	g1 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[174])))
	g2 = m.G5
	if ab != g2 {
		goto bT
	}
	g3 = m.G5
	if b != g3 {
		goto q
	}
Y:
	dE = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[162])))
	dF = m.Env.PySequence_Contains(m, d, he)
	a = m.M
	if dE <= dF {
		goto bU
	}
	dG = 2202
	dH = dE
bV:
	ei = dG
	ej = h
	ek = e
	el = b
	em = f
	en = d
	eo = 0
	ep = dH
	goto ai
aD:
	g = d
	q = R
	l = e
	k = b
	i = f
	goto c
b:
	eg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eg {
		g = d
		q = R
		l = e
		k = b
		i = f
		goto c
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	if eh != 0 {
		g = d
		q = R
		l = e
		k = b
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto aD
aE:
	t = 0
	L = ed
	z = h
	N = e
	O = b
	P = f
	Q = d
	u = ee
	v = b
	w = ef
	goto a
Z:
	ed = bA
	ee = aa
	ef = 0
	goto aE
aa:
	ed = by
	ee = 0
	ef = bz
	goto aE
aF:
	eb = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eb <= aF {
		goto aG
	}
	if aF <= eb>>1 {
		goto aG
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ec + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aF + 1
	ib = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(ib+aF<<2))) = f
	goto aD
aH:
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dI {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dI + 1
bX:
	hf = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[168])))
	hg = m.G5
	if ac != hg {
		goto bY
	}
	hh = m.G5
	if b != hh {
		goto r
	}
	goto b
bU:
	if dF == 1 {
		goto aF
	}
	goto aH
aI:
	if dD == 0 {
		goto aH
	}
	goto Y
q:
	dz = 2202
	C = m.Env.PyObject_RichCompare(m, b, ab, int32(2))
	a = m.M
	if C == 0 {
		aG = dz
		goto X
	}
	g8 = m.G18
	if C == g8 {
		goto aJ
	}
	g9 = m.G17
	if C == g9 {
		goto aJ
	}
	ha = m.G5
	if C != ha {
		goto bZ
	}
aJ:
	hb = m.G18
	bp = base.B2i32(C == hb)
b0:
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dA {
		goto aK
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dB
	if dB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	dC = 0
	if bp < dC {
		dG = dz
		dH = dC
		goto bV
	}
	dD = bp
	goto aI
bT:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g4 = m.G10
	if bo == g4 {
		goto q
	}
	g5 = m.G26
	if bo != g5 {
		goto b1
	}
	if b == ab {
		goto Y
	}
	goto q
b1:
	g6 = m.G27
	if bo != g6 {
		goto q
	}
	if b == ab {
		goto Y
	}
	g7 = m.Env.PyUnicode_Equal(m, b, ab)
	a = m.M
	dD = base.B2i32(g7 != 0)
	goto aI
bZ:
	hc = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bp = hc
	goto b0
aL:
	if dN == 0 {
		goto b
	}
	hr = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[172])))
	hs = m.G5
	if ad != hs {
		goto b2
	}
	ht = m.G5
	if b == ht {
		goto b
	}
ab:
	dO = 2203
	E = m.Env.PyObject_RichCompare(m, b, ad, int32(3))
	a = m.M
	if E == 0 {
		bA = dO
		goto Z
	}
	hy = m.G18
	if E == hy {
		goto aM
	}
	hz = m.G17
	if E == hz {
		goto aM
	}
	hA = m.G5
	if E != hA {
		goto b3
	}
aM:
	hB = m.G18
	bt = base.B2i32(E == hB)
b4:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto aN
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aN:
	dR = 0
	if bt < dR {
		by = dO
		bz = dR
		goto aa
	}
	dS = bt
b5:
	if dS == 0 {
		goto b
	}
	hD = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[174])))
	hE = m.G5
	if ae != hE {
		goto b6
	}
	hF = m.G5
	if b != hF {
		goto s
	}
	af = 0
t:
	dX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dX {
		goto aO
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dY
	if dY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aO:
	if af == 0 {
		g = d
		q = R
		l = e
		k = b
		i = f
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hP = m.G16
	hQ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[165])))
	if dZ == hP {
		goto b7
	}
	hR = m.G35
	if dZ != hR {
		goto b8
	}
b7:
	hS = Fn8924(m, e, d0)
	a = m.M
	G = hS
b9:
	aE = 2204
	if G == 0 {
		aG = aE
		goto X
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hU = m.G16
	hV = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[153])))
	if d1 == hU {
		goto ca
	}
	hW = m.G35
	if d1 != hW {
		goto cb
	}
ca:
	hX = Fn8924(m, G, d2)
	a = m.M
	o = hX
cc:
	if o != 0 {
		goto cd
	}
	bO = aE
	bP = b
	bQ = f
	bR = d
	bS = aa
	bT = G
	goto L
r:
	dJ = 2203
	D = m.Env.PyObject_RichCompare(m, b, ac, int32(3))
	a = m.M
	if D == 0 {
		bA = dJ
		goto Z
	}
	hm = m.G18
	if D == hm {
		goto aP
	}
	hn = m.G17
	if D == hn {
		goto aP
	}
	ho = m.G5
	if D != ho {
		goto ce
	}
aP:
	hp = m.G18
	br = base.B2i32(D == hp)
cf:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto aQ
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	dM = 0
	if br < dM {
		by = dJ
		bz = dM
		goto aa
	}
	dN = br
	goto aL
bY:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hi = m.G10
	if bq == hi {
		goto r
	}
	hj = m.G26
	if bq != hj {
		goto cg
	}
	if b == ac {
		goto b
	}
	goto r
cg:
	hk = m.G27
	if bq != hk {
		goto r
	}
	if b == ac {
		goto b
	}
	hl = m.Env.PyUnicode_Equal(m, b, ac)
	a = m.M
	dN = base.B2i32(hl == 0)
	goto aL
ce:
	hq = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	br = hq
	goto cf
b2:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hu = m.G10
	if bs == hu {
		goto ab
	}
	hv = m.G26
	if bs != hv {
		goto ch
	}
	if b == ad {
		goto b
	}
	goto ab
ch:
	hw = m.G27
	if bs != hw {
		goto ab
	}
	if b == ad {
		goto b
	}
	hx = m.Env.PyUnicode_Equal(m, b, ad)
	a = m.M
	dS = base.B2i32(hx == 0)
	goto b5
b3:
	hC = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bt = hC
	goto b4
ci:
	hO = m.Env.PyUnicode_Equal(m, b, ae)
	a = m.M
	af = base.B2i32(hO == 0)
	goto t
s:
	dT = 2203
	F = m.Env.PyObject_RichCompare(m, b, ae, int32(3))
	a = m.M
	if F == 0 {
		bA = dT
		goto Z
	}
	hJ = m.G18
	if F == hJ {
		goto aR
	}
	hK = m.G17
	if F == hK {
		goto aR
	}
	hL = m.G5
	if F != hL {
		goto cj
	}
aR:
	hM = m.G18
	bv = base.B2i32(F == hM)
ck:
	dU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dU {
		goto aS
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dV
	if dV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	dW = 0
	if bv < dW {
		by = dT
		bz = dW
		goto aa
	}
	af = bv
	goto t
b6:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hG = m.G10
	if bu == hG {
		goto s
	}
	hH = m.G26
	if bu != hH {
		goto cl
	}
	if b != ae {
		goto s
	}
	af = 0
	goto t
cl:
	hI = m.G27
	if bu != hI {
		goto s
	}
	if b != ae {
		goto ci
	}
	af = 0
	goto t
cj:
	hN = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	bv = hN
	goto ck
b8:
	hT = m.Env.PyObject_GetItem(m, e, d0)
	a = m.M
	G = hT
	goto b9
cb:
	hY = m.Env.PyObject_GetItem(m, G, d2)
	a = m.M
	o = hY
	goto cc
cd:
	d3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d3 {
		goto aT
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d4
	if d4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	hZ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[175])))
	h0 = m.G5
	if ag != h0 {
		goto cm
	}
	h1 = m.G5
	if o != h1 {
		goto u
	}
	ah = 0
v:
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto aU
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	if ea != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aU:
	if ah == 0 {
		g = d
		q = R
		l = e
		k = b
		i = f
		goto c
	}
	goto aF
cn:
	ia = m.Env.PyUnicode_Equal(m, o, ag)
	a = m.M
	ah = base.B2i32(ia == 0)
	goto v
u:
	H = m.Env.PyObject_RichCompare(m, o, ag, int32(3))
	a = m.M
	if H != 0 {
		goto co
	}
	er = d
	es = o
	et = aE
	eu = b
	ev = f
	ew = aa
	goto ah
cm:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h2 = m.G10
	if bw == h2 {
		goto u
	}
	h3 = m.G26
	if bw != h3 {
		goto cp
	}
	if o != ag {
		goto u
	}
	ah = 0
	goto v
cp:
	h4 = m.G27
	if bw != h4 {
		goto u
	}
	if o != ag {
		goto cn
	}
	ah = 0
	goto v
co:
	h5 = m.G18
	if H == h5 {
		goto aV
	}
	h6 = m.G17
	if H == h6 {
		goto aV
	}
	h7 = m.G5
	if H != h7 {
		goto cq
	}
aV:
	h8 = m.G18
	bx = base.B2i32(H == h8)
cr:
	d5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d5 {
		goto aW
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d6
	if d6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aW:
	d7 = 0
	if d7 <= bx {
		ah = bx
		goto v
	}
	d8 = 0
	t = o
	L = aE
	z = h
	N = e
	O = b
	P = f
	Q = d
	u = d8
	v = d8
	w = d7
	goto a
cq:
	h9 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	bx = h9
	goto cr
aG:
	ic = m.Env.PyList_Append(m, n, f)
	a = m.M
	if ic != -1 {
		g = d
		q = R
		l = e
		k = b
		i = f
		goto c
	}
	aG = 2209
	goto X
}
func Fn9847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, fS, b, fT, bk, bl, cn, fU, fV, N, aU, fW, fX, fY, aV, co int32
	var n, cp, o, f, aW, fZ, f0, f1, cq, cr, f2, cs, bm, f3, f4, f5 int32
	var f6, ao, bn, ct, cu, f7, cv, f8, f9, ga, gb, gc, cw, gd, cx, ge int32
	var ap, cy, gf, cz, ae, cA, cB, cC, gg, bo, gh, aq, cD, cE, gi, gj int32
	var gk, cF, s, gl, cG, gm, cH, gn, gp, ar, cI, cJ, cK, cL, cM, gq int32
	var gr, gs, gt, gu, cN, aX, gv, gw, l, gx, gy, cO, cP, cQ, gz, bp int32
	var aY, cR, e, gA, gB, af, gC, as, bq, cS, br, cT, cU, cV, cW, at int32
	var cX, bs, bt, bu, gD, gE, bv, cY, cZ, gF, c0, gG, gH, au, c1, aZ int32
	var c2, gI, gJ, ag, gK, c3, av, bw, c4, bx, c5, c6, c7, c8, aw, c9 int32
	var by, bz, bA, gL, gM, bB, da, db, gN, dc, gO, gP, ax, dd, a0, ah int32
	var de, df, dg, gQ, bC, gR, ay, dh, di, gS, gT, gU, dj, t, gV, dk int32
	var gW, dl, gX, gY, az, dm, dn, do, dp, dq, gZ, g0, g1, g2, g3, dr int32
	var aA, g4, g5, c, g6, aB, g7, g8, bD, g9, ha, hb, hc, u, hd, he int32
	var hf, hg, hh, bE, ds, dt, du, dv, hi, aC, hj, hk, bF, hl, hm, hn int32
	var v, ho, hp, hq, hr, hs, bG, dw, dx, dy, ht, aD, dz, dA, dB, hu int32
	var hv, F, hw, dC, hx, dD, hy, hz, aE, dE, dF, dG, dH, dI, hA, bH int32
	var hB, aF, dJ, dK, hC, hD, hE, dL, w, hF, dM, hG, dN, hH, hI, aG int32
	var dO, dP, a1, a2, d, hJ, dQ, hK, dR, hL, bI, hM, aH, dS, dT, hN int32
	var hO, hP, hQ, hR, dU, x, hS, dV, hT, dW, hU, hV, O, hW, dX, dY int32
	var dZ, d0, d1, hX, d2, d3, hY, bJ, d4, hZ, h0, g, h1, d5, h2, d6 int32
	var h3, bK, bL, d7, j, h4, h5, h6, h7, d8, h8, a3, bM, d9, ea, eb int32
	var ec, aI, h9, ed, bN, bO, bP, ia, ib, bQ, ee, ic, id, ef, ie, bR int32
	var ig, aJ, eg, eh, ih, ii, ij, ik, il, ei, y, im, ej, in, ek, io int32
	var ip, P, iq, el, a4, a5, a6, em, en, bS, eo, ir, ep, eq, is, bT int32
	var er, it, iu, a7, iv, es, iw, et, ix, iy, iz, aK, iA, aL, eu, ev int32
	var iB, bU, iC, aM, ew, ex, iD, iE, iF, iG, iH, ey, z, iI, ez, iJ int32
	var eA, iK, iL, Q, iM, eB, eC, eD, eE, eF, iN, eG, eH, iO, bV, eI int32
	var iP, iQ, h, iR, eJ, iS, eK, iT, eL, eM, eN, k, iU, iV, iW, iX int32
	var eO, iY, a8, bW, eP, eQ, eR, eS, aN, iZ, eT, bX, bY, bZ, i0, i1 int32
	var b0, eU, i2, i3, eV, eW, i4, eX, eY, i5, i6, i7, i8, i9, b1, ja int32
	var jb, ai, eZ, jc, b2, R, e0, e1, e2, e3, e4, e5, b3, jd, je, aj int32
	var e6, jf, b4, S, e7, e8, a9, ba, bb, bc, b5, A, i, e9, b6, jg int32
	var jh, fa, fb, bd, T, b7, ak, b8, ji, jj, B, C, fc, jk, jl, jm int32
	var fd, jn, jo, jp, jq, jr, b9, ca, fe, ff, fg, fh, cb, fi, fj, aO int32
	var fk, js, jt, aP, fl, fm, fn, fo, aQ, fp, fq, fr, fs, ft, cc, cd int32
	var ce, aR, cf, fu, fv, U, V, W, X, cg, fw, fx, al, am, an, fy int32
	var ch, ci, fz, fA, be, fB, p, q, r, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, cj, G, Y, Z, H, D, aa, ab, ac, I, ad, fK, ju, bf, ck int32
	var bg, cl, bh, bi, fL, J, E, K, L, fM, fN, fO, fP, bj, fQ, fR int32
	var aS, aT int32
	var jv int64
	_, _, _, _ = fY, f1, gu, g3
	cm = 0
	fS = m.G0
	b = fS - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm
	fT = m.G1
	jv = *(*int64)(unsafe.Add(a, uint32(fT)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jv
	if l3 == cm {
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto f
	}
	if bk == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 69565
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 125320
	fZ = m.G15
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, aW+124861, b+32)
	a = m.M
f:
	fA = m.G1
	Fn9657(m, fA+69532, 2031, fA+2429)
	a = m.M
	aS = b
	aT = 0
m:
	m.G0 = aS + 112
	return aT
g:
	if J == 0 {
		goto y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fM {
		goto y
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fN
	if fN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if L == 0 {
		goto z
	}
	fO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fO {
		goto z
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fP
	if fP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if bj == 0 {
		aS = E
		aT = K
		goto m
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fQ {
		aS = E
		aT = K
		goto m
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fR
	if fR != 0 {
		aS = E
		aT = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aS = E
	aT = K
	goto m
P:
	if 1073741823 < ck {
		J = bf
		E = bg
		K = bh
		L = bi
		goto g
	}
	fL = ck + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = fL
	if fL != 0 {
		J = bf
		E = bg
		K = bh
		L = bi
		goto g
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	J = bf
	E = bg
	K = bh
	L = bi
	goto g
c:
	Fn9629(m, Z)
	a = m.M
	Fn9629(m, Y)
	a = m.M
	Fn9629(m, ac)
	a = m.M
	Fn9629(m, ad)
	a = m.M
	fK = m.G1
	Fn9657(m, fK+69532, aa, fK+2429)
	a = m.M
	if D == 0 {
		J = G
		E = H
		K = ab
		L = I
		goto g
	}
	ju = *(*int32)(unsafe.Add(a, uint32(D)))
	bf = G
	ck = ju
	bg = H
	cl = D
	bh = 0
	bi = I
	goto P
Q:
	cj = 0
	G = cj
	Y = fD
	Z = fE
	H = fF
	D = cj
	aa = fG
	ab = fH
	ac = fI
	I = cj
	ad = fJ
	goto c
a:
	fC = 0
	fD = p
	fE = fC
	fF = b
	fG = q
	fH = o
	fI = r
	fJ = fC
	goto Q
n:
	fB = 0
	p = fB
	q = be
	r = fB
	goto a
aJ:
	f2 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[177])))
	if f != cs {
		goto aK
	}
	ae = 1
h:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		goto R
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if ae == 0 {
		goto aL
	}
	cC = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[178])))
	bo = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[179])))
	gh = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bo, gh)
	a = m.M
	if aq == 0 {
		goto aM
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cD {
		s = aq
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cD + 1
	s = aq
S:
	gl = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[180])))
	gm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cH == 0 {
		goto aN
	}
	gn = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, s, cG)
	a = m.M
	ar = gn
aO:
	if ar != 0 {
		goto aP
	}
	al = 0
	am = s
	an = 2037
i:
	fy = 0
	fD = al
	fE = am
	fF = b
	fG = an
	fH = o
	fI = fy
	fJ = fy
	goto Q
aQ:
	if N == 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cq {
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cr
	if cr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto f
A:
	cp = 2036
	o = 0
	f = Fn9654(m, n, o, o)
	a = m.M
	if f != 0 {
		goto aJ
	}
	be = cp
	goto n
N:
	if l2 != 1 {
		goto aI
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < co {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = co + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	n = aV
	goto A
O:
	fU = m.G1
	fV = Fn9762(m, l3, l1+l2<<2, b+96, b+92, l2, bk, fU+69565)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fV < 0 {
		goto aQ
	}
	if l2 != 0 {
		n = N
		goto A
	}
	if N != 0 {
		n = N
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU + 69565
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU + 125320
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, aU+124861, b+64)
	a = m.M
	goto f
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cn {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cn + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl
	goto O
T:
	fz = 0
	p = fz
	q = 2037
	r = fz
	goto a
B:
	p = ch
	q = ci
	r = 0
	goto a
aK:
	bm = 0
	f3 = m.G5
	if f == f3 {
		ae = bm
		goto h
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f5 = m.G27
	if f4 != f5 {
		goto aT
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f6 != 1 {
		ae = bm
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bn = ao & 32
	ct = int32(uint32(ao)>>2) & 7
	if ct == 1 {
		goto aU
	}
	if ct != 2 {
		goto aV
	}
	if bn == 0 {
		goto aW
	}
	if ao&64 != 0 {
		goto aX
	}
	cu = 28
aY:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f+cu))))
	ap = f7
o:
	if ap != 52 {
		ae = bm
		goto h
	}
	ae = 1
	goto h
aT:
	cy = 0
	gf = m.Env.PyObject_RichCompare(m, f, cs, int32(2))
	a = m.M
	cz = Fn9785(m, gf)
	a = m.M
	if cz < cy {
		al = cy
		am = f
		an = cp
		goto i
	}
	ae = cz
	goto h
aV:
	if bn == 0 {
		goto aZ
	}
	if ao&64 != 0 {
		goto a0
	}
	cw = 28
a1:
	cx = f + cw
a2:
	ge = *(*int32)(unsafe.Add(a, uint32(cx)))
	ap = ge
	goto o
aW:
	gb = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(gb))))
	ap = gc
	goto o
aU:
	if bn == 0 {
		goto a3
	}
	if ao&64 != 0 {
		goto a4
	}
	cv = 28
a5:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+cv))))
	ap = f8
	goto o
aX:
	cu = 20
	goto aY
a3:
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	ap = ga
	goto o
a4:
	cv = 20
	goto a5
aZ:
	gd = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cx = gd
	goto a2
a0:
	cw = 20
	goto a1
U:
	fx = 0
	p = fx
	q = 2039
	r = fx
	goto a
V:
	fw = 0
	p = fw
	q = 2041
	r = fw
	goto a
b:
	hJ = m.G5
	dQ = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < dQ {
		goto a6
	}
	hK = m.G5
	*(*int32)(unsafe.Add(a, uint32(hK))) = dQ + 1
a6:
	dR = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[178])))
	bI = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[179])))
	hM = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bI, hM)
	a = m.M
	if aH == 0 {
		goto a7
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dS {
		x = aH
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dS + 1
	x = aH
W:
	hS = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[181])))
	hT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dW == 0 {
		goto a8
	}
	hU = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, x, dV)
	a = m.M
	O = hU
a9:
	hW = m.G5
	dX = 2046
	if O == 0 {
		a4 = hW
		a5 = x
		a6 = dX
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dY {
		goto X
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dZ
	if dZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	d0 = 0
	d1 = m.Env.PySequence_Contains(m, O, d)
	a = m.M
	hX = m.G5
	if d1 < d0 {
		a9 = hX
		ba = d0
		bb = O
		bc = dX
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d2 {
		goto Y
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d3
	if d3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if d1 != 1 {
		goto ba
	}
	hY = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[182])))
	d4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d4 {
		g = bJ
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d4 + 1
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[182])))
	g = h0
bb:
	h1 = m.G5
	d5 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < d5 {
		goto Z
	}
	h2 = m.G5
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = d6
	if d6 != 0 {
		goto Z
	}
	h3 = m.G5
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
Z:
	bK = 2048
	bL = 0
	d7 = m.Env.PyObject_Size(m, n)
	a = m.M
	if d7 == -1 {
		a4 = g
		a5 = bL
		a6 = bK
		goto p
	}
	j = m.Env.PyLong_FromSsize_t(m, d7)
	a = m.M
	if j == 0 {
		a4 = g
		a5 = bL
		a6 = bK
		goto p
	}
	h4 = m.G5
	if j != h4 {
		goto bc
	}
	h5 = m.G5
	h6 = m.G18
	if g == h5 {
		S = h6
		goto r
	}
bd:
	jf = m.Env.PyObject_RichCompare(m, j, g, int32(2))
	a = m.M
	b4 = jf
be:
	if b4 == 0 {
		a9 = g
		ba = bL
		bb = j
		bc = bK
		goto q
	}
	S = b4
r:
	e7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e7 {
		A = g
		i = S
		goto d
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e8
	if e8 != 0 {
		A = g
		i = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = g
	i = S
d:
	e9 = m.G18
	b6 = base.B2i32(i == e9)
	if i == e9 {
		bd = b6
		goto C
	}
	jg = m.G17
	if i == jg {
		bd = b6
		goto C
	}
	jh = m.G5
	if i == jh {
		bd = b6
		goto C
	}
	fa = 0
	fb = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if fb < fa {
		goto bf
	}
	bd = fb
C:
	T = A
	b7 = bd
	ak = i
aa:
	if b7 != 0 {
		goto bg
	}
	b8 = 0
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[183])))
	B = Fn9642(m, jj)
	a = m.M
	if B == b8 {
		aR = b8
		goto j
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto bh
	}
	cd = b8
	ce = 0
ab:
	G = T
	Y = cd
	Z = 0
	H = b
	D = d
	aa = 2062
	ab = o
	ac = B
	I = ak
	ad = ce
	goto c
s:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	d = a2
	goto b
aL:
	cK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+56))
	if cL == 0 {
		goto bi
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if cM != 0 {
		goto bj
	}
bi:
	gq = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gq
	gr = m.G1
	gs = m.G15
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, gr+65850, b)
	a = m.M
	cN = 0
	p = cN
	q = 2038
	r = cN
	goto a
aM:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bk
	}
	gi = m.G22
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, cE, gj)
	a = m.M
	if gk == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cF = Fn9660(m, bo)
	a = m.M
	if cF == 0 {
		goto T
	}
	s = cF
	goto S
aN:
	gp = m.Env.PyObject_GetAttr(m, s, cG)
	a = m.M
	ar = gp
	goto aO
aP:
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		d = ar
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ
	if cJ == 0 {
		a1 = s
		a2 = ar
		goto s
	}
	d = ar
	goto b
bj:
	aX = 2038
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[184])))
	l = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, n, gw)
	a = m.M
	if l == 0 {
		be = aX
		goto n
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gy = m.G26
	if gx != gy {
		goto bl
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	if cO <= 1073741823 {
		goto bm
	}
	e = l
D:
	gA = m.G5
	gB = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[185])))
	if e == gA {
		goto ac
	}
	gC = m.G5
	if af == gC {
		goto ac
	}
	if af == e {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if as != bq {
		goto bn
	}
	at = int32(uint32(as) >> 3)
bo:
	if at == 0 {
		goto t
	}
	if at == 1 {
		goto bp
	}
	cX = at<<2 + 8
	bs = af + cX
	bt = at
	bu = e + cX
bq:
	gD = *(*int32)(unsafe.Add(a, uint32(bs)))
	gE = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = gD - gE
	if uint32(bt) < 2 {
		au = bv
		goto ad
	}
	cY = -4
	if bv == 0 {
		bs = bs + cY
		bt = bt + -1
		bu = bu + cY
		goto bq
	}
	au = bv
ad:
	if au == 0 {
		goto t
	}
	if as&2 != 0 {
		goto br
	}
	c1 = au
bs:
	aZ = c1
E:
	c2 = base.B2i32(aZ < 1)
bt:
	if c2 != 0 {
		goto t
	}
	ah = 0
k:
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto ae
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = df
	if df != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	if ah == 0 {
		goto bu
	}
	dg = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[178])))
	bC = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[179])))
	gR = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bC, gR)
	a = m.M
	if ay == 0 {
		goto bv
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dh {
		t = ay
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh + 1
	t = ay
af:
	gV = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[181])))
	gW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dl == 0 {
		goto bw
	}
	gX = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, t, dk)
	a = m.M
	az = gX
bx:
	if az != 0 {
		goto by
	}
	al = 0
	am = t
	an = 2039
	goto i
ag:
	if 1073741823 < bp {
		e = aY
		goto D
	}
	cR = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cR
	if cR != 0 {
		e = aY
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = aY
	goto D
bl:
	cQ = m.Env.PyNumber_Long(m, l)
	a = m.M
	if cQ == 0 {
		ch = l
		ci = aX
		goto B
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = gz
	aY = cQ
	goto ag
bm:
	cP = cO + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cP
	bp = cP
	aY = l
	goto ag
t:
	gI = m.G5
	gJ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[186])))
	if e == gI {
		goto ah
	}
	gK = m.G5
	if ag == gK {
		goto ah
	}
	c3 = 1
	if e == ag {
		ah = c3
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if av != bw {
		goto bz
	}
	aw = int32(uint32(av) >> 3)
bA:
	if aw == 0 {
		ah = c3
		goto k
	}
	if aw == 1 {
		goto bB
	}
	c9 = aw<<2 + 8
	by = e + c9
	bz = aw
	bA = ag + c9
bC:
	gL = *(*int32)(unsafe.Add(a, uint32(by)))
	gM = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = gL - gM
	if uint32(bz) < 2 {
		ax = bB
		goto ai
	}
	da = -4
	if bB == 0 {
		by = by + da
		bz = bz + -1
		bA = bA + da
		goto bC
	}
	ax = bB
ai:
	if ax != 0 {
		goto bD
	}
	ah = 1
	goto k
bp:
	gG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = gG - gH
	goto ad
ac:
	cZ = 0
	gF = m.Env.PyObject_RichCompare(m, af, e, int32(1))
	a = m.M
	c0 = Fn9785(m, gF)
	a = m.M
	if cZ <= c0 {
		c2 = c0
		goto bt
	}
	al = cZ
	am = e
	an = aX
	goto i
bn:
	cS = 3
	br = as & cS
	cT = bq & cS
	if !(uint32(br) <= uint32(cT)) {
		aZ = -1
		goto E
	}
	if !(uint32(cT) <= uint32(br)) {
		aZ = 1
		goto E
	}
	cU = 3
	cV = int32(uint32(as) >> (uint(cU) % 32))
	cW = (cV - int32(uint32(bq)>>(uint(cU)%32))) * (1 - br)
	if cW != 0 {
		aZ = cW
		goto E
	}
	at = cV
	goto bo
br:
	c1 = 0 - au
	goto bs
u:
	ah = base.B2i32(a0 < 1)
	goto k
bB:
	gO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ax = gO - gP
	goto ai
ah:
	db = 0
	gN = m.Env.PyObject_RichCompare(m, e, ag, int32(1))
	a = m.M
	dc = Fn9785(m, gN)
	a = m.M
	if dc < db {
		al = db
		am = e
		an = aX
		goto i
	}
	ah = dc
	goto k
bz:
	c4 = 3
	bx = av & c4
	c5 = bw & c4
	if !(uint32(bx) <= uint32(c5)) {
		a0 = -1
		goto u
	}
	if !(uint32(c5) <= uint32(bx)) {
		a0 = 1
		goto u
	}
	c6 = 3
	c7 = int32(uint32(av) >> (uint(c6) % 32))
	c8 = (c7 - int32(uint32(bw)>>(uint(c6)%32))) * (1 - bx)
	if c8 != 0 {
		a0 = c8
		goto u
	}
	aw = c7
	goto bA
bD:
	if av&2 != 0 {
		goto bE
	}
	dd = ax
bF:
	a0 = dd
	goto u
bE:
	dd = 0 - ax
	goto bF
bu:
	do = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+56))
	if dp == 0 {
		goto bG
	}
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if dq != 0 {
		goto bH
	}
bG:
	gZ = *(*int32)(unsafe.Add(a, uint32(do)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gZ
	g0 = m.G1
	g1 = m.G15
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, g0+65850, b+16)
	a = m.M
	dr = 0
	p = dr
	q = 2040
	r = dr
	goto a
bv:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bI
	}
	gS = m.G22
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, di, gT)
	a = m.M
	if gU == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dj = Fn9660(m, bC)
	a = m.M
	if dj == 0 {
		goto U
	}
	t = dj
	goto af
bw:
	gY = m.Env.PyObject_GetAttr(m, t, dk)
	a = m.M
	az = gY
	goto bx
by:
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		d = az
		goto b
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn == 0 {
		a1 = t
		a2 = az
		goto s
	}
	d = az
	goto b
bH:
	aA = 2040
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[184])))
	c = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, n, g5)
	a = m.M
	if c == 0 {
		be = aA
		goto n
	}
	g6 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[187])))
	g7 = m.G5
	if aB != g7 {
		goto bJ
	}
	g8 = m.G5
	if c != g8 {
		goto v
	}
F:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto G
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	dI = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[178])))
	bH = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[179])))
	hB = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bH, hB)
	a = m.M
	if aF == 0 {
		goto bK
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dJ {
		w = aF
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dJ + 1
	w = aF
aj:
	hF = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[188])))
	hG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if dN == 0 {
		goto bL
	}
	hH = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, w, dM)
	a = m.M
	aG = hH
bM:
	if aG != 0 {
		goto bN
	}
	p = w
	q = 2041
	r = 0
	goto a
ak:
	if dv != 0 {
		goto F
	}
	hi = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[189])))
	hj = m.G5
	if aC != hj {
		goto bO
	}
	hk = m.G5
	if c != hk {
		goto w
	}
	aD = 1
x:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto al
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if aD != 0 {
		goto G
	}
	dB = 2043
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[179])))
	F = Fn9642(m, hv)
	a = m.M
	if F == 0 {
		be = dB
		goto n
	}
	hw = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[190])))
	hx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dD == 0 {
		goto bP
	}
	hy = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, F, dC)
	a = m.M
	aE = hy
bQ:
	if aE != 0 {
		goto bR
	}
	al = 0
	am = F
	an = dB
	goto i
v:
	u = m.Env.PyObject_RichCompare(m, c, aB, int32(2))
	a = m.M
	if u == 0 {
		ch = c
		ci = aA
		goto B
	}
	hd = m.G18
	if u == hd {
		goto am
	}
	he = m.G17
	if u == he {
		goto am
	}
	hf = m.G5
	if u != hf {
		goto bS
	}
am:
	hg = m.G18
	bE = base.B2i32(u == hg)
bT:
	ds = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	du = 0
	if bE < du {
		p = c
		q = aA
		r = du
		goto a
	}
	dv = bE
	goto ak
bJ:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g9 = m.G10
	if bD == g9 {
		goto v
	}
	ha = m.G26
	if bD != ha {
		goto bU
	}
	if c == aB {
		goto F
	}
	goto v
bU:
	hb = m.G27
	if bD != hb {
		goto v
	}
	if c == aB {
		goto F
	}
	hc = m.Env.PyUnicode_Equal(m, c, aB)
	a = m.M
	dv = base.B2i32(hc != 0)
	goto ak
bS:
	hh = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bE = hh
	goto bT
bV:
	ht = m.Env.PyUnicode_Equal(m, c, aC)
	a = m.M
	aD = base.B2i32(ht != 0)
	goto x
w:
	v = m.Env.PyObject_RichCompare(m, c, aC, int32(2))
	a = m.M
	if v == 0 {
		ch = c
		ci = aA
		goto B
	}
	ho = m.G18
	if v == ho {
		goto ao
	}
	hp = m.G17
	if v == hp {
		goto ao
	}
	hq = m.G5
	if v != hq {
		goto bW
	}
ao:
	hr = m.G18
	bG = base.B2i32(v == hr)
bX:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto ap
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	dy = 0
	if bG < dy {
		p = c
		q = aA
		r = dy
		goto a
	}
	aD = bG
	goto x
bO:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hl = m.G10
	if bF == hl {
		goto w
	}
	hm = m.G26
	if bF != hm {
		goto bY
	}
	if c != aC {
		goto w
	}
	aD = 1
	goto x
bY:
	hn = m.G27
	if bF != hn {
		goto w
	}
	if c != aC {
		goto bV
	}
	aD = 1
	goto x
bW:
	hs = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bG = hs
	goto bX
bP:
	hz = m.Env.PyObject_GetAttr(m, F, dC)
	a = m.M
	aE = hz
	goto bQ
bR:
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		d = aE
		goto b
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		d = aE
		goto b
	}
	a1 = F
	a2 = aE
	goto s
bK:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bZ
	}
	hC = m.G22
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, dK, hD)
	a = m.M
	if hE == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	dL = Fn9660(m, bH)
	a = m.M
	if dL == 0 {
		goto V
	}
	w = dL
	goto aj
bL:
	hI = m.Env.PyObject_GetAttr(m, w, dM)
	a = m.M
	aG = hI
	goto bM
bN:
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dO {
		d = aG
		goto b
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dP
	if dP != 0 {
		d = aG
		goto b
	}
	a1 = w
	a2 = aG
	goto s
e:
	cg = 0
	G = U
	Y = V
	Z = cg
	H = b
	D = d
	aa = W
	ab = o
	ac = X
	I = cg
	ad = cg
	goto c
aq:
	fv = 0
	U = fu
	V = fv
	W = 2046
	X = fv
	goto e
a7:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto b0
	}
	hN = m.G22
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.G5
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dT, hO)
	a = m.M
	if hQ == 0 {
		fu = hP
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	hR = m.G5
	dU = Fn9660(m, bI)
	a = m.M
	if dU == 0 {
		fu = hR
		goto aq
	}
	x = dU
	goto W
a8:
	hV = m.Env.PyObject_GetAttr(m, x, dV)
	a = m.M
	O = hV
	goto a9
j:
	cf = 0
	G = T
	Y = aR
	Z = cf
	H = b
	D = d
	aa = 2059
	ab = o
	ac = cf
	I = ak
	ad = cf
	goto c
bf:
	cc = 0
	G = A
	Y = fa
	Z = cc
	H = b
	D = d
	aa = 2058
	ab = o
	ac = cc
	I = i
	ad = cc
	goto c
q:
	b5 = 0
	G = a9
	Y = ba
	Z = bb
	H = b
	D = d
	aa = bc
	ab = o
	ac = b5
	I = b5
	ad = b5
	goto c
H:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		S = aj
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = e6 + 1
	S = aj
	goto r
I:
	je = m.G17
	aj = je
	goto H
J:
	jd = m.G18
	if b3 == 0 {
		aj = jd
		goto H
	}
	goto I
ar:
	e5 = 0
	U = e4
	V = e5
	W = 2049
	X = e5
	goto e
as:
	e3 = 0
	U = e2
	V = e3
	W = 2052
	X = e3
	goto e
at:
	U = h
	V = 0
	W = eL
	X = eM
	goto e
l:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e0 {
		A = h
		i = R
		goto d
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e1
	if e1 != 0 {
		A = h
		i = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	A = h
	i = R
	goto d
au:
	if b2 == 0 {
		U = h
		V = k
		W = eL
		X = eM
		goto e
	}
	R = b2
	goto l
av:
	jc = m.Env.PyObject_RichCompare(m, k, h, int32(2))
	a = m.M
	b2 = jc
	goto au
K:
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eZ {
		R = ai
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eZ + 1
	R = ai
	goto l
L:
	jb = m.G17
	ai = jb
	goto K
M:
	ja = m.G18
	if b1 == 0 {
		ai = ja
		goto K
	}
	goto L
b1:
	i8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = i8 - i9
	goto M
b2:
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = i6 - i7
	goto J
b3:
	em = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < em {
		goto aw
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = en
	if en != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	bS = 0
	eo = Fn9848(m, d, P)
	a = m.M
	ir = m.G5
	if eo < bS {
		a9 = ir
		ba = bS
		bb = P
		bc = el
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ep {
		goto ax
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eq
	if eq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	if eo == 0 {
		goto b4
	}
	is = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[191])))
	er = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < er {
		a7 = bT
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = er + 1
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[191])))
	a7 = iu
b5:
	iv = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < es {
		goto ay
	}
	iw = m.G5
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = et
	if et != 0 {
		goto ay
	}
	ix = m.G5
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
ay:
	iy = m.Env.PyObject_Size(m, n)
	a = m.M
	iz = m.G18
	aK = 0
	switch iy + 1 {
	case 0:
		G = a7
		Y = aK
		Z = aK
		H = b
		D = d
		aa = 2051
		ab = o
		ac = aK
		I = aK
		ad = aK
		goto c
	default:
	case 14, 17, 20:
		aL = iz
		goto b6
	}
	iA = m.G17
	aL = iA
b6:
	eu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eu {
		A = a7
		i = aL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eu + 1
	A = a7
	i = aL
	goto d
p:
	U = a4
	V = a5
	W = a6
	X = 0
	goto e
ba:
	ef = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[178])))
	bR = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[179])))
	ig = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, ie, bR, ig)
	a = m.M
	if aJ == 0 {
		goto b7
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eg {
		y = aJ
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eg + 1
	y = aJ
az:
	im = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[180])))
	in = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if ek == 0 {
		goto b8
	}
	io = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, y, ej)
	a = m.M
	P = io
b9:
	iq = m.G5
	el = 2049
	if P != 0 {
		goto b3
	}
	a4 = iq
	a5 = y
	a6 = el
	goto p
bc:
	h7 = m.G18
	if j == g {
		S = h7
		goto r
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h8 = m.G26
	if d8 != h8 {
		goto ca
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a3 != bM {
		goto cb
	}
	aI = int32(uint32(a3) >> 3)
cc:
	h9 = m.G18
	if aI == 0 {
		aj = h9
		goto H
	}
	if aI == 1 {
		goto b2
	}
	ed = aI<<2 + 8
	bN = aI
	bO = j + ed
	bP = g + ed
cd:
	ia = *(*int32)(unsafe.Add(a, uint32(bO)))
	ib = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = ia - ib
	if uint32(bN) < 2 {
		b3 = bQ
		goto J
	}
	ee = -4
	if bQ == 0 {
		bN = bN + -1
		bO = bO + ee
		bP = bP + ee
		goto cd
	}
	b3 = bQ
	goto J
ca:
	ic = m.G10
	if d8 != ic {
		goto bd
	}
	id = Fn9811(m, j, g)
	a = m.M
	b4 = id
	goto be
cb:
	d9 = 3
	ea = a3 & d9
	if ea != bM&d9 {
		goto I
	}
	eb = 3
	ec = int32(uint32(a3) >> (uint(eb) % 32))
	if base.B2i32(ec-int32(uint32(bM)>>(uint(eb)%32)) != 0)&base.B2i32(ea != 1) != 0 {
		goto I
	}
	aI = ec
	goto cc
b7:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto ce
	}
	ih = m.G22
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.G5
	ik = m.Env.PyErr_GivenExceptionMatches(m, eh, ii)
	a = m.M
	if ik == 0 {
		e4 = ij
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	il = m.G5
	ei = Fn9660(m, bR)
	a = m.M
	if ei == 0 {
		e4 = il
		goto ar
	}
	y = ei
	goto az
b8:
	ip = m.Env.PyObject_GetAttr(m, y, ej)
	a = m.M
	P = ip
	goto b9
b4:
	ev = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[178])))
	bU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[179])))
	iC = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iB, bU, iC)
	a = m.M
	if aM == 0 {
		goto cf
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ew {
		z = aM
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ew + 1
	z = aM
aA:
	iI = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[188])))
	iJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eA == 0 {
		goto cg
	}
	iK = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, z, ez)
	a = m.M
	Q = iK
ch:
	iM = m.G5
	eB = 2052
	if Q == 0 {
		a9 = iM
		ba = bS
		bb = z
		bc = eB
		goto q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eC {
		goto aB
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eD
	if eD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aB:
	eE = 0
	eF = Fn9848(m, d, Q)
	a = m.M
	iN = m.G5
	if eE <= eF {
		goto ci
	}
	U = iN
	V = Q
	W = eB
	X = eE
	goto e
cf:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto cj
	}
	iD = m.G22
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.G5
	iG = m.Env.PyErr_GivenExceptionMatches(m, ex, iE)
	a = m.M
	if iG == 0 {
		e2 = iF
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	iH = m.G5
	ey = Fn9660(m, bU)
	a = m.M
	if ey == 0 {
		e2 = iH
		goto as
	}
	z = ey
	goto aA
cg:
	iL = m.Env.PyObject_GetAttr(m, z, ez)
	a = m.M
	Q = iL
	goto ch
ci:
	eG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eG {
		goto aC
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eH
	if eH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aC:
	if eF == 0 {
		goto ck
	}
	iO = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[192])))
	eI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eI {
		h = bV
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eI + 1
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[192])))
	h = iQ
cl:
	iR = m.G5
	eJ = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < eJ {
		goto aD
	}
	iS = m.G5
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = eK
	if eK != 0 {
		goto aD
	}
	iT = m.G5
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
aD:
	eL = 2054
	eM = 0
	eN = m.Env.PyObject_Size(m, n)
	a = m.M
	if eN == -1 {
		goto at
	}
	k = m.Env.PyLong_FromSsize_t(m, eN)
	a = m.M
	if k == 0 {
		goto at
	}
	iU = m.G5
	if k != iU {
		goto cm
	}
	iV = m.G5
	iW = m.G18
	if h == iV {
		R = iW
		goto l
	}
	goto av
ck:
	eV = m.G18
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	i4 = m.G5
	if 1073741823 < eW {
		T = i4
		b7 = 1
		ak = eV
		goto aa
	}
	eX = 1
	eY = m.G18
	*(*int32)(unsafe.Add(a, uint32(eY))) = eW + eX
	i5 = m.G5
	T = i5
	b7 = eX
	ak = eY
	goto aa
cm:
	iX = m.G18
	if k == h {
		R = iX
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iY = m.G26
	if eO != iY {
		goto cn
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a8 != bW {
		goto co
	}
	aN = int32(uint32(a8) >> 3)
cp:
	iZ = m.G18
	if aN == 0 {
		ai = iZ
		goto K
	}
	if aN == 1 {
		goto b1
	}
	eT = aN<<2 + 8
	bX = aN
	bY = k + eT
	bZ = h + eT
cq:
	i0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	i1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = i0 - i1
	if uint32(bX) < 2 {
		b1 = b0
		goto M
	}
	eU = -4
	if b0 == 0 {
		bX = bX + -1
		bY = bY + eU
		bZ = bZ + eU
		goto cq
	}
	b1 = b0
	goto M
cn:
	i2 = m.G10
	if eO != i2 {
		goto av
	}
	i3 = Fn9811(m, k, h)
	a = m.M
	b2 = i3
	goto au
co:
	eP = 3
	eQ = a8 & eP
	if eQ != bW&eP {
		goto L
	}
	eR = 3
	eS = int32(uint32(a8) >> (uint(eR) % 32))
	if base.B2i32(eS-int32(uint32(bW)>>(uint(eR)%32)) != 0)&base.B2i32(eQ != 1) != 0 {
		goto L
	}
	aN = eS
	goto cp
bg:
	fs = *(*int32)(unsafe.Add(a, uint32(d)))
	if fs <= 1073741823 {
		goto cr
	}
	J = T
	E = b
	K = d
	L = ak
	goto g
bh:
	fc = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[193])))
	jm = m.Env.PyDict_SetItem(m, C, jl, d)
	a = m.M
	if jm < fc {
		cd = fc
		ce = C
		goto ab
	}
	fd = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[194])))
	jp = m.Env.PyDict_SetItem(m, C, jo, T)
	a = m.M
	if jp < fd {
		cd = fd
		ce = C
		goto ab
	}
	jq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jr = m.G12
	if jq == jr {
		goto cs
	}
	cb = 0
	fi = b + 96 | 4
	fj = -2147483645
	aO = B
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	fk = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	aP = Fn9643(m, aO, fi, fj)
	a = m.M
	Fn9629(m, cb)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fl {
		goto aE
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fm
	if fm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	fn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fn {
		goto aF
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fo
	if fo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aF:
	aQ = 0
	if aP == aQ {
		aR = aQ
		goto j
	}
	fp = 0
	Fn9698(m, aP, fp, fp)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fq {
		aR = aQ
		goto j
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fr
	if fr != 0 {
		aR = aQ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aR = aQ
	goto j
cs:
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fe {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fe + 1
cu:
	ff = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ff {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ff + 1
cv:
	fg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fg {
		goto aG
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fh
	if fh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	cb = ca
	fi = b + 96
	fj = 4
	aO = b9
	goto ct
cr:
	ft = fs + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ft
	bf = T
	ck = ft
	bg = b
	cl = d
	bh = d
	bi = ak
	goto P
}
func Fn10731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var fH, b, c, aG, b1, fI, fJ, fK, fL, b2, fM, b3, fN, br, fO, aH int32
	var b4, b5, fP, fQ, fR, b6, t, fS, fT, bs, bt, b7, b8, b9, ca, cb int32
	var aI, cc, an, cd, f, ce, cf, cg, ch, ci, fU, fV, fW, fX, cj, ck int32
	var cl, H, cm, fY, cn, fZ, co, f0, f1, I, bu, aJ, cp, cq, cr, f2 int32
	var f3, cs, ct, cu, cv, cw, ao, l, bv, cx, cy, f4, cz, f5, cA, f6 int32
	var f7, J, aK, bw, ap, cB, cC, aq, cD, cE, ar, cF, cG, as, cH, cI int32
	var cJ, cK, aL, k, cL, bx, f8, f9, cM, cN, bb, d, bc, ga, by, cO int32
	var gb, gc, bz, cP, gd, bA, ge, aM, cQ, cR, gf, gg, gh, cS, u, gi int32
	var gj, bB, bC, cT, cU, cV, cW, aN, at, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, gk, c5, gl, c6, gm, gn, g, c7, gp, gq, gr, gs, c8, c9, bD int32
	var da, K, db, gt, bE, dc, gu, gv, h, dd, gw, bF, gx, aO, de, df int32
	var gy, gz, gA, dg, v, gB, dh, gC, di, gD, gE, G, dj, dk, dl, gF int32
	var gG, w, gH, gI, gJ, gK, gL, bG, dm, dn, do, bH, bI, bJ, bK, bL int32
	var dp, dq, dr, ds, gM, bd, gN, n, dt, du, gO, gP, gQ, dv, x, gR int32
	var dw, gS, dx, gT, gU, o, dy, dz, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, bM, bN, dA, dB, dC, dD, L, au int32
	var dE, dF, hb, hc, hd, he, hf, hg, hh, hi, N, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, hj, hk, hl, dT, y, hm, dU, hn int32
	var dV, ho, hp, p, dW, dX, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, hD, bO, bP, dY, dZ, d0, d1, av, O, d2, d3, hE, hF int32
	var hG, hH, hI, hJ, hK, P, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, aw, hL, hM, hN, hO, bQ, bR, bS, aP, aQ, aR, ef, eg, bT, Q int32
	var R, hP, hQ, hR, hS, eh, ei, be, e, i, aS, ej, hT, hU, hV, hW int32
	var hX, hY, aT, ek, el, hZ, j, em, h0, bU, h1, aU, en, eo, h2, h3 int32
	var h4, ep, q, h5, eq, h6, h7, h8, er, h9, ia, bV, bW, es, et, eu int32
	var ev, aV, ax, ew, ex, ib, ey, bf, ez, eA, eB, eC, eD, eE, eF, r int32
	var ic, eG, id, eH, ie, ig, S, eI, ih, eJ, eK, ii, eL, ij, eM, ik int32
	var il, z, im, eN, in, eO, io, ip, s, eP, eQ, eR, T, iq, eS, ir int32
	var eT, is, it, eU, iu, iv, iw, ix, eV, bg, eW, eX, eY, eZ, e0, e1 int32
	var e2, U, V, W, X, Y, Z, aa, e3, e4, aW, aX, aY, aZ, a0, a1 int32
	var a2, e5, e6, e7, bh, e8, e9, fa, fb, fc, fd, ab, ac, ad, ae, af int32
	var bi, bj, bk, bl, bm, fe, ff, ay, fg, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, bX, ag, ah, ai, aj, ak, al, am, az, aA, aB, aC int32
	var aD, aE, aF, fs, ft, bY, bZ, b0, a3, a4, a5, bn, bo, bp, bq, fu int32
	var A, B, C, D, E, F, fv, a6, fw, a7, a8, a9, ba, fx, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG int32
	_, _, _, _, _ = fK, hO, hS, hV, h8
	fH = m.G0
	b = fH - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aG != 0 {
		goto aM
	}
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b1 + 61
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, b1+62705, b)
	a = m.M
	bY = 201
E:
	bZ = bY
	b0 = 0
F:
	a3 = bZ
	a4 = 0
	a5 = b0
i:
	bn = a3
	bo = 0
	bp = a4
	bq = a5
k:
	fu = 0
	A = fu
	B = bn
	C = bo
	D = bp
	E = fu
	F = bq
a:
	fv = m.G1
	Fn10601(m, fv+45461, B, fv+2275)
	a = m.M
	a6 = A
	fw = 0
	a7 = C
	a8 = D
	a9 = E
	ba = F
aN:
	if ba == 0 {
		goto l
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fx {
		goto l
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fy
	if fy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
l:
	if a8 == 0 {
		goto m
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fz {
		goto m
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fA
	if fA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
m:
	if a7 == 0 {
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fB {
		goto n
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fC
	if fC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
n:
	if a6 == 0 {
		goto o
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fD {
		goto o
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fE
	if fE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	if a9 == 0 {
		goto p
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fF {
		goto p
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fG
	if fG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	m.G0 = b + 128
	return fw
aM:
	fL = m.G5
	if aG == fL {
		goto aO
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b2 {
		k = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b2 + 1
	fM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k = fM
c:
	cL = m.G18
	bx = base.B2i32(k == cL)
	if k == cL {
		bb = bx
		goto q
	}
	f8 = m.G17
	if k == f8 {
		bb = bx
		goto q
	}
	f9 = m.G5
	if k == f9 {
		bb = bx
		goto q
	}
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cN < cM {
		goto aP
	}
	bb = cN
q:
	d = k
	bc = bb
G:
	if bc == 0 {
		goto aQ
	}
	ga = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[200])))
	cO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cO {
		bz = by
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cO + 1
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[200])))
	bz = gc
aR:
	cP = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[197])))
	bA = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[202])))
	ge = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bA, ge)
	a = m.M
	if aM == 0 {
		goto aS
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cQ {
		u = aM
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cQ + 1
	u = aM
H:
	gi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gj = m.G12
	if gi == gj {
		goto aT
	}
	aN = u
	at = 0
	cX = -2147483647
	cY = b + 84
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	cZ = 0
	c0 = Fn10598(m, aN, cY, cX, cZ)
	a = m.M
	if at == cZ {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	c3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	if c0 == 0 {
		goto s
	}
	e = c0
	i = bz
J:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aS != 0 {
		goto aV
	}
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ej + 10420
	hT = m.G11
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, ej+62705, b+32)
	a = m.M
	bn = 230
	bo = e
	bp = i
	bq = d
	goto k
K:
	bY = 203
	goto E
j:
	fs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fs {
		A = az
		B = aA
		C = aB
		D = aD
		E = aE
		F = aF
		goto a
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ft
	if ft != 0 {
		A = az
		B = aA
		C = aB
		D = aD
		E = aE
		F = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	A = az
	B = aA
	C = aB
	D = aD
	E = aE
	F = aF
	goto a
d:
	if aj == 0 {
		A = ag
		B = ah
		C = ai
		D = ak
		E = al
		F = am
		goto a
	}
	az = ag
	aA = ah
	aB = ai
	aC = aj
	aD = ak
	aE = al
	aF = am
	goto j
L:
	bX = 0
	ag = bX
	ah = fo
	ai = bX
	aj = fp
	ak = fq
	al = bX
	am = fr
	goto d
M:
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
	ag = fg
	ah = fh
	ai = fj
	aj = fk
	ak = fl
	al = fm
	am = fn
	goto d
N:
	fe = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fe {
		fo = bi
		fp = bk
		fq = bl
		fr = bm
		goto L
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ff
	ay = 0
	if ff != 0 {
		ag = ay
		ah = bi
		ai = ay
		aj = bk
		ak = bl
		al = ay
		am = bm
		goto d
	}
	fg = ay
	fh = bi
	fi = bj
	fj = ay
	fk = bk
	fl = bl
	fm = ay
	fn = bm
	goto M
e:
	if ac == 0 {
		fo = ab
		fp = ad
		fq = ae
		fr = af
		goto L
	}
	bi = ab
	bj = ac
	bk = ad
	bl = ae
	bm = af
	goto N
O:
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	ab = e9
	ac = fa
	ad = fb
	ae = fc
	af = fd
	goto e
t:
	e5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if e5 <= 1073741823 {
		goto aW
	}
	e6 = 0
	ab = a0
	ac = a1
	ad = a2
	ae = e6
	af = e6
	goto e
f:
	aZ = aW
	a0 = aX
	a1 = 0
	a2 = aY
	goto t
s:
	a3 = 209
	a4 = bz
	a5 = d
	goto i
P:
	A = j
	B = 231
	C = e
	D = i
	E = 0
	F = d
	goto a
g:
	e3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e3 {
		ag = U
		ah = V
		ai = X
		aj = Y
		ak = Z
		al = aa
		am = d
		goto d
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e4
	if e4 != 0 {
		ag = U
		ah = V
		ai = X
		aj = Y
		ak = Z
		al = aa
		am = d
		goto d
	}
	fg = U
	fh = V
	fi = W
	fj = X
	fk = Y
	fl = Z
	fm = aa
	fn = d
	goto M
Q:
	bn = 213
	bo = c7
	bp = h
	bq = d
	goto k
R:
	a3 = 214
	a4 = h
	a5 = d
	goto i
S:
	be = 0
	U = be
	V = eh
	W = ei
	X = be
	Y = be
	Z = h
	aa = be
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	hP = m.G1
	hQ = m.G11
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, hP+62705, b+64)
	a = m.M
	bi = R
	bj = o
	bk = 0
	bl = h
	bm = d
	goto N
u:
	ef = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ef <= 1073741823 {
		goto aX
	}
	ab = aQ
	ac = aR
	ad = 0
	ae = h
	af = d
	goto e
aY:
	dq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dq {
		goto T
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dr
	if dr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	ds = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[197])))
	bd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[203])))
	gN = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bd, gN)
	a = m.M
	if bG == 0 {
		goto aZ
	}
	if n == 0 {
		goto a0
	}
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		x = n
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dt + 1
	x = n
U:
	gR = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[204])))
	gS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dx == 0 {
		goto a1
	}
	gT = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, x, dw)
	a = m.M
	o = gT
a2:
	if o != 0 {
		goto a3
	}
	eh = 214
	ei = x
	goto S
v:
	dp = 0
	az = dp
	aA = bH
	aB = bI
	aC = bJ
	aD = bK
	aE = dp
	aF = bL
	goto j
V:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if da != 0 {
		goto a4
	}
	if 1073741823 < K {
		goto W
	}
	db = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = db
	if db != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	gt = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[200])))
	dc = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dc {
		h = bE
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dc + 1
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[200])))
	h = gv
X:
	dd = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[197])))
	bF = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[201])))
	gx = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bF, gx)
	a = m.M
	if aO == 0 {
		goto a5
	}
	de = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < de {
		v = aO
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = de + 1
	v = aO
Y:
	gB = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[205])))
	gC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if di == 0 {
		goto a6
	}
	gD = m.T0[di].(func(*base.Module, int32, int32) int32)(m, v, dh)
	a = m.M
	G = gD
a7:
	if G != 0 {
		goto a8
	}
	aP = v
	aQ = 213
	aR = 0
	goto u
aP:
	a3 = 207
	a4 = cM
	a5 = k
	goto i
aO:
	b3 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[197])))
	br = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[198])))
	fO = *(*int32)(unsafe.Add(a, uint32(br)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, fN, br, fO)
	a = m.M
	if aH == 0 {
		goto a9
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b4 {
		t = aH
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b4 + 1
	t = aH
Z:
	fS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fT = m.G12
	if fS == fT {
		goto ba
	}
	cb = b + 84
	aI = t
	cc = -2147483647
	an = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	cd = 0
	f = Fn10598(m, aI, cb, cc, cd)
	a = m.M
	if an == cd {
		goto w
	}
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ce {
		goto w
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cf
	if cf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	cg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cg {
		goto aa
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ch
	if ch != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aa:
	ci = 0
	if f != 0 {
		goto bc
	}
	bZ = 203
	b0 = ci
	goto F
a9:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto bd
	}
	fP = m.G22
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_GivenExceptionMatches(m, b5, fQ)
	a = m.M
	if fR == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	b6 = Fn10607(m, br)
	a = m.M
	if b6 == 0 {
		goto K
	}
	t = b6
	goto Z
ba:
	bs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b7 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b7 + 1
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b8 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b8 + 1
bf:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto ab
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	cb = b + 80
	aI = bs
	cc = 2
	an = bt
	goto bb
bc:
	fU = m.G18
	if f == fU {
		goto ac
	}
	fV = m.G17
	if f == fV {
		goto ac
	}
	fW = m.G5
	if f != fW {
		goto bg
	}
ac:
	fX = m.G18
	cl = base.B2i32(f == fX)
bh:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if cl == 0 {
		goto bi
	}
	if 1073741823 < H {
		goto ad
	}
	cm = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	fY = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[206])))
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if co == 0 {
		goto bj
	}
	f0 = m.T0[co].(func(*base.Module, int32, int32) int32)(m, l1, cn)
	a = m.M
	I = f0
bk:
	if I != 0 {
		goto bl
	}
	bZ = 204
	b0 = ci
	goto F
bg:
	cj = 0
	ck = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cj <= ck {
		cl = ck
		goto bh
	}
	aW = f
	aX = 203
	aY = cj
	goto f
bl:
	bu = 0
	aJ = Fn10713(m, I, bu, bu)
	a = m.M
	if aJ != 0 {
		goto bm
	}
	aW = I
	aX = 204
	aY = bu
	goto f
bi:
	if 1073741823 < H {
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	if H == 1073741823 {
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = f
	goto c
bj:
	f1 = m.Env.PyObject_GetAttr(m, l1, cn)
	a = m.M
	I = f1
	goto bk
bm:
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cp {
		goto ae
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cq
	if cq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[207])))
	if 1073741823 < cr {
		goto af
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cs
	if cs != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
af:
	if aJ != f3 {
		goto bn
	}
	ct = m.G18
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		d = ct
		bc = 1
		goto G
	}
	cv = 1
	cw = m.G18
	*(*int32)(unsafe.Add(a, uint32(cw))) = cu + cv
	d = cw
	bc = cv
	goto G
bn:
	ao = m.Env.PyObject_Dir(m, l1)
	a = m.M
	if ao == 0 {
		bY = 204
		goto E
	}
	l = m.Env.PySet_New(m, ao)
	a = m.M
	if l == 0 {
		bv = 0
		bH = 204
		bI = bv
		bJ = ao
		bK = bv
		bL = bv
		goto v
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cx {
		goto ag
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cy
	if cy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	f4 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[206])))
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cA == 0 {
		goto bo
	}
	f6 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, l1, cz)
	a = m.M
	J = f6
bp:
	aK = 204
	if J != 0 {
		goto bq
	}
	aW = l
	aX = aK
	aY = 0
	goto f
bo:
	f7 = m.Env.PyObject_GetAttr(m, l1, cz)
	a = m.M
	J = f7
	goto bp
bq:
	bw = 0
	ap = Fn10713(m, J, bw, bw)
	a = m.M
	if ap == bw {
		aW = l
		aX = aK
		aY = J
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cB {
		goto ah
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cC
	if cC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	aq = m.Env.PyObject_Dir(m, ap)
	a = m.M
	if aq == 0 {
		aZ = l
		a0 = aK
		a1 = ap
		a2 = 0
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cD {
		goto ai
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cE
	if cE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ai:
	ar = m.Env.PySet_New(m, aq)
	a = m.M
	if ar == 0 {
		aW = l
		aX = aK
		aY = aq
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	as = m.Env.PyObject_RichCompare(m, l, ar, int32(2))
	a = m.M
	if as == 0 {
		aZ = l
		a0 = aK
		a1 = ar
		a2 = 0
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
al:
	aL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aL {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aL + 1
	if aL == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
x:
	k = as
	goto c
aQ:
	gk = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[199])))
	gl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if c6 == 0 {
		goto br
	}
	gm = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, l1, c5)
	a = m.M
	g = gm
bs:
	c7 = 0
	if g != 0 {
		goto bt
	}
	bn = 212
	bo = c7
	bp = 0
	bq = d
	goto k
aS:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bu
	}
	gf = m.G22
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, cR, gg)
	a = m.M
	if gh == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cS = Fn10607(m, bA)
	a = m.M
	if cS == 0 {
		goto s
	}
	u = cS
	goto H
aT:
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cT {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cT + 1
bv:
	cU = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cU {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cU + 1
bw:
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		goto am
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	aN = bB
	at = bC
	cX = 2
	cY = b + 80
	goto aU
br:
	gn = m.Env.PyObject_GetAttr(m, l1, c5)
	a = m.M
	g = gn
	goto bs
bt:
	gp = m.G18
	if g == gp {
		goto an
	}
	gq = m.G17
	if g == gq {
		goto an
	}
	gr = m.G5
	if g != gr {
		goto bx
	}
an:
	gs = m.G18
	da = base.B2i32(g == gs)
	goto V
bx:
	c8 = 0
	c9 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if c8 <= c9 {
		da = c9
		goto V
	}
	bD = 0
	ag = bD
	ah = 212
	ai = bD
	aj = g
	ak = bD
	al = c8
	am = d
	goto d
a4:
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
	if K == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	h = g
	goto X
a5:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto by
	}
	gy = m.G22
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, df, gz)
	a = m.M
	if gA == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dg = Fn10607(m, bF)
	a = m.M
	if dg == 0 {
		goto Q
	}
	v = dg
	goto Y
a6:
	gE = m.Env.PyObject_GetAttr(m, v, dh)
	a = m.M
	G = gE
	goto a7
a8:
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dj {
		goto ao
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dk
	if dk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	dl = 213
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[208])))
	w = m.Env.PyObject_RichCompare(m, G, gG, int32(5))
	a = m.M
	if w == 0 {
		bH = dl
		bI = 0
		bJ = G
		bK = h
		bL = d
		goto v
	}
	gH = m.G18
	if w == gH {
		goto ap
	}
	gI = m.G17
	if w == gI {
		goto ap
	}
	gJ = m.G5
	if w != gJ {
		goto bz
	}
ap:
	gK = m.G18
	bG = base.B2i32(w == gK)
bA:
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	do = 0
	if do <= bG {
		goto aY
	}
	bH = dl
	bI = do
	bJ = G
	bK = h
	bL = d
	goto v
bz:
	gL = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bG = gL
	goto bA
ar:
	if bQ != 0 {
		aP = bQ
		aQ = bR
		aR = bS
		goto u
	}
	ab = bR
	ac = bS
	ad = 0
	ae = h
	af = d
	goto e
aZ:
	if n == 0 {
		goto bB
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		y = n
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dR + 1
	y = n
as:
	hm = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[204])))
	hn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if dV == 0 {
		goto bC
	}
	ho = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, y, dU)
	a = m.M
	p = ho
bD:
	if p != 0 {
		goto bE
	}
	eh = 225
	ei = y
	goto S
a0:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bF
	}
	gO = m.G22
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, du, gP)
	a = m.M
	if gQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dv = Fn10607(m, bd)
	a = m.M
	if dv == 0 {
		goto R
	}
	x = dv
	goto U
a1:
	gU = m.Env.PyObject_GetAttr(m, x, dw)
	a = m.M
	o = gU
	goto a2
a3:
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dy {
		goto at
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dz
	if dz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gW == 0 {
		Q = gV + 10525
		R = 216
		goto b
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gY == 0 {
		Q = gX + 36027
		R = 217
		goto b
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g0 == 0 {
		Q = gZ + 45003
		R = 218
		goto b
	}
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g2 == 0 {
		Q = g1 + 43584
		R = 219
		goto b
	}
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if g4 == 0 {
		Q = g3 + 54254
		R = 220
		goto b
	}
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g6 == 0 {
		Q = g5 + 49914
		R = 221
		goto b
	}
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g8 == 0 {
		Q = g7 + 4763
		R = 222
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ha = m.G12
	if g9 == ha {
		goto bG
	}
	L = 0
	au = o
	dE = b + 80 | 4
	dF = -2147483647
bH:
	hb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	hh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hh
	hi = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[209])))
	if N == 0 {
		dP = L
		dQ = au
		goto bI
	}
	dG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dG {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dG + 1
bJ:
	dH = m.Env.PyObject_Vectorcall(m, au, dE, dF, N)
	a = m.M
	if L == 0 {
		goto z
	}
	dI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dI {
		goto z
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dJ
	if dJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dM {
		goto av
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	if dH != 0 {
		e = dH
		i = h
		goto J
	}
	dO = 0
	dP = dO
	dQ = dO
bI:
	bQ = dP
	bR = 214
	bS = dQ
	goto ar
bG:
	bM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dA + 1
bK:
	dB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dB + 1
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	L = bN
	au = bM
	dE = b + 80
	dF = 2
	goto bH
ax:
	a3 = 225
	a4 = h
	a5 = d
	goto i
bB:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bM
	}
	hj = m.G22
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, dS, hk)
	a = m.M
	if hl == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dT = Fn10607(m, bd)
	a = m.M
	if dT == 0 {
		goto ax
	}
	y = dT
	goto as
bC:
	hp = m.Env.PyObject_GetAttr(m, y, dU)
	a = m.M
	p = hp
	goto bD
bE:
	dW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dW {
		goto ay
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dX
	if dX != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ay:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if hr != 0 {
		goto bN
	}
	aw = hq + 10525
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	hL = m.G1
	hM = m.G11
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, hL+62705, b+16)
	a = m.M
	aP = p
	aQ = 226
	aR = 0
	goto u
bN:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ht == 0 {
		aw = hs + 36027
		goto h
	}
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hv == 0 {
		aw = hu + 45003
		goto h
	}
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hx == 0 {
		aw = hw + 43584
		goto h
	}
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if hz == 0 {
		aw = hy + 54254
		goto h
	}
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hB == 0 {
		aw = hA + 49914
		goto h
	}
	hC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hD = m.G12
	if hC == hD {
		goto bO
	}
	av = p
	O = 0
	d2 = b + 80 | 4
	d3 = -2147483647
bP:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hJ
	hK = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[210])))
	if P == 0 {
		ed = av
		ee = O
		goto bQ
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d4 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d4 + 1
bR:
	d5 = m.Env.PyObject_Vectorcall(m, av, d2, d3, P)
	a = m.M
	if O == 0 {
		goto A
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d6 {
		goto A
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d7
	if d7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto az
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ea {
		goto aA
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eb
	if eb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aA:
	if d5 != 0 {
		e = d5
		i = h
		goto J
	}
	ec = 0
	ed = ec
	ee = ec
bQ:
	bQ = ed
	bR = 225
	bS = ee
	goto ar
bO:
	bO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dY {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dY + 1
bS:
	dZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dZ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dZ + 1
bT:
	d0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d0 {
		goto aB
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d1
	if d1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aB:
	av = bO
	O = bP
	d2 = b + 80
	d3 = 2
	goto bP
aX:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eg
	bT = 0
	if eg == bT {
		e8 = aP
		e9 = aQ
		fa = aR
		fb = bT
		fc = h
		fd = d
		goto O
	}
	ab = aQ
	ac = aR
	ad = bT
	ae = h
	af = d
	goto e
aV:
	hW = m.G5
	if aS != hW {
		goto bU
	}
	hX = m.G18
	hY = m.G17
	if bc != 0 {
		goto bV
	}
	aT = hX
bW:
	ek = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ek {
		j = aT
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ek + 1
	j = aT
B:
	em = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[197])))
	bU = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[211])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bU, h1)
	a = m.M
	if aU == 0 {
		goto bX
	}
	en = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < en {
		q = aU
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = en + 1
	q = aU
aC:
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if h5 != 0 {
		goto bY
	}
	eq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq + 56727
	h6 = m.G11
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, eq+62705, b+48)
	a = m.M
	er = 0
	U = j
	V = 231
	W = q
	X = e
	Y = er
	Z = i
	aa = er
	goto g
bU:
	el = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < el {
		j = aS
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = el + 1
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = hZ
	goto B
bV:
	aT = hY
	goto bW
bX:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto bZ
	}
	h2 = m.G22
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, eo, h3)
	a = m.M
	if h4 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	ep = Fn10607(m, bU)
	a = m.M
	if ep == 0 {
		goto P
	}
	q = ep
	goto aC
bY:
	h9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ia = m.G12
	if h9 == ia {
		goto b0
	}
	aV = q
	ax = 0
	ew = b + 80 | 4
	ex = -2147483644
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	ib = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ib
	ey = 0
	bf = Fn10598(m, aV, ew, ex, ey)
	a = m.M
	if ax == ey {
		goto C
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ez {
		goto C
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eA
	if eA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
C:
	eB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eB {
		goto aD
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eC
	if eC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aD:
	eD = 0
	if bf != 0 {
		goto b2
	}
	A = j
	B = 231
	C = e
	D = i
	E = eD
	F = d
	goto a
b0:
	bV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < es {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = es + 1
b3:
	et = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < et {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = et + 1
b4:
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		goto aE
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aE:
	aV = bV
	ax = bW
	ew = b + 80
	ex = 5
	goto b1
b2:
	eE = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eE {
		goto aF
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eF
	if eF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aF:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		A = j
		B = 232
		C = e
		D = i
		E = eD
		F = d
		goto a
	}
	ic = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[212])))
	id = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if eH == 0 {
		goto b5
	}
	ie = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, l1, eG)
	a = m.M
	S = ie
b6:
	if S != 0 {
		goto b7
	}
	az = j
	aA = 232
	aB = e
	aC = r
	aD = i
	aE = 0
	aF = d
	goto j
b5:
	ig = m.Env.PyObject_GetAttr(m, l1, eG)
	a = m.M
	S = ig
	goto b6
b7:
	eI = 0
	ih = m.Env.PyDict_SetItem(m, r, S, l1)
	a = m.M
	if !(eI <= ih) {
		U = j
		V = 232
		W = S
		X = e
		Y = r
		Z = i
		aa = eI
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	ii = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[213])))
	ij = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if eM == 0 {
		goto b8
	}
	ik = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, e, eL)
	a = m.M
	z = ik
b9:
	if z != 0 {
		goto ca
	}
	A = j
	B = 233
	C = e
	D = i
	E = r
	F = d
	goto a
b8:
	il = m.Env.PyObject_GetAttr(m, e, eL)
	a = m.M
	z = il
	goto b9
ca:
	im = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[214])))
	in = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if eO == 0 {
		goto cb
	}
	io = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, z, eN)
	a = m.M
	s = io
cc:
	if s != 0 {
		goto cd
	}
	az = j
	aA = 233
	aB = e
	aC = z
	aD = i
	aE = r
	aF = d
	goto j
cb:
	ip = m.Env.PyObject_GetAttr(m, z, eN)
	a = m.M
	s = ip
	goto cc
cd:
	eP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eP {
		goto aH
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eQ
	if eQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aH:
	eR = 233
	T = m.Env.PyDict_Copy(m, r)
	a = m.M
	if T == 0 {
		U = j
		V = eR
		W = s
		X = e
		Y = 0
		Z = i
		aa = r
		goto g
	}
	iq = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[215])))
	ir = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(ir)+64))
	if eT == 0 {
		goto ce
	}
	is = m.G1
	it = m.Env.Py_EnterRecursiveCall(m, is+12782)
	a = m.M
	if it != 0 {
		goto D
	}
	eU = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, s, eS, T)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eU != 0 {
		bg = eU
		goto aI
	}
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu != 0 {
		goto D
	}
	iv = m.G1
	iw = m.G20
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.Env.PyErr_SetString(m, ix, iv+51519)
	a = m.M
D:
	U = j
	V = eR
	W = s
	X = e
	Y = T
	Z = i
	aa = r
	goto g
aI:
	eW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eW {
		goto aJ
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eX
	if eX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aJ:
	eY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eY {
		goto aK
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eZ
	if eZ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	e0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e0 {
		goto aL
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e1
	if e1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aL:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e2 + 1
cf:
	a6 = j
	fw = e
	a7 = e
	a8 = i
	a9 = r
	ba = d
	goto aN
ce:
	eV = m.Env.PyObject_Call(m, s, eS, T)
	a = m.M
	if eV == 0 {
		goto D
	}
	bg = eV
	goto aI
aW:
	e7 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e7
	bh = 0
	if e7 != 0 {
		ab = a0
		ac = a1
		ad = a2
		ae = bh
		af = bh
		goto e
	}
	e8 = aZ
	e9 = a0
	fa = a1
	fb = a2
	fc = bh
	fd = bh
	goto O
}
