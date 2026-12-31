//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p61"
	"unsafe"
)

func Fn1733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hv, b, bG, hw, a3, cM, bH, cN, bI, cO, bJ, cP, bK, cQ, bL, hx int32
	var hy, bM, cR, bN, cS, bO, cT, bP, cU, a4, hz, hA, hB, bQ, hC, hD int32
	var cV, cW, bR, cX, bS, hE, cY, cZ, bT, ak, al, hF, hG, hH, hI, c0 int32
	var c1, bU, bV, O, c, T, c2, P, bW, c3, c4, hJ, hK, am, c5, c6 int32
	var bX, hL, hM, hN, c7, c8, hO, hP, hQ, hR, c9, da, db, dc, aK, an int32
	var dd, hS, hT, de, df, dg, hU, dh, hV, di, hW, hX, d, dj, dk, dl int32
	var hY, hZ, dm, dn, do, a5, dp, h0, dq, bY, bZ, a6, A, U, q, h1 int32
	var h2, dr, h3, b0, ds, b1, dt, du, b2, b3, dv, dw, h4, h5, h6, dx int32
	var dy, dz, dA, dB, h7, dC, dD, dE, a7, b4, dF, k, dG, dH, h8, dI int32
	var h9, dJ, ia, ib, j, b5, V, b6, dK, ao, dL, ic, id, ie, r, dM int32
	var dN, dO, dP, ig, ih, dQ, dR, dS, ii, a8, b7, dT, t, dU, ij, dV int32
	var ik, il, dW, b8, im, in, io, ip, dX, b9, ap, dY, dZ, d0, d1, aL int32
	var iq, ca, ir, is, d2, d3, d4, u, v, w, x, y, d5, d6, d7, it int32
	var B, h, W, iu, cb, X, iv, d8, cc, d9, cd, ea, iw, C, aq, D int32
	var eb, ix, iy, ec, ed, ee, a9, ce, ef, iz, eg, cf, Y, ba, iA, iB int32
	var E, l, bb, Q, iC, iD, eh, iE, cg, ei, ch, ej, ci, ek, cj, el int32
	var em, en, iF, iG, iH, ck, eo, ep, eq, er, es, et, eu, ev, ew, e int32
	var bc, ex, ey, iI, ez, iJ, eA, iK, iL, s, iM, iN, iO, iP, eB, eC int32
	var eD, eE, eF, iQ, eG, iR, eH, iS, iT, Z, cl, ar, eI, eJ, eK, eL int32
	var eM, eN, iU, eO, iV, eP, iW, iX, aa, eQ, eR, eS, iY, bd, eT, eU int32
	var as, at, au, eV, eW, eX, aM, aN, iZ, be, cm, cn, aO, aP, aQ, eY int32
	var eZ, f, ab, bf, e0, e1, bg, e2, e3, R, co, e4, av, e5, aw, e6 int32
	var F, g, e7, i0, cp, i1, aR, e8, e9, i2, i3, i4, fa, G, i5, fb int32
	var i6, fc, i7, i8, H, fd, fe, ff, i9, fg, ja, fh, jb, jc, i, fi int32
	var fj, jd, je, jf, jg, fk, jh, fl, cq, fm, fn, cr, fo, ji, fp, cs int32
	var fq, jj, aS, fr, ct, cu, fs, jk, ft, cv, ax, jl, jm, jn, bh, cw int32
	var fu, cx, fv, jo, fw, cy, fx, jp, fy, aT, cz, jq, bi, fz, fA, jr int32
	var js, bj, fB, fC, fD, fE, fF, fG, bk, fH, ay, fI, jt, z, fJ, fK int32
	var ju, jv, jw, fL, jx, fM, jy, fN, jz, jA, ac, cA, cB, jB, ad, fO int32
	var jC, jD, aU, fP, fQ, fR, fS, fT, fU, jE, jF, S, fV, fW, fX, fY int32
	var az, cC, fZ, jG, jH, f0, jI, jJ, jK, jL, aV, jM, jN, aW, f1, f2 int32
	var f3, f4, aA, aB, cD, f5, f6, f7, f8, ae, af, ag, ah, bl, aX, bm int32
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, I, cE, jO, gi, gj, cF, gk int32
	var aY, gl, cG, gm, aZ, a0, gn, gp, gq, gr, bn, gs, gt, gu, gv, gw int32
	var gx, aC, bo, bp, jP, jQ, bq, gy, gz, gA, gB, gC, gD, br, cH, cI int32
	var aD, aE, aF, gE, bs, gF, gG, gH, gI, cJ, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, cK, cL, ai, aj, bt, J, n, o, p, K, L int32
	var N, bu, gU, gV, bv, gW, gX, gY, gZ, bw, g0, g1, g2, g3, g4, g5 int32
	var g6, aG, aH, aI, aJ, g7, g8, g9, ha, hb, hc, bx, hd, he, by, hf int32
	var hg, bz, hh, hi, bA, hj, hk, a1, bB, jR, jS, jT, bC, hl, hm, bD int32
	var hn, ho, bE, hp, hq, bF, hr, hs, ht, a2 int32
	var hu, jU, jV int64
	_, _, _, _, _, _ = hB, js, jw, jL, jQ, jT
	hv = m.G0
	b = hv - 176
	m.G0 = b
	hu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hu
	bG = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hw
	jU = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jV
	if l3 == 0 {
		goto an
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto k
	}
	if a3 == 0 {
		goto an
	}
	cM = l1 + l2<<2
	switch l2 {
	case 0:
		goto bf
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 12837
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 29060
	hz = m.G16
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, a4+106516, b+32)
	a = m.M
l:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bD == 0 {
		goto r
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hn {
		goto r
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ho
	if ho != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
r:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bE == 0 {
		goto s
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hp {
		goto s
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hq
	if hq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
s:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bF == 0 {
		goto t
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hr {
		goto t
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hs
	if hs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
t:
	ht = m.G1
	Fn1659(m, ht+12816, 98, ht+2352)
	a = m.M
	a2 = 0
m:
	m.G0 = b + 176
	return a2
k:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto l
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hl {
		goto l
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hm
	if hm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB + 12837
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB + 29060
	jR = m.G16
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_Format(m, jS, bB+106516, b+64)
	a = m.M
	goto k
bi:
	a1 = al + 2
	goto e
bj:
	a1 = al + 3
	goto e
n:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c = *(*int32)(unsafe.Add(a, uint32(b)+140))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
bk:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	bW = 99
	if P == 0 {
		ai = T
		aj = bW
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < c3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = c3 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bV
	c4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c4 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bU
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[3])))
	am = m.Env.PyUnicode_Join(m, hK, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = am
	if am == 0 {
		ai = T
		aj = bW
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c5 {
		goto ar
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c6
	if c6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[4])))
	hN = m.Env.PyObject_SetItem(m, O, hM, am)
	a = m.M
	if hN < bX {
		ai = bX
		aj = bW
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto as
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	hO = m.G26
	if c == hO {
		goto at
	}
	hP = m.G14
	if c == hP {
		goto at
	}
	hQ = m.G5
	if c != hQ {
		goto bn
	}
at:
	hR = m.G26
	db = base.B2i32(c == hR)
bo:
	if db != 0 {
		goto bp
	}
	dc = 0
	as = dc
	at = dc
	au = c
o:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if eW <= 1073741823 {
		goto bq
	}
	aG = as
	aH = eV
	aI = at
	aJ = au
au:
	if aI == 0 {
		goto u
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g7 {
		goto u
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g8
	if g8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	if aG == 0 {
		goto v
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g9 {
		goto v
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ha
	if ha != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	if aJ == 0 {
		goto w
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hb {
		goto w
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hc
	if hc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
w:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bx == 0 {
		goto x
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hd {
		goto x
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = he
	if he != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
x:
	by = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if by == 0 {
		goto y
	}
	hf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hf {
		goto y
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hg
	if hg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
y:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bz == 0 {
		goto z
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hh {
		goto z
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hi
	if hi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
z:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bA == 0 {
		a2 = aH
		goto m
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hj {
		a2 = aH
		goto m
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hk
	if hk != 0 {
		a2 = aH
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	a2 = aH
	goto m
av:
	cV = 0
	cW = (cV - l2) & 3
	if cW == cV {
		bT = l2
		goto br
	}
	bR = b + 128 + l2<<2
	cX = cW
	bS = l2
bs:
	hE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if hE == 0 {
		a1 = bS
		goto e
	}
	cY = bS + 1
	cZ = cX + -1
	if cZ != 0 {
		bR = bR + 4
		cX = cZ
		bS = cY
		goto bs
	}
	bT = cY
br:
	if uint32(l2+-1) < 3 {
		goto n
	}
	ak = b + 128 + bT<<2
	al = bT
bt:
	hF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if hF == 0 {
		a1 = al
		goto e
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if hG != 0 {
		goto bu
	}
	a1 = al + 1
	goto e
bf:
	bQ = 0
	hC = m.G1
	hD = Fn1705(m, l3, cM, b+96, bQ, b+128, l2, a3, hC+12837, bQ)
	a = m.M
	if hD < bQ {
		goto k
	}
	goto av
an:
	if l2 != 4 {
		goto bh
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cR + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cS {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cS + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cT {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cT + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cU {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cU + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bP
	goto n
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cQ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cQ + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = 0
	hx = m.G1
	hy = Fn1705(m, l3, cM, b+96, bL, b+128, l2, a3, hx+12837, bL)
	a = m.M
	if hy < bL {
		goto k
	}
	if 3 < uint32(l2) {
		goto n
	}
	goto av
ap:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cP + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	goto ao
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cO {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cO + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bI
	goto ap
bg:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cN {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cN + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	goto aq
bu:
	hH = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if hH == 0 {
		goto bi
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if hI == 0 {
		goto bj
	}
	c0 = 4
	c1 = al + c0
	if c1 != c0 {
		ak = ak + 16
		al = c1
		goto bt
	}
	goto n
a:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bu == 0 {
		goto A
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gU {
		goto A
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gV
	if gV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
A:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bv == 0 {
		goto B
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gW {
		goto B
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gX
	if gX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
B:
	if o == 0 {
		goto C
	}
	gY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gY {
		goto C
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gZ
	if gZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bw == 0 {
		goto D
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g0 {
		goto D
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g1
	if g1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g2 {
		goto E
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g3
	if g3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if n == 0 {
		goto F
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g4 {
		goto F
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = g5
	if g5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	g6 = m.G1
	Fn1659(m, g6+12816, N, g6+2352)
	a = m.M
	aG = J
	aH = 0
	aI = K
	aJ = L
	goto au
b:
	bt = 0
	J = bt
	n = ai
	o = bt
	p = bt
	K = bt
	L = c
	N = aj
	goto a
bn:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c9 <= da {
		db = da
		goto bo
	}
	ai = c9
	aj = 100
	goto b
G:
	cL = 0
	J = cL
	n = dj
	o = cL
	p = cL
	K = d
	L = c
	N = cK
	goto a
aw:
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	J = gM
	n = gN
	o = gO
	p = gP
	K = gQ
	L = gR
	N = gS
	goto a
d:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bf == 0 {
		goto H
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e0 {
		goto H
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
H:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bg == 0 {
		goto I
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e2 {
		goto I
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e3
	if e3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
I:
	R = *(*int32)(unsafe.Add(a, uint32(W)+88))
	co = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = R
	if R != 0 {
		goto bD
	}
	e4 = 0
	F = e4
	g = e4
J:
	e7 = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[5])))
	cp = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[6])))
	i1 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, i0, cp, i1)
	a = m.M
	if aR == 0 {
		goto bE
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e8 {
		G = aR
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = e8 + 1
	G = aR
ax:
	i5 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[7])))
	i6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if fc == 0 {
		goto bF
	}
	i7 = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, G, fb)
	a = m.M
	H = i7
bG:
	fd = 110
	if H == 0 {
		cH = G
		cI = fd
		goto K
	}
	fe = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fe {
		goto ay
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ff
	if ff != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	i9 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[8])))
	ja = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if fh == 0 {
		goto bH
	}
	jb = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, H, fg)
	a = m.M
	i = jb
bI:
	if i != 0 {
		goto bJ
	}
	aD = 0
	aE = H
	aF = fd
az:
	gE = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = aq
	if bs == 0 {
		goto L
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gF {
		goto L
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gG
	if gG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
L:
	if D == 0 {
		goto M
	}
	gH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gH {
		goto M
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gI
	if gI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	cJ = 0
	if C == cJ {
		J = f
		n = aD
		o = aE
		p = cJ
		K = B
		L = h
		N = aF
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gJ {
		J = f
		n = aD
		o = aE
		p = cJ
		K = B
		L = h
		N = aF
		goto a
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gK
	gL = 0
	if gK != 0 {
		J = f
		n = aD
		o = aE
		p = gL
		K = B
		L = h
		N = aF
		goto a
	}
	gM = f
	gN = aD
	gO = aE
	gP = gL
	gQ = B
	gR = h
	gS = aF
	gT = C
	goto aw
aA:
	if aP == 0 {
		f = aO
		ab = aQ
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		f = aO
		ab = aQ
		goto d
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		f = aO
		ab = aQ
		goto d
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	f = aO
	ab = aQ
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	aO = e
	aP = be
	aQ = cm
	goto aA
f:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aO = aM
	aP = iZ
	aQ = aN
	goto aA
bp:
	aK = 0
	an = Fn1718(m, c, aK, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	dd = 101
	if an == aK {
		ai = aK
		aj = dd
		goto b
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[9])))
	de = m.Env.PyObject_HasAttrWithError(m, an, hT)
	a = m.M
	if de == -1 {
		ai = aK
		aj = dd
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < df {
		goto aB
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dg
	if dg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aB:
	if de != 0 {
		B = 0
		h = c
		goto aC
	}
	hU = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[10])))
	hV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if di == 0 {
		goto bK
	}
	hW = m.T0[di].(func(*base.Module, int32, int32) int32)(m, O, dh)
	a = m.M
	d = hW
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	if d != 0 {
		goto bM
	}
	ai = 0
	aj = 102
	goto b
aC:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(W)+92))
	cb = iu
bN:
	X = *(*int32)(unsafe.Add(a, uint32(cb)))
	if X == 0 {
		goto bO
	}
	iv = m.G5
	if X != iv {
		goto bP
	}
bO:
	d8 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if d8 != 0 {
		cb = d8
		goto bN
	}
	cc = 0
	C = cc
	aq = cc
	D = cc
bQ:
	eb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ix = m.G11
	if eb == ix {
		goto bR
	}
	iy = m.G13
	if eb != iy {
		goto bS
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	ec = 0
	ed = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ed {
		cf = ec
		Y = h
		ba = ec
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ed + 1
	ee = 0
	cf = ee
	Y = h
	ba = ee
aD:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	E = cf
	l = 0
	bb = iB
	Q = iA
O:
	if ba != 0 {
		goto bT
	}
	iC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iD = m.G11
	eh = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if iC != iD {
		goto bU
	}
	if eh <= E {
		goto aE
	}
	iE = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(iE+E<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ei < 1073741824 {
		ci = cg
		ek = ei
		goto aF
	}
	cj = cg
aG:
	e = cj
	bc = E + 1
bV:
	if l == 0 {
		goto P
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ex {
		goto P
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ey
	if ey != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	iI = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[11])))
	iJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eA == 0 {
		goto bW
	}
	iK = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, e, ez)
	a = m.M
	s = iK
bX:
	if s == 0 {
		goto bY
	}
	iM = m.G26
	if s == iM {
		goto aH
	}
	iN = m.G14
	if s == iN {
		goto aH
	}
	iO = m.G5
	if s != iO {
		goto bZ
	}
aH:
	iP = m.G26
	eC = base.B2i32(s == iP)
b0:
	eD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eD {
		goto aI
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eE
	if eE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	if eC == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eF
	iQ = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[11])))
	iR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if eH == eF {
		goto b2
	}
	iS = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, e, eG)
	a = m.M
	Z = iS
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Z
	if Z != 0 {
		goto b4
	}
	f = e
	ab = 108
	goto d
bK:
	hX = m.Env.PyObject_GetAttr(m, O, dh)
	a = m.M
	d = hX
	goto bL
bM:
	dj = 0
	dk = m.Env.PyList_New(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	if dk == 0 {
		cK = 103
		goto G
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hY = m.G11
	if dl == hY {
		goto b5
	}
	hZ = m.G13
	if dl != hZ {
		goto b6
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	dm = 0
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		bY = c
		bZ = dm
		a6 = dm
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
	do = 0
	bY = c
	bZ = do
	a6 = do
aJ:
	A = bY
	U = bZ
	q = 0
b7:
	if a6 != 0 {
		goto b8
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h2 = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if h1 != h2 {
		goto b9
	}
	if dr <= U {
		goto p
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(h3+U<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(b0)))
	if ds < 1073741824 {
		du = ds
		b2 = b0
		goto aK
	}
	b3 = b0
aL:
	dF = U + 1
	k = b3
ca:
	if q == 0 {
		goto Q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto Q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	h8 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[12])))
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if dJ == 0 {
		goto cb
	}
	ia = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, d, dI)
	a = m.M
	j = ia
cc:
	b5 = 0
	V = 103
	if j != 0 {
		goto cd
	}
	b6 = 0
	u = b6
	v = b6
	w = b6
	x = V
	y = k
c:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if d5 <= 1073741823 {
		goto ce
	}
	J = 0
	n = u
	o = v
	p = w
	K = d
	L = c
	N = x
	goto a
b6:
	a5 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a5
	dp = 104
	if a5 == 0 {
		cK = dp
		goto G
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(h0)+112))
	if dq == 0 {
		cK = dp
		goto G
	}
	bY = a5
	bZ = -1
	a6 = dq
	goto aJ
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(b)+172))
	A = it
	U = dF
	q = k
	goto b7
cf:
	dE = 104
	a7 = 0
	if q != 0 {
		u = a7
		v = a7
		w = a7
		x = dE
		y = q
		goto c
	}
	b4 = 0
	J = b4
	n = b4
	o = a7
	p = b4
	K = d
	L = c
	N = dE
	goto a
p:
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dx {
		goto aN
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dy
	if dy != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	if q == dz {
		goto R
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dA {
		goto R
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	if dB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto aO
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	B = d
	h = h7
	goto aC
b8:
	dv = m.T0[a6].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if dv != 0 {
		dF = U
		k = dv
		goto ca
	}
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto p
	}
	h4 = m.G15
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = Fn1726(m, dw, h5)
	a = m.M
	if h6 == 0 {
		goto cf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
aK:
	*(*int32)(unsafe.Add(a, uint32(b2))) = du + 1
	b3 = b2
	goto aL
b9:
	if dr <= U {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A+U<<2+16)))
	dt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dt {
		b3 = b1
		goto aL
	}
	du = dt
	b2 = b1
	goto aK
cb:
	ib = m.Env.PyObject_GetAttr(m, d, dI)
	a = m.M
	j = ib
	goto cc
cd:
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dK + 1
cg:
	ao = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ao == 0 {
		u = 0
		v = j
		w = d
		x = V
		y = k
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dL + 1
ch:
	ic = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(ic))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	r = m.Env.PyObject_VectorcallMethod(m, ie, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dM {
		goto aP
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	if dN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto aQ
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dP
	if dP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aQ:
	if r == 0 {
		u = 0
		v = j
		w = b5
		x = V
		y = k
		goto c
	}
	ig = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ih = m.G13
	if ig != ih {
		goto ci
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if dQ <= 1073741823 {
		goto cj
	}
	t = r
S:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dU
	ij = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(ij)+64))
	if dV == dU {
		goto ck
	}
	ik = m.G1
	il = m.Env.Py_EnterRecursiveCall(m, ik+14034)
	a = m.M
	if il != 0 {
		goto T
	}
	dW = 0
	b8 = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, j, t, dW)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b8 == dW {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b8
	ap = b8
cm:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		goto aR
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		goto aS
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d1
	if d1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	iq = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if iq <= ca {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ca + 1
	ir = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(ir+ca<<2))) = ap
	goto aM
aT:
	if 1073741823 < b7 {
		t = a8
		goto S
	}
	dT = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dT
	if dT != 0 {
		t = a8
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	t = a8
	goto S
ci:
	dS = m.Env.PySequence_Tuple(m, r)
	a = m.M
	if dS != 0 {
		goto co
	}
	u = 0
	v = j
	w = b5
	x = V
	y = k
	goto c
cj:
	dR = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dR
	a8 = r
	b7 = dR
	goto aT
co:
	ii = *(*int32)(unsafe.Add(a, uint32(r)))
	a8 = dS
	b7 = ii
	goto aT
ck:
	b9 = m.Env.PyObject_Call(m, j, t, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	if b9 != 0 {
		ap = b9
		goto cm
	}
	u = t
	v = j
	w = 0
	x = V
	y = k
	goto c
T:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dX
	u = t
	v = j
	w = dX
	x = V
	y = k
	goto c
cl:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im != 0 {
		goto T
	}
	in = m.G1
	io = m.G24
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	m.Env.PyErr_SetString(m, ip, in+53068)
	a = m.M
	goto T
cn:
	is = m.Env.PyList_Append(m, aL, ap)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d2 {
		goto aU
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d3
	if d3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aU:
	if is == 0 {
		goto aM
	}
	d4 = 0
	u = d4
	v = d4
	w = b5
	x = V
	y = k
	goto c
ce:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	d7 = 0
	if d6 != 0 {
		J = d7
		n = u
		o = v
		p = w
		K = d
		L = c
		N = x
		goto a
	}
	gM = d7
	gN = u
	gO = v
	gP = w
	gQ = d
	gR = c
	gS = x
	gT = y
	goto aw
bP:
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = d9 + 1
cp:
	cd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ea {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ea + 1
cq:
	iw = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	C = iw
	aq = X
	D = cd
	goto bQ
bS:
	a9 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
	ce = 0
	ef = 106
	if a9 == ce {
		aM = ce
		aN = ef
		goto f
	}
	iz = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(iz)+112))
	if eg == 0 {
		aM = ce
		aN = ef
		goto f
	}
	cf = -1
	Y = a9
	ba = eg
	goto aD
U:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+168))
	eo = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eo {
		goto aV
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ep
	if ep != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aV:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eq
	if D == eq {
		goto V
	}
	er = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < er {
		goto V
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = es
	if es != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	if aq == 0 {
		goto W
	}
	et = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < et {
		goto W
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eu
	if eu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	if C == 0 {
		as = l
		at = B
		au = h
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ev {
		as = l
		at = B
		au = h
		goto o
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ew
	if ew != 0 {
		as = l
		at = B
		au = h
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	as = l
	at = B
	au = h
	goto o
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bb
	goto U
bT:
	el = m.T0[ba].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	if el != 0 {
		e = el
		bc = E
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = em
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == em {
		goto U
	}
	iF = m.G15
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = Fn1726(m, en, iG)
	a = m.M
	if iH != 0 {
		goto cr
	}
	aM = l
	aN = 106
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(ci))) = ek + 1
	cj = ci
	goto aG
bU:
	if eh <= E {
		goto aE
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y+16+E<<2)))
	ej = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ej {
		cj = ch
		goto aG
	}
	ci = ch
	ek = ej
	goto aF
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
bW:
	iL = m.Env.PyObject_GetAttr(m, e, ez)
	a = m.M
	s = iL
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	f = e
	ab = 107
	goto d
bZ:
	eB = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= eB {
		eC = eB
		goto b0
	}
	be = s
	cm = 107
	cn = Q
	goto N
b1:
	iU = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[9])))
	iV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eP == 0 {
		goto cs
	}
	iW = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, e, eO)
	a = m.M
	aa = iW
ct:
	eQ = 109
	if aa != 0 {
		goto cu
	}
	eR = 0
	be = eR
	cm = eQ
	cn = eR
	goto N
b2:
	iT = m.Env.PyObject_GetAttr(m, e, eG)
	a = m.M
	Z = iT
	goto b3
b4:
	cl = 0
	ar = Fn1718(m, Z, cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ar
	eI = 108
	if ar == cl {
		aM = e
		aN = eI
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eJ {
		goto aW
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eK
	if eK != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eL
	Fn1715(m, ar, eL)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eM {
		goto aX
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eN
	if eN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	aM = e
	aN = eI
	goto f
cs:
	iX = m.Env.PyObject_GetAttr(m, e, eO)
	a = m.M
	aa = iX
	goto ct
cu:
	eS = 0
	iY = m.Env.PyObject_SetItem(m, O, aa, e)
	a = m.M
	if !(eS <= iY) {
		be = eS
		cm = eQ
		cn = aa
		goto N
	}
	bd = 0
	eT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eT {
		E = bc
		l = e
		bb = bd
		Q = bd
		goto O
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eU
	if eU != 0 {
		E = bc
		l = e
		bb = 0
		Q = bd
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	E = bc
	l = e
	bb = 0
	Q = bd
	goto O
bq:
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	aG = as
	aH = eX
	aI = at
	aJ = au
	goto au
bD:
	av = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = e5 + 1
cv:
	aw = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aw
	if aw == 0 {
		F = 0
		g = av
		goto J
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e6 {
		F = aw
		g = av
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = e6 + 1
	F = aw
	g = av
	goto J
K:
	aD = cH
	aE = 0
	aF = cI
	goto az
aY:
	cH = 0
	cI = 110
	goto K
bE:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cw
	}
	i2 = m.G20
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_GivenExceptionMatches(m, e9, i3)
	a = m.M
	if i4 == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fa = Fn1665(m, cp)
	a = m.M
	if fa == 0 {
		goto aY
	}
	G = fa
	goto ax
bF:
	i8 = m.Env.PyObject_GetAttr(m, G, fb)
	a = m.M
	H = i8
	goto bG
bH:
	jc = m.Env.PyObject_GetAttr(m, H, fg)
	a = m.M
	i = jc
	goto bI
bJ:
	fi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fi {
		goto aZ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fj
	if fj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	if g == i {
		bi = 1
		goto q
	}
	jd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+84))
	if -1 < je {
		goto X
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if jf&64 == 0 {
		goto X
	}
	jg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jg)+84))
	if -1 < fk {
		goto a0
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jh&64 == 0 {
		goto a0
	}
	fl = 1
	if g == i {
		aS = fl
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cq == 0 {
		goto cx
	}
	fm = 0
	fn = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if fn < 1 {
		aS = fm
		goto g
	}
	cr = cq + 16
	fo = fn
cy:
	ji = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ji == i {
		goto cz
	}
	fp = fo + -1
	if fp == 0 {
		aS = fm
		goto g
	}
	cr = cr + 4
	fo = fp
	goto cy
q:
	fz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fz {
		goto a1
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fA
	if fA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	if R == 0 {
		goto a2
	}
	jr = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if jr == F {
		goto a2
	}
	js = m.Env.PyException_SetTraceback(m, R, F)
	a = m.M
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = R
	if bj == 0 {
		goto Y
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fB {
		goto Y
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fC
	if fC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Y:
	if g == 0 {
		goto Z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto Z
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fE
	if fE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	if F == 0 {
		goto aa
	}
	fF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fF {
		goto aa
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fG
	if fG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	if bi != 0 {
		goto cA
	}
	aD = bk
	aE = 0
	aF = ab
	goto az
X:
	jq = m.Env.PyErr_GivenExceptionMatches(m, g, i)
	a = m.M
	bi = jq
	goto q
a0:
	if fk&67108864 == 0 {
		goto X
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= ct {
		goto cB
	}
	cz = 0
a3:
	bi = cz
	goto q
a4:
	bi = fr
	goto q
g:
	fr = aS
	goto a4
cx:
	cs = g
cC:
	if cs == 0 {
		goto cD
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cs)+128))
	if fq != i {
		cs = fq
		goto cC
	}
	aS = fl
	goto g
cz:
	fr = 1
	goto a4
cD:
	jj = m.G23
	aS = base.B2i32(i == jj)
	goto g
cB:
	cu = i + 16
	fs = ct
cE:
	jk = *(*int32)(unsafe.Add(a, uint32(cu)))
	if g == jk {
		goto cF
	}
	ft = fs + -1
	if ft != 0 {
		cu = cu + 4
		fs = ft
		goto cE
	}
	cv = 0
cG:
	ax = *(*int32)(unsafe.Add(a, uint32(i+16+cv<<2)))
	jl = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+84))
	if -1 < jm {
		goto h
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if jn&64 == 0 {
		goto h
	}
	bh = 1
	if g == ax {
		aT = bh
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cw == 0 {
		goto cH
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	if fu < 1 {
		goto h
	}
	cx = cw + 16
	fv = fu
cI:
	jo = *(*int32)(unsafe.Add(a, uint32(cx)))
	if jo == ax {
		aT = bh
		goto i
	}
	fw = fv + -1
	if fw == 0 {
		goto h
	}
	cx = cx + 4
	fv = fw
	goto cI
cF:
	cz = 1
	goto a3
i:
	cz = aT
	goto a3
cJ:
	aT = 0
	goto i
h:
	fy = cv + 1
	if fy != ct {
		cv = fy
		goto cG
	}
	goto cJ
cH:
	cy = g
cK:
	if cy == 0 {
		goto cL
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cy)+128))
	if fx != ax {
		cy = fx
		goto cK
	}
	aT = bh
	goto i
cL:
	jp = m.G23
	if ax == jp {
		aT = bh
		goto i
	}
	goto h
cA:
	fH = m.G1
	Fn1659(m, fH+12816, ab, fH+2352)
	a = m.M
	Fn1734(m, W, b+172, b+164, b+168)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fI {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fI + 1
cM:
	jt = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[14])))
	fJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fJ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fJ + 1
cN:
	if f != 0 {
		goto cO
	}
	fK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fK + 44122
	ju = m.G43
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, fK+10539, b)
	a = m.M
	aA = z
	aB = 112
j:
	cD = 0
	ae = cD
	af = aA
	ag = cD
	ah = cD
	bl = aB
ab:
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	if af == bm {
		goto ac
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f9 {
		goto ac
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ga
	if ga != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ac:
	if ah == 0 {
		goto ad
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gb {
		goto ad
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gc
	if gc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	if ae == 0 {
		goto ae
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gd {
		goto ae
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ge
	if ge != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ae:
	if ag == 0 {
		goto af
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gf {
		goto af
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gg
	if gg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
af:
	gh = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	I = *(*int32)(unsafe.Add(a, uint32(gh)))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(gh))) = cE
	if I == cE {
		goto cP
	}
	jO = m.G5
	if I != jO {
		goto cQ
	}
cP:
	if I == 0 {
		goto ag
	}
	gi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gi {
		goto ag
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gj
	if gj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	gm = 0
	aZ = gm
	a0 = gm
	gn = cE
cR:
	Fn1734(m, aX, b+160, b+156, b+152)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gp {
		goto a5
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gq
	if gq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a5:
	gr = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gn
	if bn == 0 {
		goto ah
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gs {
		goto ah
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gt
	if gt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ah:
	if aZ == 0 {
		goto ai
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gu {
		goto ai
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gv
	if gv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ai:
	if a0 == 0 {
		goto aj
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gw {
		goto aj
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gx
	if gx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bp == 0 {
		goto a6
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if jP == aC {
		goto a6
	}
	jQ = m.Env.PyException_SetTraceback(m, bp, aC)
	a = m.M
a6:
	bq = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	*(*int32)(unsafe.Add(a, uint32(aX)+88)) = bp
	if bq == 0 {
		goto ak
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gy {
		goto ak
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gz
	if gz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ak:
	if bo == 0 {
		goto al
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gA {
		goto al
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gB
	if gB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
al:
	if aC == 0 {
		goto am
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gC {
		goto am
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gD
	if gD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
am:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = br
	cH = br
	cI = bl
	goto K
a7:
	f8 = 0
	ae = f8
	af = f5
	ag = f6
	ah = f8
	bl = f7
	goto ab
cO:
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fL {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fL + 1
cS:
	jx = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[10])))
	jy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if fN == 0 {
		goto cT
	}
	jz = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, O, fM)
	a = m.M
	ac = jz
cU:
	cA = 112
	cB = 0
	if ac != 0 {
		goto cV
	}
	ae = 0
	af = z
	ag = cB
	ah = f
	bl = cA
	goto ab
cT:
	jA = m.Env.PyObject_GetAttr(m, O, fM)
	a = m.M
	ac = jA
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	jB = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[15])))
	if ad == 0 {
		ae = ac
		af = z
		ag = cB
		ah = f
		bl = cA
		goto ab
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fO {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fO + 1
cW:
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[16])))
	aU = m.Env.PyObject_VectorcallMethod(m, jD, b+96, int32(-2147483647), ad)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto a8
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	if fQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	fR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fR {
		goto a9
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fS
	if fS != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a9:
	fT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fT {
		goto ba
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fU
	if fU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	if aU == 0 {
		f5 = z
		f6 = cB
		f7 = cA
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	S = m.Env.PyObject_VectorcallMethod(m, jF, b+96, int32(-2147483646), int32(0))
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fV {
		goto bb
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fW
	if fW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bb:
	fX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fX {
		goto bc
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fY
	if fY != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bc:
	az = 111
	cC = 0
	if S == cC {
		aA = cC
		aB = az
		goto j
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jG = m.G33
	if fZ == jG {
		goto cX
	}
	jH = m.G5
	if S != jH {
		f0 = m.G1
		jI = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = f0 + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = jI
		jJ = m.G16
		jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
		jL = m.Env.PyErr_Format(m, jK, f0+28825, b+16)
		a = m.M
		f5 = cC
		f6 = S
		f7 = az
		goto a7
	}
cX:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	jM = m.G34
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	aW = Fn1658(m, jN, b+100, -2147483647)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f1 {
		goto bd
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f2
	if f2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	if aW == 0 {
		aA = aV
		aB = az
		goto j
	}
	Fn1715(m, aW, ay)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f3 {
		aA = aV
		aB = az
		goto j
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f4
	if f4 != 0 {
		aA = aV
		aB = az
		goto j
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aA = aV
	aB = az
	goto j
cQ:
	cF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gk {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gk + 1
cY:
	aY = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aY != 0 {
		goto cZ
	}
	cG = 0
be:
	aZ = cF
	a0 = cG
	gn = I
	goto cR
cZ:
	gl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gl {
		cG = aY
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gl + 1
	cG = aY
	goto be
}
func Fn3036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gG
	jL = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 75578
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH + 29060
	gQ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto a4
	}
	cI = aH + 7696
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	if l2 < 3 {
		goto a6
	}
	cJ = 4
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	gR = m.G16
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, aH+106516, b)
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
	Fn2925(m, gB+75520, 211, gB+873)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL + 75578
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL + 29060
	jI = m.G16
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, bL+106516, b+48)
	a = m.M
	goto u
f:
	cK = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[21])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[22])))
	if cL < 1 {
		goto R
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if gU != 12 {
		goto R
	}
	cM = m.G1
	cN = cL + -1
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[22]))) = cN
	aI = *(*int32)(unsafe.Add(a, uint32(cM+931044+cN<<2)+708))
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
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[23])))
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
	af = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[24])))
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
	Fn2925(m, gd+75520, t, gd+873)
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
	gI = Fn3010(m, l3, l1+l2<<2, b+80, bW, b+112, l2, bR, gH+75578, bW)
	a = m.M
	if gI < bW {
		goto u
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cz != 0 {
		aG = cz
		goto bf
	}
	gJ = m.G14
	cA = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cA {
		goto bg
	}
	gK = m.G14
	*(*int32)(unsafe.Add(a, uint32(gK))) = cA + 1
bg:
	cB = m.G14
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
	gO = m.G14
	cG = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < cG {
		goto bp
	}
	gP = m.G14
	*(*int32)(unsafe.Add(a, uint32(gP))) = cG + 1
bp:
	cH = m.G14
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
	cI = aH + 8377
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
	c1 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[25])))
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
	g7 = m.G26
	if A == g7 {
		goto aa
	}
	g8 = m.G14
	if A == g8 {
		goto aa
	}
	g9 = m.G5
	if A != g9 {
		goto bt
	}
aa:
	ha = m.G26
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
	c8 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[25])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[26])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[27])))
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
	do = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[28])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[29])))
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
	hd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[26])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[30])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[31])))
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
	hf = m.G20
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
	df = Fn2928(m, b6)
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
	ho = m.G20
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
	dn = Fn2928(m, b7)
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
	hw = m.G32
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
	e = Fn2918(m, aO, dw, dx)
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
	dC = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[32])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[33])))
	hC = m.G5
	if aP != hC {
		goto bP
	}
	hD = m.G5
	hE = m.G26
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
	hN = m.G26
	if n == hN {
		goto ak
	}
	hO = m.G14
	if n == hO {
		goto ak
	}
	hP = m.G5
	if n != hP {
		goto bQ
	}
ak:
	hQ = m.G26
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
	dM = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[32])))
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
	hF = m.G25
	if ca == hF {
		goto n
	}
	hG = m.G27
	if ca != hG {
		goto bW
	}
	hH = m.G26
	if x == aP {
		n = hH
		goto o
	}
	goto n
bW:
	hI = m.G33
	if ca != hI {
		goto n
	}
	hJ = m.G26
	if x == aP {
		n = hJ
		goto o
	}
	hK = m.G14
	hL = m.G26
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
	iQ = m.G26
	if f == iQ {
		goto am
	}
	iR = m.G14
	if f == iR {
		goto am
	}
	iS = m.G5
	if f != iS {
		goto bZ
	}
am:
	iT = m.G26
	eO = base.B2i32(f == iT)
b0:
	if eO == 0 {
		goto b1
	}
	l = f
g:
	jl = m.G26
	if l == jl {
		goto an
	}
	jm = m.G14
	if l == jm {
		goto an
	}
	jn = m.G5
	if l != jn {
		goto b2
	}
an:
	jo = m.G26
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
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[34])))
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
	iP = Fn2941(m, k, iO, b+80)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[35])))
	hW = m.G5
	if aQ != hW {
		goto b8
	}
	hX = m.G5
	hY = m.G26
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
	h7 = m.G26
	if o == h7 {
		goto aq
	}
	h8 = m.G14
	if o == h8 {
		goto aq
	}
	h9 = m.G5
	if o != h9 {
		goto b9
	}
aq:
	ia = m.G26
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
	ib = m.G26
	if e == ib {
		goto as
	}
	ic = m.G14
	if e == ic {
		goto as
	}
	id = m.G5
	if e != id {
		goto cc
	}
as:
	ie = m.G26
	dX = base.B2i32(e == ie)
cd:
	if dX == 0 {
		goto s
	}
	cc = 0
	ar = Fn3020(m, e, cc, cc)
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
	hZ = m.G25
	if cb == hZ {
		goto q
	}
	h0 = m.G27
	if cb != h0 {
		goto cf
	}
	h1 = m.G26
	if y == aQ {
		o = h1
		goto r
	}
	goto q
cf:
	h2 = m.G33
	if cb != h2 {
		goto q
	}
	h3 = m.G26
	if y == aQ {
		o = h3
		goto r
	}
	h4 = m.G14
	h5 = m.G26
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[36])))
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
	iz = m.G16
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+71579, b+32)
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
	ih = m.G14
	if w == ai {
		u = ih
		goto G
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ii = m.G27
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
	ir = m.G26
	if 0 < ee {
		as = ir
		goto ax
	}
H:
	is = m.G14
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
	it = m.G26
	if u == it {
		goto az
	}
	iu = m.G14
	if u == iu {
		goto az
	}
	iv = m.G5
	if u != iv {
		goto cv
	}
az:
	iw = m.G26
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
	im = m.G25
	if d3 != im {
		goto av
	}
	in = Fn3037(m, w, ai)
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
	ij = m.G26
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
	be = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[37])))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[38])))
	if eq < 1 {
		goto aB
	}
	iE = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if iE != 20 {
		goto aB
	}
	er = m.G1
	es = eq + -1
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[38]))) = es
	at = *(*int32)(unsafe.Add(a, uint32(er+931044+es<<2)+744))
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
	bf = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[39])))
	bg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[40])))
	bh = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[41])))
	bi = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[42])))
	iH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[43])))
	k = m.Env.X_PyObject_GC_New(m, iH)
	a = m.M
	if k == 0 {
		aV = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	iI = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = iI + 1496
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
	iM = m.G34
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	m.Env.PyErr_SetString(m, iN, iL+58079)
	a = m.M
	f3 = ck
	goto Z
I:
	bk = 220
	eI = m.G1
	Fn2925(m, eI+36436, bk, eI+873)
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
	eP = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[44])))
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
	iY = m.G26
	if B == iY {
		goto aJ
	}
	iZ = m.G14
	if B == iZ {
		goto aJ
	}
	i0 = m.G5
	if B != i0 {
		goto cE
	}
aJ:
	i1 = m.G26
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
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[45])))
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
	jj = m.G26
	jk = m.G14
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
	i8 = m.G26
	if E == i8 {
		goto aP
	}
	i9 = m.G14
	if E == i9 {
		goto aP
	}
	ja = m.G5
	if E != ja {
		goto cM
	}
aP:
	jb = m.G26
	e3 = base.B2i32(E == jb)
cN:
	if e3 != 0 {
		goto cO
	}
	l = f
	goto g
cI:
	i4 = m.G26
	if H == i4 {
		goto aQ
	}
	i5 = m.G14
	if H == i5 {
		goto aQ
	}
	i6 = m.G5
	if H != i6 {
		goto cP
	}
