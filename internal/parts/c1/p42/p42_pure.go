//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p41"
	"unsafe"
)

func Fn456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gF, b, bQ, gG, bR, bS, cv, bT, cw, bU, cx, bV, cy, bW, gH, gI int32
	var cz, gJ, cA, gK, cB, aG, gL, bX, gM, bY, gN, bc, cC, bZ, b0, cD int32
	var b1, cE, b2, cF, gO, cG, gP, cH, aH, gQ, cI, cJ, gR, gS, gT, E int32
	var cK, bd, v, b3, i, cL, gU, cM, cN, aI, gV, b4, gW, cO, cP, cQ int32
	var cR, cS, c, P, gX, gY, gZ, cT, g0, af, cU, g1, g2, cV, cW, cX int32
	var cY, cZ, c0, b5, g3, c1, g4, c2, g5, g6, A, aJ, g7, g8, g9, ha int32
	var c3, c4, c5, c6, c7, hb, c8, hc, c9, da, db, dc, hd, b6, he, aK int32
	var dd, de, hf, hg, hh, df, Q, hi, dg, hj, dh, hk, hl, aL, di, dj int32
	var aM, dk, hm, b7, hn, aN, dl, dm, ho, hp, hq, dn, R, hr, do, hs int32
	var dp, ht, hu, S, dq, dr, hv, hw, b8, b9, ds, dt, du, dv, ap, aO int32
	var dw, dx, e, dy, dz, dA, dB, aq, hx, dC, hy, dD, hz, hA, x, hB int32
	var aP, hC, hD, hE, ca, hF, hG, hH, hI, hJ, hK, hL, hM, dE, dF, n int32
	var dG, dH, hN, hO, hP, hQ, dI, dJ, dK, ag, dL, hR, dM, hS, dN, hT int32
	var hU, y, hV, aQ, hW, hX, hY, cb, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var dO, dP, o, dQ, dR, h7, h8, h9, ia, dS, dT, dU, ah, dV, ib, ic int32
	var id, ie, dW, dX, cc, ar, dY, dZ, d0, d1, d2, w, ig, ai, ih, d3 int32
	var ii, aR, cd, d4, ce, d5, ij, d6, d7, d8, aS, d9, cf, cg, ch, ik int32
	var il, ci, ea, im, in, io, cj, eb, ec, ip, iq, aT, ed, ee, ir, is int32
	var as, ef, u, eg, eh, it, iu, iv, iw, ei, ej, ek, aj, el, em, en int32
	var eo, ix, iy, iz, iA, iB, iC, iD, F, ep, be, eq, iE, er, es, at int32
	var iF, iG, et, eu, ev, ew, G, ex, ey, aU, bf, bg, bh, bi, iH, k int32
	var iI, ez, bj, eA, eB, eC, eD, eE, eF, eG, eH, iJ, iK, ck, iL, iM int32
	var iN, aV, bk, eI, cl, eJ, eK, au, av, aw, iO, iP, cm, U, eL, eM int32
	var aW, aX, f, j, d, g, h, iQ, iR, iS, iT, eN, eO, iU, eP, iV int32
	var eQ, iW, iX, B, iY, iZ, i0, i1, eR, eS, eT, eU, eV, eW, eX, i2 int32
	var i3, H, eY, eZ, i4, i5, i6, i7, e0, e1, i8, i9, ja, jb, e2, e3 int32
	var e4, jc, cn, jd, aY, e5, e6, je, jf, jg, e7, T, jh, ji, co, cp int32
	var e8, e9, fa, fb, aZ, ax, fc, fd, bl, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, jj, jk, ay, fn, fo, fp, fq, l, jl, jm, jn, jo, fr, fs int32
	var ft, jp, jq, a0, jr, js, C, fu, fv, fw, fx, fy, jt, ak, fz, ju int32
	var jv, fA, fB, fC, fD, fE, fF, fG, cq, jw, jx, V, jy, fH, jz, fI int32
	var jA, jB, D, cr, fJ, jC, jD, fK, az, fL, cs, fM, fN, fO, al, fP int32
	var fQ, fR, fS, jE, fT, jF, fU, jG, jH, am, bm, fV, fW, fX, fY, bn int32
	var a1, an, a2, a3, fZ, f0, bo, bp, bq, br, bs, bt, bu, a4, aA, aB int32
	var aC, aD, aE, aF, f1, f2, bv, bw, bx, by, bz, bA, f3, I, J, K int32
	var L, N, O, f4, f5, ct, f6, f7, f8, f9, ga, bB, bC, bD, bE, bF int32
	var bG, gb, gc, W, X, Y, Z, aa, ab, ac, ad, p, q, r, s, t int32
	var gd, a5, a6, a7, a8, a9, ge, gf, gg, gh, ao, z, ae, gi, gj, bH int32
	var gk, gl, bI, gm, gn, bJ, gp, gq, bK, gr, gs, cu, bL, jI, jJ, jK int32
	var bM, gt, gu, bN, gv, gw, bO, gx, gy, bP, gz, gA, gB, ba, bb int32
	var gC, jL, jM, gD, gE int64
	_, _, _, _, _, _, _ = gQ, gT, gV, iB, iF, iP, jK
	gF = m.G0
	b = gF - 128
	m.G0 = b
	gC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gC
	bQ = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gG
	jL = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jM
	if l3 == 0 {
		goto M
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto u
	}
	if bR == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto a2
	default:
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 62568
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH + 24961
	gQ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto a4
	}
	cI = aH + 7248
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	if l2 < 3 {
		goto a6
	}
	cJ = 4
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	gR = m.G10
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, aH+94797, b)
	a = m.M
j:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bN == 0 {
		goto v
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gv {
		goto v
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gw
	if gw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
v:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bO == 0 {
		goto w
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gx {
		goto w
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gy
	if gy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
w:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bP == 0 {
		goto x
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gz {
		goto x
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gA
	if gA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
x:
	gB = m.G1
	Fn346(m, gB+62543, 211, gB+903)
	a = m.M
	ba = b
	bb = 0
k:
	m.G0 = ba + 128
	return bb
u:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bM == 0 {
		goto j
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gt {
		goto j
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gu
	if gu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL + 62568
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL + 24961
	jI = m.G10
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, bL+94797, b+48)
	a = m.M
	goto u
f:
	cK = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[3])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[4])))
	if cL < 1 {
		goto R
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if gU != 12 {
		goto R
	}
	cM = m.G1
	cN = cL + -1
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[4]))) = cN
	aI = *(*int32)(unsafe.Add(a, uint32(cM+815268+cN<<2)+708))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aI))) = 0
	gV = m.Env.PyObject_Init(m, aI, bd)
	a = m.M
	m.Env.PyObject_GC_Track(m, aI)
	a = m.M
	c = aI
a8:
	P = 0
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[5])))
	gZ = m.Env.PyObject_HasAttrWithError(m, v, gY)
	a = m.M
	switch gZ + 1 {
	case 0:
		p = c
		q = b
		r = P
		s = P
		t = 212
		goto a
	case 1:
		goto a9
	default:
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cT + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	g0 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[6])))
	if af != 0 {
		goto bb
	}
	c0 = v
bc:
	b5 = 0
	bo = c0
	bp = c
	bq = b5
	br = b
	bs = b5
	bt = 213
	bu = b5
S:
	if bo == 0 {
		bv = bp
		bw = bq
		bx = br
		by = bs
		bz = bt
		bA = bu
		goto z
	}
	a4 = bo
	aA = bp
	aB = bq
	aC = br
	aD = bs
	aE = bt
	aF = bu
T:
	f1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f1 {
		bv = aA
		bw = aB
		bx = aC
		by = aD
		bz = aE
		bA = aF
		goto z
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f2
	if f2 != 0 {
		bv = aA
		bw = aB
		bx = aC
		by = aD
		bz = aE
		bA = aF
		goto z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	if aB != 0 {
		I = aA
		J = aB
		K = aC
		L = aD
		N = aE
		O = aF
		goto c
	}
	W = aA
	X = aC
	Y = aD
	Z = aE
	aa = aF
e:
	p = W
	q = X
	r = Y
	s = aa
	t = Z
a:
	gd = m.G1
	Fn346(m, gd+62543, t, gd+903)
	a = m.M
	a5 = p
	a6 = q
	a7 = 0
	a8 = r
	a9 = s
bd:
	if a8 == 0 {
		goto A
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ge {
		goto A
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gf
	if gf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	if a9 == 0 {
		ao = a5
		z = a6
		ae = a7
		goto l
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gg {
		ao = a5
		z = a6
		ae = a7
		goto l
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gh
	if gh != 0 {
		ao = a5
		z = a6
		ae = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	ao = a5
	z = a6
	ae = a7
l:
	gi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gi {
		goto U
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gj
	if gj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	bH = *(*int32)(unsafe.Add(a, uint32(z)+112))
	if bH == 0 {
		goto B
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gk {
		goto B
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gl
	if gl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
B:
	bI = *(*int32)(unsafe.Add(a, uint32(z)+116))
	if bI == 0 {
		goto C
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gm {
		goto C
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gn
	if gn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+120))
	if bJ == 0 {
		goto D
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gp {
		goto D
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gq
	if gq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
D:
	bK = *(*int32)(unsafe.Add(a, uint32(z)+124))
	if bK == 0 {
		ba = z
		bb = ae
		goto k
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gr {
		ba = z
		bb = ae
		goto k
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gs
	if gs != 0 {
		ba = z
		bb = ae
		goto k
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	ba = z
	bb = ae
	goto k
M:
	switch l2 + -3 {
	case 0:
		bZ = 0
		goto V
	case 1:
		goto be
	default:
		goto a3
	}
N:
	bW = 0
	gH = m.G1
	gI = Fn430(m, l3, l1+l2<<2, b+80, bW, b+112, l2, bR, gH+62568, bW)
	a = m.M
	if gI < bW {
		goto u
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cz != 0 {
		aG = cz
		goto bf
	}
	gJ = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cA {
		goto bg
	}
	gK = m.G11
	*(*int32)(unsafe.Add(a, uint32(gK))) = cA + 1
bg:
	cB = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cB
	aG = cB
bf:
	if 2 < uint32(l2) {
		E = aG
		goto f
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if gL != 0 {
		goto bh
	}
	cu = l2
	goto y
O:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cy + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bV
	goto N
P:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cx + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	goto O
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cw {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cw + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bT
	goto P
a2:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cv {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cv + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	goto Q
bh:
	bX = l2 + 1
	if bX == 3 {
		E = aG
		goto f
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b+112+bX<<2)))
	if gM == 0 {
		cu = bX
		goto y
	}
	bY = l2 + 2
	if bY == 3 {
		E = aG
		goto f
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b+112+bY<<2)))
	if gN == 0 {
		cu = bY
		goto y
	}
	E = aG
	goto f
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cD {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cD + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cE {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cE + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cF {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cF + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2
	if bZ != 0 {
		E = bZ
		goto f
	}
	gO = m.G11
	cG = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < cG {
		goto bp
	}
	gP = m.G11
	*(*int32)(unsafe.Add(a, uint32(gP))) = cG + 1
bp:
	cH = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	E = cH
	goto f
be:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cC {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cC + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	bZ = bc
	goto V
a4:
	cI = aH + 7675
	goto a5
a6:
	cJ = 3
	goto a7
d:
	p = ab
	q = b
	r = 0
	s = ac
	t = ad
	goto a
R:
	b4 = 0
	gW = *(*int32)(unsafe.Add(a, uint32(bd)+152))
	cO = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, bd, b4)
	a = m.M
	if cO != 0 {
		c = cO
		goto a8
	}
	cP = 211
	cQ = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < cR {
		ab = cQ
		ac = b4
		ad = cP
		goto d
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR + 1
	ab = cS
	ac = b4
	ad = cP
	goto d
W:
	gb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gb {
		W = bC
		X = bD
		Y = bE
		Z = bF
		aa = bG
		goto e
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gc
	if gc != 0 {
		W = bC
		X = bD
		Y = bE
		Z = bF
		aa = bG
		goto e
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	p = bC
	q = bD
	r = bE
	s = bG
	t = bF
	goto a
X:
	bB = f8
	bC = c
	bD = b
	bE = 0
	bF = f9
	bG = ga
	goto W
Y:
	f8 = f6
	f9 = 214
	ga = f7
	goto X
E:
	ab = c
	ac = ct
	ad = 216
	goto d
c:
	f4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f4 {
		W = I
		X = K
		Y = L
		Z = N
		aa = O
		goto e
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f5
	if f5 != 0 {
		W = I
		X = K
		Y = L
		Z = N
		aa = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	W = I
	X = K
	Y = L
	Z = N
	aa = O
	goto e
Z:
	I = c
	J = k
	K = b
	L = e
	N = 220
	O = f3
	goto c
z:
	if bw != 0 {
		I = bv
		J = bw
		K = bx
		L = by
		N = bz
		O = bA
		goto c
	}
	W = bv
	X = bx
	Y = by
	Z = bz
	aa = bA
	goto e
a9:
	g3 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[7])))
	g4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if c2 == 0 {
		goto br
	}
	g5 = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, i, c1)
	a = m.M
	A = g5
bs:
	aJ = 214
	if A == 0 {
		ab = c
		ac = P
		ad = aJ
		goto d
	}
	g7 = m.G12
	if A == g7 {
		goto aa
	}
	g8 = m.G11
	if A == g8 {
		goto aa
	}
	g9 = m.G5
	if A != g9 {
		goto bt
	}
aa:
	ha = m.G12
	c5 = base.B2i32(A == ha)
bu:
	c6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	if c5 == 0 {
		goto bv
	}
	hb = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[7])))
	hc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if c9 == 0 {
		goto bw
	}
	da = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, i, c8)
	a = m.M
	if da == 0 {
		ab = c
		ac = P
		ad = aJ
		goto d
	}
	aM = da
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	dk = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[8])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[9])))
	hn = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, hm, b7, hn)
	a = m.M
	if aN == 0 {
		goto bx
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dl {
		R = aN
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dl + 1
	R = aN
ac:
	hr = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[10])))
	hs = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dp == 0 {
		goto by
	}
	ht = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, R, do)
	a = m.M
	S = ht
bz:
	if S != 0 {
		goto bA
	}
	f8 = R
	f9 = 216
	ga = 0
	goto X
bb:
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cU + 1
bB:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[11])))
	cV = m.Env.PyObject_VectorcallMethod(m, g2, b+80, int32(-2147483647), af)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cY {
		goto ae
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cZ
	if cZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	if cV != 0 {
		ao = c
		z = b
		ae = cV
		goto l
	}
	c0 = 0
	goto bc
br:
	g6 = m.Env.PyObject_GetAttr(m, i, c1)
	a = m.M
	A = g6
	goto bs
bt:
	c3 = 0
	c4 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if c4 < c3 {
		f6 = A
		f7 = c3
		goto Y
	}
	c5 = c4
	goto bu
bv:
	dc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[8])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[12])))
	he = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, hd, b6, he)
	a = m.M
	if aK == 0 {
		goto bC
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dd {
		Q = aK
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dd + 1
	Q = aK
af:
	hi = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[13])))
	hj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if dh == 0 {
		goto bD
	}
	hk = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, Q, dg)
	a = m.M
	aL = hk
bE:
	if aL != 0 {
		goto bF
	}
	f6 = Q
	f7 = 0
	goto Y
bw:
	db = m.Env.PyObject_GetAttr(m, i, c8)
	a = m.M
	if db == 0 {
		ab = c
		ac = P
		ad = aJ
		goto d
	}
	aM = db
	goto m
bC:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bG
	}
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_GivenExceptionMatches(m, de, hg)
	a = m.M
	if hh == 0 {
		ab = c
		ac = P
		ad = aJ
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	df = Fn349(m, b6)
	a = m.M
	if df == 0 {
		ab = c
		ac = P
		ad = aJ
		goto d
	}
	Q = df
	goto af
bD:
	hl = m.Env.PyObject_GetAttr(m, Q, dg)
	a = m.M
	aL = hl
	goto bE
bF:
	di = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < di {
		aM = aL
		goto m
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dj
	if dj != 0 {
		aM = aL
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aM = aL
	goto m
bx:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bH
	}
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dm, hp)
	a = m.M
	if hq == 0 {
		ct = P
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dn = Fn349(m, b7)
	a = m.M
	if dn == 0 {
		ct = P
		goto E
	}
	R = dn
	goto ac
by:
	hu = m.Env.PyObject_GetAttr(m, R, do)
	a = m.M
	S = hu
	goto bz
bA:
	dq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dq {
		goto ag
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dr
	if dr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	hv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hw = m.G21
	if hv == hw {
		goto bI
	}
	ap = 0
	aO = S
	dw = b + 84
	dx = -2147483647
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	e = Fn339(m, aO, dw, dx)
	a = m.M
	if ap == 0 {
		goto F
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		goto F
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dz
	if dz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
F:
	dA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dA {
		goto ah
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dB
	if dB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ah:
	aq = 0
	if e == aq {
		ct = aq
		goto E
	}
	hx = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[14])))
	hy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if dD == 0 {
		goto bK
	}
	hz = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, i, dC)
	a = m.M
	x = hz
bL:
	if x != 0 {
		goto bM
	}
	p = c
	q = b
	r = e
	s = aq
	t = 217
	goto a
bI:
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ds {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ds + 1
bN:
	dt = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dt {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dt + 1
bO:
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < du {
		goto ai
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dv
	if dv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	ap = b9
	aO = b8
	dw = b + 80
	dx = 2
	goto bJ
bK:
	hA = m.Env.PyObject_GetAttr(m, i, dC)
	a = m.M
	x = hA
	goto bL
bM:
	hB = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[15])))
	hC = m.G5
	if aP != hC {
		goto bP
	}
	hD = m.G5
	hE = m.G12
	if x != hD {
		goto n
	}
	n = hE
o:
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto aj
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	hN = m.G12
	if n == hN {
		goto ak
	}
	hO = m.G11
	if n == hO {
		goto ak
	}
	hP = m.G5
	if n != hP {
		goto bQ
	}
ak:
	hQ = m.G12
	dK = base.B2i32(n == hQ)
bR:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if dK != 0 {
		goto bS
	}
	if 1073741823 < ag {
		goto al
	}
	dL = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	hR = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[14])))
	hS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if dN == 0 {
		goto bT
	}
	hT = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, i, dM)
	a = m.M
	y = hT
bU:
	if y != 0 {
		goto bV
	}
	p = c
	q = b
	r = e
	s = aq
	t = 218
	goto a
n:
	dF = m.Env.PyObject_RichCompare(m, x, aP, int32(2))
	a = m.M
	if dF != 0 {
		n = dF
		goto o
	}
	I = c
	J = x
	K = b
	L = e
	N = 217
	O = 0
	goto c
bP:
	ca = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hF = m.G33
	if ca == hF {
		goto n
	}
	hG = m.G34
	if ca != hG {
		goto bW
	}
	hH = m.G12
	if x == aP {
		n = hH
		goto o
	}
	goto n
bW:
	hI = m.G20
	if ca != hI {
		goto n
	}
	hJ = m.G12
	if x == aP {
		n = hJ
		goto o
	}
	hK = m.G11
	hL = m.G12
	hM = m.Env.PyUnicode_Equal(m, x, aP)
	a = m.M
	if hM != 0 {
		goto bX
	}
	dE = hK
bY:
	n = dE
	goto o
bX:
	dE = hL
	goto bY
b:
	iQ = m.G12
	if f == iQ {
		goto am
	}
	iR = m.G11
	if f == iR {
		goto am
	}
	iS = m.G5
	if f != iS {
		goto bZ
	}
am:
	iT = m.G12
	eO = base.B2i32(f == iT)
b0:
	if eO == 0 {
		goto b1
	}
	l = f
g:
	jl = m.G12
	if l == jl {
		goto an
	}
	jm = m.G11
	if l == jm {
		goto an
	}
	jn = m.G5
	if l != jn {
		goto b2
	}
an:
	jo = m.G12
	fs = base.B2i32(l == jo)
b3:
	if fs == 0 {
		goto b4
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ft {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ft + 1
b5:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[16])))
	a0 = m.Env.PyUnicode_Join(m, jq, h)
	a = m.M
	if a0 != 0 {
		goto b6
	}
	bB = g
	bC = j
	bD = d
	bE = h
	bF = 228
	bG = l
	goto W
p:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	f = aX
	j = c
	d = b
	g = i
	h = e
	goto b
b7:
	iO = m.G5
	iP = Fn362(m, k, iO, b+80)
	a = m.M
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(cm)
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U == cm {
		f3 = cm
		goto Z
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eL {
		goto ao
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eM
	if eM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aW {
		f = U
		j = c
		d = b
		g = i
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aW + 1
	if aW == 1073741823 {
		f = U
		j = c
		d = b
		g = i
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aW
	if aW != 0 {
		f = U
		j = c
		d = b
		g = i
		h = e
		goto b
	}
	aX = U
	goto p
h:
	a4 = au
	aA = c
	aB = av
	aC = b
	aD = e
	aE = aw
	aF = 0
	goto T
bQ:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dI <= dJ {
		dK = dJ
		goto bR
	}
	au = n
	av = dI
	aw = 217
	goto h
bV:
	hV = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[17])))
	hW = m.G5
	if aQ != hW {
		goto b8
	}
	hX = m.G5
	hY = m.G12
	if y != hX {
		goto q
	}
	o = hY
r:
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dQ {
		goto ap
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dR
	if dR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	h7 = m.G12
	if o == h7 {
		goto aq
	}
	h8 = m.G11
	if o == h8 {
		goto aq
	}
	h9 = m.G5
	if o != h9 {
		goto b9
	}
aq:
	ia = m.G12
	dU = base.B2i32(o == ia)
ca:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if dU == 0 {
		goto cb
	}
	if 1073741823 < ah {
		goto ar
	}
	dV = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dV
	if dV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	ib = m.G12
	if e == ib {
		goto as
	}
	ic = m.G11
	if e == ic {
		goto as
	}
	id = m.G5
	if e != id {
		goto cc
	}
as:
	ie = m.G12
	dX = base.B2i32(e == ie)
cd:
	if dX == 0 {
		goto s
	}
	cc = 0
	ar = Fn440(m, e, cc, cc)
	a = m.M
	if ar == cc {
		goto at
	}
	dY = m.Env.PyObject_Size(m, ar)
	a = m.M
	if dY != -1 {
		goto ce
	}
	I = c
	J = ar
	K = b
	L = e
	N = 219
	O = 0
	goto c
bS:
	if 1073741823 < ag {
		f = n
		j = c
		d = b
		g = i
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	if ag == 1073741823 {
		f = n
		j = c
		d = b
		g = i
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag == 0 {
		aX = n
		goto p
	}
	f = n
	j = c
	d = b
	g = i
	h = e
	goto b
bT:
	hU = m.Env.PyObject_GetAttr(m, i, dM)
	a = m.M
	y = hU
	goto bU
q:
	dP = m.Env.PyObject_RichCompare(m, y, aQ, int32(2))
	a = m.M
	if dP != 0 {
		o = dP
		goto r
	}
	au = y
	av = 0
	aw = 218
	goto h
b8:
	cb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hZ = m.G33
	if cb == hZ {
		goto q
	}
	h0 = m.G34
	if cb != h0 {
		goto cf
	}
	h1 = m.G12
	if y == aQ {
		o = h1
		goto r
	}
	goto q
cf:
	h2 = m.G20
	if cb != h2 {
		goto q
	}
	h3 = m.G12
	if y == aQ {
		o = h3
		goto r
	}
	h4 = m.G11
	h5 = m.G12
	h6 = m.Env.PyUnicode_Equal(m, y, aQ)
	a = m.M
	if h6 != 0 {
		goto cg
	}
	dO = h4
ch:
	o = dO
	goto r
cg:
	dO = h5
	goto ch
b9:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dS <= dT {
		dU = dT
		goto ca
	}
	I = c
	J = o
	K = b
	L = e
	N = 218
	O = dS
	goto c
ci:
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[18])))
	F = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, e, iD)
	a = m.M
	if F != 0 {
		goto cj
	}
	p = c
	q = b
	r = e
	s = aq
	t = 220
	goto a
