//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p54"
	"unsafe"
)

func Fn778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, gR, b, cW, bX, bY, cX, bZ, cY, b0, cZ, b1, gS, gT, c0, gU int32
	var c1, gV, c2, a6, gW, b2, gX, a7, c3, b3, b4, c4, b5, c5, gY, c6 int32
	var gZ, c7, av, g0, c8, c9, g1, g2, g3, I, f, J, da, db, dc, g4 int32
	var dd, g5, b6, g6, aw, de, df, g7, g8, g9, ha, hb, dg, B, hc, hd int32
	var b7, b8, dh, di, dj, dk, dl, ax, dm, aj, dn, do, dp, dq, dr, ds int32
	var he, hf, dt, hg, du, hh, c, dv, hi, b9, hj, ay, dw, dx, hk, hl int32
	var hm, dy, C, hn, ho, ca, cb, dz, dA, dB, dC, ak, dD, N, dE, hp int32
	var hq, K, dF, d, dG, dH, dI, dJ, dK, dL, dM, dN, dO, a8, dP, dQ int32
	var dR, hr, hs, cc, e, dS, dT, a9, ht, hu, hv, hw, dU, dV, dW, dX int32
	var dY, ba, hx, dZ, hy, d0, hz, hA, x, hB, d1, d2, hC, hD, hE, d3 int32
	var hF, d4, bb, d5, d6, d7, d8, hG, cd, hH, az, d9, ea, hI, hJ, hK int32
	var eb, ce, ec, ed, O, hL, ee, hM, ef, hN, hO, P, l, cf, eg, eh int32
	var hP, hQ, ei, ej, n, ek, el, hR, em, hS, en, hT, hU, Q, eo, ep int32
	var eq, er, es, et, eu, ev, ew, R, hV, hW, y, ex, ey, ez, eA, eB int32
	var eC, eD, hX, hY, aA, hZ, h0, eE, eF, eG, eH, eI, eJ, h1, h2, h3 int32
	var h4, eK, eL, eM, eN, eO, h5, h6, D, eP, h7, h8, bc, cg, eQ, eR int32
	var eS, eT, aB, eU, ch, eV, eW, eX, eY, E, h9, ia, eZ, e0, h, ib int32
	var e1, ic, e2, id, ie, g, ig, e3, ih, e4, ii, ij, F, ci, e5, e6 int32
	var S, cj, j, e7, e8, e9, fa, bd, ik, il, fb, im, in, al, fc, ck int32
	var be, fd, fe, ff, fg, cl, io, ip, fh, am, T, bf, fi, fj, fk, fl int32
	var fm, z, U, an, V, W, fn, k, fo, fp, fq, fr, fs, iq, ir, o int32
	var is, ft, it, fu, iu, iv, G, bg, fv, fw, iw, ix, cm, i, fx, fy int32
	var cn, fz, iy, iz, iA, iB, fA, fB, fC, X, fD, iC, co, fE, iD, iE int32
	var A, iF, fF, iG, fG, iH, iI, ao, iJ, iK, bh, cp, fH, fI, fJ, fK int32
	var aC, fL, cq, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, cr int32
	var aD, aE, aF, aG, aH, aI, aJ, fY, fZ, f0, aK, cs, ct, cu, f1, cv int32
	var cw, cx, cy, cz, bi, ap, bj, bk, bl, bm, f2, f3, aL, iL, iM, f4 int32
	var f5, f6, f7, f8, bn, f9, ga, cA, bo, bp, aq, ar, as, gb, cB, cC int32
	var cD, cE, cF, cG, cH, cI, H, bq, at, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, gc, gd, cJ, cK, cL, aM, cM, cN, cO, cP, cQ, cR, cS int32
	var ge, gf, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, gg, gh, bB, bC int32
	var Y, bD, bE, bF, Z, bG, bH, gi, gj, gk, gl, cT, gm, gn, aX, p int32
	var q, r, s, t, u, v, w, gp, au, aY, aZ, a0, a1, a2, a3, a4 int32
	var iN, cU, cV, bI, bJ, bK, bL, bM, bN, bO, gq, aa, ab, ac, ad, ae int32
	var af, ag, gr, gs, gt, gu, gv, gw, gx, gy, ah, ai, L, gz, gA, gB int32
	var gC, bP, gD, gE, bQ, gF, gG, bR, gH, gI, gJ, bS, iO, iP, iQ, bT int32
	var gK, gL, bU, gM, gN, bV, gO, gP, gQ, a5 int32
	var iR, iS int64
	var iT float64
	_, _, _ = g0, g3, iQ
	bW = 0
	gR = m.G0
	b = gR - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cW = m.G1
	iR = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iS
	if l3 == bW {
		goto H
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bX < 0 {
		goto l
	}
	if bX == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 59188
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 24710
	g0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aR
	}
	c8 = av + 5792
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	if l2 < 2 {
		goto aT
	}
	c9 = 3
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	g1 = m.G10
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, av+98279, b)
	a = m.M
f:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU == 0 {
		goto m
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gM {
		goto m
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gN
	if gN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
m:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bV == 0 {
		goto n
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gO {
		goto n
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gP
	if gP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
n:
	gQ = m.G1
	Fn393(m, gQ+59169, 3713, gQ+1936)
	a = m.M
	a5 = 0
g:
	m.G0 = b + 112
	return a5
l:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bT == 0 {
		goto f
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gK {
		goto f
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gL
	if gL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bS + 59188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS + 24710
	iO = m.G10
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, bS+98279, b+32)
	a = m.M
	goto l
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = da
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < db {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = db + 1
aV:
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dc + 1
aW:
	g4 = m.G5
	if I != g4 {
		c = I
		goto aX
	}
	dd = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[2])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[5])))
	g6 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g5, b6, g6)
	a = m.M
	if aw == 0 {
		goto aY
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		B = aw
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = de + 1
	B = aw
M:
	hc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hd = m.G43
	if hc == hd {
		goto aZ
	}
	dl = b + 84
	ax = B
	dm = -2147483648
	aj = 0
a0:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	do = Fn404(m, ax, dl, dm)
	a = m.M
	if aj == dn {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dq
	if dq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto N
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	he = m.G5
	if do == 0 {
		cT = he
		goto p
	}
	hf = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < dt {
		goto O
	}
	hg = m.G5
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = du
	if du != 0 {
		goto O
	}
	hh = m.G5
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
O:
	c = do
aX:
	dv = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[2])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[3])))
	hj = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hi, b9, hj)
	a = m.M
	if ay == 0 {
		goto a1
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		C = ay
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw + 1
	C = ay
P:
	hn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ho = m.G43
	if hn == ho {
		goto a2
	}
	ak = C
	dD = b + 84
	N = 0
	dE = -2147483647
a3:
	hp = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	hq = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	if K == 0 {
		dN = ak
		dO = N
		goto a4
	}
	dF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dF {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dF + 1
a5:
	d = m.Env.PyObject_Vectorcall(m, ak, dD, dE, K)
	a = m.M
	if N == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	dI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dI {
		goto Q
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dJ
	if dJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dL {
		goto R
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dM
	if dM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	if d != 0 {
		goto a6
	}
	dN = 0
	dO = dK
a4:
	a8 = 0
	cB = a8
	cC = dN
	cD = J
	cE = dO
	cF = a8
	cG = 3718
	cH = a8
	cI = a8
a7:
	H = 0
	if cC == H {
		cJ = cB
		cK = cD
		cL = H
		aM = cE
		cM = cF
		cN = cG
		cO = cH
		cP = cI
		cQ = H
		cR = H
		cS = H
		goto a8
	}
	bq = cB
	at = cC
	br = cD
	bs = cE
	bt = cF
	bu = H
	bv = cG
	bw = cH
	bx = cI
	by = H
	bz = H
	bA = H
r:
	gc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gc {
		goto S
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gd
	if gd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	cJ = bq
	cK = br
	cL = bA
	aM = bs
	cM = bt
	cN = bv
	cO = bw
	cP = bx
	cQ = bz
	cR = bu
	cS = by
a8:
	if aM == 0 {
		goto s
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ge {
		goto s
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gf
	if gf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
s:
	if cP == 0 {
		bB = cJ
		bC = cK
		Y = cL
		bD = cM
		bE = cN
		bF = cO
		Z = cQ
		bG = cR
		bH = cS
		goto t
	}
	aN = cJ
	aO = cK
	aP = cL
	aQ = cM
	aR = cN
	aS = cO
	aT = cP
	aU = cQ
	aV = cR
	aW = cS
T:
	gg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gg {
		bB = aN
		bC = aO
		Y = aP
		bD = aQ
		bE = aR
		bF = aS
		Z = aU
		bG = aV
		bH = aW
		goto t
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gh
	if gh != 0 {
		bB = aN
		bC = aO
		Y = aP
		bD = aQ
		bE = aR
		bF = aS
		Z = aU
		bG = aV
		bH = aW
		goto t
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	bB = aN
	bC = aO
	Y = aP
	bD = aQ
	bE = aR
	bF = aS
	Z = aU
	bG = aV
	bH = aW
t:
	if Y == 0 {
		goto u
	}
	gi = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gi {
		goto u
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gj
	if gj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if Z == 0 {
		goto v
	}
	gk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gk {
		goto v
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gl
	if gl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	p = bB
	q = bC
	r = c
	s = bD
	t = bG
	u = bE
	v = bF
	w = bH
a:
	gp = m.G1
	Fn393(m, gp+59169, u, gp+1936)
	a = m.M
	au = p
	aY = q
	aZ = r
	a0 = 0
	a1 = s
	a2 = t
	a3 = v
	a4 = w
w:
	if au == 0 {
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = a3
		ag = a4
		goto x
	}
	iN = *(*int32)(unsafe.Add(a, uint32(au)))
	cU = au
	cV = iN
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
a9:
	if 1073741823 < cV {
		aa = bI
		ab = bJ
		ac = bK
		ad = bL
		ae = bM
		af = bN
		ag = bO
		goto x
	}
	gq = cV + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = gq
	if gq != 0 {
		aa = bI
		ab = bJ
		ac = bK
		ad = bL
		ae = bM
		af = bN
		ag = bO
		goto x
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	aa = bI
	ab = bJ
	ac = bK
	ad = bL
	ae = bM
	af = bN
	ag = bO
x:
	if ad == 0 {
		goto y
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gr {
		goto y
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gs
	if gs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	if af == 0 {
		goto z
	}
	gt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gt {
		goto z
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gu
	if gu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	if ag == 0 {
		goto A
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gv {
		goto A
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gw
	if gw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	if ae == 0 {
		ah = aa
		ai = ab
		L = ac
		goto h
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gx {
		ah = aa
		ai = ab
		L = ac
		goto h
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		ah = aa
		ai = ab
		L = ac
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ah = aa
	ai = ab
	L = ac
h:
	gz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gz {
		goto U
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gA
	if gA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	gB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gB {
		goto V
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gC
	if gC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bP == 0 {
		goto B
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gD {
		goto B
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gE
	if gE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bQ == 0 {
		goto C
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gF {
		goto C
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gG
	if gG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
C:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bR == 0 {
		a5 = L
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gH {
		a5 = L
		goto g
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gI
	if gI != 0 {
		a5 = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	a5 = L
	goto g
H:
	switch l2 + -2 {
	case 0:
		b3 = bW
		goto W
	case 1:
		goto ba
	default:
		goto aQ
	}
I:
	b1 = 0
	gS = m.G1
	gT = Fn529(m, l3, l1+l2<<2, b+80, b1, b+64, l2, bX, gS+59188, b1)
	a = m.M
	if gT < b1 {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c0 != 0 {
		a6 = c0
		goto bb
	}
	gU = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < c1 {
		goto bc
	}
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(gV))) = c1 + 1
bc:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	a6 = c2
bb:
	if 1 < uint32(l2) {
		I = a6
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if gW == 0 {
		gJ = l2
		goto L
	}
	b2 = l2 + 1
	if b2 == 2 {
		I = a6
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b+64+b2<<2)))
	if gX == 0 {
		gJ = b2
		goto L
	}
	I = a6
	goto c
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cZ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cZ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	goto I
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < cY {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = cY + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	goto J
aP:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cX + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	goto K
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c4 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c4 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c5 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c5 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	if b3 != 0 {
		I = b3
		goto c
	}
	gY = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < c6 {
		goto bi
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = c6 + 1
bi:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	I = c7
	goto c
ba:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c3 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	b3 = a7
	goto W
aR:
	c8 = av + 6863
	goto aS
aT:
	c9 = 2
	goto aU
X:
	aX = 0
	p = aX
	q = J
	r = gm
	s = aX
	t = aX
	u = gn
	v = aX
	w = aX
	goto a
p:
	gm = cT
	gn = 3716
	goto X
aY:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bk
	}
	g7 = m.G11
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.G5
	ha = m.Env.PyErr_GivenExceptionMatches(m, df, g8)
	a = m.M
	if ha == 0 {
		cT = g9
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	hb = m.G5
	dg = Fn415(m, b6)
	a = m.M
	if dg == 0 {
		cT = hb
		goto p
	}
	B = dg
	goto M
aZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dh {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dh + 1
bl:
	di = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < di {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = di + 1
bm:
	dj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dj {
		goto Y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dk
	if dk != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	dl = b + 80
	ax = b7
	dm = 1
	aj = b8
	goto a0
Z:
	gm = c
	gn = 3718
	goto X
a1:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bn
	}
	hk = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, dx, hl)
	a = m.M
	if hm == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	dy = Fn415(m, b9)
	a = m.M
	if dy == 0 {
		goto Z
	}
	C = dy
	goto P
a2:
	ca = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dz {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dz + 1
bo:
	dA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dA {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dA + 1
bp:
	dB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dB {
		goto aa
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	ak = ca
	dD = b + 80
	N = cb
	dE = 2
	goto a3
a6:
	dP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dP {
		goto ab
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dQ
	if dQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dR + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	cc = 0
	e = m.Env.PyObject_VectorcallMethod(m, hs, b+80, int32(-2147483645), cc)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dS {
		goto ac
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dT
	if dT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	if e == 0 {
		a9 = 0
		p = a9
		q = d
		r = c
		s = cc
		t = a9
		u = 3720
		v = a9
		w = a9
		goto a
	}
	ht = m.G31
	if e == ht {
		goto ad
	}
	hu = m.G30
	if e == hu {
		goto ad
	}
	hv = m.G5
	if e != hv {
		goto br
	}
ad:
	hw = m.G31
	dW = base.B2i32(e == hw)
bs:
	if dW == 0 {
		goto bt
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if dX <= 1073741823 {
		goto bu
	}
	ah = d
	ai = c
	L = e
	goto h
b:
	gb = 0
	p = e
	q = d
	r = c
	s = aq
	t = ar
	u = as
	v = gb
	w = gb
	goto a
br:
	dU = 0
	dV = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dU <= dV {
		dW = dV
		goto bs
	}
	aq = 0
	ar = dU
	as = 3721
	goto b
bt:
	hx = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[7])))
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if d0 == 0 {
		goto bv
	}
	hz = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, d, dZ)
	a = m.M
	x = hz
bw:
	if x != 0 {
		goto bx
	}
	bo = cc
	bp = 3724
D:
	aq = bo
	ar = 0
	as = bp
	goto b
bu:
	dY = dX + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dY
	ba = 0
	cU = e
	cV = dY
	bI = d
	bJ = c
	bK = e
	bL = ba
	bM = ba
	bN = ba
	bO = ba
	goto a9
bv:
	hA = m.Env.PyObject_GetAttr(m, d, dZ)
	a = m.M
	x = hA
	goto bw
bx:
	hB = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[8])))
	if x != d1 {
		goto by
	}
	bb = 0
E:
	d5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d5 {
		goto ae
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d6
	if d6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	if bb == 0 {
		goto bz
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d7 + 1
bA:
	d8 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[2])))
	cd = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[9])))
	hH = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hG, cd, hH)
	a = m.M
	if az == 0 {
		goto bB
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d9 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d9 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	aL = az
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	f4 = m.Env.PyObject_VectorcallMethod(m, iM, b+80, int32(-2147483646), int32(0))
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f5 {
		goto af
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f6
	if f6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	f7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f7 {
		goto ag
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f8
	if f8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	if f4 == bn {
		goto bE
	}
	f9 = f4
	ga = bn
bF:
	cA = 0
	au = e
	aY = d
	aZ = c
	a0 = f9
	a1 = ga
	a2 = cA
	a3 = cA
	a4 = cA
	goto w
bE:
	bo = bn
	bp = 3725
	goto D
i:
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f2 {
		goto ah
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f3
	if f3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ah:
	cB = e
	cC = bi
	cD = d
	cE = 0
	cF = bj
	cG = bk
	cH = bl
	cI = bm
	goto a7
F:
	bi = cv
	ap = cw
	bj = 0
	bk = cx
	bl = cy
	bm = cz
	goto i
G:
	f1 = 0
	cv = f1
	cw = cs
	cx = ct
	cy = cu
	cz = f1
	goto F
by:
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hC = m.G36
	if d2 == hC {
		hD = *(*int32)(unsafe.Add(a, uint32(x)+8))
		bb = (hD ^ -1) & 1
		goto E
	}
	hE = m.G35
	if d2 == hE {
		iT = *(*float64)(unsafe.Add(a, uint32(x)+8))
		bb = base.F64_ne(iT, float64(0))
		goto E
	}
	d3 = 0
	hF = m.Env.PyObject_RichCompare(m, x, d1, int32(3))
	a = m.M
	d4 = Fn428(m, hF)
	a = m.M
	if d3 <= d4 {
		bb = d4
		goto E
	}
	cs = x
	ct = 3724
	cu = d3
	goto G
bz:
	hL = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[11])))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if ef == 0 {
		goto bG
	}
	hN = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	P = hN
bH:
	if P != 0 {
		goto bI
	}
	bo = 0
	bp = 3726
	goto D
bB:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto ai
	}
	hI = m.G11
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_GivenExceptionMatches(m, ea, hJ)
	a = m.M
	if hK != 0 {
		goto bJ
	}
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eb
	ec = eb
	ed = 3725
bK:
	O = 0
	bq = e
	at = c
	br = d
	bs = O
	bt = ec
	bu = O
	bv = ed
	bw = O
	bx = O
	by = O
	bz = O
	bA = O
	goto r
ai:
	ce = Fn415(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	if ce != 0 {
		aL = ce
		goto bD
	}
	ec = 0
	ed = 3725
	goto bK
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bG:
	hO = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	P = hO
	goto bH
bI:
	l = m.Env.PyNumber_Negative(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	cf = 3726
	if l == 0 {
		cs = P
		ct = cf
		cu = 0
		goto G
	}
	eg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eg {
		goto aj
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eh
	if eh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	hP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hQ = m.G36
	if hP != hQ {
		goto bL
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		n = d
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ei + 1
	n = d
ak:
	ek = 0
	el = Fn563(m, l, n)
	a = m.M
	if el < ek {
		goto al
	}
	if el == 0 {
		goto bM
	}
	hR = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[11])))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if en == 0 {
		goto bN
	}
	hT = m.T0[en].(func(*base.Module, int32, int32) int32)(m, c, em)
	a = m.M
	Q = hT
bO:
	if Q == 0 {
		goto al
	}
	eo = 0
	ep = Fn603(m, n, Q)
	a = m.M
	if ep < eo {
		cv = Q
		cw = n
		cx = cf
		cy = eo
		cz = l
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		goto am
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	es = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < es {
		goto an
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = et
	if et != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eu {
		goto ao
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	if ev != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	if ep == 0 {
		goto j
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ew + 1
bP:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	y = m.Env.PyObject_VectorcallMethod(m, hW, b+80, int32(-2147483647), R)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ex {
		goto ap
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ey
	if ey != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	if y != 0 {
		goto bQ
	}
	aq = 0
	ar = R
	as = 3729
	goto b
al:
	cv = 0
	cw = n
	cx = cf
	cy = ek
	cz = l
	goto F
aq:
	aK = 0
	aN = e
	aO = d
	aP = aK
	aQ = fY
	aR = fZ
	aS = aK
	aT = f0
	aU = aK
	aV = aK
	aW = aK
	goto T
bL:
	ej = m.Env.PyNumber_Long(m, d)
	a = m.M
	if ej != 0 {
		n = ej
		goto ak
	}
	fY = 0
	fZ = 3726
	f0 = l
	goto aq
bQ:
	h1 = m.G31
	if y == h1 {
		goto ar
	}
	h2 = m.G30
	if y == h2 {
		goto ar
	}
	h3 = m.G5
	if y != h3 {
		goto bR
	}
ar:
	h4 = m.G31
	eM = base.B2i32(y == h4)
bS:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto as
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	if eM == 0 {
		goto bT
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[13])))
	D = Fn387(m, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	eP = 3730
	if D != 0 {
		goto bU
	}
	aq = 0
	ar = R
	as = eP
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
bV:
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[9])))
	aA = Fn387(m, hY)
	a = m.M
	if aA != 0 {
		goto bW
	}
	fY = 0
	fZ = 3727
	f0 = c
	goto aq
bM:
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto at
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eA
	if eA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	eB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eB {
		goto j
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eC
	if eC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto j
bN:
	hU = m.Env.PyObject_GetAttr(m, c, em)
	a = m.M
	Q = hU
	goto bO
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	eE = m.Env.PyObject_VectorcallMethod(m, h0, b+80, int32(-2147483646), int32(0))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eF {
		goto au
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eG
	if eG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eH {
		goto av
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eI
	if eI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	eJ = 0
	if eE != 0 {
		f9 = eE
		ga = eJ
		goto bF
	}
	bo = eJ
	bp = 3727
	goto D
bR:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if eK <= eL {
		eM = eL
		goto bS
	}
	cs = y
	ct = 3729
	cu = eK
	goto G
bT:
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ia = m.G36
	if h9 != ia {
		goto bX
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eZ {
		h = d
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ + 1
	h = d
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	ib = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[14])))
	ic = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if e2 == 0 {
		goto bY
	}
	id = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, f, e1)
	a = m.M
	g = id
bZ:
	if g != 0 {
		goto b0
	}
	aq = h
	ar = R
	as = 3734
	goto b
bU:
	h7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h8 = m.G43
	if h7 == h8 {
		goto b1
	}
	aB = D
	eU = b + 84
	ch = 0
	eV = -2147483647
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	eW = Fn404(m, aB, eU, eV)
	a = m.M
	Fn373(m, ch)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eX {
		goto ax
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eY
	if eY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ax:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	if eW != 0 {
		au = e
		aY = d
		aZ = c
		a0 = eW
		a1 = E
		a2 = E
		a3 = E
		a4 = E
		goto w
	}
	p = e
	q = d
	r = c
	s = E
	t = E
	u = eP
	v = E
	w = E
	goto a
b1:
	bc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eQ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eQ + 1
b3:
	eR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eR {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eR + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		goto ay
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ay:
	aB = bc
	eU = b + 80
	ch = cg
	eV = 2
	goto b2
bX:
	e0 = m.Env.PyNumber_Long(m, d)
	a = m.M
	if e0 != 0 {
		h = e0
		goto aw
	}
	aq = 0
	ar = R
	as = 3733
	goto b
bY:
	ie = m.Env.PyObject_GetAttr(m, f, e1)
	a = m.M
	g = ie
	goto bZ
b0:
	ig = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[11])))
	ih = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if e4 == 0 {
		goto b5
	}
	ii = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, e3)
	a = m.M
	F = ii
b6:
	if F != 0 {
		goto b7
	}
	p = e
	q = d
	r = c
	s = h
	t = R
	u = 3735
	v = g
	w = 0
	goto a
b5:
	ij = m.Env.PyObject_GetAttr(m, c, e3)
	a = m.M
	F = ij
	goto b6
b7:
	ci = 3735
	e5 = 0
	e6 = m.Env.PyObject_Size(m, g)
	a = m.M
	if e6 == -1 {
		bi = e5
		ap = F
		bj = h
		bk = ci
		bl = g
		bm = 0
		goto i
	}
	S = m.Env.PyLong_FromSsize_t(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	if S == 0 {
		bi = e5
		ap = F
		bj = h
		bk = ci
		bl = g
		bm = 0
		goto i
	}
	cj = 0
	j = Fn631(m, F, S, cj)
	a = m.M
	if j == cj {
		bi = cj
		ap = F
		bj = h
		bk = ci
		bl = g
		bm = S
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e7 {
		goto az
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e8
	if e8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
az:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		goto aA
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fa
	if fa != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[8])))
	fb = Fn407(m, j, il)
	a = m.M
	if !(bd <= fb) {
		p = e
		q = d
		r = c
		s = h
		t = bd
		u = 3736
		v = g
		w = j
		goto a
	}
	if fb == 0 {
		goto b8
	}
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[15])))
	al = m.Env.PyNumber_Multiply(m, in, j)
	a = m.M
	if al != 0 {
		goto b9
	}
	p = e
	q = d
	r = c
	s = h
	t = bd
	u = 3737
	v = g
	w = j
	goto a
d:
	U = 0
	an = Fn632(m, z, U, U, b+108, U, U, U, U)
	a = m.M
	if an != 0 {
		goto ca
	}
	p = e
	q = d
	r = c
	s = h
	t = U
	u = 3742
	v = z
	w = j
	goto a
b8:
	cl = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[8])))
	fh = Fn405(m, j, ip)
	a = m.M
	if cl <= fh {
		goto cb
	}
	p = e
	q = d
	r = c
	s = h
	t = cl
	u = 3738
	v = g
	w = j
	goto a
b9:
	fc = 0
	ck = Fn595(m, al, g, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	if ck == 0 {
		be = 0
		bq = e
		at = al
		br = d
		bs = be
		bt = h
		bu = be
		bv = 3737
		bw = g
		bx = fc
		by = j
		bz = be
		bA = be
		goto r
	}
	fd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fd {
		goto aB
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fe
	if fe != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aB:
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ff {
		goto aC
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fg
	if fg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	z = ck
	goto d
cb:
	if fh == 0 {
		z = g
		goto d
	}
	am = m.Env.PyNumber_Negative(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	if am == 0 {
		p = e
		q = d
		r = c
		s = h
		t = cl
		u = 3739
		v = g
		w = j
		goto a
	}
	T = 0
	bf = Fn632(m, g, T, T, b+104, T, T, T, T)
	a = m.M
	if bf == 0 {
		fi = 0
		aN = e
		aO = d
		aP = fi
		aQ = h
		aR = 3739
		aS = g
		aT = am
		aU = T
		aV = fi
		aW = j
		goto T
	}
	fj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fj {
		goto aD
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fk
	if fk != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fl {
		z = bf
		goto d
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fm
	if fm != 0 {
		z = bf
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = bf
	goto d
ca:
	V = 0
	W = Fn632(m, z, V, V, V, b+108, V, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	if W != 0 {
		goto cc
	}
	fW = V
	fX = 0
cd:
	cr = 0
	aD = an
	aE = cr
	aF = cr
	aG = 3742
	aH = fW
	aI = fX
	aJ = cr
k:
	bq = e
	at = aD
	br = d
	bs = aE
	bt = h
	bu = aF
	bv = aG
	bw = z
	bx = aH
	by = j
	bz = aI
	bA = aJ
	goto r
cc:
	fn = 0
	k = Fn595(m, an, W, fn)
	a = m.M
	if k == 0 {
		fW = W
		fX = fn
		goto cd
	}
	fo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fo {
		goto aE
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fp
	if fp != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aE:
	fq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fq {
		goto aF
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fr
	if fr != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fs
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[16])))
	o = Fn387(m, ir)
	a = m.M
	if o == fs {
		goto aG
	}
	is = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[17])))
	it = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if fu == 0 {
		goto ce
	}
	iu = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, f, ft)
	a = m.M
	G = iu
cf:
	if G != 0 {
		goto cg
	}
	bg = 0
	aD = o
	aE = bg
	aF = k
	aG = 3743
	aH = bg
	aI = bg
	aJ = bg
	goto k
aG:
	p = e
	q = d
	r = c
	s = h
	t = k
	u = 3743
	v = z
	w = j
	goto a
ce:
	iv = m.Env.PyObject_GetAttr(m, f, ft)
	a = m.M
	G = iv
	goto cf
cg:
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fv {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fv + 1
ch:
	fw = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	cm = 0
	i = m.Env.PyObject_VectorcallMethod(m, ix, b+80, int32(-2147483646), cm)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fx {
		goto aH
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fy
	if fy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	cn = 3744
	if i == 0 {
		fz = 0
		aD = o
		aE = G
		aF = k
		aG = cn
		aH = cm
		aI = fz
		aJ = fz
		goto k
	}
	iy = m.G31
	if i == iy {
		goto aI
	}
	iz = m.G30
	if i == iz {
		goto aI
	}
	iA = m.G5
	if i != iA {
		goto ci
	}
aI:
	iB = m.G31
	fC = base.B2i32(i == iB)
cj:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if fC != 0 {
		goto ck
	}
	if 1073741823 < X {
		goto aJ
	}
	fD = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fD
	if fD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aJ:
	iC = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[15])))
	fE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fE {
		A = co
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fE + 1
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[15])))
	A = iE
e:
	iF = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[7])))
	iG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if fG == 0 {
		goto cl
	}
	iH = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, f, fF)
	a = m.M
	ao = iH
cm:
	if ao != 0 {
		goto cn
	}
	aD = o
	aE = G
	aF = k
	aG = cn
	aH = cm
	aI = 0
	aJ = A
	goto k
ci:
	fA = 0
	fB = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if fA <= fB {
		fC = fB
		goto cj
	}
	aD = o
	aE = G
	aF = k
	aG = cn
	aH = 0
	aI = i
	aJ = fA
	goto k
ck:
	if 1073741823 < X {
		A = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
	if X == 1073741823 {
		A = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		A = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = i
	goto e
cl:
	iI = m.Env.PyObject_GetAttr(m, f, fF)
	a = m.M
	ao = iI
	goto cm
cn:
	iJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iK = m.G43
	if iJ == iK {
		goto co
	}
	aC = o
	fL = b + 80 | 4
	cq = 0
	fM = -2147483645
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	fN = Fn404(m, aC, fL, fM)
	a = m.M
	Fn373(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fO {
		goto aK
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fP
	if fP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aK:
	fQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fQ {
		goto aL
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fR
	if fR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aL:
	fS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fS {
		goto aM
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fT
	if fT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aM:
	fU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fU {
		goto aN
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fV
	if fV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aN:
	if fN == 0 {
		goto aG
	}
	au = e
	aY = d
	aZ = c
	a0 = fN
	a1 = h
	a2 = k
	a3 = z
	a4 = j
	goto w
co:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fH {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fH + 1
cq:
	fI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fI {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fI + 1
cr:
	fJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fJ {
		goto aO
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fK
	if fK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aO:
	aC = cp
	fL = b + 80
	cq = bh
	fM = 4
	goto cp
}
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hH, b, cX, hI, aZ, cY, bD, cZ, bE, c0, bF, hJ, hK, bG, c1, bH int32
	var c2, a0, hL, hM, hN, bI, hO, hP, c3, bJ, bK, c4, hQ, c5, c6, bL int32
	var ag, ah, hR, hS, hT, hU, c7, a1, aF, c8, g, c9, hV, bM, da, hW int32
	var hX, a2, db, hY, hZ, dc, dd, a3, de, h0, df, bN, dg, f, bO, bP int32
	var dh, j, u, d, e, h1, h2, di, h3, bQ, dj, bR, dk, dl, bS, bT int32
	var dm, dn, h4, h5, h6, do, dp, dq, h7, bU, h8, aG, dr, ds, h9, ia int32
	var ib, dt, v, ic, du, id, dv, ie, ig, w, p, dw, dx, ih, ii, bV int32
	var bW, dy, dz, dA, dB, dC, ai, H, dD, ij, I, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, q, c, a4, dP, dQ, aH, bX, ik, il, bY int32
	var im, bZ, a5, E, dR, in, a6, io, r, dS, dT, ip, iq, ir, dU, x int32
	var is, dV, it, dW, iu, iv, y, b0, dX, dY, iw, ix, b1, b2, dZ, d0 int32
	var d1, d2, aj, d3, J, d4, iy, K, d5, z, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, a7, eh, iz, iA, ei, ej, iB, iC, iD, ek, A int32
	var iE, el, iF, em, iG, iH, i, en, eo, iI, ep, iJ, eq, iK, iL, k int32
	var aI, er, es, et, eu, iM, iN, iO, iP, l, iQ, ev, iR, ew, iS, iT int32
	var n, ex, iU, iV, iW, iX, ey, ez, eA, eB, eC, iY, eD, iZ, eE, i0 int32
	var i1, h, i2, i3, b3, b4, i4, i5, i6, i7, aJ, b5, eF, i8, eG, i9 int32
	var ja, jb, eH, jc, jd, je, jf, a8, jg, jh, aK, eI, eJ, eK, ji, b6 int32
	var eL, jj, jk, B, jl, eM, jm, eN, jn, jo, o, eO, jp, jq, jr, js int32
	var eP, eQ, aL, eR, eS, eT, eU, jt, b7, ju, aM, eV, eW, jv, jw, jx int32
	var eX, C, jy, eY, jz, eZ, jA, jB, s, b8, e0, e1, e2, jC, e3, jD int32
	var e4, jE, jF, L, jG, jH, b9, ca, e5, e6, e7, e8, e9, fa, ak, N int32
	var jI, O, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, cb, fl, fm, fn int32
	var fo, fp, fq, fr, P, jJ, jK, cc, cd, fs, ft, fu, fv, Q, al, fw int32
	var fx, jL, R, fy, D, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, am, fN, fO, fP, fQ, fR, fS, aN, fT, fU, fV, a9, fW int32
	var jM, jN, fX, jO, jP, an, ce, fY, fZ, f0, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, f1, f2, jY, ao, f3, aO, f4, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, cf, gm, gn, gp, aP, S int32
	var gq, gr, gs, gt, gu, T, U, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, V, ap, aq, ar, as, at, au, av, F, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, gR, gS, cE, cF, cG, cH, aQ, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, gT, gU, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, gV, gW, W, X int32
	var br, Y, Z, bs, bt, bu, bv, bw, aa, ab, ac, ad, ae, af, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, cT, cU, cV, cW, hi, hj, hk, hl, hm, hn, aR, aS, bx int32
	var aT, aU, aV, ho, hp, hq, hr, hs, ht, hu, hv, G, t, by, hw, hx int32
	var bz, hy, hz, aW, bA, jZ, j0, j1, bB, hA, hB, bC, hC, hD, hE, aX int32
	var aY int32
	var j2, j3, j4, hF, hG int64
	var j5 float64
	_, _, _ = hN, i7, j1
	hH = m.G0
	b = hH - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cX = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hI
	j2 = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j2
	if l3 == 0 {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto f
	}
	if aZ == 0 {
		goto R
	}
	cY = l1 + l2<<2
	switch l2 {
	case 0:
		goto aV
	case 1:
		goto S
	case 2:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0 + 47348
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0 + 24710
	hL = m.G10
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, a0+98279, b+16)
	a = m.M
g:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bC == 0 {
		goto l
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hC {
		goto l
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hD
	if hD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
l:
	hE = m.G1
	Fn1375(m, hE+47334, 644, hE+2201)
	a = m.M
	aX = 0
	aY = b
h:
	m.G0 = aY + 112
	return aX
f:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bB == 0 {
		goto g
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hA {
		goto g
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hB
	if hB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA + 47348
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA + 24710
	jZ = m.G10
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, bA+98279, b+48)
	a = m.M
	goto f
aY:
	aW = ag + 2
	goto a
aZ:
	aW = ag + 3
	goto a
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c8 = 0
	g = m.Env.PyList_New(m, c8)
	a = m.M
	if g != 0 {
		goto a0
	}
	c9 = m.G1
	Fn1375(m, c9+47334, 646, c9+2201)
	a = m.M
	G = c8
	t = b
j:
	by = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if by == 0 {
		goto m
	}
	hw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hw {
		goto m
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hx
	if hx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
m:
	bz = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if bz == 0 {
		aX = G
		aY = t
		goto h
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hy {
		aX = G
		aY = t
		goto h
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hz
	if hz != 0 {
		aX = G
		aY = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aX = G
	aY = t
	goto h
T:
	c3 = (2 - l2) & 3
	if c3 == 0 {
		bL = l2
		goto a1
	}
	bJ = l2
	bK = b + 72 + l2<<2
	c4 = c3
a2:
	hQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if hQ == 0 {
		aW = bJ
		goto a
	}
	c5 = bJ + 1
	c6 = c4 + -1
	if c6 != 0 {
		bJ = c5
		bK = bK + 4
		c4 = c6
		goto a2
	}
	bL = c5
a1:
	if uint32(l2+1) < 3 {
		goto i
	}
	ag = bL
	ah = b + 72 + bL<<2
a3:
	hR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hR == 0 {
		aW = ag
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if hS != 0 {
		goto a4
	}
	aW = ag + 1
	goto a
aV:
	bI = 0
	hO = m.G1
	hP = Fn1500(m, l3, cY, b+80, bI, b+72, l2, aZ, hO+47348, bI)
	a = m.M
	if hP < bI {
		goto f
	}
	goto T
R:
	if l2 != 2 {
		goto aX
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c1 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = c1 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < c2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = c2 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	goto i
S:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = c0 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = 0
	hJ = m.G1
	hK = Fn1500(m, l3, cY, b+80, bF, b+72, l2, aZ, hJ+47348, bF)
	a = m.M
	if hK < bF {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto T
aW:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cZ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cZ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	goto S
a4:
	hT = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if hT == 0 {
		goto aY
	}
	hU = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if hU == 0 {
		goto aZ
	}
	c7 = ag + 4
	if c7 != 2 {
		ag = c7
		ah = ah + 16
		goto a3
	}
	goto i
a0:
	hV = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[21])))
	da = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < da {
		a2 = bM
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = da + 1
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[21])))
	a2 = hX
a9:
	db = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	hY = m.G20
	if db == hY {
		goto ba
	}
	hZ = m.G21
	if db != hZ {
		goto bb
	}
ba:
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		dd = 0
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc + 1
	dd = 0
bc:
	dg = 0
	f = aF
	bO = dd
bd:
	bP = b + 84
	dh = 0
	j = dh
	u = dg
	d = a2
	e = dh
n:
	if bO != 0 {
		goto be
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h2 = m.G20
	di = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h1 != h2 {
		goto bf
	}
	if di <= u {
		goto k
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(h3+u<<2)))
	dj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dj < 1073741824 {
		dl = dj
		bS = bQ
		goto U
	}
	bT = bQ
V:
	c = bT
	a4 = u + 1
bg:
	if j == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dP {
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	if dQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto bh
	}
	bX = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if aH != 1073741823 {
		goto bi
	}
bh:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+4))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+84))
	a5 = il
	E = c + 4
p:
	dR = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[22])))
	a6 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[23])))
	io = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, in, a6, io)
	a = m.M
	if a5&268435456 == 0 {
		goto bj
	}
	if r == 0 {
		goto bk
	}
	dS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dS {
		x = r
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dS + 1
	x = r
W:
	is = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[24])))
	it = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dW == 0 {
		goto bl
	}
	iu = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, x, dV)
	a = m.M
	y = iu
bm:
	b0 = 651
	if y == 0 {
		gx = x
		gy = b0
		goto X
	}
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dX {
		goto Y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	if dY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	iw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ix = m.G43
	if iw == ix {
		goto bn
	}
	aj = y
	d3 = -2147483648
	J = 0
	d4 = bP
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	iy = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[25])))
	if K == 0 {
		ed = aj
		ee = J
		goto bp
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d5 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d5 + 1
bq:
	z = m.Env.PyObject_Vectorcall(m, aj, d4, d3, K)
	a = m.M
	if J == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	d8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d8 {
		goto Z
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d9
	if d9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	ea = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ea {
		goto aa
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	if eb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	if z != 0 {
		goto br
	}
	ec = 0
	ed = ec
	ee = ec
bp:
	ef = 0
	gH = ef
	gI = ed
	gJ = c
	gK = ee
	gL = c
	gM = ef
	gN = f
	gO = d
	gP = e
	gQ = b0
bs:
	V = 0
	ap = gH
	aq = gI
	ar = gJ
	as = V
	at = gK
	au = gL
	av = gM
	F = gN
	aw = gO
	ax = gP
	ay = gQ
	az = V
	aA = V
	aB = V
	aC = V
	aD = V
	aE = V
b:
	gR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gR {
		goto ab
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gS
	if gS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	cE = ap
	cF = aq
	cG = as
	cH = at
	aQ = au
	cI = av
	cJ = aw
	cK = ax
	cL = ar
	cM = ay
	cN = az
	cO = aA
	cP = aB
	cQ = aC
	cR = aD
	cS = aE
bt:
	if aQ == 0 {
		goto r
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gT {
		goto r
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gU
	if gU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	if cI == 0 {
		W = cE
		X = cF
		br = b
		Y = cG
		Z = cH
		bs = g
		bt = cJ
		bu = cK
		bv = cL
		bw = cM
		aa = cN
		ab = cO
		ac = cP
		ad = cQ
		ae = cR
		af = cS
		goto s
	}
	ba = cE
	bb = cF
	bc = b
	bd = cG
	be = cH
	bf = cI
	bg = g
	bh = cJ
	bi = cK
	bj = cL
	bk = cM
	bl = cN
	bm = cO
	bn = cP
	bo = cQ
	bp = cR
	bq = cS
bu:
	gV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gV {
		W = ba
		X = bb
		br = bc
		Y = bd
		Z = be
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		bw = bk
		aa = bl
		ab = bm
		ac = bn
		ad = bo
		ae = bp
		af = bq
		goto s
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gW
	if gW != 0 {
		W = ba
		X = bb
		br = bc
		Y = bd
		Z = be
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		bw = bk
		aa = bl
		ab = bm
		ac = bn
		ad = bo
		ae = bp
		af = bq
		goto s
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	W = ba
	X = bb
	br = bc
	Y = bd
	Z = be
	bs = bg
	bt = bh
	bu = bi
	bv = bj
	bw = bk
	aa = bl
	ab = bm
	ac = bn
	ad = bo
	ae = bp
	af = bq
s:
	if Z == 0 {
		goto t
	}
	gX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gX {
		goto t
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gY
	if gY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gZ {
		goto u
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g0
	if g0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if X == 0 {
		goto v
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g1 {
		goto v
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g2
	if g2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if af == 0 {
		goto w
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g3 {
		goto w
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g4
	if g4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	if ae == 0 {
		goto x
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g5 {
		goto x
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g6
	if g6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if Y == 0 {
		goto y
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g7 {
		goto y
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g8
	if g8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	if ad == 0 {
		goto z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g9 {
		goto z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ha
	if ha != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	if ac == 0 {
		goto A
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hb {
		goto A
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hc
	if hc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	if ab == 0 {
		goto B
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hd {
		goto B
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = he
	if he != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
B:
	if aa == 0 {
		goto C
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hf {
		goto C
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hg
	if hg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	hh = m.G1
	Fn1375(m, hh+47334, bw, hh+2201)
	a = m.M
	hj = br
	hk = bs
	hl = bt
	hm = bu
	hn = bv
bv:
	aR = 0
	aS = hj
	bx = hk
	aT = hl
	aU = hm
	aV = hn
bw:
	ho = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ho {
		goto ac
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hp
	if hp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ac:
	if aT == 0 {
		goto D
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hq {
		goto D
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hr
	if hr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
D:
	if aV == 0 {
		goto E
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hs {
		goto E
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ht
	if ht != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	if aU == 0 {
		G = aR
		t = aS
		goto j
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hu {
		G = aR
		t = aS
		goto j
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hv
	if hv != 0 {
		G = aR
		t = aS
		goto j
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	G = aR
	t = aS
	goto j
F:
	hi = m.G1
	Fn1375(m, hi+47334, cT, hi+2201)
	a = m.M
	hj = b
	hk = g
	hl = cU
	hm = cV
	hn = cW
	goto bv
G:
	gH = cv
	gI = 0
	gJ = cw
	gK = cx
	gL = cy
	gM = cz
	gN = cA
	gO = cB
	gP = cC
	gQ = cD
	goto bs
H:
	cv = 0
	cw = cn
	cx = co
	cy = cp
	cz = cq
	cA = cr
	cB = cs
	cC = ct
	cD = cu
	goto G
I:
	cn = cg
	co = 0
	cp = ch
	cq = ci
	cr = cj
	cs = ck
	ct = cl
	cu = cm
	goto H
ad:
	cg = gB
	ch = gC
	ci = 0
	cj = gD
	ck = gE
	cl = gF
	cm = gG
	goto I
bb:
	a3 = m.Env.PyObject_GetIter(m, aF)
	a = m.M
	if a3 == 0 {
		de = 0
		cT = 648
		cU = a2
		cV = de
		cW = de
		goto F
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	df = *(*int32)(unsafe.Add(a, uint32(h0)+112))
	if df != 0 {
		dg = -1
		f = a3
		bO = df
		goto bd
	}
	bN = 0
	gB = bN
	gC = bN
	gD = a3
	gE = a2
	gF = bN
	gG = 648
	goto ad
ae:
	cg = c
	ch = c
	ci = 0
	cj = f
	ck = d
	cl = e
	cm = gA
	goto I
af:
	gA = 651
	goto ae
bx:
	gz = 0
	cv = gx
	cw = c
	cx = gz
	cy = c
	cz = gz
	cA = f
	cB = d
	cC = e
	cD = gy
	goto G
k:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	dq = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[22])))
	bU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[23])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bU, h8)
	a = m.M
	if aG == 0 {
		goto by
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dr {
		v = aG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dr + 1
	v = aG
ah:
	ic = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[26])))
	id = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if dv == 0 {
		goto bz
	}
	ie = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, v, du)
	a = m.M
	w = ie
bA:
	if w != 0 {
		goto bB
	}
	p = 0
	ba = p
	bb = p
	bc = b
	bd = p
	be = p
	bf = v
	bg = g
	bh = d
	bi = e
	bj = j
	bk = 663
	bl = p
	bm = p
	bn = p
	bo = p
	bp = p
	bq = p
	goto bu
be:
	dm = m.T0[bO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if dm != 0 {
		c = dm
		a4 = u
		goto bg
	}
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto k
	}
	h4 = m.G22
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = Fn1397(m, dn, h5)
	a = m.M
	if h6 != 0 {
		goto bC
	}
	gB = j
	gC = 0
	gD = f
	gE = d
	gF = e
	gG = 648
	goto ad
U:
	*(*int32)(unsafe.Add(a, uint32(bS))) = dl + 1
	bT = bS
	goto V
bf:
	if di <= u {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f+16+u<<2)))
	dk = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dk {
		bT = bR
		goto V
	}
	dl = dk
	bS = bR
	goto U
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
by:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto ai
	}
	h9 = m.G11
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, ds, ia)
	a = m.M
	if ib != 0 {
		goto bD
	}
	cT = 663
	cU = d
	cV = e
	cW = j
	goto F
ai:
	dt = Fn1378(m, bU)
	a = m.M
	if dt != 0 {
		v = dt
		goto ah
	}
	cT = 663
	cU = d
	cV = e
	cW = j
	goto F
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bz:
	ig = m.Env.PyObject_GetAttr(m, v, du)
	a = m.M
	w = ig
	goto bA
bB:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	ih = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ii = m.G43
	if ih == ii {
		goto bE
	}
	dC = -2147483648
	ai = w
	H = 0
	dD = bP
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	ij = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[27])))
	if I == 0 {
		dN = ai
		dO = H
		goto bG
	}
	dE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dE {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dE + 1
bH:
	dF = m.Env.PyObject_Vectorcall(m, ai, dD, dC, I)
	a = m.M
	if H == 0 {
		goto J
	}
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dG {
		goto J
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dH
	if dH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	dI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dI {
		goto ak
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dJ
	if dJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	dK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dK {
		goto al
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
al:
	if dF != 0 {
		aR = dF
		aS = b
		bx = g
		aT = d
		aU = e
		aV = j
		goto bw
	}
	dM = 0
	dN = dM
	dO = dM
bG:
	q = 0
	cE = q
	cF = q
	cG = q
	cH = dN
	aQ = dO
	cI = q
	cJ = d
	cK = e
	cL = j
	cM = 663
	cN = q
	cO = q
	cP = q
	cQ = q
	cR = q
	cS = q
	goto bt
bE:
	bV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dy {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dy + 1
bI:
	dz = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dz {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dz + 1
bJ:
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto am
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dC = 1
	ai = bV
	H = bW
	dD = b + 80
	goto bF
bi:
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 2
	bY = c + 4
	im = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(im)+84))
	if 1073741821 < aH {
		a5 = bZ
		E = bY
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		a5 = bZ
		E = bY
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a5 = bZ
	E = bY
	goto p
X:
	goto bx
c:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		j = c
		u = a4
		d = T
		e = U
		goto n
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gw
	if gw != 0 {
		j = c
		u = a4
		d = T
		e = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = c
	u = a4
	d = T
	e = U
	goto n
an:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	T = gt
	U = gu
	goto c
ao:
	gq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gq {
		T = d
		U = e
		goto c
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gr
	if gr != 0 {
		T = d
		U = e
		goto c
	}
	gs = z
	gt = d
	gu = e
	goto an
bj:
	if r == 0 {
		goto bK
	}
	ei = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ei {
		A = r
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ei + 1
	A = r
ap:
	iE = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[28])))
	iF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	em = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if em == 0 {
		goto bL
	}
	iG = m.T0[em].(func(*base.Module, int32, int32) int32)(m, A, el)
	a = m.M
	i = iG
bM:
	if i == 0 {
		gx = A
		gy = 653
		goto X
	}
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto aq
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	iI = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[29])))
	iJ = *(*int32)(unsafe.Add(a, uint32(E)))
	eq = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eq == 0 {
		goto bN
	}
	iK = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	k = iK
bO:
	aI = 0
	if k != 0 {
		goto bP
	}
	cn = c
	co = i
	cp = c
	cq = aI
	cr = f
	cs = d
	ct = e
	cu = 654
	goto H
bk:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto bQ
	}
	ip = m.G11
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, dT, iq)
	a = m.M
	if ir == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dU = Fn1378(m, a6)
	a = m.M
	if dU == 0 {
		goto af
	}
	x = dU
	goto W
bl:
	iv = m.Env.PyObject_GetAttr(m, x, dV)
	a = m.M
	y = iv
	goto bm
bn:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dZ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dZ + 1
bR:
	d0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < d0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = d0 + 1
bS:
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto ar
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	aj = b1
	d3 = 1
	J = b2
	d4 = b + 80
	goto bo
br:
	eg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eg <= a7 {
		goto as
	}
	if a7 <= eg>>1 {
		goto as
	}
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eh + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a7 + 1
	iz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(iz+a7<<2))) = z
	goto ao
as:
	iA = m.Env.PyList_Append(m, g, z)
	a = m.M
	if iA != -1 {
		goto ao
	}
	cn = c
	co = 0
	cp = c
	cq = z
	cr = f
	cs = d
	ct = e
	cu = b0
	goto H
at:
	gA = 653
	goto ae
bK:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto bU
	}
	iB = m.G11
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, ej, iC)
	a = m.M
	if iD == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	ek = Fn1378(m, a6)
	a = m.M
	if ek == 0 {
		goto at
	}
	A = ek
	goto ap
bL:
	iH = m.Env.PyObject_GetAttr(m, A, el)
	a = m.M
	i = iH
	goto bM
bN:
	iL = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	k = iL
	goto bO
bP:
	er = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+52))
	et = *(*int32)(unsafe.Add(a, uint32(er)+56))
	if et == 0 {
		goto au
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu == 0 {
		goto au
	}
	iM = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, a1, d)
	a = m.M
	l = iM
av:
	if l != 0 {
		goto bV
	}
	cv = k
	cw = c
	cx = i
	cy = c
	cz = aI
	cA = f
	cB = d
	cC = e
	cD = 655
	goto G
au:
	if es == 0 {
		goto bW
	}
	iN = *(*int32)(unsafe.Add(a, uint32(es)+12))
	if iN != 0 {
		iO = Fn1528(m, a1, d)
		a = m.M
		l = iO
		goto av
	}
bW:
	iP = Fn1529(m, a1, d)
	a = m.M
	l = iP
	goto av
bV:
	iQ = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[30])))
	iR = *(*int32)(unsafe.Add(a, uint32(E)))
	ew = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if ew == 0 {
		goto bX
	}
	iS = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, c, ev)
	a = m.M
	n = iS
bY:
	ex = 656
	if n == 0 {
		goto K
	}
	iU = m.G31
	if n == iU {
		goto aw
	}
	iV = m.G30
	if n == iV {
		goto aw
	}
	iW = m.G5
	if n != iW {
		goto bZ
	}
aw:
	iX = m.G31
	eA = base.B2i32(n == iX)
b0:
	eB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eB {
		goto ax
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eC
	if eC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	if eA == 0 {
		goto b1
	}
	iY = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[30])))
	iZ = *(*int32)(unsafe.Add(a, uint32(E)))
	eE = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eE == 0 {
		goto b2
	}
	i0 = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, c, eD)
	a = m.M
	h = i0
b3:
	if h == 0 {
		goto K
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(i2)+87)))
	if i3&16 == 0 {
		goto b4
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b3 == 1 {
		goto b5
	}
	b4 = 0
	if b3 < b4 {
		cf = b4
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	i4 = m.G1
	i5 = m.G25
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_Format(m, i6, i4+69589, b)
	a = m.M
	cf = b4
ay:
	gm = 0
	gn = h
	gp = cf
b6:
	aP = 0
	ap = k
	aq = gm
	ar = c
	as = gn
	at = i
	au = c
	av = gp
	F = f
	aw = d
	ax = e
	ay = ex
	az = aP
	aA = aP
	aB = aP
	aC = aP
	aD = aP
	aE = l
	goto b
bX:
	iT = m.Env.PyObject_GetAttr(m, c, ev)
	a = m.M
	n = iT
	goto bY
K:
	S = 0
	ap = k
	aq = S
	ar = c
	as = S
	at = i
	au = c
	av = aI
	F = f
	aw = d
	ax = e
	ay = ex
	az = S
	aA = S
	aB = S
	aC = S
	aD = S
	aE = l
	goto b
bZ:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ey <= ez {
		eA = ez
		goto b0
	}
	gm = ey
	gn = n
	gp = 0
	goto b6
L:
	jl = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[31])))
	jm = *(*int32)(unsafe.Add(a, uint32(E)))
	eN = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if eN == 0 {
		goto b7
	}
	jn = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, c, eM)
	a = m.M
	o = jn
b8:
	eO = 658
	if o == 0 {
		f6 = eO
		goto az
	}
	jp = m.G31
	if o == jp {
		goto aA
	}
	jq = m.G30
	if o == jq {
		goto aA
	}
	jr = m.G5
	if o != jr {
		goto b9
	}
aA:
	js = m.G31
	eR = base.B2i32(o == js)
ca:
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eS {
		goto aB
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eT
	if eT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	if eR == 0 {
		goto cb
	}
	eU = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[22])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[23])))
	ju = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, jt, b7, ju)
	a = m.M
	if aM == 0 {
		goto cc
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eV {
		C = aM
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eV + 1
	C = aM
aC:
	jy = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[24])))
	jz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if eZ == 0 {
		goto cd
	}
	jA = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, C, eY)
	a = m.M
	s = jA
ce:
	b8 = 657
	if s != 0 {
		goto cf
	}
	e0 = 0
	gb = e0
	gc = b8
	gd = e0
	ge = C
cg:
	gf = gb
	gg = aI
	gh = gc
	gi = gd
	gj = ge
	gk = 0
ch:
	gl = 0
	ap = k
	aq = gf
	ar = c
	as = gl
	at = i
	au = c
	av = gg
	F = f
	aw = d
	ax = e
	ay = gh
	az = gi
	aA = gj
	aB = gk
	aC = gl
	aD = B
	aE = l
	goto b
b1:
	ji = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[32])))
	eL = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eL {
		B = b6
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eL + 1
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[32])))
	B = jk
	goto L
b2:
	i1 = m.Env.PyObject_GetAttr(m, c, eD)
	a = m.M
	h = i1
	goto b3
d:
	eI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eI {
		goto aD
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eJ
	if eJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	eK = m.Env.PyLong_FromLong(m, aK)
	a = m.M
	if eK == 0 {
		goto K
	}
	B = eK
	goto L
ci:
	jg = *(*int32)(unsafe.Add(a, uint32(h)+28))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(jg))))
	aK = jh
	goto d
M:
	if a8 == -1 {
		cf = aI
		goto ay
	}
	aK = a8
	goto d
b4:
	jf = Fn1582(m, h)
	a = m.M
	a8 = jf
	goto M
b5:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b5 = aJ & 32
	switch int32(uint32(aJ)>>2)&7 + -1 {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
	}
	if b5 == 0 {
		goto cl
	}
	if aJ&64 != 0 {
		goto cm
	}
	eH = 28
cn:
	jc = *(*int32)(unsafe.Add(a, uint32(h+eH)))
	a8 = jc
	goto M
ck:
	if b5 == 0 {
		goto co
	}
	if aJ&64 != 0 {
		goto cp
	}
	eG = 28
cq:
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(h+eG))))
	aK = i9
	goto d
cj:
	if b5 == 0 {
		goto ci
	}
	if aJ&64 != 0 {
		goto cr
	}
	eF = 28
cs:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+eF))))
	aK = i8
	goto d
cr:
	eF = 20
	goto cs
co:
	ja = *(*int32)(unsafe.Add(a, uint32(h)+28))
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(ja))))
	aK = jb
	goto d
cp:
	eG = 20
	goto cq
cl:
	jd = *(*int32)(unsafe.Add(a, uint32(h)+28))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	a8 = je
	goto M
cm:
	eH = 20
	goto cn
b7:
	jo = m.Env.PyObject_GetAttr(m, c, eM)
	a = m.M
	o = jo
	goto b8
aE:
	gb = f8
	gc = f9
	gd = ga
	ge = 0
	goto cg
az:
	f7 = 0
	f8 = f7
	f9 = f6
	ga = f7
	goto aE
b9:
	eP = 0
	eQ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eP <= eQ {
		eR = eQ
		goto ca
	}
	aL = 0
	ap = k
	aq = eP
	ar = c
	as = aL
	at = i
	au = c
	av = aL
	F = f
	aw = d
	ax = e
	ay = eO
	az = aL
	aA = aL
	aB = aL
	aC = o
	aD = B
	aE = l
	goto b
aF:
	f6 = 657
	goto az