aQ:
	i7 = m.G26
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
	jc = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[26])))
	cn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[46])))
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
	ji = m.G32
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
	bl = Fn2918(m, aZ, fc, fd)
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
	je = m.G20
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, e6, jf)
	a = m.M
	if jg == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	e7 = Fn2928(m, cn)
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
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[47])))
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
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[48])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[24])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[29])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[49])))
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
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[50])))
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
	al = Fn3039(m, V, az)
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
	fT = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[49])))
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
	bm = Fn3039(m, al, am)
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
func Fn6786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hS, b, a7, hT, ce, cf, da, cg, db, ch, dc, ci, hU, hV, dd, hW int32
	var de, hX, df, al, dg, hY, dh, hZ, di, am, dj, h0, dk, h1, dl, an int32
	var h2, cj, h3, ck, h4, cl, dm, cm, dn, cn, do, h5, S, h6, dp, h7 int32
	var dq, h8, a8, a9, h9, ia, ib, x, h, ao, ic, dr, co, cp, c, id int32
	var ds, ie, ig, dt, du, ih, dv, ii, dw, ij, ik, dx, il, dy, im, cq int32
	var in, ap, dz, dA, io, ip, iq, dB, dC, y, ir, is, cr, cs, dD, dE int32
	var dF, dG, dH, aq, T, dI, dJ, dK, dL, dM, dN, dO, D, it, dP, iu int32
	var dQ, iv, iw, dR, dS, dT, ix, iy, iz, iA, dU, dV, dW, z, ar, f int32
	var iB, iC, iD, dX, dY, dZ, iE, ct, ba, d0, A, iF, d1, iG, d2, iH int32
	var iI, d3, d4, d5, d6, d7, iJ, cu, iK, as, d8, d9, iL, iM, iN, ea int32
	var B, iO, iP, cv, cw, eb, ec, ed, ee, at, U, ef, eg, eh, d, ei int32
	var ej, ek, el, em, iQ, iR, en, eo, bb, ep, iS, cx, bc, eq, iT, er int32
	var cy, es, et, au, iU, iV, iW, iX, cz, eu, ev, ew, iY, iZ, i0, bd int32
	var ex, be, ey, cA, ez, eA, eB, cB, eC, av, aw, ax, eD, eE, i, eF int32
	var eG, i1, eH, i2, bf, V, i3, W, i4, ay, eI, i5, i6, eJ, eK, eL int32
	var eM, eN, eO, n, k, r, i7, eP, i8, eQ, i9, ja, eR, eS, eT, eU int32
	var eV, jb, eW, jc, eX, jd, je, eY, eZ, e0, e1, jf, e2, jg, e3, jh int32
	var ji, e4, e5, az, e6, e7, jj, jk, o, jl, e8, jm, e9, jn, jo, C int32
	var cC, jp, fa, jq, fb, jr, js, E, jt, fc, ju, fd, jv, jw, H, jx int32
	var jy, cD, cE, fe, ff, fg, fh, X, fi, fj, bg, jz, I, fk, e, fl int32
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, aA, fv, fw, fx, fy, fz, fA int32
	var jA, jB, fB, fC, bh, fD, jC, cF, bi, fE, jD, fF, cG, fG, fH, aB int32
	var jE, jF, jG, jH, cH, fI, fJ, fK, jI, jJ, jK, bj, fL, bk, fM, cI int32
	var fN, fO, fP, fQ, cJ, aC, aD, aE, fR, fS, j, fT, fU, jL, jM, bl int32
	var Y, fV, jN, Z, jO, aF, fW, jP, jQ, fX, fY, fZ, f0, f1, f2, s int32
	var g, p, jR, f3, jS, f4, jT, jU, f5, f6, f7, f8, f9, jV, ga, jW int32
	var gb, jX, jY, gc, gd, ge, gf, jZ, j0, l, j1, j2, t, j3, gg, j4 int32
	var gh, j5, j6, F, cK, j7, gi, j8, gj, j9, ka, J, cL, kb, kc, cM int32
	var cN, gk, gl, gm, gn, aa, bm, gp, gq, kd, K, gr, aG, gs, gt, gu int32
	var gv, gw, gx, gy, gz, bn, gA, gB, gC, gD, ke, kf, cO, cP, gE, gF int32
	var gG, gH, aH, cQ, gI, gJ, L, gK, gL, gM, gN, kg, gO, kh, gP, ki int32
	var kj, gQ, gR, gS, gT, gU, gV, gW, cR, cS, cT, gX, gY, kk, kl, km int32
	var kn, ko, cU, cV, cW, cX, gZ, g0, kp, kq, kr, ks, kt, cY, bo, bp int32
	var bq, br, bs, bt, bu, u, v, w, g1, g2, g3, g4, g5, bv, bw, bx int32
	var by, g6, bz, bA, bB, bC, bD, bE, ab, ac, ad, ae, af, ag, ah, g7 int32
	var g8, bF, bG, bH, bI, bJ, bK, g9, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, ha, hb, aQ, aR, aS, aT, aU, aV int32
	var aW, bL, bM, bN, bO, bP, bQ, bR, hc, hd, aX, aY, aZ, N, a0, a1 int32
	var he, hf, bS, bT, bU, bV, bW, hg, hh, a2, a3, a4, a5, bX, bY, bZ int32
	var b0, hi, hj, O, P, Q, hk, hl, hm, hn, ho, R, ai, hp, c7, aj int32
	var ak, hq, hr, q, hs, G, b1, ht, hu, b2, hv, hw, b3, hx, hy, b4 int32
	var hz, hA, b5, hB, hC, b6, hD, hE, c8, b7, ku, kv, kw, b8, hF, hG int32
	var b9, hH, hI, ca, hJ, hK, cb, hL, hM, cc, hN, hO, cd, hP, hQ, hR int32
	var a6 int32
	var c9, kx, ky, kz int64
	_, _, _, _, _, _, _, _ = ib, iX, i0, jH, jK, ko, kt, kw
	hS = m.G0
	b = hS - 224
	m.G0 = b
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c9
	a7 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hT
	kx = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kz
	if l3 == 0 {
		goto N
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ce < 0 {
		goto k
	}
	if ce == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9 + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9 + 29060
	h9 = m.G16
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, a9+106516, b+96)
	a = m.M
f:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b9 == 0 {
		goto l
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hH {
		goto l
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hI
	if hI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
l:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ca == 0 {
		goto m
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hJ {
		goto m
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hK
	if hK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
m:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cb == 0 {
		goto n
	}
	hL = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hL {
		goto n
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hM
	if hM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
n:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cc == 0 {
		goto o
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hN {
		goto o
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hO
	if hO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
o:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cd == 0 {
		goto p
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hP {
		goto p
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hQ
	if hQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
p:
	hR = m.G1
	Fn6255(m, hR+85754, 901, hR+2714)
	a = m.M
	a6 = 0
g:
	m.G0 = b + 224
	return a6
k:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if b8 == 0 {
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hF {
		goto f
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hG
	if hG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	b7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7 + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7 + 29060
	ku = m.G16
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, b7+106516, b+128)
	a = m.M
	goto k
c:
	ic = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[55])))
	co = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c = *(*int32)(unsafe.Add(a, uint32(b)+192))
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(id)+76))
	if ds == 0 {
		goto aR
	}
	ie = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, c, dr, cp)
	a = m.M
	dt = ie
aS:
	du = 0
	if du <= dt {
		goto aT
	}
	q = 910
a:
	hs = m.G1
	Fn6255(m, hs+85754, q, hs+2714)
	a = m.M
	G = du
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if b1 == 0 {
		goto r
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ht {
		goto r
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hu
	if hu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b2 == 0 {
		goto s
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hv {
		goto s
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hw
	if hw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
s:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b3 == 0 {
		goto t
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hx {
		goto t
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hy
	if hy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b4 == 0 {
		goto u
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hz {
		goto u
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hA
	if hA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
u:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if b5 == 0 {
		goto v
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hB {
		goto v
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hC
	if hC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if b6 == 0 {
		a6 = G
		goto g
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hD {
		a6 = G
		goto g
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hE
	if hE != 0 {
		a6 = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	a6 = G
	goto g
N:
	if l2 != 3 {
		goto aQ
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dm {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dm + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dn {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dn + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	do = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < do {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = do + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cn
	h5 = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(h5)))
	if S < 1073741824 {
		goto aX
	}
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h6
aY:
	h7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h7
R:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a8
	x = a8
	h = a8
	ao = a8
	goto c
O:
	ci = 0
	hU = m.G1
	hV = Fn6687(m, l3, l1+l2<<2, b+160, ci, b+192, l2, ce, hU+86993, ci)
	a = m.M
	if hV < ci {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dd != 0 {
		al = dd
		goto aZ
	}
	hW = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < de {
		goto a0
	}
	hX = m.G5
	*(*int32)(unsafe.Add(a, uint32(hX))) = de + 1
a0:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = df
	al = df
aZ:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dg != 0 {
		am = dg
		goto a1
	}
	hY = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < dh {
		goto a2
	}
	hZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hZ))) = dh + 1
a2:
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = di
	am = di
a1:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if dj != 0 {
		an = dj
		goto a3
	}
	h0 = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < dk {
		goto a4
	}
	h1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h1))) = dk + 1
a4:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dl
	an = dl
a3:
	if 2 < uint32(l2) {
		x = al
		h = am
		ao = an
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b+192+l2<<2)))
	if h2 != 0 {
		goto a5
	}
	c8 = l2
	goto q
P:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dc {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dc + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ch
	goto O
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < db {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = db + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cg
	goto P
aP:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	da = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < da {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = da + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cf
	goto Q
a5:
	cj = l2 + 1
	if cj == 3 {
		x = al
		h = am
		ao = an
		goto c
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b+192+cj<<2)))
	if h3 == 0 {
		c8 = cj
		goto q
	}
	ck = l2 + 2
	if ck == 3 {
		x = al
		h = am
		ao = an
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b+192+ck<<2)))
	if h4 == 0 {
		c8 = ck
		goto q
	}
	x = al
	h = am
	ao = an
	goto c
a9:
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = S + 2
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dq
	if 1073741821 < S {
		goto R
	}
	h8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h8))) = S + 3
	goto R
aX:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dp
	if S != 1073741823 {
		goto a9
	}
	goto aY
aR:
	ig = m.Env.PyObject_SetAttr(m, c, dr, cp)
	a = m.M
	dt = ig
	goto aS
aT:
	ih = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[56])))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(ii)+76))
	if dw == 0 {
		goto ba
	}
	ij = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, c, dv, co)
	a = m.M
	dx = ij
bb:
	if 0 <= dx {
		goto bc
	}
	q = 911
	goto a
ba:
	ik = m.Env.PyObject_SetAttr(m, c, dv, co)
	a = m.M
	dx = ik
	goto bb
bc:
	il = m.G5
	if x != il {
		goto bd
	}
	dy = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[57])))
	cq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[58])))
	in = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, im, cq, in)
	a = m.M
	if ap == 0 {
		goto be
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dz {
		y = ap
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dz + 1
	y = ap
S:
	ir = *(*int32)(unsafe.Add(a, uint32(y)+4))
	is = m.G32
	if ir == is {
		goto bf
	}
	dH = b + 164
	aq = y
	T = 0
	dI = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
	dJ = 0
	dK = Fn6235(m, aq, dH, dI, dJ)
	a = m.M
	if T == dJ {
		goto w
	}
	dL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dL {
		goto w
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dM
	if dM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		goto T
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	if dK != 0 {
		D = dK
		goto x
	}
	q = 912
	goto a
x:
	it = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[59])))
	iu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(iu)+76))
	if dQ == 0 {
		goto bh
	}
	iv = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, D)
	a = m.M
	dR = iv
bi:
	if 0 <= dR {
		goto bj
	}
	g3 = D
	g4 = 912
bk:
	g5 = 0
	bv = g3
	bw = g5
	bx = g5
	by = g4
y:
	g6 = 0
	bz = bv
	bA = bw
	bB = bx
	bC = g6
	bD = g6
	bE = by
z:
	ab = bz
	ac = 0
	ad = bA
	ae = bB
	af = bC
	ag = bD
	ah = bE
A:
	g7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g7 {
		bF = ac
		bG = ad
		bH = ae
		bI = af
		bJ = ag
		bK = ah
		goto B
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g8
	if g8 != 0 {
		bF = ac
		bG = ad
		bH = ae
		bI = af
		bJ = ag
		bK = ah
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	bF = ac
	bG = ad
	bH = ae
	bI = af
	bJ = ag
	bK = ah
B:
	g9 = 0
	cZ = bF
	c0 = g9
	c1 = g9
	c2 = bG
	c3 = bH
	c4 = bI
	c5 = bJ
	c6 = bK
bl:
	if c2 == 0 {
		aQ = cZ
		aR = c0
		aS = c1
		aT = c3
		aU = c4
		aV = c5
		aW = c6
		goto C
	}
	aI = cZ
	aJ = c0
	aK = c1
	aL = c2
	aM = c3
	aN = c4
	aO = c5
	aP = c6
U:
	ha = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ha {
		aQ = aI
		aR = aJ
		aS = aK
		aT = aM
		aU = aN
		aV = aO
		aW = aP
		goto C
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hb
	if hb != 0 {
		aQ = aI
		aR = aJ
		aS = aK
		aT = aM
		aU = aN
		aV = aO
		aW = aP
		goto C
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aQ = aI
	aR = aJ
	aS = aK
	aT = aM
	aU = aN
	aV = aO
	aW = aP
C:
	if aT == 0 {
		aX = aQ
		aY = aR
		aZ = aS
		N = aU
		a0 = aV
		a1 = aW
		goto D
	}
	bL = aQ
	bM = aR
	bN = aS
	bO = aT
	bP = aU
	bQ = aV
	bR = aW
bm:
	hc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hc {
		aX = bL
		aY = bM
		aZ = bN
		N = bP
		a0 = bQ
		a1 = bR
		goto D
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hd
	if hd != 0 {
		aX = bL
		aY = bM
		aZ = bN
		N = bP
		a0 = bQ
		a1 = bR
		goto D
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aX = bL
	aY = bM
	aZ = bN
	N = bP
	a0 = bQ
	a1 = bR
D:
	if N == 0 {
		goto E
	}
	he = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < he {
		goto E
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hf
	if hf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	if a0 == 0 {
		a2 = aX
		a3 = aY
		a4 = aZ
		a5 = a1
		goto F
	}
	bS = aX
	bT = aY
	bU = aZ
	bV = a0
	bW = a1
bn:
	hg = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hg {
		a2 = bS
		a3 = bT
		a4 = bU
		a5 = bW
		goto F
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hh
	if hh != 0 {
		a2 = bS
		a3 = bT
		a4 = bU
		a5 = bW
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	a2 = bS
	a3 = bT
	a4 = bU
	a5 = bW
F:
	if a2 == 0 {
		O = a3
		P = a4
		Q = a5
		goto G
	}
	bX = a2
	bY = a3
	bZ = a4
	b0 = a5
bo:
	hi = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hi {
		O = bY
		P = bZ
		Q = b0
		goto G
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hj
	if hj != 0 {
		O = bY
		P = bZ
		Q = b0
		goto G
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	O = bY
	P = bZ
	Q = b0
G:
	if P == 0 {
		R = O
		ai = Q
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hk {
		R = O
		ai = Q
		goto d
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hl
	if hl != 0 {
		R = O
		ai = Q
		goto d
	}
	hm = O
	hn = P
	ho = Q
bp:
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
	R = hm
	ai = ho
d:
	hp = m.G1
	Fn6255(m, hp+85754, ai, hp+2714)
	a = m.M
	c7 = 0
	if R == c7 {
		G = c7
		goto h
	}
	aj = c7
	ak = R
H:
	hq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hq {
		G = aj
		goto h
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hr
	if hr != 0 {
		G = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	G = aj
	goto h
bd:
	dC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dC {
		D = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dC + 1
	D = x
	goto x
be:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto V
	}
	io = m.G20
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, dA, ip)
	a = m.M
	if iq != 0 {
		goto bq
	}
	q = 912
	goto a
V:
	dB = Fn6258(m, cq)
	a = m.M
	if dB != 0 {
		y = dB
		goto S
	}
	q = 912
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
bf:
	cr = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dD {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dD + 1
br:
	dE = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dE {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dE + 1
bs:
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dF {
		goto W
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dG
	if dG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	dH = b + 160
	aq = cr
	T = cs
	dI = 2
	goto bg
bh:
	iw = m.Env.PyObject_SetAttr(m, c, dP, D)
	a = m.M
	dR = iw
	goto bi
bj:
	dS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dS {
		goto X
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dT
	if dT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	ix = m.G26
	if h == ix {
		goto Y
	}
	iy = m.G14
	if h == iy {
		goto Y
	}
	iz = m.G5
	if h != iz {
		goto bt
	}
Y:
	iA = m.G26
	dV = base.B2i32(h == iA)
bu:
	if dV == 0 {
		goto bv
	}
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		f = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dW + 1
	f = h
e:
	iB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iC = m.G11
	if iB != iC {
		goto Z
	}
	iD = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if iD == 0 {
		goto Z
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	if dX <= 1073741823 {
		goto bw
	}
	A = f
I:
	iF = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[60])))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(iG)+76))
	if d2 == 0 {
		goto bx
	}
	iH = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, c, d1, A)
	a = m.M
	d3 = iH
by:
	d4 = 0
	if d4 <= d3 {
		goto bz
	}
	u = d4
	v = A
	w = 913
b:
	g1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g1 {
		R = u
		ai = w
		goto d
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g2
	if g2 != 0 {
		R = u
		ai = w
		goto d
	}
	hm = u
	hn = v
	ho = w
	goto bp
bt:
	dU = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= dU {
		dV = dU
		goto bu
	}
	q = 913
	goto a
bv:
	z = m.Env.PyList_New(m, int32(0))
	a = m.M
	if z == 0 {
		q = 913
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		f = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
	if ar == 1073741823 {
		f = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	if ar != 0 {
		f = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	f = z
	goto e
aa:
	if 1073741823 < ct {
		A = ba
		goto I
	}
	d0 = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d0
	if d0 != 0 {
		A = ba
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	A = ba
	goto I
Z:
	dZ = m.Env.PySequence_List(m, f)
	a = m.M
	if dZ != 0 {
		goto bA
	}
	g3 = f
	g4 = 913
	goto bk
bw:
	dY = dX + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dY
	ct = dY
	ba = f
	goto aa
bA:
	iE = *(*int32)(unsafe.Add(a, uint32(f)))
	ct = iE
	ba = dZ
	goto aa
bx:
	iI = m.Env.PyObject_SetAttr(m, c, d1, A)
	a = m.M
	d3 = iI
	goto by
bz:
	d5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d5 {
		goto ab
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d6
	if d6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	d7 = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[57])))
	cu = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[61])))
	iK = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, cu, iK)
	a = m.M
	if as == 0 {
		goto bB
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d8 {
		B = as
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = d8 + 1
	B = as
ac:
	iO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iP = m.G32
	if iO == iP {
		goto bC
	}
	at = B
	U = 0
	ef = b + 164
	eg = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	eh = 0
	d = Fn6235(m, at, ef, eg, eh)
	a = m.M
	if U == eh {
		goto J
	}
	ei = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ei {
		goto J
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ej
	if ej != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	ek = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ek {
		goto ad
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = el
	if el != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ad:
	if d != 0 {
		goto bE
	}
	q = 914
	goto a
bB:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto ae
	}
	iL = m.G20
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, d9, iM)
	a = m.M
	if iN != 0 {
		goto bF
	}
	q = 914
	goto a
ae:
	ea = Fn6258(m, cu)
	a = m.M
	if ea != 0 {
		B = ea
		goto ac
	}
	q = 914
	goto a
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bC:
	cv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < eb {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = eb + 1
bG:
	ec = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ec {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = ec + 1
bH:
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ed {
		goto af
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ee
	if ee != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	at = cv
	U = cw
	ef = b + 160
	eg = 2
	goto bD
bE:
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iQ = m.G13
	if em == iQ {
		goto bI
	}
	iR = m.G11
	if em != iR {
		goto bJ
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if en != 3 {
		au = en
		goto ag
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ep {
		cx = eo
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ep + 1
	iS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cx = iS
bK:
	bc = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eq {
		er = cx
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eq + 1
	iT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	er = iT
bL:
	cy = *(*int32)(unsafe.Add(a, uint32(er)+8))
	es = *(*int32)(unsafe.Add(a, uint32(cy)))
	if es <= 1073741823 {
		eA = bc
		eB = es
		cB = cy
		eC = bb
		goto ah
	}
	av = bc
	aw = cy
	ax = bb
ai:
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		n = av
		k = aw
		r = ax
		goto i
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eE
	if eE == 0 {
		eL = av
		eM = d
		eN = aw
		eO = ax
		goto aj
	}
	n = av
	k = aw
	r = ax
i:
	i7 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[62])))
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(i8)+76))
	if eQ == 0 {
		goto bM
	}
	i9 = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, c, eP, r)
	a = m.M
	eR = i9
bN:
	eS = 0
	eT = 914
	if eS <= eR {
		goto bO
	}
	bz = n
	bA = k
	bB = r
	bC = eS
	bD = 0
	bE = eT
	goto z
K:
	if bp == 0 {
		bF = bo
		bG = bq
		bH = br
		bI = bs
		bJ = bt
		bK = bu
		goto B
	}
	ab = bp
	ac = bo
	ad = bq
	ae = br
	af = bs
	ag = bt
	ah = bu
	goto A
L:
	gZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gZ {
		goto ak
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g0
	if g0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	kp = Fn6738(m)
	a = m.M
	if kp != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cV
	kq = m.G1
	kr = m.G34
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_Format(m, ks, kq+55638, b+80)
	a = m.M
bP:
	cY = 0
	bo = 0
	bp = cX
	bq = cY
	br = V
	bs = cY
	bt = cY
	bu = 914
	goto K
aj:
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	n = eL
	k = eN
	r = eO
	goto i
bQ:
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto al
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eG
	if eG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	i1 = m.G1
	eH = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(i2)+112))
	V = m.T0[bf].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if V != 0 {
		goto bR
	}
	cV = i1 + 29060
	cW = 0
	cX = eH
	goto L
am:
	u = 0
	v = d
	w = 914
	goto b
bJ:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto bQ
	}
	goto am
ah:
	*(*int32)(unsafe.Add(a, uint32(cB))) = eB + 1
	av = eA
	aw = cB
	ax = eC
	goto ai
bS:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ex {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ex + 1
bT:
	be = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ey + 1
bU:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741824 <= ez {
		av = be
		aw = cA
		ax = bd
		goto ai
	}
	eA = be
	eB = ez
	cB = cA
	eC = bd
	goto ah
ag:
	if au < 4 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	iU = m.G1
	iV = m.G34
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, iU+106600, b+48)
	a = m.M
	goto am
bI:
	et = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if et == 3 {
		goto bS
	}
	au = et
	goto ag
bV:
	cz = 0
	eu = 914
	if au < cz {
		u = cz
		v = d
		w = eu
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	ev = m.G1
	if au == 1 {
		goto bW
	}
	ew = 29060
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev + ew
	iY = m.G34
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, ev+55638, b+64)
	a = m.M
	u = cz
	v = d
	w = eu
	goto b
bW:
	ew = 107136
	goto bX
bR:
	i3 = m.G1
	W = m.T0[bf].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if W == 0 {
		cV = i3 + 107136
		cW = 1
		cX = eH
		goto L
	}
	i4 = m.G1
	ay = m.T0[bf].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ay == 0 {
		cV = i4 + 29060
		cW = 2
		cX = W
		goto L
	}
	eI = 0
	i5 = m.T0[bf].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	i6 = Fn6741(m, i5, 3)
	a = m.M
	if !(eI <= i6) {
		bz = W
		bA = ay
		bB = V
		bC = i
		bD = eI
		bE = 914
		goto z
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eJ {
		n = W
		k = ay
		r = V
		goto i
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eK
	if eK != 0 {
		n = W
		k = ay
		r = V
		goto i
	}
	eL = W
	eM = i
	eN = ay
	eO = V
	goto aj
bM:
	ja = m.Env.PyObject_SetAttr(m, c, eP, r)
	a = m.M
	eR = ja
	goto bN
bO:
	eU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eU {
		goto an
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eV
	if eV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	jb = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[63])))
	jc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(jc)+76))
	if eX == 0 {
		goto bY
	}
	jd = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, c, eW, n)
	a = m.M
	eY = jd
bZ:
	eZ = 0
	if eY < eZ {
		bv = n
		bw = k
		bx = eZ
		by = eT
		goto y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e0 {
		goto ao
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e1
	if e1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	jf = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[64])))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(jg)+76))
	if e3 == 0 {
		goto b0
	}
	jh = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, c, e2, k)
	a = m.M
	e4 = jh
b1:
	e5 = 0
	if e5 <= e4 {
		goto b2
	}
	az = 0
	aI = az
	aJ = e5
	aK = az
	aL = k
	aM = az
	aN = az
	aO = az
	aP = 914
	goto U
bY:
	je = m.Env.PyObject_SetAttr(m, c, eW, n)
	a = m.M
	eY = je
	goto bZ
b0:
	ji = m.Env.PyObject_SetAttr(m, c, e2, k)
	a = m.M
	e4 = ji
	goto b1
b2:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e6 {
		goto ap
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e7
	if e7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[65])))
	o = Fn6228(m, jk)
	a = m.M
	if o == 0 {
		q = 919
		goto a
	}
	jl = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[63])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if e9 == 0 {
		goto b3
	}
	jn = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, c, e8)
	a = m.M
	C = jn
b4:
	cC = 0
	if C != 0 {
		goto b5
	}
	bv = o
	bw = cC
	bx = 0
	by = 920
	goto y
b3:
	jo = m.Env.PyObject_GetAttr(m, c, e8)
	a = m.M
	C = jo
	goto b4
b5:
	jp = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[56])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if fb == 0 {
		goto b6
	}
	jr = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, c, fa)
	a = m.M
	E = jr