ck:
	if 1073741823 < aj {
		f = u
		j = c
		d = b
		g = i
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
	if aj == 1073741823 {
		f = u
		j = c
		d = b
		g = i
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj == 0 {
		aX = u
		goto p
	}
	f = u
	j = c
	d = b
	g = i
	h = e
	goto b
s:
	em = *(*int32)(unsafe.Add(a, uint32(e)+4))
	en = *(*int32)(unsafe.Add(a, uint32(em)+56))
	if en == 0 {
		goto cl
	}
	eo = *(*int32)(unsafe.Add(a, uint32(en)+4))
	if eo != 0 {
		goto ci
	}
cl:
	ix = *(*int32)(unsafe.Add(a, uint32(em)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ix
	iy = m.G1
	iz = m.G10
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+58379, b+32)
	a = m.M
	p = c
	q = b
	r = e
	s = aq
	t = 220
	goto a
ce:
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dZ {
		goto au
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d0
	if d0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	d1 = 219
	d2 = m.Env.PyObject_Size(m, b3)
	a = m.M
	if d2 != -1 {
		goto cm
	}
	p = c
	q = b
	r = e
	s = 0
	t = d1
	goto a
at:
	p = c
	q = b
	r = e
	s = 0
	t = 219
	goto a
cb:
	if 1073741823 < ah {
		f = o
		j = c
		d = b
		g = i
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	if ah == 1073741823 {
		f = o
		j = c
		d = b
		g = i
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah == 0 {
		aX = o
		goto p
	}
	f = o
	j = c
	d = b
	g = i
	h = e
	goto b
cc:
	dW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dW {
		dX = dW
		goto cd
	}
	goto at
cm:
	w = m.Env.PyLong_FromSsize_t(m, dY+d2+2)
	a = m.M
	if w == 0 {
		p = c
		q = b
		r = e
		s = 0
		t = d1
		goto a
	}
	ig = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == ig {
		goto av
	}
	ih = m.G11
	if w == ai {
		u = ih
		goto G
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ii = m.G34
	if d3 != ii {
		goto cn
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aR != cd {
		goto co
	}
	aS = int32(uint32(aR) >> 3)
cp:
	if aS == 0 {
		goto H
	}
	if aS == 1 {
		goto cq
	}
	d9 = aS<<2 + 8
	cf = aS
	cg = ai + d9
	ch = w + d9
cr:
	ik = *(*int32)(unsafe.Add(a, uint32(ch)))
	il = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = ik - il
	if uint32(cf) < 2 {
		aT = ci
		goto aw
	}
	ea = -4
	if ci == 0 {
		cf = cf + -1
		cg = cg + ea
		ch = ch + ea
		goto cr
	}
	aT = ci
aw:
	if aT == 0 {
		goto H
	}
	if aR&2 != 0 {
		goto cs
	}
	ed = aT
ct:
	ee = ed
cu:
	ir = m.G12
	if 0 < ee {
		as = ir
		goto ax
	}
H:
	is = m.G11
	as = is
ax:
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		u = as
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ef + 1
	u = as
G:
	eg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eg {
		goto ay
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eh
	if eh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	it = m.G12
	if u == it {
		goto az
	}
	iu = m.G11
	if u == iu {
		goto az
	}
	iv = m.G5
	if u != iv {
		goto cv
	}
az:
	iw = m.G12
	ek = base.B2i32(u == iw)
cw:
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if ek != 0 {
		goto ck
	}
	if 1073741823 < aj {
		goto s
	}
	el = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	if el != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto s
cq:
	ip = *(*int32)(unsafe.Add(a, uint32(w)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aT = ip - iq
	goto aw
aA:
	if cj != 0 {
		u = cj
		goto G
	}
	eb = 219
	ec = 0
	if w != 0 {
		I = c
		J = w
		K = b
		L = e
		N = eb
		O = ec
		goto c
	}
	W = c
	X = b
	Y = e
	Z = eb
	aa = ec
	goto e
av:
	io = m.Env.PyObject_RichCompare(m, w, ai, int32(4))
	a = m.M
	cj = io
	goto aA
cn:
	im = m.G33
	if d3 != im {
		goto av
	}
	in = Fn457(m, w, ai)
	a = m.M
	cj = in
	goto aA
co:
	d4 = 3
	ce = aR & d4
	d5 = cd & d4
	if uint32(d5) < uint32(ce) {
		goto H
	}
	ij = m.G12
	if uint32(ce) < uint32(d5) {
		as = ij
		goto ax
	}
	d6 = 3
	d7 = int32(uint32(aR) >> (uint(d6) % 32))
	d8 = (d7 - int32(uint32(cd)>>(uint(d6)%32))) * (1 - ce)
	if d8 != 0 {
		ee = d8
		goto cu
	}
	aS = d7
	goto cp
cs:
	ed = 0 - aT
	goto ct
cv:
	ei = 0
	ej = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if ei <= ej {
		ek = ej
		goto cw
	}
	au = u
	av = ei
	aw = 219
	goto h
cj:
	ep = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[19])))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[20])))
	if eq < 1 {
		goto aB
	}
	iE = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if iE != 20 {
		goto aB
	}
	er = m.G1
	es = eq + -1
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[20]))) = es
	at = *(*int32)(unsafe.Add(a, uint32(er+815268+es<<2)+744))
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = 0
	gD = 0
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = gD
	*(*int64)(unsafe.Add(a, uint32(at))) = gD
	iF = m.Env.PyObject_Init(m, at, be)
	a = m.M
	m.Env.PyObject_GC_Track(m, at)
	a = m.M
	G = at
cx:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ex + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = F
	ey = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ey {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ey + 1
cz:
	aU = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[21])))
	bg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[22])))
	bh = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[23])))
	bi = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[24])))
	iH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[25])))
	k = m.Env.X_PyObject_GC_New(m, iH)
	a = m.M
	if k == 0 {
		aV = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	iI = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = iI + 57
	ez = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ez {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ez + 1
cA:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = bj
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(bj)
	gE = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gE
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gE
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bj
	if bg == bj {
		goto aC
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eA + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = bg
	if bh == 0 {
		goto aD
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eB {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eB + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bh
	if bf == 0 {
		goto aE
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eC {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eC + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = bf
	if bi == 0 {
		goto aF
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eD {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eD + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bi
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eE {
		goto aG
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eF
	if eF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	eG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eG {
		goto aH
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eH
	if eH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+60)))
	iK = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(iK)
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	if iJ == ck {
		goto b7
	}
	iL = m.G1
	iM = m.G24
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	m.Env.PyErr_SetString(m, iN, iL+49784)
	a = m.M
	f3 = ck
	goto Z
I:
	bk = 220
	eI = m.G1
	Fn346(m, eI+31370, bk, eI+903)
	a = m.M
	cl = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eJ {
		au = F
		av = cl
		aw = bk
		goto h
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eK
	if eK != 0 {
		au = F
		av = cl
		aw = bk
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	au = F
	av = cl
	aw = bk
	goto h
aB:
	iG = *(*int32)(unsafe.Add(a, uint32(be)+152))
	et = m.T0[iG].(func(*base.Module, int32, int32) int32)(m, be, 0)
	a = m.M
	if et != 0 {
		G = et
		goto cx
	}
	eu = m.G5
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ev {
		aV = eu
		goto I
	}
	ew = m.G5
	*(*int32)(unsafe.Add(a, uint32(ew))) = ev + 1
	aV = ew
	goto I
bZ:
	eN = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eN {
		eO = eN
		goto b0
	}
	p = j
	q = d
	r = h
	s = f
	t = 222
	goto a
i:
	fZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fZ {
		goto aI
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f0
	if f0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	bo = a3
	bp = j
	bq = 0
	br = d
	bs = h
	bt = a2
	bu = a1
	goto S
b1:
	iU = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[26])))
	iV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eQ == 0 {
		goto cB
	}
	iW = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, g, eP)
	a = m.M
	B = iW
cC:
	if B != 0 {
		goto cD
	}
	p = j
	q = d
	r = h
	s = f
	t = 223
	goto a
cB:
	iX = m.Env.PyObject_GetAttr(m, g, eP)
	a = m.M
	B = iX
	goto cC
cD:
	iY = m.G12
	if B == iY {
		goto aJ
	}
	iZ = m.G11
	if B == iZ {
		goto aJ
	}
	i0 = m.G5
	if B != i0 {
		goto cE
	}
aJ:
	i1 = m.G12
	eT = base.B2i32(B == i1)
cF:
	eU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eU {
		goto aK
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eV
	if eV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	if eT != 0 {
		goto cG
	}
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eW + 1
cH:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = eX
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = v
	H = m.Env.PyObject_VectorcallMethod(m, i3, d+80, int32(-2147483647), eX)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	if H != 0 {
		goto cI
	}
	p = j
	q = d
	r = h
	s = f
	t = 224
	goto a
cE:
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if eR <= eS {
		eT = eS
		goto cF
	}
	a1 = f
	an = B
	a2 = 223
	a3 = eR
	goto i
aM:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = fq
	goto g
aN:
	fl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fl {
		goto aO
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fm
	if fm != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aO:
	jj = m.G12
	jk = m.G11
	if fk != 0 {
		goto cJ
	}
	ay = jj
cK:
	fn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fn {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fn + 1
cL:
	fo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fo {
		l = ay
		goto g
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fp
	if fp != 0 {
		l = ay
		goto g
	}
	fq = ay
	goto aM
cG:
	i8 = m.G12
	if E == i8 {
		goto aP
	}
	i9 = m.G11
	if E == i9 {
		goto aP
	}
	ja = m.G5
	if E != ja {
		goto cM
	}
aP:
	jb = m.G12
	e3 = base.B2i32(E == jb)
cN:
	if e3 != 0 {
		goto cO
	}
	l = f
	goto g
cI:
	i4 = m.G12
	if H == i4 {
		goto aQ
	}
	i5 = m.G11
	if H == i5 {
		goto aQ
	}
	i6 = m.G5
	if H != i6 {
		goto cP
	}
aQ:
	i7 = m.G12
	fk = base.B2i32(H == i7)
	goto aN
cP:
	e0 = 0
	e1 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if e0 <= e1 {
		fk = e1
		goto aN
	}
	a1 = f
	an = H
	a2 = 224
	a3 = e0
	goto i
cM:
	e2 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= e2 {
		e3 = e2
		goto cN
	}
	p = j
	q = d
	r = h
	s = f
	t = 225
	goto a
cO:
	e4 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[8])))
	cn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[28])))
	jd = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jc, cn, jd)
	a = m.M
	if aY == 0 {
		goto cQ
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e5 {
		T = aY
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = e5 + 1
	T = aY
aR:
	jh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ji = m.G21
	if jh == ji {
		goto cR
	}
	aZ = T
	ax = 0
	fc = d + 84
	fd = -2147483647
cS:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ax
	bl = Fn339(m, aZ, fc, fd)
	a = m.M
	if ax == 0 {
		goto J
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fe {
		goto J
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ff
	if ff != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	fg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fg {
		goto aS
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fh
	if fh != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aS:
	if bl == 0 {
		goto K
	}
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fi {
		l = bl
		goto g
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fj
	if fj != 0 {
		l = bl
		goto g
	}
	fq = bl
	goto aM
K:
	p = j
	q = d
	r = h
	s = f
	t = 226
	goto a
cQ:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cT
	}
	je = m.G15
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, e6, jf)
	a = m.M
	if jg == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	e7 = Fn349(m, cn)
	a = m.M
	if e7 == 0 {
		goto K
	}
	T = e7
	goto aR
cR:
	co = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e8 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e8 + 1
cU:
	e9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < e9 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = e9 + 1
cV:
	fa = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fa {
		goto aT
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fb
	if fb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aT:
	aZ = co
	ax = cp
	fc = d + 80
	fd = 2
	goto cS
cJ:
	ay = jk
	goto cK
b2:
	fr = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= fr {
		fs = fr
		goto b3
	}
	p = j
	q = d
	r = h
	s = l
	t = 227
	goto a
t:
	a5 = j
	a6 = d
	a7 = bn
	a8 = h
	a9 = l
	goto bd
b4:
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[29])))
	V = m.Env.PyNumber_Add(m, b3, jx)
	a = m.M
	if V != 0 {
		goto cW
	}
	p = j
	q = d
	r = h
	s = l
	t = 230
	goto a
b6:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = b3
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = g
	C = m.Env.PyObject_VectorcallMethod(m, js, d+80, int32(-2147483645), int32(0))
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fu {
		goto aU
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fv
	if fv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aU:
	fw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fw {
		goto aV
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fx
	if fx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aV:
	if C == 0 {
		p = j
		q = d
		r = h
		s = l
		t = 228
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fy {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fy + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = C
	jt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[6])))
	if ak == 0 {
		cq = C
		goto cY
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fz {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fz + 1
cZ:
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[11])))
	fA = m.Env.PyObject_VectorcallMethod(m, jv, d+80, int32(-2147483647), ak)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fB {
		goto aW
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fC
	if fC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aW:
	fD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fD {
		goto aX
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fE
	if fE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aX:
	fF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fF {
		goto aY
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fG
	if fG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aY:
	if fA != 0 {
		bn = fA
		goto t
	}
	cq = 0
cY:
	bo = cq
	bp = j
	bq = cq
	br = d
	bs = h
	bt = 228
	bu = l
	goto S
cW:
	jy = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[31])))
	jz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if fI == 0 {
		goto c0
	}
	jA = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, g, fH)
	a = m.M
	D = jA
c1:
	cr = 230
	if D != 0 {
		goto c2
	}
	a1 = l
	an = V
	a2 = cr
	a3 = 0
	goto i
c0:
	jB = m.Env.PyObject_GetAttr(m, g, fH)
	a = m.M
	D = jB
	goto c1
c2:
	fJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fJ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fJ + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = h
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = D
	fK = 0
	az = m.Env.PyObject_VectorcallMethod(m, jD, d+80, int32(-2147483646), fK)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fL {
		goto L
	}
	cs = fL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cs
	if cs != 0 {
		fN = cs
		goto c4
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fM {
		goto L
	}
	fN = fM
c4:
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fO
	if fO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if az == 0 {
		a1 = l
		an = V
		a2 = cr
		a3 = fK
		goto i
	}
	al = Fn459(m, V, az)
	a = m.M
	if al == 0 {
		a1 = l
		an = V
		a2 = cr
		a3 = az
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fP {
		goto aZ
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fQ
	if fQ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aZ:
	fR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fR {
		goto a0
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fS
	if fS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a0:
	jE = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[31])))
	jF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if fU == 0 {
		goto c5
	}
	jG = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, g, fT)
	a = m.M
	am = jG
c6:
	if am != 0 {
		goto c7
	}
	I = j
	J = al
	K = d
	L = h
	N = 230
	O = l
	goto c
c5:
	jH = m.Env.PyObject_GetAttr(m, g, fT)
	a = m.M
	am = jH
	goto c6
c7:
	bm = Fn459(m, al, am)
	a = m.M
	if bm == 0 {
		a4 = am
		aA = j
		aB = al
		aC = d
		aD = h
		aE = 230
		aF = l
		goto T
	}
	fV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fV {
		goto a1
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fW
	if fW != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a1:
	fX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fX {
		bn = bm
		goto t
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fY
	if fY != 0 {
		bn = bm
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bn = bm
	goto t
}
func Fn1387(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn1388(m, l0, a, 1)
	return b
}
func Fn4224(m *base.Module, l0 int32) {
	a := m.M
	var bB, bC, bD, bE, bF, bG, bH, b, X, Y, c, Z, aa, d, ab, ac int32
	var e, ad, ae, f, af, ag, g, ah, ai, h, aj, ak, i, al, am, j int32
	var an, ao, k, ap, aq, l, ar, as, n, at, au, o, av, aw, p, ax int32
	var ay, q, az, aA, r, aB, aC, s, aD, aE, t, aF, aG, u, aH, aI int32
	var v, aJ, aK, w, aL, aM, x, aN, aO, y, aP, aQ, z, aR, aS, A int32
	var aT, aU, B, aV, aW, C, aX, aY, D, aZ, a0, E, a1, a2, F, a3 int32
	var a4, G, a5, a6, H, a7, a8, I, a9, ba, J, bb, bc, K, bd, be int32
	var L, bf, bg, N, bh, bi, O, bj, bk, P, bl, bm, Q, bn, bo, R int32
	var bp, bq, S, br, bs, T, bt, bu, U, bv, bw, V, bx, by, bI, bz int32
	var W, bJ, bA, bK int32
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+196))
	if bC == 0 {
		goto a
	}
	bD = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bD != 0 {
		goto a
	}
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	if bG != bE+2218 {
		goto a
	}
	bH = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bH != 0 {
		goto U
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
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
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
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
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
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
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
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
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if P == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if Q == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if R == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if S == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if T == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if U == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if V == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	bI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[33])))
	if 7 < W {
		goto V
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bJ != 196 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[33]))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(bA+847380+W<<2+1912))) = l0
	return
U:
	return
V:
	bK = *(*int32)(unsafe.Add(a, uint32(bz)+160))
	m.T0[bK].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto U
}
func Fn5404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jd, b, ea, je, b3, eb, cJ, ec, cK, ed, cL, jf, jg, cM, ee, cN int32
	var ef, b4, jh, ji, jj, cO, jk, jl, eg, cP, cQ, eh, jm, ei, ej, cR int32
	var aX, aY, jn, jo, jp, jq, ek, el, b5, cS, cT, em, jr, en, eo, aZ int32
	var js, cU, jt, ep, eq, er, es, et, e, eu, ev, ju, ew, cV, jv, ex int32
	var jw, jx, aQ, ey, ez, ad, eA, eB, eC, a6, jy, jz, jA, jB, g, eD int32
	var A, a7, eE, jC, jD, eF, eG, b6, X, jE, eH, eI, B, cW, r, ae int32
	var jF, jG, eJ, jH, cX, eK, cY, eL, cZ, eM, c0, eN, eO, jI, jJ, jK int32
	var eP, eQ, eR, eS, c1, eT, eU, eV, a8, jL, jM, jN, jO, f, eW, eX int32
	var s, a9, eY, jP, jQ, eZ, e0, b7, af, jR, e1, e2, t, c2, u, ag int32
	var jS, jT, e3, jU, c3, e4, c4, e5, c5, e6, c6, e7, e8, jV, jW, jX int32
	var e9, fa, fb, fc, c7, fd, fe, jY, i, ff, c8, d, ba, fg, jZ, j0 int32
	var fh, fi, b8, j1, fj, aR, j, c9, fk, b9, C, v, w, k, Y, j2 int32
	var j3, fl, j4, da, fm, db, fn, fo, dc, dd, fp, fq, j5, j6, j7, de int32
	var fr, fs, ft, j8, df, j9, bb, fu, fv, ka, kb, kc, fw, ah, kd, ke int32
	var dg, dh, fx, fy, fz, fA, a0, fB, aS, fC, kf, kg, aT, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, h, bc, fO, fP, di, c, fQ, fR int32
	var fS, fT, fU, kh, ki, D, fV, fW, fX, fY, kj, kk, fZ, f0, f1, f2 int32
	var f3, ca, f4, kl, f5, km, dj, cb, cc, cd, f6, n, ce, bd, p, I int32
	var kn, ko, f7, kp, dk, f8, dl, f9, ga, dm, dn, gb, gc, kq, kr, ks int32
	var gd, ge, kt, gf, cf, gg, ku, kv, gh, gi, kw, gj, kx, a1, gk, do int32
	var ky, kz, kA, kB, kC, kD, kE, aU, gl, kF, kG, cg, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, dp, gy, gz, kH, be, ch, dq, kI, q int32
	var gA, gB, gC, gD, kJ, kK, gE, gF, gG, gH, gI, ci, kL, gJ, E, dr int32
	var cj, gK, ai, Z, kM, kN, gL, kO, ds, gM, dt, gN, du, gO, dv, gP int32
	var gQ, kP, kQ, kR, gR, gS, kS, kT, aa, ck, gT, gU, gV, gW, gX, cl int32
	var gY, kU, kV, cm, dw, cn, gZ, g0, g1, g2, g3, g4, g5, a2, o, g6 int32
	var g7, g8, g9, ha, hb, hc, aV, hd, he, hf, hg, hh, l, kW, hi, kX int32
	var hj, kY, kZ, x, co, hk, k0, k1, hl, hm, hn, cp, k2, ho, k3, cq int32
	var cr, dx, cs, hp, ct, y, bf, aj, z, k4, k5, hq, k6, dy, hr, dz int32
	var hs, dA, ht, dB, hu, hv, k7, k8, k9, hw, hx, hy, hz, hA, cu, hB int32
	var la, lb, hC, hD, cv, F, hE, hF, hG, hH, hI, lc, dC, hJ, ld, le int32
	var bg, hK, hL, cw, cx, cy, cz, cA, dD, dE, dF, dG, hM, hN, G, cB int32
	var hO, hP, dH, ab, lf, lg, lh, li, hQ, hR, hS, hT, lj, dI, hU, lk int32
	var ll, a3, a4, dJ, dK, hV, hW, hX, hY, H, cC, hZ, h0, dL, ac, lm int32
	var ln, lo, lp, h1, h2, h3, h4, lq, dM, h5, lr, ls, a5, bh, h6, h7 int32
	var h8, h9, bi, bj, bk, bl, bm, bn, bo, dN, dO, dP, dQ, ia, ib, ic int32
	var id, ie, bp, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, ir, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, is, it, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, iu, iv, aN, bC, bD, aO, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, aP, iw, ix, iy, iz, iA, iB, iC, iD, bN int32
	var bO, bP, bQ, iE, iF, iG, iH, iI, iJ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, iK, bR, bS, bT int32
	var aW, bU, bV, bW, cD, bX, bY, bZ, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cE, i3, i4, cF, i5, i6 int32
	var b0, cG, lt, lu, lv, cH, i7, i8, cI, i9, ja, jb, b1, b2 int32
	var lw, jc int64
	_, _, _, _, _ = jj, js, kx, kC, lv
	jd = m.G0
	b = jd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ea = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = je
	lw = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lw
	if l3 == 0 {
		goto af
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 < 0 {
		goto g
	}
	if b3 == 0 {
		goto af
	}
	eb = l1 + l2<<2
	switch l2 {
	case 0:
		goto bb
	case 1:
		goto ag
	case 2:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4 + 40497
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b4 + 24961
	jh = m.G10
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, b4+94797, b+16)
	a = m.M
h:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cI == 0 {
		goto w
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < i9 {
		goto w
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ja
	if ja != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
w:
	jb = m.G1
	Fn5134(m, jb+40487, 828, jb+2003)
	a = m.M
	b1 = b
	b2 = 0
i:
	m.G0 = b1 + 96
	return b2
g:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cH == 0 {
		goto h
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < i7 {
		goto h
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = i8
	if i8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 40497
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG + 24961
	lt = m.G10
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, cG+94797, b+48)
	a = m.M
	goto g
be:
	b0 = aX + 2
	goto c
bf:
	b0 = aX + 3
	goto c
j:
	el = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[36])))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[37])))
	if em < 1 {
		goto ah
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if jr != 20 {
		goto ah
	}
	en = m.G1
	eo = em + -1
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[37]))) = eo
	aZ = *(*int32)(unsafe.Add(a, uint32(en+855796+eo<<2)+2832))
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 0
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = jc
	*(*int64)(unsafe.Add(a, uint32(aZ))) = jc
	js = m.Env.PyObject_Init(m, aZ, b5)
	a = m.M
	m.Env.PyObject_GC_Track(m, aZ)
	a = m.M
	e = aZ
bg:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cT
	eu = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eu {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = eu + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cS
	ev = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ev {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ev + 1
bi:
	ju = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[38])))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if ex == 0 {
		goto bj
	}
	jw = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, cV, ew)
	a = m.M
	aQ = jw
bk:
	if aQ != 0 {
		goto bl
	}
	ey = 0
	bN = ey
	bO = ey
	bP = e
	bQ = 835
k:
	iE = bN
	iF = bO
	iG = bP
	iH = bQ
	iI = 0
bm:
	iJ = 0
	dR = iJ
	dS = iE
	dT = iF
	dU = iG
	dV = iH
	dW = iI
	dX = iJ
ai:
	dY = 0
	dZ = dR
	d0 = dS
	d1 = dY
	d2 = b
	d3 = dT
	d4 = dY
	d5 = dU
	d6 = dV
	d7 = dW
	d8 = dX
	d9 = dY
aj:
	iK = m.G1
	Fn5134(m, iK+40487, d6, iK+2003)
	a = m.M
	bR = dZ
	bS = d0
	bT = d1
	aW = d2
	bU = d3
	bV = d4
	bW = 0
	cD = d5
	bX = d7
	bY = d8
	bZ = d9