N:
	jJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jK = m.G43
	if jJ == jK {
		goto ct
	}
	Q = 0
	al = i
	fw = b + 80 | 4
	fx = -2147483648
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	jL = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[33])))
	if R == 0 {
		fN = k
		fO = Q
		fP = P
		fQ = al
		fR = B
		fS = l
		goto cv
	}
	fy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fy {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fy + 1
cw:
	D = m.Env.PyObject_Vectorcall(m, al, fw, fx, R)
	a = m.M
	if Q == 0 {
		goto O
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fz {
		goto O
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fA
	if fA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	fB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fB {
		goto aG
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fC
	if fC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aG:
	fD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fD {
		goto aH
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fE
	if fE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	fF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fF {
		goto aI
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fG
	if fG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	fH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fH {
		goto aJ
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fI
	if fI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	fJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fJ {
		goto aK
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fK
	if fK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aK:
	fL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fL {
		goto aL
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fM
	if fM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	if D != 0 {
		goto cx
	}
	am = 0
	fN = am
	fO = am
	fP = am
	fQ = am
	fR = am
	fS = am
cv:
	aN = 0
	ap = fN
	aq = fO
	ar = c
	as = fP
	at = fQ
	au = c
	av = aN
	F = f
	aw = d
	ax = e
	ay = 653
	az = aN
	aA = aN
	aB = aN
	aC = aN
	aD = fR
	aE = fS
	goto b
cb:
	fp = m.G5
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < fq {
		P = fp
		goto N
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = fq + 1
	P = fr
	goto N
cc:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto cy
	}
	jv = m.G11
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, eW, jw)
	a = m.M
	if jx == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	eX = Fn1378(m, b7)
	a = m.M
	if eX == 0 {
		goto aF
	}
	C = eX
	goto aC
cd:
	jB = m.Env.PyObject_GetAttr(m, C, eY)
	a = m.M
	s = jB
	goto ce
cf:
	e1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e1 {
		goto aM
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e2
	if e2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	jC = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[31])))
	jD = *(*int32)(unsafe.Add(a, uint32(E)))
	e4 = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if e4 == 0 {
		goto cz
	}
	jE = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, e3)
	a = m.M
	L = jE
cA:
	if L != 0 {
		goto cB
	}
	f8 = 0
	f9 = b8
	ga = s
	goto aE
cz:
	jF = m.Env.PyObject_GetAttr(m, c, e3)
	a = m.M
	L = jF
	goto cA
cB:
	jG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jH = m.G43
	if jG == jH {
		goto cC
	}
	e9 = -2147483648
	fa = bP
	ak = s
	N = 0
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	jI = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[25])))
	if O == 0 {
		fl = ak
		fm = L
		fn = N
		goto cE
	}
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fb {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = fb + 1
cF:
	fc = m.Env.PyObject_Vectorcall(m, ak, fa, e9, O)
	a = m.M
	if N == 0 {
		goto P
	}
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto P
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	ff = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aN:
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fh {
		goto aO
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	if fi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	fj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fj {
		goto aP
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fk
	if fk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	if fc != 0 {
		P = fc
		goto N
	}
	cb = 0
	fl = cb
	fm = cb
	fn = cb
cE:
	fo = 0
	gf = fo
	gg = fo
	gh = b8
	gi = fl
	gj = fm
	gk = fn
	goto ch
cC:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < e5 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = e5 + 1
cG:
	e6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e6 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = e6 + 1
cH:
	e7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e7 {
		goto aQ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aQ:
	e9 = 1
	fa = b + 80
	ak = b9
	N = ca
	goto cD
ct:
	cc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fs {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fs + 1
cI:
	ft = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ft {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ft + 1
cJ:
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fu {
		goto aR
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fv
	if fv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aR:
	Q = cd
	al = cc
	fw = b + 80
	fx = 1
	goto cu
cx:
	if e == 0 {
		goto Q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto Q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	fV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fV <= a9 {
		goto aS
	}
	if a9 <= fV>>1 {
		goto aS
	}
	fW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fW {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fW + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a9 + 1
	jM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(jM+a9<<2))) = D
cL:
	fX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = m.G36
	jP = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[34])))
	if fX != jO {
		goto cM
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce&1 == 0 {
		goto cN
	}
	fY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fY {
		aO = an
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fY + 1
	aO = an
aT:
	f4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if f4 <= 1073741823 {
		goto cO
	}
	T = aO
	U = D
	goto c
aU:
	cg = c
	ch = c
	ci = 0
	cj = f
	ck = d
	cl = D
	cm = f3
	goto I
aS:
	jN = m.Env.PyList_Append(m, g, D)
	a = m.M
	if jN != -1 {
		goto cL
	}
	f3 = 661
	goto aU
e:
	if ao != 0 {
		aO = ao
		goto aT
	}
	f3 = 662
	goto aU
cP:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fZ != 0 {
		goto cQ
	}
	f2 = f1
cR:
	jY = m.Env.PyLong_FromLong(m, f2+1)
	a = m.M
	ao = jY
	goto e
cM:
	jV = m.G35
	if fX != jV {
		goto cS
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	jW = m.Env.PyFloat_FromDouble(m, base.F64_add(j5, float64(1)))
	a = m.M
	ao = jW
	goto e
cN:
	fZ = ce & 2
	f0 = int32(uint32(ce) >> 3)
	if f0 == 1 {
		goto cP
	}
	if f0 != 2 {
		goto cT
	}
	j3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	j4 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	hF = j3<<30 | j4
	if fZ != 0 {
		goto cU
	}
	hG = hF
cV:
	jQ = m.Env.PyLong_FromLongLong(m, hG+1)
	a = m.M
	ao = jQ
	goto e
cT:
	jR = m.G36
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+48))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	ao = jU
	goto e
cU:
	hG = 0 - hF
	goto cV
cS:
	jX = m.Env.PyNumber_InPlaceAdd(m, d, an)
	a = m.M
	ao = jX
	goto e
cQ:
	f2 = 0 - f1
	goto cR
cO:
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f5
	if f5 != 0 {
		T = aO
		U = D
		goto c
	}
	gs = d
	gt = aO
	gu = D
	goto an
}
func Fn6419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, bD, fr, aW, aX, bE, aY, bF, fs, bG, ft, bH, fu, bI, fv int32
	var bJ, aZ, fw, au, fx, fy, fz, av, bK, bL, aw, bM, a0, a1, bN, fA int32
	var bO, fB, bP, ax, d, a2, fC, bQ, fD, bR, fE, J, fF, bS, bT, bU int32
	var fG, fH, fI, ay, bV, bW, bX, fJ, q, fK, bY, bZ, A, fL, b0, b1 int32
	var b2, e, fM, b3, b4, B, b5, b6, b7, az, fN, C, b8, fO, aA, a3 int32
	var b9, ca, cb, cc, Z, K, cd, ce, cf, aa, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, a4, ab, fP, a5, D, fQ, cp, a6, cq, a7, cr, fR, aB int32
	var g, h, fS, cs, fT, ct, fU, fV, f, cu, fW, a8, fX, ac, cv, cw int32
	var fY, fZ, f0, a9, f1, f2, ba, cx, cy, f3, f4, ad, bb, cz, cA, cB int32
	var cC, f5, bc, f6, ae, cD, cE, f7, f8, f9, bd, af, cF, cG, cH, cI int32
	var cJ, ga, cK, gb, cL, gc, cM, cN, cO, cP, gd, be, ge, ag, cQ, cR int32
	var gf, gg, gh, bf, gi, r, cS, gj, bg, gk, ah, cT, cU, gl, gm, gn int32
	var bh, ai, cV, cW, cX, cY, cZ, c0, gp, aC, gq, c1, gr, gs, aD, gt int32
	var c2, gu, gv, j, c3, c4, gw, gx, aj, c5, bi, c6, c7, c8, c9, da int32
	var db, gy, dc, gz, dd, gA, gB, k, bj, de, gC, bk, gD, ak, df, dg int32
	var gE, gF, gG, bl, al, dh, di, dj, dk, gH, bm, gI, am, dl, dm, gJ int32
	var gK, gL, bn, dn, do, an, dp, dq, dr, ds, dt, gM, du, gN, dv, gO int32
	var dw, dx, gP, bo, gQ, ao, dy, dz, gR, gS, gT, bp, gU, E, bq, dA int32
	var gV, br, gW, ap, dB, dC, gX, gY, gZ, bs, L, dD, dE, dF, dG, dH int32
	var g0, dI, g1, dJ, g2, g3, aE, aF, dK, dL, dM, aG, dN, dO, dP, dQ int32
	var dR, dS, g4, dT, g5, dU, g6, g7, g8, u, g9, ha, N, aq, dV, dW int32
	var bt, bu, dX, dY, F, ar, aH, aI, dZ, O, d0, d1, d2, d3, d4, hb int32
	var hc, d5, hd, he, hf, hg, P, d6, d7, d8, d9, v, hh, hi, Q, R int32
	var ea, eb, bv, bw, ec, ed, w, G, aJ, aK, ee, S, ef, eg, eh, ei int32
	var ej, ek, el, em, en, x, hj, hk, T, U, eo, ep, bx, by, eq, er int32
	var y, H, aL, aM, es, V, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var bz, bA, bB, l, n, eD, eE, c, aN, eF, eG, i, aO, eH, eI, as int32
	var eJ, W, X, s, Y, hl, eK, hm, hn, ho, eL, hp, hq, hr, hs, o int32
	var eM, eN, eO, eP, ht, hu, hv, hw, hx, bC, eQ, eR, hy, aP, I, eS int32
	var aQ, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, aR, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, p, aS, ff, fg, z, aT, fh, fi int32
	var fj, fk, fl, t, aU, fm, fn, aV, fo, fp, at int32
	var hz int64
	_, _, _ = fz, fF, fI
	fq = m.G0
	b = fq - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bD = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fr
	hz = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hz
	if l3 == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto k
	}
	if aW == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 40985
	fF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aO
	}
	bS = J + 5792
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	if l2 < 1 {
		goto aQ
	}
	bT = 2
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	if l2 < 1 {
		goto aS
	}
	bU = J + 24710
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	fG = m.G10
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, J+98279, b)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	bX = m.G1
	Fn6214(m, bX+40953, 461, bX+2050)
	a = m.M
	at = 0
g:
	m.G0 = b + 96
	return at
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if q != 0 {
		goto aU
	}
	z = 0
h:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT == 0 {
		goto m
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fh {
		goto m
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fi
	if fi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fj {
		goto n
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fk
	if fk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	fl = m.G1
	Fn6214(m, fl+40953, 479, fl+2050)
	a = m.M
	t = 0
e:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aU == 0 {
		goto o
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fm {
		goto o
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fn
	if fn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aV == 0 {
		at = t
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fo {
		at = t
		goto g
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fp
	if fp != 0 {
		at = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	at = t
	goto g
aV:
	fJ = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	q = fJ
	goto O
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	fC = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[37])))
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if bR == a2 {
		goto aV
	}
	fE = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	q = fE
	goto O
L:
	switch l2 + -1 {
	case 0:
		a0 = 0
		goto P
	case 1:
		goto aW
	default:
		goto aN
	}
k:
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bK {
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bL
	if bL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto f
M:
	fs = m.G1
	bG = 0
	ft = Fn6335(m, l3, l1+l2<<2, b+72, b+64, l2, aW, fs+40985, bG)
	a = m.M
	if ft < bG {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bH != 0 {
		aZ = bH
		goto aX
	}
	fu = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < bI {
		goto aY
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = bI + 1
aY:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	aZ = bJ
aX:
	if l2 != 0 {
		ax = aZ
		goto i
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fw != 0 {
		ax = aZ
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 40985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 98896
	fx = m.G10
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, au+98279, b+32)
	a = m.M
	goto k
N:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bF {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	goto M
aM:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bE {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bE + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	goto N
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bN {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bN + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	if a0 != 0 {
		ax = a0
		goto i
	}
	fA = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < bO {
		goto a2
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = bO + 1
a2:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	ax = bP
	goto i
aW:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bM {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bM + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	a0 = aw
	goto P
aO:
	bS = J + 6863
	goto aP
aQ:
	bT = 1
	goto aR
aS:
	bU = J + 98896
	goto aT
aU:
	fK = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[38])))
	A = m.Env.X_PyType_Lookup(m, bY, bZ)
	a = m.M
	if A == 0 {
		goto a4
	}
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fL)+136))
	if b0 != 0 {
		goto a5
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		e = A
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b1 + 1
	e = A
Q:
	fM = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[39])))
	B = m.Env.X_PyType_Lookup(m, b3, b4)
	a = m.M
	if B == 0 {
		goto a6
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	if b6 != 0 {
		goto a7
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b7 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b7 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = B
	b8 = b5
a9:
	fO = m.G43
	if b8 == fO {
		goto ba
	}
	Z = C
	K = 0
	cd = b + 76
	ce = -2147483648
bb:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	aa = Fn6204(m, Z, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	if K == cf {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		goto R
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ck
	if aa == ck {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	a4 = b + 76
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	a5 = fP
bc:
	D = *(*int32)(unsafe.Add(a, uint32(a5)))
	if D == 0 {
		goto bd
	}
	fQ = m.G5
	if D != fQ {
		goto be
	}
bd:
	cp = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if cp != 0 {
		a5 = cp
		goto bc
	}
	a6 = 0
	aB = a6
	g = a6
	h = a6
bf:
	fS = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[40])))
	fT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if ct == 0 {
		goto bg
	}
	fU = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	f = fU
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	if f != 0 {
		goto bi
	}
	c = 480
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aN == 0 {
		i = c
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eF {
		i = c
		goto b
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eG
	if eG != 0 {
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	i = c
b:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aO == 0 {
		as = i
		goto j
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eH {
		as = i
		goto j
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eI
	if eI != 0 {
		as = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	as = i
j:
	eJ = m.G1
	Fn6214(m, eJ+40953, as, eJ+2050)
	a = m.M
	Fn6345(m, ab, b+92, b+88, b+84)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	Y = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if Y == 0 {
		I = s
		goto r
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hl)+64))
	if eK != 0 {
		goto bj
	}
	hm = m.Env.PyObject_Call(m, e, Y, int32(0))
	a = m.M
	o = hm
U:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eM {
		goto V
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	if eN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	eO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eO {
		goto W
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eP
	if eP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	if o == 0 {
		I = s
		goto r
	}
	ht = m.G31
	if o == ht {
		goto X
	}
	hu = m.G30
	if o == hu {
		goto X
	}
	hv = m.G5
	if o != hv {
		goto bk
	}
X:
	hw = m.G31
	bC = base.B2i32(o == hw)
bl:
	eQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eQ {
		goto Y
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eR
	if eR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if bC < 0 {
		I = s
		goto r
	}
	if bC != 0 {
		goto bm
	}
	hy = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, hy, W, X, s)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	I = aP
r:
	eS = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = aB
	if aQ == 0 {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eT {
		goto s
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eU
	if eU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eV {
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eW
	if eW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if h == 0 {
		p = I
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eX {
		p = I
		goto d
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eY
	if eY != 0 {
		p = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = I
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS == 0 {
		z = p
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ff {
		z = p
		goto h
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fg
	if fg != 0 {
		z = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	z = p
	goto h
c:
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eD {
		c = n
		goto a
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eE
	if eE != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = n
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	l = bz
	n = bB
	goto c
Z:
	hj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hk = m.G43
	if hj == hk {
		goto bn
	}
	y = 0
	H = x
	aL = -2147483648
	aM = a4
v:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	V = Fn6204(m, H, aM, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	if y == es {
		goto w
	}
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < et {
		goto w
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eu
	if eu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ev {
		goto aa
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ew
	if ew != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aa:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ex
	if V == ex {
		goto bo
	}
	ey = 0
	Fn6248(m, V, ey, ey)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ez {
		goto ab
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eA
	if eA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c = 481
	goto a
ac:
	hh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hi = m.G43
	if hh == hi {
		goto bp
	}
	w = 0
	G = v
	aJ = -2147483648
	aK = a4
x:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	S = Fn6204(m, G, aK, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	if w == ee {
		goto y
	}
	ef = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ef {
		goto y
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eg
	if eg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eh {
		goto ad
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ei
	if ei != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ej
	ek = 488
	if S == ej {
		c = ek
		goto a
	}
	el = 0
	Fn6248(m, S, el, el)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < em {
		goto ae
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = en
	if en != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c = ek
	goto a
z:
	p = 0
	goto d
af:
	bb = 480
	cz = Fn6361(m, f, ad)
	a = m.M
	if cz < 0 {
		l = f
		n = bb
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	if cz != 0 {
		goto bq
	}
	cC = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[41])))
	bc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[42])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bc, f6)
	a = m.M
	if ae == 0 {
		goto br
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cD {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cD + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	af = ae
bt:
	cF = Fn6361(m, f, af)
	a = m.M
	if cF < 0 {
		l = f
		n = bb
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		goto ai
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if cF != 0 {
		goto aj
	}
	ga = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[40])))
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if cL == 0 {
		goto bu
	}
	gc = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, d, cK)
	a = m.M
	r = gc
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if r != 0 {
		goto bw
	}
	c = 482
	goto a
a4:
	f3 = m.G4
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetObject(m, f4, bZ)
	a = m.M
	goto z
a5:
	b2 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, A, q, bY)
	a = m.M
	if b2 == 0 {
		goto z
	}
	e = b2
	goto Q
q:
	ba = 0
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		p = ba
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		p = ba
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = ba
	goto d
a6:
	f1 = m.G4
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.Env.PyErr_SetObject(m, f2, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto q
a7:
	az = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, B, q, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	if az == 0 {
		goto q
	}
	fN = *(*int32)(unsafe.Add(a, uint32(az)+4))
	C = az
	b8 = fN
	goto a9
ba:
	aA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b9 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b9 + 1
bx:
	ca = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ca {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ca + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cb {
		goto ak
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cc
	if cc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	Z = aA
	K = a3
	cd = b + 72
	ce = 1
	goto bb
be:
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cq + 1
bz:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cr {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cr + 1
bA:
	fR = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	aB = D
	g = a7
	h = fR
	goto bf
bg:
	fV = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	f = fV
	goto bh
bi:
	cu = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[41])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[43])))
	fX = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fW, a8, fX)
	a = m.M
	if ac == 0 {
		goto bB
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = ac
	goto af
bB:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto al
	}
	fY = m.G11
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cw, fZ)
	a = m.M
	if f0 != 0 {
		goto bD
	}
	bz = f
	bA = b + 88
	bB = 480
	goto u
al:
	a9 = Fn6217(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	if a9 != 0 {
		ad = a9
		goto af
	}
	l = f
	n = 480
	goto c
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bu:
	gi = m.Env.PyObject_GetAttr(m, d, cK)
	a = m.M
	r = gi
	goto bv
aj:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cO
	cP = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[41])))
	be = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[44])))
	ge = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gd, be, ge)
	a = m.M
	if ag == cO {
		goto bE
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	x = ag
	goto Z
bq:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto am
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto aj
br:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto an
	}
	f7 = m.G11
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cE, f8)
	a = m.M
	if f9 != 0 {
		goto bG
	}
	bz = f
	bA = b + 88
	bB = 480
	goto u
an:
	bd = Fn6217(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	if bd == 0 {
		l = f
		n = bb
		goto c
	}
	af = bd
	goto bt
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bE:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto ao
	}
	gf = m.G11
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, cR, gg)
	a = m.M
	if gh != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c = 481
	goto a
ao:
	bf = Fn6217(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	if bf != 0 {
		x = bf
		goto Z
	}
	c = 481
	goto a
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bw:
	cS = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[41])))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[45])))
	gk = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bg, gk)
	a = m.M
	if ah == 0 {
		goto bI
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cT + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	ai = ah
bK:
	cV = Fn6361(m, r, ai)
	a = m.M
	if 0 <= cV {
		goto bL
	}
	l = r
	n = 482
	goto c
bI:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto ap
	}
	gl = m.G11
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cU, gm)
	a = m.M
	if gn != 0 {
		goto bM
	}
	bz = r
	bA = b + 84
	bB = 482
	goto u
ap:
	bh = Fn6217(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	if bh != 0 {
		ai = bh
		goto bK
	}
	l = r
	n = 482
	goto c
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bL:
	cW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cW {
		goto aq
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cX
	if cX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		goto ar
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ar:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c0
	gp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cV == c0 {
		goto bN
	}
	gq = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[46])))
	if aC == 0 {
		goto bO
	}
	gr = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, c1)
	a = m.M
	aD = gr
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	if aD == 0 {
		goto bQ
	}
	aF = aD
	dK = b + 84
bR:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aB
	if aG == dL {
		goto A
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dN {
		goto A
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dO
	if dO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dP {
		goto B
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dR {
		goto C
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dS
	if dS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	g4 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[47])))
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(g5)+64))
	if dU != 0 {
		goto bS
	}
	g6 = m.Env.PyObject_Call(m, e, dT, int32(0))
	a = m.M
	P = g6
as:
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	if P == 0 {
		goto z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		t = aF
		goto e
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		t = aF
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	t = aF
	goto e
bS:
	hb = m.G1
	hc = m.Env.Py_EnterRecursiveCall(m, hb+15237)
	a = m.M
	if hc != 0 {
		goto au
	}
	d5 = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, e, dT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d5 != 0 {
		P = d5
		goto as
	}
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd != 0 {
		goto au
	}
	he = m.G1
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetString(m, hg, he+46857)
	a = m.M
au:
	P = 0
	goto as
bT:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[48])))
	u = Fn6203(m, g8)
	a = m.M
	if u != 0 {
		goto bU
	}
	as = 492
	goto j
bV:
	c = 490
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	bq = 489
	if E == 0 {
		c = bq
		goto a
	}
	dA = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[41])))
	br = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[45])))
	gW = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gV, br, gW)
	a = m.M
	if ap == 0 {
		goto bW
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dB {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dB + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	L = ap
bY:
	dD = Fn6361(m, E, L)
	a = m.M
	if 0 <= dD {
		goto bZ
	}
	l = L
	n = 489
	goto c
b0:
	gU = m.Env.PyObject_GetAttr(m, d, du)
	a = m.M
	E = gU
	goto av
aw:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	dx = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[41])))
	bo = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[44])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bo, gQ)
	a = m.M
	if ao == dw {
		goto b1
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dy {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dy + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	v = ao
	goto ac
ax:
	dp = Fn6361(m, k, an)
	a = m.M
	if dp < 0 {
		c = bj
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto ay
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto az
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if dp != 0 {
		goto aw
	}
	gM = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[40])))
	gN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if dv == 0 {
		goto b0
	}
	gO = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, d, du)
	a = m.M
	E = gO
	goto av
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	i = 487
	goto b
aB:
	dh = Fn6361(m, k, al)
	a = m.M
	if dh < 0 {
		c = bj
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < di {
		goto aC
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	if dj != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aC:
	if dh != 0 {
		goto b3
	}
	dk = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[41])))
	bm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[42])))
	gI = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gH, bm, gI)
	a = m.M
	if am == 0 {
		goto b4
	}
	dl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dl {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dl + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = am
	goto ax
bQ:
	c = 483
	goto a
bN:
	gt = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[37])))
	if aC == 0 {
		goto b6
	}
	gu = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, c2)
	a = m.M
	j = gu
b7:
	c3 = 485
	if j == 0 {
		i = c3
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c4 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	aj = m.Env.PyObject_VectorcallMethod(m, gx, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c5 < 1073741824 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
D:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c9
	if aj == c9 {
		i = c3
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto aD
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aD:
	gy = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[40])))
	gz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dd == 0 {
		goto ca
	}
	gA = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, d, dc)
	a = m.M
	k = gA
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	bj = 487
	if k == 0 {
		c = bj
		goto a
	}
	de = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[41])))
	bk = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[43])))
	gD = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bk, gD)
	a = m.M
	if ak == 0 {
		goto cc
	}
	df = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < df {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = df + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	al = ak
	goto aB
bO:
	gs = m.Env.PyObject_GetAttr(m, d, c1)
	a = m.M
	aD = gs
	goto bP
b6:
	gv = m.Env.PyObject_GetAttr(m, d, c2)
	a = m.M
	j = gv
	goto b7
b9:
	bi = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c7 = bi
cf:
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto D
ce:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6
	goto cf
ca:
	gB = m.Env.PyObject_GetAttr(m, d, dc)
	a = m.M
	k = gB
	goto cb
cc:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto cg
	}
	gE = m.G11
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dg, gF)
	a = m.M
	if gG == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	bl = Fn6217(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	if bl != 0 {
		al = bl
		goto aB
	}
	i = 487
	goto b
b3:
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		goto aE
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto aw
b4:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto ch
	}
	gJ = m.G11
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, dm, gK)
	a = m.M
	if gL == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	bn = Fn6217(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	if bn != 0 {
		an = bn
		goto ax
	}
	i = 487
	goto b
b1:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto aF
	}
	gR = m.G11
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dz, gS)
	a = m.M
	if gT != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c = 488
	goto a
aF:
	bp = Fn6217(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	if bp != 0 {
		v = bp
		goto ac
	}
	c = 488
	goto a
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bW:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto aG
	}
	gX = m.G11
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, dC, gY)
	a = m.M
	if gZ != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c = bq
	goto a
aG:
	bs = Fn6217(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	if bs == 0 {
		c = bq
		goto a
	}
	L = bs
	goto bY
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bZ:
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dE {
		goto aH
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dF
	if dF != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto aI
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aI:
	if dD == 0 {
		goto bT
	}
	g0 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[46])))
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dJ == 0 {
		goto ck
	}
	g2 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, d, dI)
	a = m.M
	aE = g2
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	if aE == 0 {
		goto bV
	}
	aF = aE
	dK = b + 92
	goto bR
ck:
	g3 = m.Env.PyObject_GetAttr(m, d, dI)
	a = m.M
	aE = g3
	goto cl
bU:
	g9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ha = m.G43
	if g9 == ha {
		goto cm
	}
	F = u
	ar = 0
	aH = -2147483648
	aI = a4
E:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	O = Fn6204(m, F, aI, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	Fn6185(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d0 {
		goto aJ
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d1
	if d1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if O != 0 {
		goto cn
	}
	i = 492
	goto b
cm:
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dV {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dV + 1
co:
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dW + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	bt = 1
	bu = b + 72
	dX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dX {
		F = N
		ar = aq
		aH = bt
		aI = bu
		goto E
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dY
	if dY != 0 {
		F = N
		ar = aq
		aH = bt
		aI = bu
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	F = N
	ar = aq
	aH = bt
	aI = bu
	goto E
cn:
	d2 = 0
	Fn6248(m, O, d2, d2)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d3 {
		goto aK
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d4
	if d4 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c = 492
	goto a
bp:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ea {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ea + 1
cq:
	eb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eb {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eb + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	bv = 1
	bw = b + 72
	ec = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ec {
		w = Q
		G = R
		aJ = bv
		aK = bw
		goto x
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ed
	if ed != 0 {
		w = Q
		G = R
		aJ = bv
		aK = bw
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = Q
	G = R
	aJ = bv
	aK = bw
	goto x
bn:
	T = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eo {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = eo + 1
cs:
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ep {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ep + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	bx = 1
	by = b + 72
	eq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eq {
		y = T
		H = U
		aL = bx
		aM = by
		goto v
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = er
	if er != 0 {
		y = T
		H = U
		aL = bx
		aM = by
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	y = T
	H = U
	aL = bx
	aM = by
	goto v
bo:
	eB = 481
	eC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eC == 0 {
		c = eB
		goto a
	}
	l = eC
	n = eB
	goto c
bm:
	if W == 0 {
		goto F
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eZ {
		goto F
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e0
	if e0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	if X == 0 {
		goto G
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e1 {
		goto G
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e2
	if e2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e3 {
		goto H
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e4
	if e4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = aB
	if aR == 0 {
		goto I
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e6 {
		goto I
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e7
	if e7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
I:
	if g == 0 {
		goto J
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e8 {
		goto J
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e9
	if e9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if h == 0 {
		goto K
	}
	fa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fa {
		goto K
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fb
	if fb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	fc = m.G5
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < fd {
		t = fc
		goto e
	}
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(fe))) = fd + 1
	t = fe
	goto e
bj:
	hn = m.G1
	ho = m.Env.Py_EnterRecursiveCall(m, hn+15237)
	a = m.M
	if ho != 0 {
		goto aL
	}
	eL = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, e, Y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eL != 0 {
		o = eL
		goto U
	}
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp != 0 {
		goto aL
	}
	hq = m.G1
	hr = m.G12
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.Env.PyErr_SetString(m, hs, hq+46857)
	a = m.M
aL:
	o = 0
	goto U
bk:
	hx = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bC = hx
	goto bl
}
func Fn7394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, fw, b, bP, aD, bQ, a1, bR, a2, bS, a3, bT, fx, fy, a4, bU int32
	var a5, bV, a6, bW, aE, fz, fA, fB, fC, fD, bX, bY, a7, a8, fE, a9 int32
	var ba, O, P, fF, fG, fH, fI, bZ, j, bb, b0, bc, bd, be, fJ, fK int32
	var b1, b2, fL, bf, aF, b3, c, fM, A, fN, b4, fO, Z, bg, b5, bh int32
	var b6, b7, b8, b9, aa, ca, bi, bj, bk, fP, fQ, bl, cb, fR, fS, fT int32
	var fU, bm, fV, fW, ab, cc, aG, cd, fX, k, fY, ce, fZ, bn, f0, cf int32
	var l, f1, f2, f3, f4, f5, aH, cg, ch, f6, ac, bo, ci, bp, cj, ck int32
	var cl, cm, ad, cn, bq, br, bs, f7, f8, bt, co, f9, ga, ae, gb, gc int32
	var af, cp, aI, cq, cr, gd, ge, gf, gg, ag, cs, ct, g, cu, cv, cw int32
	var gh, bu, gi, ah, cx, cy, gj, gk, gl, cz, n, gm, cA, gn, cB, gp int32
	var gq, o, cC, cD, gr, gs, bv, bw, cE, cF, cG, cH, cI, ai, Q, cJ int32
	var d, cK, cL, cM, cN, aj, gt, cO, gu, gv, bx, cP, gw, cQ, p, gx int32
	var gy, gz, gA, gB, aJ, cR, cS, gC, cT, gD, aK, by, cU, cV, cW, cX int32
	var cY, ak, cZ, bz, bA, bB, gE, gF, c0, c1, gG, bC, c2, gH, c3, q int32
	var gI, gJ, gK, gL, gM, aL, c4, c5, gN, gO, gP, gQ, gR, c6, gS, gT int32
	var gU, gV, gW, c7, gX, gY, gZ, g0, r, g1, g2, g3, g4, g5, aM, c8 int32
	var c9, bD, bE, w, g6, g7, f, da, db, dc, g8, bF, g9, al, dd, de int32
	var ha, hb, hc, df, s, hd, dg, he, dh, hf, hg, t, di, dj, dk, hh int32
	var hi, bG, bH, dl, dm, dn, do, dp, R, am, dq, B, dr, ds, dt, du int32
	var dv, u, hj, hk, hl, hm, hn, bI, dw, dx, dy, dz, dA, dB, dC, dD int32
	var ho, bJ, hp, an, dE, dF, hq, hr, hs, dG, C, dH, dI, dJ, ht, dK int32
	var aN, hu, hv, hw, dL, h, hx, hy, S, dM, D, dN, dO, hz, dP, aO int32
	var hA, hB, hC, dQ, x, dR, dS, dT, hD, hE, dU, hF, hG, dV, dW, dX int32
	var dY, dZ, ao, d0, d1, d2, d3, hH, hI, ap, d4, d5, d6, d7, d8, d9 int32
	var ea, hJ, bK, hK, aq, eb, ec, hL, hM, hN, ed, E, ee, ef, eg, hO int32
	var eh, aP, hP, hQ, hR, ei, i, hS, hT, T, ej, F, ek, el, hU, em int32
	var aQ, hV, hW, hX, en, y, eo, ep, eq, hY, hZ, er, h0, h1, es, et int32
	var eu, ev, ew, ar, ex, ey, ez, eA, h2, h3, as, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, h4, bL, h5, at, eK, eL, h6, h7, h8, eM, G, h9 int32
	var eN, eO, eP, ia, bM, ib, au, eQ, eR, ic, id, ie, eS, H, ig, eT int32
	var eU, eV, eW, eX, e, eY, U, I, V, W, eZ, e0, J, K, L, e1 int32
	var e2, av, aw, e3, e4, e5, ax, X, bN, e6, e7, e8, e9, fa, v, N int32
	var fb, fc, fd, z, fe, ff, aR, aS, fg, aT, ay, fh, fi, aU, fj, fk int32
	var aV, fl, fm, aW, fn, fo, az, aX, ih, ii, ij, aY, fp, fq, aZ, fr int32
	var fs, a0, ft, fu, fv, aA int32
	var ik, il int64
	var Y, im, in, aB, aC float64
	_, _ = fB, ij
	bO = 0
	fw = m.G0
	b = fw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bP = m.G1
	ik = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = il
	if l3 == bO {
		goto K
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto l
	}
	if aD == 0 {
		goto K
	}
	bQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto aR
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 42349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 24710
	fz = m.G10
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, aE+98279, b)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ == 0 {
		goto t
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fr {
		goto t
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fs
	if fs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a0 == 0 {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ft {
		goto u
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fu
	if fu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	fv = m.G1
	Fn7320(m, fv+42341, 178, fv+2004)
	a = m.M
	aA = 0
n:
	m.G0 = b + 96
	return aA
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aY == 0 {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fp {
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fq
	if fq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 42349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 24710
	ih = m.G10
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, aX+98279, b+32)
	a = m.M
	goto l
aU:
	az = P + 2
	goto i
aV:
	az = P + 3
	goto i
aW:
	az = l2 + a8
	goto i
o:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		bc = bb
		goto aX
	}
	b0 = bb + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	bc = b0
aX:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fK = m.G36
	if fJ != fK {
		goto aY
	}
	if bc <= 1073741823 {
		goto aZ
	}
	c = j
v:
	fM = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[52])))
	fN = m.G5
	if A == fN {
		goto N
	}
	if A == c {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = m.G36
	if b4 != fO {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z != bg {
		goto a1
	}
	aa = int32(uint32(Z) >> 3)
a2:
	if aa == 0 {
		goto w
	}
	if aa == 1 {
		goto a3
	}
	ca = aa<<2 + 8
	bi = aa
	bj = c + ca
	bk = A + ca
a4:
	fP = *(*int32)(unsafe.Add(a, uint32(bk)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = fP - fQ
	if uint32(bi) < 2 {
		ab = bl
		goto O
	}
	cb = -4
	if bl == 0 {
		bi = bi + -1
		bj = bj + cb
		bk = bk + cb
		goto a4
	}
	ab = bl
O:
	if ab == 0 {
		goto w
	}
	if Z&2 != 0 {
		goto a5
	}
	cc = ab
a6:
	aG = cc
x:
	cd = base.B2i32(aG < 1)
a7:
	if cd == 0 {
		goto j
	}
w:
	fX = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[53])))
	fY = m.G5
	if k == fY {
		goto P
	}
	if c == k {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = m.G35
	if ce != fZ {
		goto a8
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(bn) {
		goto a9
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if base.F64_le(Y, base.F64_convert_i32_s(f0*(1-bn&3))) != 0 {
		goto d
	}
j:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ge
	gf = m.G25
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	ag = Fn7319(m, gg, b+84, -2147483647)
	a = m.M
	if ag == cr {
		goto y
	}
	Fn7361(m, ag, 0)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cs {
		goto y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ct
	if ct != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	aR = c
	aS = 182
z:
	fg = m.G1
	Fn7320(m, fg+42341, aS, fg+2004)
	a = m.M
	aT = aR
	ay = 0
ba:
	fh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fh {
		goto Q
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fi
	if fi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU == 0 {
		goto A
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fj {
		goto A
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fk
	if fk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
A:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV == 0 {
		goto B
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fl {
		goto B
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fm
	if fm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aW == 0 {
		aA = ay
		goto n
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fn {
		aA = ay
		goto n
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fo
	if fo != 0 {
		aA = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aA = ay
	goto n
R:
	bX = 3
	bY = l2 & bX
	if bY == bX {
		ba = l2
		goto bb
	}
	a7 = b + 56 + l2<<2
	a8 = 0
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if fE == 0 {
		goto aW
	}
	a9 = a8 + 1
	if bY^a9 != 3 {
		a7 = a7 + 4
		a8 = a9
		goto bc
	}
	ba = l2 + a9
bb:
	if uint32(l2) < 3 {
		goto o
	}
	O = b + 56 + ba<<2
	P = ba
bd:
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	if fF == 0 {
		az = P
		goto i
	}
	fG = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fG != 0 {
		goto be
	}
	az = P + 1
	goto i
aR:
	fC = m.G1
	fD = Fn7360(m, l3, bQ, b+80, b+56, l2, aD, fC+42349)
	a = m.M
	if fD < 0 {
		goto l
	}
	goto R
K:
	if l2 != 3 {
		goto aT
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bU {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bU + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bV + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bW + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	goto o
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bT {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bT + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	fx = m.G1
	fy = Fn7360(m, l3, bQ, b+80, b+56, l2, aD, fx+42349)
	a = m.M
	if fy < 0 {
		goto l
	}
	if 2 < uint32(l2) {
		goto o
	}
	goto R
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bS + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	goto L
aS:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bR {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bR + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	goto M
be:
	fH = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if fH == 0 {
		goto aU
	}
	fI = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if fI == 0 {
		goto aV
	}
	bZ = P + 4
	if bZ != 3 {
		O = O + 16
		P = bZ
		goto bd
	}
	goto o
S:
	if 1073741823 < bf {
		c = aF
		goto v
	}
	b3 = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		c = aF
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = aF
	goto v
aY:
	b2 = m.Env.PyNumber_Long(m, j)
	a = m.M
	if b2 != 0 {
		goto bl
	}
	aR = j
	aS = 180
	goto z
aZ:
	b1 = bc + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	bf = b1
	aF = j
	goto S
bl:
	fL = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = fL
	aF = b2
	goto S
d:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g != 0 {
		goto bm
	}
	aR = c
	aS = 183
	goto z
C:
	aR = c
	aS = 181
	goto z
a3:
	fV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = fV - fW
	goto O
T:
	if 0 <= bm {
		cd = bm
		goto a7
	}
	goto C
N:
	fT = m.Env.PyObject_RichCompare(m, A, c, int32(1))
	a = m.M
	fU = Fn7377(m, fT)
	a = m.M
	bm = fU
	goto T
a0:
	fR = m.G35
	if b4 != fR {
		goto N
	}
	fS = Fn7395(m, A, c)
	a = m.M
	bm = fS
	goto T
a1:
	b5 = 3
	bh = Z & b5
	b6 = bg & b5
	if !(uint32(bh) <= uint32(b6)) {
		aG = -1
		goto x
	}
	if !(uint32(b6) <= uint32(bh)) {
		aG = 1
		goto x
	}
	b7 = 3
	b8 = int32(uint32(Z) >> (uint(b7) % 32))
	b9 = (b8 - int32(uint32(bg)>>(uint(b7)%32))) * (1 - bh)
	if b9 != 0 {
		aG = b9
		goto x
	}
	aa = b8
	goto a2
a5:
	cc = 0 - ab
	goto a6
U:
	if cq != 0 {
		goto d
	}
	goto j
p:
	cq = base.B2i32(aI < 1)
	goto U
D:
	if af == 0 {
		goto d
	}
	if ac&2 != 0 {
		goto bn
	}
	cp = af
bo:
	aI = cp
	goto p
bp:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	af = gb - gc
	goto D
q:
	if ae < 0 {
		goto C
	}
	cq = ae
	goto U
P:
	f9 = m.Env.PyObject_RichCompare(m, c, k, int32(1))
	a = m.M
	ga = Fn7377(m, f9)
	a = m.M
	ae = ga
	goto q
a8:
	f6 = m.G36
	if ce != f6 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ac != bo {
		goto bq
	}
	ad = int32(uint32(ac) >> 3)
br:
	if ad == 0 {
		goto d
	}
	if ad == 1 {
		goto bp
	}
	cn = ad<<2 + 8
	bq = ad
	br = k + cn
	bs = c + cn
bs:
	f7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	f8 = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = f7 - f8
	if uint32(bq) < 2 {
		af = bt
		goto D
	}
	co = -4
	if bt == 0 {
		bq = bq + -1
		br = br + co
		bs = bs + co
		goto bs
	}
	af = bt
	goto D
a9:
	if uint64(base.I64_reinterpret_f64(Y)<<1) < 18437736874454810624 {
		goto bt
	}
	if base.F64_le(Y, float64(0)) != 0 {
		goto d
	}
	goto j
bt:
	cf = bn & 3
	if base.F64_ge(Y, float64(0)) == 0 {
		goto bu
	}
	if 1 < uint32(cf) {
		goto j
	}
	if base.F64_lt(Y, float64(1.073741824e+09)) != 0 {
		goto d
	}
bv:
	l = m.Env.PyObject_RichCompare(m, c, k, int32(1))
	a = m.M
	if l == 0 {
		goto C
	}
	f1 = m.G31
	if l == f1 {
		goto V
	}
	f2 = m.G30
	if l == f2 {
		goto V
	}
	f3 = m.G5
	if l != f3 {
		goto bw
	}
V:
	f4 = m.G31
	aH = base.B2i32(l == f4)
bx:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		ae = aH
		goto q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		ae = aH
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ae = aH
	goto q
bu:
	if cf == 0 {
		goto d
	}
	if base.F64_gt(Y, float64(-1.073741824e+09)) != 0 {
		goto j
	}
	goto bv
bw:
	f5 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aH = f5
	goto bx
bq:
	ci = 3
	bp = ac & ci
	cj = bo & ci
	if !(uint32(bp) <= uint32(cj)) {
		aI = -1
		goto p
	}
	if !(uint32(cj) <= uint32(bp)) {
		aI = 1
		goto p
	}
	ck = 3
	cl = int32(uint32(ac) >> (uint(ck) % 32))
	cm = (cl - int32(uint32(bo)>>(uint(ck)%32))) * (1 - bp)
	if cm != 0 {
		aI = cm
		goto p
	}
	ad = cl
	goto br
bn:
	cp = 0 - af
	goto bo
bm:
	cu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cu + 1
by:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = be
	cv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cv {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cv + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bd
	cw = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[55])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[56])))
	gi = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bu, gi)
	a = m.M
	if ah == 0 {
		goto bA
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cx {
		n = ah
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx + 1
	n = ah
W:
	gm = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[57])))
	gn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cB == 0 {
		goto bB
	}
	gp = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, n, cA)
	a = m.M
	o = gp
bC:
	if o != 0 {
		goto bD
	}
	J = n
	K = 0
	L = 184
r:
	e1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e1 {
		av = K
		aw = L
		goto E
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e2
	if e2 != 0 {
		av = K
		aw = L
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	av = K
	aw = L
E:
	if av != 0 {
		e4 = av
		e5 = aw
		goto X
	}
	e3 = m.G1
	Fn7320(m, e3+42341, aw, e3+2004)
	a = m.M
	z = 0
e:
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	aT = c
	ay = z
	goto ba
f:
	fb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fb {
		goto Z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fc
	if fc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	fd = m.G1
	Fn7320(m, fd+42341, N, fd+2004)
	a = m.M
	z = 0
	goto e
s:
	v = d
	N = 184
	goto f
F:
	e6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e6 {
		goto aa
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e7
	if e7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aa:
	if X == 0 {
		goto G
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e8 {
		goto G
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e9
	if e9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	fa = m.G1
	Fn7320(m, fa+42341, bN, fa+2004)
	a = m.M
	z = 0
	goto e
X:
	ax = e4
	X = 0
	bN = e5
	goto F
k:
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eZ {
		goto ab
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e0
	if e0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	if U == 0 {
		av = V
		aw = W
		goto E
	}
	J = U
	K = V
	L = W
	goto r
a:
	eY = m.G1
	Fn7320(m, eY+42341, e, eY+2004)
	a = m.M
	z = 0
	goto e
bA:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto ac
	}
	gj = m.G11
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cy, gk)
	a = m.M
	if gl != 0 {
		goto bE
	}
	e = 184
	goto a
ac:
	cz = Fn7326(m, bu)
	a = m.M
	if cz != 0 {
		n = cz
		goto W
	}
	e = 184
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bB:
	gq = m.Env.PyObject_GetAttr(m, n, cA)
	a = m.M
	o = gq
	goto bC
bD:
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	gr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gs = m.G43
	if gr == gs {
		goto bF
	}
	cI = b + 84
	ai = o
	Q = 0
	cJ = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	d = Fn7319(m, ai, cI, cJ)
	a = m.M
	if Q == 0 {
		goto H
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	if d != 0 {
		goto bH
	}
	e = 184
	goto a
bF:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cE {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cE + 1
bI:
	cF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cF {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cF + 1
bJ:
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	cI = b + 80
	ai = bv
	Q = bw
	cJ = 2
	goto bG
bH:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gt = m.G35
	if aj != gt {
		goto bK
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gu = m.G35
	if cO != gu {
		goto bL
	}
	im = *(*float64)(unsafe.Add(a, uint32(d)+8))
	in = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(im, in) != 0 {
		goto c
	}
	f = 1
b:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if f == 0 {
		goto ah
	}
	dc = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[55])))
	bF = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[58])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bF, g9)
	a = m.M
	if al == 0 {
		goto bM
	}
	dd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dd {
		s = al
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dd + 1
	s = al
ai:
	hd = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[57])))
	he = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dh == 0 {
		goto bN
	}
	hf = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, s, dg)
	a = m.M
	t = hf
bO:
	if t != 0 {
		goto bP
	}
	di = 0
	U = di
	I = s
	V = di
	W = 185
	goto k
c:
	f = 0
	goto b
bQ:
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = base.B2i32(g6-g7 == 0)
	goto b
g:
	if w < 0 {
		goto s
	}
	f = w
	goto b
I:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	w = bD
	goto g
h:
	r = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if r == 0 {
		goto s
	}
	g1 = m.G31
	if r == g1 {
		goto aj
	}
	g2 = m.G30
	if r == g2 {
		goto aj
	}
	g3 = m.G5
	if r != g3 {
		goto bR
	}
aj:
	g4 = m.G31
	aM = base.B2i32(r == g4)
bS:
	c8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c8 {
		w = aM
		goto g
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c9
	if c9 != 0 {
		w = aM
		goto g
	}
	bD = aM
	bE = r
	goto I
bK:
	gC = m.G36
	if aj != gC {
		goto bT
	}
	if d == c {
		f = 1
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = m.G36
	if cT != gD {
		goto bU
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK != by {
		goto bV
	}
	ak = int32(uint32(aK) >> 3)
bW:
	if ak == 0 {
		f = 1
		goto b
	}
	if ak == 1 {
		goto bQ
	}
	cZ = ak<<2 + 8
	bz = d + cZ
	bA = ak
	bB = c + cZ
bX:
	gE = *(*int32)(unsafe.Add(a, uint32(bz)))
	gF = *(*int32)(unsafe.Add(a, uint32(bB)))
	c0 = gE - gF
	if uint32(bA) < 2 {
		goto bY
	}
	c1 = -4
	if c0 == 0 {
		bz = bz + c1
		bA = bA + -1
		bB = bB + c1
		goto bX
	}
bY:
	f = base.B2i32(c0 == 0)
	goto b
bL:
	gv = m.G36
	if cO != gv {
		goto h
	}
	aB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bx) {
		goto bZ
	}
	cP = 1
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(aB, base.F64_convert_i32_s(gw*(cP-bx&3))) != 0 {
		goto c
	}
	f = cP
	goto b
bZ:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aB)<<1) {
		goto c
	}
	cQ = bx & 3
	if base.F64_ge(aB, float64(0)) == 0 {
		goto b0
	}
	if 1 < uint32(cQ) {
		goto c
	}
	if base.F64_lt(aB, float64(1.073741824e+09)) != 0 {
		goto c
	}
b1:
	p = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if p == 0 {
		goto s
	}
	gx = m.G31
	if p == gx {
		goto ak
	}
	gy = m.G30
	if p == gy {
		goto ak
	}
	gz = m.G5
	if p != gz {
		goto b2
	}
ak:
	gA = m.G31
	aJ = base.B2i32(p == gA)
b3:
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		w = aJ
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS == 0 {
		bD = aJ
		bE = p
		goto I
	}
	w = aJ
	goto g
b0:
	if cQ == 0 {
		goto c
	}
	if base.F64_gt(aB, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b1
b2:
	gB = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aJ = gB
	goto b3
bT:
	gN = m.G17
	if aj != gN {
		goto b4
	}
	if d != c {
		goto b5
	}
	f = 1
	goto b
bU:
	gG = m.G35
	if cT != gG {
		goto h
	}
	aC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bC) {
		goto b6
	}
	c2 = 1
	gH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(aC, base.F64_convert_i32_s(gH*(c2-bC&3))) != 0 {
		f = c2
		goto b
	}
	goto c
bV:
	cU = 3
	cV = aK & cU
	if cV != by&cU {
		f = 0
		goto b
	}
	cW = 0
	cX = 3
	cY = int32(uint32(aK) >> (uint(cX) % 32))
	if base.B2i32(cY-int32(uint32(by)>>(uint(cX)%32)) != cW)&base.B2i32(cV != 1) != 0 {
		f = cW
		goto b
	}
	ak = cY
	goto bW
b6:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aC)<<1) {
		goto c
	}
	c3 = bC & 3
	if base.F64_ge(aC, float64(0)) == 0 {
		goto b7
	}
	if 1 < uint32(c3) {
		goto c
	}
	if base.F64_lt(aC, float64(1.073741824e+09)) != 0 {
		goto c
	}
b8:
	q = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if q == 0 {
		goto s
	}
	gI = m.G31
	if q == gI {
		goto al
	}
	gJ = m.G30
	if q == gJ {
		goto al
	}
	gK = m.G5
	if q != gK {
		goto b9
	}
al:
	gL = m.G31
	aL = base.B2i32(q == gL)
ca:
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		w = aL
		goto g
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 == 0 {
		bD = aL
		bE = q
		goto I
	}
	w = aL
	goto g
b7:
	if c3 == 0 {
		goto c
	}
	if base.F64_gt(aC, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b8
b9:
	gM = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aL = gM
	goto ca
b4:
	gR = m.G37
	if aj != gR {
		goto cb
	}
	if d != c {
		goto cc
	}
	f = 1
	goto b
b5:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = m.G17
	if gO != gP {
		goto h
	}
	gQ = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	f = base.B2i32(gQ != 0)
	goto b
cb:
	gW = m.G38
	if aj != gW {
		goto h
	}
	if d != c {
		goto cd
	}
	f = 1
	goto b
cc:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gS = m.G37
	if c6 == gS {
		gT = Fn7396(m, d, c)
		a = m.M
		f = gT
		goto b
	}
	gU = m.G38
	if c6 != gU {
		goto h
	}
	gV = Fn7397(m, d, c)
	a = m.M
	f = gV
	goto b
cd:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gX = m.G38
	if c7 == gX {
		gY = Fn7398(m, d, c)
		a = m.M
		f = gY
		goto b
	}
	gZ = m.G37
	if c7 != gZ {
		goto h
	}
	g0 = Fn7399(m, d, c)
	a = m.M
	f = g0
	goto b
bR:
	g5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aM = g5
	goto bS
ah:
	dD = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[55])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[56])))
	hp = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bJ, hp)
	a = m.M
	if an == 0 {
		goto ce
	}
	dE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dE {
		C = an
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dE + 1
	C = an
am:
	dH = m.Env.PySequence_Contains(m, C, g)
	a = m.M
	if 0 <= dH {
		goto cf
	}
	v = C
	N = 187
	goto f
bM:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto an
	}
	ha = m.G11
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, de, hb)
	a = m.M
	if hc != 0 {
		goto cg
	}
	e = 185
	goto a
an:
	df = Fn7326(m, bF)
	a = m.M
	if df != 0 {
		s = df
		goto ai
	}
	e = 185
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bN:
	hg = m.Env.PyObject_GetAttr(m, s, dg)
	a = m.M
	t = hg
	goto bO
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dj {
		goto ao
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dk
	if dk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	hh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hi = m.G43
	if hh == hi {
		goto ch
	}
	dp = b + 84
	R = 0
	am = t
	dq = -2147483647
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	B = Fn7319(m, am, dp, dq)
	a = m.M
	if R == 0 {
		goto J
	}
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dr {
		goto J
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ds
	if ds != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	dt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dt {
		goto ap
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = du
	if du != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ap:
	if B != 0 {
		goto cj
	}
	e = 185
	goto a
ch:
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dl {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dl + 1
ck:
	dm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dm {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dm + 1
cl:
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dn {
		goto aq
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = do
	if do != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	dp = b + 80
	R = bH
	am = bG
	dq = 2
	goto ci
cj:
	dv = 185
	u = m.Env.PyObject_RichCompare(m, B, g, int32(2))
	a = m.M
	if u == 0 {
		v = B
		N = dv
		goto f
	}
	hj = m.G31
	if u == hj {
		goto ar
	}
	hk = m.G30
	if u == hk {
		goto ar
	}
	hl = m.G5
	if u != hl {
		goto cm
	}
ar:
	hm = m.G31
	bI = base.B2i32(u == hm)
cn:
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto as
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if bI < 0 {
		v = B
		N = dv
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dy {
		goto at
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	if dz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
at:
	if bI == 0 {
		goto ah
	}
	dA = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < dB {
		z = dA
		goto e
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB + 1
	z = dC
	goto e
cm:
	hn = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bI = hn
	goto cn
ce:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto au
	}
	hq = m.G11
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, dF, hr)
	a = m.M
	if hs != 0 {
		goto co
	}
	e = 187
	goto a
au:
	dG = Fn7326(m, bJ)
	a = m.M
	if dG != 0 {
		C = dG
		goto am
	}
	e = 187
	goto a
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cf:
	dI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dI {
		goto av
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ
	if dJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	if dH != 1 {
		goto cp
	}
	ht = m.G1
	dK = 189
	aN = m.Env.PyObject_Str(m, g)
	a = m.M
	if aN == 0 {
		e = dK
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[59])))
	hv = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	hw = m.G17
	if hv == hw {
		h = aN
		goto cq
	}
	dL = Fn7381(m, aN, hu)
	a = m.M
	if dL == 0 {
		e = dK
		goto a
	}
	h = dL
cq:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[56])))
	S = Fn7318(m, hy)
	a = m.M
	if S != 0 {
		goto cr
	}
	e4 = h
	e5 = 189
	goto X
cs:
	eJ = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[55])))
	bL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[56])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, h4, bL, h5)
	a = m.M
	if at == 0 {
		goto ct
	}
	eK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eK {
		G = at
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eK + 1
	G = at
aw:
	h9 = m.Env.PyObject_SetItem(m, G, g, c)
	a = m.M
	if 0 <= h9 {
		goto cu
	}
	v = G
	N = 193
	goto f
ax:
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
	e = eI
	goto a
cp:
	ea = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[55])))
	bK = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[58])))
	hK = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hJ, bK, hK)
	a = m.M
	if aq == 0 {
		goto cv
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eb {
		E = aq
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eb + 1
	E = aq
ay:
	ee = m.Env.PySequence_Contains(m, E, c)
	a = m.M
	if 0 <= ee {
		goto cw
	}
	v = E
	N = 190
	goto f
cr:
	dM = 0
	D = Fn7400(m, S, g)
	a = m.M
	if D == 0 {
		U = dM
		I = S
		V = h
		W = 189
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	hz = m.G1
	dP = 189
	aO = m.Env.PyObject_Str(m, D)
	a = m.M
	if aO == 0 {
		ax = h
		X = D
		bN = dP
		goto F
	}
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[59])))
	hB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	hC = m.G17
	if hB == hC {
		x = aO
		goto cx
	}
	dQ = Fn7381(m, aO, hA)
	a = m.M
	if dQ == 0 {
		ax = h
		X = D
		bN = dP
		goto F
	}
	x = dQ
cx:
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dR {
		goto aA
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dS
	if dS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	dT = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	hF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dW = 25
	dX = 31
	dY = 2
	dZ = 7
	ao = Fn7382(m, b+80, 4, hF+hG+37, dV<<(uint(dW)%32)>>(uint(dX)%32)+int32(uint32(dV)>>(uint(dY)%32))&dZ|(dU<<(uint(dW)%32)>>(uint(dX)%32)+int32(uint32(dU)>>(uint(dY)%32))&dZ))
	a = m.M
	if ao == 0 {
		U = dM
		I = x
		V = h
		W = 188
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d0 {
		goto aB
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d1
	if d1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	d2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d2 {
		goto aC
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d3
	if d3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	hH = m.G25
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	ap = Fn7319(m, hI, b+76, -2147483647)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d4 {
		goto aD
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d5
	if d5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	d6 = 188
	if ap == 0 {
		e = d6
		goto a
	}
	Fn7361(m, ap, 0)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d7 {
		e = d6
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d8
	d9 = 188
	if d8 == 0 {
		eH = ap
		eI = d9
		goto ax
	}
	e = d9
	goto a
cv:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto aE
	}
	hL = m.G11
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_GivenExceptionMatches(m, ec, hM)
	a = m.M
	if hN != 0 {
		goto cy
	}
	e = 190
	goto a
aE:
	ed = Fn7326(m, bK)
	a = m.M
	if ed != 0 {
		E = ed
		goto ay
	}
	e = 190
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
cw:
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		goto aF
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aF:
	if ee != 1 {
		goto cs
	}
	hO = m.G1
	eh = 192
	aP = m.Env.PyObject_Str(m, c)
	a = m.M
	if aP == 0 {
		e = eh
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[59])))
	hQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hR = m.G17
	if hQ == hR {
		i = aP
		goto cz
	}
	ei = Fn7381(m, aP, hP)
	a = m.M
	if ei == 0 {
		e = eh
		goto a
	}
	i = ei
cz:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[58])))
	T = Fn7318(m, hT)
	a = m.M
	if T == 0 {
		J = i
		K = 0
		L = 192
		goto r
	}
	ej = 0
	F = Fn7400(m, T, c)
	a = m.M
	if F == 0 {
		U = i
		I = T
		V = ej
		W = 192
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ek {
		goto aG
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = el
	if el != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aG:
	hU = m.G1
	em = 192
	aQ = m.Env.PyObject_Str(m, F)
	a = m.M
	if aQ == 0 {
		J = i
		K = F
		L = em
		goto r
	}
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[59])))
	hW = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hX = m.G17
	if hW == hX {
		y = aQ
		goto aH
	}
	en = Fn7381(m, aQ, hV)
	a = m.M
	if en != 0 {
		y = en
		goto aH
	}
	J = i
	K = F
	L = em
	goto r
aH:
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eo {
		goto aI
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ep
	if ep != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aI:
	eq = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	er = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	es = *(*int32)(unsafe.Add(a, uint32(y)+16))
	et = 25
	eu = 31
	ev = 2
	ew = 7
	ar = Fn7382(m, b+80, 4, h0+h1+32, es<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(es)>>(uint(ev)%32))&ew|(er<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(er)>>(uint(ev)%32))&ew))
	a = m.M
	if ar == 0 {
		U = i
		I = y
		V = ej
		W = 191
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto aJ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ey
	if ey != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aJ:
	ez = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ez {
		goto aK
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eA
	if eA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	h2 = m.G25
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	as = Fn7319(m, h3, b+76, -2147483647)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eB {
		goto aL
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC
	if eC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aL:
	eD = 191
	if as == 0 {
		e = eD
		goto a
	}
	Fn7361(m, as, 0)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eE {
		e = eD
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eF
	eG = 191
	if eF != 0 {
		e = eG
		goto a
	}
	eH = as
	eI = eG
	goto ax
ct:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto aM
	}
	h6 = m.G11
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_GivenExceptionMatches(m, eL, h7)
	a = m.M
	if h8 != 0 {
		goto cA
	}
	e = 193
	goto a
aM:
	eM = Fn7326(m, bL)
	a = m.M
	if eM != 0 {
		G = eM
		goto aw
	}
	e = 193
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cu:
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		goto aN
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aN:
	eP = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[55])))
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[58])))
	ib = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bM, ib)
	a = m.M
	if au == 0 {
		goto cB
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eQ {
		H = au
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eQ + 1
	H = au
aO:
	ig = m.Env.PyObject_SetItem(m, H, c, g)
	a = m.M
	if 0 <= ig {
		goto cC
	}
	v = H
	N = 194
	goto f
cB:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto aP
	}
	ic = m.G11
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, eR, id)
	a = m.M
	if ie != 0 {
		goto cD
	}
	e = 194
	goto a
aP:
	eS = Fn7326(m, bM)
	a = m.M
	if eS != 0 {
		H = eS
		goto aO
	}
	e = 194
	goto a
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cC:
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eT {
		goto aQ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eU
	if eU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aQ:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		z = eV
		goto e
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	z = eX
	goto e
}
func Fn7689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hM, b, dk, hN, cm, cn, dl, co, dm, cp, hO, hP, dn, hQ, bk, do int32
	var cq, hR, bl, hS, hT, hU, bm, dp, dq, bn, dr, cr, cs, ds, hV, bo int32
	var dt, p, du, hW, hX, ct, hY, an, dv, T, hZ, dw, dx, dy, h0, h1 int32
	var h2, bp, dz, dA, dB, dC, h3, h4, h5, dD, w, h6, h7, cu, cv, dE int32
	var dF, dG, dH, U, dI, ao, dJ, dK, V, dL, dM, dN, dO, H, s, dP int32
	var dQ, dR, c, W, dS, h8, h9, dT, dU, dV, bq, ap, ia, dW, B, k int32
	var br, cw, bs, g, h, i, x, j, ib, ic, dX, id, cx, dY, cy, dZ int32
	var cz, d0, cA, d1, d2, ie, ig, ih, bt, d3, d4, q, d5, d6, ii, aq int32
	var d7, d8, C, l, ij, cB, d9, ik, il, bu, n, ea, eb, im, ec, ed int32
	var ee, ar, in, ef, bv, d, cC, as, cD, at, cE, cF, cG, eg, cH, io int32
	var D, eh, ei, ej, ek, el, em, en, ip, iq, X, cI, eo, ep, eq, ir int32
	var is, it, iu, iv, iw, ix, iy, er, es, iz, Y, Z, et, eu, ev, iA int32
	var iB, aa, cJ, ew, ex, ey, iC, iD, iE, iF, iG, iH, iI, iJ, ez, eA int32
	var iK, ab, I, iL, eB, eC, eD, iM, bw, au, av, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, iN, iO, eN, eO, bx, iP, eP, aw, eQ, r, cK, y int32
	var z, iQ, iR, eR, iS, cL, eS, cM, eT, eU, cN, cO, eV, eW, iT, iU int32
	var iV, by, eX, eY, eZ, bz, e, e0, e1, iW, e2, iX, e3, iY, iZ, J int32
	var K, e4, e5, i0, e6, i1, e7, i2, i3, e8, e9, fa, fb, i4, fc, i5 int32
	var fd, i6, i7, L, fe, cP, N, ff, fg, i8, fh, i9, fi, ja, jb, fj int32
	var fk, fl, fm, jc, fn, jd, fo, je, jf, O, P, fp, fq, jg, fr, jh int32
	var fs, ji, jj, ft, fu, fv, fw, cQ, cR, cS, cT, cU, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, ac, ax, ad, ae, ay, fH, cV, f, bA, fI int32
	var jk, jl, fJ, fK, bB, fL, jm, cW, bC, fM, jn, cX, bD, fN, jo, cY int32
	var bE, fO, jp, fP, cZ, fQ, fR, az, jq, jr, js, jt, c0, fS, fT, fU int32
	var ju, jv, jw, bF, fV, bG, fW, bH, fX, bI, fY, c1, fZ, f0, f1, f2 int32
	var f3, f4, c2, aA, aB, aC, aD, aE, f5, f6, o, f7, f8, jx, jy, af int32
	var E, bJ, jz, c3, F, f9, jA, Q, jB, ag, jC, aF, jD, jE, ga, gb int32
	var gc, gd, ge, gf, gg, gh, t, u, R, v, A, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, jF, jG, bK, gu, gv, bL, gw, gx, gy, jH int32
	var jI, bM, gz, gA, gB, gC, gD, jJ, jK, bN, gE, gF, gG, gH, gI, c4 int32
	var ah, aG, ai, aj, aH, gJ, gK, jL, jM, jN, jO, jP, c5, gL, gM, gN int32
	var gO, gP, gQ, gR, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, gS, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, c6, c7, c8, bY int32
	var ak, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, gT, gU, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, aV, aW, al, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, am, dj, gV, gW, gX, gY, gZ, g0, aX, g1, g2 int32
	var g3, g4, aY, g5, g6, g7, g8, aZ, g9, ha, hb, hc, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, G, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var hn, a9, ba, bb, S, bc, bd, be, bf, bg, bh, ho, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, ck, hE, hF, cl, hG int32
	var hH, bi, bj int32
	var jQ, jR, jS, hI, hJ, jT, jU, hK, hL int64
	var jV, jW float64
	_, _, _, _, _, _ = hU, hZ, h2, jt, jw, jP
	hM = m.G0
	b = hM - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	dk = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hN
	jQ = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jQ
	if l3 == 0 {
		goto U
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cm < 0 {
		goto m
	}
	if cm == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 38165
	hZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aU
	}
	dw = T + 5792
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	if l2 < 1 {
		goto aW
	}
	dx = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	if l2 < 1 {
		goto aY
	}
	dy = T + 24710
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy
	h0 = m.G10
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, T+98279, b)
	a = m.M
e:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bp == 0 {
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dz {
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dA
	if dA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
n:
	dB = m.G1
	Fn7465(m, dB+38161, 862, dB+1473)
	a = m.M
	bi = 0
	bj = b
f:
	m.G0 = bj + 128
	return bi
X:
	if bf == 0 {
		goto o
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ho {
		goto o
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hp
	if hp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
o:
	if bb == 0 {
		goto p
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hq {
		goto p
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hr
	if hr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
p:
	if bg == 0 {
		goto q
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hs {
		goto q
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ht
	if ht != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
q:
	if be == 0 {
		goto r
	}
	hu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hu {
		goto r
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hv
	if hv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
r:
	if bd == 0 {
		goto s
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hw {
		goto s
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hx
	if hx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
s:
	if bc == 0 {
		goto t
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hy {
		goto t
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hz
	if hz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
t:
	if a9 == 0 {
		goto u
	}
	hA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hA {
		goto u
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hB
	if hB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
u:
	if bh == 0 {
		goto v
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hC {
		goto v
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hD
	if hD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(S)+120))
	if ck == 0 {
		goto w
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hE {
		goto w
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hF
	if hF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
w:
	cl = *(*int32)(unsafe.Add(a, uint32(S)+124))
	if cl == 0 {
		bi = ba
		bj = S
		goto f
	}
	hG = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hG {
		bi = ba
		bj = S
		goto f
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hH
	if hH != 0 {
		bi = ba
		bj = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	bi = ba
	bj = S
	goto f
a:
	hn = m.G1
	Fn7465(m, hn+38161, a6, hn+1473)
	a = m.M
	a9 = a0
	ba = 0
	bb = a1
	S = b
	bc = a2
	bd = a3
	be = a4
	bf = a5
	bg = a7
	bh = a8
	goto X
x:
	G = 0
	a0 = G
	a1 = G
	a2 = G
	a3 = G
	a4 = G
	a5 = G
	a6 = 863
	a7 = G
	a8 = G
	goto a
y:
	h6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h7 = m.G43
	if h6 == h7 {
		goto a0
	}
	U = 0
	dI = b + 108
	ao = w
	dJ = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	dK = 0
	V = Fn7449(m, ao, dI, dJ, dK)
	a = m.M
	if U == dK {
		goto z
	}
	dL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dL {
		goto z
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dM
	if dM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dN {
		goto Y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO
	if dO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Y:
	if V == 0 {
		goto x
	}
	H = m.Env.PySet_New(m, V)
	a = m.M
	if H != 0 {
		goto a2
	}
	s = 0
	bY = s
	ak = V
	bZ = s
	b0 = s
	b1 = s
	b2 = s
	b3 = 863
	b4 = s
	b5 = s
	b6 = s
	b7 = s
	b8 = s
A:
	gT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	b9 = bY
	ca = bZ
	cb = b0
	cc = b1
	cd = b2
	ce = b3
	cf = b4
	cg = b5
	ch = b6
	ci = b7
	cj = b8
aa:
	aV = 0
	if b9 == aV {
		aX = ca
		g1 = cb
		g2 = cc
		g3 = cd
		g4 = ce
		aY = cf
		g5 = cg
		g6 = ch
		g7 = ci
		g8 = cj
		aZ = aV
		goto a3
	}
	aW = b9
	al = aV
	c9 = cg
	da = ca
	db = cb
	dc = cc
	dd = cd
	de = ce
	df = cf
	dg = ch
	dh = ci
	di = cj
	am = aV
	dj = aV
ab:
	gV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gV {
		goto ac
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gW
	if gW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	if am == 0 {
		goto B
	}
	gX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gX {
		goto B
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gY
	if gY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	if al == 0 {
		goto C
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gZ {
		goto C
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g0
	if g0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	aX = da
	g1 = db
	g2 = dc
	g3 = dd
	g4 = de
	aY = df
	g5 = c9
	g6 = dg
	g7 = dh
	g8 = di
	aZ = dj
a3:
	if aX == 0 {
		goto D
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < g9 {
		goto D
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ha
	if ha != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	if aY == 0 {
		goto E
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hb {
		goto E
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hc
	if hc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
E:
	if aZ == 0 {
		goto F
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hd {
		goto F
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = he
	if he != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
F:
	hf = g7
	hg = g1
	hh = g2
	hi = g3
	hj = g4
	hk = g5
	hl = g6
	hm = g8
a4:
	a0 = hf
	a1 = hk
	a2 = hg
	a3 = hh
	a4 = hi
	a5 = H
	a6 = hj
	a7 = hl
	a8 = hm
	goto a
a5:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto a6
	}
	h3 = m.G11
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, dC, h4)
	a = m.M
	if h5 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	dD = Fn7466(m, ct)
	a = m.M
	if dD == 0 {
		goto x
	}
	w = dD
	goto y
g:
	du = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hX = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[66])))
	ct = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[67])))
	hY = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hX, ct, hY)
	a = m.M
	if an == 0 {
		goto a5
	}
	dv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dv {
		w = an
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dv + 1
	w = an
	goto y
U:
	switch l2 + -1 {
	case 0:
		cr = 0
		goto ad
	case 1:
		goto a7
	default:
		goto aT
	}
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dp {
		goto e
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dq
	if dq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto e
V:
	cp = 0
	hO = m.G1
	hP = Fn7598(m, l3, l1+l2<<2, b+104, cp, b+120, l2, cm, hO+38165, cp)
	a = m.M
	if hP < cp {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dn != 0 {
		cq = dn
		goto a8
	}
	hQ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[68])))
	do = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < do {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = do + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	cq = bk
a8:
	if l2 != 0 {
		p = cq
		goto g
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if hR != 0 {
		p = cq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl + 38165
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl + 98896
	hS = m.G10
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, bl+98279, b+80)
	a = m.M
	goto m
W:
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dm {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dm + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	goto V
aS:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dl {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dl + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	goto W
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ds {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = ds + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	if cr != 0 {
		p = cr
		goto g
	}
	hV = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[68])))
	dt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dt {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dt + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	p = bo
	goto g
a7:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dr {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dr + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
	cr = bn
	goto ad
aU:
	dw = T + 6863
	goto aV
aW:
	dx = 1
	goto aX
aY:
	dy = T + 98896
	goto aZ
a0:
	cu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dE + 1
bf:
	dF = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dF {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dF + 1
bg:
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		goto ae
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dH
	if dH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	U = cv
	dI = b + 104
	ao = cu
	dJ = 2
	goto a1
a2:
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		goto af
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	dR = 0
	c = m.Env.PySet_New(m, H)
	a = m.M
	if c == 0 {
		W = 0
		a0 = W
		a1 = W
		a2 = W
		a3 = W
		a4 = W
		a5 = H
		a6 = 864
		a7 = W
		a8 = dR
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h8 = m.G20
	if dS == h8 {
		goto bh
	}
	h9 = m.G21
	if dS != h9 {
		goto bi
	}
bh:
	dT = 0
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		k = p
		br = dT
		cw = dT
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dU + 1
	dV = 0
	k = p
	br = dV
	cw = dV
ag:
	bs = 0
	g = bs
	h = bs
	i = bs
	x = cw
	j = bs
G:
	if br != 0 {
		goto bj
	}
	ib = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ic = m.G20
	dX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ib != ic {
		goto bk
	}
	if dX <= x {
		goto h
	}
	id = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(id+x<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if dY < 1073741824 {
		cz = cx
		d0 = dY
		goto ah
	}
	cA = cx
ai:
	f = cA
	bA = x + 1
bl:
	fI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jk = m.G21
	if fI == jk {
		goto bm
	}
	jl = m.G20
	if fI != jl {
		goto bn
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fJ != 5 {
		az = fJ
		goto aj
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fL {
		cW = fK
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fL + 1
	jm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cW = jm
bo:
	bC = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fM {
		cX = cW
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fM + 1
	jn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cX = jn
bp:
	bD = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fN {
		cY = cX
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fN + 1
	jo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cY = jo
bq:
	bE = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fO {
		fP = cY
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fO + 1
	jp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fP = jp
br:
	cZ = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if fQ <= 1073741823 {
		f0 = fQ
		f1 = bB
		f2 = bC
		f3 = bE
		f4 = bD
		c2 = cZ
		goto ak
	}
	aA = bB
	aB = bC
	aC = bE
	aD = bD
	aE = cZ
al:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		t = aA
		u = aB
		R = aC
		v = aD
		A = aE
		goto i
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 == 0 {
		gc = f
		gd = aA
		ge = aB
		gf = aC
		gg = aD
		gh = aE
		goto am
	}
	t = aA
	u = aB
	R = aC
	v = aD
	A = aE
i:
	if j == 0 {
		goto H
	}
	gi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gi {
		goto H
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gj
	if gj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	gk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gk {
		goto I
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gl
	if gl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gm {
		goto J
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gn
	if gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gp {
		goto K
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gq
	if gq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	gr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gr {
		goto an
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gs
	if gs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bK = m.Env.PyObject_VectorcallMethod(m, jG, b+104, int32(-2147483646), int32(0))
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gu {
		goto ao
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gv
	if gv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if bK != 0 {
		goto bt
	}
	bL = 0
	bO = k
	bP = bL
	bQ = bL
	bR = A
	bS = v
	bT = u
	bU = 866
	bV = bL
	bW = t
	bX = bL
L:
	gS = 0
	aI = bO
	aJ = bP
	aK = c
	aL = bQ
	aM = bR
	aN = bS
	aO = bT
	aP = bU
	aQ = bV
	aR = bW
	aS = gS
	aT = gS
	aU = bX
j:
	aW = aI
	al = aJ
	c9 = aK
	da = aL
	db = aM
	dc = aN
	dd = aO
	de = aP
	df = aQ
	dg = aR
	dh = aS
	di = aT
	am = aU
	dj = 0
	goto ab
M:
	c8 = 0
	bY = k
	ak = f
	bZ = c6
	b0 = g
	b1 = h
	b2 = i
	b3 = c7
	b4 = c8
	b5 = c
	b6 = j
	b7 = c8
	b8 = c8
	goto A
bi:
	bq = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bq == 0 {
		ap = 0
		a0 = ap
		a1 = c
		a2 = ap
		a3 = ap
		a4 = ap
		a5 = H
		a6 = 865
		a7 = ap
		a8 = dR
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(ia)+112))
	if dW != 0 {
		k = bq
		br = dW
		cw = -1
		goto ag
	}
	B = 0
	bO = bq
	bP = B
	bQ = B
	bR = B
	bS = B
	bT = B
	bU = 865
	bV = B
	bW = B
	bX = B
	goto L
bu:
	bO = k
	bP = aj
	bQ = ah
	bR = g
	bS = h
	bT = i
	bU = 865
	bV = c5
	bW = j
	bX = ai
	goto L
ap:
	gQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gQ {
		goto aq
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gR
	if gR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aq:
	aW = k
	al = gO
	c9 = c
	da = gL
	db = g
	dc = h
	dd = i
	de = 865
	df = gM
	dg = j
	dh = 0
	di = 0
	am = gN
	dj = gP
	goto ab
b:
	gJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gJ {
		goto ar
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gK
	if gK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	jL = Fn7469(m)
	a = m.M
	if jL != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	jM = m.G1
	jN = m.G25
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, jM+49421, b+64)
	a = m.M
bv:
	c5 = 0
	if E == c5 {
		goto bu
	}
	gL = ah
	gM = c5
	gN = ai
	gO = aj
	gP = 0
	goto ap
bw:
	c4 = 0
	b9 = k
	ca = 0
	cb = A
	cc = v
	cd = u
	ce = gI
	cf = c4
	cg = c
	ch = t
	ci = c4
	cj = c4
	goto aa
h:
	d3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	q = m.Env.PySequence_List(m, c)
	a = m.M
	if q != 0 {
		goto bx
	}
	d5 = 0
	a0 = d5
	a1 = c
	a2 = g
	a3 = h
	a4 = i
	a5 = H
	a6 = 869
	a7 = j
	a8 = d5
	goto a
bj:
	d1 = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if d1 != 0 {
		f = d1
		bA = x
		goto bl
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto h
	}
	ie = m.G22
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = Fn7464(m, d2, ig)
	a = m.M
	if ih != 0 {
		goto by
	}
	bt = 0
	bO = k
	bP = bt
	bQ = bt
	bR = g
	bS = h
	bT = i
	bU = 865
	bV = bt
	bW = j
	bX = bt
	goto L
ah:
	*(*int32)(unsafe.Add(a, uint32(cz))) = d0 + 1
	cA = cz
	goto ai
bk:
	if dX <= x {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k+16+x<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dZ {
		cA = cy
		goto ai
	}
	cz = cy
	d0 = dZ
	goto ah
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bx:
	d6 = 0
	ii = m.Env.PyList_Sort(m, q)
	a = m.M
	if !(d6 <= ii) {
		aq = 0
		aI = q
		aJ = aq
		aK = c
		aL = aq
		aM = g
		aN = h
		aO = i
		aP = 869
		aQ = aq
		aR = j
		aS = aq
		aT = aq
		aU = d6
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		goto at
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d8
	if d8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	C = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == C {
		ac = C
		ax = C
		ad = C
		ae = C
		ay = C
		goto k
	}
	ij = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[70])))
	d9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < d9 {
		bu = cB
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = d9 + 1
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[70])))
	bu = il
bz:
	n = m.Env.PySequence_List(m, q)
	a = m.M
	if n != 0 {
		goto bA
	}
	ea = 0
	ec = ea
	ed = ea
bB:
	ee = 0
	ac = bu
	ax = ee
	ad = ec
	ae = ed
	ay = ee
k:
	Fn7424(m, ax)
	a = m.M
	Fn7424(m, ay)
	a = m.M
	fH = 870
	cV = 0
	if ac == cV {
		b9 = l
		ca = ad
		cb = g
		cc = h
		cd = i
		ce = fH
		cf = ae
		cg = q
		ch = j
		ci = C
		cj = cV
		goto aa
	}
	bY = l
	ak = ac
	bZ = ad
	b0 = g
	b1 = h
	b2 = i
	b3 = fH
	b4 = ae
	b5 = q
	b6 = j
	b7 = C
	b8 = cV
	goto A
bC:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
	if ar == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	in = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= in {
		goto bD
	}
	ef = 0
	bw = bu
	au = ef
	av = ef
bE:
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eE {
		goto au
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eF
	if eF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	eG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eG {
		goto av
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = eH
	if eH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
av:
	if au == 0 {
		goto O
	}
	eI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eI {
		goto O
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eJ
	if eJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	if av == 0 {
		goto P
	}
	eK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eK {
		goto P
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eL
	if eL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	eM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iN = m.G20
	if eM == iN {
		goto bF
	}
	iO = m.G21
	if eM != iO {
		goto bG
	}
bF:
	eN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eN {
		eO = 0
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eN + 1
	eO = 0
bH:
	eQ = 0
	r = p
	cK = eO
bI:
	y = eQ
	z = 0
Q:
	if cK != 0 {
		goto bJ
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iR = m.G20
	eR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if iQ != iR {
		goto bK
	}
	if eR <= y {
		goto l
	}
	iS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(iS+y<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(cL)))
	if eS < 1073741824 {
		eU = eS
		cN = cL
		goto aw
	}
	cO = cL
ax:
	bz = y + 1
	e = cO
bL:
	if z == 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	iW = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[71])))
	iX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if e3 == 0 {
		goto bM
	}
	iY = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, e, e2)
	a = m.M
	J = iY
bN:
	if J != 0 {
		goto bO
	}
	cT = 872
	cU = 0
ay:
	fx = 0
	fy = fx
	fz = fx
	fA = cT
	fB = cU
bP:
	aI = r
	aJ = fy
	aK = q
	aL = fz
	aM = g
	aN = h
	aO = i
	aP = fA
	aQ = 0
	aR = j
	aS = l
	aT = e
	aU = fB
	goto j
bA:
	eb = 0
	im = m.Env.PyList_Sort(m, n)
	a = m.M
	if eb <= im {
		goto bC
	}
	ec = eb
	ed = n
	goto bB
bD:
	bv = 0
	cC = bu
	cD = bv
	cE = bv
	cG = bv
	cH = bv
	d = cC
	as = cD
	at = cE
	cF = cG
	eg = cH
bQ:
	io = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = *(*int32)(unsafe.Add(a, uint32(io+cF)))
	eh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eh {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eh + 1
bR:
	if at == 0 {
		goto S
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ek + 1
bS:
	if as == 0 {
		goto T
	}
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < el {
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = em
	if em != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	en = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ip = m.G36
	iq = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[72])))
	if en != ip {
		goto bT
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cI&1 == 0 {
		goto bU
	}
	eo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eo {
		Z = X
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eo + 1
	Z = X
az:
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iA = m.G36
	iB = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[72])))
	if ev != iA {
		goto bV
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cJ&1 == 0 {
		goto bW
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ew {
		I = aa
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew + 1
	I = aa
aB:
	iL = m.Env.PyDict_SetItem(m, l, D, I)
	a = m.M
	if iL == 0 {
		goto bX
	}
	ac = Z
	ax = d
	ad = n
	ae = I
	ay = D
	goto k
bY:
	bw = Z
	au = d
	av = D
	goto bE
c:
	if Y != 0 {
		Z = Y
		goto az
	}
	ac = d
	ax = d
	ad = n
	ae = 0
	ay = D
	goto k
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ep != 0 {
		goto b0
	}
	es = er
b1:
	iz = m.Env.PyLong_FromLong(m, es+1)
	a = m.M
	Y = iz
	goto c
bT:
	iw = m.G35
	if en != iw {
		goto b2
	}
	jV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ix = m.Env.PyFloat_FromDouble(m, base.F64_add(jV, float64(1)))
	a = m.M
	Y = ix
	goto c
bU:
	ep = cI & 2
	eq = int32(uint32(cI) >> 3)
	if eq == 1 {
		goto bZ
	}
	if eq != 2 {
		goto b3
	}
	jR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	jS = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	hI = jR<<30 | jS
	if ep != 0 {
		goto b4
	}
	hJ = hI
b5:
	ir = m.Env.PyLong_FromLongLong(m, hJ+1)
	a = m.M
	Y = ir
	goto c
b3:
	is = m.G36
	it = *(*int32)(unsafe.Add(a, uint32(is)+48))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	Y = iv
	goto c
b4:
	hJ = 0 - hI
	goto b5
b2:
	iy = m.Env.PyNumber_Add(m, d, X)
	a = m.M
	Y = iy
	goto c
b0:
	es = 0 - er
	goto b1
d:
	if ab != 0 {
		I = ab
		goto aB
	}
	ac = Z
	ax = d
	ad = n
	ae = 0
	ay = D
	goto k
b6:
	ez = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ex != 0 {
		goto b7
	}
	eA = ez
b8:
	iK = m.Env.PyLong_FromLong(m, eA+1)
	a = m.M
	ab = iK
	goto d
bV:
	iH = m.G35
	if ev != iH {
		goto b9
	}
	jW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	iI = m.Env.PyFloat_FromDouble(m, base.F64_add(jW, float64(1)))
	a = m.M
	ab = iI
	goto d
bW:
	ex = cJ & 2
	ey = int32(uint32(cJ) >> 3)
	if ey == 1 {
		goto b6
	}
	if ey != 2 {
		goto ca
	}
	jT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	jU = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	hK = jT<<30 | jU
	if ex != 0 {
		goto cb
	}
	hL = hK
cc:
	iC = m.Env.PyLong_FromLongLong(m, hL+1)
	a = m.M
	ab = iC
	goto d
ca:
	iD = m.G36
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+48))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	ab = iG
	goto d
cb:
	hL = 0 - hK
	goto cc
b9:
	iJ = m.Env.PyNumber_Add(m, d, aa)
	a = m.M
	ab = iJ
	goto d
b7:
	eA = 0 - ez
	goto b8
bX:
	eB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eB {
		goto aC
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eC
	if eC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	eD = eg + 1
	iM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eD < iM {
		cC = Z
		cD = d
		cE = D
		cG = cF + 4
		cH = eD
		d = cC
		as = cD
		at = cE
		cF = cG
		eg = cH
		goto bQ
	}
	goto bY
bG:
	bx = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bx == 0 {
		hf = l
		hg = g
		hh = h
		hi = i
		hj = 871
		hk = q
		hl = j
		hm = 0
		goto a4
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iP)+112))
	if eP != 0 {
		eQ = -1
		r = bx
		cK = eP
		goto bI
	}
	aw = 0
	aI = bx
	aJ = aw
	aK = q
	aL = aw
	aM = g
	aN = h
	aO = i
	aP = 871
	aQ = aw
	aR = j
	aS = l
	aT = aw
	aU = aw
	goto j
aD:
	bY = r
	ak = fE
	bZ = fF
	b0 = g
	b1 = h
	b2 = i
	b3 = fG
	b4 = 0
	b5 = q
	b6 = j
	b7 = l
	b8 = e
	goto A
aE:
	fE = fC
	fF = 0
	fG = fD
	goto aD
cd:
	fy = 0
	fz = cQ
	fA = cR
	fB = cS
	goto bP
l:
	eX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eX {
		goto aF
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eY
	if eY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aF:
	eZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eZ {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eZ + 1
ce:
	a9 = l
	ba = l
	bb = q
	S = b
	bc = g
	bd = h
	be = i
	bf = H
	bg = j
	bh = z
	goto X
bJ:
	eV = m.T0[cK].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if eV != 0 {
		bz = y
		e = eV
		goto bL
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto l
	}
	iT = m.G22
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = Fn7464(m, eW, iU)
	a = m.M
	if iV != 0 {
		goto cf
	}
	by = 0
	aI = r
	aJ = by
	aK = q
	aL = by
	aM = g
	aN = h
	aO = i
	aP = 871
	aQ = by
	aR = j
	aS = l
	aT = z
	aU = by
	goto j
aw:
	*(*int32)(unsafe.Add(a, uint32(cN))) = eU + 1
	cO = cN
	goto ax
bK:
	if eR <= y {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r+16+y<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eT {
		cO = cM
		goto ax
	}
	eU = eT
	cN = cM
	goto aw
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bM:
	iZ = m.Env.PyObject_GetAttr(m, e, e2)
	a = m.M
	J = iZ
	goto bN
bO:
	K = Fn7448(m, l, J)
	a = m.M
	if K == 0 {
		fC = J
		fD = 872
		goto aE
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e4 {
		goto aG
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e5
	if e5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	i0 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[73])))
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(i1)+76))
	if e7 == 0 {
		goto cg
	}
	i2 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, e, e6, K)
	a = m.M
	e8 = i2
ch:
	e9 = 0
	if e9 <= e8 {
		goto ci
	}
	cQ = K
	cR = 872
	cS = e9
aH:
	goto cd
cg:
	i3 = m.Env.PyObject_SetAttr(m, e, e6, K)
	a = m.M
	e8 = i3
	goto ch
ci:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fa {
		goto aI
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fb
	if fb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	i4 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[74])))
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if fd == 0 {
		goto cj
	}
	i6 = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, e, fc)
	a = m.M
	L = i6
ck:
	fe = 873
	cP = 0
	if L == cP {
		cT = fe
		cU = cP
		goto ay
	}
	N = Fn7448(m, l, L)
	a = m.M
	if N == 0 {
		cQ = L
		cR = fe
		cS = cP
		goto aH
	}
	ff = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aJ:
	i8 = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[75])))
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(i9)+76))
	if fi == 0 {
		goto cl
	}
	ja = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, e, fh, N)
	a = m.M
	fj = ja
cm:
	fk = 0
	if fk <= fj {
		goto cn
	}
	fE = N
	fF = fk
	fG = 873
	goto aD
cj:
	i7 = m.Env.PyObject_GetAttr(m, e, fc)
	a = m.M
	L = i7
	goto ck
cl:
	jb = m.Env.PyObject_SetAttr(m, e, fh, N)
	a = m.M
	fj = jb
	goto cm
cn:
	fl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fl {
		goto aK
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fm
	if fm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aK:
	jc = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[76])))
	jd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fo == 0 {
		goto co
	}
	je = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, e, fn)
	a = m.M
	O = je
cp:
	if O != 0 {
		goto cq
	}
	cT = 874
	cU = 0
	goto ay
co:
	jf = m.Env.PyObject_GetAttr(m, e, fn)
	a = m.M
	O = jf
	goto cp
cq:
	P = Fn7448(m, l, O)
	a = m.M
	if P == 0 {
		fC = O
		fD = 874
		goto aE
	}
	fp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fp {
		goto aL
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fq
	if fq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aL:
	jg = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[77])))
	jh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(jh)+76))
	if fs == 0 {
		goto cr
	}
	ji = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, e, fr, P)
	a = m.M
	ft = ji
cs:
	fu = 0
	if fu <= ft {
		goto ct
	}
	cQ = P
	cR = 874
	cS = fu
	goto aH
cr:
	jj = m.Env.PyObject_SetAttr(m, e, fr, P)
	a = m.M
	ft = jj
	goto cs
ct:
	fv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fv {
		y = bz
		z = e
		goto Q
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fw
	if fw != 0 {
		y = bz
		z = e
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	y = bz
	z = e
	goto Q
am:
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	t = gd
	u = ge
	R = gf
	v = gg
	A = gh
	goto i
cu:
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f7 {
		goto aM
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f8
	if f8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aM:
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(jy)+112))
	E = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if E != 0 {
		goto cv
	}
	bJ = 0
	ah = bJ
	aG = jx + 24710
	ai = bJ
	aj = bJ
	aH = bJ
	goto b
aN:
	c6 = 0
	c7 = 865
	goto M
bn:
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if o != 0 {
		goto cu
	}
	goto aN
ak:
	*(*int32)(unsafe.Add(a, uint32(c2))) = f0 + 1
	aA = f1
	aB = f2
	aC = f3
	aD = f4
	aE = c2
	goto al
cw:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fV {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fV + 1
cx:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fW {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fW + 1
cy:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fX + 1
cz:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fY + 1
cA:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= fZ {
		aA = bF
		aB = bG
		aC = bI
		aD = bH
		aE = c1
		goto al
	}
	f0 = fZ
	f1 = bF
	f2 = bG
	f3 = bI
	f4 = bH
	c2 = c1
	goto ak
aj:
	if az < 6 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	jq = m.G1
	jr = m.G25
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, jq+98363, b+32)
	a = m.M
	goto aN
bm:
	fR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fR == 5 {
		goto cw
	}
	az = fR
	goto aj
cB:
	c0 = 0
	fS = 865
	if az < c0 {
		c6 = c0
		c7 = fS
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	fT = m.G1
	if az == 1 {
		goto cC
	}
	fU = 24710
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fT + fU
	ju = m.G25
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, fT+49421, b+48)
	a = m.M
	c6 = c0
	c7 = fS
	goto M
cC:
	fU = 98896
	goto cD
cv:
	jz = m.G1
	c3 = 0
	F = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if F == 0 {
		f9 = 0
		ah = c3
		aG = jz + 98896
		ai = f9
		aj = f9
		aH = 1
		goto b
	}
	jA = m.G1
	Q = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Q == 0 {
		ah = c3
		aG = jA + 24710
		ai = F
		aj = 0
		aH = 2
		goto b
	}
	jB = m.G1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ag == 0 {
		ah = c3
		aG = jB + 24710
		ai = F
		aj = Q
		aH = 3
		goto b
	}
	jC = m.G1
	aF = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aF == 0 {
		ah = ag
		aG = jC + 24710
		ai = F
		aj = Q
		aH = 4
		goto b
	}
	jD = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	jE = Fn7596(m, jD, 5)
	a = m.M
	if !(0 <= jE) {
		gL = ag
		gM = aF
		gN = F
		gO = Q
		gP = o
		goto ap
	}
	ga = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ga {
		t = E
		u = F
		R = ag
		v = Q
		A = aF
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gb
	if gb != 0 {
		t = E
		u = F
		R = ag
		v = Q
		A = aF
		goto i
	}
	gc = o
	gd = E
	ge = F
	gf = ag
	gg = Q
	gh = aF
	goto am
bt:
	gw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gw {
		goto aO
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gx
	if gx != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aO:
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bM = m.Env.PyObject_VectorcallMethod(m, jI, b+104, int32(-2147483646), int32(0))
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gz {
		goto aP
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gA
	if gA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	if bM != 0 {
		goto cF
	}
	gI = 867
cG:
	goto bw
cF:
	gB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gB {
		goto aQ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gC
	if gC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aQ:
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gD {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gD + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bN = m.Env.PyObject_VectorcallMethod(m, jK, b+104, int32(-2147483646), int32(0))
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto aR
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	if bN == 0 {
		gI = 868
		goto cG
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gG {
		g = A
		h = v
		i = u
		x = bA
		j = t
		goto G
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gH
	if gH != 0 {
		g = A
		h = v
		i = u
		x = bA
		j = t
		goto G
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	g = A
	h = v
	i = u
	x = bA
	j = t
	goto G
}
func Fn8944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, P, fr, ar, aP, aQ, bH, aR, bI, aS, bJ, aT, bK, aU, bL int32
	var aV, bM, aW, bN, aX, bO, aY, bP, aZ, bQ, a0, fs, ft, bR, fu, as int32
	var bS, Q, bT, fv, bU, fw, bV, R, bW, fx, bX, fy, bY, S, bZ, fz int32
	var b0, fA, b1, T, b2, fB, b3, fC, b4, U, b5, fD, b6, fE, b7, V int32
	var fF, a1, fG, a2, fH, a3, fI, a4, b8, a5, b9, a6, ca, a7, cb, a8 int32
	var cc, a9, cd, ba, ce, bb, cf, bc, cg, bd, ch, ci, fJ, at, cj, be int32
	var ck, fK, cl, fL, cm, bf, cn, fM, co, fN, cp, bg, cq, fO, cr, fP int32
	var cs, bh, ct, fQ, cu, fR, cv, bi, cw, fS, cx, fT, cy, Z, fU, cz int32
	var cA, fV, fW, fX, d, C, D, E, F, G, fY, fZ, h, c, cB, cC int32
	var f0, bj, f1, aa, cD, cE, f2, f3, f4, cF, n, f5, f6, bk, bl, cG int32
	var cH, cI, cJ, ab, W, cK, cL, au, cM, cN, cO, cP, cQ, cR, f7, ac int32
	var f8, f9, bm, ga, gb, gc, gd, cS, o, ge, gf, gg, gh, gi, bn, cT int32
	var cU, cV, cW, gj, bo, gk, ad, cX, cY, gl, gm, gn, cZ, gp, ae, gq int32
	var gr, bp, gs, gt, gu, gv, c0, p, gw, gx, gy, gz, gA, bq, c1, c2 int32
	var c3, c4, gB, br, gC, af, c5, c6, gD, gE, gF, c7, gG, ag, gH, gI int32
	var bs, gJ, gK, gL, gM, c8, q, gN, gO, gP, gQ, gR, bt, c9, da, db int32
	var dc, dd, gS, gT, av, de, df, dg, dh, bu, di, aw, gU, ah, gV, gW int32
	var bv, gX, gY, gZ, g0, dj, r, g1, g2, g3, g4, g5, bw, dk, dl, dm int32
	var g6, g7, g8, dn, do, dp, ai, dq, g9, dr, ha, ds, hb, hc, i, hd int32
	var dt, he, du, bx, hf, hg, dv, hh, hi, hj, hk, dw, ax, dx, dy, dz int32
	var dA, s, t, dB, dC, u, hl, dD, hm, dE, hn, ho, v, dF, dG, hp int32
	var hq, by, bz, dH, dI, dJ, dK, X, H, dL, dM, hr, dN, hs, I, dO int32
	var k, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, ht, hu int32
	var ay, d2, d3, d4, d5, w, hv, d6, hw, d7, hx, hy, j, d8, d9, hz int32
	var ea, hA, eb, hB, hC, x, hD, ec, hE, ed, hF, hG, y, ee, ef, hH int32
	var hI, az, J, eg, eh, ei, ej, hJ, ek, bA, hK, el, em, K, aj, ak int32
	var en, eo, l, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, hL int32
	var hM, aA, eB, eC, eD, eE, aB, aC, g, eF, hN, hO, aD, eG, eH, eI int32
	var eJ, hP, hQ, hR, eK, hS, bB, hT, al, eL, eM, hU, hV, hW, eN, z int32
	var hX, hY, bC, bD, eO, eP, eQ, eR, Y, eS, am, eT, aE, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, aF, an, ao, aG, e7, e8 int32
	var aH, aI, aJ, L, N, O, e9, fa, A, B, fb, fc, fd, fe, e, f int32
	var ff, ap, bE, fg, fh, bF, aK, fi, fj, fk, aL, aM, hZ, h0, h1, aN int32
	var bG, aO, fl, fm, fn, fo, fp int32
	var aq, h2, h3, h4, h5, h6 int64
	_, _, _ = fU, fX, h1
	fq = m.G0
	b = fq - 160
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	P = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	h2 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	if l3 == 0 {
		goto A
	}
	ar = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < ar {
		aN = ar
		goto m
	}
	if aP == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 9:
		goto K
	case 10:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 10582
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 24710
	fU = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aP
	}
	cz = Z + 5792
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	if l2 < 4 {
		goto aR
	}
	cA = 10
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	fV = m.G10
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, Z+98279, b)
	a = m.M
	aN = 0
m:
	bG = aN
aT:
	aO = *(*int32)(unsafe.Add(a, uint32(b+112+bG)))
	if aO == 0 {
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fl {
		goto n
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fm
	if fm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
n:
	fn = bG + 4
	if fn != 40 {
		bG = fn
		goto aT
	}
	fo = m.G1
	Fn8843(m, fo+10561, 220, fo+1735)
	a = m.M
	fp = 0
aU:
	m.G0 = b + 160
	return fp
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 10582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM + 24710
	hZ = m.G10
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, aM+98279, b+32)
	a = m.M
	aN = ar
	goto m
c:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
aV:
	cC = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[85])))
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[86])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bj, f1)
	a = m.M
	if aa == 0 {
		goto aW
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cD {
		n = aa
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD + 1
	n = aa
L:
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f6 = m.G43
	if f5 == f6 {
		goto aX
	}
	ab = n
	W = 0
	cK = b + 64 | 4
	cL = -2147483644
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	au = Fn8842(m, ab, cK, cL)
	a = m.M
	if W == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	cO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cO {
		goto M
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP
	if cP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
M:
	if au != 0 {
		goto aZ
	}
	e = c
	f = 223
a:
	ff = m.G1
	Fn8843(m, ff+10561, f, ff+1735)
	a = m.M
	ap = e
	bE = 0
N:
	fg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fg {
		goto O
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fh
	if fh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	bF = 0
a0:
	aK = *(*int32)(unsafe.Add(a, uint32(b+112+bF)))
	if aK == 0 {
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		goto p
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fj
	if fj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	fk = bF + 4
	if fk != 40 {
		bF = fk
		goto a0
	}
	fp = bE
	goto aU
A:
	switch l2 + -4 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto a1
	default:
		goto aO
	}
B:
	a0 = 0
	fs = m.G1
	ft = Fn8889(m, l3, l1+l2<<2, b+64, a0, b+112, l2, aP, fs+10582, a0)
	a = m.M
	if ft < a0 {
		aN = ar
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bR != 0 {
		Q = bR
		goto a2
	}
	fu = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[84])))
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bS + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	Q = as
a2:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bT != 0 {
		R = bT
		goto a4
	}
	fv = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < bU {
		goto a5
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = bU + 1
a5:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	R = bV
a4:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bW != 0 {
		S = bW
		goto a6
	}
	fx = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < bX {
		goto a7
	}
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = bX + 1
a7:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	S = bY
a6:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bZ != 0 {
		T = bZ
		goto a8
	}
	fz = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < b0 {
		goto a9
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = b0 + 1
a9:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1
	T = b1
a8:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b2 != 0 {
		U = b2
		goto ba
	}
	fB = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < b3 {
		goto bb
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = b3 + 1
bb:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b4
	U = b4
ba:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b5 != 0 {
		V = b5
		goto bc
	}
	fD = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < b6 {
		goto bd
	}
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(fE))) = b6 + 1
bd:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	V = b7
bc:
	if 3 < uint32(l2) {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fF != 0 {
		goto be
	}
	aL = l2
	goto f
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	goto B
D:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bP {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bP + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	goto C
E:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bO {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bO + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	goto D
F:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bN {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bN + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	goto E
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bM {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	goto F
H:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bL + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	goto G
I:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bK + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	goto H
J:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bJ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bJ + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	goto I
K:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	goto J
aN:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bH {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bH + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aQ
	goto K
be:
	a1 = l2 + 1
	if a1 == 4 {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b+112+a1<<2)))
	if fG == 0 {
		aL = a1
		goto f
	}
	a2 = l2 + 2
	if a2 == 4 {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b+112+a2<<2)))
	if fH == 0 {
		aL = a2
		goto f
	}
	a3 = l2 + 3
	if a3 == 4 {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b+112+a3<<2)))
	if fI == 0 {
		aL = a3
		goto f
	}
	d = Q
	C = V
	D = R
	E = S
	F = T
	G = U
	goto c
P:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ce {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ce + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cf {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cf + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cg + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ch {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ch + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		be = ci
		goto bt
	}
	fJ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[84])))
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cj {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cj + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	be = at
bt:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ck != 0 {
		bf = ck
		goto bv
	}
	fK = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cl {
		goto bw
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = cl + 1
bw:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cm
	bf = cm
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cn != 0 {
		bg = cn
		goto bx
	}
	fM = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < co {
		goto by
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = co + 1
by:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	bg = cp
bx:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cq != 0 {
		bh = cq
		goto bz
	}
	fO = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cr {
		goto bA
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = cr + 1
bA:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cs
	bh = cs
bz:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ct != 0 {
		bi = ct
		goto bB
	}
	fQ = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < cu {
		goto bC
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = cu + 1
bC:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	bi = cv
bB:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cw != 0 {
		d = be
		C = cw
		D = bf
		E = bg
		F = bh
		G = bi
		goto c
	}
	fS = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < cx {
		goto bD
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = cx + 1
bD:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cy
	d = be
	C = cy
	D = bf
	E = bg
	F = bh
	G = bi
	goto c
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cd + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	goto P
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cc {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cc + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	goto Q
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cb {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cb + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	goto R
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ca {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ca + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	goto S
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b9 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b9 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	goto T
a1:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b8 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	goto U
aP:
	cz = Z + 6863
	goto aQ
aR:
	cA = 4
	goto aS
aW:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto V
	}
	f2 = m.G11
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cE, f3)
	a = m.M
	if f4 != 0 {
		goto bK
	}
	e = c
	f = 223
	goto a
V:
	cF = Fn8849(m, bj)
	a = m.M
	if cF != 0 {
		n = cF
		goto L
	}
	e = c
	f = 223
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aX:
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cG {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cG + 1
bL:
	cH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cH {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cH + 1
bM:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto W
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	ab = bk
	W = bl
	cK = b + 64
	cL = 5
	goto aY
aZ:
	cQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	f7 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[84])))
	f8 = m.G5
	if ac != f8 {
		goto bN
	}
	f9 = m.G5
	if d != f9 {
		goto g
	}
q:
	cW = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[85])))
	bo = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[87])))
	gk = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bo, gk)
	a = m.M
	if ad == 0 {
		goto bO
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		w = ad
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cX + 1
	w = ad
Y:
	hv = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[88])))
	hw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d7 == 0 {
		goto bP
	}
	hx = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, w, d6)
	a = m.M
	j = hx
bQ:
	if j != 0 {
		goto bR
	}
	e5 = w
	e6 = 0
bS:
	aF = e5
	an = 225
	ao = e6
bT:
	aG = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		aH = aG
		aI = an
		aJ = ao
		goto r
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	if e8 != 0 {
		aH = aG
		aI = an
		aJ = ao
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	if ao != 0 {
		L = aG
		N = an
		O = ao
		goto e
	}
	A = aG
	B = an
h:
	if A == 0 {
		e = c
		f = B
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fb {
		e = c
		f = B
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fc
	if fc != 0 {
		e = c
		f = B
		goto a
	}
	fd = A
	fe = B
bU:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	e = c
	f = fe
	goto a
e:
	e9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e9 {
		A = L
		B = N
		goto h
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fa
	if fa != 0 {
		A = L
		B = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	A = L
	B = N
	goto h
r:
	if aJ == 0 {
		A = aH
		B = aI
		goto h
	}
	L = aH
	N = aI
	O = aJ
	goto e
s:
	e = g
	f = 239
	goto a
bV:
	L = y
	N = 225
	O = j
	goto e
bW:
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e3 {
		goto Z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e4
	if e4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	L = y
	N = 225
	O = az
	goto e
b:
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eF {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eF + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aD = m.Env.PyObject_VectorcallMethod(m, hO, b+64, int32(-2147483646), int32(0))
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eG {
		goto aa
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eH
	if eH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if aD != 0 {
		goto bY
	}
	e = g
	f = 237
	goto a
i:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	g = aC
	goto b
bZ:
	gp = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[90])))
	gq = m.G5
	if ae != gq {
		goto b0
	}
	gr = m.G5
	if d != gr {
		goto j
	}
t:
	c4 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[85])))
	br = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[87])))
	gC = *(*int32)(unsafe.Add(a, uint32(br)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gB, br, gC)
	a = m.M
	if af == 0 {
		goto b1
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c5 {
		u = af
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c5 + 1
	u = af
ab:
	hl = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[91])))
	hm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dE == 0 {
		goto b2
	}
	hn = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, u, dD)
	a = m.M
	v = hn
b3:
	if v != 0 {
		goto b4
	}
	aF = u
	an = 231
	ao = 0
	goto bT
ac:
	if cV == 0 {
		goto bZ
	}
	goto q
g:
	cS = 224
	o = m.Env.PyObject_RichCompare(m, d, ac, int32(2))
	a = m.M
	if o == 0 {
		e = c
		f = cS
		goto a
	}
	ge = m.G31
	if o == ge {
		goto ad
	}
	gf = m.G30
	if o == gf {
		goto ad
	}
	gg = m.G5
	if o != gg {
		goto b5
	}
ad:
	gh = m.G31
	bn = base.B2i32(o == gh)
b6:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto ae
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ae:
	if bn < 0 {
		e = c
		f = cS
		goto a
	}
	cV = bn
	goto ac
bN:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = m.G35
	if bm == ga {
		goto g
	}
	gb = m.G36
	if bm != gb {
		goto b7
	}
	if d == ac {
		goto q
	}
	goto g
b7:
	gc = m.G17
	if bm != gc {
		goto g
	}
	if d == ac {
		goto q
	}
	gd = m.Env.PyUnicode_Equal(m, d, ac)
	a = m.M
	cV = base.B2i32(gd != 0)
	goto ac
b5:
	gi = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bn = gi
	goto b6
bO:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto af
	}
	gl = m.G11
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cY, gm)
	a = m.M
	if gn != 0 {
		goto b8
	}
	e = c
	f = 225
	goto a
af:
	cZ = Fn8849(m, bo)
	a = m.M
	if cZ != 0 {
		w = cZ
		goto Y
	}
	e = c
	f = 225
	goto a
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
b9:
	gG = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[92])))
	gH = m.G5
	if ag != gH {
		goto ca
	}
	gI = m.G5
	if d != gI {
		goto k
	}
u:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
cb:
	dd = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	av = m.Env.PyObject_VectorcallMethod(m, gT, b+64, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto ag
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if av != 0 {
		goto cc
	}
	e = c
	f = 234
	goto a
ah:
	if c3 == 0 {
		goto b9
	}
	goto t
j:
	c0 = 227
	p = m.Env.PyObject_RichCompare(m, d, ae, int32(2))
	a = m.M
	if p == 0 {
		e = c
		f = c0
		goto a
	}
	gw = m.G31
	if p == gw {
		goto ai
	}
	gx = m.G30
	if p == gx {
		goto ai
	}
	gy = m.G5
	if p != gy {
		goto cd
	}
ai:
	gz = m.G31
	bq = base.B2i32(p == gz)
ce:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	if bq < 0 {
		e = c
		f = c0
		goto a
	}
	c3 = bq
	goto ah
b0:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gs = m.G35
	if bp == gs {
		goto j
	}
	gt = m.G36
	if bp != gt {
		goto cf
	}
	if d == ae {
		goto t
	}
	goto j
cf:
	gu = m.G17
	if bp != gu {
		goto j
	}
	if d == ae {
		goto t
	}
	gv = m.Env.PyUnicode_Equal(m, d, ae)
	a = m.M
	c3 = base.B2i32(gv != 0)
	goto ah
cd:
	gA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bq = gA
	goto ce
b1:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto ak
	}
	gD = m.G11
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, c6, gE)
	a = m.M
	if gF != 0 {
		goto cg
	}
	e = c
	f = 231
	goto a
ak:
	c7 = Fn8849(m, br)
	a = m.M
	if c7 != 0 {
		u = c7
		goto ab
	}
	e = c
	f = 231
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
ch:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		aw = bu
		goto ci
	}
	di = bu + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	aw = di
ci:
	gU = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[95])))
	gV = m.G5
	if ah != gV {
		goto cj
	}
	gW = m.G5
	if d != gW {
		goto l
	}
	ai = aw
v:
	if 1073741823 < ai {
		goto w
	}
	dq = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	g9 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[94])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if ds == 0 {
		goto ck
	}
	hb = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, c, dr)
	a = m.M
	i = hb
cl:
	if i != 0 {
		goto cm
	}
	e = c
	f = 236
	goto a
al:
	if db == 0 {
		goto ch
	}
	goto u
k:
	c8 = 233
	q = m.Env.PyObject_RichCompare(m, d, ag, int32(2))
	a = m.M
	if q == 0 {
		e = c
		f = c8
		goto a
	}
	gN = m.G31
	if q == gN {
		goto am
	}
	gO = m.G30
	if q == gO {
		goto am
	}
	gP = m.G5
	if q != gP {
		goto cn
	}
am:
	gQ = m.G31
	bt = base.B2i32(q == gQ)
co:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c9 {
		goto an
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = da
	if da != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	if bt < 0 {
		e = c
		f = c8
		goto a
	}
	db = bt
	goto al
ca:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gJ = m.G35
	if bs == gJ {
		goto k
	}
	gK = m.G36
	if bs != gK {
		goto cp
	}
	if d == ag {
		goto u
	}
	goto k
cp:
	gL = m.G17
	if bs != gL {
		goto k
	}
	if d == ag {
		goto u
	}
	gM = m.Env.PyUnicode_Equal(m, d, ag)
	a = m.M
	db = base.B2i32(gM != 0)
	goto al
cn:
	gR = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bt = gR
	goto co
cc:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		g = av
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh == 0 {
		aB = c
		aC = av
		goto i
	}
	g = av
	goto b
d:
	dB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dB {
		e = c
		f = t
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dC
	if dC == 0 {
		fd = s
		fe = t
		goto bU
	}
	e = c
	f = t
	goto a
ao:
	if dm == 0 {
		goto cq
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = g6
	goto v
l:
	dj = 235
	r = m.Env.PyObject_RichCompare(m, d, ah, int32(2))
	a = m.M
	if r != 0 {
		goto cr
	}
	s = d
	t = dj
	goto d
cj:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = m.G35
	if bv == gX {
		goto l
	}
	gY = m.G36
	if bv != gY {
		goto cs
	}
	if d == ah {
		ai = aw
		goto v
	}
	goto l
cs:
	gZ = m.G17
	if bv != gZ {
		goto l
	}
	if d == ah {
		ai = aw
		goto v
	}
	g0 = m.Env.PyUnicode_Equal(m, d, ah)
	a = m.M
	dm = base.B2i32(g0 != 0)
	goto ao
cr:
	g1 = m.G31
	if r == g1 {
		goto ap
	}
	g2 = m.G30
	if r == g2 {
		goto ap
	}
	g3 = m.G5
	if r != g3 {
		goto ct
	}
ap:
	g4 = m.G31
	bw = base.B2i32(r == g4)
cu:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	if 0 <= bw {
		dm = bw
		goto ao
	}
	s = d
	t = dj
	goto d
ct:
	g5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bw = g5
	goto cu
cq:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[96])))
	dn = Fn8908(m, d, g8)
	a = m.M
	if !(0 <= dn) {
		s = d
		t = 235
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	if dn != 0 {
		goto w
	}
	g = c
	goto b
ck:
	hc = m.Env.PyObject_GetAttr(m, c, dr)
	a = m.M
	i = hc
	goto cl
cm:
	hd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[97])))
	he = *(*int32)(unsafe.Add(a, uint32(i)+4))
	du = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if du == 0 {
		goto cv
	}
	bx = 236
	hf = m.G1
	hg = m.Env.Py_EnterRecursiveCall(m, hf+15237)
	a = m.M
	if hg != 0 {
		s = i
		t = bx
		goto d
	}
	dv = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, i, dt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dv != 0 {
		ax = dv
		goto as
	}
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh != 0 {
		s = i
		t = bx
		goto d
	}
	hi = m.G1
	hj = m.G12
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+46857)
	a = m.M
	s = i
	t = bx
	goto d
as:
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		g = ax
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		g = ax
		goto b
	}
	aB = c
	aC = ax
	goto i
cv:
	dw = m.Env.PyObject_Call(m, i, dt, int32(0))
	a = m.M
	if dw != 0 {
		ax = dw
		goto as
	}
	s = i
	t = 236
	goto d
b2:
	ho = m.Env.PyObject_GetAttr(m, u, dD)
	a = m.M
	v = ho
	goto b3
b4:
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto au
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	if dG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	hp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hq = m.G43
	if hp == hq {
		goto cw
	}
	X = v
	H = 0
	dL = b + 64 | 4
	dM = -2147483647
cx:
	hr = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hr
	dN = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	hs = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[98])))
	if I == 0 {
		dW = X
		dX = H
		goto cy
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dO + 1
cz:
	k = m.Env.PyObject_Vectorcall(m, X, dL, dM, I)
	a = m.M
	if H == 0 {
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dP {
		goto x
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dQ
	if dQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	dT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dT {
		goto aw
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dU
	if dU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	if k != 0 {
		goto cA
	}
	dV = 0
	dW = dV
	dX = dV
cy:
	aH = dW
	aI = 231
	aJ = dX
	goto r
cw:
	by = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dH {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dH + 1
cB:
	dI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dI {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dI + 1
cC:
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dJ {
		goto ax
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dK
	if dK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	X = by
	H = bz
	dL = b + 64
	dM = 2
	goto cx
cA:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto ay
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d0 + 1
cD:
	d1 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ay = m.Env.PyObject_VectorcallMethod(m, hu, b+64, int32(-2147483646), int32(0))
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	if ay == 0 {
		e = k
		f = 232
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d4 {
		g = ay
		goto b
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d5
	if d5 == 0 {
		aB = k
		aC = ay
		goto i
	}
	g = ay
	goto b
bP:
	hy = m.Env.PyObject_GetAttr(m, w, d6)
	a = m.M
	j = hy
	goto bQ
bR:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto aA
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	hz = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[99])))
	hA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if eb == 0 {
		goto cE
	}
	hB = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, h, ea)
	a = m.M
	x = hB
cF:
	if x != 0 {
		goto cG
	}
	L = 0
	N = 225
	O = j
	goto e
cE:
	hC = m.Env.PyObject_GetAttr(m, h, ea)
	a = m.M
	x = hC
	goto cF
cG:
	hD = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[100])))
	hE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if ed == 0 {
		goto cH
	}
	hF = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, x, ec)
	a = m.M
	y = hF
cI:
	if y == 0 {
		e5 = x
		e6 = j
		goto bS
	}
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto aB
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	hH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hI = m.G43
	if hH != hI {
		goto cJ
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eg {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eg + 1
cK:
	eh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eh {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eh + 1
cL:
	ei = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ei {
		goto aC
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ej
	if ej != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	hJ = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[101])))
	if ek == 0 {
		goto bW
	}
	em = b + 64
	K = ek
	aj = az
	ak = J
	en = 2
cM:
	eo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eo {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eo + 1
cN:
	l = m.Env.PyObject_Vectorcall(m, aj, em, en, K)
	a = m.M
	if ak == 0 {
		goto y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ep {
		goto y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eq
	if eq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < er {
		goto aD
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = es
	if es != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aE
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aE:
	ev = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ev {
		goto aF
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ew
	if ew != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	if l != 0 {
		goto cO
	}
	e = c
	f = 225
	goto a
cH:
	hG = m.Env.PyObject_GetAttr(m, x, ec)
	a = m.M
	y = hG
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	hK = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[101])))
	if el == bA {
		goto bV
	}
	em = b + 68
	K = el
	aj = j
	ak = bA
	en = -2147483647
	goto cM
cO:
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		goto aG
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ey
	if ey != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ez + 1
cP:
	eA = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aA = m.Env.PyObject_VectorcallMethod(m, hM, b+64, int32(-2147483646), int32(0))
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto aH
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	if aA == 0 {
		e = l
		f = 226
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eD {
		g = aA
		goto b
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eE
	if eE != 0 {
		g = aA
		goto b
	}
	aB = l
	aC = aA
	goto i
bY:
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aI:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[102])))
	hR = m.Env.PyObject_SetItem(m, h, hQ, d)
	a = m.M
	if !(0 <= hR) {
		e = g
		f = 238
		goto a
	}
	eK = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[85])))
	bB = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[103])))
	hT = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hS, bB, hT)
	a = m.M
	if al == 0 {
		goto cQ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eL {
		z = al
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eL + 1
	z = al
aJ:
	hX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hY = m.G43
	if hX == hY {
		goto cR
	}
	Y = 0
	eS = b + 64 | 4
	am = z
	eT = -2147483643
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aE = Fn8842(m, am, eS, eT)
	a = m.M
	if Y == 0 {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eU {
		goto z
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eV
	if eV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto aK
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aK:
	if aE == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aL:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if e1 <= 1073741823 {
		goto cT
	}
	ap = g
	bE = e0
	goto N
cQ:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto cU
	}
	hU = m.G11
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, eM, hV)
	a = m.M
	if hW == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	eN = Fn8849(m, bB)
	a = m.M
	if eN == 0 {
		goto s
	}
	z = eN
	goto aJ
cR:
	bC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eO {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eO + 1
cV:
	eP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eP {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eP + 1
cW:
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto aM
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eR
	if eR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aM:
	Y = bD
	eS = b + 64
	am = bC
	eT = 6
	goto cS
cT:
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	ap = g
	bE = e2
	goto N
}
func Fn9578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, y, Z, j, z, p, A, q, B, r, aa, ab, s, C, t int32
	var D, k, ac, ad, ae, u, af, ag, E, v, w, F, ah, G, H, x int32
	var c, d, ai, aj, ak, al, I, am, e, f, J, an, ao, ap, K, g int32
	var L, aq, N, ar, O, P, Q, R, S, h, l, as, at, au, n, T int32
	var U, o, V, W, X, i int32
	var av int64
	_, _ = ae, au
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 14793
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+98279, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	X = m.G1
	Fn9448(m, X+14761, 221, X+741)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if n == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 14793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24710
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+98279, b+32)
	a = m.M
	goto c
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
b:
	am = m.G17
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < J {
		goto q
	}
	an = m.G17
	*(*int32)(unsafe.Add(a, uint32(an))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[106])))
	K = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	g = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483645), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		goto j
	}
	aq = m.G17
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = N
	if N != 0 {
		goto j
	}
	ar = m.G17
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	if g != 0 {
		goto r
	}
	O = m.G1
	Fn9448(m, O+14761, 223, O+741)
	a = m.M
r:
	if f == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if e == 0 {
		i = g
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto e
k:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto s
	}
	v = l2
	w = b + 56 + l2<<2
	F = E
t:
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if ah == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto t
	}
	x = G
s:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 56 + x<<2
u:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto v
	}
	h = c + 1
	goto a
l:
	u = 0
	af = m.G1
	ag = Fn9537(m, l3, z, b+64, u, b+56, l2, j, af+14793, u)
	a = m.M
	if ag < u {
		goto c
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	r = 0
	aa = m.G1
	ab = Fn9537(m, l3, z, b+64, r, b+56, l2, j, aa+14793, r)
	a = m.M
	if ab < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto i
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto u
	}
	goto b
	goto b
}
func Fn9924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e4, b, bn, e5, ad, bo, aF, bp, aG, bq, aH, e6, e7, aI, br, aJ int32
	var bs, ae, e8, e9, fa, aK, fb, fc, bt, aL, aM, bu, fd, bv, bw, aN int32
	var A, B, fe, ff, fg, fh, bx, d, j, k, by, fi, bz, bA, fj, fk int32
	var bB, K, bC, bD, fl, bE, bF, bG, fm, bH, fn, bI, fo, fp, fq, fr int32
	var bJ, bK, fs, bL, bM, aO, bN, bO, ft, aP, fu, L, bP, bQ, fv, fw int32
	var fx, bR, aQ, N, bS, bT, bU, bV, bW, bX, fy, aR, fz, O, bY, bZ int32
	var fA, fB, fC, b0, aS, o, fD, fE, af, ag, b1, b2, b3, b4, C, b5 int32
	var P, b6, aT, b7, b8, b9, ca, cb, aU, cc, cd, ce, cf, cg, c, fF int32
	var ch, fG, ci, fH, fI, cj, ck, cl, fJ, fK, cm, fL, cn, fM, co, fN int32
	var fO, l, fP, cp, fQ, cq, fR, fS, cr, fT, fU, fV, fW, cs, ct, aV int32
	var ah, cu, cv, cw, cx, aW, fX, fY, cy, fZ, cz, f0, cA, f1, f2, n int32
	var aX, p, cB, aY, f3, f4, D, cC, cD, cE, aZ, f5, f6, f7, cF, cG int32
	var f8, cH, f9, cI, ga, gb, a0, gc, gd, ge, gf, cJ, a1, ai, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, a2, gg, gh, E, cS, cT, cU, cV, cW, gi int32
	var gj, Q, cX, cY, cZ, c0, a3, c1, c2, c3, c4, a4, gk, gl, F, c5 int32
	var c6, c7, c8, c9, da, db, dc, a5, dd, gm, de, gn, df, gp, gq, q int32
	var dg, gr, gs, r, dh, di, dj, dk, a6, gt, dl, gu, dm, gv, gw, dn int32
	var do, dp, dq, gx, gy, dr, ds, dt, du, a7, gz, gA, i, dv, dw, dx int32
	var R, dy, gB, gC, G, H, dz, dA, a8, a9, dB, dC, aj, s, S, ak int32
	var al, dD, dE, dF, dG, dH, T, gD, gE, gF, I, gG, gH, gI, ba, dI int32
	var gJ, dJ, gK, gL, e, gM, gN, gO, gP, dK, dL, dM, U, gQ, dN, gR int32
	var dO, gS, gT, t, gU, bb, gV, gW, dP, dQ, dR, dS, dT, am, gX, gY int32
	var gZ, dU, bc, g0, g1, g2, dV, dW, g3, dX, g4, dY, g5, g6, J, dZ int32
	var g7, g8, d0, d1, d2, d3, d4, d5, d6, g9, ha, hb, hc, hd, he, u int32
	var d7, hf, hg, d8, v, d9, ea, eb, hh, ec, hi, ed, hj, hk, ee, ef int32
	var eg, eh, ei, ej, hl, hm, ek, V, el, em, en, eo, an, hn, ho, hp int32
	var hq, hr, hs, bd, be, ep, eq, er, es, bf, bg, ht, hu, hv, w, x int32
	var y, hw, hx, hy, W, X, bh, bi, bj, et, eu, f, g, h, ev, ao int32
	var ap, aq, ar, as, at, ew, ex, Y, ey, ez, eA, eB, au, eC, eD, av int32
	var eE, eF, aw, eG, eH, ax, eI, eJ, ay, eK, eL, eM, eN, eO, eP, bk int32
	var Z, aa, eQ, eR, eS, eT, hz, az, bl, bm, eU, z, aA, eV, eW, aB int32
	var eX, eY, ab, aC, hA, hB, hC, aD, eZ, e0, aE, e1, e2, e3, ac int32
	var hD int64
	_, _ = fa, hC
	e4 = m.G0
	b = e4 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bn = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e5
	hD = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hD
	if l3 == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto e
	}
	if ad == 0 {
		goto C
	}
	bo = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto D
	case 2:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 13826
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 24710
	e8 = m.G10
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, ae+98279, b)
	a = m.M
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE == 0 {
		goto j
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e1 {
		goto j
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e2
	if e2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
j:
	e3 = m.G1
	Fn9771(m, e3+13804, 363, e3+2156)
	a = m.M
	ac = 0
g:
	m.G0 = b + 128
	return ac
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eZ {
		goto f
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e0
	if e0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 13826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 24710
	hA = m.G10
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, aC+98279, b+32)
	a = m.M
	goto e
aA:
	ab = A + 2
	goto c
aB:
	ab = A + 3
	goto c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = by + 1
aC:
	fi = m.G5
	if j != fi {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aE:
	bA = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bB = 0
	K = m.Env.PyObject_VectorcallMethod(m, fk, b+64, int32(-2147483646), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto E
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fl = m.G5
	if K != 0 {
		goto aF
	}
	f = bB
	g = fl
	h = 378
a:
	ev = 0
	ao = f
	ap = g
	aq = h
	ar = ev
	as = ev
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if at == 0 {
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ew {
		goto l
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ex
	if ex != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	Y = ao
	ey = ap
	ez = ar
	eA = as
	eB = aq
aG:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == 0 {
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eC {
		goto m
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eD
	if eD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eE {
		goto n
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eF
	if eF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw == 0 {
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eG {
		goto o
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eH
	if eH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto p
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eI {
		goto p
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eJ
	if eJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ay == 0 {
		goto q
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eK {
		goto q
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eL
	if eL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
q:
	if Y == 0 {
		goto r
	}
	eM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eM {
		goto r
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eN
	if eN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	eO = m.G1
	Fn9771(m, eO+13804, eB, eO+2156)
	a = m.M
	eP = 0
	bk = ey
	Z = ez
	aa = eA
aH:
	if Z == 0 {
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eQ {
		goto s
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eR
	if eR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if aa == 0 {
		goto t
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eS {
		goto t
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eT
	if eT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	hz = *(*int32)(unsafe.Add(a, uint32(bk)))
	az = eP
	bl = bk
	bm = hz
aI:
	if 1073741823 < bm {
		z = az
		goto u
	}
	eU = bm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eU
	if eU != 0 {
		z = az
		goto u
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	z = az
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA == 0 {
		goto v
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eV {
		goto v
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eW
	if eW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB == 0 {
		ac = z
		goto g
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eX {
		ac = z
		goto g
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eY
	if eY != 0 {
		ac = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ac = z
	goto g
F:
	bt = (2 - l2) & 3
	if bt == 0 {
		aN = l2
		goto aJ
	}
	aL = l2
	aM = b + 56 + l2<<2
	bu = bt
aK:
	fd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if fd == 0 {
		ab = aL
		goto c
	}
	bv = aL + 1
	bw = bu + -1
	if bw != 0 {
		aL = bv
		aM = aM + 4
		bu = bw
		goto aK
	}
	aN = bv
aJ:
	if uint32(l2+1) < 3 {
		goto h
	}
	A = aN
	B = b + 56 + aN<<2
aL:
	fe = *(*int32)(unsafe.Add(a, uint32(B)))
	if fe == 0 {
		ab = A
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ff != 0 {
		goto aM
	}
	ab = A + 1
	goto c
ax:
	aK = 0
	fb = m.G1
	fc = Fn9873(m, l3, bo, b+64, aK, b+56, l2, ad, fb+13826, aK)
	a = m.M
	if fc < aK {
		goto e
	}
	goto F
C:
	if l2 != 2 {
		goto az
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < br {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = br + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	goto h
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bq + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = 0
	e6 = m.G1
	e7 = Fn9873(m, l3, bo, b+64, aH, b+56, l2, ad, e6+13826, aH)
	a = m.M
	if e7 < aH {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	goto D
aM:
	fg = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if fg == 0 {
		goto aA
	}
	fh = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if fh == 0 {
		goto aB
	}
	bx = A + 4
	if bx != 2 {
		A = bx
		B = B + 16
		goto aL
	}
	goto h
aD:
	bO = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[111])))
	aP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[112])))
	fu = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ft, aP, fu)
	a = m.M
	if L == 0 {
		goto aR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bP + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	N = L
aT:
	bS = m.Env.PyObject_IsInstance(m, j, N)
	a = m.M
	if bS != -1 {
		goto aU
	}
	cc = 0
	cd = 381
aV:
	ce = 0
	ao = cc
	ap = j
	aq = cd
	ar = ce
	as = ce
	goto k
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	fm = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[113])))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(fn)+76))
	if bI == bG {
		goto aW
	}
	fo = m.G5
	fp = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, d, bH, fo)
	a = m.M
	bJ = fp
aX:
	bK = 0
	fs = m.G5
	if bK <= bJ {
		goto aY
	}
	f = bK
	g = fs
	h = 379
	goto a
aW:
	fq = m.G5
	fr = m.Env.PyObject_SetAttr(m, d, bH, fq)
	a = m.M
	bJ = fr
	goto aX
aY:
	bL = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		z = bL
		goto u
	}
	aO = m.G5
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bN
	az = aO
	bl = aO
	bm = bN
	goto aI
H:
	f = eu
	g = c
	h = 388
	goto a
w:
	et = 0
	Y = et
	ey = bh
	ez = bi
	eA = et
	eB = bj
	goto aG
aR:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto I
	}
	fv = m.G11
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, bQ, fw)
	a = m.M
	if fx != 0 {
		goto aZ
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	bh = j
	bi = bR
	bj = 381
	goto w
I:
	aQ = Fn9774(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	if aQ != 0 {
		N = aQ
		goto aT
	}
	bh = j
	bi = 0
	bj = 381
	goto w
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
J:
	fF = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[113])))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fG)+76))
	if ci == 0 {
		goto a0
	}
	fH = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, d, ch, c)
	a = m.M
	cj = fH
a1:
	ck = 0
	if ck <= cj {
		goto a2
	}
	f = ck
	g = c
	h = 383
	goto a
a3:
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cf {
		goto K
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cg
	if cg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c = aT
	goto J
aU:
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto L
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	if bS != bV {
		c = j
		goto J
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bW
	bX = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[111])))
	aR = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[112])))
	fz = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, fy, aR, fz)
	a = m.M
	if O == bW {
		goto a4
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bY + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	o = O
a6:
	fD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fE = m.G43
	if fD == fE {
		goto a7
	}
	C = 0
	b5 = b + 68
	P = o
	b6 = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	aT = Fn9763(m, P, b5, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	if C == 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto x
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if aT != 0 {
		goto a3
	}
	aU = b9
N:
	cc = aU
	cd = 382
	goto aV
a4:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto O
	}
	fA = m.G11
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, bZ, fB)
	a = m.M
	if fC != 0 {
		goto a9
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b0
	aU = b0
	goto N
O:
	aS = Fn9774(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	if aS != 0 {
		o = aS
		goto a6
	}
	aU = 0
	goto N
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
a7:
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b1 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b1 + 1
ba:
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b2 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b2 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	C = af
	b5 = b + 64
	P = ag
	b6 = 2
	goto a8
a0:
	fI = m.Env.PyObject_SetAttr(m, d, ch, c)
	a = m.M
	cj = fI
	goto a1
a2:
	cl = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[114])))
	cm = m.Env.PySequence_Contains(m, d, fK)
	a = m.M
	if !(cl <= cm) {
		f = cl
		g = c
		h = 384
		goto a
	}
	if cm != 0 {
		goto Q
	}
	fL = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[115])))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if co == 0 {
		goto bc
	}
	fN = m.T0[co].(func(*base.Module, int32, int32) int32)(m, d, cn)
	a = m.M
	l = fN
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto be
	}
	W = 0
	X = 385