b7:
	if E != 0 {
		goto b8
	}
	bv = o
	bw = cC
	bx = C
	by = 921
	goto y
b6:
	js = m.Env.PyObject_GetAttr(m, c, fa)
	a = m.M
	E = js
	goto b7
b8:
	jt = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[60])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if fd == 0 {
		goto b9
	}
	jv = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, c, fc)
	a = m.M
	H = jv
ca:
	if H != 0 {
		goto cb
	}
	bz = o
	bA = cC
	bB = C
	bC = E
	bD = 0
	bE = 922
	goto z
b9:
	jw = m.Env.PyObject_GetAttr(m, c, fc)
	a = m.M
	H = jw
	goto ca
cb:
	jx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jy = m.G32
	if jx == jy {
		goto cc
	}
	X = o
	fi = b + 160 | 4
	fj = -2147483648
	bg = 0
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bg
	jz = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[66])))
	if I != 0 {
		goto ce
	}
	fv = X
	fw = bg
	fx = C
	fy = E
	fz = H
cf:
	bo = 0
	bp = fv
	bq = fw
	br = fx
	bs = fy
	bt = fz
	bu = 919
	goto K
cc:
	cD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fe {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fe + 1
cg:
	ff = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ff {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = ff + 1
ch:
	fg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fg {
		goto aq
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fh
	if fh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	X = cD
	fi = b + 160
	fj = 1
	bg = cE
	goto cd
ci:
	fA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jA = m.G13
	if fA == jA {
		goto cj
	}
	jB = m.G11
	if fA != jB {
		goto ck
	}
	fB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fB != 3 {
		aB = fB
		goto ar
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fD {
		cF = fC
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fD + 1
	jC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = jC
cl:
	bi = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fE {
		fF = cF
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fE + 1
	jD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fF = jD
cm:
	cG = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(cG)))
	if fG <= 1073741823 {
		fO = bh
		fP = fG
		fQ = bi
		cJ = cG
		goto as
	}
	aC = bh
	aD = bi
	aE = cG
at:
	fR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fR {
		s = aC
		g = aD
		p = aE
		goto j
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fS
	if fS == 0 {
		fZ = aC
		f0 = aD
		f1 = e
		f2 = aE
		goto au
	}
	s = aC
	g = aD
	p = aE
j:
	jR = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[67])))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(jS)+76))
	if f4 == 0 {
		goto cn
	}
	jT = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, c, f3, s)
	a = m.M
	f5 = jT
co:
	f6 = 0
	if f6 <= f5 {
		goto cp
	}
	f7 = 0
	ab = s
	ac = g
	ad = f6
	ae = f7
	af = f7
	ag = p
	ah = 916
	goto A
ce:
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fk {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = fk + 1
cq:
	e = m.Env.PyObject_Vectorcall(m, X, fi, fj, I)
	a = m.M
	Fn6160(m, bg)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fl {
		goto av
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fm
	if fm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	fn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fn {
		goto aw
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fo
	if fo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aw:
	fp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fp {
		goto ax
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fq
	if fq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	fr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fr {
		goto ay
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fs
	if fs != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	ft = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ft {
		goto az
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fu
	if fu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
az:
	if e != 0 {
		goto ci
	}
	aA = 0
	fv = aA
	fw = aA
	fx = aA
	fy = aA
	fz = aA
	goto cf
M:
	gX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gX {
		goto aA
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gY
	if gY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	kk = Fn6738(m)
	a = m.M
	if kk != 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR
	kl = m.G1
	km = m.G34
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, kl+55638, b+32)
	a = m.M
cr:
	cU = 0
	bo = cS
	bp = Y
	bq = cU
	br = cU
	bs = cU
	bt = 0
	bu = 916
	goto K
au:
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	s = fZ
	g = f0
	p = f2
	goto j
cs:
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto aB
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aB:
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(jM)+112))
	Y = m.T0[bl].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y != 0 {
		goto ct
	}
	fV = 0
	cR = jL + 29060
	cS = fV
	cT = fV
	goto M
aC:
	u = 0
	v = e
	w = 916
	goto b
ck:
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j != 0 {
		goto cs
	}
	goto aC
as:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fP + 1
	aC = fO
	aD = fQ
	aE = cJ
	goto at
cu:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fL {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fL + 1
cv:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fM {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fM + 1
cw:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fN = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741824 <= fN {
		aC = bj
		aD = bk
		aE = cI
		goto at
	}
	fO = bj
	fP = fN
	fQ = bk
	cJ = cI
	goto as
ar:
	if aB < 4 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	jE = m.G1
	jF = m.G34
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+106600, b)
	a = m.M
	goto aC
cj:
	fH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fH == 3 {
		goto cu
	}
	aB = fH
	goto ar
cx:
	cH = 0
	fI = 916
	if aB < cH {
		u = cH
		v = e
		w = fI
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	fJ = m.G1
	if aB == 1 {
		goto cy
	}
	fK = 29060
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fJ + fK
	jI = m.G34
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, fJ+55638, b+16)
	a = m.M
	u = cH
	v = e
	w = fI
	goto b
cy:
	fK = 107136
	goto cz
ct:
	jN = m.G1
	Z = m.T0[bl].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Z == 0 {
		cR = jN + 107136
		cS = 0
		cT = 1
		goto M
	}
	jO = m.G1
	aF = m.T0[bl].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aF == 0 {
		cR = jO + 29060
		cS = Z
		cT = 2
		goto M
	}
	fW = 0
	jP = m.T0[bl].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	jQ = Fn6741(m, jP, 3)
	a = m.M
	if !(fW <= jQ) {
		ab = Y
		ac = Z
		ad = fW
		ae = 0
		af = j
		ag = aF
		ah = 916
		goto A
	}
	fX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fX {
		s = Y
		g = Z
		p = aF
		goto j
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fY
	if fY != 0 {
		s = Y
		g = Z
		p = aF
		goto j
	}
	fZ = Y
	f0 = Z
	f1 = j
	f2 = aF
	goto au
cn:
	jU = m.Env.PyObject_SetAttr(m, c, f3, s)
	a = m.M
	f5 = jU
	goto co
cp:
	f8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f8 {
		goto aD
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f9
	if f9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	jV = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[68])))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(jW)+76))
	if gb == 0 {
		goto cA
	}
	jX = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, c, ga, p)
	a = m.M
	gc = jX
cB:
	gd = 0
	if gd <= gc {
		goto cC
	}
	bS = 0
	bT = g
	bU = gd
	bV = p
	bW = 918
	goto bn
cA:
	jY = m.Env.PyObject_SetAttr(m, c, ga, p)
	a = m.M
	gc = jY
	goto cB
cC:
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto aE
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[69])))
	l = Fn6228(m, j0)
	a = m.M
	if l == 0 {
		goto aF
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[70])))
	t = Fn6228(m, j2)
	a = m.M
	if t != 0 {
		goto cD
	}
	bX = l
	bY = g
	bZ = 0
	b0 = 925
	goto bo
aF:
	gW = m.G1
	Fn6255(m, gW+85754, 924, gW+2714)
	a = m.M
	aj = 0
	ak = g
	goto H
cD:
	j3 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[67])))
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if gh == 0 {
		goto cE
	}
	j5 = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, c, gg)
	a = m.M
	F = j5
cF:
	if F != 0 {
		goto cG
	}
	cK = 0
	bL = l
	bM = g
	bN = cK
	bO = t
	bP = cK
	bQ = cK
	bR = 926
	goto bm
cE:
	j6 = m.Env.PyObject_GetAttr(m, c, gg)
	a = m.M
	F = j6
	goto cF
cG:
	j7 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[68])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gj == 0 {
		goto cH
	}
	j9 = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, c, gi)
	a = m.M
	J = j9
cI:
	if J != 0 {
		goto cJ
	}
	cL = 0
	aI = l
	aJ = g
	aK = cL
	aL = F
	aM = t
	aN = cL
	aO = cL
	aP = 928
	goto U
cH:
	ka = m.Env.PyObject_GetAttr(m, c, gi)
	a = m.M
	J = ka
	goto cI
cJ:
	kb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kc = m.G32
	if kb == kc {
		goto cK
	}
	aa = t
	bm = 0
	gp = b + 160 | 4
	gq = -2147483648
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	kd = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[71])))
	if K == 0 {
		gA = J
		gB = F
		gC = aa
		gD = bm
		goto cM
	}
	gr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gr {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = gr + 1
cN:
	aG = m.Env.PyObject_Vectorcall(m, aa, gp, gq, K)
	a = m.M
	Fn6160(m, bm)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gs {
		goto aG
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gt
	if gt != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	gu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gu {
		goto aH
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gv
	if gv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	gw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gw {
		goto aI
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gx
	if gx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	gy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gy {
		goto aJ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gz
	if gz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	if aG != 0 {
		goto cO
	}
	bn = 0
	gA = bn
	gB = bn
	gC = bn
	gD = bn
cM:
	cZ = l
	c0 = g
	c1 = gA
	c2 = gB
	c3 = gC
	c4 = gD
	c5 = 0
	c6 = 925
	goto bl
cK:
	cM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gk {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gk + 1
cP:
	gl = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gl {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gl + 1
cQ:
	gm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gm {
		goto aK
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gn
	if gn != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	aa = cM
	bm = cN
	gp = b + 160
	gq = 1
	goto cL
cO:
	ke = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kf = m.G32
	if ke == kf {
		goto cR
	}
	aH = l
	cQ = 0
	gI = b + 164
	gJ = -2147483647
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	L = Fn6235(m, aH, gI, gJ, 0)
	a = m.M
	Fn6160(m, cQ)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gK {
		goto aL
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gL
	if gL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aL:
	gM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gM {
		goto aM
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gN
	if gN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aM:
	if L == 0 {
		goto aF
	}
	kg = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[72])))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(kh)+76))
	if gP == 0 {
		goto cT
	}
	ki = m.T0[gP].(func(*base.Module, int32, int32, int32) int32)(m, c, gO, L)
	a = m.M
	gQ = ki
cU:
	if 0 <= gQ {
		goto cV
	}
	u = g
	v = L
	w = 924
	goto b
cR:
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gE {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gE + 1
cW:
	gF = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gF {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gF + 1
cX:
	gG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gG {
		goto aN
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gH
	if gH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aN:
	aH = cO
	cQ = cP
	gI = b + 160
	gJ = 2
	goto cS
cT:
	kj = m.Env.PyObject_SetAttr(m, c, gO, L)
	a = m.M
	gQ = kj
	goto cU
cV:
	gR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gR {
		goto aO
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gS
	if gS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	gT = m.G5
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < gU {
		aj = gT
		ak = g
		goto H
	}
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(gV))) = gU + 1
	aj = gV
	ak = g
	goto H
}
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cj, gI, b, c, gJ, gK, ck, gL, gM, gN, cl, gO, bz, gP, aq, cm int32
	var cn, gQ, gR, gS, co, n, gT, gU, bA, bB, cp, cq, cr, cs, ar, ct int32
	var cu, S, gV, cv, f, cw, cx, cy, cz, gW, gX, gY, gZ, cA, cB, cC int32
	var cD, J, cE, T, cF, g0, g1, g2, t, cG, cH, as, bC, e, cI, g3 int32
	var g4, cJ, cK, bc, cL, g5, bD, bd, cM, g6, bE, be, cN, g7, cO, bF int32
	var cP, cQ, at, g8, g9, ha, hb, bG, cR, cS, cT, hc, hd, he, bf, cU int32
	var bg, cV, bh, cW, bH, cX, cY, cZ, c0, bI, c1, au, av, aw, ax, c2 int32
	var c3, i, c4, c5, hf, hg, ay, U, bJ, hh, c6, K, hi, V, hj, az int32
	var hk, hl, c7, c8, c9, da, db, dc, dd, aA, aB, aC, aD, de, hm, bK int32
	var hn, aE, df, dg, ho, hp, hq, dh, o, hr, di, hs, dj, ht, hu, L int32
	var dk, dl, dm, hv, dn, do, dp, hw, hx, dq, hy, bL, hz, aF, dr, ds int32
	var hA, hB, hC, dt, du, hD, hE, u, hF, hG, bM, bN, dv, dw, dx, dy int32
	var dz, aG, dA, bO, hH, hI, bi, dB, dC, dD, dE, hJ, hK, W, hL, dF int32
	var dG, dH, bj, dI, hM, hN, hO, hP, hQ, dJ, aH, dK, dL, dM, dN, bP int32
	var dO, dP, dQ, dR, hR, hS, hT, dS, hU, hV, h, hW, dT, bQ, hX, dU int32
	var hY, hZ, N, h0, h1, h2, g, dV, dW, dX, h3, h4, h5, h6, dY, dZ int32
	var d0, O, d1, h7, d2, bR, h8, d3, h9, ia, p, aI, bS, j, d4, ib int32
	var ic, v, d5, id, d6, ie, d7, ig, ih, P, d8, d9, ii, ea, eb, ec int32
	var ij, ik, w, ed, il, im, bT, bU, ee, ef, eg, eh, bk, ei, X, ej int32
	var in, io, Q, ek, bl, el, em, en, eo, ep, eq, er, es, et, eu, ev int32
	var ip, iq, x, ir, is, bV, bW, ew, ex, ey, ez, bX, aJ, eA, eB, it int32
	var R, eC, eD, iu, iv, Y, eE, iw, ix, eF, eG, eH, eI, iy, eJ, bY int32
	var iz, eK, iA, iB, bZ, iC, iD, Z, iE, eL, eM, eN, eO, iF, iG, iH int32
	var iI, iJ, bm, eP, iK, iL, iM, iN, iO, eQ, aK, eR, eS, eT, eU, b0 int32
	var eV, eW, eX, eY, iP, eZ, iQ, iR, l, iS, e0, b1, iT, e1, iU, iV int32
	var y, iW, e2, b2, iX, e3, iY, iZ, q, e4, i0, e5, i1, e6, i2, i3 int32
	var aa, e7, e8, i4, i5, b3, b4, e9, fa, fb, fc, fd, b5, aL, fe, aM int32
	var ff, fg, fh, fi, fj, fk, fl, i6, z, i7, i8, b6, b7, fm, fn, fo int32
	var fp, aN, fq, fr, b8, i9, ja, jb, aO, fs, ft, fu, fv, fw, fx, b9 int32
	var fy, fz, fA, fB, jc, k, jd, fC, ca, je, fD, jf, jg, r, fE, fF int32
	var fG, jh, fH, ji, fI, jj, jk, A, fJ, fK, jl, fL, cb, jm, fM, jn int32
	var jo, s, fN, fO, fP, jp, fQ, jq, fR, jr, js, ab, fS, fT, jt, ju int32
	var cc, cd, fU, fV, fW, fX, fY, ac, aP, fZ, f0, aQ, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, jv, B, jw, jx, ce, cf, ga, gb, gc, gd, aR int32
	var ge, gf, cg, jy, jz, jA, aS, gg, gh, gi, gj, gk, gl, ch, gm, gn int32
	var gp, gq, jB, bn, bo, bp, bq, gr, gs, jC, jD, jE, jF, jG, br, bs int32
	var bt, gt, C, ad, ae, af, ag, gu, gv, bu, bv, bw, bx, by, ci, D int32
	var E, F, G, H, I, gw, gx, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, gy, gz, ah, ai, aj, ak, a3, a4, a5, a6, gA, gB, a7, a8, a9 int32
	var al, am, an, gC, gD, ba, bb, ao, ap, gE, gF, d, jH, gG, jI, gH int32
	_, _, _ = hb, he, jG
	cj = 0
	gI = m.G0
	b = gI - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gJ {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	default:
		gH = cj
	}
aP:
	m.G0 = b + 80
	return gH
g:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gH = jI
	goto aP
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto g
a:
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if jH == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	gG = m.G1
	Fn6255(m, gG+77054, d, gG+2714)
	a = m.M
	goto b
i:
	gE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gE {
		d = ao
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gF
	if gF != 0 {
		d = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = ao
	goto a
j:
	if bb == 0 {
		d = ba
		goto a
	}
	ao = ba
	ap = bb
	goto i
k:
	gC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gC {
		ba = al
		bb = an
		goto j
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gD
	if gD != 0 {
		ba = al
		bb = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ba = al
	bb = an
	goto j
l:
	if a8 == 0 {
		ba = a7
		bb = a9
		goto j
	}
	al = a7
	am = a8
	an = a9
	goto k
u:
	gA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gA {
		a7 = a4
		a8 = a5
		a9 = a6
		goto l
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gB
	if gB != 0 {
		a7 = a4
		a8 = a5
		a9 = a6
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	a7 = a4
	a8 = a5
	a9 = a6
	goto l
h:
	if ah == 0 {
		a7 = ai
		a8 = aj
		a9 = ak
		goto l
	}
	a3 = ah
	a4 = ai
	a5 = aj
	a6 = ak
	goto u
v:
	gy = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gy {
		ah = aY
		ai = aZ
		aj = a1
		ak = a2
		goto h
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gz
	if gz != 0 {
		ah = aY
		ai = aZ
		aj = a1
		ak = a2
		goto h
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ah = aY
	ai = aZ
	aj = a1
	ak = a2
	goto h
m:
	if aV == 0 {
		ah = aT
		ai = aU
		aj = aW
		ak = aX
		goto h
	}
	aY = aT
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
	goto v
e:
	gw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gw {
		aT = D
		aU = F
		aV = G
		aW = H
		aX = I
		goto m
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gx
	if gx != 0 {
		aT = D
		aU = F
		aV = G
		aW = H
		aX = I
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aT = D
	aU = F
	aV = G
	aW = H
	aX = I
	goto m
w:
	ci = 0
	if bv == ci {
		aT = bu
		aU = bw
		aV = bx
		aW = ci
		aX = by
		goto m
	}
	D = bu
	E = bv
	F = bw
	G = bx
	H = ci
	I = by
	goto e
f:
	gu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gu {
		goto B
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gv
	if gv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	bu = 0
	bv = ag
	bw = ad
	bx = ae
	by = af
	goto w
n:
	gt = 0
	C = br
	ad = bs
	ae = gt
	af = gt
	ag = bt
	goto f
o:
	gr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gr {
		goto C
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gs
	if gs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	jC = Fn6738(m)
	a = m.M
	if jC != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo
	jD = m.G1
	jE = m.G34
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_Format(m, jF, jD+55638, b+32)
	a = m.M
aQ:
	bu = bn
	bv = U
	bw = 2099
	bx = bp
	by = 0
	goto w
aR:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
p:
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < gq {
		goto b
	}
	jB = m.G5
	*(*int32)(unsafe.Add(a, uint32(jB))) = gq + 1
	goto b
x:
	jd = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[77])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+44))
	je = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fD == 0 {
		goto aS
	}
	jf = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, ca, fC)
	a = m.M
	r = jf
aT:
	fE = 2104
	fF = 0
	if r != 0 {
		goto aU
	}
	fG = 0
	aY = fG
	aZ = fE
	a0 = k
	a1 = fG
	a2 = fF
	goto v
aV:
	C = w
	ad = 2113
	ae = bk
	af = X
	ag = j
	goto f
aW:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto g
q:
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < fB {
		goto b
	}
	jc = m.G5
	*(*int32)(unsafe.Add(a, uint32(jc))) = fB + 1
	goto b
D:
	eZ = 2129
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[76])))
	l = Fn6228(m, iR)
	a = m.M
	if l == 0 {
		d = eZ
		goto a
	}
	iS = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[81])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iT = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if e1 == 0 {
		goto aX
	}
	iU = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, b1, e0)
	a = m.M
	y = iU
aY:
	if y != 0 {
		goto aZ
	}
	ao = 2130
	ap = l
	goto i
a0:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto g
r:
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < eY {
		goto b
	}
	iP = m.G5
	*(*int32)(unsafe.Add(a, uint32(iP))) = eY + 1
	goto b
a1:
	hS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hT = m.G5
	if hS == hT {
		goto D
	}
	dS = 2113
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[82])))
	h = Fn6228(m, hV)
	a = m.M
	if h == 0 {
		d = dS
		goto a
	}
	hW = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[83])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if dU == 0 {
		goto a2
	}
	hY = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, bQ, dT)
	a = m.M
	N = hY
a3:
	if N != 0 {
		goto a4
	}
	ao = 2115
	ap = h
	goto i
a5:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto g
s:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < dR {
		goto b
	}
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(hR))) = dR + 1
	goto b
y:
	gT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gU = m.G32
	if gT == gU {
		goto a6
	}
	ar = n
	ct = b + 52
	cu = -2147483647
	S = 0
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	gV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gV
	cv = 0
	f = Fn6235(m, ar, ct, cu, cv)
	a = m.M
	if S == cv {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	cy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	if f != 0 {
		goto a8
	}
	d = 2099
	goto a
aO:
	if l2 != 0 {
		goto q
	}
	d = 2132
	goto a
aN:
	if l2 != 0 {
		goto r
	}
	d = 2125
	goto a
aM:
	if l2 != 0 {
		goto s
	}
	d = 2110
	goto a
aL:
	if l2 != 0 {
		goto p
	}
	d = 2106
	goto a
aK:
	gK = m.G5
	if l2 == gK {
		goto a9
	}
	ck = 2096
	if l2 == 0 {
		d = ck
		goto a
	}
	gL = m.G1
	gM = m.G16
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.Env.PyErr_SetString(m, gN, gL+68209)
	a = m.M
	d = ck
	goto a
a9:
	cl = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[57])))
	bz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[73])))
	gP = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gO, bz, gP)
	a = m.M
	if aq == 0 {
		goto ba
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cm {
		n = aq
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm + 1
	n = aq
	goto y
ba:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto F
	}
	gQ = m.G20
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, cn, gR)
	a = m.M
	if gS != 0 {
		goto bb
	}
	d = 2099
	goto a