bn:
	if bS == 0 {
		goto x
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iL {
		goto x
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iM
	if iM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	if bU == 0 {
		goto y
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iN {
		goto y
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iO
	if iO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
y:
	if bX == 0 {
		goto z
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iP {
		goto z
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iQ
	if iQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
z:
	if bY == 0 {
		goto A
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iR {
		goto A
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iS
	if iS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
A:
	if bR == 0 {
		goto B
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iT {
		goto B
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iU
	if iU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
B:
	if bV == 0 {
		goto C
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iV {
		goto C
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iW
	if iW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
C:
	if bT == 0 {
		goto D
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iX {
		goto D
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iY
	if iY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
D:
	if bZ == 0 {
		goto E
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iZ {
		goto E
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = i0
	if i0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
E:
	i1 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < i1 {
		goto ak
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = i2
	if i2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ak:
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if cE == 0 {
		goto F
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < i3 {
		goto F
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = i4
	if i4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
F:
	cF = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if cF == 0 {
		b1 = aW
		b2 = bW
		goto i
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < i5 {
		b1 = aW
		b2 = bW
		goto i
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = i6
	if i6 != 0 {
		b1 = aW
		b2 = bW
		goto i
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	b1 = aW
	b2 = bW
	goto i
al:
	eg = (2 - l2) & 3
	if eg == 0 {
		cR = l2
		goto bo
	}
	cP = l2
	cQ = b + 72 + l2<<2
	eh = eg
bp:
	jm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if jm == 0 {
		b0 = cP
		goto c
	}
	ei = cP + 1
	ej = eh + -1
	if ej != 0 {
		cP = ei
		cQ = cQ + 4
		eh = ej
		goto bp
	}
	cR = ei
bo:
	if uint32(l2+1) < 3 {
		goto j
	}
	aX = cR
	aY = b + 72 + cR<<2
bq:
	jn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if jn == 0 {
		b0 = aX
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if jo != 0 {
		goto br
	}
	b0 = aX + 1
	goto c
bb:
	cO = 0
	jk = m.G1
	jl = Fn5294(m, l3, eb, b+80, cO, b+72, l2, b3, jk+40497, cO)
	a = m.M
	if jl < cO {
		goto g
	}
	goto al
af:
	if l2 != 2 {
		goto bd
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ee {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ee + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ef {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ef + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cN
	goto j
ag:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ed = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ed {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = ed + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = 0
	jf = m.G1
	jg = Fn5294(m, l3, eb, b+80, cL, b+72, l2, b3, jf+40497, cL)
	a = m.M
	if jg < cL {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto al
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ec {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ec + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cJ
	goto ag
br:
	jp = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	if jp == 0 {
		goto be
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	if jq == 0 {
		goto bf
	}
	ek = aX + 4
	if ek != 2 {
		aX = ek
		aY = aY + 16
		goto bq
	}
	goto j
ah:
	cU = 0
	jt = *(*int32)(unsafe.Add(a, uint32(b5)+152))
	ep = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, b5, cU)
	a = m.M
	if ep != 0 {
		e = ep
		goto bg
	}
	eq = 828
	er = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	if !(es <= 1073741823) {
		bN = cU
		bO = 0
		bP = er
		bQ = eq
		goto k
	}
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(et))) = es + 1
	bN = cU
	bO = 0
	bP = et
	bQ = eq
	goto k
bj:
	jx = m.Env.PyObject_GetAttr(m, cV, ew)
	a = m.M
	aQ = jx
	goto bk
bl:
	ez = m.Env.PySet_New(m, aQ)
	a = m.M
	if ez != 0 {
		goto bw
	}
	ad = 0
	ig = ad
	ih = aQ
	ii = 835
	ij = ad
	ik = ad
	il = ad
	im = ad
	in = ad
	io = ad
	ip = ad
	iq = ad
bx:
	bq = ig
	br = ih
	bs = ii
	bt = ij
	bu = ik
	bv = il
	bw = im
	bx = in
	by = io
	bz = ip
	bA = iq
	bB = 0
l:
	ir = 0
	az = ir
	aA = bq
	aB = ir
	aC = br
	aD = bs
	aE = bt
	aF = bu
	aG = bv
	aH = bw
	aI = bx
	aJ = by
	aK = bz
	aL = bA
	aM = bB
d:
	is = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < is {
		J = az
		K = aA
		L = aB
		N = aD
		O = aE
		P = aF
		Q = aG
		R = aH
		S = aI
		T = aJ
		U = aK
		V = aL
		W = aM
		goto a
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = it
	if it != 0 {
		J = az
		K = aA
		L = aB
		N = aD
		O = aE
		P = aF
		Q = aG
		R = aH
		S = aI
		T = aJ
		U = aK
		V = aL
		W = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	J = az
	K = aA
	L = aB
	N = aD
	O = aE
	P = aF
	Q = aG
	R = aH
	S = aI
	T = aJ
	U = aK
	V = aL
	W = aM
a:
	if V == 0 {
		aN = J
		bC = K
		bD = b
		aO = L
		bE = e
		bF = N
		bG = O
		bH = P
		bI = Q
		bJ = R
		bK = S
		bL = T
		bM = U
		aP = W
		goto m
	}
	ak = J
	al = K
	am = b
	an = L
	ao = e
	ap = N
	aq = O
	ar = P
	as = Q
	at = R
	au = S
	av = T
	aw = U
	ax = V
	ay = W
b:
	iu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iu {
		aN = ak
		bC = al
		bD = am
		aO = an
		bE = ao
		bF = ap
		bG = aq
		bH = ar
		bI = as
		bJ = at
		bK = au
		bL = av
		bM = aw
		aP = ay
		goto m
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iv
	if iv != 0 {
		aN = ak
		bC = al
		bD = am
		aO = an
		bE = ao
		bF = ap
		bG = aq
		bH = ar
		bI = as
		bJ = at
		bK = au
		bL = av
		bM = aw
		aP = ay
		goto m
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	aN = ak
	bC = al
	bD = am
	aO = an
	bE = ao
	bF = ap
	bG = aq
	bH = ar
	bI = as
	bJ = at
	bK = au
	bL = av
	bM = aw
	aP = ay
m:
	if aP == 0 {
		goto G
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iw {
		goto G
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ix
	if ix != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	if aO == 0 {
		goto H
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iy {
		goto H
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iz
	if iz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
H:
	if aN == 0 {
		goto I
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iA {
		goto I
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iB
	if iB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	dZ = bK
	d0 = bG
	d1 = bC
	d2 = bD
	d3 = bH
	d4 = bL
	d5 = bE
	d6 = bF
	d7 = bI
	d8 = bJ
	d9 = bM
	goto aj
am:
	bN = g
	bO = iC
	bP = e
	bQ = iD
	goto k
bw:
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ez
	eC = 0
	a6 = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[39])))
	jz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[40])))
	jA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[41])))
	jB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[42])))
	g = Fn5118(m, a6+716584, eC, jy, e, jz, jA, jB)
	a = m.M
	if g == 0 {
		bN = eC
		bO = 0
		bP = e
		bQ = 837
		goto k
	}
	eD = 0
	A = m.Env.PyList_New(m, eD)
	a = m.M
	if A == 0 {
		iC = eD
		iD = 841
		goto am
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	jC = m.G30
	if eE == jC {
		goto by
	}
	jD = m.G31
	if eE != jD {
		goto bz
	}
by:
	eF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eF {
		eG = 0
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eF + 1
	eG = 0
bA:
	eI = 0
	B = a7
	cW = eG
bB:
	r = 0
	ae = eI
J:
	if cW != 0 {
		goto bC
	}
	jF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jG = m.G30
	eJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jF != jG {
		goto bD
	}
	if eJ <= ae {
		goto n
	}
	jH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(jH+ae<<2)))
	eK = *(*int32)(unsafe.Add(a, uint32(cX)))
	if eK < 1073741824 {
		cZ = cX
		eM = eK
		goto ao
	}
	c0 = cX
ap:
	H = c0
	cC = ae + 1
bE:
	if r == 0 {
		goto K
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hZ {
		goto K
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h0
	if h0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	dL = 0
	ac = Fn5406(m, g, H)
	a = m.M
	if ac == dL {
		a5 = H
		bh = dL
		goto o
	}
	lm = m.G12
	if ac == lm {
		goto aq
	}
	ln = m.G11
	if ac == ln {
		goto aq
	}
	lo = m.G5
	if ac != lo {
		goto bF
	}
aq:
	lp = m.G12
	h2 = base.B2i32(ac == lp)
bG:
	h3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h3 {
		goto ar
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h4
	if h4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ar:
	if h2 == 0 {
		r = H
		ae = cC
		goto J
	}
	lq = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lq <= dM {
		goto bH
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < h5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = h5 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dM + 1
	lr = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(lr+dM<<2))) = H
	r = H
	ae = cC
	goto J
as:
	bp = 0
	ig = bp
	ih = ia
	ii = ib
	ij = g
	ik = ic
	il = id
	im = bp
	in = bp
	io = bp
	ip = bp
	iq = ie
	goto bx
L:
	ia = dN
	ib = dO
	ic = dP
	id = 0
	ie = dQ
	goto as
bz:
	b6 = m.Env.PyObject_GetIter(m, a7)
	a = m.M
	if b6 == 0 {
		X = 0
		ak = X
		al = X
		am = b
		an = X
		ao = e
		ap = 841
		aq = g
		ar = X
		as = X
		at = X
		au = X
		av = X
		aw = X
		ax = A
		ay = X
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jE)+112))
	if eH != 0 {
		eI = -1
		B = b6
		cW = eH
		goto bB
	}
	dN = b6
	dO = 841
	dP = 0
	dQ = A
	goto L
e:
	bo = 0
	bq = bo
	br = bi
	bs = bj
	bt = g
	bu = bk
	bv = bl
	bw = bo
	bx = bo
	by = bo
	bz = bo
	bA = bm
	bB = bn
	goto l
o:
	h6 = 841
	h7 = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h8 {
		goto at
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h9
	if h9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	bi = B
	bj = h6
	bk = h7
	bl = 0
	bm = A
	bn = bh
	goto e
bJ:
	a5 = H
	bh = dL
	goto o
bK:
	eX = 0
	s = m.Env.PyList_New(m, eX)
	a = m.M
	if s != 0 {
		goto bL
	}
	hX = 849
	hY = eX
bM:
	iE = g
	iF = f
	iG = e
	iH = hX
	iI = hY
	goto bm
bN:
	eW = 0
	if r == eW {
		goto bO
	}
	a5 = r
	bh = 0
	goto o
n:
	eP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eP {
		goto au
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eQ
	if eQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	if r == 0 {
		goto M
	}
	eR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eR {
		goto M
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eS
	if eS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	eT = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eT {
		goto av
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = eU
	if eU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
av:
	eV = 0
	a8 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[43])))
	jM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[40])))
	jN = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[41])))
	jO = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[44])))
	f = Fn5118(m, a8+716600, eV, jL, e, jM, jN, jO)
	a = m.M
	if f != 0 {
		goto bK
	}
	iC = eV
	iD = 844
	goto am
bC:
	eN = m.T0[cW].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if eN != 0 {
		H = eN
		cC = ae
		goto bE
	}
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto n
	}
	jI = m.G25
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = Fn5158(m, eO, jJ)
	a = m.M
	if jK == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
ao:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = eM + 1
	c0 = cZ
	goto ap
bD:
	if eJ <= ae {
		goto n
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B+16+ae<<2)))
	eL = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eL {
		c0 = cY
		goto ap
	}
	cZ = cY
	eM = eL
	goto ao
bO:
	dN = B
	dO = 841
	dP = eW
	dQ = A
	goto L
bL:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	jP = m.G30
	if eY == jP {
		goto bP
	}
	jQ = m.G31
	if eY != jQ {
		goto bQ
	}
bP:
	eZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eZ {
		e0 = 0
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eZ + 1
	e0 = 0
bR:
	e2 = 0
	t = a9
	c2 = e0
bS:
	u = 0
	ag = e2
N:
	if c2 != 0 {
		goto bT
	}
	jS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jT = m.G30
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if jS != jT {
		goto bU
	}
	if e3 <= ag {
		goto p
	}
	jU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(jU+ag<<2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if e4 < 1073741824 {
		c5 = c3
		e6 = e4
		goto aw
	}
	c6 = c3
ax:
	G = c6
	cB = ag + 1
bV:
	if u == 0 {
		goto O
	}
	hO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hO {
		goto O
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hP
	if hP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	dH = 0
	ab = Fn5405(m, f, G)
	a = m.M
	if ab == dH {
		a3 = G
		a4 = dH
		goto q
	}
	lf = m.G12
	if ab == lf {
		goto ay
	}
	lg = m.G11
	if ab == lg {
		goto ay
	}
	lh = m.G5
	if ab != lh {
		goto bW
	}
ay:
	li = m.G12
	hR = base.B2i32(ab == li)
bX:
	hS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hS {
		goto az
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hT
	if hT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
az:
	if hR != 0 {
		u = G
		ag = cB
		goto N
	}
	lj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if lj <= dI {
		goto bY
	}
	hU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hU {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hU + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dI + 1
	lk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(lk+dI<<2))) = G
	u = G
	ag = cB
	goto N
bQ:
	b7 = m.Env.PyObject_GetIter(m, a9)
	a = m.M
	if b7 == 0 {
		af = 0
		ak = af
		al = af
		am = b
		an = af
		ao = e
		ap = 849
		aq = g
		ar = f
		as = af
		at = af
		au = af
		av = af
		aw = af
		ax = s
		ay = af
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(jR)+112))
	if e1 != 0 {
		e2 = -1
		t = b7
		c2 = e1
		goto bS
	}
	dN = b7
	dO = 849
	dP = f
	dQ = s
	goto L
q:
	dJ = 849
	dK = 0
	hV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hV {
		bi = t
		bj = dJ
		bk = f
		bl = dK
		bm = s
		bn = a4
		goto e
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hW
	if hW != 0 {
		bi = t
		bj = dJ
		bk = f
		bl = dK
		bm = s
		bn = a4
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bi = t
	bj = dJ
	bk = f
	bl = dK
	bm = s
	bn = a4
	goto e
b0:
	a3 = G
	a4 = dH
	goto q
b1:
	c8 = 0
	d = m.Env.PyList_New(m, c8)
	a = m.M
	if d != 0 {
		goto b2
	}
	dR = c8
	dS = g
	dT = f
	dU = e
	dV = 853
	dW = i
	dX = 0
	goto ai
b3:
	ff = 0
	if u == ff {
		goto b4
	}
	a3 = u
	a4 = 0
	goto q
p:
	e9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e9 {
		goto aA
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fa
	if fa != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	if u == 0 {
		goto P
	}
	fb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fb {
		goto P
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fc
	if fc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	fd = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fd {
		goto aB
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = fe
	if fe != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aB:
	jY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = m.Env.PySet_New(m, jY)
	a = m.M
	if i != 0 {
		goto b1
	}
	hX = 852
	hY = 0
	goto bM
bT:
	e7 = m.T0[c2].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if e7 != 0 {
		G = e7
		cB = ag
		goto bV
	}
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto p
	}
	jV = m.G25
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = Fn5158(m, e8, jW)
	a = m.M
	if jX == 0 {
		goto b3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
aw:
	*(*int32)(unsafe.Add(a, uint32(c5))) = e6 + 1
	c6 = c5
	goto ax
bU:
	if e3 <= ag {
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(t+16+ag<<2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < e5 {
		c6 = c4
		goto ax
	}
	c5 = c4
	e6 = e5
	goto aw
b4:
	ia = t
	ib = 849
	ic = f
	id = ff
	ie = s
	goto as
b2:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	jZ = m.G30
	if fg == jZ {
		goto b5
	}
	j0 = m.G31
	if fg != j0 {
		goto b6
	}
b5:
	fh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fh {
		fi = 0
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fh + 1
	fi = 0
b7:
	j = ba
	c9 = fi
	fk = 0
b8:
	b9 = 0
	C = b9
	v = b9
	w = b9
	k = b9
	Y = fk
r:
	if c9 != 0 {
		goto b9
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j3 = m.G30
	fl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if j2 != j3 {
		goto ca
	}
	if fl <= Y {
		goto s
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	da = *(*int32)(unsafe.Add(a, uint32(j4+Y<<2)))
	fm = *(*int32)(unsafe.Add(a, uint32(da)))
	if fm < 1073741824 {
		fo = fm
		dc = da
		goto aC
	}
	dd = da
aD:
	h = dd
	bc = Y + 1
cb:
	if C == 0 {
		goto Q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		goto Q
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	di = 0
	c = m.Env.PyList_New(m, di)
	a = m.M
	if c != 0 {
		goto cc
	}
	fQ = 0
	ak = di
	al = v
	am = b
	an = fQ
	ao = e
	ap = 855
	aq = g
	ar = f
	as = i
	at = d
	au = h
	av = w
	aw = k
	ax = j
	ay = fQ
	goto b
b6:
	b8 = m.Env.PyObject_GetIter(m, ba)
	a = m.M
	if b8 == 0 {
		dR = c8
		dS = g
		dT = f
		dU = e
		dV = 854
		dW = i
		dX = d
		goto ai
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(j1)+112))
	if fj != 0 {
		j = b8
		c9 = fj
		fk = -1
		goto b8
	}
	aR = 0
	ak = aR
	al = aR
	am = b
	an = aR
	ao = e
	ap = 854
	aq = g
	ar = f
	as = i
	at = d
	au = aR
	av = aR
	aw = aR
	ax = b8
	ay = aR
	goto b
aE:
	J = 0
	K = o
	L = hM
	N = hN
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = k
	V = j
	W = n
	goto a
R:
	az = 0
	aA = o
	aB = dE
	aC = dF
	aD = dG
	aE = g
	aF = f
	aG = i
	aH = d
	aI = h
	aJ = c
	aK = k
	aL = j
	aM = n
	goto d
S:
	dD = 0
	if cy == dD {
		J = cw
		K = cx
		L = dD
		N = cz
		O = g
		P = f
		Q = i
		R = d
		S = h
		T = c
		U = k
		V = j
		W = cA
		goto a
	}
	az = cw
	aA = cx
	aB = dD
	aC = cy
	aD = cz
	aE = g
	aF = f
	aG = i
	aH = d
	aI = h
	aJ = c
	aK = k
	aL = j
	aM = cA
	goto d
cd:
	hK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hK {
		goto aF
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hL
	if hL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aF:
	cw = y
	cx = o
	cy = l
	cz = 858
	cA = n
	goto S
s:
	fr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fr {
		goto aG
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fs
	if fs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aG:
	ft = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[41])))
	df = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[45])))
	j9 = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, j8, df, j9)
	a = m.M
	if bb == 0 {
		goto ce
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fu {
		ah = bb
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fu + 1
	ah = bb
aH:
	kd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ke = m.G21
	if kd == ke {
		goto cf
	}
	a0 = ah
	fB = -2147483647
	aS = 0
	fC = b + 84
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	kf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kf
	kg = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[46])))
	if aT == 0 {
		fM = a0
		fN = aS
		goto ch
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fD {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fD + 1
ci:
	fE = m.Env.PyObject_Vectorcall(m, a0, fC, fB, aT)
	a = m.M
	if aS == 0 {
		goto T
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fF {
		goto T
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fG
	if fG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
T:
	fH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fH {
		goto aI
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fI
	if fI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aI:
	fJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aJ:
	if fE != 0 {
		goto cj
	}
	fL = 0
	fM = fL
	fN = fL
ch:
	aN = 0
	bC = v
	bD = b
	aO = fM
	bE = e
	bF = 868
	bG = g
	bH = f
	bI = i
	bJ = d
	bK = C
	bL = w
	bM = k
	aP = fN
	goto m
b9:
	fp = m.T0[c9].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if fp != 0 {
		h = fp
		bc = Y
		goto cb
	}
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto s
	}
	j5 = m.G25
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = Fn5158(m, fq, j6)
	a = m.M
	if j7 != 0 {
		goto ck
	}
	de = 0
	ak = de
	al = v
	am = b
	an = de
	ao = e
	ap = 854
	aq = g
	ar = f
	as = i
	at = d
	au = C
	av = w
	aw = k
	ax = j
	ay = de
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(dc))) = fo + 1
	dd = dc
	goto aD
ca:
	if fl <= Y {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(j+16+Y<<2)))
	fn = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fn {
		dd = db
		goto aD
	}
	fo = fn
	dc = db
	goto aC
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
aK:
	dZ = C
	d0 = g
	d1 = v
	d2 = b
	d3 = f
	d4 = w
	d5 = e
	d6 = 868
	d7 = i
	d8 = d
	d9 = k
	goto aj
ce:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cl
	}
	ka = m.G15
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fv, kb)
	a = m.M
	if kc == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	fw = Fn5132(m, df)
	a = m.M
	if fw == 0 {
		goto aK
	}
	ah = fw
	goto aH
cf:
	dg = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < fx {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = fx + 1
cm:
	fy = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < fy {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = fy + 1
cn:
	fz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fz {
		goto aL
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fA
	if fA != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aL:
	a0 = dg
	fB = 2
	aS = dh
	fC = b + 80
	goto cg
cj:
	bR = C
	bS = g
	bT = v
	aW = b
	bU = f
	bV = w
	bW = fE
	cD = e
	bX = i
	bY = d
	bZ = k
	goto bn
cc:
	if w == 0 {
		goto U
	}
	fR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fR {
		goto U
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fS
	if fS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fT + 1
co:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fU
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	D = m.Env.PyObject_VectorcallMethod(m, ki, b+80, int32(-2147483647), fU)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fV {
		goto aM
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fW
	if fW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	if D == 0 {
		fX = 0
		ak = di
		al = v
		am = b
		an = fX
		ao = e
		ap = 856
		aq = g
		ar = f
		as = i
		at = d
		au = h
		av = c
		aw = k
		ax = j
		ay = fX
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kj = m.G30
	if fY == kj {
		goto cp
	}
	kk = m.G31
	if fY != kk {
		goto cq
	}
cp:
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if fZ <= 1073741823 {
		goto cr
	}
	n = D
	ce = 0
	bd = 0
V:
	p = v
	I = ce
f:
	if bd != 0 {
		goto cs
	}
	kn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ko = m.G30
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if kn != ko {
		goto ct
	}
	if f7 <= I {
		goto t
	}
	kp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(kp+I<<2)))
	f8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if f8 < 1073741824 {
		ga = f8
		dm = dk
		goto aN
	}
	dn = dk
aO:
	a2 = I + 1
	o = dn
cu:
	if p == 0 {
		goto W
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g6 {
		goto W
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g7
	if g7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g9 = m.Env.PySet_Contains(m, g8, o)
	a = m.M
	if -1 < g9 {
		hc = g9
		goto aP
	}
	ha = 0
	hb = Fn5328(m, g8, o)
	a = m.M
	if ha <= hb {
		hc = hb
		goto aP
	}
	hM = ha
	hN = 857
	goto aE
aQ:
	if 1073741823 < dj {
		n = cb
		ce = cc
		bd = cd
		goto V
	}
	f6 = dj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f6
	if f6 != 0 {
		n = cb
		ce = cc
		bd = cd
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = cb
	ce = cc
	bd = cd
	goto V
cq:
	f2 = 856
	f3 = 0
	ca = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if ca != 0 {
		goto cv
	}
	f4 = 0
	az = f4
	aA = v
	aB = f3
	aC = D
	aD = f2
	aE = g
	aF = f
	aG = i
	aH = d
	aI = h
	aJ = c
	aK = k
	aL = j
	aM = f4
	goto d
cr:
	f0 = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	f1 = 0
	dj = f0
	cb = D
	cc = f1
	cd = f1
	goto aQ
cv:
	kl = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(kl)+112))
	if f5 == 0 {
		az = 0
		aA = v
		aB = f3
		aC = D
		aD = f2
		aE = g
		aF = f
		aG = i
		aH = d
		aI = h
		aJ = c
		aK = k
		aL = j
		aM = ca
		goto d
	}
	km = *(*int32)(unsafe.Add(a, uint32(D)))
	dj = km
	cb = ca
	cc = -1
	cd = f5
	goto aQ
aR:
	g5 = 0
	J = g5
	K = p
	L = g5
	N = g3
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = k
	V = j
	W = g4
	goto a
t:
	gd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gd {
		goto aS
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ge
	if ge != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aS:
	kt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kt != 0 {
		goto cw
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gf <= cf {
		goto aT
	}
	if cf <= gf>>1 {
		goto aT
	}
	gg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gg {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gg + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cf + 1
	ku = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ku+cf<<2))) = h
	g1 = p
	g2 = k
cy:
	C = h
	v = g1
	w = c
	k = g2
	Y = bc
	goto r
cs:
	gb = m.T0[bd].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if gb != 0 {
		a2 = I
		o = gb
		goto cu
	}
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto t
	}
	kq = m.G25
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = Fn5158(m, gc, kr)
	a = m.M
	if ks != 0 {
		goto cz
	}
	g3 = 856
	g4 = n
	goto aR
aN:
	*(*int32)(unsafe.Add(a, uint32(dm))) = ga + 1
	dn = dm
	goto aO
ct:
	if f7 <= I {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(n+16+I<<2)))
	f9 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < f9 {
		dn = dl
		goto aO
	}
	ga = f9
	dm = dl
	goto aN
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
cw:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gh + 1
cA:
	gi = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[48])))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[49])))
	kx = m.Env.PyObject_GetOptionalAttr(m, kw, gj, b+80)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 != 0 {
		goto cB
	}
	gk = 863
	do = 0
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == do {
		goto cC
	}
	bq = p
	br = c
	bs = gk
	bt = g
	bu = f
	bv = i
	bw = d
	bx = h
	by = c
	bz = k
	bA = j
	bB = do
	goto l
aT:
	kv = m.Env.PyList_Append(m, d, h)
	a = m.M
	if kv != -1 {
		C = h
		v = p
		w = c
		Y = bc
		goto r
	}
	g3 = 860
	g4 = 0
	goto aR
cB:
	kD = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	kE = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[50])))
	if aU != 0 {
		goto cD
	}
	gu = a1
	gv = c
cE:
	cw = gu
	cx = p
	cy = gv
	cz = 863
	cA = 0
	goto S
cC:
	*(*int32)(unsafe.Add(a, uint32(b))) = gj
	kz = m.G1
	kA = m.G16
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, kz+64208, b)
	a = m.M
	bq = p
	br = c
	bs = gk
	bt = g
	bu = f
	bv = i
	bw = d
	bx = h
	by = c
	bz = k
	bA = j
	bB = do
	goto l
cF:
	gw = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gw {
		goto aU
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gx
	if gx != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aU:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		gz = dp
		goto cG
	}
	gy = dp + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gy
	gz = gy
cG:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kH < 1 {
		cm = p
		dw = gz
		cn = k
		goto aV
	}
	be = p
	ch = k
	dq = 0
cH:
	kI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(kI+dq<<2)))
	gA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gA {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gA + 1
cI:
	if be == 0 {
		goto X
	}
	gB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gB {
		goto X
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gC
	if gC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
X:
	gD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kJ = m.G30
	if gD == kJ {
		goto cJ
	}
	kK = m.G31
	if gD != kK {
		goto cK
	}
cJ:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gF {
		E = q
		dr = gE
		cj = gE
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gF + 1
	gG = 0
	E = q
	dr = gG
	cj = gG
aW:
	gK = dq + 1
	ai = dr
	Z = ch
Y:
	if cj != 0 {
		goto cL
	}
	kM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kN = m.G30
	gL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if kM != kN {
		goto cM
	}
	if gL <= ai {
		goto u
	}
	kO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(kO+ai<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(ds)))
	if gM < 1073741824 {
		du = ds
		gO = gM
		goto aX
	}
	dv = ds
aY:
	aa = dv
	ck = ai + 1
cN:
	if Z == 0 {
		goto Z
	}
	gT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Z:
	gV = 0
	gW = m.Env.PySequence_Contains(m, d, aa)
	a = m.M
	if gV <= gW {
		goto cO
	}
	g0 = 866
cP:
	J = gV
	K = q
	L = E
	N = g0
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = aa
	V = j
	W = c
	goto a
cD:
	gl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gl {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gl + 1
cQ:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[51])))
	cg = m.Env.PyObject_VectorcallMethod(m, kG, b+80, int32(-2147483647), aU)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gm {
		goto aZ
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gn
	if gn != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	gp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gp {
		goto a0
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gq
	if gq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a0:
	gr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gr {
		goto a1
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gs
	if gs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a1:
	if cg != 0 {
		goto cF
	}
	gt = 0
	gu = gt
	gv = gt
	goto cE
aV:
	if 1073741823 < dw {
		C = h
		v = cm
		w = c
		k = cn
		Y = bc
		goto r
	}
	gZ = dw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gZ
	if gZ != 0 {
		C = h
		v = cm
		w = c
		k = cn
		Y = bc
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g1 = cm
	g2 = cn
	goto cy
cR:
	g0 = 867
	goto cP
cK:
	gH = 865
	gI = 0
	ci = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if ci == 0 {
		J = gI
		K = q
		L = 0
		N = gH
		O = g
		P = f
		Q = i
		R = d
		S = h
		T = c
		U = ch
		V = j
		W = c
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(kL)+112))
	if gJ != 0 {
		E = ci
		dr = -1
		cj = gJ
		goto aW
	}
	J = gI
	K = q
	L = ci
	N = gH
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = ch
	V = j
	W = c
	goto a
u:
	gR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gR {
		goto a2
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gS
	if gS != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	kS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gK < kS {
		be = q
		ch = Z
		dq = gK
		goto cH
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = q
	dw = kT
	cn = Z
	goto aV
cL:
	gP = m.T0[cj].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if gP != 0 {
		aa = gP
		ck = ai
		goto cN
	}
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto u
	}
	kP = m.G25
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn5158(m, gQ, kQ)
	a = m.M
	if kR != 0 {
		goto cS
	}
	J = 0
	K = q
	L = E
	N = 865
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = Z
	V = j
	W = c
	goto a
aX:
	*(*int32)(unsafe.Add(a, uint32(du))) = gO + 1
	dv = du
	goto aY
cM:
	if gL <= ai {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(E+16+ai<<2)))
	gN = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gN {
		dv = dt
		goto aY
	}
	du = dt
	gO = gN
	goto aX
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
cO:
	if gW != 0 {
		ai = ck
		Z = aa
		goto Y
	}
	gX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gX <= cl {
		goto a3
	}
	if cl <= gX>>1 {
		goto a3
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gY {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = gY + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cl + 1
	kU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kU+cl<<2))) = aa
	ai = ck
	Z = aa
	goto Y
a3:
	kV = m.Env.PyList_Append(m, d, aa)
	a = m.M
	if kV != -1 {
		ai = ck
		Z = aa
		goto Y
	}
	goto cR
aP:
	if hc != 0 {
		p = o
		I = a2
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hd {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = hd + 1
cU:
	he = m.Env.PyObject_IsSubclass(m, aV, o)
	a = m.M
	if he == -1 {
		dE = 0
		dF = aV
		dG = 857
		goto R
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hf {
		goto a4
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hg
	if hg != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a4:
	if he == 0 {
		p = o
		I = a2
		goto f
	}
	hh = 0
	l = m.Env.PyList_New(m, hh)
	a = m.M
	if l == 0 {
		hM = hh
		hN = 858
		goto aE
	}
	kW = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[38])))
	kX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if hj == 0 {
		goto cV
	}
	kY = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, o, hi)
	a = m.M
	x = kY
cW:
	co = 858
	if x != 0 {
		goto cX
	}
	bq = o
	br = l
	bs = co
	bt = g
	bu = f
	bv = i
	bw = d
	bx = h
	by = c
	bz = k
	bA = j
	bB = n
	goto l
cV:
	kZ = m.Env.PyObject_GetAttr(m, o, hi)
	a = m.M
	x = kZ
	goto cW
cX:
	hk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k0 = m.G30
	if hk == k0 {
		goto cY
	}
	k1 = m.G31
	if hk != k1 {
		goto cZ
	}
cY:
	hl = *(*int32)(unsafe.Add(a, uint32(x)))
	if hl <= 1073741823 {
		goto c0
	}
	ct = 0
	y = x
	bf = 0
aa:
	aj = ct
	z = 0
ab:
	if bf != 0 {
		goto c1
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k5 = m.G30
	hq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if k4 != k5 {
		goto c2
	}
	if hq <= aj {
		goto v
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(k6+aj<<2)))
	hr = *(*int32)(unsafe.Add(a, uint32(dy)))
	if hr < 1073741824 {
		dA = dy
		ht = hr
		goto a5
	}
	dB = dy
a6:
	cv = aj + 1
	F = dB
c3:
	if z == 0 {
		goto ac
	}
	hE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hE {
		goto ac
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hF
	if hF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	hG = m.Env.PySet_Contains(m, i, F)
	a = m.M
	if -1 < hG {
		hI = hG
		goto c4
	}
	hH = Fn5328(m, i, F)
	a = m.M
	if hH < 0 {
		bg = F
		goto ad
	}
	hI = hH
c4:
	if hI != 1 {
		aj = cv
		z = F
		goto ab
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lc <= dC {
		goto c5
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hJ {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hJ + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dC + 1
	ld = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(ld+dC<<2))) = F
	aj = cv
	z = F
	goto ab
a7:
	if 1073741823 < dx {
		ct = cq
		y = cr
		bf = cs
		goto aa
	}
	hp = dx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hp
	if hp != 0 {
		ct = cq
		y = cr
		bf = cs
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ct = cq
	y = cr
	bf = cs
	goto aa
cZ:
	cp = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if cp == 0 {
		dE = x
		dF = l
		dG = co
		goto R
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(k2)+112))
	if ho != 0 {
		goto c7
	}
	az = cp
	aA = o
	aB = x
	aC = l
	aD = co
	aE = g
	aF = f
	aG = i
	aH = d
	aI = h
	aJ = c
	aK = k
	aL = j
	aM = n
	goto d
c0:
	hm = hl + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = hm
	hn = 0
	cq = hn
	cr = x
	dx = hm
	cs = hn
	goto a7
c7:
	k3 = *(*int32)(unsafe.Add(a, uint32(x)))
	cq = -1
	cr = cp
	dx = k3
	cs = ho
	goto a7
ad:
	goto cd
c8:
	bg = F
	goto ad
a8:
	hC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hC {
		p = o
		I = a2
		goto f
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hD
	if hD != 0 {
		p = o
		I = a2
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
	I = a2
	goto f
c9:
	if z != 0 {
		bg = z
		goto ad
	}
	cw = y
	cx = o
	cy = l
	cz = 858
	cA = n
	goto S
v:
	hw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hw {
		goto a9
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hx
	if hx != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a9:
	if z == 0 {
		goto ae
	}
	hy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hy {
		goto ae
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hz
	if hz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hA <= cu {
		goto ba
	}
	if cu <= hA>>1 {
		goto ba
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hB {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = hB + 1
da:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(la+cu<<2))) = l
	goto a8
c1:
	hu = m.T0[bf].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if hu != 0 {
		cv = aj
		F = hu
		goto c3
	}
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto v
	}
	k7 = m.G25
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = Fn5158(m, hv, k8)
	a = m.M
	if k9 == 0 {
		goto c9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
a5:
	*(*int32)(unsafe.Add(a, uint32(dA))) = ht + 1
	dB = dA
	goto a6
c2:
	if hq <= aj {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y+16+aj<<2)))
	hs = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hs {
		dB = dz
		goto a6
	}
	dA = dz
	ht = hs
	goto a5
ba:
	lb = m.Env.PyList_Append(m, c, l)
	a = m.M
	if lb != -1 {
		goto a8
	}
	dE = 0
	dF = l
	dG = co
	goto R
c5:
	le = m.Env.PyList_Append(m, l, F)
	a = m.M
	if le == 0 {
		aj = cv
		z = F
		goto ab
	}
	goto c8
bW:
	hQ = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if 0 <= hQ {
		hR = hQ
		goto bX
	}
	a3 = G
	a4 = ab
	goto q
bY:
	ll = m.Env.PyList_Append(m, s, G)
	a = m.M
	if ll == 0 {
		u = G
		ag = cB
		goto N
	}
	goto b0
bF:
	h1 = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if 0 <= h1 {
		h2 = h1
		goto bG
	}
	a5 = H
	bh = ac
	goto o
bH:
	ls = m.Env.PyList_Append(m, A, H)
	a = m.M
	if ls == 0 {
		r = H
		ae = cC
		goto J
	}
	goto bJ
at:
	bi = B
	bj = h6
	bk = h7
	bl = 0
	bm = A
	bn = bh
	goto e
}
func Fn5777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, gN, d, gO, bN, bO, cp, bP, gP, gQ, ak, bk, gR, gS, gT, bl int32
	var cq, b, bm, gU, gV, cr, gW, cs, gX, bn, gY, gZ, g0, ct, cu, g1 int32
	var h, aL, bQ, g2, cv, cw, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, bo, bR, bS, cx, cy, al, he, hf, a7, bp, cz, bT, hg, hh, a8 int32
	var cA, cB, cC, cD, cE, bU, cF, hi, bV, hj, a9, cG, cH, cI, hk, hl int32
	var hm, bW, hn, bq, bX, c, ho, hp, cJ, aM, cK, cL, ba, hq, C, cM int32
	var aN, hr, bY, am, hs, cN, bZ, cO, b0, cP, ht, an, ao, ap, b1, cQ int32
	var br, hu, bb, hv, hw, b2, hx, hy, hz, hA, cR, cS, cT, Y, cU, cV int32
	var I, hB, hC, hD, hE, hF, b3, cW, cX, aO, cY, hG, hH, bc, hI, hJ int32
	var b4, hK, hL, hM, hN, cZ, J, hO, hP, hQ, hR, hS, b5, c0, c1, aP int32
	var bd, c2, c3, b6, c4, bs, hT, be, hU, hV, b7, hW, hX, hY, hZ, c5 int32
	var K, h0, h1, h2, h3, h4, b8, c6, c7, aQ, c8, h5, c9, h6, h7, da int32
	var db, dc, dd, de, bt, h8, h9, df, dg, ia, ib, dh, di, ic, id, dj int32
	var aR, ie, ig, dk, dl, dm, dn, do, bu, ih, ii, dp, dq, ij, ik, dr int32
	var ds, il, im, dt, aS, in, io, du, dv, dw, dx, dy, dz, ip, iq, dA int32
	var aT, ir, is, dB, dC, dD, dE, dF, bv, it, iu, dG, dH, iv, iw, dI int32
	var dJ, ix, iy, dK, aU, iz, iA, dL, dM, dN, dO, dP, dQ, iB, iC, dR int32
	var aV, iD, iE, dS, dT, dU, dV, dW, bw, iF, iG, f, iH, dX, iI, dY int32
	var iJ, iK, L, b9, dZ, iL, iM, iN, d0, iO, iP, iQ, d1, d2, iR, d3 int32
	var iS, d4, iT, iU, N, ca, d5, iV, iW, iX, d6, iY, iZ, i0, d7, d8 int32
	var O, d9, ea, bx, i1, i2, g, i3, eb, i4, ec, i5, i6, P, cb, ed int32
	var i7, i8, i9, ee, ja, jb, jc, ef, eg, jd, eh, je, ei, jf, jg, Q int32
	var cc, ej, jh, ji, jj, ek, jk, jl, jm, el, em, R, en, eo, by, jn int32
	var jo, i, jp, ep, jq, eq, jr, js, aq, er, es, jt, ju, jv, et, eu int32
	var jw, ev, jx, ew, jy, jz, ar, ex, ey, jA, jB, jC, ez, eA, S, eB int32
	var eC, bz, jD, jE, e, jF, eD, jG, eE, jH, jI, as, eF, eG, jJ, jK int32
	var jL, eH, eI, jM, eJ, jN, eK, jO, jP, at, eL, eM, jQ, jR, jS, eN int32
	var eO, jT, eP, jU, eQ, jV, jW, au, eR, eS, jX, jY, jZ, eT, eU, j0 int32
	var eV, j1, eW, j2, j3, av, eX, eY, j4, j5, j6, eZ, e0, T, e1, e2 int32
	var bA, j7, j8, j, j9, e3, ka, e4, kb, kc, aw, e5, e6, kd, ke, kf int32
	var e7, e8, kg, e9, kh, fa, ki, kj, ax, fb, fc, kk, kl, km, fd, fe int32
	var Z, ff, fg, bB, bC, fh, aW, aX, aY, aZ, fi, fj, fk, fl, cd, fm int32
	var fn, fo, fp, fq, fr, fs, ft, D, E, F, G, fu, bf, fv, bD, kn int32
	var ko, U, kp, fw, kq, fx, kr, ks, aa, fy, ce, fz, kt, ku, kv, fA int32
	var kw, kx, ky, fB, bE, fC, V, fD, fE, cf, q, r, cg, bg, fF, bF int32
	var kz, kA, W, kB, fG, kC, fH, kD, kE, ab, fI, bG, fJ, kF, kG, kH int32
	var fK, kI, kJ, kK, fL, bH, fM, X, s, t, u, ch, ci, cj, ck, fN int32
	var ay, az, aA, aB, aC, aD, k, l, n, o, p, fO, fP, fQ, fR, fS int32
	var fT, a0, a1, a2, a3, a4, a5, fU, cl, A, v, w, x, y, z, B int32
	var kL, kM, kN, bI, fV, fW, fX, aE, aF, aG, aH, aI, fY, kO, kP, a6 int32
	var fZ, f0, kQ, kR, f1, kS, f2, kT, kU, f3, cm, kV, f4, kW, kX, kY int32
	var kZ, k0, k1, k2, k3, k4, k5, k6, bJ, k7, ac, k8, k9, bh, bK, f5 int32
	var la, lb, bi, f6, f7, lc, cn, f8, ld, f9, le, lf, ga, gb, lg, gc int32
	var lh, gd, aJ, aK, ge, gf, gg, gh, gi, gj, gk, gl, gm, li, bL, gn int32
	var gp, gq, gr, gs, gt, ad, ae, af, ag, ah, ai, aj, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, H, bM, gK, gL int32
	var gM, bj int32
	var lj int64
	_, _ = gT, g0
	co = 0
	gN = m.G0
	d = gN - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = co
	gO = m.G1
	lj = *(*int64)(unsafe.Add(a, uint32(gO)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = lj
	if l3 == co {
		goto S
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bN < 0 {
		goto i
	}
	if bN == 0 {
		goto S
	}
	switch l2 {
	case 0:
		goto T
	case 1:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 32163
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bn + 4379
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bn + 95378
	gY = m.G10
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, bn+94797, d)
	a = m.M
i:
	gM = m.G1
	Fn5726(m, gM+32155, 82, gM+3406)
	a = m.M
	bj = 0
o:
	m.G0 = d + 64
	return bj
g:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bM == 0 {
		bj = H
		goto o
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gK {
		bj = H
		goto o
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gL
	if gL != 0 {
		bj = H
		goto o
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	bj = H
	goto o
U:
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
	H = gJ
	goto g
m:
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gu {
		goto V
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gv
	if gv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if af == 0 {
		goto B
	}
	gw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gw {
		goto B
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gx
	if gx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if ah == 0 {
		goto C
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gy {
		goto C
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	if gz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if ai == 0 {
		goto D
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gA {
		goto D
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gB
	if gB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	if ag == 0 {
		goto E
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gC {
		goto E
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gD
	if gD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	if aj == 0 {
		goto F
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gE {
		goto F
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gF
	if gF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if ad == 0 {
		H = ae
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gG {
		H = ae
		goto g
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gH
	if gH != 0 {
		H = ae
		goto g
	}
	gI = ad
	gJ = ae
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(bL))) = gt + 1
	ad = gq
	ae = bL
	af = bL
	ag = gn
	ah = gs
	ai = gr
	aj = gp
	goto m
aS:
	Fn5728(m, aN, ao, an, ap)
	a = m.M
	gm = m.G1
	Fn5726(m, gm+32155, B, gm+3406)
	a = m.M
	li = m.G5
	ad = x
	ae = 0
	af = li
	ag = v
	ah = z
	ai = y
	aj = w
	goto m
X:
	gl = m.G1
	Fn5726(m, gl+32155, gf, gl+3406)
	a = m.M
	ad = ge
	ae = 0
	af = gg
	ag = gh
	ah = gi
	ai = gj
	aj = gk
	goto m
n:
	fY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fY {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fY + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = b
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c
	a6 = m.Env.PyObject_VectorcallMethod(m, kP, d+56, int32(-2147483646), int32(0))
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fZ {
		goto Y
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f0
	if f0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	kQ = m.G5
	if a6 != 0 {
		goto aU
	}
	aJ = 124
	aK = kQ
j:
	ge = aG
	gf = aJ
	gg = aK
	gh = aE
	gi = aI
	gj = aH
	gk = aF
	goto X
c:
	Fn5713(m, A)
	a = m.M
	kL = m.G3
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = Fn5725(m, aN, kM)
	a = m.M
	if kN == 0 {
		goto aS
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = fV
	if bI == fV {
		goto G
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fW {
		goto G
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fX
	if fX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
G:
	Fn5728(m, aN, ao, an, ap)
	a = m.M
	aE = v
	aF = w
	aG = x
	aH = y
	aI = z
	goto n
Z:
	cl = 0
	A = ab
	v = fU
	w = cl
	x = cl
	y = cl
	z = W
	B = fI
	goto c
k:
	A = a0
	v = a1
	w = a2
	x = a3
	y = a4
	z = 0
	B = a5
	goto c
d:
	if ao == 0 {
		goto H
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fO {
		goto H
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fP
	if fP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	if an == 0 {
		goto I
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fQ {
		goto I
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fR
	if fR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
I:
	if ap == 0 {
		aE = k
		aF = l
		aG = n
		aH = o
		aI = p
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fS {
		aE = k
		aF = l
		aG = n
		aH = o
		aI = p
		goto n
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fT
	if fT != 0 {
		aE = k
		aF = l
		aG = n
		aH = o
		aI = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aE = k
	aF = l
	aG = n
	aH = o
	aI = p
	goto n
h:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	k = az
	l = aA
	n = aB
	o = aC
	p = aD
	goto d
J:
	fN = 0
	a0 = fN
	a1 = ch
	a2 = ci
	a3 = cj
	a4 = fN
	a5 = ck
	goto k
b:
	ch = s
	ci = t
	cj = 0
	ck = u
	goto J
p:
	bF = 0
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[54])))
	W = Fn5723(m, kA, bF, bF)
	a = m.M
	if W != 0 {
		goto aV
	}
	s = bF
	t = 0
	u = 94
	goto b
q:
	if 1073741823 < bg {
		goto p
	}
	fF = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fF
	if fF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto p
a:
	cg = 0
	a0 = b
	a1 = q
	a2 = cg
	a3 = cg
	a4 = cg
	a5 = r
	goto k
K:
	q = 0
	r = cf
	goto a
aa:
	if cY == 0 {
		goto aW
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = hG
	goto q
r:
	cV = 93
	I = m.Env.PyObject_RichCompare(m, b, bb, int32(2))
	a = m.M
	if I == 0 {
		cf = cV
		goto K
	}
	hB = m.G12
	if I == hB {
		goto ab
	}
	hC = m.G11
	if I == hC {
		goto ab
	}
	hD = m.G5
	if I != hD {
		goto aX
	}
ab:
	hE = m.G12
	b3 = base.B2i32(I == hE)
aY:
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto ac
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	aO = 0
	if b3 < aO {
		A = b
		v = aO
		w = aO
		x = aO
		y = aO
		z = aO
		B = cV
		goto c
	}
	cY = b3
	goto aa
f:
	cU = m.G1
	Fn5726(m, cU+32155, Y, cU+3406)
	a = m.M
	H = 0
	goto g
ad:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	Y = aL
	goto f
aZ:
	if 1073741823 < bp {
		Y = aL
		goto f
	}
	cS = bp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cS
	if cS != 0 {
		Y = aL
		goto f
	}
	cT = al
	goto ad
a0:
	if 1073741823 < bR {
		Y = aL
		goto f
	}
	cR = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		Y = aL
		goto f
	}
	cT = h
	goto ad
a1:
	cF = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[55])))
	bV = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[56])))
	hj = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, hi, bV, hj)
	a = m.M
	if a9 == 0 {
		goto a2
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cG {
		c = a9
		goto ae
	}
	cH = cG + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cH
	bq = a9
	bX = cH
a3:
	if 1073741823 < bX {
		c = bq
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = bX + 1
	c = bq
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = b
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c
	cJ = 0
	aM = m.Env.PyObject_VectorcallMethod(m, hp, d+56, int32(-2147483646), cJ)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if aM != 0 {
		goto a4
	}
	ba = 0
	ge = ba
	gf = 89
	gg = cJ
	gh = ba
	gi = ba
	gj = ba
	gk = ba
	goto X
ag:
	aL = 86
	if h == 0 {
		Y = aL
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g2 = m.G20
	if bQ != g2 {
		goto a5
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		al = h
		goto a6
	}
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	bS = cw
	cx = h
a7:
	if 1073741823 < bS {
		goto ah
	}
	cy = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	al = cx
a6:
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[57])))
	a7 = m.Env.PyUnicode_Concat(m, hf, al)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if a7 == 0 {
		goto aZ
	}
	if 1073741823 < bp {
		goto ai
	}
	cz = bp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = a7
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bT
	hg = m.G10
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	a8 = Fn5724(m, hh, d+60, -2147483647)
	a = m.M
	if a8 == bT {
		goto L
	}
	Fn5779(m, a8, 0)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cA {
		goto L
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cB
	if cB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
L:
	cC = m.G1
	Fn5726(m, cC+32155, 87, cC+3406)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cD {
		H = bT
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cE
	bU = 0
	if cE == bU {
		gI = a7
		gJ = bU
		goto U
	}
	H = bU
	goto g
a8:
	g1 = m.Env.PyObject_GetAttr(m, bm, cr)
	a = m.M
	h = g1
	goto ag
a9:
	if ak == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto i
M:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+87)))
	if gU&16 != 0 {
		goto a1
	}
	gV = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[58])))
	gW = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if cs == 0 {
		goto a8
	}
	gX = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, bm, cr)
	a = m.M
	h = gX
	goto ag
S:
	if l2 != 1 {
		goto aR
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cq {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cq + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bl
	b = bl
	goto M
T:
	bP = 0
	gP = m.G1
	gQ = Fn5778(m, l3, l1+l2<<2, d+56, bP, d+52, l2, bN, gP+32163, bP)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if gQ < bP {
		goto a9
	}
	if l2 != 0 {
		b = ak
		goto M
	}
	if ak != 0 {
		b = ak
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bk + 32163
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bk + 4379
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bk + 95378
	gR = m.G10
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, bk+94797, d+32)
	a = m.M
	goto i
aQ:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cp + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bO
	goto T
a5:
	g3 = m.G34
	if bQ != g3 {
		goto bc
	}
	g4 = m.G34
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+44))
	g6 = m.T0[g5].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bo = g6
aj:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if bo == 0 {
		goto a0
	}
	bS = bR
	cx = bo
	goto a7
bc:
	g7 = m.G33
	if bQ == g7 {
		g8 = m.G33
		g9 = *(*int32)(unsafe.Add(a, uint32(g8)+44))
		ha = m.T0[g9].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bo = ha
		goto aj
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[59])))
	hd = m.Env.PyObject_Format(m, h, hc)
	a = m.M
	bo = hd
	goto aj
a2:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto ak
	}
	hk = m.G15
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, cI, hl)
	a = m.M
	if hm != 0 {
		goto bd
	}
	Y = 88
	goto f
ak:
	bW = Fn5735(m, bV)
	a = m.M
	if bW != 0 {
		goto be
	}
	Y = 88
	goto f
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
be:
	hn = *(*int32)(unsafe.Add(a, uint32(bW)))
	bq = bW
	bX = hn
	goto a3
a4:
	hq = m.G5
	if aM == hq {
		goto bf
	}
	C = 0
	cM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741824 <= cM {
		ad = C
		ae = aM
		af = aM
		ag = C
		ah = C
		ai = C
		aj = C
		goto m
	}
	bL = aM
	gn = C
	gp = C
	gq = C
	gr = C
	gs = C
	gt = cM
	goto W
bf:
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	bY = hr
bg:
	am = *(*int32)(unsafe.Add(a, uint32(bY)))
	if am == 0 {
		goto bh
	}
	hs = m.G5
	if am != hs {
		goto bi
	}
bh:
	cN = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if cN != 0 {
		bY = cN
		goto bg
	}
	bZ = 0
	an = bZ
	ao = bZ
	ap = bZ
bj:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b1 {
		br = b1
		goto bk
	}
	cQ = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cQ
	br = cQ
bk:
	hu = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[60])))
	hv = m.G5
	if bb != hv {
		goto bl
	}
	hw = m.G5
	if b != hw {
		goto r
	}
	bg = br
	goto q
bi:
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cO + 1
bm:
	b0 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cP {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cP + 1
bn:
	ht = m.Env.PyException_GetTraceback(m, am)
	a = m.M
	an = am
	ao = b0
	ap = ht
	goto bj
bl:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hx = m.G33
	if b2 == hx {
		goto r
	}
	hy = m.G34
	if b2 != hy {
		goto bo
	}
	if b == bb {
		bg = br
		goto q
	}
	goto r
bo:
	hz = m.G20
	if b2 != hz {
		goto r
	}
	if b == bb {
		bg = br
		goto q
	}
	hA = m.Env.PyUnicode_Equal(m, b, bb)
	a = m.M
	cY = base.B2i32(hA != 0)
	goto aa
aX:
	hF = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	b3 = hF
	goto aY
aW:
	hH = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[61])))
	hI = m.G5
	if bc != hI {
		goto bp
	}
	hJ = m.G5
	if b != hJ {
		goto s
	}
	bd = 1
t:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
al:
	if bd != 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b6 {
		bs = b6
		goto bq
	}
	c4 = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c4
	bs = c4
bq:
	hT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[62])))
	hU = m.G5
	if be != hU {
		goto br
	}
	hV = m.G5
	if b != hV {
		goto u
	}
	bf = bs
N:
	if 1073741823 < bf {
		goto O
	}
	fv = bf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fv
	if fv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
O:
	bD = 0
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[63])))
	U = Fn5723(m, ko, bD, bD)
	a = m.M
	if U != 0 {
		goto bs
	}
	s = bD
	t = 0
	u = 97
	goto b
s:
	cZ = 93
	J = m.Env.PyObject_RichCompare(m, b, bc, int32(2))
	a = m.M
	if J == 0 {
		cf = cZ
		goto K
	}
	hO = m.G12
	if J == hO {
		goto am
	}
	hP = m.G11
	if J == hP {
		goto am
	}
	hQ = m.G5
	if J != hQ {
		goto bt
	}
am:
	hR = m.G12
	b5 = base.B2i32(J == hR)
bu:
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto an
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	aP = 0
	if b5 < aP {
		A = b
		v = aP
		w = aP
		x = aP
		y = aP
		z = aP
		B = cZ
		goto c
	}
	bd = b5
	goto t
bp:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hK = m.G33
	if b4 == hK {
		goto s
	}
	hL = m.G34
	if b4 != hL {
		goto bv
	}
	if b != bc {
		goto s
	}
	bd = 1
	goto t
bv:
	hM = m.G20
	if b4 != hM {
		goto s
	}
	if b == bc {
		bd = 1
		goto t
	}
	hN = m.Env.PyUnicode_Equal(m, b, bc)
	a = m.M
	bd = base.B2i32(hN != 0)
	goto t
bt:
	hS = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	b5 = hS
	goto bu
ao:
	if c8 == 0 {
		goto bw
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = h5
	goto N
u:
	c5 = 96
	K = m.Env.PyObject_RichCompare(m, b, be, int32(2))
	a = m.M
	if K == 0 {
		cf = c5
		goto K
	}
	h0 = m.G12
	if K == h0 {
		goto ap
	}
	h1 = m.G11
	if K == h1 {
		goto ap
	}
	h2 = m.G5
	if K != h2 {
		goto bx
	}
ap:
	h3 = m.G12
	b8 = base.B2i32(K == h3)
by:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c6 {
		goto aq
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
	if c7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	aQ = 0
	if b8 < aQ {
		A = b
		v = aQ
		w = aQ
		x = aQ
		y = aQ
		z = aQ
		B = c5
		goto c
	}
	c8 = b8
	goto ao
br:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hW = m.G33
	if b7 == hW {
		goto u
	}
	hX = m.G34
	if b7 != hX {
		goto bz
	}
	if b == be {
		bf = bs
		goto N
	}
	goto u
bz:
	hY = m.G20
	if b7 != hY {
		goto u
	}
	if b == be {
		bf = bs
		goto N
	}
	hZ = m.Env.PyUnicode_Equal(m, b, be)
	a = m.M
	c8 = base.B2i32(hZ != 0)
	goto ao
bx:
	h4 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	b8 = h4
	goto by
bw:
	c9 = 0
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[64])))
	da = Fn5780(m, b, h7)
	a = m.M
	if !(c9 <= da) {
		q = c9
		r = 96
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		goto ar
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	if dc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ar:
	if da != 0 {
		goto O
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dd {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dd + 1
bA:
	de = 0
	bt = 99
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[65])))
	df = Fn5780(m, b, h9)
	a = m.M
	if df < de {
		q = de
		r = bt
		goto a
	}
	if df != 0 {
		goto P
	}
	dg = 0
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[66])))
	dh = Fn5780(m, b, ib)
	a = m.M
	if dh < dg {
		q = dg
		r = bt
		goto a
	}
	if dh != 0 {
		goto P
	}
	di = 0
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[67])))
	dj = Fn5780(m, b, id)
	a = m.M
	if dj < di {
		q = di
		r = bt
		goto a
	}
	if dj != 0 {
		goto P
	}
	aR = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[68])))
	dk = Fn5780(m, b, ig)
	a = m.M
	if dk < aR {
		A = b
		v = aR
		w = aR
		x = aR
		y = aR
		z = aR
		B = bt
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dl {
		goto as
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dm
	if dm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
as:
	if dk != 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dn {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dn + 1
bB:
	do = 0
	bu = 103
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[69])))
	dp = Fn5780(m, b, ii)
	a = m.M
	if dp < do {
		q = do
		r = bu
		goto a
	}
	if dp != 0 {
		goto Q
	}
	dq = 0
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[70])))
	dr = Fn5780(m, b, ik)
	a = m.M
	if dr < dq {
		q = dq
		r = bu
		goto a
	}
	if dr != 0 {
		goto Q
	}
	ds = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[71])))
	dt = Fn5780(m, b, im)
	a = m.M
	if dt < ds {
		q = ds
		r = bu
		goto a
	}
	if dt != 0 {
		goto Q
	}
	aS = 0
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[72])))
	du = Fn5780(m, b, io)
	a = m.M
	if du < aS {
		A = b
		v = aS
		w = aS
		x = aS
		y = aS
		z = aS
		B = bu
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dv {
		goto at
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dw
	if dw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
at:
	if du != 0 {
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dx {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dx + 1
bC:
	dy = 0
	dz = 107
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[73])))
	dA = Fn5780(m, b, iq)
	a = m.M
	if dA < dy {
		q = dy
		r = dz
		goto a
	}
	if dA != 0 {
		goto bD
	}
	aT = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[74])))
	dB = Fn5780(m, b, is)
	a = m.M
	if dB < aT {
		A = b
		v = aT
		w = aT
		x = aT
		y = aT
		z = aT
		B = dz
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dC {
		goto au
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dD
	if dD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
au:
	if dB != 0 {
		goto x
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dE {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dE + 1
bE:
	dF = 0
	bv = 111
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[75])))
	dG = Fn5780(m, b, iu)
	a = m.M
	if dG < dF {
		q = dF
		r = bv
		goto a
	}
	if dG != 0 {
		goto R
	}
	dH = 0
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[76])))
	dI = Fn5780(m, b, iw)
	a = m.M
	if dI < dH {
		q = dH
		r = bv
		goto a
	}
	if dI != 0 {
		goto R
	}
	dJ = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[77])))
	dK = Fn5780(m, b, iy)
	a = m.M
	if dK < dJ {
		q = dJ
		r = bv
		goto a
	}
	if dK != 0 {
		goto R
	}
	aU = 0
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[78])))
	dL = Fn5780(m, b, iA)
	a = m.M
	if dL < aU {
		A = b
		v = aU
		w = aU
		x = aU
		y = aU
		z = aU
		B = bv
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dM {
		goto av
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dN
	if dN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
av:
	if dL != 0 {
		goto y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dO + 1
bF:
	dP = 0
	dQ = 117
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[79])))
	dR = Fn5780(m, b, iC)
	a = m.M
	if dR < dP {
		q = dP
		r = dQ
		goto a
	}
	if dR != 0 {
		goto bG
	}
	aV = 0
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[80])))
	dS = Fn5780(m, b, iE)
	a = m.M
	if dS < aV {
		A = b
		v = aV
		w = aV
		x = aV
		y = aV
		z = aV
		B = dQ
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dT {
		goto aw
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dU
	if dU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aw:
	if dS != 0 {
		goto z
	}
	cd = 0
ax:
	fm = cd
	fn = 0
bH:
	fo = fm
	fp = fn
	fq = 0
bI:
	fr = 0
	k = fo
	l = fp
	n = fq
	o = fr
	p = fr
	goto d
e:
	fu = 0
	a0 = D
	a1 = E
	a2 = F
	a3 = fu
	a4 = fu
	a5 = G
	goto k
ay:
	s = fs
	t = 0
	u = ft
	goto b
az:
	ch = fj
	ci = 0
	cj = fk
	ck = fl
	goto J
l:
	fi = 0
	a0 = aW
	a1 = aX
	a2 = fi
	a3 = aY
	a4 = fi
	a5 = aZ
	goto k
A:
	fh = 0
	ch = fh
	ci = fh
	cj = bB
	ck = bC
	goto J
aA:
	fg = 0
	fo = fg
	fp = fg
	fq = ff
	goto bI
z:
	bA = 0
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[81])))
	j = Fn5723(m, j8, bA, bA)
	a = m.M
	if j != 0 {
		goto bJ
	}
	s = bA
	t = 0
	u = 118
	goto b