i:
	bh = c
	bi = W
	bj = X
	goto w
Q:
	aW = 0
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[116])))
	cy = m.Env.PySequence_Contains(m, d, fY)
	a = m.M
	if aW <= cy {
		goto bf
	}
	f = aW
	g = c
	h = 386
	goto a
bc:
	fO = m.Env.PyObject_GetAttr(m, d, cn)
	a = m.M
	l = fO
	goto bd
be:
	fP = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[117])))
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if cq == 0 {
		goto bg
	}
	fR = m.G1
	fS = m.Env.Py_EnterRecursiveCall(m, fR+15237)
	a = m.M
	if fS != 0 {
		goto R
	}
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, l, cp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cr != 0 {
		ah = cr
		goto S
	}
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT != 0 {
		goto R
	}
	fU = m.G1
	fV = m.G12
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.Env.PyErr_SetString(m, fW, fU+46857)
	a = m.M
R:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	f = cs
	g = c
	h = 385
	goto a
S:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto Q
bg:
	ct = 0
	aV = m.Env.PyObject_Call(m, l, cp, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	if aV != 0 {
		ah = aV
		goto S
	}
	f = ct
	g = c
	h = 385
	goto a
bf:
	if cy != 0 {
		goto bh
	}
	fZ = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[115])))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cA == 0 {
		goto bi
	}
	f1 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, d, cz)
	a = m.M
	n = f1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	aX = 387
	if n == 0 {
		f = aW
		g = c
		h = aX
		goto a
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	if p != 0 {
		goto bk
	}
	W = 0
	X = 388
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
bl:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, gl, b+64, int32(-2147483647), a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto V
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c7
	c8 = 391
	if F == c7 {
		f = a4
		g = c
		h = c8
		goto a
	}
	c9 = 0
	da = Fn9925(m, c, F)
	a = m.M
	if da < c9 {
		f = c9
		g = c
		h = c8
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto W
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	if da == a5 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
bm:
	gm = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[119])))
	gn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if df == 0 {
		goto bn
	}
	gp = m.T0[df].(func(*base.Module, int32, int32) int32)(m, d, de)
	a = m.M
	q = gp
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	dg = 392
	if q != 0 {
		goto bp
	}
	W = 0
	X = dg
	goto i