F:
	co = Fn6258(m, bz)
	a = m.M
	if co != 0 {
		n = co
		goto y
	}
	d = 2099
	goto a
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cp {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cp + 1
bc:
	cq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cq {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cq + 1
bd:
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	ar = bA
	ct = b + 48
	cu = 2
	S = bB
	goto a7
a8:
	gW = m.G26
	if f == gW {
		goto H
	}
	gX = m.G14
	if f == gX {
		goto H
	}
	gY = m.G5
	if f != gY {
		goto be
	}
H:
	gZ = m.G26
	cD = base.B2i32(f == gZ)
bf:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD != 0 {
		goto bg
	}
	if 1073741823 < J {
		goto I
	}
	cE = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	if cE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cF {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cF + 1
bh:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	t = m.Env.PyObject_VectorcallMethod(m, g2, b+48, int32(-2147483646), int32(0))
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto J
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if t != 0 {
		goto bi
	}
	d = 2101
	goto a
be:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cA <= cB {
		cD = cB
		goto bf
	}
	cC = 0
	bu = cA
	bv = f
	bw = 2099
	bx = cC
	by = cC
	goto w
c:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g3 = m.G13
	if cI == g3 {
		goto bj
	}
	g4 = m.G11
	if cI != g4 {
		goto bk
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cJ != 4 {
		at = cJ
		goto K
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cL {
		bD = cK
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cL + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bD = g5
bl:
	bd = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cM {
		bE = bD
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cM + 1
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = g6
bm:
	be = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cN {
		cO = bE
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cN + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cO = g7
bn:
	bF = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if cP <= 1073741823 {
		cY = bd
		cZ = cP
		c0 = be
		bI = bF
		c1 = bc
		goto L
	}
	au = bd
	av = be
	aw = bF
	ax = bc
M:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		aA = au
		aB = av
		aC = aw
		aD = ax
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 == 0 {
		c9 = au
		da = e
		db = av
		dc = aw
		dd = ax
		goto N
	}
	aA = au
	aB = av
	aC = aw
	aD = ax
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	de = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[57])))
	bK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[74])))
	hn = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bK, hn)
	a = m.M
	if aE == 0 {
		goto bo
	}
	df = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < df {
		o = aE
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = df + 1
	o = aE
O:
	hr = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[75])))
	hs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dj == 0 {
		goto bp
	}
	ht = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, o, di)
	a = m.M
	L = ht
bq:
	if L != 0 {
		goto br
	}
	br = o
	bs = 2102
	bt = 0
	goto n
P:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	e = bC
	goto c
bi:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		e = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
	if as == 1073741823 {
		e = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		e = t
		goto c
	}
	bC = t
	goto P
bg:
	if 1073741823 < J {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	if J == 1073741823 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J == 0 {
		bC = f
		goto P
	}
	e = f
	goto c
N:
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	aA = c9
	aB = db
	aC = dc
	aD = dd
	goto t
bs:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto Q
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(hg)+112))
	U = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if U != 0 {
		goto bt
	}
	bJ = 0
	bn = bJ
	bo = hf + 29060
	bp = bJ
	bq = bJ
	goto o
R:
	br = e
	bs = 2099
	bt = 0
	goto n
bk:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto bs
	}
	goto R
L:
	*(*int32)(unsafe.Add(a, uint32(bI))) = cZ + 1
	au = cY
	av = c0
	aw = bI
	ax = c1
	goto M
bu:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cU + 1
bv:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cV {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cV + 1
bw:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cW {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cW + 1
bx:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= cX {
		au = bg
		av = bh
		aw = bH
		ax = bf
		goto M
	}
	cY = bg
	cZ = cX
	c0 = bh
	bI = bH
	c1 = bf
	goto L
K:
	if at < 5 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	g8 = m.G1
	g9 = m.G34
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, g8+106600, b)
	a = m.M
	goto R
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cQ == 4 {
		goto bu
	}
	at = cQ
	goto K
by:
	bG = 0
	cR = 2099
	if at < bG {
		br = e
		bs = cR
		bt = bG
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	cS = m.G1
	if at == 1 {
		goto bz
	}
	cT = 29060
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS + cT
	hc = m.G34
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, cS+55638, b+16)
	a = m.M
	br = e
	bs = cR
	bt = bG
	goto n
bz:
	cT = 107136
	goto bA
bt:
	hh = m.G1
	c6 = 0
	K = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K == 0 {
		bn = 0
		bo = hh + 107136
		bp = c6
		bq = 1
		goto o
	}
	hi = m.G1
	V = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if V == 0 {
		bn = K
		bo = hi + 29060
		bp = c6
		bq = 2
		goto o
	}
	hj = m.G1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if az == 0 {
		bn = K
		bo = hj + 29060
		bp = V
		bq = 3
		goto o
	}
	hk = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hl = Fn6741(m, hk, 4)
	a = m.M
	if !(0 <= hl) {
		D = K
		E = U
		F = 2099
		G = V
		H = az
		I = i
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c7 {
		aA = K
		aB = V
		aC = az
		aD = U
		goto t
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c8
	if c8 != 0 {
		aA = K
		aB = V
		aC = az
		aD = U
		goto t
	}
	c9 = K
	da = i
	db = V
	dc = az
	dd = U
	goto N
bo:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto S
	}
	ho = m.G20
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dg, hp)
	a = m.M
	if hq != 0 {
		goto bB
	}
	d = 2102
	goto a
S:
	dh = Fn6258(m, bK)
	a = m.M
	if dh != 0 {
		o = dh
		goto O
	}
	d = 2102
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
bp:
	hu = m.Env.PyObject_GetAttr(m, o, di)
	a = m.M
	L = hu
	goto bq
br:
	dk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dk {
		goto T
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dl
	if dl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	dm = 0
	hv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dn = Fn6847(m, hv, L)
	a = m.M
	if !(dm <= dn) {
		al = 2102
		am = L
		an = dm
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < do {
		goto U
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dp
	if dp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	if dn != 0 {
		goto bC
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hx = m.G5
	if hw != hx {
		goto bD
	}
bC:
	dq = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[57])))
	bL = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[76])))
	hz = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bL, hz)
	a = m.M
	if aF == 0 {
		goto bE
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dr {
		k = aF
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dr + 1
	k = aF
	goto x
bD:
	du = 2108
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[85])))
	u = Fn6228(m, hE)
	a = m.M
	if u == 0 {
		d = du
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hG = m.G32
	if hF == hG {
		goto bF
	}
	dz = b + 52
	aG = u
	dA = -2147483646
	bO = 0
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	hH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hI
	bi = Fn6235(m, aG, dz, dA, 0)
	a = m.M
	Fn6160(m, bO)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dB {
		goto V
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dC
	if dC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
V:
	if bi == 0 {
		d = du
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dD {
		goto W
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dE
	if dE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
W:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[86])))
	W = Fn6228(m, hK)
	a = m.M
	if W != 0 {
		goto bH
	}
	d = 2109
	goto a
bE:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto X
	}
	hA = m.G20
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, ds, hB)
	a = m.M
	if hC != 0 {
		goto bI
	}
	d = 2103
	goto a
X:
	dt = Fn6258(m, bL)
	a = m.M
	if dt != 0 {
		k = dt
		goto x
	}
	d = 2103
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dv + 1
bJ:
	dw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dw {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dw + 1
bK:
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dx {
		goto Y
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dy
	if dy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	dz = b + 48
	aG = bM
	dA = 3
	bO = bN
	goto bG
bH:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dF = m.Env.PyObject_IsInstance(m, hL, W)
	a = m.M
	if dF == -1 {
		al = 2109
		am = W
		an = 0
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto Z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if dH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	if dF == 0 {
		goto a1
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dI {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dI + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bj
	hM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hO
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[81])))
	dJ = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hQ, b+48, int32(-2147483644), dJ)
	a = m.M
	Fn6160(m, bj)
	a = m.M
	dK = 2110
	if aH == dJ {
		d = dK
		goto a
	}
	dL = Fn6701(m, l0, aH, b+76)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dM {
		goto aa
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dN
	if dN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aa:
	if dL == 1 {
		goto a5
	}
	if dL != 0 {
		d = dK
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dO = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dO {
		goto s
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = dP
	if dP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto s
a2:
	hZ = m.Env.PyObject_GetAttr(m, bQ, dT)
	a = m.M
	N = hZ
	goto a3
a4:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[63])))
	h2 = m.G5
	g = Fn6733(m, N, h1, h2)
	a = m.M
	if g == 0 {
		dV = 0
		C = N
		ad = 2115
		ae = dV
		af = h
		ag = dV
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		goto ab
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	h3 = m.G26
	if g == h3 {
		goto ac
	}
	h4 = m.G14
	if g == h4 {
		goto ac
	}
	h5 = m.G5
	if g != h5 {
		goto bM
	}
ac:
	h6 = m.G26
	d0 = base.B2i32(g == h6)
bN:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if d0 != 0 {
		goto bO
	}
	if 1073741823 < O {
		goto ad
	}
	d1 = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	h7 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[63])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if d3 == 0 {
		goto bP
	}
	h9 = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, bR, d2)
	a = m.M
	p = h9
bQ:
	if p != 0 {
		goto bR
	}
	ao = 2116
	ap = h
	goto i
bM:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto bN
	}
	ah = g
	ai = 2115
	aj = dY
	ak = h
	goto h
d:
	d4 = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[87])))
	v = Fn6228(m, ic)
	a = m.M
	if v != 0 {
		goto bS
	}
	d5 = 0
	D = d5
	E = j
	F = 2117
	G = d5
	H = d4
	I = h
	goto e
ae:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	j = bS
	goto d
bR:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		j = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aI + 1
	if aI == 1073741823 {
		j = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		j = p
		goto d
	}
	bS = p
	goto ae
bO:
	if 1073741823 < O {
		j = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	if O == 1073741823 {
		j = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O == 0 {
		bS = g
		goto ae
	}
	j = g
	goto d
bP:
	ia = m.Env.PyObject_GetAttr(m, bR, d2)
	a = m.M
	p = ia
	goto bQ
bS:
	id = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[88])))
	ie = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if d7 == 0 {
		goto bT
	}
	ig = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, v, d6)
	a = m.M
	P = ig
bU:
	if P != 0 {
		goto bV
	}
	D = v
	E = j
	F = 2117
	G = 0
	H = d4
	I = h
	goto e
bT:
	ih = m.Env.PyObject_GetAttr(m, v, d6)
	a = m.M
	P = ih
	goto bU