bG:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e1 {
		goto z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	if e2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto z
y:
	bz = 0
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[81])))
	e = Fn5723(m, jE, bz, bz)
	a = m.M
	if e != 0 {
		goto bK
	}
	s = bz
	t = 0
	u = 112
	goto b
R:
	eB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eB {
		goto y
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eC
	if eC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto y
x:
	by = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[82])))
	i = Fn5723(m, jo, by, by)
	a = m.M
	if i != 0 {
		goto bL
	}
	s = by
	t = 0
	u = 108
	goto b
bD:
	en = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < en {
		goto x
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eo
	if eo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto x
w:
	bx = 0
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[83])))
	g = Fn5723(m, i2, bx, bx)
	a = m.M
	if g != 0 {
		goto bM
	}
	s = 0
	t = bx
	u = 104
	goto b
Q:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d9 {
		goto w
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	if ea != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto w
v:
	bw = 0
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[83])))
	f = Fn5723(m, iG, bw, bw)
	a = m.M
	if f != 0 {
		goto bN
	}
	s = 0
	t = bw
	u = 100
	goto b
P:
	dV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dV {
		goto v
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	if dW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto v
bN:
	iH = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[68])))
	iI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if dY == 0 {
		goto bO
	}
	iJ = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, f, dX)
	a = m.M
	L = iJ
bP:
	b9 = 101
	if L == 0 {
		s = f
		t = bw
		u = b9
		goto b
	}
	dZ = 0
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[67])))
	iN = m.Env.PyObject_SetItem(m, c, iM, L)
	a = m.M
	if iN < dZ {
		D = L
		E = f
		F = dZ
		G = b9
		goto e
	}
	d0 = 0
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[68])))
	iQ = m.Env.PyObject_SetItem(m, c, iP, L)
	a = m.M
	if iQ < d0 {
		D = L
		E = f
		F = d0
		G = b9
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d1 {
		goto aB
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d2
	if d2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aB:
	iR = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[66])))
	iS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if d4 == 0 {
		goto bQ
	}
	iT = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, f, d3)
	a = m.M
	N = iT
bR:
	ca = 102
	if N == 0 {
		fs = f
		ft = ca
		goto ay
	}
	d5 = 0
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[65])))
	iX = m.Env.PyObject_SetItem(m, c, iW, N)
	a = m.M
	if iX < d5 {
		D = N
		E = f
		F = d5
		G = ca
		goto e
	}
	d6 = 0
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[66])))
	i0 = m.Env.PyObject_SetItem(m, c, iZ, N)
	a = m.M
	if i0 < d6 {
		D = N
		E = f
		F = d6
		G = ca
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d7 {
		cd = f
		goto ax
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	O = 0
	if d8 == O {
		ay = N
		az = f
		aA = O
		aB = O
		aC = O
		aD = O
		goto h
	}
	k = f
	l = O
	n = O
	o = O
	p = O
	goto d
bO:
	iK = m.Env.PyObject_GetAttr(m, f, dX)
	a = m.M
	L = iK
	goto bP
bQ:
	iU = m.Env.PyObject_GetAttr(m, f, d3)
	a = m.M
	N = iU
	goto bR
bM:
	i3 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[72])))
	i4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if ec == 0 {
		goto bS
	}
	i5 = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, g, eb)
	a = m.M
	P = i5
bT:
	cb = 105
	if P == 0 {
		s = g
		t = bx
		u = cb
		goto b
	}
	ed = 0
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[71])))
	i9 = m.Env.PyObject_SetItem(m, c, i8, P)
	a = m.M
	if i9 < ed {
		D = P
		E = g
		F = ed
		G = cb
		goto e
	}
	ee = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[72])))
	jc = m.Env.PyObject_SetItem(m, c, jb, P)
	a = m.M
	if jc < ee {
		D = P
		E = g
		F = ee
		G = cb
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ef {
		goto aC
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eg
	if eg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aC:
	jd = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[70])))
	je = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if ei == 0 {
		goto bU
	}
	jf = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, g, eh)
	a = m.M
	Q = jf
bV:
	cc = 106
	if Q == 0 {
		fs = g
		ft = cc
		goto ay
	}
	ej = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[69])))
	jj = m.Env.PyObject_SetItem(m, c, ji, Q)
	a = m.M
	if jj < ej {
		D = Q
		E = g
		F = ej
		G = cc
		goto e
	}
	ek = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[70])))
	jm = m.Env.PyObject_SetItem(m, c, jl, Q)
	a = m.M
	if jm < ek {
		D = Q
		E = g
		F = ek
		G = cc
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < el {
		cd = g
		goto ax
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = em
	R = 0
	if em == R {
		ay = Q
		az = g
		aA = R
		aB = R
		aC = R
		aD = R
		goto h
	}
	k = g
	l = R
	n = R
	o = R
	p = R
	goto d
bS:
	i6 = m.Env.PyObject_GetAttr(m, g, eb)
	a = m.M
	P = i6
	goto bT
bU:
	jg = m.Env.PyObject_GetAttr(m, g, eh)
	a = m.M
	Q = jg
	goto bV
bL:
	jp = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[73])))
	jq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if eq == 0 {
		goto bW
	}
	jr = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, i, ep)
	a = m.M
	aq = jr
bX:
	er = 109
	if aq == 0 {
		s = by
		t = i
		u = er
		goto b
	}
	es = 0
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[73])))
	jv = m.Env.PyObject_SetItem(m, c, ju, aq)
	a = m.M
	if jv < es {
		D = aq
		E = es
		F = i
		G = er
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < et {
		goto aD
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eu
	if eu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	jw = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[74])))
	jx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if ew == 0 {
		goto bY
	}
	jy = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, i, ev)
	a = m.M
	ar = jy
bZ:
	ex = 110
	if ar != 0 {
		goto b0
	}
	s = 0
	t = i
	u = ex
	goto b
bW:
	js = m.Env.PyObject_GetAttr(m, i, ep)
	a = m.M
	aq = js
	goto bX
bY:
	jz = m.Env.PyObject_GetAttr(m, i, ev)
	a = m.M
	ar = jz
	goto bZ
b0:
	ey = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[74])))
	jC = m.Env.PyObject_SetItem(m, c, jB, ar)
	a = m.M
	if jC < ey {
		D = ar
		E = ey
		F = i
		G = ex
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ar)))
	if !(ez <= 1073741823) {
		fm = 0
		fn = i
		goto bH
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eA
	S = 0
	if eA == S {
		ay = ar
		az = S
		aA = i
		aB = S
		aC = S
		aD = S
		goto h
	}
	k = S
	l = i
	n = S
	o = S
	p = S
	goto d
bK:
	jF = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[75])))
	jG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if eE == 0 {
		goto b1
	}
	jH = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, e, eD)
	a = m.M
	as = jH
b2:
	eF = 113
	if as == 0 {
		fj = bz
		fk = e
		fl = eF
		goto az
	}
	eG = 0
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[75])))
	jL = m.Env.PyObject_SetItem(m, c, jK, as)
	a = m.M
	if jL < eG {
		aW = as
		aX = eG
		aY = e
		aZ = eF
		goto l
	}
	eH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eH {
		goto aE
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eI
	if eI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aE:
	jM = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[76])))
	jN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if eK == 0 {
		goto b3
	}
	jO = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, e, eJ)
	a = m.M
	at = jO
b4:
	eL = 114
	if at == 0 {
		bB = e
		bC = eL
		goto A
	}
	eM = 0
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[76])))
	jS = m.Env.PyObject_SetItem(m, c, jR, at)
	a = m.M
	if jS < eM {
		aW = at
		aX = eM
		aY = e
		aZ = eL
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		goto aF
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aF:
	jT = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[77])))
	jU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jU)+72))
	if eQ == 0 {
		goto b5
	}
	jV = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, e, eP)
	a = m.M
	au = jV
b6:
	eR = 115
	if au == 0 {
		bB = e
		bC = eR
		goto A
	}
	eS = 0
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[77])))
	jZ = m.Env.PyObject_SetItem(m, c, jY, au)
	a = m.M
	if jZ < eS {
		aW = au
		aX = eS
		aY = e
		aZ = eR
		goto l
	}
	eT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eT {
		goto aG
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eU
	if eU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aG:
	j0 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[78])))
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if eW == 0 {
		goto b7
	}
	j2 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, e, eV)
	a = m.M
	av = j2
b8:
	eX = 116
	if av == 0 {
		bB = e
		bC = eX
		goto A
	}
	eY = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[78])))
	j6 = m.Env.PyObject_SetItem(m, c, j5, av)
	a = m.M
	if j6 < eY {
		aW = av
		aX = eY
		aY = e
		aZ = eX
		goto l
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eZ {
		ff = e
		goto aA
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e0
	T = 0
	if e0 == T {
		ay = av
		az = T
		aA = T
		aB = e
		aC = T
		aD = T
		goto h
	}
	k = T
	l = T
	n = e
	o = T
	p = T
	goto d
b1:
	jI = m.Env.PyObject_GetAttr(m, e, eD)
	a = m.M
	as = jI
	goto b2
b3:
	jP = m.Env.PyObject_GetAttr(m, e, eJ)
	a = m.M
	at = jP
	goto b4
b5:
	jW = m.Env.PyObject_GetAttr(m, e, eP)
	a = m.M
	au = jW
	goto b6
b7:
	j3 = m.Env.PyObject_GetAttr(m, e, eV)
	a = m.M
	av = j3
	goto b8
bJ:
	j9 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[79])))
	ka = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(ka)+72))
	if e4 == 0 {
		goto b9
	}
	kb = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, j, e3)
	a = m.M
	aw = kb
ca:
	e5 = 119
	if aw == 0 {
		fj = bA
		fk = j
		fl = e5
		goto az
	}
	e6 = 0
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[79])))
	kf = m.Env.PyObject_SetItem(m, c, ke, aw)
	a = m.M
	if kf < e6 {
		aW = aw
		aX = e6
		aY = j
		aZ = e5
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e7 {
		goto aH
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e8
	if e8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	kg = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[80])))
	kh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if fa == 0 {
		goto cb
	}
	ki = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, j, e9)
	a = m.M
	ax = ki
cc:
	fb = 120
	if ax == 0 {
		bB = j
		bC = fb
		goto A
	}
	fc = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[80])))
	km = m.Env.PyObject_SetItem(m, c, kl, ax)
	a = m.M
	if km < fc {
		aW = ax
		aX = fc
		aY = j
		aZ = fb
		goto l
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fd {
		ff = j
		goto aA
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fe
	Z = 0
	if fe != 0 {
		k = Z
		l = Z
		n = j
		o = Z
		p = Z
		goto d
	}
	ay = ax
	az = Z
	aA = Z
	aB = j
	aC = Z
	aD = Z
	goto h
b9:
	kc = m.Env.PyObject_GetAttr(m, j, e3)
	a = m.M
	aw = kc
	goto ca
cb:
	kj = m.Env.PyObject_GetAttr(m, j, e9)
	a = m.M
	ax = kj
	goto cc
bs:
	kp = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[64])))
	kq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if fx == 0 {
		goto cd
	}
	kr = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, U, fw)
	a = m.M
	aa = kr
ce:
	fy = 98
	if aa != 0 {
		goto cf
	}
	ce = 0
	a0 = ce
	a1 = bD
	a2 = ce
	a3 = ce
	a4 = U
	a5 = fy
	goto k
cd:
	ks = m.Env.PyObject_GetAttr(m, U, fw)
	a = m.M
	aa = ks
	goto ce
cf:
	fz = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[62])))
	kv = m.Env.PyObject_SetItem(m, c, ku, aa)
	a = m.M
	if kv < fz {
		fD = fz
		goto aI
	}
	fA = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[64])))
	ky = m.Env.PyObject_SetItem(m, c, kx, aa)
	a = m.M
	if ky < fA {
		fD = fA
		goto aI
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fB <= 1073741823 {
		goto cg
	}
	bE = 0
	k = bE
	l = bE
	n = bE
	o = U
	p = bE
	goto d
aI:
	fE = 0
	a0 = aa
	a1 = fD
	a2 = fE
	a3 = fE
	a4 = U
	a5 = fy
	goto k
cg:
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fC
	V = 0
	if fC == V {
		ay = aa
		az = V
		aA = V
		aB = V
		aC = U
		aD = V
		goto h
	}
	k = V
	l = V
	n = V
	o = U
	p = V
	goto d
aV:
	kB = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[61])))
	kC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if fH == 0 {
		goto ch
	}
	kD = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, W, fG)
	a = m.M
	ab = kD
ci:
	fI = 95
	if ab != 0 {
		goto cj
	}
	bG = 0
	A = bG
	v = bF
	w = bG
	x = bG
	y = bG
	z = W
	B = fI
	goto c
ch:
	kE = m.Env.PyObject_GetAttr(m, W, fG)
	a = m.M
	ab = kE
	goto ci
cj:
	fJ = 0
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[60])))
	kH = m.Env.PyObject_SetItem(m, c, kG, ab)
	a = m.M
	if kH < fJ {
		fU = fJ
		goto Z
	}
	fK = 0
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[61])))
	kK = m.Env.PyObject_SetItem(m, c, kJ, ab)
	a = m.M
	if kK < fK {
		fU = fK
		goto Z
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if !(fL <= 1073741823) {
		bH = 0
		k = bH
		l = bH
		n = bH
		o = bH
		p = W
		goto d
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fM
	X = 0
	if fM == X {
		ay = ab
		az = X
		aA = X
		aB = X
		aC = X
		aD = W
		goto h
	}
	k = X
	l = X
	n = X
	o = X
	p = W
	goto d
aU:
	kR = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < f1 {
		goto aJ
	}
	kS = m.G5
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = f2
	if f2 != 0 {
		goto aJ
	}
	kT = m.G5
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
aJ:
	kU = m.G5
	if a6 == kU {
		goto ck
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if f3 < 1073741824 {
		bL = a6
		gn = aE
		gp = aF
		gq = aG
		gr = aH
		gs = aI
		gt = f3
		goto W
	}
	ad = aG
	ae = a6
	af = a6
	ag = aE
	ah = aI
	ai = aH
	aj = aF
	goto m
ck:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kV = m.G20
	if cm != kV {
		goto cl
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f4 {
		ac = b
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f4 + 1
	ac = b
aK:
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[84])))
	bh = m.Env.PyUnicode_Concat(m, k9, ac)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bh == 0 {
		goto cm
	}
	if 1073741823 < bK {
		goto aL
	}
	f5 = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f5
	if f5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bh
	la = m.G24
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	bi = Fn5724(m, lb, d+60, -2147483647)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f6 {
		goto aM
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f7
	if f7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aM:
	lc = m.G5
	cn = 129
	if bi == 0 {
		aJ = cn
		aK = lc
		goto j
	}
	Fn5779(m, bi, 0)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	ld = m.G5
	if 1073741823 < f8 {
		aJ = cn
		aK = ld
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f9
	le = m.G5
	if f9 == 0 {
		gc = bi
		goto aN
	}
	aJ = cn
	aK = le
	goto j
aO:
	aJ = 129
	aK = gd
	goto j
cl:
	kW = m.G34
	if cm != kW {
		goto cn
	}
	kX = m.G34
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+44))
	kZ = m.T0[kY].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bJ = kZ
aP:
	k7 = m.G5
	if bJ == 0 {
		gd = k7
		goto aO
	}
	ac = bJ
	goto aK
cn:
	k0 = m.G33
	if cm == k0 {
		k1 = m.G33
		k2 = *(*int32)(unsafe.Add(a, uint32(k1)+44))
		k3 = m.T0[k2].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		bJ = k3
		goto aP
	}
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[59])))
	k6 = m.Env.PyObject_Format(m, b, k5)
	a = m.M
	bJ = k6
	goto aP
aN:
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	lh = m.G5
	gd = lh
	goto aO
cm:
	lf = m.G5
	ga = 129
	if 1073741823 < bK {
		aJ = ga
		aK = lf
		goto j
	}
	gb = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gb
	lg = m.G5
	if gb != 0 {
		aJ = ga
		aK = lg
		goto j
	}
	gc = ac
	goto aN
}
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, f7, b, f8, a6, a7, bI, a8, f9, ga, C, aw, gb, gc, gd, ax int32
	var bJ, c, a9, ge, bK, gf, bL, gg, ay, gh, gi, gj, bM, bN, gk, g int32
	var gl, gm, gn, gp, bO, bP, bQ, bR, bS, bT, gq, bU, gr, bV, gs, gt int32
	var f, ba, bW, bb, gu, gv, j, bX, bc, bY, bZ, b0, b1, gw, gx, gy int32
	var gz, aj, b2, b3, b4, b5, b6, gA, b7, gB, b8, gC, gD, gE, gF, b9 int32
	var ca, gG, cb, gH, cc, gI, gJ, D, cd, gK, bd, gL, ak, ce, cf, gM int32
	var gN, gO, cg, be, al, ch, bf, ci, cj, ck, cl, cm, gP, cn, gQ, co int32
	var gR, gS, h, gT, gU, gV, gW, am, cp, cq, cr, cs, ct, cu, cv, gX int32
	var bg, gY, an, cw, cx, gZ, g0, g1, cy, k, g2, cz, g3, cA, g4, g5 int32
	var W, bh, cB, g6, g7, az, bi, cC, cD, cE, cF, cG, ao, cH, cI, cJ int32
	var g8, aA, cK, cL, cM, cN, cO, cP, ap, aB, cQ, cR, g9, cS, ha, cT int32
	var hb, hc, E, cU, aq, hd, he, cV, cW, cX, cY, aC, hf, cZ, hg, c0 int32
	var hh, hi, l, c1, hj, c2, hk, c3, hl, hm, F, c4, hn, c5, ho, c6 int32
	var hp, hq, G, c7, hr, H, c8, hs, ht, bj, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, hu, dm, hv, dn, hw, hx, I, do, hy int32
	var dp, hz, dq, hA, hB, J, dr, hC, K, ds, hD, hE, bk, dt, du, dv int32
	var dw, dx, dy, dz, dA, d, aD, hF, bl, L, hG, dB, bm, dC, bn, dD int32
	var hH, bo, n, o, aE, hI, bp, N, hJ, dE, bq, dF, br, dG, hK, X int32
	var p, q, hL, dH, hM, dI, hN, hO, Y, dJ, dK, dL, hP, aF, dM, hQ int32
	var hR, aG, dN, dO, dP, dQ, hS, dR, hT, dS, hU, hV, r, hW, x, dT int32
	var hX, hY, ar, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, hZ, h0, h1, ea, h2, eb, h3, ec, ed, ee, bs, ef, eg int32
	var h4, O, h5, h6, Z, bt, eh, ei, ej, ek, el, h7, h8, bu, em, h9 int32
	var bv, ia, as, en, eo, ib, ic, id, bw, aa, ie, ep, ig, eq, ih, ii int32
	var er, es, et, ij, eu, ik, ev, il, im, i, ew, in, io, ip, iq, ex int32
	var ey, ez, eA, eB, eC, eD, ir, is, at, eE, eF, eG, eH, it, eI, iu int32
	var eJ, iv, iw, eK, eL, eM, aH, eN, eO, eP, eQ, eR, eS, eT, eU, s int32
	var aI, eV, eW, eX, eY, ix, P, y, iy, eZ, iz, iA, iB, iC, iD, bx int32
	var e0, by, e1, iE, e2, bz, e3, iF, iG, bA, e4, e5, e6, iH, iI, aJ int32
	var e7, e8, e9, fa, iJ, iK, iL, iM, bB, t, fb, aK, fc, fd, fe, ff int32
	var fg, fh, e, aL, fi, fj, ab, aM, fk, fl, aN, fm, fn, fo, fp, fq int32
	var iN, iO, aO, fr, fs, ft, fu, fv, ac, aP, aQ, iP, iQ, aR, fw, fx int32
	var fy, fz, fA, fB, bC, fC, fD, aS, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var bD, bE, fM, aT, z, A, fN, Q, R, S, T, ad, ae, af, ag, ah int32
	var aU, fO, fP, aV, aW, aX, aY, aZ, fQ, fR, fS, bF, u, v, w, U int32
	var ai, a0, fT, fU, fV, fW, a1, fX, fY, fZ, f0, f1, bG, a2, a3, a4 int32
	var f2, f3, V, B, a5, f4, f5, f6, au, av int32
	var iR int64
	_, _, _ = gd, gj, iQ
	bH = 0
	f7 = m.G0
	b = f7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	f8 = m.G1
	iR = *(*int64)(unsafe.Add(a, uint32(f8)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iR
	if l3 == bH {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto c
	}
	if a6 == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 54500
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 95378
	gh = m.G10
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, ay+94797, b)
	a = m.M
c:
	f6 = m.G1
	Fn6298(m, f6+54473, 1446, f6+1266)
	a = m.M
	au = 0
	av = b
i:
	m.G0 = av + 96
	return au
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto aT
	}
	fS = 1460