Y:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto d
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cR + 1
br:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, gh, b+64, int32(-2147483647), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto Z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	if cT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU
	cV = 390
	if E == cU {
		f = a2
		g = c
		h = cV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	cW = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Q = m.Env.PyObject_VectorcallMethod(m, gj, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto aa
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cZ {
		goto ab
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c0
	if c0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	if Q == a3 {
		f = a3
		g = c
		h = cV
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto d
	}
	c3 = Q
	goto Y
bi:
	f2 = m.Env.PyObject_GetAttr(m, d, cz)
	a = m.M
	n = f2
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
bs:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, f4, b+64, int32(-2147483647), aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	if D == cE {
		eu = aY
		goto H
	}
	aZ = 0
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[109])))
	f7 = m.Env.PyDict_SetItem(m, p, f6, D)
	a = m.M
	if f7 < aZ {
		eu = aZ
		goto H
	}
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	f8 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[121])))
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(f9)+64))
	if cI == 0 {
		goto bt
	}
	ga = m.G1
	gb = m.Env.Py_EnterRecursiveCall(m, ga+15237)
	a = m.M
	if gb != 0 {
		goto y
	}
	a0 = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, n, cH, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a0 == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	ai = a0
bv:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto ae
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto d
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP == 0 {
		c3 = ai
		goto Y
	}
	goto d