bV:
	d8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d8 {
		goto af
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d9
	if d9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ea = m.Env.PyObject_IsInstance(m, ii, P)
	a = m.M
	if ea == -1 {
		C = P
		ad = 2117
		ae = 0
		af = h
		ag = j
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eb {
		goto ag
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ec
	if ec != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	ij = m.G14
	ik = m.G26
	if ea != 0 {
		goto bW
	}
	w = ij
bX:
	ed = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ed {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ed + 1
bY:
	il = *(*int32)(unsafe.Add(a, uint32(h)+4))
	im = m.G32
	if il == im {
		goto bZ
	}
	bk = 0
	ei = b + 48 | 4
	X = h
	ej = -2147483648
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	in = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = in
	io = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[89])))
	if Q == 0 {
		goto aV
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ek {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ek + 1
b1:
	bl = m.Env.PyObject_Vectorcall(m, X, ei, ej, Q)
	a = m.M
	Fn6160(m, bk)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < el {
		goto ah
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = em
	if em != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < en {
		goto ai
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	ep = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ep {
		goto aj
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eq
	if eq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aj:
	er = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < er {
		goto ak
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = es
	if es != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ak:
	if bl == 0 {
		d = dS
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < et {
		goto al
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eu
	if eu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
al:
	ev = 2119
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[90])))
	x = Fn6228(m, iq)
	a = m.M
	if x == 0 {
		d = ev
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(x)+4))
	is = m.G32
	if ir == is {
		goto b2
	}
	bX = 0
	aJ = x
	eA = -2147483647
	eB = b + 52
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX
	it = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = it
	R = Fn6235(m, aJ, eB, eA, 0)
	a = m.M
	Fn6160(m, bX)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		goto am
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	if R == 0 {
		d = ev
		goto a
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[91])))
	Y = Fn6228(m, iv)
	a = m.M
	if Y != 0 {
		goto b4
	}
	al = 2119
	am = R
	an = 0
	goto k
bW:
	w = ik
	goto bX
bZ:
	bT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ee {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ee + 1
b5:
	ef = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ef {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ef + 1
b6:
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	bk = bU
	ei = b + 48
	X = bT
	ej = 1
	goto b0
b2:
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ew {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ew + 1
b7:
	ex = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ex {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ex + 1
b8:
	ey = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ey {
		goto ao
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ez
	if ez != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	bX = bW
	aJ = bV
	eA = 2
	eB = b + 48
	goto b3
b4:
	eE = 0
	iw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ix = m.Env.PyObject_SetItem(m, R, Y, iw)
	a = m.M
	if !(eE <= ix) {
		a3 = Y
		a4 = 2119
		a5 = R
		a6 = eE
		goto u
	}
	eF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eF {
		goto ap
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eG
	if eG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	eH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eH {
		goto aq
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eI
	if eI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	iy = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[92])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iz = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if eK == 0 {
		goto b9
	}
	iA = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, bY, eJ)
	a = m.M
	bZ = iA
ca:
	if bZ != 0 {
		goto cb
	}
	d = 2122
	goto a
b9:
	iB = m.Env.PyObject_GetAttr(m, bY, eJ)
	a = m.M
	bZ = iB
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bZ
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[93])))
	Z = Fn6228(m, iD)
	a = m.M
	if Z == 0 {
		d = 2123
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eL = m.Env.PyObject_IsInstance(m, iE, Z)
	a = m.M
	if eL == -1 {
		eM = 0
		a3 = Z
		a4 = 2123
		a5 = eM
		a6 = eM
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eN {
		goto ar
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eO
	if eO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	if eL == 0 {
		goto D
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[94])))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iJ = m.Env.PyObject_SetItem(m, iG, iH, iI)
	a = m.M
	if !(0 <= iJ) {
		d = 2124
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eP {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eP + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	iK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iM
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[81])))
	eQ = 0
	aK = m.Env.PyObject_VectorcallMethod(m, iO, b+48, int32(-2147483644), eQ)
	a = m.M
	Fn6160(m, bm)
	a = m.M
	eR = 2125
	if aK == eQ {
		d = eR
		goto a
	}
	eS = Fn6701(m, l0, aK, b+76)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eT {
		goto as
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eU
	if eU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
as:
	if eS == 1 {
		goto a0
	}
	if eS != 0 {
		d = eR
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eV {
		goto r
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = eW
	if eW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto r
aX:
	iV = m.Env.PyObject_GetAttr(m, b1, e0)
	a = m.M
	y = iV
	goto aY
aZ:
	iW = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[79])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iX = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if e3 == 0 {
		goto cd
	}
	iY = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, b2, e2)
	a = m.M
	q = iY
ce:
	e4 = 0
	if q != 0 {
		goto cf
	}
	C = y
	ad = 2130
	ae = e4
	af = l
	ag = 0
	goto f
cd:
	iZ = m.Env.PyObject_GetAttr(m, b2, e2)
	a = m.M
	q = iZ
	goto ce
cf:
	i0 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[80])))
	i1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if e6 == 0 {
		goto cg
	}
	i2 = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, q, e5)
	a = m.M
	aa = i2
ch:
	if aa != 0 {
		goto ci
	}
	C = y
	ad = 2130
	ae = e4
	af = l
	ag = q
	goto f
cg:
	i3 = m.Env.PyObject_GetAttr(m, q, e5)
	a = m.M
	aa = i3
	goto ch
ci:
	e7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e7 {
		goto at
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e8
	if e8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	i4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i5 = m.G32
	if i4 == i5 {
		goto cj
	}
	fd = b + 52
	b5 = 0
	aL = l
	fe = -2147483646
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aM = Fn6235(m, aL, fd, fe, 0)
	a = m.M
	Fn6160(m, b5)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto au
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	fh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fh {
		goto av
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fi
	if fi != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	fj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fj {
		goto aw
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fk
	if fk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aw:
	if aM == 0 {
		d = eZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	fl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fl {
		z = aM
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fl + 1
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = i6
cl:
	i7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i8 = m.G32
	if i7 == i8 {
		goto cm
	}
	aN = z
	fq = b + 48 | 4
	fr = -2147483645
	b8 = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jb
	aO = Fn6235(m, aN, fq, fr, 0)
	a = m.M
	Fn6160(m, b8)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto ax
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ax:
	fu = 2132
	if aO == 0 {
		d = fu
		goto a
	}
	fv = Fn6701(m, l0, aO, b+76)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fw {
		goto ay
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fx
	if fx != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ay:
	if fv == 1 {
		goto aW
	}
	if fv != 0 {
		d = fu
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fy = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fy {
		goto q
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = fz
	if fz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto q
cj:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < e9 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = e9 + 1
co:
	fa = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fa {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fa + 1
cp:
	fb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fb {
		goto az
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fc
	if fc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
az:
	fd = b + 48
	b5 = b4
	aL = b3
	fe = 3
	goto ck
cm:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fm {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fm + 1
cq:
	fn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fn {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fn + 1
cr:
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aA:
	aN = b6
	fq = b + 48
	fr = 4
	b8 = b7
	goto cn
aS:
	jg = m.Env.PyObject_GetAttr(m, ca, fC)
	a = m.M
	r = jg
	goto aT
aU:
	jh = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[78])))
	ji = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if fI == 0 {
		goto cs
	}
	jj = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, r, fH)
	a = m.M
	A = jj
ct:
	if A != 0 {
		goto cu
	}
	aY = r
	aZ = fE
	a0 = k
	a1 = 0
	a2 = fF
	goto v
cs:
	jk = m.Env.PyObject_GetAttr(m, r, fH)
	a = m.M
	A = jk
	goto ct
cu:
	fJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fJ {
		goto aB
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fK
	if fK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	jl = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[79])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jm = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if fM == 0 {
		goto cv
	}
	jn = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, cb, fL)
	a = m.M
	s = jn
cw:
	fN = 0
	fO = 2104
	if s != 0 {
		goto cx
	}
	fP = 0
	D = fP
	E = A
	F = fO
	G = k
	H = fP
	I = fN
	goto e
cv:
	jo = m.Env.PyObject_GetAttr(m, cb, fL)
	a = m.M
	s = jo
	goto cw
cx:
	jp = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[80])))
	jq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if fR == 0 {
		goto cy
	}
	jr = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, s, fQ)
	a = m.M
	ab = jr
cz:
	if ab != 0 {
		goto cA
	}
	D = s
	E = A
	F = fO
	G = k
	H = 0
	I = fN
	goto e
cy:
	js = m.Env.PyObject_GetAttr(m, s, fQ)
	a = m.M
	ab = js
	goto cz
cA:
	fS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aC:
	jt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ju = m.G32
	if jt == ju {
		goto cB
	}
	fY = b + 52
	ac = 0
	aP = k
	fZ = -2147483646
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	f0 = 0
	aQ = Fn6235(m, aP, fY, fZ, f0)
	a = m.M
	if ac == f0 {
		goto A
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f1 {
		goto A
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f2
	if f2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	f3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f3 {
		goto aD
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f4
	if f4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	f5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f5 {
		goto aE
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f6
	if f6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aE:
	f7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aF:
	if aQ != 0 {
		goto cD
	}
	d = 2103
	goto a
cB:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fU {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fU + 1
cE:
	fV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fV + 1
cF:
	fW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fW {
		goto aG
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fX
	if fX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aG:
	fY = b + 48
	ac = cd
	aP = cc
	fZ = 3
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aQ
	f9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f9 {
		B = aQ
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f9 + 1
	jv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = jv
cG:
	jw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jx = m.G32
	if jw == jx {
		goto cH
	}
	aR = B
	ge = b + 48 | 4
	gf = -2147483645
	cg = 0
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg
	jy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jA
	aS = Fn6235(m, aR, ge, gf, 0)
	a = m.M
	Fn6160(m, cg)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gg {
		goto aH
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gh
	if gh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aH:
	gi = 2106
	if aS == 0 {
		d = gi
		goto a
	}
	gj = Fn6701(m, l0, aS, b+76)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gk {
		goto aI
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gl
	if gl != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aI:
	if gj == 1 {
		goto aR
	}
	if gj != 0 {
		d = gi
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	goto p
cH:
	ce = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ga {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ga + 1
cJ:
	gb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gb {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gb + 1
cK:
	gc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gc {
		goto aJ
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gd
	if gd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aJ:
	aR = ce
	ge = b + 48
	gf = 4
	cg = cf
	goto cI
}
func Fn8031(m *base.Module, l0 int32) int32 {
	a := m.M
	var e6, g, e7, bA, e8, e9, fa, bB, bC, aJ, aZ, bD, bE, bF, bG, bH int32
	var bI, a0, fb, fc, fd, fe, a1, bJ, a2, bK, ff, bL, a3, fg, bM, fh int32
	var bN, bO, bP, bQ, bR, bS, bT, a4, n, am, bU, bV, a5, fi, fj, O int32
	var aK, I, fk, fl, bW, bX, fm, bY, bZ, a6, an, fn, fo, a7, aL, a8 int32
	var a9, aM, aN, ba, aO, bb, bc, fp, fq, b0, b1, aP, fr, aQ, b2, b3 int32
	var fs, b4, b5, ft, J, b6, fu, b7, fv, b8, fw, b9, fx, ca, fy, cb int32
	var fz, cc, cd, ce, bd, P, Q, fA, fB, fC, cf, fD, cg, fE, ch, fF int32
	var ci, fG, cj, fH, ck, cl, fI, ao, ap, cm, cn, co, cp, cq, fJ, cr int32
	var fK, fL, fM, fN, cs, aq, ct, cu, cv, cw, fO, fP, cx, fQ, fR, fS int32
	var fT, be, fU, fV, fW, fX, bf, fY, fZ, cy, f0, f1, z, bg, f2, f3 int32
	var f4, f5, R, f6, f7, S, cz, f8, f9, ga, cA, cB, T, ar, gb, gc int32
	var U, cC, gd, ge, gf, cD, cE, aR, gg, gh, gi, aS, cF, gj, o, bh int32
	var cG, cH, V, cI, W, gk, gl, gm, cJ, cK, X, gn, gp, gq, cL, cM int32
	var Y, gr, gs, gt, cN, cO, cP, cQ, as, gu, gv, Z, cR, gw, gx, gy int32
	var cS, cT, at, gz, gA, gB, gC, bi, gD, k, aT, cU, cV, cW, B, cX int32
	var aa, gE, gF, gG, cY, cZ, ab, gH, gI, gJ, c0, c1, ac, gK, gL, gM int32
	var c2, c3, ad, gN, gO, gP, c4, c5, c6, c7, c8, bj, gQ, w, c9, da int32
	var aU, db, ae, gR, gS, gT, dc, dd, af, gU, gV, gW, de, df, dg, dh int32
	var bk, gX, gY, bl, gZ, x, di, dj, aV, dk, ag, g0, g1, g2, dl, dm int32
	var ah, g3, g4, g5, dn, do, dp, dq, dr, g6, bm, ds, g7, K, dt, g8 int32
	var du, ai, g9, ha, hb, dv, dw, dx, dy, bn, hc, s, hd, he, L, dz int32
	var hf, dA, aj, hg, hh, hi, dB, dC, dD, dE, hj, hk, y, hl, hm, hn int32
	var ho, dF, dG, dH, dI, dJ, bo, hp, hq, dK, hr, N, dL, hs, dM, ak int32
	var ht, hu, hv, dN, dO, dP, dQ, t, dR, bp, dS, hw, hx, hy, dT, hz int32
	var hA, hB, au, hC, hD, hE, hF, C, hG, av, dU, hH, hI, hJ, dV, dW int32
	var u, bq, dX, hK, hL, hM, dY, hN, hO, hP, aw, hQ, hR, hS, hT, D int32
	var hU, ax, dZ, d0, hV, hW, hX, d1, d2, br, hY, hZ, h0, h1, h, d3 int32
	var A, d4, h2, h3, h4, d5, d6, h5, h6, h7, d7, d8, h8, h9, ia, d9 int32
	var ea, ib, ic, id, eb, ec, ie, ig, ih, ed, ee, ii, ij, ik, ef, il int32
	var im, in, ay, io, ip, iq, ir, p, is, it, iu, eg, eh, iv, iw, ei int32
	var ix, iy, az, ej, iz, iA, iB, ek, el, l, aA, em, iC, iD, iE, en int32
	var iF, iG, iH, eo, iI, iJ, iK, ep, iL, iM, iN, aB, iO, iP, iQ, iR int32
	var E, iS, aC, eq, er, iT, iU, iV, es, et, v, eu, bs, ev, iW, iX int32
	var iY, ew, iZ, i0, i1, aD, i2, i3, i4, i5, F, i6, aE, ex, i7, i8 int32
	var i9, ey, ez, q, aW, eA, ja, jb, jc, eB, jd, je, jf, eC, jg, jh int32
	var ji, aF, jj, jk, jl, jm, G, jn, aG, eD, eE, jo, jp, jq, eF, eG int32
	var r, eH, aX, eI, jr, js, jt, eJ, eK, ju, jv, jw, eL, jx, jy, jz int32
	var aH, jA, jB, jC, jD, H, jE, aI, eM, jF, jG, jH, eN, eO, al, eP int32
	var jI, jJ, jK, eQ, eR, b, c, d, eS, eT, i, j, bt, eU, eV, eW int32
	var bu, bv, eX, eY, jL, jM, jN, bw, bx, eZ, e0, e, f, jO, e1, jP int32
	var jQ, by, e2, aY, jR, e3, e4, jS, jT, jU, jV, jW, jX, e5, bz int32
	var jY int64
	_, _, _, _, _, _, _, _ = ff, hG, hU, is, iS, i6, jn, jE
	e6 = m.G0
	g = e6 - 256
	m.G0 = g
	e7 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[95])))
	if bA == 0 {
		goto ae
	}
	if bA != l0 {
		goto af
	}
	bz = 0
p:
	m.G0 = g + 256
	return bz
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bB + 1
ag:
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[95]))) = l0
	aJ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[96]))) = aJ
	aZ = 0
	if aJ != 0 {
		goto ah
	}
	e = aZ
	f = 1
b:
	jO = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[95])))
	if e1 == 0 {
		goto ai
	}
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[96])))
	if e^1|base.B2i32(jQ == 0) != 0 {
		aY = e1
		goto aj
	}
	by = m.G1
	Fn8042(m, by+21986, f, by+1882)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[95])))
	if e2 == 0 {
		goto e
	}
	aY = e2
aj:
	jR = m.G1
	*(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[95]))) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e3 {
		goto e
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e4
	if e4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
e:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[95])))
	if jX != 0 {
		goto ak
	}
	e5 = -1
al:
	bz = e5
	goto p
af:
	e8 = m.G1
	e9 = m.G6
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	m.Env.PyErr_SetString(m, fa, e8+102255)
	a = m.M
	bz = -1
	goto p
ah:
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bD + 1
am:
	bE = m.G1
	bF = m.Env.PyImport_AddModuleRef(m, bE+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[97]))) = bF
	if bF == 0 {
		e = aZ
		f = 1
		goto b
	}
	bG = m.G1
	bH = m.Env.PyImport_AddModuleRef(m, bG+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[98]))) = bH
	if bH == 0 {
		e = aZ
		f = 1
		goto b
	}
	bI = 0
	a0 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[95])))
	fc = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[97])))
	fd = m.Env.PyObject_SetAttrString(m, fb, a0+88284, fc)
	a = m.M
	if !(bI <= fd) {
		e = bI
		f = 1
		goto b
	}
	fe = m.G7
	a1 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if a1&-65536 == 51314688 {
		goto an
	}
	bJ = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(a1) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(a1)>>(uint(bJ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = a2 + 21991
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = a2 + 57881
	bK = g + 48
	ff = m.Env.PyOS_snprintf(m, bK, int32(200), a2+79303, g+bJ)
	a = m.M
	bL = 1
	a3 = 0
	fg = m.Env.PyErr_WarnEx(m, a3, bK, bL)
	a = m.M
	if fg < a3 {
		e = a3
		f = bL
		goto b
	}
an:
	bM = 0
	fh = m.G1
	bN = m.Env.PyTuple_New(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[99]))) = bN
	if bN == 0 {
		e = bM
		f = 1
		goto b
	}
	bO = 0
	bP = m.G1
	bQ = m.Env.PyBytes_FromStringAndSize(m, bP+107136, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[100]))) = bQ
	if bQ == 0 {
		e = bO
		f = 1
		goto b
	}
	bR = 0
	bS = m.G1
	bT = m.Env.PyUnicode_FromStringAndSize(m, bS+107136, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[101]))) = bT
	if bT == 0 {
		e = bR
		f = 1
		goto b
	}
	a4 = 0
	n = m.Env.PyBytes_FromStringAndSize(m, a4, int32(2397))
	a = m.M
	if n == a4 {
		e = a4
		f = 1
		goto b
	}
	am = n + 16
	bU = 0
	bV = bU
	a5 = bU
ao:
	fi = m.G1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi+447616+a5))))
	O = bV
	aK = fj | 65280
	I = a5 + 1
ap:
	if aK&1 == 0 {
		goto aq
	}
	fk = m.G1
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(fk+447616+I))))
	*(*uint8)(unsafe.Add(a, uint32(am+O))) = uint8(fl)
	bW = 1
	aM = O + bW
	aN = I + bW
ar:
	if 2397 <= uint32(aM) {
		goto as
	}
	if aK&512 == 0 {
		bV = aM
		a5 = aN
		goto ao
	}
	O = aM
	aK = int32(uint32(aK) >> 1)
	I = aN
	goto ap
as:
	if aN != 1774 {
		goto at
	}
	ba = 0
	aO = ba
	bb = ba
	bc = ba
au:
	fp = m.G1
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(fp+447152+aO))))
	b0 = fq & 511
	b1 = 0
	aP = m.Env.PyUnicode_DecodeUTF8(m, am+bb, b0, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aP
	if aP == b1 {
		aQ = aP
		goto q
	}
	if uint32(bc) < 28 {
		aQ = aP
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(g)+48))
	aQ = fr
q:
	if aQ != 0 {
		goto av
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	e = 0
	f = 1
	goto b
aq:
	bX = I + 2
	fm = m.G1
	bY = fm + 447616 + I
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	a6 = bZ & 255
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bY+1))))
	if bZ <= -1 {
		goto aw
	}
	a7 = bX
	aL = an
	a8 = a6
s:
	a9 = aL + 3
	if a9 == 0 {
		goto ax
	}
	base.MemoryCopy(m, am+O, am+(O-(a8+aL))+-3, a9)
ax:
	aM = a9 + O
	aN = a7
	goto ar
aw:
	if !(base.I32_extend8_s(an) < 0) {
		a7 = bX
		aL = an & 31
		a8 = an<<2&384 + a6
		goto s
	}
	fn = m.G1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn+447616+I+2))))
	a7 = I + 3
	aL = fo
	a8 = an<<7&16256 + a6
	goto s
at:
	jL = m.G1
	jM = m.G6
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	m.Env.PyErr_SetString(m, jN, jL+77807)
	a = m.M
	bw = 0
	bx = 1
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eZ {
		e = bw
		f = bx
		goto b
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e0
	if e0 != 0 {
		e = bw
		f = bx
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = bw
	f = bx
	goto b
ay:
	ft = m.G1
	J = am + b4
	b6 = m.Env.PyBytes_FromStringAndSize(m, J, int32(135))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[102]))) = b6
	if b6 == 0 {
		goto f
	}
	fu = m.G1
	b7 = m.Env.PyBytes_FromStringAndSize(m, J+135, int32(84))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[103]))) = b7
	if b7 == 0 {
		goto f
	}
	fv = m.G1
	b8 = m.Env.PyBytes_FromStringAndSize(m, J+219, int32(49))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[104]))) = b8
	if b8 == 0 {
		goto f
	}
	fw = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, J+268, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[105]))) = b9
	if b9 == 0 {
		goto f
	}
	fx = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, J+346, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[106]))) = ca
	if ca == 0 {
		goto f
	}
	fy = m.G1
	cb = m.Env.PyBytes_FromStringAndSize(m, J+370, int32(141))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[107]))) = cb
	if cb == 0 {
		goto f
	}
	fz = m.G1
	cc = m.Env.PyBytes_FromStringAndSize(m, J+511, int32(86))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[108]))) = cc
	if cc == 0 {
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bd = 136
az:
	P = 0
	Q = 1
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA+977636+bd)))
	fC = m.Env.PyObject_Hash(m, fB)
	a = m.M
	if fC == -1 {
		e = P
		f = Q
		goto b
	}
	cf = bd + 4
	if cf != 624 {
		bd = cf
		goto az
	}
	fD = m.G1
	cg = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[109]))) = cg
	if cg == 0 {
		e = P
		f = Q
		goto b
	}
	fE = m.G1
	ch = m.Env.PyLong_FromLong(m, int32(200))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[110]))) = ch
	if ch == 0 {
		e = P
		f = Q
		goto b
	}
	fF = m.G1
	ci = m.Env.PyLong_FromLong(m, int32(204))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[111]))) = ci
	if ci == 0 {
		e = P
		f = Q
		goto b
	}
	fG = m.G1
	cj = m.Env.PyLong_FromLong(m, int32(205))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[112]))) = cj
	if cj == 0 {
		e = P
		f = Q
		goto b
	}
	fH = m.G1
	ck = m.Env.PyLong_FromLong(m, int32(304))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[113]))) = ck
	if ck == 0 {
		e = P
		f = Q
		goto b
	}
	cl = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if cl == 0 {
		goto g
	}
	fI = m.G1
	ao = m.Env.PyUnicode_FromStringAndSize(m, fI+95085, int32(9))
	a = m.M
	if ao == 0 {
		goto g
	}
	ap = m.Env.PyObject_GetItem(m, cl, ao)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cm {
		goto u
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cn
	if cn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	if ap == 0 {
		goto g
	}
	co = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
v:
	if co == -1 {
		goto g
	}
	fJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[114]))) = co
aA:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM != 0 {
		goto d
	}
	fN = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	cs = 1
	aq = m.Env.PyTuple_Pack(m, cs, g)
	a = m.M
	if aq == 0 {
		goto aB
	}
	ct = m.G1
	cu = Fn8032(m, 0, ct+836400, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[115]))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cv {
		cx = cu
		goto aC
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cw
	if cw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[115])))
	cx = fP
aC:
	if cx != 0 {
		goto w
	}
aB:
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto w
	}
	e = 1
	f = cs
	goto b
av:
	fs = m.G1
	*(*int32)(unsafe.Add(a, uint32(fs+977636+aO+136))) = aQ
	b4 = bb + b0
	b5 = bc + 1
	if b5 != 115 {
		aO = aO + 4
		bb = b4
		bc = b5
		goto au
	}
	goto ay
f:
	bu = 0
	bv = 1
	eX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eX {
		e = bu
		f = bv
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eY
	if eY != 0 {
		e = bu
		f = bv
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = bu
	f = bv
	goto b
g:
	cr = 1
	fK = m.G1
	*(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[114]))) = cr
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto aA
	}
	e = 1
	f = cr
	goto b
d:
	eW = 1
	e = eW
	f = eW
	goto b
w:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR != 0 {
		goto d
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[116])))
	if fT == 0 {
		goto aE
	}
	be = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[95])))
	fV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[117])))
	fW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[118])))
	fX = m.Env.PyObject_SetAttr(m, fU, fV, fW)
	a = m.M
	if fX < 0 {
		goto d
	}