aU:
	bF = 0
	u = bF
	v = b
	w = bF
	U = bF
	ai = fS
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if a0 == 0 {
		goto o
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fT {
		goto o
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fU
	if fU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	fV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fV {
		goto p
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fW
	if fW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if a1 == 0 {
		goto q
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fX {
		goto q
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fY
	if fY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fZ {
		goto r
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f0
	if f0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	f1 = m.G1
	Fn6298(m, f1+54473, ai, f1+1266)
	a = m.M
	bG = 0
	if U == bG {
		V = bG
		B = v
		goto s
	}
	a2 = bG
	a3 = v
	a4 = U
aV:
	f2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f2 {
		V = a2
		B = a3
		goto s
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f3
	if f3 != 0 {
		V = a2
		B = a3
		goto s
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	V = a2
	B = a3
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+60))
	if a5 == 0 {
		au = V
		av = B
		goto i
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f4 {
		au = V
		av = B
		goto i
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f5
	if f5 != 0 {
		au = V
		av = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	au = V
	av = B
	goto i
aW:
	gk = m.Env.PyObject_GetAttr(m, c, bK)
	a = m.M
	g = gk
	goto T
aX:
	if C == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bN
	if bN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
t:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	ge = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[86])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if bL == a9 {
		goto aW
	}
	gg = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, bK)
	a = m.M
	g = gg
	goto T
R:
	if l2 != 1 {
		goto aS
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bJ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	c = ax
	goto t
S:
	a8 = 0
	f9 = m.G1
	ga = Fn6398(m, l3, l1+l2<<2, b+64, a8, b+60, l2, a6, f9+54500, a8)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ga < a8 {
		goto aX
	}
	if l2 != 0 {
		c = C
		goto t
	}
	if C != 0 {
		c = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 54500
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 95378
	gb = m.G10
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, aw+94797, b+32)
	a = m.M
	goto c
aR:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bI + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	goto S
aT:
	gl = m.G12
	if g == gl {
		goto U
	}
	gm = m.G11
	if g == gm {
		goto U
	}
	gn = m.G5
	if g != gn {
		goto a0
	}
U:
	gp = m.G12
	bQ = base.B2i32(g == gp)
a1:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	if bQ == bT {
		goto u
	}
	gq = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[86])))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if bV == 0 {
		goto a2
	}
	gs = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	f = gs
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	ba = 1460
	if f == 0 {
		aT = ba
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
a4:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	j = m.Env.PyObject_VectorcallMethod(m, gv, b+64, int32(-2147483647), bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto v
	}
	bc = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		bZ = bc
		goto a5
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY
a5:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b1
	if j == b1 {
		z = bb
		A = ba
		goto b
	}
	gw = m.G12
	if j == gw {
		goto W
	}
	gx = m.G11
	if j == gx {
		goto W
	}
	gy = m.G5
	if j != gy {
		goto a6
	}
W:
	gz = m.G12
	b3 = base.B2i32(j == gz)
a7:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b6
	if b3 == b6 {
		goto u
	}
	gA = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[86])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(gB)+76))
	if b8 == 0 {
		goto a8
	}
	gC = m.G5
	gD = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, c, b7, gC)
	a = m.M
	b9 = gD
a9:
	ca = 0
	if ca <= b9 {
		goto u
	}
	z = ca
	A = 1461
b:
	fN = 0
	Q = z
	R = fN
	S = fN
	T = A
d:
	ad = Q
	ae = R
	af = S
	ag = 0
	ah = T
k:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aU == 0 {
		goto w
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fO {
		goto w
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP
	if fP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	if ae == 0 {
		u = ad
		v = b
		w = af
		U = ag
		ai = ah
		goto e
	}
	aV = ad
	aW = ae
	aX = af
	aY = ag
	aZ = ah
ba:
	fQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fQ {
		u = aV
		v = b
		w = aX
		U = aY
		ai = aZ
		goto e
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fR
	if fR != 0 {
		u = aV
		v = b
		w = aX
		U = aY
		ai = aZ
		goto e
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	u = aV
	v = b
	w = aX
	U = aY
	ai = aZ
	goto e
a0:
	bO = 0
	bP = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bO <= bP {
		bQ = bP
		goto a1
	}
	z = bO
	A = 1460
	goto b
j:
	z = 0
	A = aT
	goto b
u:
	gG = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[88])))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if cc == 0 {
		goto bb
	}
	gI = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	D = gI
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	if D != 0 {
		goto bd
	}
	fS = 1478
	goto aU
a2:
	gt = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	f = gt
	goto a3
a6:
	aj = 0
	b2 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if b2 < aj {
		ad = aj
		ae = aj
		af = aj
		ag = aj
		ah = ba
		goto k
	}
	b3 = b2
	goto a7
a8:
	gE = m.G5
	gF = m.Env.PyObject_SetAttr(m, c, b7, gE)
	a = m.M
	b9 = gF
	goto a9
bb:
	gJ = m.Env.PyObject_GetAttr(m, c, cb)
	a = m.M
	D = gJ
	goto bc
bd:
	cd = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[89])))
	bd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[90])))
	gL = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bd, gL)
	a = m.M
	if ak == 0 {
		goto be
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ce {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ce + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	al = ak
bg:
	ch = 0
	bf = 1478
	ci = Fn6434(m, D, al)
	a = m.M
	if ci < ch {
		bD = ch
		bE = bf
		goto x
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		goto Y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cl {
		goto Z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cm
	if cm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if ci != 0 {
		goto bh
	}
	gP = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[86])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if co == 0 {
		goto bi
	}
	gR = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	h = gR
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	if h == 0 {
		aT = bf
		goto j
	}
	gT = m.G12
	if h == gT {
		goto aa
	}
	gU = m.G11
	if h == gU {
		goto aa
	}
	gV = m.G5
	if h != gV {
		goto bk
	}
aa:
	gW = m.G12
	cq = base.B2i32(h == gW)
bl:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	if cq == ct {
		goto bm
	}
bh:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cu
	cv = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[89])))
	bg = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[91])))
	gY = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bg, gY)
	a = m.M
	if an == cu {
		goto bn
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		k = an
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cw + 1
	k = an
ac:
	g2 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[88])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if cA == 0 {
		goto bo
	}
	g4 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	W = g4
bp:
	bh = 1479
	if W != 0 {
		goto bq
	}
	cB = 0
	Q = cB
	R = k
	S = cB
	T = bh
	goto d
be:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto ad
	}
	gM = m.G15
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, cf, gN)
	a = m.M
	if gO != 0 {
		goto br
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cg
	z = cg
	A = 1478
	goto b
ad:
	be = Fn6301(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	if be != 0 {
		al = be
		goto bg
	}
	z = 0
	A = 1478
	goto b
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
x:
	fM = 0
	Q = fM
	R = fM
	S = bD
	T = bE
	goto d
ae:
	z = 0
	A = 1479
	goto b
bm:
	g9 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[92])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if cT == 0 {
		goto bs
	}
	hb = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, c, cS)
	a = m.M
	E = hb
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	cU = 1481
	if E == 0 {
		aT = cU
		goto j
	}
	aq = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[93])))
	cV = Fn6427(m, E, he)
	a = m.M
	if cV < aq {
		ad = aq
		ae = aq
		af = aq
		ag = aq
		ah = cU
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cW {
		goto af
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	if cX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cY
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cV == cY {
		goto bu
	}
	if 1073741823 < aC {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
bv:
	hf = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[94])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if c0 == 0 {
		goto bw
	}
	hh = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	l = hh
bx:
	if l != 0 {
		goto by
	}
	c1 = 0
	Q = c1
	R = c
	S = c1
	T = 1482
	goto d
bi:
	gS = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	h = gS
	goto bj
bk:
	am = 0
	cp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cp < am {
		ad = am
		ae = am
		af = am
		ag = am
		ah = bf
		goto k
	}
	cq = cp
	goto bl
bn:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bz
	}
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, cx, g0)
	a = m.M
	if g1 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cy = Fn6301(m, bg)
	a = m.M
	if cy == 0 {
		goto ae
	}
	k = cy
	goto ac
bo:
	g5 = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	W = g5
	goto bp
bq:
	g6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g7 = m.G21
	if g6 == g7 {
		goto bA
	}
	cG = 0
	ao = k
	cH = b + 68
	cI = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cG
	cJ = 0
	g8 = Fn6282(m, ao, cH, cI, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g8
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == cJ {
		goto y
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cK {
		goto y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cL
	if cL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	cO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cO {
		goto ah
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ah:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		aT = bh
		goto j
	}
	aB = 0
	Fn6335(m, ap, aB, aB, aB)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cQ {
		goto ai
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cR
	if cR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	z = aB
	A = bh
	goto b
bA:
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	bi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cC {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cC + 1
bC:
	cD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cD {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cD + 1
bD:
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		goto aj
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cF
	if cF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	cG = az
	ao = bi
	cH = b + 64
	cI = 2
	goto bB
bs:
	hc = m.Env.PyObject_GetAttr(m, c, cS)
	a = m.M
	E = hc
	goto bt
ak:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	bl = hF
bE:
	L = *(*int32)(unsafe.Add(a, uint32(bl)))
	if L == 0 {
		goto bF
	}
	hG = m.G5
	if L != hG {
		goto bG
	}
bF:
	dB = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if dB != 0 {
		bl = dB
		goto bE
	}
	bm = 0
	bo = bm
	n = bm
	o = bm
bH:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	bp = hI
bI:
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	if N == 0 {
		goto bJ
	}
	hJ = m.G5
	if N != hJ {
		goto bK
	}
bJ:
	dE = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if dE != 0 {
		bp = dE
		goto bI
	}
	bq = 0
	X = bq
	p = bq
	q = bq
bL:
	hL = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[95])))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if dI == 0 {
		goto bM
	}
	hN = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	Y = hN
bN:
	if Y != 0 {
		goto bO
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dJ
	s = 1489
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aI == 0 {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eV {
		goto z
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eW
	if eW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
z:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	ix = m.G60
	if eY == eX {
		t = s
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ix)))
	if P == y {
		goto A
	}
	iy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(iy)+84))
	if eZ&67108864 == 0 {
		goto bP
	}
	iz = Fn6309(m, P, y)
	a = m.M
	bA = iz
al:
	if bA == 0 {
		t = s
		goto f
	}
A:
	e4 = m.G1
	Fn6298(m, e4+54473, s, e4+1266)
	a = m.M
	Fn6399(m, aE, b+88, b+84, b+92)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e5 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e5 + 1
bQ:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aJ = m.Env.PyObject_VectorcallMethod(m, iI, b+64, int32(-2147483647), e6)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto am
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e8
	if e8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	if aJ != 0 {
		goto bR
	}
	t = 1494
f:
	fb = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = X
	if aK == 0 {
		goto B
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fc {
		goto B
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fd
	if fd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
B:
	if p == 0 {
		goto C
	}
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fe {
		goto C
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ff
	if ff != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	if q == 0 {
		e = t
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fg {
		e = t
		goto a
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fh
	if fh != 0 {
		e = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = t
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL == 0 {
		ab = e
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fi {
		ab = e
		goto g
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fj
	if fj != 0 {
		ab = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	ab = e
g:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM == 0 {
		goto D
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fk {
		goto D
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fl
	if fl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aN == 0 {
		goto E
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fm {
		goto E
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fn
	if fn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
E:
	fo = m.G1
	Fn6298(m, fo+54473, ab, fo+1266)
	a = m.M
	Fn6399(m, aD, b+84, b+92, b+88)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fp + 1
bS:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fq
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aO = m.Env.PyObject_VectorcallMethod(m, iO, b+64, int32(-2147483647), fq)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fr {
		goto an
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fs
	if fs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if aO != 0 {
		goto bT
	}
	fC = 1508
bU:
	fD = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = bo
	if aS == 0 {
		goto F
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fE {
		goto F
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fF
	if fF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
F:
	if n == 0 {
		goto G
	}
	fG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fG {
		goto G
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fH
	if fH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	fI = 0
	if o == fI {
		goto H
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fJ {
		goto H
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fK
	if fK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	fL = 0
	ad = fI
	ae = fL
	af = fL
	ag = d
	ah = fC
	goto k
bu:
	if 1073741823 < aC {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
bV:
	hu = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[94])))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dn == 0 {
		goto bW
	}
	hw = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	I = hw
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	if I != 0 {
		goto bY
	}
	do = 0
	Q = do
	R = do
	S = c
	T = 1485
	goto d
bw:
	hi = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	l = hi
	goto bx
by:
	hj = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[92])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if c3 == 0 {
		goto bZ
	}
	hl = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, c2)
	a = m.M
	F = hl
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	if F != 0 {
		goto b1
	}
	c4 = 0
	aV = l
	aW = c
	aX = c4
	aY = c4
	aZ = 1482
	goto ba
bZ:
	hm = m.Env.PyObject_GetAttr(m, c, c2)
	a = m.M
	F = hm
	goto b0
b1:
	hn = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[97])))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if c6 == 0 {
		goto b2
	}
	hp = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	G = hp
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	c7 = 0
	if G != 0 {
		goto b4
	}
	Q = l
	R = c
	S = c7
	T = 1483
	goto d
b2:
	hq = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	G = hq
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	hr = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[98])))
	if H != 0 {
		goto b5
	}
	dk = l
	dl = c
b6:
	Q = dk
	R = dl
	S = c7
	T = 1482
	goto d
b5:
	c8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c8 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = c8 + 1
b7:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[99])))
	bj = m.Env.PyObject_VectorcallMethod(m, ht, b+64, int32(-2147483645), H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto ao
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = da
	if da != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		goto ap
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	if dc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto aq
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < df {
		goto ar
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dg
	if dg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dh {
		goto as
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = di
	if di != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	if bj != 0 {
		d = bj
		goto ak
	}
	dj = 0
	dk = dj
	dl = dj
	goto b6
bW:
	hx = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	I = hx
	goto bX
bY:
	hy = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[97])))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(hz)+72))
	if dq == 0 {
		goto b8
	}
	hA = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, c, dp)
	a = m.M
	J = hA
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	if J != 0 {
		goto ca
	}
	dr = 0
	u = dr
	v = b
	w = c
	U = dr
	ai = 1485
	goto e
b8:
	hB = m.Env.PyObject_GetAttr(m, c, dp)
	a = m.M
	J = hB
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	hC = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[98])))
	if K == 0 {
		bD = c
		bE = 1485
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ds + 1
cb:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[99])))
	bk = m.Env.PyObject_VectorcallMethod(m, hE, b+64, int32(-2147483646), K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto at
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	if du != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		goto av
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	if dy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dz {
		goto aw
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dA
	if dA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	if bk != 0 {
		d = bk
		goto ak
	}
	bD = 0
	bE = 1485
	goto x
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dC + 1
cc:
	bn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dD + 1
cd:
	hH = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	bo = L
	n = bn
	o = hH
	goto bH
bK:
	dF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dF {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dF + 1
ce:
	br = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dG {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dG + 1
cf:
	hK = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	X = N
	p = br
	q = hK
	goto bL
bM:
	hO = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	Y = hO
	goto bN
bO:
	dK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dK {
		goto ax
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ax:
	hP = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y != hP {
		goto cg
	}
	if 1073741823 < aF {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ch:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aG = m.Env.PyObject_VectorcallMethod(m, hR, b+64, int32(-2147483647), dM)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dN {
		goto ay
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	if dO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	if aG != 0 {
		goto ci
	}
	eT = 1490
cj:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eU
	s = eT
	goto l
az:
	em = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[89])))
	bv = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[101])))
	ia = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, h9, bv, ia)
	a = m.M
	if as == 0 {
		goto ck
	}
	en = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < en {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = en + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	aa = as
cm:
	ie = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[88])))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ig)+76))
	if eq == 0 {
		goto cn
	}
	ih = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, c, ep, aa)
	a = m.M
	er = ih
co:
	if 0 <= er {
		goto cp
	}
	e = 1497
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	if O != 0 {
		goto cq
	}
	ab = 1496
	goto g
cr:
	h4 = m.Env.PyObject_GetAttr(m, d, ea)
	a = m.M
	O = h4
	goto aA
m:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ee
	bs = 1492
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		s = bs
		goto l
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eg
	if eg != 0 {
		s = bs
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = bs
	goto l
cs:
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto m
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto m
h:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d3
	if p == d3 {
		goto I
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		goto I
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d5
	if d5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	if X == 0 {
		goto J
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d6 {
		goto J
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d7
	if d7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	if q == 0 {
		goto K
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d8 {
		goto K
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d9
	if d9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[102])))
	if h0 == 0 {
		goto az
	}
	h1 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[103])))
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if eb == 0 {
		goto cr
	}
	h3 = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, d, ea)
	a = m.M
	O = h3
	goto aA
aB:
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	goto h
cg:
	if 1073741823 < aF {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ct:
	hS = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[95])))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dS == 0 {
		goto cu
	}
	hU = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, c, dR)
	a = m.M
	r = hU