bt:
	a1 = m.Env.PyObject_Call(m, n, cH, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	if a1 == 0 {
		f = aZ
		g = c
		h = aX
		goto a
	}
	ai = a1
	goto bv
y:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	f = cJ
	g = c
	h = aX
	goto a
bu:
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc != 0 {
		goto y
	}
	gd = m.G1
	ge = m.G12
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	m.Env.PyErr_SetString(m, gf, gd+46857)
	a = m.M
	goto y
X:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[122])))
	dr = m.Env.PySequence_Contains(m, d, gy)
	a = m.M
	if 0 <= dr {
		goto bw
	}
	ds = 0
	ao = ds
	ap = c
	aq = 393
	ar = ds
	as = a5
	goto k
bn:
	gq = m.Env.PyObject_GetAttr(m, d, de)
	a = m.M
	q = gq
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, gs, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dj {
		goto ah
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dk
	if dk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	if r == a6 {
		W = a6
		X = dg
		goto i
	}
	gt = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[119])))
	gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gu)+76))
	if dm == 0 {
		goto bx
	}
	gv = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, d, dl, r)
	a = m.M
	dn = gv
by:
	do = 0
	if do <= dn {
		goto bz
	}
	f = do
	g = c
	h = 392
	goto a
bx:
	gw = m.Env.PyObject_SetAttr(m, d, dl, r)
	a = m.M
	dn = gw
	goto by
bz:
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dp {
		goto ai
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dq
	if dq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto X
bw:
	dt = 0
	if dr != 0 {
		bd = dt
		be = dt
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bA:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, gA, b+64, int32(-2147483647), a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if i != 0 {
		goto bB
	}
	W = a7
	X = 394
	goto i
b:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9893(m, R, hw, hx, hy)
	a = m.M
	ao = w
	ap = c
	aq = x
	ar = i
	as = y
	goto k
A:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9893(m, U, ht, hu, hv)
	a = m.M
	w = bf
	x = bg
	y = e
	goto b
z:
	ep = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < eq {
		es = ep
		goto bC
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(er))) = eq + 1
	es = er
bC:
	eP = es
	bk = c
	Z = be
	aa = bd
	goto aH
bB:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9891(m, R, b+108, b+104, b+100)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dy + 1
bD:
	gB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gC = m.G43
	if gB == gC {
		goto bE
	}
	aj = b + 68
	s = i
	S = dx
	ak = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	al = Fn9763(m, s, aj, ak)
	a = m.M
	Fn9747(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dF
	if al == dF {
		goto bF
	}
	dG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dG {
		goto al
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dH
	if dH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	gD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9747(m, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	gE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9747(m, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	gF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9747(m, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	bd = T
	be = i
	goto z
bE:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dz + 1
bG:
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dA + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	a8 = 2
	a9 = b + 64
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		aj = a9
		s = H
		S = G
		ak = a8
		goto B
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dC
	if dC != 0 {
		aj = a9
		s = H
		S = G
		ak = a8
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aj = a9
	s = H
	S = G
	ak = a8
	goto B
bF:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	gG = m.G10
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = Fn9892(m, R, gH)
	a = m.M
	if gI == 0 {
		w = I
		x = 396
		y = 0
		goto b
	}
	ba = m.G1
	Fn9771(m, ba+13804, 396, ba+2156)
	a = m.M
	Fn9884(m, R, b+120, b+116, b+124)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[119])))
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if dJ == 0 {
		goto bI
	}
	gK = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, d, dI)
	a = m.M
	e = gK
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	if e != 0 {
		goto bK
	}
	w = I
	x = 401
	y = 0
	goto b
bI:
	gL = m.Env.PyObject_GetAttr(m, d, dI)
	a = m.M
	e = gL
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gM = m.G31
	if e == gM {
		goto am
	}
	gN = m.G30
	if e == gN {
		goto am
	}
	gO = m.G5
	if e != gO {
		goto bL
	}
am:
	gP = m.G31
	dM = base.B2i32(e == gP)
bM:
	if dM != 0 {
		goto bN
	}
	u = e
an:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d7 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d8 = 0
	v = m.Env.PyObject_VectorcallMethod(m, hg, b+64, int32(-2147483646), d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto ao
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ea
	if ea != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eb = 407
	if v != 0 {
		goto bP
	}
	w = d8
	x = eb
	y = u
	goto b
bL:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dK <= dL {
		dM = dL
		goto bM
	}
	w = dK
	x = 402
	y = e
	goto b
bN:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9891(m, U, b+96, b+92, b+88)
	a = m.M
	gQ = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[125])))
	gR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if dO == 0 {
		goto bQ
	}
	gS = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, e, dN)
	a = m.M
	t = gS
bR:
	if t != 0 {
		goto bS
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dU = gU
bT:
	Fn9747(m, dU)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	Fn9747(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	g0 = m.G89
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = Fn9892(m, U, g1)
	a = m.M
	if g2 != 0 {
		goto bU
	}
	bf = bc
	bg = 404
	goto A
bQ:
	gT = m.Env.PyObject_GetAttr(m, e, dN)
	a = m.M
	t = gT
	goto bR
bS:
	bb = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[126])))
	dP = Fn9807(m, t, gW, bb)
	a = m.M
	if dP == bb {
		dU = bb
		goto bT
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto ap
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		goto aq
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	gX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9747(m, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	gY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9747(m, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9747(m, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	u = dP
	goto an
bU:
	dV = m.G1
	Fn9771(m, dV+13804, 404, dV+2156)
	a = m.M
	Fn9884(m, U, b+84, b+112, b+80)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dW + 1
bV:
	g3 = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[127])))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dY == 0 {
		goto bW
	}
	g5 = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, c, dX)
	a = m.M
	J = g5
bX:
	dZ = 406
	if J != 0 {
		goto bY
	}
	bf = e
	bg = dZ
	goto A
bW:
	g6 = m.Env.PyObject_GetAttr(m, c, dX)
	a = m.M
	J = g6
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d0 = m.Env.PyObject_VectorcallMethod(m, g8, b+64, int32(-2147483646), int32(0))
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto ar
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	d3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	if d0 == 0 {
		bf = 0
		bg = dZ
		goto A
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9747(m, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ha = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn9747(m, ha)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9747(m, hb)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	he = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9893(m, U, hc, hd, he)
	a = m.M
	u = d0
	goto an
bP:
	hh = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[119])))
	hi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hi)+76))
	if ed == 0 {
		goto bZ
	}
	hj = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, d, ec, v)
	a = m.M
	ee = hj
b0:
	ef = 0
	if ef <= ee {
		goto b1
	}
	w = ef
	x = eb
	y = u
	goto b
bZ:
	hk = m.Env.PyObject_SetAttr(m, d, ec, v)
	a = m.M
	ee = hk
	goto b0