aE:
	bf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bf == 0 {
		goto d
	}
	fY = m.G1
	fZ = m.Env.PyDict_GetItemString(m, bf, fY+21991)
	a = m.M
	if fZ != 0 {
		goto aF
	}
	cy = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[95])))
	f1 = m.Env.PyDict_SetItemString(m, bf, cy+21991, f0)
	a = m.M
	if f1 < 0 {
		goto d
	}
aF:
	z = m.G1
	bg = m.G9
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119]))) = bg
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120]))) = bg
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121]))) = bg
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[122]))) = z + 978220
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[123]))) = z + 978152
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[124]))) = z + 978104
	f2 = Fn8033(m)
	a = m.M
	if f2 < 0 {
		goto d
	}
	f3 = Fn8034(m)
	a = m.M
	if f3 < 0 {
		goto d
	}
	f4 = Fn8035(m)
	a = m.M
	if f4 < 0 {
		goto d
	}
	f5 = Fn8036(m)
	a = m.M
	if f5 < 0 {
		goto d
	}
	R = 0
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[125])))
	S = Fn8037(m, f7, R, R, R, R)
	a = m.M
	if S == R {
		goto d
	}
	cz = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[96])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[125])))
	ga = m.Env.PyDict_SetItem(m, f8, f9, S)
	a = m.M
	if 0 <= ga {
		goto aG
	}
	b = S
	c = 1
	d = R
a:
	eS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eS {
		goto x
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	if eT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
x:
	if d != 0 {
		i = c
		j = d
		goto c
	}
	e = 1
	f = c
	goto b
c:
	bt = 1
	eU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eU {
		e = bt
		f = i
		goto b
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eV
	if eV != 0 {
		e = bt
		f = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = bt
	f = i
	goto b
aG:
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	T = 1
	ar = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[126])))
	U = Fn8037(m, gc, ar, ar, ar, ar)
	a = m.M
	if U == 0 {
		e = T
		f = 2
		goto b
	}
	cC = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[96])))
	ge = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[126])))
	gf = m.Env.PyDict_SetItem(m, gd, ge, U)
	a = m.M
	if !(0 <= gf) {
		b = U
		c = 2
		d = ar
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cE
	if cE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	aR = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = gi
	aS = 0
	cF = 3
	gj = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[130])))
	o = Fn8037(m, gj, g+48, cF, aS, aS)
	a = m.M
	if o == aS {
		e = T
		f = cF
		goto b
	}
	bh = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[129])))
	cH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[128])))
	V = 3
	cI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[127])))
	W = Fn8038(m, o, cI)
	a = m.M
	if W == 0 {
		b = o
		c = V
		d = aS
		goto a
	}
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[96])))
	gm = m.Env.PyDict_SetItem(m, gl, cI, W)
	a = m.M
	if !(0 <= gm) {
		b = o
		c = V
		d = W
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cJ {
		goto A
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cK
	if cK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	X = Fn8038(m, o, cH)
	a = m.M
	if X == 0 {
		b = o
		c = V
		d = 0
		goto a
	}
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[96])))
	gq = m.Env.PyDict_SetItem(m, gp, cH, X)
	a = m.M
	if gq < 0 {
		b = o
		c = V
		d = X
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cL {
		goto B
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cM
	if cM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	Y = Fn8038(m, o, cG)
	a = m.M
	if Y == 0 {
		b = o
		c = V
		d = 0
		goto a
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[96])))
	gt = m.Env.PyDict_SetItem(m, gs, cG, Y)
	a = m.M
	if gt < 0 {
		b = o
		c = V
		d = Y
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		goto C
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cO
	if cO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
C:
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cP {
		goto D
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ
	if cQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	as = 0
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[131])))
	Z = Fn8037(m, gv, as, as, as, as)
	a = m.M
	if Z == 0 {
		e = T
		f = 9
		goto b
	}
	cR = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[96])))
	gx = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[131])))
	gy = m.Env.PyDict_SetItem(m, gw, gx, Z)
	a = m.M
	if !(0 <= gy) {
		b = Z
		c = 9
		d = as
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto E
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	at = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = gC
	bi = 0
	gD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[136])))
	k = Fn8037(m, gD, g+48, 4, bi, bi)
	a = m.M
	if k == 0 {
		e = T
		f = 10
		goto b
	}
	aT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[135])))
	cV = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[134])))
	cW = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[133])))
	B = 10
	cX = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[132])))
	aa = Fn8038(m, k, cX)
	a = m.M
	if aa == 0 {
		b = k
		c = B
		d = bi
		goto a
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[96])))
	gG = m.Env.PyDict_SetItem(m, gF, cX, aa)
	a = m.M
	if !(0 <= gG) {
		b = k
		c = B
		d = aa
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	ab = Fn8038(m, k, cW)
	a = m.M
	if ab == 0 {
		b = k
		c = B
		d = 0
		goto a
	}
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[96])))
	gJ = m.Env.PyDict_SetItem(m, gI, cW, ab)
	a = m.M
	if gJ < 0 {
		b = k
		c = B
		d = ab
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c0 {
		goto G
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c1
	if c1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	ac = Fn8038(m, k, cV)
	a = m.M
	if ac == 0 {
		b = k
		c = B
		d = 0
		goto a
	}
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[96])))
	gM = m.Env.PyDict_SetItem(m, gL, cV, ac)
	a = m.M
	if gM < 0 {
		b = k
		c = B
		d = ac
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		goto H
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3
	if c3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	ad = Fn8038(m, k, cU)
	a = m.M
	if ad == 0 {
		b = k
		c = B
		d = 0
		goto a
	}
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[96])))
	gP = m.Env.PyDict_SetItem(m, gO, cU, ad)
	a = m.M
	if gP < 0 {
		b = k
		c = B
		d = ad
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c4 {
		goto I
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c5
	if c5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	c8 = m.G1
	jY = *(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = jY
	bj = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[138])))
	w = Fn8037(m, gQ, g+48, 2, bj, bj)
	a = m.M
	if w == 0 {
		e = T
		f = 16
		goto b
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[139])))
	aU = 16
	db = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[137])))
	ae = Fn8038(m, w, db)
	a = m.M
	if ae == 0 {
		b = w
		c = aU
		d = bj
		goto a
	}
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[96])))
	gT = m.Env.PyDict_SetItem(m, gS, db, ae)
	a = m.M
	if !(0 <= gT) {
		b = w
		c = aU
		d = ae
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
K:
	af = Fn8038(m, w, da)
	a = m.M
	if af == 0 {
		b = w
		c = aU
		d = 0
		goto a
	}
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[96])))
	gW = m.Env.PyDict_SetItem(m, gV, da, af)
	a = m.M
	if gW < 0 {
		b = w
		c = aU
		d = af
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < de {
		goto L
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto M
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	bk = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gY
	bl = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[142])))
	x = Fn8037(m, gZ, g+48, 2, bl, bl)
	a = m.M
	if x == 0 {
		e = T
		f = 17
		goto b
	}
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[141])))
	aV = 17
	dk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[140])))
	ag = Fn8038(m, x, dk)
	a = m.M
	if ag == 0 {
		b = x
		c = aV
		d = bl
		goto a
	}
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[96])))
	g2 = m.Env.PyDict_SetItem(m, g1, dk, ag)
	a = m.M
	if !(0 <= g2) {
		b = x
		c = aV
		d = ag
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dl {
		goto N
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dm
	if dm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	ah = Fn8038(m, x, dj)
	a = m.M
	if ah == 0 {
		b = x
		c = aV
		d = 0
		goto a
	}
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[96])))
	g5 = m.Env.PyDict_SetItem(m, g4, dj, ah)
	a = m.M
	if g5 < 0 {
		b = x
		c = aV
		d = ah
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dn {
		goto O
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = do
	if do != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	dp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dp {
		goto P
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dq
	if dq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	dr = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = g6
	bm = 0
	ds = 1
	g7 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[144])))
	K = Fn8037(m, g7, g+48, ds, bm, bm)
	a = m.M
	if K == 0 {
		e = ds
		f = 18
		goto b
	}
	dt = 18
	g8 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[143])))
	ai = Fn8038(m, K, du)
	a = m.M
	if ai == 0 {
		b = K
		c = dt
		d = bm
		goto a
	}
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[96])))
	hb = m.Env.PyDict_SetItem(m, ha, du, ai)
	a = m.M
	if !(0 <= hb) {
		b = K
		c = dt
		d = ai
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dv {
		goto Q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dw
	if dw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dx {
		goto R
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dy
	if dy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	bn = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = hc
	s = 1
	hd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[146])))
	he = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[147])))
	L = Fn8037(m, hd, g+48, s, he, s)
	a = m.M
	if L == 0 {
		e = s
		f = 20
		goto b
	}
	dz = 20
	hf = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[145])))
	aj = Fn8038(m, L, dA)
	a = m.M
	if aj == 0 {
		b = L
		c = dz
		d = 0
		goto a
	}
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[96])))
	hi = m.Env.PyDict_SetItem(m, hh, dA, aj)
	a = m.M
	if hi < 0 {
		b = L
		c = dz
		d = aj
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dB {
		goto S
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dC
	if dC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	dD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dD {
		goto T
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dE
	if dE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[127])))
	y = Fn8039(m, hk)
	a = m.M
	if y == 0 {
		e = s
		f = 22
		goto b
	}
	hl = m.G26
	if y == hl {
		goto U
	}
	hm = m.G14
	if y == hm {
		goto U
	}
	hn = m.G5
	if y != hn {
		goto aH
	}
U:
	ho = m.G26
	dH = base.B2i32(y == ho)
aI:
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dI {
		goto V
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dJ
	if dJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	if dH == 0 {
		goto h
	}
	bo = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[149])))
	dK = 1
	hr = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[150])))
	N = Fn8037(m, hq, g+48, dK, hr, dK)
	a = m.M
	if N != 0 {
		goto aJ
	}
	e = 1
	f = 23
	goto b
aH:
	dF = 0
	dG = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if dF <= dG {
		dH = dG
		goto aI
	}
	b = y
	c = 22
	d = dF
	goto a
h:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto aK
	}
	e = s
	f = 26
	goto b
aJ:
	dL = 23
	hs = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[148])))
	ak = Fn8038(m, N, dM)
	a = m.M
	if ak == 0 {
		b = N
		c = dL
		d = 0
		goto a
	}
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[96])))
	hv = m.Env.PyDict_SetItem(m, hu, dM, ak)
	a = m.M
	if hv < 0 {
		b = N
		c = dL
		d = ak
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dN {
		goto W
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dO
	if dO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		goto h
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto h
aK:
	dR = 0
	bp = 26
	dS = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[151])))
	hx = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[152])))
	hy = m.Env.PyDict_SetItem(m, t, hw, hx)
	a = m.M
	if hy < dR {
		b = t
		c = bp
		d = dR
		goto a
	}
	dT = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[153])))
	hA = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[154])))
	hB = m.Env.PyDict_SetItem(m, t, hz, hA)
	a = m.M
	if !(0 <= hB) {
		b = t
		c = bp
		d = 0
		goto a
	}
	au = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[155])))
	hD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[156])))
	hE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[96])))
	hF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[157])))
	C = Fn8040(m, au+836288, hC, hD, hE, hF)
	a = m.M
	if C == 0 {
		b = t
		c = bp
		d = 0
		goto a
	}
	hG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = t
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av + 1
	if av == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	dU = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[96])))
	hI = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[155])))
	hJ = m.Env.PyDict_SetItem(m, hH, hI, C)
	a = m.M
	if !(0 <= hJ) {
		i = 26
		j = C
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dV {
		goto X
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dW
	if dW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		e = s
		f = 43
		goto b
	}
	bq = 43
	dX = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[158])))
	hL = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[159])))
	hM = m.Env.PyDict_SetItem(m, u, hK, hL)
	a = m.M
	if hM < 0 {
		i = bq
		j = u
		goto c
	}
	dY = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[153])))
	hO = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[160])))
	hP = m.Env.PyDict_SetItem(m, u, hN, hO)
	a = m.M
	if hP < 0 {
		i = bq
		j = u
		goto c
	}
	aw = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[161])))
	hR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	hS = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[96])))
	hT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[162])))
	D = Fn8040(m, aw+836304, hQ, hR, hS, hT)
	a = m.M
	if D == 0 {
		i = bq
		j = u
		goto c
	}
	hU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = u
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	if ax == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	dZ = 0
	d0 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[96])))
	hW = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[161])))
	hX = m.Env.PyDict_SetItem(m, hV, hW, D)
	a = m.M
	if !(dZ <= hX) {
		b = D
		c = 43
		d = dZ
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto Y
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d2
	if d2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	br = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[96])))
	hZ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[163])))
	h0 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[164])))
	h1 = m.Env.PyDict_SetItem(m, hY, hZ, h0)
	a = m.M
	if !(0 <= h1) {
		e = s
		f = 47
		goto b
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		e = s
		f = 58
		goto b
	}
	d3 = 0
	A = 58
	d4 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[165])))
	h3 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[159])))
	h4 = m.Env.PyDict_SetItem(m, h, h2, h3)
	a = m.M
	if h4 < d3 {
		b = h
		c = A
		d = d3
		goto a
	}
	d5 = 0
	d6 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[166])))
	h6 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[128])))
	h7 = m.Env.PyDict_SetItem(m, h, h5, h6)
	a = m.M
	if h7 < d5 {
		b = h
		c = A
		d = d5
		goto a
	}
	d7 = 0
	d8 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[167])))
	h9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[168])))
	ia = m.Env.PyDict_SetItem(m, h, h8, h9)
	a = m.M
	if ia < d7 {
		b = h
		c = A
		d = d7
		goto a
	}
	d9 = 0
	ea = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[169])))
	ic = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[170])))
	id = m.Env.PyDict_SetItem(m, h, ib, ic)
	a = m.M
	if id < d9 {
		b = h
		c = A
		d = d9
		goto a
	}
	eb = 0
	ec = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[171])))
	ig = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[172])))
	ih = m.Env.PyDict_SetItem(m, h, ie, ig)
	a = m.M
	if ih < eb {
		b = h
		c = A
		d = eb
		goto a
	}
	ed = 0
	ee = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[173])))
	ij = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[174])))
	ik = m.Env.PyDict_SetItem(m, h, ii, ij)
	a = m.M
	if ik < ed {
		b = h
		c = A
		d = ed
		goto a
	}
	ef = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[153])))
	im = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[132])))
	in = m.Env.PyDict_SetItem(m, h, il, im)
	a = m.M
	if !(0 <= in) {
		b = h
		c = A
		d = 0
		goto a
	}
	ay = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[175])))
	ip = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[156])))
	iq = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[96])))
	ir = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[176])))
	p = Fn8040(m, ay+836320, io, ip, iq, ir)
	a = m.M
	if p == 0 {
		b = h
		c = A
		d = 0
		goto a
	}
	is = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[177])))
	eg = 0
	eh = m.Env.PyObject_CallObject(m, iu, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = eh
	if eh == eg {
		b = h
		c = A
		d = p
		goto a
	}
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[134])))
	ei = Fn8039(m, iw)
	a = m.M
	if ei == 0 {
		b = h
		c = 61
		d = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = h
	ix = *(*int32)(unsafe.Add(a, uint32(p)+56))
	*(*int32)(unsafe.Add(a, uint32(ix)+8)) = ei
	iy = m.G2
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = iy + 4583
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	if az == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	ej = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[96])))
	iA = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[175])))
	iB = m.Env.PyDict_SetItem(m, iz, iA, p)
	a = m.M
	if !(0 <= iB) {
		i = 58
		j = p
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ek {
		goto Z
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = el
	if el != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		e = s
		f = 80
		goto b
	}
	aA = 80
	em = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[165])))
	iD = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[159])))
	iE = m.Env.PyDict_SetItem(m, l, iC, iD)
	a = m.M
	if iE < 0 {
		i = aA
		j = l
		goto c
	}
	en = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[158])))
	iG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[159])))
	iH = m.Env.PyDict_SetItem(m, l, iF, iG)
	a = m.M
	if iH < 0 {
		i = aA
		j = l
		goto c
	}
	eo = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[178])))
	iJ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[159])))
	iK = m.Env.PyDict_SetItem(m, l, iI, iJ)
	a = m.M
	if iK < 0 {
		i = aA
		j = l
		goto c
	}
	ep = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[153])))
	iM = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[159])))
	iN = m.Env.PyDict_SetItem(m, l, iL, iM)
	a = m.M
	if iN < 0 {
		i = aA
		j = l
		goto c
	}
	aB = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[179])))
	iP = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[156])))
	iQ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[96])))
	iR = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[180])))
	E = Fn8040(m, aB+836336, iO, iP, iQ, iR)
	a = m.M
	if E == 0 {
		i = aA
		j = l
		goto c
	}
	iS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = l
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
	if aC == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	eq = 0
	er = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[96])))
	iU = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[179])))
	iV = m.Env.PyDict_SetItem(m, iT, iU, E)
	a = m.M
	if !(eq <= iV) {
		b = E
		c = 80
		d = eq
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < es {
		goto aa
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = et
	if et != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aa:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		e = s
		f = 95
		goto b
	}
	eu = 0
	bs = 95
	ev = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[181])))
	iX = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[182])))
	iY = m.Env.PyDict_SetItem(m, v, iW, iX)
	a = m.M
	if iY < eu {
		b = v
		c = bs
		d = eu
		goto a
	}
	ew = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[153])))
	i0 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[159])))
	i1 = m.Env.PyDict_SetItem(m, v, iZ, i0)
	a = m.M
	if !(0 <= i1) {
		b = v
		c = bs
		d = 0
		goto a
	}
	aD = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[183])))
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[156])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[96])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[184])))
	F = Fn8040(m, aD+836352, i2, i3, i4, i5)
	a = m.M
	if F == 0 {
		b = v
		c = bs
		d = 0
		goto a
	}
	i6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = v
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aE + 1
	if aE == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	ex = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[96])))
	i8 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[183])))
	i9 = m.Env.PyDict_SetItem(m, i7, i8, F)
	a = m.M
	if !(0 <= i9) {
		i = 95
		j = F
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ey {
		goto ab
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ez
	if ez != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		e = s
		f = 103
		goto b
	}
	aW = 103
	eA = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[185])))
	jb = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[186])))
	jc = m.Env.PyDict_SetItem(m, q, ja, jb)
	a = m.M
	if jc < 0 {
		i = aW
		j = q
		goto c
	}
	eB = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[187])))
	je = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[186])))
	jf = m.Env.PyDict_SetItem(m, q, jd, je)
	a = m.M
	if jf < 0 {
		i = aW
		j = q
		goto c
	}
	eC = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[153])))
	jh = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[188])))
	ji = m.Env.PyDict_SetItem(m, q, jg, jh)
	a = m.M
	if ji < 0 {
		i = aW
		j = q
		goto c
	}
	aF = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[189])))
	jk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[156])))
	jl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[96])))
	jm = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[190])))
	G = Fn8040(m, aF+836368, jj, jk, jl, jm)
	a = m.M
	if G == 0 {
		i = aW
		j = q
		goto c
	}
	jn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = q
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 1
	if aG == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	eD = 0
	eE = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[96])))
	jp = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[189])))
	jq = m.Env.PyDict_SetItem(m, jo, jp, G)
	a = m.M
	if !(eD <= jq) {
		b = G
		c = 103
		d = eD
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eF {
		goto ac
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eG
	if eG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		e = s
		f = 121
		goto b
	}
	eH = 0
	aX = 121
	eI = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[191])))
	js = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[192])))
	jt = m.Env.PyDict_SetItem(m, r, jr, js)
	a = m.M
	if jt < eH {
		b = r
		c = aX
		d = eH
		goto a
	}
	eJ = 0
	eK = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[193])))
	jv = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[192])))
	jw = m.Env.PyDict_SetItem(m, r, ju, jv)
	a = m.M
	if jw < eJ {
		b = r
		c = aX
		d = eJ
		goto a
	}
	eL = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[153])))
	jy = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[192])))
	jz = m.Env.PyDict_SetItem(m, r, jx, jy)
	a = m.M
	if !(0 <= jz) {
		b = r
		c = aX
		d = 0
		goto a
	}
	aH = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[194])))
	jB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[156])))
	jC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[96])))
	jD = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[195])))
	H = Fn8040(m, aH+836384, jA, jB, jC, jD)
	a = m.M
	if H == 0 {
		b = r
		c = aX
		d = 0
		goto a
	}
	jE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = r
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aI + 1
	if aI == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	eM = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[96])))
	jG = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[194])))
	jH = m.Env.PyDict_SetItem(m, jF, jG, H)
	a = m.M
	if !(0 <= jH) {
		i = 121
		j = H
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eN {
		goto ad
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eO
	if eO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		goto d
	}
	eP = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[96])))
	jJ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[196])))
	jK = m.Env.PyDict_SetItem(m, jI, jJ, al)
	a = m.M
	if !(0 <= jK) {
		i = 1
		j = al
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eQ {
		goto e
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eR
	if eR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
ai:
	jS = m.Env.PyErr_Occurred(m)
	a = m.M
	if jS != 0 {
		goto e
	}
	jT = m.G1
	jU = m.G3
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	m.Env.PyErr_SetString(m, jV, jT+21986)
	a = m.M
	goto e
ak:
	e5 = 0
	goto al
}
func Fn9507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	lj = *(*int64)(unsafe.Add(a, uint32(gO)+uint32(_consts[197])))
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
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 37398
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bn + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bn + 107136
	gY = m.G16
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, bn+106516, d)
	a = m.M