cv:
	if r == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hW = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	if x == 0 {
		goto cs
	}
	dT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dT {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dT + 1
cw:
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[100])))
	ar = m.Env.PyObject_VectorcallMethod(m, hY, b+64, int32(-2147483647), x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		goto aC
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	dW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dW {
		goto aD
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dX
	if dX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dY {
		goto aE
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dZ
	if dZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if ar != 0 {
		goto cx
	}
	eT = 1492
	goto cj
ci:
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto h
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ == 0 {
		d2 = aG
		goto aB
	}
	goto h
cu:
	hV = m.Env.PyObject_GetAttr(m, c, dR)
	a = m.M
	r = hV
	goto cv
cx:
	d0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d0 {
		goto h
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d1
	if d1 != 0 {
		goto h
	}
	d2 = ar
	goto aB
cq:
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[105])))
	Z = Fn6279(m, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	bt = 1496
	if Z == 0 {
		e = bt
		goto a
	}
	eh = Fn6434(m, O, Z)
	a = m.M
	if eh < 0 {
		e = bt
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ei {
		goto aF
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ej
	if ej != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		goto aG
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = el
	if el != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if eh != 0 {
		goto az
	}
	h7 = m.G51
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	bu = 0
	Fn6335(m, h8, bu, bu, bu)
	a = m.M
	e = bt
	goto a
ck:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto aH
	}
	ib = m.G15
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_GivenExceptionMatches(m, eo, ic)
	a = m.M
	if id != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	e = 1497
	goto a
aH:
	bw = Fn6301(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	if bw != 0 {
		aa = bw
		goto cm
	}
	e = 1497
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cn:
	ii = m.Env.PyObject_SetAttr(m, c, ep, aa)
	a = m.M
	er = ii
	goto co
cp:
	es = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < es {
		goto aI
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = et
	if et != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	ij = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[103])))
	ik = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if ev == 0 {
		goto cz
	}
	il = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, d, eu)
	a = m.M
	i = il
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	ew = 1499
	if i == 0 {
		e = ew
		goto a
	}
	in = m.G12
	if i == in {
		goto aJ
	}
	io = m.G11
	if i == io {
		goto aJ
	}
	ip = m.G5
	if i != ip {
		goto cB
	}
aJ:
	iq = m.G12
	ey = base.B2i32(i == iq)
cC:
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ez {
		goto aK
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eA
	if eA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eB
	if ey == eB {
		goto cD
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
cE:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	at = m.Env.PyObject_VectorcallMethod(m, is, b+64, int32(-2147483647), eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto aL
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if at != 0 {
		goto cF
	}
	ab = 1501
	goto g
cz:
	im = m.Env.PyObject_GetAttr(m, d, eu)
	a = m.M
	i = im
	goto cA
cB:
	ex = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if ex < 0 {
		e = ew
		goto a
	}
	ey = ex
	goto cC
aM:
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eL + 1
cG:
	eM = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bo
	if aH == 0 {
		goto L
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eN {
		goto L
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eO
	if eO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	if n == 0 {
		goto M
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto M
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if o == 0 {
		goto N
	}
	eR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eR {
		goto N
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eS
	if eS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	a2 = d
	a3 = b
	a4 = d
	goto aV
cD:
	it = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[86])))
	iu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(iu)+76))
	if eJ == 0 {
		goto cH
	}
	iv = m.T0[eJ].(func(*base.Module, int32, int32, int32) int32)(m, c, eI, d)
	a = m.M
	eK = iv
cI:
	if 0 <= eK {
		goto aM
	}
	e = 1504
	goto a
cF:
	eG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eG {
		goto aN
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eH
	if eH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto aM
cH:
	iw = m.Env.PyObject_SetAttr(m, c, eI, d)
	a = m.M
	eK = iw
	goto cI
bP:
	iA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+84))
	if -1 < iB {
		goto n
	}
	if -1 < eZ {
		goto n
	}
	iC = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if iC&1073741824 == 0 {
		goto n
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if iD&64 == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if bx == 0 {
		goto cJ
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if e0 < 1 {
		t = s
		goto f
	}
	by = bx + 16
	e1 = e0
cK:
	iE = *(*int32)(unsafe.Add(a, uint32(by)))
	if iE == y {
		goto A
	}
	e2 = e1 + -1
	if e2 == 0 {
		t = s
		goto f
	}
	by = by + 4
	e1 = e2
	goto cK
n:
	iG = m.Env.PyErr_GivenExceptionMatches(m, P, y)
	a = m.M
	bA = iG
	goto al
cJ:
	bz = P
cL:
	if bz == 0 {
		goto cM
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if e3 != y {
		bz = e3
		goto cL
	}
	goto A
cM:
	iF = m.G18
	bA = base.B2i32(y == iF)
	goto al
bR:
	e9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e9 {
		goto aO
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fa
	if fa != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aO:
	iJ = m.Env.PyThreadState_Get(m)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn6311(m, iJ, iK, iL, iM)
	a = m.M
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	t = 1495
	goto f
bT:
	ft = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ft {
		goto aP
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fu
	if fu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aP:
	fv = m.Env.PyThreadState_Get(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aQ == 0 {
		goto aQ
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if iP == ac {
		goto aQ
	}
	iQ = m.Env.PyException_SetTraceback(m, aQ, ac)
	a = m.M
aQ:
	aR = *(*int32)(unsafe.Add(a, uint32(fv)+88))
	*(*int32)(unsafe.Add(a, uint32(fv)+88)) = aQ
	if aR == 0 {
		goto O
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fw {
		goto O
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fx
	if fx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
O:
	if aP == 0 {
		goto P
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fy {
		goto P
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fz
	if fz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
P:
	if ac == 0 {
		goto Q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fA {
		goto Q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fB
	if fB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	fC = 1509
	goto bU
}
func Fn8396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var hx, b, d, hy, hz, cL, hA, hB, hC, hD, cM, bM, hE, cN, hF, hG int32
	var D, hH, cO, bN, hI, cP, hJ, hK, L, cQ, cR, cS, cT, cU, cV, cW int32
	var hL, cX, hM, a0, hN, hO, hP, cY, t, hQ, cZ, bO, hR, a1, hS, hT int32
	var hU, c0, E, c1, hV, hW, c2, hX, hY, c3, c4, c5, c6, c7, ad, c8 int32
	var c9, da, db, hZ, h0, ae, dc, dd, a2, bP, de, df, dg, h1, bQ, h2 int32
	var af, dh, di, h3, h4, h5, dj, R, dk, dl, h6, h7, e, dm, dn, do int32
	var h8, h9, dp, dq, a3, dr, ia, ds, bR, dt, du, ag, ib, ic, id, ie int32
	var bS, dv, dw, dx, ig, ih, ii, a4, dy, bT, dz, bU, dA, dB, ah, ai int32
	var dC, dD, i, dE, dF, ij, bV, N, aj, dG, ik, il, dH, dI, dJ, dK int32
	var dL, ak, al, bW, dM, dN, bX, dO, dP, S, dQ, dR, im, in, f, dS int32
	var dT, dU, io, ip, dV, dW, a5, dX, iq, dY, bY, dZ, d0, am, ir, is int32
	var it, iu, bZ, d1, d2, d3, iv, iw, ix, a6, d4, b0, d5, d6, d7, b1 int32
	var an, ao, d8, d9, j, ea, eb, iy, b2, O, ap, ec, iz, iA, ed, ee int32
	var ef, eg, eh, aq, ar, b3, ei, ej, b4, ek, el, em, en, eo, ep, eq int32
	var er, es, iB, et, eu, ev, iC, ew, ex, iD, iE, iF, P, iG, ey, ez int32
	var eA, iH, b5, iI, b6, eB, iJ, iK, iL, iM, T, as, iN, iO, at, eC int32
	var eD, b7, eE, eF, U, eG, iP, iQ, iR, u, eH, eI, iS, iT, iU, iV int32
	var eJ, eK, eL, eM, eN, eO, iW, eP, a7, iX, iY, iZ, eQ, v, i0, eR int32
	var i1, a8, i2, i3, i4, eS, F, i5, i6, eT, i7, i8, eU, eV, eW, eX int32
	var eY, au, eZ, e0, e1, e2, i9, ja, av, e3, e4, a9, b8, e5, e6, jb int32
	var e7, e8, e9, fa, h, fb, jc, ba, jd, fc, je, fd, jf, jg, G, jh int32
	var fe, b9, bb, ji, jj, jk, ff, r, fg, fh, jl, fi, ca, jm, fj, jn int32
	var jo, H, jp, fk, cb, bc, jq, jr, js, fl, I, fm, fn, jt, ju, fo int32
	var jv, jw, fp, fq, fr, fs, ft, aw, fu, fv, fw, fx, jx, jy, fy, fz int32
	var fA, fB, fC, cc, fD, fE, V, fF, fG, jz, jA, g, fH, fI, fJ, jB int32
	var jC, fK, fL, bd, fM, jD, fN, cd, fO, fP, ax, jE, jF, jG, jH, ce int32
	var fQ, fR, fS, jI, jJ, jK, be, fT, cf, fU, fV, fW, cg, ay, az, fX int32
	var fY, k, fZ, f0, jL, ch, Q, aA, f1, jM, jN, f2, f3, f4, f5, f6 int32
	var aB, aC, f7, jO, jP, f8, jQ, jR, f9, W, ga, jS, jT, jU, w, gb int32
	var gc, jV, jW, jX, jY, gd, ge, x, y, z, gf, jZ, j0, gg, bf, gh int32
	var j1, gi, bg, gj, gk, j2, gl, bh, gm, j3, gn, j4, gp, bi, j5, j6 int32
	var j7, gq, l, j8, bj, j9, bk, ka, kb, kc, gr, A, kd, ke, bl, kf int32
	var kg, kh, gs, J, ci, ki, kj, kk, gt, gu, kl, km, kn, cj, ck, cl int32
	var cm, gv, aD, gw, gx, gy, gz, gA, gB, ko, kp, aE, gC, gD, bm, cn int32
	var gE, gF, co, cp, gG, gH, gI, gJ, cq, gK, kq, gL, bn, gM, kr, ks int32
	var kt, B, ku, kv, kw, kx, gN, gO, gP, gQ, gR, bo, gS, ky, gT, kz int32
	var gU, bp, kA, kB, kC, gV, s, kD, cr, aF, kE, bq, kF, kG, kH, gW int32
	var C, kI, kJ, br, kK, kL, kM, gX, K, cs, kN, kO, kP, gY, gZ, kQ int32
	var kR, kS, ct, cu, cv, cw, g0, aG, g1, g2, g3, g4, g5, g6, kT, kU int32
	var aH, g7, g8, bs, cx, g9, ha, bt, bu, bv, bw, bx, hb, hc, hd, he int32
	var kV, cy, hf, hg, hh, hi, kW, kX, kY, by, bz, hj, hk, cz, cA, cB int32
	var bA, bB, bC, bD, cC, cD, cE, cF, cG, aI, aJ, aK, aL, aM, aN, hl int32
	var hm, cH, cI, cJ, hn, aO, aP, aQ, aR, aS, bE, bF, bG, bH, bI, ho int32
	var hp, X, Y, Z, aa, n, o, p, q, hq, hr, aT, aU, aV, bJ, bK int32
	var bL, hs, ht, aW, aX, aY, aZ, hu, hv, c, cK, kZ, hw, ab, ac int32
	_, _, _, _, _, _, _, _ = ie, ii, iu, ix, iF, jH, jK, kY
	hx = m.G0
	b = hx - 176
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hy {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	case 4:
		goto aY
	default:
		ac = 0
	}
f:
	m.G0 = b + 176
	return ac
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8074(m, l0)
	a = m.M
	ac = ab
	goto f
a:
	cK = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if kZ == cK {
		ab = cK
		goto e
	}
	hw = m.G1
	Fn8270(m)
	a = m.M
	Fn8063(m, hw+59956, c, hw+1558)
	a = m.M
	ab = cK
	goto e
p:
	hu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hu {
		c = aY
		goto a
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hv
	if hv != 0 {
		c = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	c = aY
	goto a
h:
	if aX == 0 {
		c = aW
		goto a
	}
	aY = aW
	aZ = aX
	goto p
y:
	hs = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hs {
		aW = bJ
		aX = bL
		goto h
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ht
	if ht != 0 {
		aW = bJ
		aX = bL
		goto h
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aW = bJ
	aX = bL
	goto h
i:
	if aU == 0 {
		aW = aT
		aX = aV
		goto h
	}
	bJ = aT
	bK = aU
	bL = aV
	goto y
b:
	hq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hq {
		aT = n
		aU = p
		aV = q
		goto i
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hr
	if hr != 0 {
		aT = n
		aU = p
		aV = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aT = n
	aU = p
	aV = q
	goto i
g:
	if Y == 0 {
		aT = X
		aU = Z
		aV = aa
		goto i
	}
	n = X
	o = Y
	p = Z
	q = aa
	goto b
z:
	ho = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ho {
		X = bF
		Y = bG
		Z = bH
		aa = bI
		goto g
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hp
	if hp != 0 {
		X = bF
		Y = bG
		Z = bH
		aa = bI
		goto g
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	X = bF
	Y = bG
	Z = bH
	aa = bI
	goto g
j:
	if aO == 0 {
		X = aP
		Y = aQ
		Z = aR
		aa = aS
		goto g
	}
	bE = aO
	bF = aP
	bG = aQ
	bH = aR
	bI = aS
	goto z
q:
	hn = 0
	aO = cH
	aP = cI
	aQ = cJ
	aR = hn
	aS = hn
	goto j
r:
	hl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hl {
		aO = aJ
		aP = aK
		aQ = aL
		aR = aM
		aS = aN
		goto j
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hm
	if hm != 0 {
		aO = aJ
		aP = aK
		aQ = aL
		aR = aM
		aS = aN
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aO = aJ
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
	goto j
s:
	aI = cC
	aJ = cD
	aK = cE
	aL = cF
	aM = cG
	aN = 0
	goto r
k:
	cC = bA
	cD = bB
	cE = bC
	cF = bD
	cG = 0
	goto s
t:
	bA = cz
	bB = cA
	bC = cB
	bD = 0
	goto k
A:
	cz = hj
	cA = 0
	cB = hk
	goto t
u:
	if by == 0 {
		c = bz
		goto a
	}
	hj = by
	hk = bz
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hf
	hh = m.G1
	if cy == 0 {
		goto aZ
	}
	hi = 95378
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hh + hi
	kW = m.G24
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, hh+48057, b+32)
	a = m.M
	by = cy
	bz = hg
	goto u
C:
	hc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hc {
		goto D
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hd
	if hd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	he = 840
	kV = Fn8323(m)
	a = m.M
	if kV != 0 {
		by = Q
		bz = he
		goto u
	}
	cy = Q
	hf = hb
	hg = he
	goto B
l:
	aI = bt
	aJ = bu
	aK = bv
	aL = bw
	aM = 0
	aN = bx
	goto r
E:
	gI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gI {
		goto F
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gJ
	if gJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if gH == 0 {
		goto a1
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gK {
		gL = cq
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gK + 1
	kq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gL = kq
a2:
	Fn8085(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ac = gL
	goto f
v:
	gG = 0
	n = co
	o = cp
	p = gG
	q = gG
	goto b
G:
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gg = Fn8291(m, jZ, j0)
	a = m.M
	if 0 <= gg {
		goto a3
	}
	c = 853
	goto a
c:
	gf = 0
	bE = x
	bF = y
	bG = gf
	bH = gf
	bI = z
	goto z
d:
	f7 = 841
	jO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f8 = Fn8269(m, jO, jP)
	a = m.M
	if f8 < 0 {
		c = f7
		goto a
	}
	if f8 == 0 {
		goto G
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f9 = Fn8269(m, jQ, jR)
	a = m.M
	if f9 < 0 {
		c = f7
		goto a
	}
	if f9 == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ga {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ga + 1
a4:
	jS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jS
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	w = m.Env.PyObject_VectorcallMethod(m, jU, b+128, int32(-2147483646), int32(0))
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gb {
		goto H
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gc
	if gc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	if w != 0 {
		goto a5
	}
	c = 842
	goto a
w:
	iG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ey = m.Env.PyObject_IsInstance(m, iG, P)
	a = m.M
	if ey != -1 {
		goto a6
	}
	x = P
	y = 828
	z = 0
	goto c
I:
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto J
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	iC = Fn8323(m)
	a = m.M
	if iC != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = et
	ew = m.G1
	if N != 0 {
		goto a8
	}
	ex = 24961
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ew + ex
	iD = m.G24
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, ew+48057, b+80)
	a = m.M
a7:
	X = 844
	Y = N
	Z = 0
	aa = 0
	goto g
K:
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		goto L
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	if er != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	es = 847
	iB = Fn8323(m)
	a = m.M
	if iB == 0 {
		cy = O
		hf = ep
		hg = es
		goto B
	}
	by = O
	bz = es
	goto u
M:
	em = m.G5
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < en {
		ab = em
		goto e
	}
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(eo))) = en + 1
	ab = eo
	goto e
aY:
	if l2 != 0 {
		goto M
	}
	c = 856
	goto a
aX:
	if l2 != 0 {
		goto M
	}
	c = 854
	goto a
aW:
	if l2 != 0 {
		goto ba
	}
	c = 846
	goto a
aV:
	if l2 != 0 {
		goto bb
	}
	c = 843
	goto a
aU:
	hz = m.G5
	if l2 == hz {
		goto bc
	}
	cL = 788
	if l2 == 0 {
		c = cL
		goto a
	}
	hA = m.G1
	hB = m.G10
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+32934)
	a = m.M
	c = cL
	goto a
bc:
	hD = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[106])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cN == 0 {
		goto bd
	}
	hF = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, bM, cM)
	a = m.M
	D = hF
be:
	if D != 0 {
		goto bf
	}
	c = 824
	goto a
bd:
	hG = m.Env.PyObject_GetAttr(m, bM, cM)
	a = m.M
	D = hG
	goto be
bf:
	hH = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[106])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if cP == 0 {
		goto bg
	}
	hJ = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, bN, cO)
	a = m.M
	L = hJ
bh:
	cQ = 824
	if L == 0 {
		hj = D
		hk = cQ
		goto A
	}
	cR = 0
	cS = Fn8291(m, D, L)
	a = m.M
	if cS < cR {
		bA = D
		bB = L
		bC = cQ
		bD = cR
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto N
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	cV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cV {
		goto O
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cW
	if cW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	if cS != 0 {
		goto bi
	}
	hL = m.G1
	cX = 826
	hM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = m.Env.PyObject_Str(m, hM)
	a = m.M
	if a0 == 0 {
		c = cX
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[108])))
	hO = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	hP = m.G20
	if hO == hP {
		t = a0
		goto bj
	}
	cY = Fn8249(m, a0, hN)
	a = m.M
	if cY == 0 {
		c = cX
		goto a
	}
	t = cY
bj:
	hQ = m.G1
	cZ = 826
	bO = 0
	hR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = m.Env.PyObject_Str(m, hR)
	a = m.M
	if a1 != 0 {
		goto bk
	}
	n = cZ
	o = t
	p = 0
	q = bO
	goto b
bg:
	hK = m.Env.PyObject_GetAttr(m, bN, cO)
	a = m.M
	L = hK
	goto bh
bi:
	dg = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[109])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[110])))
	h2 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, h1, bQ, h2)
	a = m.M
	if af == 0 {
		goto bl
	}
	dh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dh {
		P = af
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dh + 1
	P = af
	goto w
bk:
	hS = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[108])))
	hT = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	hU = m.G20
	if hT == hU {
		E = a1
		goto P
	}
	c0 = Fn8249(m, a1, hS)
	a = m.M
	if c0 != 0 {
		E = c0
		goto P
	}
	n = cZ
	o = t
	p = 0
	q = bO
	goto b
P:
	c1 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	hX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	c4 = 25
	c5 = 31
	c6 = 2
	c7 = 7
	ad = Fn8292(m, b+128, 4, hX+hY+33, c3<<(uint(c4)%32)>>(uint(c5)%32)+int32(uint32(c3)>>(uint(c6)%32))&c7|(c2<<(uint(c4)%32)>>(uint(c5)%32)+int32(uint32(c2)>>(uint(c6)%32))&c7))
	a = m.M
	if ad == 0 {
		n = 825
		o = t
		p = E
		q = bO
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto Q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < da {
		goto R
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = db
	if db != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	hZ = m.G10
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	ae = Fn8056(m, h0, b+168, -2147483647)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		goto S
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	a2 = 825
	if ae == 0 {
		c = a2
		goto a
	}
	bP = 0
	Fn8097(m, ae, bP, bP, bP)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		c = a2
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		c = a2
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	c = a2
	goto a
bl:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto T
	}
	h3 = m.G15
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, di, h4)
	a = m.M
	if h5 != 0 {
		goto bm
	}
	c = 828
	goto a
T:
	dj = Fn8070(m, bQ)
	a = m.M
	if dj != 0 {
		P = dj
		goto w
	}
	c = 828
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bb:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dk {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dk + 1
bn:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	e = m.Env.PyObject_VectorcallMethod(m, h7, b+128, int32(-2147483647), dl)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto U
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	if e == 0 {
		c = 844
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h8 = m.G31
	if do == h8 {
		goto bo
	}
	h9 = m.G30
	if do != h9 {
		goto bp
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dp != 2 {
		ag = dp
		goto V
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dr {
		ds = dq
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dr + 1
	ia = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ds = ia
bq:
	bR = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(bR)))
	if dt <= 1073741823 {
		bU = bR
		dA = dt
		dB = a3
		goto W
	}
	ah = bR
	ai = a3
X:
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		ak = ah
		al = ai
		goto m
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD == 0 {
		dJ = ah
		dK = e
		dL = ai
		goto Y
	}
	ak = ah
	al = ai
m:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	dM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dM {
		goto Z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = dN
	if dN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	dO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dO {
		goto d
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = dP
	if dP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto d
Y:
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	ak = dJ
	al = dL
	goto m
br:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		goto aa
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	if dF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	ij = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(ij)+112))
	N = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if N != 0 {
		goto bs
	}
	et = 0
	goto I
ab:
	x = e
	y = 844
	z = 0
	goto c
bp:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto br
	}
	goto ab
W:
	*(*int32)(unsafe.Add(a, uint32(bU))) = dA + 1
	ah = bU
	ai = dB
	goto X
bt:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dy {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dy + 1
bu:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741824 <= dz {
		ah = bT
		ai = a4
		goto X
	}
	bU = bT
	dA = dz
	dB = a4
	goto W
V:
	if ag < 3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ib = m.G1
	ic = m.G24
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, ib+94881, b+48)
	a = m.M
	goto ab
bo:
	du = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if du == 2 {
		goto bt
	}
	ag = du
	goto V
bv:
	bS = 0
	dv = 844
	if ag < bS {
		x = e
		y = dv
		z = bS
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	dw = m.G1
	if ag == 1 {
		goto bw
	}
	dx = 24961
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw + dx
	ig = m.G24
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, dw+48057, b+64)
	a = m.M
	x = e
	y = dv
	z = bS
	goto c
bw:
	dx = 95378
	goto bx
bs:
	aj = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aj == 0 {
		et = 1
		goto I
	}
	dG = 0
	ik = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	il = Fn8324(m, ik, 2)
	a = m.M
	if !(dG <= il) {
		bt = aj
		bu = dG
		bv = 844
		bw = N
		bx = i
		goto l
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		ak = aj
		al = N
		goto m
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI != 0 {
		ak = aj
		al = N
		goto m
	}
	dJ = aj
	dK = i
	dL = N
	goto Y
ba:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dQ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dQ + 1
by:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dR
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	f = m.Env.PyObject_VectorcallMethod(m, in, b+128, int32(-2147483647), dR)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dS {
		goto ac
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dT
	if dT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	if f == 0 {
		c = 847
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	io = m.G31
	if dU == io {
		goto bz
	}
	ip = m.G30
	if dU != ip {
		goto bA
	}
	dV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dV != 2 {
		am = dV
		goto ad
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dX {
		dY = dW
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dX + 1
	iq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dY = iq
bB:
	bY = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if dZ <= 1073741823 {
		d6 = a5
		d7 = dZ
		b1 = bY
		goto ae
	}
	an = a5
	ao = bY
af:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d8 {
		aq = an
		ar = ao
		goto n
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d9
	if d9 == 0 {
		ef = an
		eg = f
		eh = ao
		goto ag
	}
	aq = an
	ar = ao
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	ei = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ei {
		goto ah
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ej
	if ej != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ah:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	ek = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ek {
		goto d
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = el
	if el != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto d
ag:
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	aq = ef
	ar = eh
	goto n
bC:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto ai
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	iy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(iy)+112))
	O = m.T0[b2].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if O != 0 {
		goto bD
	}
	ep = 0
	goto K
aj:
	x = f
	y = 847
	z = 0
	goto c
bA:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j != 0 {
		goto bC
	}
	goto aj
ae:
	*(*int32)(unsafe.Add(a, uint32(b1))) = d7 + 1
	an = d6
	ao = b1
	goto af
bE:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d4 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = d4 + 1
bF:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= d5 {
		an = a6
		ao = b0
		goto af
	}
	d6 = a6
	d7 = d5
	b1 = b0
	goto ae
ad:
	if am < 3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	ir = m.G1
	is = m.G24
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, ir+94881, b+96)
	a = m.M
	goto aj
bz:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d0 == 2 {
		goto bE
	}
	am = d0
	goto ad
bG:
	bZ = 0
	d1 = 847
	if am < bZ {
		x = f
		y = d1
		z = bZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	d2 = m.G1
	if am == 1 {
		goto bH
	}
	d3 = 24961
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d2 + d3
	iv = m.G24
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, d2+48057, b+112)
	a = m.M
	x = f
	y = d1
	z = bZ
	goto c
bH:
	d3 = 95378
	goto bI
bD:
	ap = m.T0[b2].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ap == 0 {
		ep = 1
		goto K
	}
	ec = 0
	iz = m.T0[b2].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	iA = Fn8324(m, iz, 2)
	a = m.M
	if !(ec <= iA) {
		bt = O
		bu = ec
		bv = 847
		bw = ap
		bx = j
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ed {
		aq = O
		ar = ap
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ee
	if ee != 0 {
		aq = O
		ar = ap
		goto n
	}
	ef = O
	eg = j
	eh = ap
	goto ag
a8:
	ex = 95378
	goto a9
a6:
	ez = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ez {
		goto ak
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eA
	if eA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	if ey != 0 {
		goto bJ
	}
	iH = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[114])))
	iI = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b5 == iI {
		goto bK
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(eB)+84))
	iK = m.G20
	if eB == iK {
		goto al
	}
	if iJ&268435456 == 0 {
		goto al
	}
bK:
	iL = m.Env.PyNumber_Remainder(m, b5, b6)
	a = m.M
	T = iL
bL:
	as = 829
	if T == 0 {
		c = as
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	iN = m.G10
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	at = Fn8056(m, iO, b+132, -2147483647)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eC {
		goto am
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eD
	if eD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	if at == 0 {
		c = as
		goto a
	}
	b7 = 0
	Fn8097(m, at, b7, b7, b7)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eE {
		c = as
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eF
	if eF != 0 {
		c = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	c = as
	goto a
bJ:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eG {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eG + 1
bM:
	iP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iP
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	u = m.Env.PyObject_VectorcallMethod(m, iR, b+128, int32(-2147483646), int32(0))
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eH {
		goto an
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eI
	if eI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	if u != 0 {
		goto bN
	}
	c = 831
	goto a
al:
	iM = m.Env.PyUnicode_Format(m, b5, b6)
	a = m.M
	T = iM
	goto bL
bN:
	iS = m.G12
	if u == iS {
		goto ao
	}
	iT = m.G11
	if u == iT {
		goto ao
	}
	iU = m.G5
	if u != iU {
		goto bO
	}
ao:
	iV = m.G12
	eL = base.B2i32(u == iV)
bP:
	eM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eM {
		goto ap
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eN
	if eN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	eO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eL != 0 {
		goto bQ
	}
	iW = m.G1
	eP = 832
	a7 = m.Env.PyObject_Str(m, eO)
	a = m.M
	if a7 == 0 {
		c = eP
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[108])))
	iY = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	iZ = m.G20
	if iY == iZ {
		v = a7
		goto bR
	}
	eQ = Fn8249(m, a7, iX)
	a = m.M
	if eQ == 0 {
		c = eP
		goto a
	}
	v = eQ
bR:
	i0 = m.G1
	eR = 832
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = m.Env.PyObject_Str(m, i1)
	a = m.M
	if a8 == 0 {
		aY = eR
		aZ = v
		goto p
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[108])))
	i3 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	i4 = m.G20
	if i3 == i4 {
		F = a8
		goto bS
	}
	eS = Fn8249(m, a8, i2)
	a = m.M
	if eS == 0 {
		aY = eR
		aZ = v
		goto p
	}
	F = eS
bS:
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i6
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	eT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	i7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eV = 25
	eW = 31
	eX = 2
	eY = 7
	au = Fn8292(m, b+164, 3, i7+i8+18, eU<<(uint(eV)%32)>>(uint(eW)%32)+int32(uint32(eU)>>(uint(eX)%32))&eY|(eT<<(uint(eV)%32)>>(uint(eW)%32)+int32(uint32(eT)>>(uint(eX)%32))&eY))
	a = m.M
	if au != 0 {
		goto bT
	}
	bJ = 832
	bK = F
	bL = v
	goto y
bO:
	eJ = 0
	eK = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if eJ <= eK {
		eL = eK
		goto bP
	}
	cH = u
	cI = 831
	cJ = eJ
	goto q
bQ:
	jb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e7 = Fn8291(m, eO, jb)
	a = m.M
	if 0 <= e7 {
		goto bU
	}
	c = 833
	goto a
bT:
	eZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eZ {
		goto aq
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e0
	if e0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e1 {
		goto ar
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e2
	if e2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	i9 = m.G24
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	av = Fn8056(m, ja, b+132, -2147483647)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e3 {
		goto as
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e4
	if e4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
as:
	a9 = 832
	if av == 0 {
		c = a9
		goto a
	}
	b8 = 0
	Fn8097(m, av, b8, b8, b8)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		c = a9
		goto a
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e6
	if e6 != 0 {
		c = a9
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	c = a9
	goto a
bU:
	if e7 == 0 {
		goto bV
	}
	e8 = m.G5
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < e9 {
		ab = e8
		goto e
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = e9 + 1
	ab = fa
	goto e
bV:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		ba = h
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fb + 1
	jc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = jc
bW:
	jd = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[116])))
	je = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fd == 0 {
		goto bX
	}
	jf = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, ba, fc)
	a = m.M
	G = jf
bY:
	if G != 0 {
		goto bZ
	}
	co = 837
	cp = h
	goto v
bX:
	jg = m.Env.PyObject_GetAttr(m, ba, fc)
	a = m.M
	G = jg
	goto bY
bZ:
	jh = m.G1
	fe = 837
	b9 = 0
	bb = m.Env.PyObject_Str(m, G)
	a = m.M
	if bb == b9 {
		bA = G
		bB = b9
		bC = fe
		bD = h
		goto k
	}
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[108])))
	jj = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jk = m.G20
	if jj == jk {
		r = bb
		goto b0
	}
	ff = Fn8249(m, bb, ji)
	a = m.M
	if ff == 0 {
		bA = G
		bB = b9
		bC = fe
		bD = h
		goto k
	}
	r = ff
b0:
	fg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fg {
		goto at
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fh
	if fh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	jl = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[117])))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if fj == 0 {
		goto b1
	}
	jn = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, ca, fi)
	a = m.M
	H = jn
b2:
	if H != 0 {
		goto b3
	}
	n = 838
	o = h
	p = r
	q = 0
	goto b
b1:
	jo = m.Env.PyObject_GetAttr(m, ca, fi)
	a = m.M
	H = jo
	goto b2
b3:
	jp = m.G1
	fk = 838
	cb = 0
	bc = m.Env.PyObject_Str(m, H)
	a = m.M
	if bc == cb {
		cC = H
		cD = cb
		cE = fk
		cF = h
		cG = r
		goto s
	}
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[108])))
	jr = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	js = m.G20
	if jr == js {
		I = bc
		goto b4
	}
	fl = Fn8249(m, bc, jq)
	a = m.M
	if fl == 0 {
		cC = H
		cD = cb
		cE = fk
		cF = h
		cG = r
		goto s
	}
	I = fl
b4:
	fm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fm {
		goto au
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fn
	if fn != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
au:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	fo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	jv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fq = 25
	fr = 31
	fs = 2
	ft = 7
	aw = Fn8292(m, b+164, 3, jv+jw+1, fp<<(uint(fq)%32)>>(uint(fr)%32)+int32(uint32(fp)>>(uint(fs)%32))&ft|(fo<<(uint(fq)%32)>>(uint(fr)%32)+int32(uint32(fo)>>(uint(fs)%32))&ft))
	a = m.M
	if aw == 0 {
		n = 837
		o = h
		p = r
		q = I
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fu {
		goto av
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fv
	if fv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	fw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fw {
		goto aw
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fx
	if fx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	fy = m.Env.PyObject_VectorcallMethod(m, jy, b+128, int32(-2147483646), int32(0))
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fz {
		goto ax
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fA
	if fA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ax:
	fB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fB {
		goto ay
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fC
	if fC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	if fy == 0 {
		c = 837
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fy
	fD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fD {
		goto az
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fE
	if fE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
az:
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fF {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fF + 1
b5:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fG
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	g = m.Env.PyObject_VectorcallMethod(m, jA, b+128, int32(-2147483647), fG)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fH {
		goto aA
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fI
	if fI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	if g == 0 {
		c = 840
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jB = m.G31
	if fJ == jB {
		goto b6
	}
	jC = m.G30
	if fJ != jC {
		goto b7
	}
	fK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fK != 2 {
		ax = fK
		goto aB
	}
	fL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fM {
		fN = fL
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fM + 1
	jD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fN = jD
b8:
	cd = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if fO <= 1073741823 {
		fV = bd
		fW = fO
		cg = cd
		goto aC
	}
	ay = bd
	az = cd
aD:
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fX {
		aB = ay
		aC = az
		goto o
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fY
	if fY == 0 {
		f4 = ay
		f5 = g
		f6 = az
		goto aE
	}
	aB = ay
	aC = az
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	goto d
aE:
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
	aB = f4
	aC = f6
	goto o
b9:
	fZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fZ {
		goto aF
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f0
	if f0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	jL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(jL)+112))
	Q = m.T0[ch].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Q != 0 {
		goto ca
	}
	hb = 0
	goto C
aG:
	x = g
	y = 840
	z = 0
	goto c
b7:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto b9
	}
	goto aG
aC:
	*(*int32)(unsafe.Add(a, uint32(cg))) = fW + 1
	ay = fV
	az = cg
	goto aD
cb:
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fT {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fT + 1
cc:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fU = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741824 <= fU {
		ay = be
		az = cf
		goto aD
	}
	fV = be
	fW = fU
	cg = cf
	goto aC
aB:
	if ax < 3 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jE = m.G1
	jF = m.G24
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+94881, b)
	a = m.M
	goto aG
b6:
	fP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fP == 2 {
		goto cb
	}
	ax = fP
	goto aB
cd:
	ce = 0
	fQ = 840
	if ax < ce {
		x = g
		y = fQ
		z = ce
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	fR = m.G1
	if ax == 1 {
		goto ce
	}
	fS = 24961
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fR + fS
	jI = m.G24
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, fR+48057, b+16)
	a = m.M
	x = g
	y = fQ
	z = ce
	goto c
ce:
	fS = 95378
	goto cf
ca:
	aA = m.T0[ch].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aA == 0 {
		hb = 1
		goto C
	}
	f1 = 0
	jM = m.T0[ch].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	jN = Fn8324(m, jM, 2)
	a = m.M
	if !(f1 <= jN) {
		bt = Q
		bu = f1
		bv = 840
		bw = aA
		bx = k
		goto l
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f2 {
		aB = Q
		aC = aA
		goto o
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f3
	if f3 != 0 {
		aB = Q
		aC = aA
		goto o
	}
	f4 = Q
	f5 = k
	f6 = aA
	goto aE
a5:
	jV = m.G12
	if w == jV {
		goto aH
	}
	jW = m.G11
	if w == jW {
		goto aH
	}
	jX = m.G5
	if w != jX {
		goto cg
	}
aH:
	jY = m.G12
	gH = base.B2i32(w == jY)
	goto E
cg:
	gd = 0
	ge = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if gd <= ge {
		gH = ge
		goto E
	}
	cH = w
	cI = 842
	cJ = gd
	goto q
a3:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if gg == 0 {
		goto ch
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gh {
		gi = bf
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gh + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gi = j1
ci:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bg == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gj {
		goto x
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gk
	if gk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ac = gi
	goto f
ch:
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gl = Fn8291(m, bf, j2)
	a = m.M
	if !(0 <= gl) {
		c = 855
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gl == 0 {
		goto cj
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gm {
		gn = bh
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gm + 1
	j3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gn = j3
ck:
	Fn8085(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ac = gn
	goto f
cj:
	j4 = m.G1
	gp = 861
	bi = m.Env.PyObject_Str(m, bh)
	a = m.M
	if bi == 0 {
		c = gp
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[108])))
	j6 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	j7 = m.G20
	if j6 == j7 {
		l = bi
		goto cl
	}
	gq = Fn8249(m, bi, j5)
	a = m.M
	if gq == 0 {
		c = gp
		goto a
	}
	l = gq
cl:
	j8 = m.G1
	bj = 861
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = m.Env.PyObject_Str(m, j9)
	a = m.M
	if bk == 0 {
		co = bj
		cp = l
		goto v
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[108])))
	kb = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	kc = m.G20
	if kb == kc {
		A = bk
		goto cm
	}
	gr = Fn8249(m, bk, ka)
	a = m.M
	if gr == 0 {
		co = bj
		cp = l
		goto v
	}
	A = gr
cm:
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = m.Env.PyObject_Str(m, ke)
	a = m.M
	if bl == 0 {
		n = bj
		o = l
		p = A
		q = 0
		goto b
	}
	kf = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[108])))
	kg = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	kh = m.G20
	if kg == kh {
		J = bl
		goto aI
	}
	gs = Fn8249(m, bl, kf)
	a = m.M
	if gs != 0 {
		J = gs
		goto aI
	}
	n = bj
	o = l
	p = A
	q = 0
	goto b
aI:
	ci = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	gt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	gu = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	kl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	km = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cj = 25
	ck = 31
	cl = 2
	cm = 7
	gv = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aD = Fn8292(m, b+128, 6, kl+km+kn+45, gu<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(gu)>>(uint(cl)%32))&cm|(gt<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(gt)>>(uint(cl)%32))&cm)|(gv<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(gv)>>(uint(cl)%32))&cm))
	a = m.M
	if aD == 0 {
		n = 859
		o = l
		p = A
		q = J
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gw {
		goto aJ
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gx
	if gx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	gy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gy {
		goto aK
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gz
	if gz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	gA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gA {
		goto aL
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gB
	if gB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	ko = m.G51
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	aE = Fn8056(m, kp, b+124, -2147483647)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gC {
		goto aM
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gD
	if gD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	bm = 859
	if aE == 0 {
		c = bm
		goto a
	}
	cn = 0
	Fn8097(m, aE, cn, cn, cn)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gE {
		c = bm
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gF
	if gF != 0 {
		c = bm
		goto a
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	c = bm
	goto a
a1:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gM {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gM + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	kr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kr
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[107])))
	B = m.Env.PyObject_VectorcallMethod(m, kt, b+128, int32(-2147483646), int32(0))
	a = m.M
	Fn8022(m, bn)
	a = m.M
	if B == 0 {
		c = 845
		goto a
	}
	ku = m.G12
	if B == ku {
		goto aN
	}
	kv = m.G11
	if B == kv {
		goto aN
	}
	kw = m.G5
	if B != kw {
		goto co
	}
aN:
	kx = m.G12
	gP = base.B2i32(B == kx)
cp:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto aO
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gR
	if gR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gP == 0 {
		goto cq
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gS {
		gT = bo
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gS + 1
	ky = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gT = ky
cr:
	Fn8085(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ac = gT
	goto f
co:
	gN = 0
	gO = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if gN <= gO {
		gP = gO
		goto cp
	}
	cH = B
	cI = 845
	cJ = gN
	goto q
cq:
	kz = m.G1
	gU = 852
	bp = m.Env.PyObject_Str(m, bo)
	a = m.M
	if bp == 0 {
		c = gU
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[108])))
	kB = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	kC = m.G20
	if kB == kC {
		s = bp
		goto cs
	}
	gV = Fn8249(m, bp, kA)
	a = m.M
	if gV == 0 {
		c = gU
		goto a
	}
	s = gV
cs:
	kD = m.G1
	cr = 852
	aF = 0
	kE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = m.Env.PyObject_Str(m, kE)
	a = m.M
	if bq == aF {
		cz = s
		cA = aF
		cB = cr
		goto t
	}
	kF = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[108])))
	kG = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	kH = m.G20
	if kG == kH {
		C = bq
		goto ct
	}
	gW = Fn8249(m, bq, kF)
	a = m.M
	if gW == 0 {
		cz = s
		cA = aF
		cB = cr
		goto t
	}
	C = gW
ct:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	br = m.Env.PyObject_Str(m, kJ)
	a = m.M
	if br == 0 {
		goto aP
	}
	kK = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[108])))
	kL = *(*int32)(unsafe.Add(a, uint32(br)+4))
	kM = m.G20
	if kL == kM {
		K = br
		goto cu
	}
	gX = Fn8249(m, br, kK)
	a = m.M
	if gX == 0 {
		goto aP
	}
	K = gX
cu:
	cs = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	gY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	gZ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	kQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ct = 25
	cu = 31
	cv = 2
	cw = 7
	g0 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aG = Fn8292(m, b+128, 6, kQ+kR+kS+45, gZ<<(uint(ct)%32)>>(uint(cu)%32)+int32(uint32(gZ)>>(uint(cv)%32))&cw|(gY<<(uint(ct)%32)>>(uint(cu)%32)+int32(uint32(gY)>>(uint(cv)%32))&cw)|(g0<<(uint(ct)%32)>>(uint(cu)%32)+int32(uint32(g0)>>(uint(cv)%32))&cw))
	a = m.M
	if aG != 0 {
		goto cv
	}
	aI = s
	aJ = aF
	aK = 850
	aL = 0
	aM = K
	aN = C
	goto r
aP:
	bt = s
	bu = aF
	bv = cr
	bw = 0
	bx = C
	goto l
cv:
	g1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g1 {
		goto aQ
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g2
	if g2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aQ:
	g3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g3 {
		goto aR
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g4
	if g4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aR:
	g5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g5 {
		goto aS
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g6
	if g6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	kT = m.G51
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	aH = Fn8056(m, kU, b+124, -2147483647)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g7 {
		goto aT
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g8
	if g8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aT:
	bs = 850
	if aH == 0 {
		c = bs
		goto a
	}
	cx = 0
	Fn8097(m, aH, cx, cx, cx)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g9 {
		c = bs
		goto a
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ha
	if ha != 0 {
		c = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	c = bs
	goto a
aZ:
	hi = 24961
	goto a0
}
func Fn10409(m *base.Module, l0 int32) int32 {
	a := m.M
	var fQ, b, fR, bT, fS, fT, fU, bU, bV, aQ, bc, bW, bX, bY, bZ, b0 int32
	var b1, bd, fV, fW, fX, fY, be, b2, bf, b3, fZ, b4, bg, f0, b5, f1 int32
	var b6, b7, b8, b9, ca, cb, cc, bh, s, cd, as, ce, cf, bi, f2, f3 int32
	var Z, aR, R, f4, f5, cg, ch, f6, ci, cj, bj, at, f7, f8, bk, aS int32
	var bl, bm, aT, aU, bn, aV, bo, bp, f9, ga, ck, cl, aW, gb, aX, cm int32
	var cn, gc, co, cp, gd, au, cq, ge, cr, gf, cs, gg, ct, gh, cu, cv int32
	var cw, bq, gi, gj, gk, cx, gl, cy, av, cz, cA, cB, cC, gm, gn, cD int32
	var gp, gq, gr, gs, br, gt, gu, gv, gw, bs, gx, gy, cE, gz, gA, z int32
	var bt, gB, gC, gD, gE, cF, gF, aa, gG, S, cG, gH, cH, ab, cI, gI int32
	var gJ, gK, cJ, cK, cL, cM, cN, gL, gM, T, cO, gN, cP, ac, cQ, gO int32
	var gP, gQ, cR, cS, cT, cU, cV, gR, gS, U, cW, gT, cX, ad, cY, gU int32
	var gV, gW, cZ, c0, c1, c2, c3, gX, gY, V, c4, gZ, c5, ae, c6, g0 int32
	var g1, g2, c7, c8, c9, da, bu, g3, g4, g5, y, db, dc, aY, dd, af int32
	var de, g6, g7, g8, df, dg, ag, dh, g9, ha, hb, di, dj, dk, dl, hc int32
	var hd, ah, he, hf, aw, ai, dm, dn, do, dp, dq, dr, hg, hh, hi, ds int32
	var dt, h, du, aj, dv, hj, hk, hl, dw, dx, hm, hn, ho, dy, dz, hp int32
	var hq, hr, bv, dA, hs, ht, hu, ax, hv, hw, hx, hy, q, hz, aZ, hA int32
	var hB, dB, dC, hC, hD, G, hE, dD, hF, dE, hG, hH, bw, dF, dG, hI int32
	var hJ, ay, dH, dI, hK, hL, hM, dJ, dK, i, dL, az, dM, hN, hO, hP int32
	var dN, dO, hQ, hR, hS, dP, dQ, hT, hU, hV, bx, dR, hW, hX, hY, aA int32
	var hZ, h0, h1, h2, r, h3, a0, h4, h5, dS, dT, h6, h7, H, h8, dU int32
	var h9, dV, ia, ib, by, dW, dX, ic, id, aB, dY, dZ, ie, ig, ih, d0 int32
	var d1, A, bz, d2, d3, ii, ij, ik, aC, il, im, in, io, I, ip, aD int32
	var d4, d5, iq, ir, is, d6, d7, d8, it, iu, aE, ak, d9, ea, eb, ec int32
	var iv, iw, ix, ed, ee, ef, al, eg, iy, iz, iA, eh, ei, iB, iC, J int32
	var iD, ej, iE, ek, iF, iG, W, el, em, iH, iI, aF, en, iJ, iK, am int32
	var eo, ep, eq, er, es, et, iL, iM, iN, eu, ev, iO, iP, K, iQ, ew int32
	var iR, ex, iS, iT, B, ey, ez, iU, iV, bA, bB, eA, eB, eC, eD, aG int32
	var bC, eE, eF, iW, iX, t, eG, eH, eI, iY, iZ, eJ, eK, eL, eM, a1 int32
	var i0, eN, i1, bD, a2, a3, a4, eO, aH, a5, j, C, i2, i3, eP, i4 int32
	var bE, eQ, bF, eR, eS, bG, bH, eT, eU, i5, i6, i7, eV, eW, D, eX int32
	var eY, i8, i9, ja, aI, jb, jc, jd, je, L, jf, aJ, eZ, e0, jg, jh int32
	var ji, e1, e2, x, e3, bI, e4, jj, jk, jl, e5, jm, jn, jo, aK, jp int32
	var jq, jr, js, N, jt, aL, e6, ju, jv, jw, e7, e8, an, e9, jx, jy int32
	var jz, fa, fb, ao, a6, fc, jA, jB, jC, fd, fe, jD, jE, O, jF, ff int32
	var jG, fg, jH, jI, E, fh, fi, fj, jJ, jK, bJ, bK, fk, fl, fm, fn int32
	var aM, bL, fo, fp, ap, fq, fr, fs, jL, jM, jN, ft, fu, aq, ar, u int32
	var v, w, fv, l, k, n, o, p, fw, fx, a7, a8, a9, ba, fy, fz int32
	var aN, aO, aP, e, f, g, fA, fB, X, Y, P, Q, fC, fD, fE, bM int32
	var bN, fF, fG, jO, jP, jQ, bO, bP, fH, fI, fJ, fK, c, d, jR, fL int32
	var jS, jT, bQ, fM, bb, jU, fN, fO, jV, jW, jX, jY, F, jZ, j0, fP int32
	var bR, bS int32
	_, _, _, _, _, _ = fZ, hz, h3, ip, jf, jt
	fQ = m.G0
	b = fQ - 256
	m.G0 = b
	fR = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[123])))
	if bT == 0 {
		goto ar
	}
	if bT != l0 {
		goto as
	}
	bR = 0
	bS = b
u:
	m.G0 = bS + 256
	return bR
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bU + 1
at:
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[123]))) = l0
	aQ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[124]))) = aQ
	bc = 0
	if aQ != 0 {
		goto au
	}
	c = bc
	d = 1
a:
	jR = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[123])))
	if fL == 0 {
		goto av
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[124])))
	if c^1|base.B2i32(jT == 0) != 0 {
		bb = fL
		goto aw
	}
	bQ = m.G1
	Fn10423(m, bQ+53421, d, bQ+4088)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[123])))
	if fM == 0 {
		F = b
		goto f
	}
	bb = fM
aw:
	jU = m.G1
	*(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[123]))) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fN {
		F = b
		goto f
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fO
	if fO != 0 {
		F = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	F = b
f:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[123])))
	if j0 != 0 {
		goto ax
	}
	fP = -1
ay:
	bR = fP
	bS = F
	goto u
as:
	fS = m.G1
	fT = m.G6
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	m.Env.PyErr_SetString(m, fU, fS+92973)
	a = m.M
	bR = -1
	bS = b
	goto u
au:
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bW {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bW + 1
az:
	bX = m.G1
	bY = m.Env.PyImport_AddModuleRef(m, bX+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[125]))) = bY
	if bY == 0 {
		c = bc
		d = 1
		goto a
	}
	bZ = m.G1
	b0 = m.Env.PyImport_AddModuleRef(m, bZ+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[126]))) = b0
	if b0 == 0 {
		c = bc
		d = 1
		goto a
	}
	b1 = 0
	bd = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[123])))
	fW = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[125])))
	fX = m.Env.PyObject_SetAttrString(m, fV, bd+76223, fW)
	a = m.M
	if !(b1 <= fX) {
		c = b1
		d = 1
		goto a
	}
	fY = m.G7
	be = *(*int32)(unsafe.Add(a, uint32(fY)))
	if be&-65536 == 51314688 {
		goto aA
	}
	b2 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(be) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(be)>>(uint(b2)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bf + 53426
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf + 49329
	b3 = b + 48
	fZ = m.Env.PyOS_snprintf(m, b3, int32(200), bf+66380, b+b2)
	a = m.M
	b4 = 1
	bg = 0
	f0 = m.Env.PyErr_WarnEx(m, bg, b3, b4)
	a = m.M
	if f0 < bg {
		c = bg
		d = b4
		goto a
	}
aA:
	b5 = 0
	f1 = m.G1
	b6 = m.Env.PyTuple_New(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[127]))) = b6
	if b6 == 0 {
		c = b5
		d = 1
		goto a
	}
	b7 = 0
	b8 = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, b8+95378, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[128]))) = b9
	if b9 == 0 {
		c = b7
		d = 1
		goto a
	}
	ca = 0
	cb = m.G1
	cc = m.Env.PyUnicode_FromStringAndSize(m, cb+95378, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[129]))) = cc
	if cc == 0 {
		c = ca
		d = 1
		goto a
	}
	bh = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bh, int32(1565))
	a = m.M
	if s == bh {
		c = bh
		d = 1
		goto a
	}
	cd = b + 52
	as = s + 16
	ce = 0
	cf = ce
	bi = ce