b1:
	eg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eg {
		goto au
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eh
	if eh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ei + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	ej = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ek = 0
	V = m.Env.PyObject_VectorcallMethod(m, hm, b+64, int32(-2147483645), ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		goto av
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if V == 0 {
		w = ek
		x = 408
		y = u
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < en {
		goto aw
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eo
	if eo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	hn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9747(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ho = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9747(m, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	hp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9747(m, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	hq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9893(m, R, hq, hr, hs)
	a = m.M
	bd = u
	be = i
	goto z
}
func Fn9988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hz, b, b5, hA, bG, dj, b6, dk, b7, dl, b8, dm, b9, dn, ca, hB int32
	var hC, cb, do, cc, dp, cd, dq, ce, dr, bH, hD, hE, hF, cf, hG, hH int32
	var ds, dt, cg, du, ch, hI, dv, dw, ci, av, aw, hJ, hK, hL, hM, dx int32
	var dy, c, u, dz, dA, dB, aG, cj, hN, hO, r, dC, dD, hP, aH, hQ int32
	var hR, ck, hS, hT, hU, dE, B, dF, hV, hW, hX, hY, hZ, cl, dG, dH int32
	var dI, h0, aI, dJ, dK, dL, bI, h1, h2, q, dM, dN, S, dO, x, dP int32
	var dQ, dR, dS, dT, dU, h3, ax, dV, h4, h5, dW, E, dX, dY, cm, dZ int32
	var h6, h7, d0, h8, h9, ia, ib, ay, d1, ic, id, aJ, d2, d3, cn, d4 int32
	var d5, d6, y, az, aA, aB, aC, j, k, e, co, cp, cq, cr, cs, ct int32
	var f, ie, d7, ig, d8, ih, ii, s, d9, ij, ik, ea, eb, ec, bJ, il int32
	var ed, ee, cu, im, cv, bK, bL, bM, ef, bN, h, aK, eg, l, v, n int32
	var in, io, eh, ip, cw, ei, cx, ej, cy, ek, cz, el, em, iq, ir, is int32
	var en, eo, it, cA, ep, iu, z, iv, eq, er, iw, ix, T, iy, iz, cB int32
	var cC, es, et, eu, ev, U, ew, aD, ex, iA, V, ey, o, ez, eA, eB int32
	var eC, eD, eE, eF, eG, cD, eH, eI, eJ, iB, eK, iC, eL, iD, iE, eM int32
	var iF, eN, iG, eO, iH, iI, F, iJ, eP, iK, eQ, iL, iM, eR, eS, eT int32
	var eU, G, eV, iN, iO, eW, iP, eX, iQ, iR, eY, eZ, e0, e1, e2, W int32
	var iS, e3, iT, e4, iU, iV, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, C, iW, fg, iX, fh, iY, iZ, fi, i0, i1, aE, fj, i2, i3, i4 int32
	var fk, fl, i5, fm, fn, i6, i7, bO, fo, fp, fq, fr, fs, ft, fu, fv int32
	var cE, cF, cG, cH, X, Y, p, aF, fw, i8, i9, fx, fy, bP, fz, ja int32
	var fA, cI, fB, fC, aL, jb, jc, jd, je, cJ, fD, fE, fF, jf, jg, jh int32
	var bQ, fG, cK, fH, cL, fI, fJ, aM, aN, fK, fL, t, fM, fN, ji, cM int32
	var Z, aO, fO, jj, jk, fP, fQ, fR, fS, fT, i, d, fU, fV, fW, fX int32
	var fY, fZ, jl, jm, A, f0, f1, f2, f3, f4, f5, jn, jo, w, f6, cN int32
	var f7, f8, f9, jp, jq, jr, js, cO, ga, gb, cP, gc, gd, ge, g, gf int32
	var gg, gh, bR, gi, jt, ju, gj, gk, gl, bS, gm, jv, jw, gn, gp, gq int32
	var gr, gs, gt, bT, gu, gv, gw, jx, gx, gy, jy, jz, jA, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, gz, c4, c5, c6, c7 int32
	var c8, gA, gB, gC, gD, gE, gF, gG, gH, bU, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, gI, gJ, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, gK, gL int32
	var H, I, J, K, L, N, O, P, Q, R, c9, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, gM, gN, al, am, an, ao, ap, aq, ar, as int32
	var at, au, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var da, db, dc, dd, de, df, dg, dh, di, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, g2, bw, bx, D, by, bz, bA, bB, bV, bC, g3, g4, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, bW, hh, hi, bX, hj, hk int32
	var bY, hl, hm, bZ, hn, ho, bD, b0, jB, jC, jD, b1, hp, hq, b2, hr int32
	var hs, b3, ht, hu, b4, hv, hw, hx, bE, bF int32
	var hy, jE, jF int64
	_, _, _, _, _, _ = hF, ib, je, jh, jA, jD
	hz = m.G0
	b = hz - 176
	m.G0 = b
	hy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hy
	b5 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hA
	jE = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jF
	if l3 == 0 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto h
	}
	if bG == 0 {
		goto S
	}
	dj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aQ
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH + 9057
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH + 24710
	hD = m.G10
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, bH+98279, b+64)
	a = m.M
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b2 == 0 {
		goto t
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hr {
		goto t
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hs
	if hs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
t:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b3 == 0 {
		goto u
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ht {
		goto u
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hu
	if hu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b4 == 0 {
		goto v
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hv {
		goto v
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hw
	if hw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
v:
	hx = m.G1
	Fn9771(m, hx+9034, 1147, hx+2156)
	a = m.M
	bE = b
	bF = 0
j:
	m.G0 = bE + 176
	return bF
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b1 == 0 {
		goto i
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hp {
		goto i
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hq
	if hq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b0 + 9057
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0 + 24710
	jB = m.G10
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, b0+98279, b+96)
	a = m.M
	goto h
aT:
	bD = aw + 2
	goto c
aU:
	bD = aw + 3
	goto c
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	u = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dz + 1
aV:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
aW:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	r = m.Env.PyObject_VectorcallMethod(m, hO, b+128, int32(-2147483647), cj)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if r != 0 {
		goto aX
	}
	az = cj
	aA = 1148
	aB = u
	aC = 0
d:
	co = 0
	cp = az
	cq = aA
	cr = aB
	cs = aC
X:
	cY = co
	cZ = 0
	c0 = cp
	c1 = cq
	c2 = cr
	c3 = cs
Y:
	gz = 0
	bn = cY
	bo = gz
	bp = b
	bq = cZ
	br = gz
	bs = c0
	bt = c1
	bu = c2
	bv = c3
l:
	g2 = m.G1
	Fn9771(m, g2+9034, bt, g2+2156)
	a = m.M
	bw = bn
	bx = bo
	D = bp
	by = bq
	bz = br
	bA = 0
	bB = bs
	bV = bu
	bC = bv
aY:
	if bB == 0 {
		goto w
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g3 {
		goto w
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = g4
	if g4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
w:
	if bC == 0 {
		goto x
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g5 {
		goto x
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g6
	if g6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	if bw == 0 {
		goto y
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g7 {
		goto y
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g8
	if g8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
y:
	if by == 0 {
		goto z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g9 {
		goto z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ha
	if ha != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
z:
	if bz == 0 {
		goto A
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hb {
		goto A
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hc
	if hc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
A:
	if bx == 0 {
		goto B
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hd {
		goto B
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = he
	if he != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
B:
	hf = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hf {
		goto Z
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hg
	if hg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Z:
	bW = *(*int32)(unsafe.Add(a, uint32(D)+160))
	if bW == 0 {
		goto C
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hh {
		goto C
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hi
	if hi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
C:
	bX = *(*int32)(unsafe.Add(a, uint32(D)+164))
	if bX == 0 {
		goto D
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hj {
		goto D
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hk
	if hk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
D:
	bY = *(*int32)(unsafe.Add(a, uint32(D)+168))
	if bY == 0 {
		goto E
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hl {
		goto E
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hm
	if hm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
E:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if bZ == 0 {
		bE = D
		bF = bA
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hn {
		bE = D
		bF = bA
		goto j
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ho
	if ho != 0 {
		bE = D
		bF = bA
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bE = D
	bF = bA
	goto j
aa:
	ds = 0
	dt = (ds - l2) & 3
	if dt == ds {
		ci = l2
		goto aZ
	}
	cg = b + 160 + l2<<2
	du = dt
	ch = l2
a0:
	hI = *(*int32)(unsafe.Add(a, uint32(cg)))
	if hI == 0 {
		bD = ch
		goto c
	}
	dv = ch + 1
	dw = du + -1
	if dw != 0 {
		cg = cg + 4
		du = dw
		ch = dv
		goto a0
	}
	ci = dv
aZ:
	if uint32(l2+-1) < 3 {
		goto k
	}
	av = b + 160 + ci<<2
	aw = ci
a1:
	hJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if hJ == 0 {
		bD = aw
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if hK != 0 {
		goto a2
	}
	bD = aw + 1
	goto c
aQ:
	cf = 0
	hG = m.G1
	hH = Fn9873(m, l3, dj, b+128, cf, b+160, l2, bG, hG+9057, cf)
	a = m.M
	if hH < cf {
		goto h
	}
	goto aa
S:
	if l2 != 4 {
		goto aS
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < do {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = do + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dp + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dq {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dq + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dr {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dr + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	goto k
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dn {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dn + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b9
	ca = 0
	hB = m.G1
	hC = Fn9873(m, l3, dj, b+128, ca, b+160, l2, bG, hB+9057, ca)
	a = m.M
	if hC < ca {
		goto h
	}
	if 3 < uint32(l2) {
		goto k
	}
	goto aa
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dm {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dm + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b8
	goto T
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dl + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b7
	goto U
aR:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dk {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dk + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	goto V
a2:
	hL = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if hL == 0 {
		goto aT
	}
	hM = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if hM == 0 {
		goto aU
	}
	dx = 4
	dy = aw + dx
	if dy != dx {
		av = av + 16
		aw = dy
		goto a1
	}
	goto k
F:
	bn = dh
	bo = di
	bp = db
	bq = da
	br = dc
	bs = dd
	bt = de
	bu = df
	bv = dg
	goto l
ab:
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
	da = gS
	db = gT
	dc = gU
	dd = gV
	de = gW
	df = gX
	dg = gY
	dh = g0
	di = g1
	goto F
m:
	if ar == 0 {
		goto G
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gO {
		goto G
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gP
	if gP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	if as == 0 {
		da = al
		db = b
		dc = am
		dd = an
		de = ao
		df = ap
		dg = aq
		dh = at
		di = au
		goto F
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gQ {
		da = al
		db = b
		dc = am
		dd = an
		de = ao
		df = ap
		dg = aq
		dh = at
		di = au
		goto F
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gR
	if gR != 0 {
		bn = at
		bo = au
		bp = b
		bq = al
		br = am
		bs = an
		bt = ao
		bu = ap
		bv = aq
		goto l
	}
	gS = al
	gT = b
	gU = am
	gV = an
	gW = ao
	gX = ap
	gY = aq
	gZ = as
	g0 = at
	g1 = au
	goto ab
H:
	gM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gM {
		al = bc
		am = bd
		an = bf
		ao = bg
		ap = bh
		aq = bi
		ar = bj
		as = bk
		at = bl
		au = bm
		goto m
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gN
	if gN != 0 {
		al = bc
		am = bd
		an = bf
		ao = bg
		ap = bh
		aq = bi
		ar = bj
		as = bk
		at = bl
		au = bm
		goto m
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	al = bc
	am = bd
	an = bf
	ao = bg
	ap = bh
	aq = bi
	ar = bj
	as = bk
	at = bl
	au = bm
	goto m
a:
	c9 = 0
	if J == c9 {
		al = H
		am = I
		an = K
		ao = L
		ap = N
		aq = O
		ar = P
		as = Q
		at = R
		au = c9
		goto m
	}
	bc = H
	bd = I
	be = J
	bf = K
	bg = L
	bh = N
	bi = O
	bj = P
	bk = Q
	bl = R
	bm = c9
	goto H
e:
	gK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gK {
		H = ab
		I = ac
		J = ad
		K = ae
		L = af
		N = ag
		O = ah
		P = ai
		Q = aj
		R = ak
		goto a
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gL
	if gL != 0 {
		H = ab
		I = ac
		J = ad
		K = ae
		L = af
		N = ag
		O = ah
		P = ai
		Q = aj
		R = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	H = ab
	I = ac
	J = ad
	K = ae
	L = af
	N = ag
	O = ah
	P = ai
	Q = aj
	R = ak
	goto a
n:
	if a1 == 0 {
		H = a2
		I = a3
		J = a4
		K = a5
		L = a6
		N = a7
		O = a8
		P = a9
		Q = ba
		R = bb
		goto a
	}
	aa = a1
	ab = a2
	ac = a3
	ad = a4
	ae = a5
	af = a6
	ag = a7
	ah = a8
	ai = a9
	aj = ba
	ak = bb
	goto e
I:
	gI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gI {
		a1 = aP
		a2 = aQ
		a3 = aS
		a4 = aT
		a5 = aU
		a6 = aV
		a7 = aW
		a8 = aX
		a9 = aY
		ba = aZ
		bb = a0
		goto n
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gJ
	if gJ != 0 {
		a1 = aP
		a2 = aQ
		a3 = aS
		a4 = aT
		a5 = aU
		a6 = aV
		a7 = aW
		a8 = aX
		a9 = aY
		ba = aZ
		bb = a0
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	a1 = aP
	a2 = aQ
	a3 = aS
	a4 = aT
	a5 = aU
	a6 = aV
	a7 = aW
	a8 = aX
	a9 = aY
	ba = aZ
	bb = a0
	goto n
ac:
	bU = 0
	aP = bU
	aQ = gA
	aR = gB
	aS = gC
	aT = bU
	aU = gD
	aV = gE
	aW = gF
	aX = gG
	aY = bU
	aZ = bU
	a0 = gH
	goto I
J:
	c8 = 0
	gA = c8
	gB = c4
	gC = c8
	gD = c5
	gE = c6
	gF = u
	gG = c7
	gH = c8
	goto ac
bb:
	ct = 0
	f = m.Env.PyList_New(m, ct)
	a = m.M
	if f != 0 {
		goto bc
	}
	cY = 0
	cZ = ct
	c0 = j
	c1 = 1155
	c2 = k
	c3 = e
	goto Y
ad:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e != 0 {
		goto bb
	}
	co = 0
	cp = j
	cq = 1154
	cr = k
	cs = 0
	goto X
aX:
	hP = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[132])))
	hQ = m.G5
	if aH != hQ {
		goto bd
	}
	hR = m.G5
	if r != hR {
		goto o
	}
	aI = 1
p:
	dJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dJ {
		goto ae
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dK
	if dK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	if aI != 0 {
		goto be
	}
	j = 0
	k = u
	goto ad
bf:
	h0 = m.Env.PyUnicode_Equal(m, r, aH)
	a = m.M
	aI = base.B2i32(h0 != 0)
	goto p
o:
	dE = 1148
	B = m.Env.PyObject_RichCompare(m, r, aH, int32(2))
	a = m.M
	if B != 0 {
		goto bg
	}
	dF = 0
	c4 = r
	c5 = dF
	c6 = dE
	c7 = dF
	goto J
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hS = m.G35
	if ck == hS {
		goto o
	}
	hT = m.G36
	if ck != hT {
		goto bh
	}
	if r != aH {
		goto o
	}
	aI = 1
	goto p
bh:
	hU = m.G17
	if ck != hU {
		goto o
	}
	if r != aH {
		goto bf
	}
	aI = 1
	goto p
bg:
	hV = m.G31
	if B == hV {
		goto af
	}
	hW = m.G30
	if B == hW {
		goto af
	}
	hX = m.G5
	if B != hX {
		goto bi
	}
af:
	hY = m.G31
	cl = base.B2i32(B == hY)
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	dI = 0
	if dI <= cl {
		aI = cl
		goto p
	}
	c4 = r
	c5 = 0
	c6 = dE
	c7 = dI
	goto J
bi:
	hZ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	cl = hZ
	goto bj
be:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 1
bk:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	q = m.Env.PyObject_VectorcallMethod(m, h2, b+128, int32(-2147483647), bI)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto ah
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	if dN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if q == 0 {
		az = 0
		aA = 1149
		aB = u
		aC = bI
		goto d
	}
	S = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if S == 0 {
		az = q
		aA = 1150
		aB = u
		aC = bI
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dO {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dO + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aG
	x = m.Env.PyNumber_Add(m, u, S)
	a = m.M
	if x == 0 {
		c4 = S
		c5 = q
		c6 = 1150
		c7 = 0
		goto J
	}
	dP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto aj
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	if dS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	dT = 0
	dU = m.Env.PySequence_Contains(m, x, q)
	a = m.M
	if !(dT <= dU) {
		az = q
		aA = 1151
		aB = x
		aC = dT
		goto d
	}
	if dU != 1 {
		j = q
		k = x
		goto ad
	}
	h3 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[134])))
	dV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	dW = 0
	E = m.Env.PyObject_VectorcallMethod(m, h5, b+128, int32(-2147483645), dW)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dX {
		goto ak
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dY
	if dY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ak:
	cm = 1152
	if E == 0 {
		az = q
		aA = cm
		aB = x
		aC = dW
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h6 = m.G17
	if dZ == h6 {
		goto bn
	}
	h7 = m.G5
	if E != h7 {
		d0 = m.G1
		h8 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = d0 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = h8
		h9 = m.G10
		ia = *(*int32)(unsafe.Add(a, uint32(h9)))
		ib = m.Env.PyErr_Format(m, ia, d0+24481, b+48)
		a = m.M
		ay = 0
		H = ay
		I = ay
		J = E
		K = q
		L = 1152
		N = x
		O = ay
		P = ay
		Q = ay
		R = ay
		goto a
	}
bn:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	ic = m.G25
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aJ = Fn9763(m, id, b+132, -2147483647)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d2 {
		goto al
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d3
	if d3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	if aJ == 0 {
		az = q
		aA = cm
		aB = x
		aC = d1
		goto d
	}
	cn = 0
	Fn9806(m, aJ, cn, cn)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if !(d4 <= 1073741823) {
		co = cn
		cp = q
		cq = cm
		cr = x
		cs = 0
		goto X
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d5
	d6 = 1152
	y = 0
	if d5 != 0 {
		bn = y
		bo = y
		bp = b
		bq = y
		br = y
		bs = q
		bt = d6
		bu = x
		bv = y
		goto l
	}
	gS = y
	gT = b
	gU = y
	gV = q
	gW = d6
	gX = x
	gY = y
	gZ = aJ
	g0 = y
	g1 = y
	goto ab
bc:
	ie = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[136])))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if d8 == 0 {
		goto bo
	}
	ih = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, c, d7)
	a = m.M
	s = ih
bp:
	if s != 0 {
		goto bq
	}
	cY = f
	cZ = ct
	c0 = j
	c1 = 1156
	c2 = k
	c3 = e
	goto Y
bo:
	ii = m.Env.PyObject_GetAttr(m, c, d7)
	a = m.M
	s = ii
	goto bp
bq:
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ij = m.G20
	if d9 == ij {
		goto br
	}
	ik = m.G21
	if d9 != ik {
		goto bs
	}
br:
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	if ea <= 1073741823 {
		goto bt
	}
	bN = 0
	h = s
	aK = 0
K:
	eg = 0
	l = eg
	v = bN
	n = eg
f:
	if aK != 0 {
		goto bu
	}
	in = *(*int32)(unsafe.Add(a, uint32(h)+4))
	io = m.G20
	eh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if in != io {
		goto bv
	}
	if eh <= v {
		goto q
	}
	ip = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(ip+v<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ei < 1073741824 {
		cy = cw
		ek = ei
		goto am
	}
	cz = cw
an:
	p = cz
	aF = v + 1
bw:
	fw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i8 = m.G21
	if fw == i8 {
		goto bx
	}
	i9 = m.G20
	if fw != i9 {
		goto by
	}
	fx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fx != 2 {
		aL = fx
		goto ao
	}
	fy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fz {
		fA = fy
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fz + 1
	ja = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fA = ja
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if fB <= 1073741823 {
		cL = cI
		fI = bP
		fJ = fB
		goto ap
	}
	aM = cI
	aN = bP
aq:
	fK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fK {
		i = aM
		d = aN
		goto r
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fL
	if fL == 0 {
		fR = p
		fS = aM
		fT = aN
		goto ar
	}
	i = aM
	d = aN
r:
	if l == 0 {
		goto L
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fU {
		goto L
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fV
	if fV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if n == 0 {
		goto M
	}
	fW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fW {
		goto M
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fX
	if fX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fY + 1
bA:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fZ
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	A = m.Env.PyObject_VectorcallMethod(m, jm, b+128, int32(-2147483647), fZ)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f0 {
		goto as
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f1
	if f1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	f2 = 1157
	f3 = 0
	if A == f3 {
		bT = f2
		goto N
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f4 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = f4 + 1
bB:
	f5 = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	w = m.Env.PyObject_VectorcallMethod(m, jo, b+128, int32(-2147483646), int32(0))
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f6 {
		goto O
	}
	cN = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		f8 = cN
		goto bC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f7 {
		goto O
	}
	f8 = f7
bC:
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if w == 0 {
		bT = f2
		goto N
	}
	jp = m.G31
	if w == jp {
		goto at
	}
	jq = m.G30
	if w == jq {
		goto at
	}
	jr = m.G5
	if w != jr {
		goto bD
	}
at:
	js = m.G31
	gc = base.B2i32(w == js)
bE:
	gd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gd {
		goto au
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ge
	if ge != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if gc == 0 {
		goto bF
	}
	if g != 0 {
		goto bG
	}
	bT = 1158
N:
	H = d
	I = i
	J = h
	K = j
	L = bT
	N = k
	O = e
	P = f3
	Q = 0
	R = f
	goto a
av:
	if 1073741823 < cv {
		bN = bK
		h = bL
		aK = bM
		goto K
	}
	ef = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ef
	if ef != 0 {
		bN = bK
		h = bL
		aK = bM
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bN = bK
	h = bL
	aK = bM
	goto K
bs:
	bJ = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if bJ != 0 {
		goto bH
	}
	ee = 0
bI:
	cu = 0
	aa = s
	ab = cu
	ac = cu
	ad = ee
	ae = j
	af = 1156
	ag = k
	ah = e
	ai = 0
	aj = cu
	ak = f
	goto e
bt:
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	ec = 0
	cv = eb
	bK = ec
	bL = s
	bM = ec
	goto av
bJ:
	im = *(*int32)(unsafe.Add(a, uint32(s)))
	cv = im
	bK = -1
	bL = bJ
	bM = ed
	goto av
bH:
	il = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(il)+112))
	if ed != 0 {
		goto bJ
	}
	ee = bJ
	goto bI
P:
	aa = p
	ab = l
	ac = n
	ad = h
	ae = j
	af = cW
	ag = k
	ah = e
	ai = cX
	aj = 0
	ak = f
	goto e
aw:
	cV = 0
	if cR == cV {
		a1 = cQ
		a2 = l
		a3 = n
		a4 = cS
		a5 = j
		a6 = cT
		a7 = k
		a8 = e
		a9 = cU
		ba = cV
		bb = f
		goto n
	}
	aP = cQ
	aQ = l
	aR = cR
	aS = n
	aT = cS
	aU = j
	aV = cT
	aW = k
	aX = e
	aY = cU
	aZ = cV
	a0 = f
	goto I
ax:
	gv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gv {
		goto ay
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gw
	if gw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	jx = Fn9908(m)
	a = m.M
	if jx != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gu
	gx = m.G1
	if Z != 0 {
		goto bL
	}
	gy = 24710
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gx + gy
	jy = m.G25
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_Format(m, jz, gx+49421, b+32)
	a = m.M
bK:
	cQ = 0
	cR = Z
	cS = h
	cT = 1156
	cU = 0
	goto aw
b:
	bn = f
	bo = X
	bp = b
	bq = l
	br = n
	bs = j
	bt = Y
	bu = k
	bv = e
	goto l
Q:
	bc = l
	bd = n
	be = cF
	bf = j
	bg = cG
	bh = k
	bi = e
	bj = 0
	bk = cH
	bl = f
	bm = cE
	goto H
g:
	iW = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[136])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iX)+76))
	if fh == 0 {
		goto bN
	}
	iY = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, c, fg, e)
	a = m.M
	fi = iY
bO:
	if 0 <= fi {
		goto bP
	}
	X = C
	Y = 1169
	goto b
az:
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
	C = fe
	goto g
bQ:
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		C = 0
		goto g
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	fd = 0
	if fc != 0 {
		C = fd
		goto g
	}
	fe = fd
	ff = W
	goto az
aA:
	fa = 0
	bc = l
	bd = n
	be = e7
	bf = j
	bg = e8
	bh = k
	bi = e
	bj = fa
	bk = fa
	bl = f
	bm = e9
	goto H
q:
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < en {
		goto aB
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eo
	if eo != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	it = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if it == 0 {
		goto bR
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ep {
		z = cA
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ep + 1
	iu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = iu
bS:
	iv = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[140])))
	er = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if er == 0 {
		goto bT
	}
	iw = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	T = iw
bU:
	if T != 0 {
		goto bV
	}
	gA = l
	gB = z
	gC = n
	gD = j
	gE = 1163
	gF = k
	gG = e
	gH = f
	goto ac
bu:
	el = m.T0[aK].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if el != 0 {
		p = el
		aF = v
		goto bw
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto q
	}
	iq = m.G22
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = Fn9795(m, em, ir)
	a = m.M
	if is != 0 {
		goto bW
	}
	e7 = h
	e8 = 1156
	e9 = 0
	goto aA
am:
	*(*int32)(unsafe.Add(a, uint32(cy))) = ek + 1
	cz = cy
	goto an
bv:
	if eh <= v {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h+16+v<<2)))
	ej = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ej {
		cz = cx
		goto an
	}
	cy = cx
	ek = ej
	goto am
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
bR:
	e2 = 0
	W = m.Env.PyList_New(m, e2)
	a = m.M
	if W != 0 {
		goto bX
	}
	X = e2
	Y = 1168
	goto b
bT:
	ix = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	T = ix
	goto bU
bV:
	iy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iz = m.G43
	if iy == iz {
		goto bY
	}
	U = 0
	ew = -2147483648
	aD = z
	ex = b + 132
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	iA = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[141])))
	if V == 0 {
		eH = U
		eI = aD
		eJ = T
		goto b0
	}
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ey + 1
b1:
	o = m.Env.PyObject_Vectorcall(m, aD, ex, ew, V)
	a = m.M
	if U == 0 {
		goto R
	}
	ez = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	eB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eB {
		goto aC
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eC
	if eC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aC:
	eD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eD {
		goto aD
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eE
	if eE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	eF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eF {
		goto aE
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eG
	if eG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aE:
	if o != 0 {
		goto b2
	}
	cD = 0
	eH = cD
	eI = cD
	eJ = cD
b0:
	cQ = eH
	cR = eI
	cS = 0
	cT = 1163
	cU = eJ
	goto aw
bY:
	cB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	es = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < es {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = es + 1
b3:
	et = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < et {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = et + 1
b4:
	eu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eu {
		goto aF
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ev
	if ev != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aF:
	U = cC
	ew = 1
	aD = cB
	ex = b + 128
	goto bZ
b2:
	iB = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[136])))
	iC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(iC)+76))
	if eL == 0 {
		goto b5
	}
	iD = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, o, eK, f)
	a = m.M
	eM = iD
b6:
	if 0 <= eM {
		goto b7
	}
	X = o
	Y = 1164
	goto b
b5:
	iE = m.Env.PyObject_SetAttr(m, o, eK, f)
	a = m.M
	eM = iE
	goto b6
b7:
	iF = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[119])))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if eO == 0 {
		goto b8
	}
	iH = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, c, eN)
	a = m.M
	F = iH
b9:
	if F != 0 {
		goto ca
	}
	X = o
	Y = 1165
	goto b
b8:
	iI = m.Env.PyObject_GetAttr(m, c, eN)
	a = m.M
	F = iI
	goto b9
ca:
	iJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[119])))
	iK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iK)+76))
	if eQ == 0 {
		goto cb
	}
	iL = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, o, eP, F)
	a = m.M
	eR = iL
cc:
	eS = 0
	if eS <= eR {
		goto cd
	}
	cE = o
	cF = F
	cG = 1165
	cH = eS
	goto Q
cb:
	iM = m.Env.PyObject_SetAttr(m, o, eP, F)
	a = m.M
	eR = iM
	goto cc
cd:
	eT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eT {
		goto aG
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eU
	if eU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	G = m.Env.PyList_New(m, int32(1))
	a = m.M
	if G == 0 {
		X = o
		Y = 1166
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eV {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eV + 1
ce:
	iN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(iN))) = o
	iO = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[119])))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iP)+76))
	if eX == 0 {
		goto cf
	}
	iQ = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, c, eW, G)
	a = m.M
	eY = iQ
cg:
	eZ = 0
	if eZ <= eY {
		goto ch
	}
	cE = o
	cF = G
	cG = 1166
	cH = eZ
	goto Q
cf:
	iR = m.Env.PyObject_SetAttr(m, c, eW, G)
	a = m.M
	eY = iR
	goto cg
ch:
	e0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e0 {
		C = o
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e1
	if e1 == 0 {
		fe = o
		ff = G
		goto az
	}
	C = o
	goto g
bX:
	iS = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[119])))
	iT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(iT)+76))
	if e4 == 0 {
		goto ci
	}
	iU = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, c, e3, W)
	a = m.M
	e5 = iU
cj:
	e6 = 0
	if e6 <= e5 {
		goto bQ
	}
	e7 = W
	e8 = 1168
	e9 = e6
	goto aA
ci:
	iV = m.Env.PyObject_SetAttr(m, c, e3, W)
	a = m.M
	e5 = iV
	goto cj
bN:
	iZ = m.Env.PyObject_SetAttr(m, c, fg, e)
	a = m.M
	fi = iZ
	goto bO
bP:
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[142])))
	aE = m.Env.PyNumber_Add(m, i1, aG)
	a = m.M
	if aE == 0 {
		X = C
		Y = 1170
		goto b
	}
	fj = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[116])))
	i4 = m.Env.PyObject_SetItem(m, c, i3, aE)
	a = m.M
	if !(fj <= i4) {
		cE = C
		cF = aE
		cG = 1170
		cH = fj
		goto Q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fk {
		goto aH
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fl
	if fl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aH:
	i5 = m.G5
	if dB == i5 {
		goto s
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fm {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fm + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dB
	fn = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bO = m.Env.PyObject_VectorcallMethod(m, i7, b+128, int32(-2147483645), int32(0))
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	if bO != 0 {
		goto cl
	}
	X = C
	Y = 1172
	goto b
s:
	fs = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ft {
		fv = fs
		goto cm
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft + 1
	fv = fu
cm:
	bw = f
	bx = C
	D = b
	by = l
	bz = n
	bA = fv
	bB = j
	bV = k
	bC = e
	goto aY
cl:
	fq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fq {
		goto s
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fr
	if fr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto s
ar:
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
	i = fS
	d = fT
	goto r
cn:
	fM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fM {
		goto aJ
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fN
	if fN != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aJ:
	ji = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(ji)+112))
	Z = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if Z != 0 {
		goto co
	}
	gu = 0
	goto ax
aK:
	cW = 1156
	cX = 0
	goto P
by:
	t = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if t != 0 {
		goto cn
	}
	goto aK
ap:
	*(*int32)(unsafe.Add(a, uint32(cL))) = fJ + 1
	aM = cL
	aN = fI
	goto aq
cp:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fG {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fG + 1
cq:
	cK = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741824 <= fH {
		aM = cK
		aN = bQ
		goto aq
	}
	cL = cK
	fI = bQ
	fJ = fH
	goto ap
ao:
	if aL < 3 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jb = m.G1
	jc = m.G25
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_Format(m, jd, jb+98363, b)
	a = m.M
	goto aK
bx:
	fC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fC == 2 {
		goto cp
	}
	aL = fC
	goto ao
cr:
	cJ = 0
	fD = 1156
	if aL < cJ {
		cW = fD
		cX = cJ
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	fE = m.G1
	if aL == 1 {
		goto cs
	}
	fF = 24710
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fE + fF
	jf = m.G25
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, fE+49421, b+16)
	a = m.M
	cW = fD
	cX = cJ
	goto P
cs:
	fF = 98896
	goto ct
co:
	aO = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aO == 0 {
		gu = 1
		goto ax
	}
	fO = 0
	jj = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	jk = Fn9907(m, jj, 2)
	a = m.M
	if !(fO <= jk) {
		aP = fO
		aQ = l
		aR = Z
		aS = n
		aT = h
		aU = j
		aV = 1156
		aW = k
		aX = e
		aY = aO
		aZ = t
		a0 = f
		goto I
	}
	fP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fP {
		i = aO
		d = Z
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fQ
	if fQ != 0 {
		i = aO
		d = Z
		goto r
	}
	fR = t
	fS = aO
	fT = Z
	goto ar
bD:
	cO = 0
	ga = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if cO <= ga {
		gc = ga
		goto bE
	}
	gb = 1157
	cP = 0
	if w == cP {
		H = d
		I = i
		J = h
		K = j
		L = gb
		N = k
		O = e
		P = cP
		Q = cO
		R = f
		goto a
	}
	aa = w
	ab = d
	ac = i
	ad = h
	ae = j
	af = gb
	ag = k
	ah = e
	ai = cP
	aj = cO
	ak = f
	goto e
aL:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = d
	v = aF
	n = i
	goto f
aM:
	gs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gs {
		l = d
		v = aF
		n = i
		goto f
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gt
	if gt != 0 {
		l = d
		v = aF
		n = i
		goto f
	}
	goto aL
aN:
	gr = 0
	aa = g
	ab = d
	ac = i
	ad = h
	ae = j
	af = gq
	ag = k
	ah = e
	ai = gr
	aj = gr
	ak = f
	goto e
bF:
	if g != 0 {
		goto cu
	}
	bT = 1160
	goto N
bG:
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gf {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gf + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	gg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gg {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gg + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	gh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gh <= bR {
		goto aO
	}
	if bR <= gh>>1 {
		goto aO
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gi {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gi + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bR + 1
	jt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(jt+bR<<2))) = g
	goto aM
aO:
	ju = m.Env.PyList_Append(m, f, g)
	a = m.M
	if ju != -1 {
		goto aM
	}
	gq = 1158
	goto aN
cu:
	gj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gj {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gj + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	gk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gk {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gk + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	gl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gl <= bS {
		goto aP
	}
	if bS <= gl>>1 {
		goto aP
	}
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gm {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gm + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bS + 1
	jv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jv+bS<<2))) = g
cB:
	gn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gn {
		l = d
		v = aF
		n = i
		goto f
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gp
	if gp != 0 {
		l = d
		v = aF
		n = i
		goto f
	}
	goto aL
aP:
	jw = m.Env.PyList_Append(m, e, g)
	a = m.M
	if jw != -1 {
		goto cB
	}
	gq = 1160
	goto aN
bL:
	gy = 98896
	goto bM
}