i:
	gM = m.G1
	Fn9456(m, gM+37390, 82, gM+3069)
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
	Fn9458(m, aN, ao, an, ap)
	a = m.M
	gm = m.G1
	Fn9456(m, gm+37390, B, gm+3069)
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
	Fn9456(m, gl+37390, gf, gl+3069)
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
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[198])))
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
	Fn9443(m, A)
	a = m.M
	kL = m.G3
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = Fn9455(m, aN, kM)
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
	Fn9458(m, aN, ao, an, ap)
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
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[199])))
	W = Fn9453(m, kA, bF, bF)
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
	hB = m.G26
	if I == hB {
		goto ab
	}
	hC = m.G14
	if I == hC {
		goto ab
	}
	hD = m.G5
	if I != hD {
		goto aX
	}
ab:
	hE = m.G26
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
	Fn9456(m, cU+37390, Y, cU+3069)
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
	hi = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[200])))
	bV = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[201])))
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
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[198])))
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
	g2 = m.G33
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
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[202])))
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
	hg = m.G16
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	a8 = Fn9454(m, hh, d+60, -2147483647)
	a = m.M
	if a8 == bT {
		goto L
	}
	Fn9509(m, a8, 0)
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
	Fn9456(m, cC+37390, 87, cC+3069)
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
	cr = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[203])))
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
	gQ = Fn9508(m, l3, l1+l2<<2, d+56, bP, d+52, l2, bN, gP+37398, bP)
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bk + 37398
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bk + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bk + 107136
	gR = m.G16
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, bk+106516, d+32)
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
	g3 = m.G27
	if bQ != g3 {
		goto bc
	}
	g4 = m.G27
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
	g7 = m.G25
	if bQ == g7 {
		g8 = m.G25
		g9 = *(*int32)(unsafe.Add(a, uint32(g8)+44))
		ha = m.T0[g9].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bo = ha
		goto aj
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[204])))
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
	hk = m.G20
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, cI, hl)
	a = m.M
	if hm != 0 {
		goto bd
	}
	Y = 88
	goto f
ak:
	bW = Fn9465(m, bV)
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
	bb = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[205])))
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
	hx = m.G25
	if b2 == hx {
		goto r
	}
	hy = m.G27
	if b2 != hy {
		goto bo
	}
	if b == bb {
		bg = br
		goto q
	}
	goto r
bo:
	hz = m.G33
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
	bc = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[206])))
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
	be = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[207])))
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
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[208])))
	U = Fn9453(m, ko, bD, bD)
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
	hO = m.G26
	if J == hO {
		goto am
	}
	hP = m.G14
	if J == hP {
		goto am
	}
	hQ = m.G5
	if J != hQ {
		goto bt
	}
am:
	hR = m.G26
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
	hK = m.G25
	if b4 == hK {
		goto s
	}
	hL = m.G27
	if b4 != hL {
		goto bv
	}
	if b != bc {
		goto s
	}
	bd = 1
	goto t
bv:
	hM = m.G33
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
	h0 = m.G26
	if K == h0 {
		goto ap
	}
	h1 = m.G14
	if K == h1 {
		goto ap
	}
	h2 = m.G5
	if K != h2 {
		goto bx
	}
ap:
	h3 = m.G26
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
	hW = m.G25
	if b7 == hW {
		goto u
	}
	hX = m.G27
	if b7 != hX {
		goto bz
	}
	if b == be {
		bf = bs
		goto N
	}
	goto u
bz:
	hY = m.G33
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
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[209])))
	da = Fn9510(m, b, h7)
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
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[210])))
	df = Fn9510(m, b, h9)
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
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[211])))
	dh = Fn9510(m, b, ib)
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
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[212])))
	dj = Fn9510(m, b, id)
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
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[213])))
	dk = Fn9510(m, b, ig)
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
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[214])))
	dp = Fn9510(m, b, ii)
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
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[215])))
	dr = Fn9510(m, b, ik)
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
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[216])))
	dt = Fn9510(m, b, im)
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
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[217])))
	du = Fn9510(m, b, io)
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
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[218])))
	dA = Fn9510(m, b, iq)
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
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[219])))
	dB = Fn9510(m, b, is)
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
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[220])))
	dG = Fn9510(m, b, iu)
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[221])))
	dI = Fn9510(m, b, iw)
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
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[222])))
	dK = Fn9510(m, b, iy)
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
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[223])))
	dL = Fn9510(m, b, iA)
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
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[224])))
	dR = Fn9510(m, b, iC)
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
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[225])))
	dS = Fn9510(m, b, iE)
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
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[226])))
	j = Fn9453(m, j8, bA, bA)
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
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[226])))
	e = Fn9453(m, jE, bz, bz)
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
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[227])))
	i = Fn9453(m, jo, by, by)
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
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[228])))
	g = Fn9453(m, i2, bx, bx)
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[228])))
	f = Fn9453(m, iG, bw, bw)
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
	dX = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[213])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[212])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[213])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[211])))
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[210])))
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
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[211])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[217])))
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
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[216])))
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
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[217])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[215])))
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
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[214])))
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
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[215])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[218])))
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
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[218])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[219])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[219])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[220])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[220])))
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
	eJ = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[221])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[221])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[222])))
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
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[222])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[223])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[223])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[224])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[224])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[225])))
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
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[225])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[209])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[207])))
	kv = m.Env.PyObject_SetItem(m, c, ku, aa)
	a = m.M
	if kv < fz {
		fD = fz
		goto aI
	}
	fA = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[209])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[206])))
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
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[205])))
	kH = m.Env.PyObject_SetItem(m, c, kG, ab)
	a = m.M
	if kH < fJ {
		fU = fJ
		goto Z
	}
	fK = 0
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[206])))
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
	kV = m.G33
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[229])))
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
	la = m.G34
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	bi = Fn9454(m, lb, d+60, -2147483647)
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
	Fn9509(m, bi, 0)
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
	kW = m.G27
	if cm != kW {
		goto cn
	}
	kX = m.G27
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
	k0 = m.G25
	if cm == k0 {
		k1 = m.G25
		k2 = *(*int32)(unsafe.Add(a, uint32(k1)+44))
		k3 = m.T0[k2].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		bJ = k3
		goto aP
	}
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[204])))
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
func Fn10274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	iR = *(*int64)(unsafe.Add(a, uint32(f8)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 65214
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 107136
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, ay+106516, b)
	a = m.M
c:
	f6 = m.G1
	Fn10030(m, f6+65187, 1446, f6+1036)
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
	Fn10030(m, f1+65187, ai, f1+1036)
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
	bK = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[231])))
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
	ga = Fn10131(m, l3, l1+l2<<2, b+64, a8, b+60, l2, a6, f9+65214, a8)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 65214
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 107136
	gb = m.G16
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, aw+106516, b+32)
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
	gl = m.G26
	if g == gl {
		goto U
	}
	gm = m.G14
	if g == gm {
		goto U
	}
	gn = m.G5
	if g != gn {
		goto a0
	}
U:
	gp = m.G26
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
	bU = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[231])))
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[232])))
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
	gw = m.G26
	if j == gw {
		goto W
	}
	gx = m.G14
	if j == gx {
		goto W
	}
	gy = m.G5
	if j != gy {
		goto a6
	}
W:
	gz = m.G26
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
	b7 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[231])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[233])))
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
	gK = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[234])))
	bd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[235])))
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
	ci = Fn10167(m, D, al)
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
	cn = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[231])))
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
	gT = m.G26
	if h == gT {
		goto aa
	}
	gU = m.G14
	if h == gU {
		goto aa
	}
	gV = m.G5
	if h != gV {
		goto bk
	}
aa:
	gW = m.G26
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
	gX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[234])))
	bg = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[236])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[233])))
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
	gM = m.G20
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
	be = Fn10033(m, bd)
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
	cS = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[237])))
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
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[238])))
	cV = Fn10160(m, E, he)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[239])))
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
	gZ = m.G20
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, cx, g0)
	a = m.M
	if g1 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cy = Fn10033(m, bg)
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
	g7 = m.G32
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
	g8 = Fn10014(m, ao, cH, cI, cJ)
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
	Fn10067(m, ap, aB, aB, aB)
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
	dH = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[240])))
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
	ix = m.G72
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
	iz = Fn10041(m, P, y)
	a = m.M
	bA = iz
al:
	if bA == 0 {
		t = s
		goto f
	}
A:
	e4 = m.G1
	Fn10030(m, e4+65187, s, e4+1036)
	a = m.M
	Fn10132(m, aE, b+88, b+84, b+92)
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
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[241])))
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
	Fn10030(m, fo+65187, ab, fo+1036)
	a = m.M
	Fn10132(m, aD, b+84, b+92, b+88)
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
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[241])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[239])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[237])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[242])))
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
	H = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[243])))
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
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[244])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[242])))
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
	K = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[243])))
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
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[244])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[245])))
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
	h9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[234])))
	bv = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[246])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[233])))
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
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[247])))
	if h0 == 0 {
		goto az
	}
	h1 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[248])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[240])))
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
	x = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[249])))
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
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[245])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[250])))
	Z = Fn10011(m, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	bt = 1496
	if Z == 0 {
		e = bt
		goto a
	}
	eh = Fn10167(m, O, Z)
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
	h7 = m.G12
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	bu = 0
	Fn10067(m, h8, bu, bu, bu)
	a = m.M
	e = bt
	goto a
ck:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto aH
	}
	ib = m.G20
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
	bw = Fn10033(m, bv)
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
	eu = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[248])))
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
	in = m.G26
	if i == in {
		goto aJ
	}
	io = m.G14
	if i == io {
		goto aJ
	}
	ip = m.G5
	if i != ip {
		goto cB
	}
aJ:
	iq = m.G26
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
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[241])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[231])))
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
	iF = m.G23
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
	Fn10043(m, iJ, iK, iL, iM)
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
func Fn12330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b7, b, b8, af, ag, aE, ah, b9, ca, q, U, cb, cc, cd, V int32
	var aF, g, ce, u, cf, cg, W, ch, ci, cj, aG, aH, ai, ck, cl, cm int32
	var cn, aI, h, co, cp, cq, cr, cs, aj, aJ, aK, aL, aM, ct, aN, cu int32
	var ak, l, cv, cw, c, v, aO, aP, aQ, cx, cy, w, x, aR, aS, al int32
	var am, aT, aU, n, X, Y, i, an, cz, cA, r, aV, Z, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, cB, ao, a7, cC, cD, a8, cE, ap int32
	var cF, y, a9, ba, cG, cH, cI, bb, bc, bd, be, o, cJ, aq, bf, aa int32
	var cK, cL, cM, bg, f, bh, bi, cN, bj, ar, ab, cO, cP, cQ, bk, j int32
	var as, cR, cS, bl, cT, cU, at, bm, bn, bo, bp, bq, br, bs, au, cV int32
	var d, ac, bt, bu, cW, bv, bw, bx, t, av, z, A, aw, by, cX, bz int32
	var bA, bB, cY, bC, bD, bE, bF, bG, bH, bI, cZ, c0, B, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, c1, c2, c3, bR, bS, e, bT, bU, ax, ay, az int32
	var aA, aB, C, D, E, F, G, bV, bW, s, H, I, J, bX, bY, K int32
	var L, N, bZ, b0, O, ad, b1, aC, P, Q, R, b2, b3, p, k, ae int32
	var b4, b5, b6, S, T int32
	var c4 int64
	_, _ = cd, cj
	aD = 0
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	b8 = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	if l3 == aD {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 88858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 107136
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, W+106516, b)
	a = m.M
b:
	b6 = m.G1
	Fn12267(m, b6+88853, 389, b6+3254)
	a = m.M
	S = 0
	T = b
d:
	m.G0 = T + 80
	return S
c:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if ae == 0 {
		S = p
		T = k
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b4 {
		S = p
		T = k
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b5
	if b5 != 0 {
		S = p
		T = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	S = p
	T = k
	goto d
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		p = Q
		k = R
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b3
	if b3 != 0 {
		p = Q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	p = Q
	k = R
	goto c
e:
	b1 = m.G1
	Fn12267(m, b1+88853, ad, b1+3254)
	a = m.M
	aC = 0
	if O == aC {
		p = aC
		k = b
		goto c
	}
	P = O
	Q = aC
	R = b
	goto i
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		O = K
		ad = L
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		O = K
		ad = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = K
	ad = L
	goto e
f:
	if s == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	if J == 0 {
		O = H
		ad = I
		goto e
	}
	K = H
	L = I
	N = J
	goto j
l:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		s = C
		H = D
		I = E
		J = G
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		s = C
		H = D
		I = E
		J = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = C
	H = D
	I = E
	J = G
	goto f
u:
	if aA == 0 {
		s = ax
		H = ay
		I = az
		J = aB
		goto f
	}
	C = ax
	D = ay
	E = az
	F = aA
	G = aB
	goto l
v:
	bU = 0
	C = bU
	D = ar
	E = bj
	F = f
	G = bU
	goto l
a:
	bT = m.G1
	Fn12267(m, bT+88853, e, bT+3254)
	a = m.M
	p = 0
	k = b
	goto c
w:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ax = 0
	ay = 0
	az = 395
	aA = f
	aB = j
	goto u
y:
	c1 = m.G1
	c2 = m.G40
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetString(m, c3, c1+58795)
	a = m.M
	goto w
z:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	e = bP
	goto a
m:
	cJ = m.G1
	aq = 0
	bf = 395
	aa = m.Env.PyObject_Repr(m, o)
	a = m.M
	if aa == aq {
		K = aq
		L = bf
		N = o
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[252])))
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cM = m.G33
	if cL == cM {
		f = aa
		goto O
	}
	bg = Fn12331(m, aa, cK)
	a = m.M
	if bg == 0 {
		K = aq
		L = bf
		N = o
		goto j
	}
	f = bg
O:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	cN = m.G1
	bj = 395
	ar = 0
	ab = m.Env.PyObject_Repr(m, g)
	a = m.M
	if ab == ar {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[252])))
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cQ = m.G33
	if cP == cQ {
		j = ab
		goto P
	}
	bk = Fn12331(m, ab, cO)
	a = m.M
	if bk == 0 {
		goto v
	}
	j = bk
P:
	as = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = 25
	bm = cT + cU + at
	bn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = 31
	bp = 2
	bq = 7
	br = bn<<(uint(at)%32)>>(uint(bo)%32) + int32(uint32(bn)>>(uint(bp)%32))&bq | (bl<<(uint(at)%32)>>(uint(bo)%32) + int32(uint32(bl)>>(uint(bp)%32))&bq)
	bs = 4
	if br < bs {
		goto Q
	}
	au = bs
R:
	cV = *(*int32)(unsafe.Add(a, uint32(as+696432+au<<2)))
	d = m.Env.PyUnicode_New(m, bm, cV)
	a = m.M
	if d != 0 {
		goto S
	}
	C = 0
	D = ar
	E = bj
	F = f
	G = j
	goto l
T:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		e = aN
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	be = 391
	if bd == 0 {
		bP = be
		bQ = l
		goto z
	}
	e = be
	goto a
U:
	a8 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[255])))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[256])))
	cF = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cE, ap, cF)
	a = m.M
	if y == 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		o = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a9 + 1
	o = y
	goto m
g:
	aM = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	aN = 391
	cu = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[258])))
	ak = 0
	l = Fn12262(m, cu, b+64, 1, ak, ak)
	a = m.M
	if l == ak {
		e = aN
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[257])))
	c = Fn12263(m, l, cw)
	a = m.M
	if c == 0 {
		goto T
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	if v == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
W:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G32
	if cx == cy {
		goto X
	}
	n = c
	X = b + 68
	Y = -2147483647
	i = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	an = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[261])))
	if r == 0 {
		a3 = n
		a4 = i
		goto Y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aV + 1
Z:
	Z = m.Env.PyObject_Vectorcall(m, n, X, Y, r)
	a = m.M
	if i == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if Z != 0 {
		goto aa
	}
	a2 = 0
	a3 = a2
	a4 = a2
Y:
	ax = a3
	ay = c
	az = 393
	aA = a4
	aB = 0
	goto u
E:
	if aL == 0 {
		goto U
	}
	goto g
h:
	aI = 390
	h = m.Env.PyObject_RichCompare(m, g, u, int32(2))
	a = m.M
	if h == 0 {
		e = aI
		goto a
	}
	co = m.G26
	if h == co {
		goto F
	}
	cp = m.G14
	if h == cp {
		goto F
	}
	cq = m.G5
	if h != cq {
		goto ab
	}
F:
	cr = m.G26
	aj = base.B2i32(h == cr)
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if aj < 0 {
		e = aI
		goto a
	}
	aL = aj
	goto E
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = m.G25
	if ai == ck {
		goto h
	}
	cl = m.G27
	if ai != cl {
		goto ae
	}
	if g == u {
		goto g
	}
	goto h
af:
	if q == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
q:
	ce = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[259])))
	cf = m.G5
	if u != cf {
		goto ad
	}
	cg = m.G5
	if g != cg {
		goto h
	}
	goto g
s:
	if l2 != 1 {
		goto N
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	g = V
	goto q
t:
	ah = 0
	b9 = m.G1
	ca = Fn12307(m, l3, l1+l2<<2, b+64, ah, b+52, l2, af, b9+88858, ah)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ca < ah {
		goto af
	}
	if l2 != 0 {
		g = q
		goto q
	}
	if q != 0 {
		g = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 88858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 107136
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, U+106516, b+32)
	a = m.M
	goto b
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	goto t
ae:
	cm = m.G33
	if ai != cm {
		goto h
	}
	if g == u {
		goto g
	}
	cn = m.Env.PyUnicode_Equal(m, g, u)
	a = m.M
	aL = base.B2i32(cn != 0)
	goto E
ab:
	cs = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aj = cs
	goto ac
X:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
aj:
	al = 2
	am = b + 64
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		n = w
		X = am
		Y = al
		i = x
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		n = w
		X = am
		Y = al
		i = x
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = w
	X = am
	Y = al
	i = x
	goto o
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	cB = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[262])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		P = c
		Q = ao
		R = b
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[262])))
	P = c
	Q = cD
	R = b
	goto i
V:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto I
	}
	cG = m.G20
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, ba, cH)
	a = m.M
	if cI != 0 {
		goto ak
	}
	e = 395
	goto a
I:
	bb = Fn12269(m, ap)
	a = m.M
	if bb != 0 {
		o = bb
		goto m
	}
	e = 395
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
S:
	ac = au >> 1
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bt&32 == 0 {
		goto al
	}
	if bt&64 != 0 {
		goto am
	}
	bu = 28
an:
	bv = d + bu
ao:
	bw = int32(base.Ui32(int32(2147483647)) >> (uint(ac) % 32))
	if bw < bm {
		goto y
	}
	bx = 0
	t = bx
	av = bx
ap:
	z = *(*int32)(unsafe.Add(a, uint32(b+64+av)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		bC = t
		goto aq
	}
	if bw-A < t {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if aw&32 == 0 {
		goto ar
	}
	if aw&64 != 0 {
		goto as
	}
	by = 28
at:
	bz = z + by
au:
	if int32(uint32(aw)>>2)&7 != int32(1)<<(uint(ac)%32) {
		goto av
	}
	bA = A << (uint(ac) % 32)
	if bA == 0 {
		goto r
	}
	base.MemoryCopy(m, int32(int64(bv)+int64(t<<(uint(ac)%32))), bz, bA)
r:
	bC = A + t
aq:
	bD = av + 4
	if bD != 16 {
		t = bC
		av = bD
		goto ap
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto J
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	cZ = m.G4
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	B = Fn12266(m, c0, b+60, -2147483647, bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bL = 395
	if B == 0 {
		e = bL
		goto a
	}
	Fn12329(m, B)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		e = bL
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	bO = 395
	if bN != 0 {
		e = bO
		goto a
	}
	bP = bO
	bQ = B
	goto z
Q:
	au = br
	goto R
al:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bv = cW
	goto ao
am:
	bu = 20
	goto an
ar:
	cX = *(*int32)(unsafe.Add(a, uint32(z)+28))
	bz = cX
	goto au
as:
	by = 20
	goto at
av:
	bB = 0
	cY = m.Env.PyUnicode_CopyCharacters(m, d, t, z, bB, A)
	a = m.M
	if cY < bB {
		goto w
	}
	goto r
	goto r
}