aB:
	f2 = m.G1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2+578768+bi))))
	Z = cf
	aR = f3 | 65280
	R = bi + 1
aC:
	if aR&1 == 0 {
		goto aD
	}
	f4 = m.G1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4+578768+R))))
	*(*uint8)(unsafe.Add(a, uint32(as+Z))) = uint8(f5)
	cg = 1
	aT = Z + cg
	aU = R + cg
aE:
	if 1565 <= uint32(aT) {
		goto aF
	}
	if aR&512 == 0 {
		cf = aT
		bi = aU
		goto aB
	}
	Z = aT
	aR = int32(uint32(aR) >> 1)
	R = aU
	goto aC
aF:
	if aU != 1078 {
		goto aG
	}
	bn = 0
	aV = bn
	bo = bn
	bp = bn
aH:
	f9 = m.G1
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9+578416+aV))))
	ck = ga & 127
	cl = 0
	aW = m.Env.PyUnicode_DecodeUTF8(m, as+bo, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	if aW == cl {
		aX = aW
		goto v
	}
	if uint32(bp) < 18 {
		aX = aW
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aX = gb
v:
	if aX != 0 {
		goto aI
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	c = 0
	d = 1
	goto a
aD:
	ch = R + 2
	f6 = m.G1
	ci = f6 + 578768 + R
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	bj = cj & 255
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ci+1))))
	if cj <= -1 {
		goto aJ
	}
	bk = ch
	aS = at
	bl = bj
w:
	bm = aS + 3
	if bm == 0 {
		goto aK
	}
	base.MemoryCopy(m, as+Z, as+(Z-(bl+aS))+-3, bm)
aK:
	aT = bm + Z
	aU = bk
	goto aE
aJ:
	if !(base.I32_extend8_s(at) < 0) {
		bk = ch
		aS = at & 31
		bl = at<<2&384 + bj
		goto w
	}
	f7 = m.G1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7+578768+R+2))))
	bk = R + 3
	aS = f8
	bl = at<<7&16256 + bj
	goto w
x:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = fJ
	d = fK
	goto a
aG:
	jO = m.G1
	jP = m.G6
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	m.Env.PyErr_SetString(m, jQ, jO+64509)
	a = m.M
	bO = 0
	bP = 1
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		c = bO
		d = bP
		goto a
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		c = bO
		d = bP
		goto a
	}
	fJ = bO
	fK = bP
	goto x
aL:
	gd = m.G1
	au = as + co
	cq = m.Env.PyBytes_FromStringAndSize(m, au, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[130]))) = cq
	if cq == 0 {
		goto h
	}
	ge = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, au+41, int32(42))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[131]))) = cr
	if cr == 0 {
		goto h
	}
	gf = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, au+83, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[132]))) = cs
	if cs == 0 {
		goto h
	}
	gg = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, au+99, int32(229))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[133]))) = ct
	if ct == 0 {
		goto h
	}
	gh = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, au+328, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[134]))) = cu
	if cu == 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bq = 124
aM:
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi+926628+bq)))
	gk = m.Env.PyObject_Hash(m, gj)
	a = m.M
	if gk == -1 {
		goto l
	}
	cx = bq + 4
	if cx != 488 {
		bq = cx
		goto aM
	}
	gl = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = gl
	cy = 1
	av = m.Env.PyTuple_Pack(m, cy, b)
	a = m.M
	if av == 0 {
		goto aN
	}
	cz = m.G1
	cA = Fn10410(m, 0, cz+791328, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[135]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cB {
		cD = cA
		goto aO
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cC
	if cC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aP:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[135])))
	cD = gn
aO:
	if cD != 0 {
		goto z
	}
aN:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp == 0 {
		goto z
	}
	c = 1
	d = cy
	goto a
aI:
	gc = m.G1
	*(*int32)(unsafe.Add(a, uint32(gc+926628+aV+124))) = aX
	co = bo + ck
	cp = bp + 1
	if cp != 86 {
		aV = aV + 4
		bo = co
		bp = cp
		goto aH
	}
	goto aL
h:
	bM = 0
	bN = 1
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fF {
		c = bM
		d = bN
		goto a
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fG
	if fG == 0 {
		fJ = bM
		fK = bN
		goto x
	}
	c = bM
	d = bN
	goto a
z:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto e
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[136])))
	if gs == 0 {
		goto aQ
	}
	br = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[123])))
	gu = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[137])))
	gv = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[138])))
	gw = m.Env.PyObject_SetAttr(m, gt, gu, gv)
	a = m.M
	if gw < 0 {
		goto e
	}
aQ:
	bs = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bs == 0 {
		goto e
	}
	gx = m.G1
	gy = m.Env.PyDict_GetItemString(m, bs, gx+53426)
	a = m.M
	if gy != 0 {
		goto aR
	}
	cE = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[123])))
	gA = m.Env.PyDict_SetItemString(m, bs, cE+53426, gz)
	a = m.M
	if gA < 0 {
		goto e
	}
aR:
	z = m.G1
	bt = m.G9
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[139]))) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140]))) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[141]))) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[142]))) = z + 927092
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[143]))) = z + 927052
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[144]))) = z + 926984
	gB = Fn10411(m)
	a = m.M
	if gB < 0 {
		goto e
	}
	gC = Fn10412(m)
	a = m.M
	if gC < 0 {
		goto e
	}
	gD = Fn10413(m)
	a = m.M
	if gD < 0 {
		goto e
	}
	gE = Fn10414(m)
	a = m.M
	if gE < 0 {
		goto e
	}
	cF = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gF
	aa = 1
	gG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[146])))
	S = Fn10415(m, gG, b+48, aa)
	a = m.M
	if S != 0 {
		goto aS
	}
	c = aa
	d = 56
	goto a
e:
	fE = 1
	c = fE
	d = fE
	goto a
aS:
	cG = 56
	gH = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[145])))
	ab = Fn10416(m, S, cH)
	a = m.M
	if ab == 0 {
		aq = cG
		ar = S
		goto g
	}
	cI = 0
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[124])))
	gK = m.Env.PyDict_SetItem(m, gJ, cH, ab)
	a = m.M
	if cI <= gK {
		goto aT
	}
	l = cG
	k = S
	n = cI
	o = ab
	p = 0
c:
	fw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fw {
		goto A
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fx
	if fx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if o == 0 {
		aN = l
		aO = n
		aP = p
		goto m
	}
	a7 = l
	a8 = n
	a9 = o
	ba = p
aU:
	fy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fy {
		aN = a7
		aO = a8
		aP = ba
		goto m
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fz
	if fz != 0 {
		aN = a7
		aO = a8
		aP = ba
		goto m
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aN = a7
	aO = a8
	aP = ba
m:
	if aO == 0 {
		X = aN
		Y = aP
		goto i
	}
	e = aN
	f = aO
	g = aP
b:
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fA {
		X = e
		Y = g
		goto i
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fB
	if fB != 0 {
		X = e
		Y = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = e
	Y = g
i:
	if Y == 0 {
		c = aa
		d = X
		goto a
	}
	P = X
	Q = Y
j:
	fC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fC {
		c = aa
		d = P
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fD
	if fD != 0 {
		c = aa
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = aa
	d = P
	goto a
d:
	fv = 0
	l = u
	k = v
	n = fv
	o = w
	p = fv
	goto c
g:
	u = aq
	v = ar
	w = 0
	goto d
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
B:
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	cN = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[148])))
	T = Fn10415(m, gM, b+48, 1)
	a = m.M
	if T == 0 {
		c = 1
		d = 57
		goto a
	}
	cO = 57
	gN = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[147])))
	ac = Fn10416(m, T, cP)
	a = m.M
	if ac == 0 {
		aq = cO
		ar = T
		goto g
	}
	cQ = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[124])))
	gQ = m.Env.PyDict_SetItem(m, gP, cP, ac)
	a = m.M
	if !(cQ <= gQ) {
		l = cO
		k = T
		n = cQ
		o = ac
		p = 0
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	cV = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[150])))
	U = Fn10415(m, gS, b+48, 1)
	a = m.M
	if U == 0 {
		c = 1
		d = 59
		goto a
	}
	cW = 59
	gT = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[149])))
	ad = Fn10416(m, U, cX)
	a = m.M
	if ad == 0 {
		aq = cW
		ar = U
		goto g
	}
	cY = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[124])))
	gW = m.Env.PyDict_SetItem(m, gV, cX, ad)
	a = m.M
	if !(cY <= gW) {
		l = cW
		k = U
		n = cY
		o = ad
		p = 0
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		goto F
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	c1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	c3 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[152])))
	V = Fn10415(m, gY, b+48, 1)
	a = m.M
	if V == 0 {
		c = 1
		d = 60
		goto a
	}
	c4 = 60
	gZ = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[151])))
	ae = Fn10416(m, V, c5)
	a = m.M
	if ae == 0 {
		aq = c4
		ar = V
		goto g
	}
	c6 = 0
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[124])))
	g2 = m.Env.PyDict_SetItem(m, g1, c5, ae)
	a = m.M
	if !(c6 <= g2) {
		l = c4
		k = V
		n = c6
		o = ae
		p = 0
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto I
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	bu = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[155])))
	y = Fn10415(m, g5, b+48, 2)
	a = m.M
	if y == 0 {
		c = 1
		d = 61
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[154])))
	aY = 61
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[153])))
	af = Fn10416(m, y, dd)
	a = m.M
	if af == 0 {
		aq = aY
		ar = y
		goto g
	}
	de = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[124])))
	g8 = m.Env.PyDict_SetItem(m, g7, dd, af)
	a = m.M
	if !(de <= g8) {
		l = aY
		k = y
		n = de
		o = af
		p = 0
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < df {
		goto J
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dg
	if dg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
J:
	ag = Fn10416(m, y, dc)
	a = m.M
	if ag == 0 {
		aq = aY
		ar = y
		goto g
	}
	dh = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[124])))
	hb = m.Env.PyDict_SetItem(m, ha, dc, ag)
	a = m.M
	if !(dh <= hb) {
		l = aY
		k = y
		n = dh
		o = ag
		p = 0
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < di {
		goto K
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dj
	if dj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		goto L
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[145])))
	ah = Fn10417(m, hd)
	a = m.M
	if ah == 0 {
		goto M
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[137])))
	aw = Fn10417(m, hf)
	a = m.M
	if aw != 0 {
		goto aV
	}
	e = 63
	f = ah
	g = 0
	goto b
M:
	c = 1
	d = 63
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ai = Fn10418(m, ah, b+52, -2147483647)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	if ai == 0 {
		goto M
	}
	dq = 0
	dr = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[124])))
	hh = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[156])))
	hi = m.Env.PyDict_SetItem(m, hg, hh, ai)
	a = m.M
	if !(dq <= hi) {
		u = 63
		v = ai
		w = dq
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ds {
		goto P
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dt
	if dt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
P:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		c = 1
		d = 66
		goto a
	}
	du = 0
	aj = 66
	dv = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[157])))
	hk = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[158])))
	hl = m.Env.PyDict_SetItem(m, h, hj, hk)
	a = m.M
	if hl < du {
		u = aj
		v = h
		w = du
		goto d
	}
	dw = 0
	dx = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[159])))
	hn = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[160])))
	ho = m.Env.PyDict_SetItem(m, h, hm, hn)
	a = m.M
	if ho < dw {
		u = aj
		v = h
		w = dw
		goto d
	}
	dy = 0
	dz = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[161])))
	hq = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[162])))
	hr = m.Env.PyDict_SetItem(m, h, hp, hq)
	a = m.M
	if hr < dy {
		u = aj
		v = h
		w = dy
		goto d
	}
	bv = 0
	dA = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[163])))
	ht = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[149])))
	hu = m.Env.PyDict_SetItem(m, h, hs, ht)
	a = m.M
	if hu < bv {
		u = aj
		v = h
		w = bv
		goto d
	}
	ax = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[164])))
	hw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[165])))
	hx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[124])))
	hy = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[166])))
	q = Fn10419(m, ax+791248, hv, hw, hx, hy)
	a = m.M
	if q == 0 {
		u = aj
		v = h
		w = bv
		goto d
	}
	hz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	aZ = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[167])))
	dB = m.Env.PyObject_CallObject(m, hB, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = dB
	if dB == 0 {
		l = aj
		k = h
		n = q
		o = aZ
		p = 0
		goto c
	}
	dC = 69
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[154])))
	G = Fn10417(m, hD)
	a = m.M
	if G == 0 {
		l = dC
		k = h
		n = q
		o = aZ
		p = 0
		goto c
	}
	hE = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[168])))
	hF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if dE == 0 {
		goto aW
	}
	hG = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, G, dD)
	a = m.M
	bw = hG
aX:
	if bw == 0 {
		l = dC
		k = h
		n = q
		o = aZ
		p = G
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = h
	hI = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(hI)+8)) = bw
	hJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = hJ + 5733
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay + 1
	if ay == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	dH = 0
	dI = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[124])))
	hL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[164])))
	hM = m.Env.PyDict_SetItem(m, hK, hL, q)
	a = m.M
	if dH <= hM {
		goto aY
	}
	e = 66
	f = q
	g = dH
	goto b
aW:
	hH = m.Env.PyObject_GetAttr(m, G, dD)
	a = m.M
	bw = hH
	goto aX
aY:
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dJ {
		goto R
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dK
	if dK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = 1
		d = 87
		goto a
	}
	dL = 0
	az = 87
	dM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[157])))
	hO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[158])))
	hP = m.Env.PyDict_SetItem(m, i, hN, hO)
	a = m.M
	if hP < dL {
		e = az
		f = i
		g = dL
		goto b
	}
	dN = 0
	dO = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[159])))
	hR = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[160])))
	hS = m.Env.PyDict_SetItem(m, i, hQ, hR)
	a = m.M
	if hS < dN {
		e = az
		f = i
		g = dN
		goto b
	}
	dP = 0
	dQ = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[169])))
	hU = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[170])))
	hV = m.Env.PyDict_SetItem(m, i, hT, hU)
	a = m.M
	if hV < dP {
		e = az
		f = i
		g = dP
		goto b
	}
	bx = 0
	dR = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[163])))
	hX = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[171])))
	hY = m.Env.PyDict_SetItem(m, i, hW, hX)
	a = m.M
	if hY < bx {
		e = az
		f = i
		g = bx
		goto b
	}
	aA = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[172])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[165])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[124])))
	h2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[173])))
	r = Fn10419(m, aA+791264, hZ, h0, h1, h2)
	a = m.M
	if r == 0 {
		e = az
		f = i
		g = bx
		goto b
	}
	h3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	a0 = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[167])))
	dS = m.Env.PyObject_CallObject(m, h5, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = dS
	dT = 87
	if dS == 0 {
		l = dT
		k = r
		n = i
		o = 0
		p = a0
		goto c
	}
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[154])))
	H = Fn10417(m, h7)
	a = m.M
	if H == 0 {
		l = 90
		k = r
		n = i
		o = 0
		p = a0
		goto c
	}
	h8 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[174])))
	h9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if dV == 0 {
		goto aZ
	}
	ia = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, H, dU)
	a = m.M
	by = ia
a0:
	if by != 0 {
		goto a1
	}
	l = 90
	k = r
	n = i
	o = H
	p = a0
	goto c
aZ:
	ib = m.Env.PyObject_GetAttr(m, H, dU)
	a = m.M
	by = ib
	goto a0
a1:
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = i
	ic = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(ic)+8)) = by
	id = m.G2
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = id + 5734
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
	if aB == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	dY = 0
	dZ = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[124])))
	ig = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[172])))
	ih = m.Env.PyDict_SetItem(m, ie, ig, r)
	a = m.M
	if ih < dY {
		u = dT
		v = r
		w = dY
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = 1
		d = 107
		goto a
	}
	bz = 0
	d2 = 107
	d3 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[163])))
	ij = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[175])))
	ik = m.Env.PyDict_SetItem(m, A, ii, ij)
	a = m.M
	if ik < bz {
		u = d2
		v = A
		w = bz
		goto d
	}
	aC = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[176])))
	im = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[165])))
	in = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[124])))
	io = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[177])))
	I = Fn10419(m, aC+791280, il, im, in, io)
	a = m.M
	if I == 0 {
		u = d2
		v = A
		w = bz
		goto d
	}
	ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = A
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
	if aD == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	d4 = 0
	d5 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[124])))
	ir = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[176])))
	is = m.Env.PyDict_SetItem(m, iq, ir, I)
	a = m.M
	if !(d4 <= is) {
		e = 107
		f = I
		g = d4
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto U
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	d8 = 152
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[176])))
	aE = Fn10417(m, iu)
	a = m.M
	if aE == 0 {
		c = 1
		d = d8
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ak = Fn10418(m, aE, b+52, -2147483648)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		goto V
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ea
	if ea != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
V:
	if ak == 0 {
		c = 1
		d = d8
		goto a
	}
	eb = 0
	ec = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[124])))
	iw = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[178])))
	ix = m.Env.PyDict_SetItem(m, iv, iw, ak)
	a = m.M
	if !(eb <= ix) {
		e = 152
		f = ak
		g = eb
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ed {
		goto W
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ee
	if ee != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	ef = 0
	al = m.Env.PyList_New(m, ef)
	a = m.M
	if al == 0 {
		c = 1
		d = 155
		goto a
	}
	eg = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[124])))
	iz = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[179])))
	iA = m.Env.PyDict_SetItem(m, iy, iz, al)
	a = m.M
	if !(0 <= iA) {
		e = 155
		f = al
		g = ef
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eh {
		goto X
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ei
	if ei != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[147])))
	J = Fn10417(m, iC)
	a = m.M
	if J == 0 {
		goto Y
	}
	iD = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[180])))
	iE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if ek == 0 {
		goto a2
	}
	iF = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, J, ej)
	a = m.M
	W = iF
a3:
	if W != 0 {
		goto a4
	}
	u = 157
	v = J
	w = 0
	goto d
Y:
	c = 1
	d = 157
	goto a
a2:
	iG = m.Env.PyObject_GetAttr(m, J, ej)
	a = m.M
	W = iG
	goto a3
a4:
	el = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < el {
		goto Z
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = em
	if em != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[151])))
	aF = Fn10417(m, iI)
	a = m.M
	if aF == 0 {
		en = 0
		a7 = 157
		a8 = en
		a9 = W
		ba = en
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	am = Fn10418(m, W, b+52, -2147483646)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eo {
		goto aa
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep
	if ep != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	eq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eq {
		goto ab
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = er
	if er != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	if am == 0 {
		goto Y
	}
	es = 0
	et = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[124])))
	iM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[182])))
	iN = m.Env.PyDict_SetItem(m, iL, iM, am)
	a = m.M
	if !(es <= iN) {
		e = 157
		f = am
		g = es
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[182])))
	K = Fn10417(m, iP)
	a = m.M
	if K == 0 {
		goto ad
	}
	iQ = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[183])))
	iR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if ex == 0 {
		goto a5
	}
	iS = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, K, ew)
	a = m.M
	B = iS
a6:
	if B != 0 {
		goto a7
	}
	u = 159
	v = K
	w = 0
	goto d
ad:
	c = 1
	d = 159
	goto a
a5:
	iT = m.Env.PyObject_GetAttr(m, K, ew)
	a = m.M
	B = iT
	goto a6
a7:
	ey = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	iU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iV = m.G21
	if iU == iV {
		goto a8
	}
	aG = B
	bC = 0
	eE = cd
	eF = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iX
	t = Fn10418(m, aG, eE, eF)
	a = m.M
	Fn10408(m, bC)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		goto af
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eH
	if eH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
af:
	if t == 0 {
		goto ad
	}
	eI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iY = m.G30
	if eI == iY {
		goto ba
	}
	iZ = m.G31
	if eI != iZ {
		goto bb
	}
ba:
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if eJ <= 1073741823 {
		goto bc
	}
	aH = 0
	a5 = 0
	j = t
q:
	C = a5
r:
	if aH != 0 {
		goto bd
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i3 = m.G30
	eP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i2 != i3 {
		goto be
	}
	if eP <= C {
		goto k
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(i4+C<<2)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if eQ < 1073741824 {
		eS = eQ
		bG = bE
		goto ag
	}
	bH = bE
ah:
	ao = bH
	a6 = C + 1
bf:
	fc = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[124])))
	jB = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[185])))
	jC = m.Env.PyDict_SetItem(m, jA, jB, ao)
	a = m.M
	if 0 <= jC {
		goto bg
	}
	e = 159
	f = ao
	g = j
	goto b
a8:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eA + 1
bh:
	eB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eB {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eB + 1
bi:
	eC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eC {
		goto ai
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eD
	if eD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ai:
	aG = bA
	bC = bB
	eE = b + 48
	eF = 2
	goto a9
aj:
	if 1073741823 < bD {
		aH = a2
		a5 = a3
		j = a4
		goto q
	}
	eO = bD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eO
	if eO != 0 {
		aH = a2
		a5 = a3
		j = a4
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aH = a2
	a5 = a3
	j = a4
	goto q
bb:
	eM = 159
	a1 = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if a1 != 0 {
		goto bj
	}
	e = eM
	f = t
	g = 0
	goto b
bc:
	eK = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = eK
	eL = 0
	bD = eK
	a2 = eL
	a3 = eL
	a4 = t
	goto aj
bj:
	i0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(i0)+112))
	if eN == 0 {
		e = eM
		f = t
		g = a1
		goto b
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(t)))
	bD = i1
	a2 = eN
	a3 = -1
	a4 = a1
	goto aj
k:
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eV {
		goto ak
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eW
	if eW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto bk
	}
	c = 1
	d = 163
	goto a
bd:
	eT = m.T0[aH].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if eT != 0 {
		ao = eT
		a6 = C
		goto bf
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto k
	}
	i5 = m.G25
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = Fn10422(m, eU, i6)
	a = m.M
	if i7 != 0 {
		goto bl
	}
	P = 159
	Q = j
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(bG))) = eS + 1
	bH = bG
	goto ah
be:
	if eP <= C {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+16+C<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eR {
		bH = bF
		goto ah
	}
	eS = eR
	bG = bF
	goto ag
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bk:
	eX = 163
	eY = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[163])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[175])))
	ja = m.Env.PyDict_SetItem(m, D, i8, i9)
	a = m.M
	if ja < 0 {
		P = eX
		Q = D
		goto j
	}
	aI = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[186])))
	jc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[165])))
	jd = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[124])))
	je = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[187])))
	L = Fn10419(m, aI+791296, jb, jc, jd, je)
	a = m.M
	if L == 0 {
		P = eX
		Q = D
		goto j
	}
	jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = D
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ + 1
	if aJ == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	eZ = 0
	e0 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[124])))
	jh = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[186])))
	ji = m.Env.PyDict_SetItem(m, jg, jh, L)
	a = m.M
	if !(eZ <= ji) {
		e = 163
		f = L
		g = eZ
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e1 {
		goto al
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e2
	if e2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = 1
		d = 167
		goto a
	}
	e3 = 0
	bI = 167
	e4 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[188])))
	jk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[175])))
	jl = m.Env.PyDict_SetItem(m, x, jj, jk)
	a = m.M
	if jl < e3 {
		e = bI
		f = x
		g = e3
		goto b
	}
	e5 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[163])))
	jn = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[171])))
	jo = m.Env.PyDict_SetItem(m, x, jm, jn)
	a = m.M
	if !(0 <= jo) {
		e = bI
		f = x
		g = 0
		goto b
	}
	aK = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[189])))
	jq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[165])))
	jr = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[124])))
	js = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[190])))
	N = Fn10419(m, aK+791312, jp, jq, jr, js)
	a = m.M
	if N == 0 {
		e = bI
		f = x
		g = 0
		goto b
	}
	jt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = x
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
	if aL == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	e6 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[124])))
	jv = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[189])))
	jw = m.Env.PyDict_SetItem(m, ju, jv, N)
	a = m.M
	if !(0 <= jw) {
		P = 167
		Q = N
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e7 {
		goto am
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e8
	if e8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto e
	}
	e9 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[124])))
	jy = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[191])))
	jz = m.Env.PyDict_SetItem(m, jx, jy, an)
	a = m.M
	if !(0 <= jz) {
		P = 1
		Q = an
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fa {
		F = b
		goto f
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fb
	if fb != 0 {
		F = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	F = b
	goto f
bg:
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto an
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[185])))
	O = Fn10417(m, jE)
	a = m.M
	if O == 0 {
		X = 160
		Y = j
		goto i
	}
	jF = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[192])))
	jG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if fg == 0 {
		goto bm
	}
	jH = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, O, ff)
	a = m.M
	E = jH
bn:
	if E != 0 {
		goto bo
	}
	fh = 0
	l = 160
	k = O
	n = fh
	o = fh
	p = j
	goto c
bm:
	jI = m.Env.PyObject_GetAttr(m, O, ff)
	a = m.M
	E = jI
	goto bn
bo:
	fi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fi {
		goto ao
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fj
	if fj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	jJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jK = m.G21
	if jJ == jK {
		goto bp
	}
	aM = E
	bL = 0
	fo = -2147483648
	fp = cd
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	ap = Fn10418(m, aM, fp, fo)
	a = m.M
	Fn10408(m, bL)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fq {
		goto ap
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fr
	if fr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	if ap != 0 {
		goto br
	}
	X = 160
	Y = j
	goto i
bp:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fk {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fk + 1
bs:
	fl = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fl {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fl + 1
bt:
	fm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aq:
	aM = bJ
	bL = bK
	fo = 1
	fp = b + 48
	goto bq
br:
	fs = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[124])))
	jM = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[185])))
	jN = m.Env.PyDict_SetItem(m, jL, jM, ap)
	a = m.M
	if !(0 <= jN) {
		e = 160
		f = ap
		g = j
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ft {
		C = a6
		goto r
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fu
	if fu != 0 {
		C = a6
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	C = a6
	goto r
av:
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV != 0 {
		F = b
		goto f
	}
	jW = m.G1
	jX = m.G3
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	m.Env.PyErr_SetString(m, jY, jW+53421)
	a = m.M
	F = b
	goto f
ax:
	fP = 0
	goto ay
}
func Fn10881(m *base.Module, l0 int32) int32 {
	a := m.M
	var gt, e, gu, ca, gv, gw, gx, cb, cc, a3, by, cd, ce, cf, cg, ch int32
	var ci, bz, gy, gz, gA, gB, bA, cj, bB, ck, gC, cl, bC, gD, cm, gE int32
	var cn, co, cp, cq, cr, cs, ct, bD, n, aF, cu, cv, bE, gF, gG, am int32
	var a4, T, gH, gI, cw, cx, gJ, cy, cz, bF, aG, gK, gL, bG, a5, bH int32
	var bI, a6, a7, bJ, a8, bK, bL, gM, gN, cA, cB, a9, gO, ba, cC, cD int32
	var gP, cE, cF, cG, gQ, bb, cH, gR, cI, gS, cJ, gT, cK, cL, cM, bM int32
	var I, gU, gV, gW, cN, J, gX, cO, gY, cP, gZ, cQ, g0, cR, g1, cS int32
	var g2, cT, g3, cU, g4, g5, cV, aH, cW, cX, cY, cZ, g6, g7, c0, g8 int32
	var g9, bN, ha, c1, hb, hc, hd, bO, he, hf, hg, hh, bP, hi, hj, c2 int32
	var hk, hl, hm, hn, ho, hp, hq, hr, an, bQ, hs, ht, ao, c3, hu, hv int32
	var hw, c4, c5, bc, hx, hy, ap, c6, hz, hA, hB, c7, c8, c9, hC, hD int32
	var U, da, hE, db, aq, dc, hF, hG, hH, dd, de, df, dg, dh, hI, hJ int32
	var V, di, hK, dj, ar, dk, hL, hM, hN, dl, dm, dn, do, dp, hO, hP int32
	var W, dq, hQ, dr, as, ds, hR, hS, hT, dt, du, dv, dw, dx, hU, D int32
	var dy, dz, bd, dA, at, dB, hV, hW, hX, dC, dD, au, dE, hY, hZ, h0 int32
	var dF, dG, dH, dI, dJ, h1, E, dK, dL, be, dM, av, dN, h2, h3, h4 int32
	var dO, dP, aw, dQ, h5, h6, h7, dR, dS, dT, dU, h8, h9, K, ia, dV int32
	var ib, dW, ic, id, X, dX, dY, ie, ig, aI, ax, dZ, d0, d1, d2, bR int32
	var d3, ih, ii, ij, d4, d5, ik, il, L, im, d6, in, d7, io, ip, Y int32
	var d8, d9, i, ea, eb, ec, bf, f, bS, ed, ee, ef, g, bg, bT, eg int32
	var iq, ir, b, bU, eh, is, it, ei, ej, iu, iv, ek, el, em, iw, ix int32
	var en, eo, iy, iz, ep, eq, er, iA, iB, es, et, iC, iD, eu, ev, ew int32
	var iE, iF, ex, aJ, bh, iG, iH, N, iI, ey, iJ, ez, iK, iL, Z, eA int32
	var eB, iM, iN, eC, iO, iP, eD, aK, aa, eE, eF, eG, eH, iQ, iR, iS int32
	var eI, iT, iU, eJ, eK, eL, eM, iV, iW, eN, eO, eP, iX, iY, eQ, bV int32
	var j, eR, aL, eS, iZ, i0, i1, eT, eU, i2, i3, i4, eV, eW, i5, i6 int32
	var i7, eX, eY, i8, i9, ja, aM, jb, jc, jd, je, k, jf, bi, jg, jh int32
	var eZ, e0, ji, jj, O, jk, e1, jl, e2, jm, jn, bW, e3, e4, jo, jp int32
	var aN, jq, jr, js, e5, jt, ju, e6, e7, e8, e9, ay, h, fa, fb, jv int32
	var jw, jx, fc, fd, jy, jz, jA, fe, ff, jB, jC, jD, bX, fg, jE, jF int32
	var jG, aO, jH, jI, jJ, jK, l, jL, bj, jM, jN, fh, fi, jO, jP, P int32
	var jQ, fj, jR, fk, jS, jT, bY, fl, fm, jU, jV, aP, jW, jX, jY, fn int32
	var jZ, j0, fo, fp, fq, fr, bk, F, bZ, fs, j1, j2, j3, aQ, j4, j5 int32
	var j6, j7, ab, j8, aR, ft, j9, ka, ac, fu, fv, kb, kc, kd, fw, ke int32
	var kf, fx, fy, fz, fA, kg, kh, ad, ki, fB, fC, kj, kk, kl, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, az, fL, fM, km, kn, ko, fN, fO, fP, b0 int32
	var fQ, fR, fS, Q, R, S, fT, b1, G, H, fU, fV, fW, b2, ae, af int32
	var ag, ah, bl, aA, aB, aC, aD, aE, b3, fX, fY, fZ, f0, f1, f2, f3 int32
	var w, o, x, y, z, A, B, C, f4, f5, p, q, r, s, t, u int32
	var v, f6, f7, aS, aT, aU, aV, aW, aX, bm, bn, bo, bp, bq, br, f8 int32
	var f9, aY, aZ, a0, a1, a2, bs, bt, bu, bv, bw, ga, gb, ai, aj, ak int32
	var al, gc, gd, ge, gf, gg, gh, gi, b4, b5, gj, gk, kp, kq, kr, b6 int32
	var b7, gl, gm, c, d, ks, gn, kt, ku, b8, gp, bx, kv, gq, gr, kw int32
	var kx, ky, kz, kA, kB, gs, b9 int32
	var kC, kD int64
	_, _, _, _, _ = gC, jf, jL, j8, ki
	gt = m.G0
	e = gt - 256
	m.G0 = e
	gu = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[193])))
	if ca == 0 {
		goto ap
	}
	if ca != l0 {
		goto aq
	}
	b9 = 0
u:
	m.G0 = e + 256
	return b9
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cb {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cb + 1
ar:
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[193]))) = l0
	a3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[194]))) = a3
	by = 0
	if a3 != 0 {
		goto as
	}
	c = 1
	d = by
a:
	ks = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[193])))
	if gn == 0 {
		goto at
	}
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[194])))
	if d^1|base.B2i32(ku == 0) != 0 {
		bx = gn
		goto au
	}
	b8 = m.G1
	Fn10900(m, b8+6028, c, b8+926)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[193])))
	if gp == 0 {
		goto f
	}
	bx = gp
au:
	kv = m.G1
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[193]))) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gq {
		goto f
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gr
	if gr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
f:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[193])))
	if kB != 0 {
		goto av
	}
	gs = -1
aw:
	b9 = gs
	goto u
aq:
	gv = m.G1
	gw = m.G6
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetString(m, gx, gv+87253)
	a = m.M
	b9 = -1
	goto u
as:
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
ax:
	ce = m.G1
	cf = m.Env.PyImport_AddModuleRef(m, ce+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[195]))) = cf
	if cf == 0 {
		c = 1
		d = by
		goto a
	}
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[196]))) = ch
	if ch == 0 {
		c = 1
		d = by
		goto a
	}
	ci = 0
	bz = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[193])))
	gz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[195])))
	gA = m.Env.PyObject_SetAttrString(m, gy, bz+76223, gz)
	a = m.M
	if !(ci <= gA) {
		c = 1
		d = ci
		goto a
	}
	gB = m.G7
	bA = *(*int32)(unsafe.Add(a, uint32(gB)))
	if bA&-65536 == 51314688 {
		goto ay
	}
	cj = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(bA) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(bA)>>(uint(cj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bB + 6033
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bB + 49329
	ck = e + 48
	gC = m.Env.PyOS_snprintf(m, ck, int32(200), bB+66380, e+cj)
	a = m.M
	cl = 1
	bC = 0
	gD = m.Env.PyErr_WarnEx(m, bC, ck, cl)
	a = m.M
	if gD < bC {
		c = cl
		d = bC
		goto a
	}
ay:
	cm = 0
	gE = m.G1
	cn = m.Env.PyTuple_New(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[197]))) = cn
	if cn == 0 {
		c = 1
		d = cm
		goto a
	}
	co = 0
	cp = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, cp+95378, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[198]))) = cq
	if cq == 0 {
		c = 1
		d = co
		goto a
	}
	cr = 0
	cs = m.G1
	ct = m.Env.PyUnicode_FromStringAndSize(m, cs+95378, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[199]))) = ct
	if ct == 0 {
		c = 1
		d = cr
		goto a
	}
	bD = 0
	n = m.Env.PyBytes_FromStringAndSize(m, bD, int32(2331))
	a = m.M
	if n == bD {
		c = 1
		d = bD
		goto a
	}
	aF = n + 16
	cu = 0
	cv = cu
	bE = cu
az:
	gF = m.G1
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF+603952+bE))))
	am = cv
	a4 = gG | 65280
	T = bE + 1
aA:
	if a4&1 == 0 {
		goto aB
	}
	gH = m.G1
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH+603952+T))))
	*(*uint8)(unsafe.Add(a, uint32(aF+am))) = uint8(gI)
	cw = 1
	a6 = am + cw
	a7 = T + cw
aC:
	if 2331 <= uint32(a6) {
		goto aD
	}
	if a4&512 == 0 {
		cv = a6
		bE = a7
		goto az
	}
	am = a6
	a4 = int32(uint32(a4) >> 1)
	T = a7
	goto aA
aD:
	if a7 != 1520 {
		goto aE
	}
	bJ = 0
	a8 = bJ
	bK = bJ
	bL = bJ
aF:
	gM = m.G1
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM+603472+a8))))
	cA = gN & 127
	cB = 0
	a9 = m.Env.PyUnicode_DecodeUTF8(m, aF+bK, cA, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a9
	if a9 == cB {
		ba = a9
		goto v
	}
	if uint32(bL) < 22 {
		ba = a9
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ba = gO
v:
	if ba != 0 {
		goto aG
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	c = 1
	d = 0
	goto a
aB:
	cx = T + 2
	gJ = m.G1
	cy = gJ + 603952 + T
	cz = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	bF = cz & 255
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(cy+1))))
	if cz <= -1 {
		goto aH
	}
	bG = cx
	a5 = aG
	bH = bF
x:
	bI = a5 + 3
	if bI == 0 {
		goto aI
	}
	base.MemoryCopy(m, aF+am, aF+(am-(bH+a5))+-3, bI)
aI:
	a6 = bI + am
	a7 = bG
	goto aC
aH:
	if !(base.I32_extend8_s(aG) < 0) {
		bG = cx
		a5 = aG & 31
		bH = aG<<2&384 + bF
		goto x
	}
	gK = m.G1
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK+603952+T+2))))
	bG = T + 3
	a5 = gL
	bH = aG<<7&16256 + bF
	goto x
aE:
	kp = m.G1
	kq = m.G6
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	m.Env.PyErr_SetString(m, kr, kp+64509)
	a = m.M
	b6 = 1
	b7 = 0
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gl {
		c = b6
		d = b7
		goto a
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	if gm != 0 {
		c = b6
		d = b7
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = b6
	d = b7
	goto a
aJ:
	gQ = m.G1
	bb = aF + cF
	cH = m.Env.PyBytes_FromStringAndSize(m, bb, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[200]))) = cH
	if cH == 0 {
		goto k
	}
	gR = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, bb+19, int32(409))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[201]))) = cI
	if cI == 0 {
		goto k
	}
	gS = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, bb+428, int32(154))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[202]))) = cJ
	if cJ == 0 {
		goto k
	}
	gT = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, bb+582, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[203]))) = cK
	if cK == 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bM = 120
aK:
	I = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU+929940+bM)))
	gW = m.Env.PyObject_Hash(m, gV)
	a = m.M
	if gW == -1 {
		goto aL
	}
	cN = bM + 4
	if cN == 616 {
		goto aM
	}
	bM = cN
	goto aK
aG:
	gP = m.G1
	cE = 120
	*(*int32)(unsafe.Add(a, uint32(gP+929940+a8+cE))) = ba
	cF = bK + cA
	cG = bL + 1
	if cG != cE {
		a8 = a8 + 4
		bK = cF
		bL = cG
		goto aF
	}
	goto aJ
k:
	b4 = 1
	b5 = 0
	gj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gj {
		c = b4
		d = b5
		goto a
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gk
	if gk != 0 {
		c = b4
		d = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = b4
	d = b5
	goto a
aM:
	J = 1
	gX = m.G1
	cO = m.Env.PyLong_FromLong(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[204]))) = cO
	if cO == 0 {
		c = J
		d = I
		goto a
	}
	gY = m.G1
	cP = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[205]))) = cP
	if cP == 0 {
		c = J
		d = I
		goto a
	}
	gZ = m.G1
	cQ = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[206]))) = cQ
	if cQ == 0 {
		c = J
		d = I
		goto a
	}
	g0 = m.G1
	cR = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[207]))) = cR
	if cR == 0 {
		c = J
		d = I
		goto a
	}
	g1 = m.G1
	cS = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[208]))) = cS
	if cS == 0 {
		c = J
		d = I
		goto a
	}
	g2 = m.G1
	cT = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[209]))) = cT
	if cT == 0 {
		c = J
		d = I
		goto a
	}
	g3 = m.G1
	cU = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[210]))) = cU
	if cU == 0 {
		c = J
		d = I
		goto a
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 != 0 {
		goto b
	}
	g5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = g5
	cV = 1
	aH = m.Env.PyTuple_Pack(m, cV, e)
	a = m.M
	if aH == 0 {
		goto aN
	}
	cW = m.G1
	cX = Fn10882(m, 0, cW+798592, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[211]))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cY {
		c0 = cX
		goto aO
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cZ
	if cZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[211])))
	c0 = g7
aO:
	if c0 != 0 {
		goto z
	}
aN:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto z
	}
	c = 1
	d = cV
	goto a
aL:
	c = 1
	d = I
	goto a
b:
	gi = 1
	c = gi
	d = gi
	goto a
z:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		goto b
	}
	bN = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[211])))
	c1 = Fn10882(m, ha, bN+798680, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[212]))) = c1
	if c1 != 0 {
		goto aQ
	}
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb != 0 {
		goto b
	}
aQ:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[213])))
	if hd == 0 {
		goto aR
	}
	bO = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[193])))
	hf = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[214])))
	hg = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[215])))
	hh = m.Env.PyObject_SetAttr(m, he, hf, hg)
	a = m.M
	if hh < 0 {
		goto b
	}
aR:
	bP = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bP == 0 {
		goto b
	}
	hi = m.G1
	hj = m.Env.PyDict_GetItemString(m, bP, hi+6033)
	a = m.M
	if hj != 0 {
		goto aS
	}
	c2 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[193])))
	hl = m.Env.PyDict_SetItemString(m, bP, c2+6033, hk)
	a = m.M
	if hl < 0 {
		goto b
	}
aS:
	hm = Fn10883(m)
	a = m.M
	if hm < 0 {
		goto b
	}
	hn = Fn10884(m)
	a = m.M
	if hn < 0 {
		goto b
	}
	ho = Fn10885(m)
	a = m.M
	if ho < 0 {
		goto b
	}
	hp = Fn10886(m)
	a = m.M
	if hp < 0 {
		goto b
	}
	hq = Fn10887(m)
	a = m.M
	if hq < 0 {
		goto b
	}
	hr = Fn10888(m)
	a = m.M
	if hr < 0 {
		goto b
	}
	an = 1
	bQ = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[216])))
	ao = Fn10889(m, ht, bQ, bQ)
	a = m.M
	if ao == 0 {
		c = 4
		d = an
		goto a
	}
	c3 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[194])))
	hv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[216])))
	hw = m.Env.PyDict_SetItem(m, hu, hv, ao)
	a = m.M
	if 0 <= hw {
		goto aT
	}
	aC = 4
	aD = ao
	aE = bQ
j:
	b3 = 0
	fX = aC
	fY = aD
	fZ = b3
	f0 = b3
	f1 = aE
	f2 = b3
aU:
	f3 = 0
	w = fX
	o = fY
	x = fZ
	y = f3
	z = f0
	A = f1
	B = f2
	C = f3
c:
	f4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f4 {
		goto A
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f5
	if f5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if y == 0 {
		aS = w
		aT = x
		aU = z
		aV = A
		aW = B
		aX = C
		goto l
	}
	p = w
	q = x
	r = y
	s = z
	t = A
	u = B
	v = C
d:
	f6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f6 {
		aS = p
		aT = q
		aU = s
		aV = t
		aW = u
		aX = v
		goto l
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f7
	if f7 != 0 {
		aS = p
		aT = q
		aU = s
		aV = t
		aW = u
		aX = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aS = p
	aT = q
	aU = s
	aV = t
	aW = u
	aX = v
l:
	if aX == 0 {
		aY = aS
		aZ = aT
		a0 = aU
		a1 = aV
		a2 = aW
		goto m
	}
	bm = aS
	bn = aT
	bo = aU
	bp = aV
	bq = aW
	br = aX
aV:
	f8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f8 {
		aY = bm
		aZ = bn
		a0 = bo
		a1 = bp
		a2 = bq
		goto m
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f9
	if f9 != 0 {
		aY = bm
		aZ = bn
		a0 = bo
		a1 = bp
		a2 = bq
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aY = bm
	aZ = bn
	a0 = bo
	a1 = bp
	a2 = bq
m:
	if a2 == 0 {
		ai = aY
		aj = aZ
		ak = a0
		al = a1
		goto n
	}
	bs = aY
	bt = aZ
	bu = a0
	bv = a1
	bw = a2
aW:
	ga = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ga {
		ai = bs
		aj = bt
		ak = bu
		al = bv
		goto n
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gb
	if gb != 0 {
		ai = bs
		aj = bt
		ak = bu
		al = bv
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ai = bs
	aj = bt
	ak = bu
	al = bv
n:
	if ak == 0 {
		goto o
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gc {
		goto o
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gd
	if gd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	if aj == 0 {
		goto p
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ge {
		goto p
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gf
	if gf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	if al == 0 {
		c = ai
		d = an
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gg {
		c = ai
		d = an
		goto a
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gh
	if gh != 0 {
		c = ai
		d = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	c = ai
	d = an
	goto a
aT:
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c5
	if c5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	bc = 0
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[217])))
	ap = Fn10889(m, hy, bc, bc)
	a = m.M
	if ap == 0 {
		c = 5
		d = an
		goto a
	}
	c6 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[194])))
	hA = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[217])))
	hB = m.Env.PyDict_SetItem(m, hz, hA, ap)
	a = m.M
	if !(0 <= hB) {
		aC = 5
		aD = ap
		aE = bc
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
C:
	c9 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[219])))
	U = Fn10889(m, hD, e+48, 1)
	a = m.M
	if U == 0 {
		c = 7
		d = 1
		goto a
	}
	da = 7
	hE = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[218])))
	aq = Fn10890(m, U, db)
	a = m.M
	if aq == 0 {
		aC = da
		aD = U
		aE = bc
		goto j
	}
	dc = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[194])))
	hH = m.Env.PyDict_SetItem(m, hG, db, aq)
	a = m.M
	if hH < dc {
		ae = da
		af = U
		ag = aq
		ah = dc
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dd {
		goto D
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = de
	if de != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
D:
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto E
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dg
	if dg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	dh = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[221])))
	V = Fn10889(m, hJ, e+48, 1)
	a = m.M
	if V != 0 {
		goto aX
	}
	c = 8
	d = 1
	goto a
i:
	aC = aA
	aD = aB
	aE = 0
	goto j
h:
	bl = 0
	w = ae
	o = af
	x = bl
	y = ag
	z = bl
	A = ah
	B = bl
	C = bl
	goto c
aX:
	di = 8
	hK = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[220])))
	ar = Fn10890(m, V, dj)
	a = m.M
	if ar == 0 {
		aA = di
		aB = V
		goto i
	}
	dk = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[194])))
	hN = m.Env.PyDict_SetItem(m, hM, dj, ar)
	a = m.M
	if hN < dk {
		ae = di
		af = V
		ag = ar
		ah = dk
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dl {
		goto F
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dm
	if dm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
F:
	dn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	dp = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[223])))
	W = Fn10889(m, hP, e+48, 1)
	a = m.M
	if W == 0 {
		c = 9
		d = 1
		goto a
	}
	dq = 9
	hQ = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[222])))
	as = Fn10890(m, W, dr)
	a = m.M
	if as == 0 {
		aA = dq
		aB = W
		goto i
	}
	ds = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[194])))
	hT = m.Env.PyDict_SetItem(m, hS, dr, as)
	a = m.M
	if hT < ds {
		ae = dq
		af = W
		ag = as
		ah = ds
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto H
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
H:
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		goto I
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dw
	if dw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	dx = m.G1
	kC = *(*int64)(unsafe.Add(a, uint32(dx)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = kC
	hU = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[225])))
	D = Fn10889(m, hU, e+48, 2)
	a = m.M
	if D == 0 {
		c = 10
		d = 1
		goto a
	}
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[226])))
	bd = 10
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[224])))
	at = Fn10890(m, D, dA)
	a = m.M
	if at == 0 {
		aA = bd
		aB = D
		goto i
	}
	dB = 0
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[194])))
	hX = m.Env.PyDict_SetItem(m, hW, dA, at)
	a = m.M
	if hX < dB {
		ae = bd
		af = D
		ag = at
		ah = dB
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dC {
		goto J
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dD
	if dD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	au = Fn10890(m, D, dz)
	a = m.M
	if au == 0 {
		aA = bd
		aB = D
		goto i
	}
	dE = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[194])))
	h0 = m.Env.PyDict_SetItem(m, hZ, dz, au)
	a = m.M
	if h0 < dE {
		ae = bd
		af = D
		ag = au
		ah = dE
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dF {
		goto K
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dG
	if dG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto L
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dI
	if dI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	dJ = m.G1
	kD = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = base.I64_rotl(kD, int64(32))
	h1 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[228])))
	E = Fn10889(m, h1, e+48, 2)
	a = m.M
	if E == 0 {
		c = 11
		d = 1
		goto a
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[227])))
	be = 11
	dM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[229])))
	av = Fn10890(m, E, dM)
	a = m.M
	if av == 0 {
		aA = be
		aB = E
		goto i
	}
	dN = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[194])))
	h4 = m.Env.PyDict_SetItem(m, h3, dM, av)
	a = m.M
	if h4 < dN {
		ae = be
		af = E
		ag = av
		ah = dN
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
M:
	aw = Fn10890(m, E, dL)
	a = m.M
	if aw == 0 {
		aA = be
		aB = E
		goto i
	}
	dQ = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[194])))
	h7 = m.Env.PyDict_SetItem(m, h6, dL, aw)
	a = m.M
	if h7 < dQ {
		ae = be
		af = E
		ag = aw
		ah = dQ
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dR {
		goto N
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dS
	if dS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto O
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dU
	if dU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[216])))
	K = Fn10891(m, h9)
	a = m.M
	if K == 0 {
		goto P
	}
	ia = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[230])))
	ib = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dW == 0 {
		goto aY
	}
	ic = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, K, dV)
	a = m.M
	X = ic
aZ:
	if X != 0 {
		goto a0
	}
	fN = 16
	fO = 0
	fP = K
a1:
	b0 = 0
	bm = fN
	bn = b0
	bo = b0
	bp = fO
	bq = b0
	br = fP
	goto aV
P:
	c = 16
	d = 1
	goto a
aY:
	id = m.Env.PyObject_GetAttr(m, K, dV)
	a = m.M
	X = id
	goto aZ
Q:
	b2 = 0
	bs = fV
	bt = b2
	bu = b2
	bv = b2
	bw = fW
	goto aW
e:
	fU = 0
	p = G
	q = fU
	r = b
	s = H
	t = fU
	u = g
	v = f
	goto d
q:
	G = b1
	H = 0
	goto e
g:
	fT = 0
	w = Q
	o = R
	x = fT
	y = b
	z = fT
	A = S
	B = g
	C = f
	goto c
R:
	fS = 0
	w = aL
	o = j
	x = eX
	y = b
	z = fS
	A = fS
	B = g
	C = f
	goto c
a2:
	fQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fQ {
		goto f
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fR
	if fR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
a0:
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dX {
		goto S
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dY
	if dY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[214])))
	aI = Fn10891(m, ig)
	a = m.M
	if aI == 0 {
		fV = 16
		fW = X
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aI
	ax = Fn10892(m, X, e+52, -2147483647)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dZ {
		goto T
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0
	if d0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d1 {
		goto U
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d2
	if d2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	if ax == 0 {
		goto P
	}
	bR = 0
	d3 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[194])))
	ii = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[231])))
	ij = m.Env.PyDict_SetItem(m, ih, ii, ax)
	a = m.M
	if !(bR <= ij) {
		aC = 16
		aD = ax
		aE = bR
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d4 {
		goto V
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d5
	if d5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
V:
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[222])))
	L = Fn10891(m, il)
	a = m.M
	if L == 0 {
		c = 19
		d = 1
		goto a
	}
	im = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[232])))
	in = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if d7 == 0 {
		goto a3
	}
	io = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, L, d6)
	a = m.M
	Y = io
a4:
	if Y != 0 {
		goto a5
	}
	aC = 19
	aD = L
	aE = bR
	goto j
a3:
	ip = m.Env.PyObject_GetAttr(m, L, d6)
	a = m.M
	Y = ip
	goto a4
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto W
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Y
	i = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if i == 0 {
		fV = 19
		fW = Y
		goto Q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ea {
		goto X
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eb
	if eb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ec + 1
a6:
	bf = 19
	f = Fn10893(m, i)
	a = m.M
	if f == 0 {
		bS = 0
		fX = bf
		fY = i
		fZ = bS
		f0 = bS
		f1 = bS
		f2 = i
		goto aU
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto Y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	ef = 0
	g = Fn10894(m, f)
	a = m.M
	if g == 0 {
		bg = 0
		w = bf
		o = i
		x = bg
		y = bg
		z = bg
		A = ef
		B = bg
		C = f
		goto c
	}
	bT = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[233])))
	iq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[234])))
	ir = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[235])))
	b = Fn10895(m, g, f, eg, eg, iq, ir)
	a = m.M
	if b == 0 {
		bU = 0
		w = bf
		o = i
		x = bU
		y = bU
		z = bU
		A = ef
		B = g
		C = f
		goto c
	}
	if f == i {
		goto a7
	}
	eh = 0
	is = m.G1
	it = m.Env.PyDict_SetItemString(m, b, is+76538, i)
	a = m.M
	if it < eh {
		Q = bf
		R = i
		S = eh
		goto g
	}
a7:
	ei = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ei {
		goto Z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ej
	if ej != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iv = m.G9
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[236])))
	em = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[237])))
	if iu != iv {
		goto a8
	}
	iw = m.Env.PyDict_SetItem(m, b, em, el)
	a = m.M
	en = iw
a9:
	eo = 0
	if eo <= en {
		goto ba
	}
	G = 22
	H = eo
	goto e
a8:
	ix = m.Env.PyObject_SetItem(m, b, em, el)
	a = m.M
	en = ix
	goto a9
ba:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iz = m.G9
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[238])))
	er = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[239])))
	if iy != iz {
		goto bb
	}
	iA = m.Env.PyDict_SetItem(m, b, er, eq)
	a = m.M
	es = iA
bc:
	et = 0
	if et <= es {
		goto bd
	}
	G = 23
	H = et
	goto e
bb:
	iB = m.Env.PyObject_SetItem(m, b, er, eq)
	a = m.M
	es = iB
	goto bc
bd:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iD = m.G9
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[240])))
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[241])))
	if iC != iD {
		goto be
	}
	iE = m.Env.PyDict_SetItem(m, b, ew, ev)
	a = m.M
	ex = iE
bf:
	aJ = 0
	if aJ <= ex {
		goto bg
	}
	G = 24
	H = aJ
	goto e
be:
	iF = m.Env.PyObject_SetItem(m, b, ew, ev)
	a = m.M
	ex = iF
	goto bf
bg:
	bh = 27
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[217])))
	N = Fn10891(m, iH)
	a = m.M
	if N == 0 {
		G = bh
		H = aJ
		goto e
	}
	iI = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[242])))
	iJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if ez == 0 {
		goto bh
	}
	iK = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, N, ey)
	a = m.M
	Z = iK
bi:
	if Z != 0 {
		goto bj
	}
	p = bh
	q = N
	r = b
	s = aJ
	t = 0
	u = g
	v = f
	goto d
bh:
	iL = m.Env.PyObject_GetAttr(m, N, ey)
	a = m.M
	Z = iL
	goto bi
bj:
	eA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[241])))
	eC = m.Env.PyObject_GetItem(m, b, iN)
	a = m.M
	if eC != 0 {
		aK = eC
		goto ab
	}
	iO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[241])))
	eD = Fn10891(m, iP)
	a = m.M
	if eD != 0 {
		aK = eD
		goto ab
	}
	p = bh
	q = 0
	r = b
	s = aJ
	t = Z
	u = g
	v = f
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aK
	aa = Fn10892(m, Z, e+52, -2147483647)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eE {
		goto ac
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eF
	if eF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ac:
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eG {
		goto ad
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eH
	if eH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	if aa == 0 {
		b1 = bh
		goto q
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iR = m.G9
	iS = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[243])))
	if iQ != iR {
		goto bk
	}
	iT = m.Env.PyDict_SetItem(m, b, eI, aa)
	a = m.M
	eJ = iT
bl:
	eK = 0
	if eK <= eJ {
		goto bm
	}
	Q = 27
	R = aa
	S = eK
	goto g
bk:
	iU = m.Env.PyObject_SetItem(m, b, eI, aa)
	a = m.M
	eJ = iU
	goto bl
bm:
	eL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eL {
		goto ae
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM
	if eM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ae:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = m.G9
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[210])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[244])))
	if iV != iW {
		goto bn
	}
	iX = m.Env.PyDict_SetItem(m, b, eP, eO)
	a = m.M
	eQ = iX
bo:
	bV = 0
	if bV <= eQ {
		goto bp
	}
	G = 28
	H = bV
	goto e
bn:
	iY = m.Env.PyObject_SetItem(m, b, eP, eO)
	a = m.M
	eQ = iY
	goto bo
bp:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		G = 31
		H = bV
		goto e
	}
	eR = 0
	aL = 31
	eS = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[245])))
	i0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[246])))
	i1 = m.Env.PyDict_SetItem(m, j, iZ, i0)
	a = m.M
	if i1 < eR {
		Q = aL
		R = j
		S = eR
		goto g
	}
	eT = 0
	eU = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[247])))
	i3 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[248])))
	i4 = m.Env.PyDict_SetItem(m, j, i2, i3)
	a = m.M
	if i4 < eT {
		Q = aL
		R = j
		S = eT
		goto g
	}
	eV = 0
	eW = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[249])))
	i6 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[250])))
	i7 = m.Env.PyDict_SetItem(m, j, i5, i6)
	a = m.M
	if i7 < eV {
		Q = aL
		R = j
		S = eV
		goto g
	}
	eX = 0
	eY = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[251])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[220])))
	ja = m.Env.PyDict_SetItem(m, j, i8, i9)
	a = m.M
	if ja < eX {
		goto R
	}
	aM = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[252])))
	jc = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[234])))
	jd = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[194])))
	je = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[253])))
	k = Fn10896(m, aM+798544, jb, jc, jd, je)
	a = m.M
	if k == 0 {
		goto R
	}
	jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	bi = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[254])))
	eZ = m.Env.PyObject_CallObject(m, jh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = eZ
	if eZ == 0 {
		w = aL
		o = j
		x = 0
		y = b
		z = bi
		A = k
		B = g
		C = f
		goto c
	}
	e0 = 35
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[222])))
	O = Fn10891(m, jj)
	a = m.M
	if O == 0 {
		w = e0
		o = j
		x = 0
		y = b
		z = bi
		A = k
		B = g
		C = f
		goto c
	}
	jk = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[255])))
	jl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if e2 == 0 {
		goto bq
	}
	jm = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, O, e1)
	a = m.M
	bW = jm
br:
	if bW == 0 {
		w = e0
		o = j
		x = O
		y = b
		z = bi
		A = k
		B = g
		C = f
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e3 {
		goto af
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = j
	jo = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(jo)+8)) = bW
	jp = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = jp + 6006
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aN + 1
	if aN == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jr = m.G9
	js = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[256])))
	if jq != jr {
		goto bs
	}
	jt = m.Env.PyDict_SetItem(m, b, e5, k)
	a = m.M
	e6 = jt
bt:
	e7 = 0
	if e7 <= e6 {
		goto bu
	}
	p = 31
	q = 0
	r = b
	s = e7
	t = k
	u = g
	v = f
	goto d
bq:
	jn = m.Env.PyObject_GetAttr(m, O, e1)
	a = m.M
	bW = jn
	goto br
bs:
	ju = m.Env.PyObject_SetItem(m, b, e5, k)
	a = m.M
	e6 = ju
	goto bt
bu:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e8 {
		goto ag
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e9
	if e9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	ay = 99
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b1 = ay
		goto q
	}
	fa = 0
	fb = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[245])))
	jw = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[246])))
	jx = m.Env.PyDict_SetItem(m, h, jv, jw)
	a = m.M
	if !(fa <= jx) {
		p = ay
		q = 0
		r = b
		s = fa
		t = h
		u = g
		v = f
		goto d
	}
	fc = 0
	fd = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[247])))
	jz = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[248])))
	jA = m.Env.PyDict_SetItem(m, h, jy, jz)
	a = m.M
	if !(fc <= jA) {
		p = ay
		q = 0
		r = b
		s = fc
		t = h
		u = g
		v = f
		goto d
	}
	fe = 0
	ff = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[257])))
	jC = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[258])))
	jD = m.Env.PyDict_SetItem(m, h, jB, jC)
	a = m.M
	if !(fe <= jD) {
		p = ay
		q = 0
		r = b
		s = fe
		t = h
		u = g
		v = f
		goto d
	}
	bX = 0
	fg = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[251])))
	jF = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[259])))
	jG = m.Env.PyDict_SetItem(m, h, jE, jF)
	a = m.M
	if !(bX <= jG) {
		p = ay
		q = 0
		r = b
		s = bX
		t = h
		u = g
		v = f
		goto d
	}
	aO = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[260])))
	jI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[234])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[194])))
	jK = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[261])))
	l = Fn10896(m, aO+798560, jH, jI, jJ, jK)
	a = m.M
	if l == 0 {
		p = ay
		q = 0
		r = b
		s = bX
		t = h
		u = g
		v = f
		goto d
	}
	jL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	bj = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[254])))
	fh = m.Env.PyObject_CallObject(m, jN, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = fh
	fi = 99
	if fh == 0 {
		w = fi
		o = l
		x = bj
		y = b
		z = 0
		A = h
		B = g
		C = f
		goto c
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[222])))
	P = Fn10891(m, jP)
	a = m.M
	if P == 0 {
		w = 103
		o = l
		x = bj
		y = b
		z = 0
		A = h
		B = g
		C = f
		goto c
	}
	jQ = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[262])))
	jR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fk == 0 {
		goto bv
	}
	jS = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, P, fj)
	a = m.M
	bY = jS
bw:
	if bY != 0 {
		goto bx
	}
	w = 103
	o = l
	x = bj
	y = b
	z = P
	A = h
	B = g
	C = f
	goto c
bv:
	jT = m.Env.PyObject_GetAttr(m, P, fj)
	a = m.M
	bY = jT
	goto bw
bx:
	fl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fl {
		goto ah
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fm
	if fm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = h
	jU = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(jU)+8)) = bY
	jV = m.G2
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = jV + 6007
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jX = m.G9
	jY = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[263])))
	if jW != jX {
		goto by
	}
	jZ = m.Env.PyDict_SetItem(m, b, fn, l)
	a = m.M
	fo = jZ
bz:
	fp = 0
	if fo < fp {
		Q = fi
		R = l
		S = fp
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fq {
		goto ai
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fr
	if fr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	bk = 119
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		b1 = bk
		goto q
	}
	bZ = 0
	fs = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[251])))
	j2 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[264])))
	j3 = m.Env.PyDict_SetItem(m, F, j1, j2)
	a = m.M
	if bZ <= j3 {
		goto bA
	}
	p = bk
	q = F
	r = b
	s = bZ
	t = 0
	u = g
	v = f
	goto d
by:
	j0 = m.Env.PyObject_SetItem(m, b, fn, l)
	a = m.M
	fo = j0
	goto bz
bA:
	aQ = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[265])))
	j5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[234])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[194])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[266])))
	ab = Fn10896(m, aQ+798576, j4, j5, j6, j7)
	a = m.M
	if ab == 0 {
		p = bk
		q = F
		r = b
		s = bZ
		t = 0
		u = g
		v = f
		goto d
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = F
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aR + 1
	if aR == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ft
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ab
	ac = Fn10892(m, ka, e+52, -2147483647)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fu {
		goto aj
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fv
	if fv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	if ac == 0 {
		G = bk
		H = ft
		goto e
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kc = m.G9
	kd = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[268])))
	if kb != kc {
		goto bB
	}
	ke = m.Env.PyDict_SetItem(m, b, fw, ac)
	a = m.M
	fx = ke
bC:
	fy = 0
	if fy <= fx {
		goto bD
	}
	Q = 119
	R = ac
	S = fy
	goto g
bB:
	kf = m.Env.PyObject_SetItem(m, b, fw, ac)
	a = m.M
	fx = kf
	goto bC
bD:
	fz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fz {
		goto ak
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fA
	if fA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[233])))
	ad = Fn10899(m, g, kh, f, b)
	a = m.M
	if ad == 0 {
		G = 19
		H = 0
		goto e
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	fB = 0
	fC = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[194])))
	kk = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[233])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, ad)
	a = m.M
	if !(fB <= kl) {
		Q = 19
		R = ad
		S = fB
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fD {
		goto al
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fE
	if fE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	fF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fF {
		goto am
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	if fG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
am:
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fH {
		goto an
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fI
	if fI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	fJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fJ {
		goto ao
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fK
	if fK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		goto b
	}
	fL = 0
	fM = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[194])))
	kn = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[269])))
	ko = m.Env.PyDict_SetItem(m, km, kn, az)
	a = m.M
	if fL <= ko {
		goto a2
	}
	fN = 1
	fO = fL
	fP = az
	goto a1
at:
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw != 0 {
		goto f
	}
	kx = m.G1
	ky = m.G3
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	m.Env.PyErr_SetString(m, kz, kx+6028)
	a = m.M
	goto f
av:
	gs = 0
	goto aw
}
